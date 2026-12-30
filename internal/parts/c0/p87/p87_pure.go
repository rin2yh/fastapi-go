//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p86"
	"unsafe"
)

func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 51224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, w+122397, b)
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
	Fn388(m, bq+51205, 1842, bq+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 51224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, D+122397, b+32)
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
	Fn388(m, bh+51205, f, bh+2351)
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
	bB = Fn524(m, l3, X, b+64, L, b+56, l2, v, bA+51224, L)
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
	bw = Fn524(m, l3, X, b+64, I, b+56, l2, v, bv+51224, I)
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
	ak = Fn410(m, Q)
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
	j = Fn399(m, r, ar, as)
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
	aG = Fn423(m, b0)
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
		cj = Fn534(m, g, d)
		a = m.M
		h = cj
		goto C
	}
az:
	ck = Fn535(m, g, d)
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
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, N, bz, O, P, ag, Q, ah, R, ai, S, aj, T, bA, bB int32
	var ak, bC, al, bD, am, s, bE, U, bF, V, bG, B, an, W, X, ao int32
	var Y, ap, Z, aq, bH, ar, bI, as, t, bJ, at, au, bK, bL, bM, o int32
	var c, av, C, bN, aw, bO, aa, bP, u, ax, ay, bQ, bR, bS, az, e int32
	var bT, bU, p, g, aA, aB, aC, aD, bV, bW, aE, bX, ab, bY, aF, h int32
	var v, w, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bZ int32
	var i, aS, b0, b1, f, aT, aU, aV, aW, b2, b3, b4, ac, b5, aX, b6 int32
	var b7, b8, b9, q, ca, cb, x, aY, aZ, a0, a1, a2, a3, cc, a4, ad int32
	var a5, a6, a7, a8, ae, a9, ba, j, k, l, bb, bc, y, z, bd, r int32
	var n, be, bf, D, bg, bh, E, bi, bj, F, bk, bl, G, bm, bn, af int32
	var H, cd, ce, cf, I, bo, bp, J, bq, br, K, bs, bt, L, bu, bv int32
	var bw, A int32
	var bx, cg, ch int64
	_, _, _ = bJ, bM, cf
	by = m.G0
	b = by - 112
	m.G0 = b
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	N = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	cg = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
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
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 35517
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	bJ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto L
	}
	at = t + 6181
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 3 {
		goto N
	}
	au = 4
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, t+122397, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bw = m.G1
	Fn388(m, bw+35498, 5224, bw+2351)
	a = m.M
	A = 0
d:
	m.G0 = b + 112
	return A
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 35517
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, H+122397, b+32)
	a = m.M
	goto g
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
P:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aw = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[13])))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, aa, bP)
	a = m.M
	if u == 0 {
		goto Q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		e = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	e = u
v:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = m.G43
	if bT != bU {
		goto R
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
S:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
T:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bW = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[14])))
	if aE == 0 {
		goto U
	}
	h = aE
	v = p
	w = g
	aG = b + 64
	aH = 2
V:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
W:
	d = m.Env.PyObject_Vectorcall(m, v, aG, aH, h)
	a = m.M
	if w == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if d != 0 {
		goto X
	}
	y = c
	z = 5297
e:
	bd = m.G1
	Fn388(m, bd+35498, z, bd+2351)
	a = m.M
	r = y
	n = 0
m:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		A = n
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		A = n
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		A = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto d
q:
	switch l2 + -3 {
	case 0:
		W = 0
		goto A
	case 1:
		goto Y
	default:
		goto K
	}
r:
	T = 0
	bA = m.G1
	bB = Fn524(m, l3, l1+l2<<2, b+64, T, b+96, l2, O, bA+35517, T)
	a = m.M
	if bB < T {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		s = ak
		goto Z
	}
	bC = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < al {
		goto aa
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = al + 1
aa:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	s = am
Z:
	if 2 < uint32(l2) {
		o = s
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE != 0 {
		goto ab
	}
	af = l2
	goto k
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto r
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto s
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto t
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto u
ab:
	U = l2 + 1
	if U == 3 {
		o = s
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bF == 0 {
		af = U
		goto k
	}
	V = l2 + 2
	if V == 3 {
		o = s
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bG == 0 {
		af = V
		goto k
	}
	o = s
	goto a
A:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	if W != 0 {
		o = W
		goto a
	}
	bH = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ar {
		goto aj
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = ar + 1
aj:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	o = as
	goto a
Y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	W = B
	goto A
L:
	at = t + 7131
	goto M
N:
	au = 3
	goto O
b:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		y = k
		z = l
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		y = k
		z = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = k
	z = l
	goto e
al:
	j = e
	k = c
	l = 5297
	goto b
B:
	if 1073741823 < ae {
		goto C
	}
	ba = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	r = d
	n = a9
	goto m
am:
	a8 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	ae = a8
	a9 = f
	goto B
D:
	a7 = m.G1
	Fn388(m, a7+35498, 5297, a7+2351)
	a = m.M
	r = c
	n = 0
	goto m
Q:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto an
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ay, bR)
	a = m.M
	if bS == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	az = Fn410(m, aa)
	a = m.M
	if az == 0 {
		goto D
	}
	e = az
	goto v
ao:
	j = d
	k = d
	l = 5298
	goto b
U:
	ad = 5297
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a5 <= 1073741823 {
		goto ap
	}
	j = p
	k = c
	l = ad
	goto b
R:
	bX = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	bY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[14])))
	if aF == ab {
		goto al
	}
	h = aF
	v = e
	w = ab
	aG = b + 68
	aH = -2147483647
	goto V
X:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bZ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[15])))
	if i == 0 {
		goto ao
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
ar:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[16])))
	f = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483645), i)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if f == 0 {
		y = d
		z = 5298
		goto e
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[17])))
	if f != b3 {
		goto as
	}
	b4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[18])))
	b5 = m.G5
	if ac == b5 {
		goto at
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	b7 = m.G17
	if aX == b7 {
		goto H
	}
	if b6&268435456 == 0 {
		goto H
	}
at:
	b8 = m.Env.PyNumber_Remainder(m, ac, C)
	a = m.M
	q = b8
au:
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	x = Fn399(m, cb, b+68, -2147483647)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if x == 0 {
		goto f
	}
	a0 = 0
	Fn401(m, x, a0, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	a3 = m.G1
	Fn388(m, a3+35498, 5300, a3+2351)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = cc
	a9 = 0
	goto B
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 <= 1073741823 {
		goto am
	}
	r = d
	n = f
	goto m
H:
	b9 = m.Env.PyUnicode_Format(m, ac, C)
	a = m.M
	q = b9
	goto au
ap:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		j = p
		k = c
		l = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = p
	k = c
	l = ad
	goto b
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	c7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 6988
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + 30144
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, H+122397, b+48)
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
	Fn388(m, cg+6977, 5799, cg+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 6988
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 30144
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, aj+122397, b+80)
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
	Fn388(m, aS+6977, 5804, aS+2351)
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
	cq = Fn524(m, l3, aH, b+104, ar, b+120, l2, G, cp+6988, ar)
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
	cl = Fn524(m, l3, aH, b+104, ao, b+120, l2, G, ck+6988, ao)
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
	Fn388(m, b3+6977, ad, b3+2351)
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
	bi = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[21])))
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
	q = Fn590(m, i, j, br)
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
	r = Fn885(m, q, aR)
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
	Fn388(m, bO+6977, 5804, bO+2351)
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
	c0 = Fn553(m)
	a = m.M
	if c0 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bG = m.G1
	if h != 0 {
		goto an
	}
	bH = 30144
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG + bH
	c1 = m.G25
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, bG+59132, b+32)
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
	cD = m.Env.PyErr_Format(m, cC, cA+122481, b)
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
	a2 = 30144
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1 + a2
	cE = m.G25
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, a1+59132, b+16)
	a = m.M
	aD = aw
	aE = a0
	goto p
au:
	a2 = 122975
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
	cJ = Fn556(m, cI)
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
	Fn388(m, bm+6977, 5805, bm+2351)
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
	K = Fn590(m, d, r, bA)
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
	bH = 122975
	goto ao
}
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bG
	cT = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 3518
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 30144
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, B+122397, c)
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
	Fn1370(m, bE+3487, 709, bE+2711)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O + 3518
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O + 30144
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, O+122397, c+32)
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
	at = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[24])))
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
	Fn1370(m, bt+3487, w, bt+2711)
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
	bN = Fn1495(m, l3, aj, c+56, W, c+72, l2, A, bM+3518, W)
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
	bI = Fn1495(m, l3, aj, c+56, T, c+72, l2, A, bH+3518, T)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[25])))
	ah = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[26])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[27])))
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
	b6 = Fn1392(m, aI, b5)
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
	aT = Fn1373(m, ah)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[28])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[29])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[29])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[30])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[31])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[29])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[30])))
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
func Fn2928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	cN = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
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
	bE = Fn2868(m, l3, l1+l2<<2, b+56, b+72, ah, P, bD+102489)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 122975
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, L+122397, b+32)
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
	Fn2373(m, bA+101456, 365, bA+2228)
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
	Fn2373(m, bn+101456, c, bn+2228)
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
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[34])))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[36])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	U = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122975
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, B+122397, b)
	a = m.M
	goto e
t:
	ay = Fn2376(m, U)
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
	aC = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[38])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[39])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[40])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[41])))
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
	u = Fn2369(m, cl, b+60, -2147483647)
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
	Fn2408(m, u, Y, Y, Y)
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
	aY = Fn2376(m, Z)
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
	cx = m.Env.Py_EnterRecursiveCall(m, cw+19140)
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
	m.Env.PyErr_SetString(m, cB, cz+55227)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[42])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[43])))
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
func Fn3230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, br, b, bs, N, O, U, bt, bu, v, G, bv, bw, bx, H, V int32
	var c, by, W, bz, X, bA, I, bB, bC, bD, Y, Z, bE, g, aa, ab int32
	var ac, bF, bG, i, ad, P, ae, af, ag, bH, bI, bJ, bK, ah, ai, aj int32
	var ak, al, bL, Q, bM, z, am, an, bN, bO, bP, ao, bQ, ap, bR, aq int32
	var bS, bT, h, bU, bV, bW, bX, ar, as, at, au, av, bY, R, bZ, A int32
	var aw, ax, b0, b1, b2, ay, b3, az, b4, aA, b5, b6, w, aB, aC, b7 int32
	var aD, b8, J, b9, j, aE, aF, ca, cb, cc, aG, aH, aI, cd, ce, cf int32
	var aJ, k, cg, aK, ch, aL, ci, cj, l, aM, aN, ck, aO, cl, aP, cm int32
	var cn, B, aQ, aR, n, co, aS, cp, aT, cq, cr, o, aU, aV, cs, aW int32
	var ct, aX, cu, cv, C, aY, aZ, p, cw, a0, cx, a1, cy, cz, q, a2 int32
	var a3, cA, a4, cB, a5, cC, cD, D, a6, a7, r, cE, a8, cF, a9, cG int32
	var cH, s, ba, bb, cI, bc, cJ, bd, cK, cL, E, x, y, be, bf, bg int32
	var bh, K, L, t, u, bi, bj, bk, bl, d, bm, S, bn, e, f, bo int32
	var bp, bq, F int32
	var cM int64
	_, _ = bx, bD
	T = 0
	br = m.G0
	b = br - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	bs = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	if l3 == T {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 20064
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 122975
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+122397, b)
	a = m.M
c:
	bq = m.G1
	Fn3107(m, bq+20036, 161, bq+1859)
	a = m.M
	F = 0
e:
	m.G0 = b + 64
	return F
l:
	aa = 174
	if g == 0 {
		d = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
F:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	i = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto h
	}
	P = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		af = P
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae
G:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if i == 0 {
		d = aa
		goto a
	}
	bH = m.G31
	if i == bH {
		goto m
	}
	bI = m.G30
	if i == bI {
		goto m
	}
	bJ = m.G5
	if i != bJ {
		goto H
	}
m:
	bK = m.G31
	ai = base.B2i32(i == bK)
I:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ai != 0 {
		goto J
	}
	al = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[47])))
	Q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[48])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bL, Q, bM)
	a = m.M
	if z == 0 {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		r = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
	r = z
o:
	cE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[49])))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a9 == 0 {
		goto L
	}
	cG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, r, a8)
	a = m.M
	s = cG
M:
	if s != 0 {
		goto N
	}
	t = r
	u = 175
d:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		d = u
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		d = u
		goto a
	}
	bk = t
	bl = u
O:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	d = bl
a:
	bm = m.G1
	Fn3107(m, bm+20036, d, bm+1859)
	a = m.M
	S = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn == S {
		F = S
		goto e
	}
	e = bn
	f = S
b:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		F = f
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		F = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = f
	goto e
P:
	bE = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	g = bE
	goto l
Q:
	if v == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
i:
	by = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[45])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if X == 0 {
		goto P
	}
	bA = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	g = bA
	goto l
j:
	if l2 != 1 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	c = H
	goto i
k:
	bt = m.G1
	bu = Fn3208(m, l3, l1+l2<<2, b+56, b+52, l2, N, bt+20064)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu < 0 {
		goto Q
	}
	if l2 != 0 {
		c = v
		goto i
	}
	if v != 0 {
		c = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 20064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 122975
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, G+122397, b+32)
	a = m.M
	goto c
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto k
H:
	ah = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto I
	}
	t = i
	u = 174
	goto d
f:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = c
	f = L
	goto b
T:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		e = c
		f = E
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		e = c
		f = E
		goto b
	}
	K = s
	L = E
	goto f
g:
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		d = y
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		d = y
		goto a
	}
	bk = x
	bl = y
	goto O
J:
	bQ = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[50])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aq == 0 {
		goto U
	}
	bS = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	h = bS
V:
	if h != 0 {
		goto W
	}
	d = 176
	goto a
K:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, an, bO)
	a = m.M
	if bP != 0 {
		goto X
	}
	d = 175
	goto a
p:
	ao = Fn3110(m, Q)
	a = m.M
	if ao != 0 {
		r = ao
		goto o
	}
	d = 175
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
U:
	bT = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	h = bT
	goto V
W:
	bU = m.G31
	if h == bU {
		goto q
	}
	bV = m.G30
	if h == bV {
		goto q
	}
	bW = m.G5
	if h != bW {
		goto Y
	}
q:
	bX = m.G31
	as = base.B2i32(h == bX)
Z:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if as == 0 {
		goto aa
	}
	av = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[47])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[48])))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bY, R, bZ)
	a = m.M
	if A == 0 {
		goto ab
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		p = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aw + 1
	p = A
s:
	cw = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[49])))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a1 == 0 {
		goto ac
	}
	cy = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, p, a0)
	a = m.M
	q = cy
ad:
	if q != 0 {
		goto ae
	}
	t = p
	u = 177
	goto d
Y:
	ar = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ar {
		as = ar
		goto Z
	}
	t = h
	u = 176
	goto d
aa:
	b3 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[51])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aA == 0 {
		goto af
	}
	b5 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	w = b5
ag:
	if w != 0 {
		goto ah
	}
	d = 178
	goto a
ab:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto t
	}
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, ax, b1)
	a = m.M
	if b2 != 0 {
		goto ai
	}
	d = 177
	goto a
t:
	ay = Fn3110(m, R)
	a = m.M
	if ay != 0 {
		p = ay
		goto s
	}
	d = 177
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
af:
	b6 = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	w = b6
	goto ag
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	b7 = m.G5
	aD = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[47])))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[48])))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b8, J, b9)
	a = m.M
	if w == b7 {
		goto aj
	}
	if j == 0 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		n = j
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aE + 1
	n = j
v:
	co = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[49])))
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aT == 0 {
		goto al
	}
	cq = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, n, aS)
	a = m.M
	o = cq
am:
	if o != 0 {
		goto an
	}
	t = n
	u = 179
	goto d
aj:
	if j == 0 {
		goto ao
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		k = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aH + 1
	k = j
w:
	cg = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[49])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aL == 0 {
		goto ap
	}
	ci = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	l = ci
aq:
	if l != 0 {
		goto ar
	}
	t = k
	u = 181
	goto d
ak:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto x
	}
	ca = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aF, cb)
	a = m.M
	if cc != 0 {
		goto as
	}
	d = 179
	goto a
x:
	aG = Fn3110(m, J)
	a = m.M
	if aG != 0 {
		n = aG
		goto v
	}
	d = 179
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ao:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto y
	}
	cd = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aI, ce)
	a = m.M
	if cf != 0 {
		goto at
	}
	d = 181
	goto a
y:
	aJ = Fn3110(m, J)
	a = m.M
	if aJ != 0 {
		k = aJ
		goto w
	}
	d = 181
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ap:
	cj = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	l = cj
	goto aq
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	ck = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[52])))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aP == 0 {
		goto au
	}
	cm = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, aO)
	a = m.M
	B = cm
av:
	if B != 0 {
		goto aw
	}
	x = l
	y = 181
	goto g
au:
	cn = m.Env.PyObject_GetAttr(m, l, aO)
	a = m.M
	B = cn
	goto av
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		e = c
		f = B
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		e = c
		f = B
		goto b
	}
	K = l
	L = B
	goto f
al:
	cr = m.Env.PyObject_GetAttr(m, n, aS)
	a = m.M
	o = cr
	goto am
an:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[53])))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aX == 0 {
		goto ax
	}
	cu = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, aW)
	a = m.M
	C = cu
ay:
	if C != 0 {
		goto az
	}
	x = o
	y = 179
	goto g
ax:
	cv = m.Env.PyObject_GetAttr(m, o, aW)
	a = m.M
	C = cv
	goto ay
az:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		e = c
		f = C
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ == 0 {
		K = o
		L = C
		goto f
	}
	e = c
	f = C
	goto b
ac:
	cz = m.Env.PyObject_GetAttr(m, p, a0)
	a = m.M
	q = cz
	goto ad
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cA = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[54])))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a5 == 0 {
		goto aA
	}
	cC = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, q, a4)
	a = m.M
	D = cC
aB:
	if D != 0 {
		goto aC
	}
	x = q
	y = 177
	goto g
aA:
	cD = m.Env.PyObject_GetAttr(m, q, a4)
	a = m.M
	D = cD
	goto aB
aC:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		e = c
		f = D
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 == 0 {
		K = q
		L = D
		goto f
	}
	e = c
	f = D
	goto b
L:
	cH = m.Env.PyObject_GetAttr(m, r, a8)
	a = m.M
	s = cH
	goto M
N:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	cI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[55])))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bd == 0 {
		goto aD
	}
	cK = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, s, bc)
	a = m.M
	E = cK
aE:
	if E != 0 {
		goto T
	}
	x = s
	y = 175
	goto g
aD:
	cL = m.Env.PyObject_GetAttr(m, s, bc)
	a = m.M
	E = cL
	goto aE
}
func Fn3343(m *base.Module, l0 int32) int32 {
	a := m.M
	var bw, d, bx, ac, by, bz, bA, ad, ae, z, F, af, ag, ah, ai, aj int32
	var ak, G, bB, bC, bD, bE, H, al, I, am, bF, an, J, bG, ao, bH int32
	var ap, aq, ar, as, K, at, au, L, A, N, O, av, bI, aw, ax, B int32
	var bJ, C, bK, ay, az, aA, aB, P, aC, Q, bL, bM, bN, aD, bO, aE int32
	var v, aF, aG, aH, aI, bP, bQ, aJ, bR, bS, bT, bU, R, bV, bW, bX int32
	var bY, S, bZ, b0, aK, b1, b2, p, aL, b3, i, b4, aM, b5, T, b6 int32
	var k, aN, b7, aO, q, b8, b9, ca, aP, aQ, aR, aS, aT, cb, U, cc int32
	var l, aU, cd, aV, r, ce, cf, cg, aW, aX, aY, aZ, a0, ch, V, ci int32
	var n, a1, cj, a2, s, ck, cl, cm, a3, a4, a5, a6, W, cn, co, cp int32
	var o, a7, cq, a8, t, cr, cs, ct, a9, ba, bb, bc, e, bd, X, be int32
	var cu, cv, cw, bf, cx, cy, cz, D, cA, cB, cC, cD, j, cE, w, bg int32
	var cF, cG, cH, bh, bi, u, bj, cI, cJ, cK, bk, bl, Y, Z, f, g int32
	var h, bm, bn, x, y, bo, bp, bq, b, c, cL, br, cM, cN, aa, bs int32
	var E, cO, bt, bu, cP, cQ, cR, cS, cT, cU, bv, ab int32
	_, _ = bF, cE
	bw = m.G0
	d = bw - 256
	m.G0 = d
	bx = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[56])))
	if ac == 0 {
		goto u
	}
	if ac != l0 {
		goto v
	}
	ab = 0
g:
	m.G0 = d + 256
	return ab
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
w:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[56]))) = l0
	z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[57]))) = z
	F = 0
	if z != 0 {
		goto x
	}
	b = F
	c = 1
a:
	cL = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[56])))
	if br == 0 {
		goto y
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[57])))
	if b^1|base.B2i32(cN == 0) != 0 {
		E = br
		goto z
	}
	aa = m.G1
	Fn3350(m, aa+25713, c, aa+1556)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
	if bs == 0 {
		goto b
	}
	E = bs
z:
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[56]))) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[56])))
	if cU != 0 {
		goto A
	}
	bv = -1
B:
	ab = bv
	goto g
v:
	by = m.G1
	bz = m.G6
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+118904)
	a = m.M
	ab = -1
	goto g
x:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
C:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58]))) = ah
	if ah == 0 {
		b = F
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[59]))) = aj
	if aj == 0 {
		b = F
		c = 1
		goto a
	}
	ak = 0
	G = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	bC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	bD = m.Env.PyObject_SetAttrString(m, bB, G+104043, bC)
	a = m.M
	if !(ak <= bD) {
		b = ak
		c = 1
		goto a
	}
	bE = m.G7
	H = *(*int32)(unsafe.Add(a, uint32(bE)))
	if H&-65536 == 51314688 {
		goto D
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(H) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(H)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I + 25718
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I + 60639
	am = d + 48
	bF = m.Env.PyOS_snprintf(m, am, int32(200), I+90976, d+al)
	a = m.M
	an = 1
	J = 0
	bG = m.Env.PyErr_WarnEx(m, J, am, an)
	a = m.M
	if bG < J {
		b = J
		c = an
		goto a
	}
D:
	ao = 0
	bH = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[60]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+122975, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	K = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+122975, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[62]))) = au
	if au == K {
		b = K
		c = 1
		goto a
	}
	L = 0
	A = L
	N = L
	O = L
E:
	av = m.G1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(av+303024+A))))
	aw = bI & 63
	ax = 0
	B = m.Env.PyUnicode_DecodeUTF8(m, av+303152+N, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	if B == ax {
		C = B
		goto h
	}
	if uint32(O) < 5 {
		C = B
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	C = bJ
h:
	if C != 0 {
		goto F
	}
	b = 0
	c = 1
	goto a
G:
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+303152+ay, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[63]))) = aB
	P = 0
	aC = 1
	if aB == P {
		b = P
		c = aC
		goto a
	}
	Q = 68
H:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL+913876+Q)))
	bN = m.Env.PyObject_Hash(m, bM)
	a = m.M
	if bN == -1 {
		b = P
		c = aC
		goto a
	}
	aD = Q + 4
	if aD != 196 {
		Q = aD
		goto H
	}
	bO = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	aE = 1
	v = m.Env.PyTuple_Pack(m, aE, d)
	a = m.M
	if v == 0 {
		goto I
	}
	aF = m.G1
	aG = Fn3344(m, 0, aF+692368, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[64]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		aJ = aG
		goto J
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[64])))
	aJ = bQ
J:
	if aJ != 0 {
		goto i
	}
I:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto i
	}
	b = 1
	c = aE
	goto a
F:
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK+913876+A+68))) = C
	ay = N + aw
	az = O + 1
	if az != 31 {
		A = A + 4
		N = ay
		O = az
		goto E
	}
	goto G
i:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		goto d
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[65])))
	if bU == 0 {
		goto L
	}
	R = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[66])))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[67])))
	bY = m.Env.PyObject_SetAttr(m, bV, bW, bX)
	a = m.M
	if bY < 0 {
		goto d
	}
L:
	S = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if S == 0 {
		goto d
	}
	bZ = m.G1
	b0 = m.Env.PyDict_GetItemString(m, S, bZ+25718)
	a = m.M
	if b0 != 0 {
		goto M
	}
	aK = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[56])))
	b2 = m.Env.PyDict_SetItemString(m, S, aK+25718, b1)
	a = m.M
	if b2 < 0 {
		goto d
	}
M:
	p = m.G1
	aL = m.G9
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68]))) = aL
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69]))) = aL
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70]))) = p + 914064
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71]))) = p + 914040
	b3 = Fn3345(m)
	a = m.M
	if b3 < 0 {
		goto d
	}
	i = 1
	b4 = Fn3346(m)
	a = m.M
	if 0 <= b4 {
		goto N
	}
	b = i
	c = 1
	goto a
d:
	bq = 1
	b = bq
	c = bq
	goto a
N:
	aM = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b5
	T = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[73])))
	k = Fn3347(m, b6, d+48, T, T)
	a = m.M
	if k == 0 {
		b = i
		c = 3
		goto a
	}
	aN = 3
	b7 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[72])))
	q = Fn3348(m, k, aO)
	a = m.M
	if q == 0 {
		f = k
		g = aN
		h = T
		goto c
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[57])))
	ca = m.Env.PyDict_SetItem(m, b9, aO, q)
	a = m.M
	if 0 <= ca {
		goto O
	}
	f = k
	g = aN
	h = q
c:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if h == 0 {
		b = i
		c = g
		goto a
	}
	x = g
	y = h
k:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		b = i
		c = x
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		b = i
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	b = i
	c = x
	goto a
O:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aT = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cb
	U = 0
	cc = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
	l = Fn3347(m, cc, d+48, U, U)
	a = m.M
	if l == 0 {
		b = i
		c = 4
		goto a
	}
	aU = 4
	cd = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[74])))
	r = Fn3348(m, l, aV)
	a = m.M
	if r == 0 {
		f = l
		g = aU
		h = U
		goto c
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[57])))
	cg = m.Env.PyDict_SetItem(m, cf, aV, r)
	a = m.M
	if !(0 <= cg) {
		f = l
		g = aU
		h = r
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	a0 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ch
	V = 0
	ci = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[77])))
	n = Fn3347(m, ci, d+48, V, V)
	a = m.M
	if n == 0 {
		b = i
		c = 5
		goto a
	}
	a1 = 5
	cj = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[76])))
	s = Fn3348(m, n, a2)
	a = m.M
	if s == 0 {
		f = n
		g = a1
		h = V
		goto c
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[57])))
	cm = m.Env.PyDict_SetItem(m, cl, a2, s)
	a = m.M
	if !(0 <= cm) {
		f = n
		g = a1
		h = s
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	W = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[79])))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[80])))
	o = Fn3347(m, co, d+48, cp, 1)
	a = m.M
	if o == 0 {
		b = 1
		c = 7
		goto a
	}
	a7 = 7
	cq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[78])))
	t = Fn3348(m, o, a8)
	a = m.M
	if t == 0 {
		Y = o
		Z = a7
		goto e
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[57])))
	ct = m.Env.PyDict_SetItem(m, cs, a8, t)
	a = m.M
	if ct < 0 {
		f = o
		g = a7
		h = t
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto P
	}
	b = 1
	c = 10
	goto a
e:
	f = Y
	g = Z
	h = 0
	goto c
P:
	bd = 0
	X = 10
	be = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	cv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	cw = m.Env.PyDict_SetItem(m, e, cu, cv)
	a = m.M
	if cw < bd {
		f = e
		g = X
		h = bd
		goto c
	}
	bf = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[82])))
	cy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[83])))
	cz = m.Env.PyDict_SetItem(m, e, cx, cy)
	a = m.M
	if cz < 0 {
		Y = e
		Z = X
		goto e
	}
	D = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86])))
	j = Fn3349(m, cA, cB, cC, cD)
	a = m.M
	if j == 0 {
		Y = e
		Z = X
		goto e
	}
	cE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = e
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	bg = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[57])))
	cG = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
	cH = m.Env.PyDict_SetItem(m, cF, cG, j)
	a = m.M
	if !(0 <= cH) {
		x = 10
		y = j
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		goto d
	}
	bj = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[57])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[87])))
	cK = m.Env.PyDict_SetItem(m, cI, cJ, u)
	a = m.M
	if !(0 <= cK) {
		x = 1
		y = u
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
y:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto b
	}
	cQ = m.G1
	cR = m.G3
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+25713)
	a = m.M
	goto b
A:
	bv = 0
	goto B
}
func Fn4261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cE = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 88225
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122975
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, D+122397, b)
	a = m.M
e:
	bt = m.G1
	Fn3995(m, bt+88186, 297, bt+2258)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[89])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[90])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[91])))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[92])))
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
	c = Fn3987(m, u, aE, aF)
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	bg = 299
	cC = m.G6
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	x = Fn3987(m, cD, b+60, -2147483647)
	a = m.M
	if x == bf {
		k = bg
		goto b
	}
	bh = 0
	Fn4028(m, x, bh, bh)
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
	Fn3995(m, bq+88186, k, bq+2258)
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
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[94])))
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
	bx = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, K, bw+88225)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 88225
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122975
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, B+122397, b+32)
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
	az = Fn3998(m, O)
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
	cl = Fn4262(m, d, c)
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
	cq = Fn4264(m, d, c)
	a = m.M
	e = cq
	goto a
ar:
	cm = m.G38
	if a2 != cm {
		goto f
	}
	cn = Fn4263(m, d, c)
	a = m.M
	e = cn
	goto a
as:
	cr = m.G37
	if a3 != cr {
		goto f
	}
	cs = Fn4265(m, d, c)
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
func Fn4681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bY, b, av, n, bZ, ag, b0, N, aw, ax, b1, b2, b3, ay, k, b4 int32
	var az, b5, aA, b6, b7, e, aB, aC, aD, O, aE, b8, b9, ca, cb, aF int32
	var cc, aG, cd, ce, g, p, P, aH, cf, cg, ch, ci, aI, cj, aJ, ck int32
	var cl, c, Q, R, aK, cm, cn, co, cp, aL, cq, aM, cr, cs, d, aN int32
	var aO, S, aP, ct, cu, cv, cw, aQ, cx, aR, cy, cz, f, T, aS, cA int32
	var cB, cC, cD, aT, cE, aU, cF, cG, h, U, aV, cH, cI, cJ, cK, aW int32
	var cL, aX, cM, cN, i, V, aY, cO, cP, cQ, cR, aZ, cS, a0, cT, cU int32
	var l, W, a1, cV, cW, cX, cY, a2, cZ, a3, c0, c1, q, c2, c3, ah int32
	var ai, a4, a5, a6, a7, L, a8, j, a9, c4, r, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, bA, bB, bC, bD, s, o, t, u, v, w, x, y, z, A, B int32
	var bE, bF, X, Y, Z, aa, ab, ac, ad, ae, af, bG, bH, C, D, E int32
	var F, G, H, I, J, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, K, bW, bX int32
	_, _, _, _, _, _, _, _ = ca, ch, co, cv, cC, cJ, cQ, cX
	bY = m.G0
	b = bY - 176
	m.G0 = b
	av = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	ag = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[96])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ag, b0)
	a = m.M
	if N == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		k = N
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
	k = N
l:
	b4 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[97])))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aA == 0 {
		goto E
	}
	b6 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, k, az)
	a = m.M
	e = b6
F:
	aB = 98
	if e != 0 {
		goto G
	}
	bB = k
	bC = 0
	bD = aB
H:
	s = 0
	o = bB
	t = bC
	u = bD
	v = s
	w = s
	x = s
	y = s
	z = s
	A = s
	B = s
b:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if t == 0 {
		C = u
		D = v
		E = w
		F = x
		G = y
		H = z
		I = A
		J = B
		goto c
	}
	X = t
	Y = u
	Z = v
	aa = w
	ab = x
	ac = y
	ad = z
	ae = A
	af = B
I:
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		C = Y
		D = Z
		E = aa
		F = ab
		G = ac
		H = ad
		I = ae
		J = af
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		C = Y
		D = Z
		E = aa
		F = ab
		G = ac
		H = ad
		I = ae
		J = af
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	C = Y
	D = Z
	E = aa
	F = ab
	G = ac
	H = ad
	I = ae
	J = af
c:
	if D == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
d:
	if E == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	if J == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	if I == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	if H == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if G == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if F == 0 {
		K = C
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		K = C
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		K = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	K = C
a:
	bW = m.G1
	Fn4407(m, bW+93167, K, bW+2539)
	a = m.M
	bX = 0
J:
	m.G0 = b + 176
	return bX
D:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto n
	}
	b1 = m.G11
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, ax, b2)
	a = m.M
	if b3 != 0 {
		goto K
	}
	K = 98
	goto a
n:
	ay = Fn4410(m, ag)
	a = m.M
	if ay != 0 {
		k = ay
		goto l
	}
	K = 98
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
E:
	b7 = m.Env.PyObject_GetAttr(m, k, az)
	a = m.M
	e = b7
	goto F
G:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if O != 0 {
		goto L
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 66154
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, aE+76502, b)
	a = m.M
M:
	p = 0
	X = e
	Y = 99
	Z = p
	aa = p
	ab = p
	ac = p
	ad = p
	ae = p
	af = p
	goto I
N:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P != 0 {
		goto O
	}
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH + 66154
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aH+76502, b+16)
	a = m.M
	bB = g
	bC = e
	bD = 100
	goto H
L:
	cb = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[98])))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aG == 0 {
		goto P
	}
	cd = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, O, aF)
	a = m.M
	g = cd
Q:
	if g != 0 {
		goto N
	}
	goto M
P:
	ce = m.Env.PyObject_GetAttr(m, O, aF)
	a = m.M
	g = ce
	goto Q
O:
	ci = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[99])))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aJ == 0 {
		goto R
	}
	ck = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, P, aI)
	a = m.M
	c = ck
S:
	Q = 0
	if c != 0 {
		goto T
	}
	aN = 100
	aO = 0
U:
	aj = aN
	ak = aO
	al = 0
p:
	am = aj
	an = ak
	ao = al
	ap = 0
q:
	aq = am
	ar = an
	as = ao
	at = 0
	au = ap
r:
	bA = 0
	o = g
	t = e
	u = aq
	v = ar
	w = as
	x = Q
	y = bA
	z = bA
	A = at
	B = au
	goto b
R:
	cl = m.Env.PyObject_GetAttr(m, P, aI)
	a = m.M
	c = cl
	goto S
V:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S != 0 {
		goto W
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 66154
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, aP+76502, b+48)
	a = m.M
	aj = 102
	ak = c
	al = d
	goto p
T:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R != 0 {
		goto X
	}
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 66154
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, aK+76502, b+32)
	a = m.M
Y:
	aN = 101
	aO = c
	goto U
X:
	cp = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[100])))
	cq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aM == 0 {
		goto Z
	}
	cr = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, R, aL)
	a = m.M
	d = cr
aa:
	if d != 0 {
		goto V
	}
	goto Y
Z:
	cs = m.Env.PyObject_GetAttr(m, R, aL)
	a = m.M
	d = cs
	goto aa
W:
	cw = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[101])))
	cx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aR == 0 {
		goto ab
	}
	cy = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, S, aQ)
	a = m.M
	f = cy
ac:
	if f != 0 {
		goto ad
	}
	aj = 102
	ak = c
	al = d
	goto p
ab:
	cz = m.Env.PyObject_GetAttr(m, S, aQ)
	a = m.M
	f = cz
	goto ac
ad:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T == 0 {
		aS = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS + 66154
		cA = m.G15
		cB = *(*int32)(unsafe.Add(a, uint32(cA)))
		cC = m.Env.PyErr_Format(m, cB, aS+76502, b+64)
		a = m.M
		am = 103
		an = c
		ao = d
		ap = f
		goto q
	}
	cD = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[102])))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aU == 0 {
		goto ae
	}
	cF = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, T, aT)
	a = m.M
	h = cF
af:
	if h != 0 {
		goto ag
	}
	am = 103
	an = c
	ao = d
	ap = f
	goto q
ae:
	cG = m.Env.PyObject_GetAttr(m, T, aT)
	a = m.M
	h = cG
	goto af
ag:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == 0 {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV + 66154
		cH = m.G15
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		cJ = m.Env.PyErr_Format(m, cI, aV+76502, b+80)
		a = m.M
		aq = 104
		ar = c
		as = d
		at = h
		au = f
		goto r
	}
	cK = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[103])))
	cL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aX == 0 {
		goto ah
	}
	cM = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, U, aW)
	a = m.M
	i = cM
ai:
	if i != 0 {
		goto aj
	}
	aq = 104
	ar = c
	as = d
	at = h
	au = f
	goto r
ah:
	cN = m.Env.PyObject_GetAttr(m, U, aW)
	a = m.M
	i = cN
	goto ai
aj:
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if V != 0 {
		goto ak
	}
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY + 66154
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, aY+76502, b+96)
	a = m.M
al:
	o = g
	t = e
	u = 105
	v = c
	w = d
	x = Q
	y = 0
	z = i
	A = h
	B = f
	goto b
am:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W != 0 {
		goto an
	}
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1 + 66154
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, a1+76502, b+112)
	a = m.M
	o = g
	t = e
	u = 106
	v = c
	w = d
	x = Q
	y = l
	z = i
	A = h
	B = f
	goto b
ak:
	cR = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[104])))
	cS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a0 == 0 {
		goto ao
	}
	cT = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, V, aZ)
	a = m.M
	l = cT
ap:
	if l != 0 {
		goto am
	}
	goto al
ao:
	cU = m.Env.PyObject_GetAttr(m, V, aZ)
	a = m.M
	l = cU
	goto ap
an:
	cY = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[105])))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a3 == 0 {
		goto aq
	}
	c0 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, W, a2)
	a = m.M
	q = c0
ar:
	if q != 0 {
		goto as
	}
	o = g
	t = e
	u = 106
	v = c
	w = d
	x = Q
	y = l
	z = i
	A = h
	B = f
	goto b
aq:
	c1 = m.Env.PyObject_GetAttr(m, W, a2)
	a = m.M
	q = c1
	goto ar
as:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = m.G43
	if c2 == c3 {
		goto at
	}
	L = e
	a8 = b + 128 | 4
	j = 0
	a9 = -2147483641
au:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	c4 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[106])))
	if r == 0 {
		goto av
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ba + 1
aw:
	bb = m.Env.PyObject_Vectorcall(m, L, a8, a9, r)
	a = m.M
	if j == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if bb != 0 {
		bX = bb
		goto J
	}
	K = 98
	goto a
at:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	L = ah
	a8 = b + 128
	j = ai
	a9 = 8
	goto au
av:
	if j == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	o = g
	t = L
	u = aB
	v = c
	w = d
	x = q
	y = l
	z = i
	A = h
	B = f
	goto b
}
func Fn4741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4420(m, l0)
	a = m.M
	goto k
a:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == 0 {
		goto f
	}
	br = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, br+108381, b, br+2539)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[107])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[108])))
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
	m.Env.PyErr_SetString(m, by, bw+77816)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[102])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[102])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[103])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[103])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[104])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[104])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[109])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[109])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[95])))
	O = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[110])))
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
	av = Fn4410(m, O)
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
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[111])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[112])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[95])))
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[113])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[114])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115])))
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[116])))
	cA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	C = Fn4402(m, B+721756, S, cy, i, cz, cA, cB)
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
	E = Fn4403(m, D, aV, aW)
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
	a4 = Fn4677(m, l0, E, d+12)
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
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[112])))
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
	aN = Fn4410(m, R)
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
	be = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[107])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[118])))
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
func Fn6502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bD, b, bE, I, J, Y, bF, bG, i, E, bH, bI, bJ, F, Z int32
	var d, aa, bK, K, bL, v, ab, G, bM, bN, bO, ac, ad, ae, bP, bQ int32
	var bR, af, ag, e, bS, bT, L, N, ah, ai, aj, ak, al, w, o, am int32
	var an, j, ao, ap, aq, ar, bU, as, bV, at, bW, bX, au, av, aw, ax int32
	var bY, O, bZ, x, ay, az, b0, b1, b2, aA, f, b3, b4, P, Q, aB int32
	var aC, aD, aE, aF, y, p, aG, aH, k, aI, aJ, aK, aL, b5, aM, b6 int32
	var aN, b7, b8, aO, aP, aQ, aR, b9, R, ca, z, aS, aT, cb, cc, cd int32
	var aU, g, ce, cf, S, T, aV, aW, aX, aY, aZ, A, q, a0, a1, l int32
	var a2, a3, a4, a5, cg, a6, ch, a7, ci, cj, a8, a9, ba, bb, ck, U int32
	var cl, B, bc, bd, cm, cn, co, be, h, cp, cq, V, W, bf, bg, bh int32
	var bi, bj, C, r, bk, bl, n, bm, bn, bo, bp, cr, bq, cs, br, ct int32
	var cu, bs, bt, bu, bv, bw, bx, s, t, by, bz, c, bA, u, H, bB int32
	var bC, D int32
	var cv int64
	_, _ = bJ, bO
	X = 0
	bD = m.G0
	b = bD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bE = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	if l3 == X {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 122975
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, G+122397, b)
	a = m.M
b:
	ag = m.G1
	Fn6319(m, ag+101323, 195, ag+2662)
	a = m.M
	D = 0
c:
	m.G0 = b + 64
	return D
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		D = u
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		D = u
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		D = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	D = u
	goto c
a:
	bA = m.G1
	Fn6319(m, bA+101323, c, bA+2662)
	a = m.M
	u = 0
	goto d
e:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = m.G43
	if bS == bT {
		goto I
	}
	al = b + 60
	w = e
	o = 0
	am = -2147483648
J:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	j = Fn6312(m, w, al, am)
	a = m.M
	if o == an {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if j != 0 {
		goto K
	}
	c = 196
	goto a
L:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto o
	}
	bP = m.G11
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, ae, bQ)
	a = m.M
	if bR != 0 {
		goto M
	}
	c = 196
	goto a
N:
	if i == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	aa = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[120])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[121])))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bK, K, bL)
	a = m.M
	if v == 0 {
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		e = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ab + 1
	e = v
	goto e
l:
	if l2 != 1 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	d = F
	goto g
m:
	bF = m.G1
	bG = Fn6475(m, l3, l1+l2<<2, b+56, b+52, l2, I, bF+102489)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bG < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto g
	}
	if i != 0 {
		d = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 122975
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, E+122397, b+32)
	a = m.M
	goto b
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto m
o:
	af = Fn6322(m, K)
	a = m.M
	if af != 0 {
		e = af
		goto e
	}
	c = 196
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
I:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
R:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	al = b + 56
	w = L
	o = N
	am = 1
	goto J
K:
	bU = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[122])))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if at == 0 {
		goto S
	}
	bW = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, d, as, j)
	a = m.M
	au = bW
T:
	if 0 <= au {
		goto U
	}
	s = j
	t = 196
h:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		c = t
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = t
	goto a
S:
	bX = m.Env.PyObject_SetAttr(m, d, as, j)
	a = m.M
	au = bX
	goto T
U:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ax = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[120])))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[123])))
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bY, O, bZ)
	a = m.M
	if x == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		f = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
	f = x
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = m.G43
	if b3 == b4 {
		goto W
	}
	aF = b + 60
	y = f
	p = 0
	aG = -2147483648
X:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	k = Fn6312(m, y, aF, aG)
	a = m.M
	if p == aH {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if k != 0 {
		goto Y
	}
	c = 197
	goto a
V:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto t
	}
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, az, b1)
	a = m.M
	if b2 != 0 {
		goto Z
	}
	c = 197
	goto a
t:
	aA = Fn6322(m, O)
	a = m.M
	if aA != 0 {
		f = aA
		goto r
	}
	c = 197
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
W:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aF = b + 56
	y = P
	p = Q
	aG = 1
	goto X
Y:
	b5 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[124])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aN == 0 {
		goto ac
	}
	b7 = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, d, aM, k)
	a = m.M
	aO = b7
ad:
	if 0 <= aO {
		goto ae
	}
	s = k
	t = 197
	goto h
ac:
	b8 = m.Env.PyObject_SetAttr(m, d, aM, k)
	a = m.M
	aO = b8
	goto ad
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[120])))
	R = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[125])))
	ca = *(*int32)(unsafe.Add(a, uint32(R)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b9, R, ca)
	a = m.M
	if z == 0 {
		goto af
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		g = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aS + 1
	g = z
w:
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = m.G43
	if ce == cf {
		goto ag
	}
	aZ = b + 60
	A = g
	q = 0
	a0 = -2147483648
ah:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	l = Fn6312(m, A, aZ, a0)
	a = m.M
	if q == a1 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if l != 0 {
		goto ai
	}
	c = 198
	goto a
af:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto y
	}
	cb = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aT, cc)
	a = m.M
	if cd != 0 {
		goto aj
	}
	c = 198
	goto a
y:
	aU = Fn6322(m, R)
	a = m.M
	if aU != 0 {
		g = aU
		goto w
	}
	c = 198
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ag:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aZ = b + 56
	A = S
	q = T
	a0 = 1
	goto ah
ai:
	cg = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[126])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a7 == 0 {
		goto am
	}
	ci = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, d, a6, l)
	a = m.M
	a8 = ci
an:
	if 0 <= a8 {
		goto ao
	}
	s = l
	t = 198
	goto h
am:
	cj = m.Env.PyObject_SetAttr(m, d, a6, l)
	a = m.M
	a8 = cj
	goto an
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bb = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[120])))
	U = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[127])))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ck, U, cl)
	a = m.M
	if B == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		h = B
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bc + 1
	h = B
B:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cq = m.G43
	if cp == cq {
		goto aq
	}
	bj = b + 60
	C = h
	r = 0
	bk = -2147483648
ar:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	n = Fn6312(m, C, bj, bk)
	a = m.M
	if r == bl {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if n != 0 {
		goto as
	}
	c = 199
	goto a
ap:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto D
	}
	cm = m.G11
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, bd, cn)
	a = m.M
	if co != 0 {
		goto at
	}
	c = 199
	goto a
D:
	be = Fn6322(m, U)
	a = m.M
	if be != 0 {
		h = be
		goto B
	}
	c = 199
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aq:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bf + 1
au:
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
av:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bj = b + 56
	C = V
	r = W
	bk = 1
	goto ar
as:
	cr = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[128])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if br == 0 {
		goto aw
	}
	ct = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, d, bq, n)
	a = m.M
	bs = ct
ax:
	if 0 <= bs {
		goto ay
	}
	s = n
	t = 199
	goto h
aw:
	cu = m.Env.PyObject_SetAttr(m, d, bq, n)
	a = m.M
	bs = cu
	goto ax
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		u = bv
		goto d
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	u = bx
	goto d
}
func Fn6534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b2, b, b3, C, ao, T, ap, b4, b5, b6, b7, b8, D, b9, ca int32
	var cb, U, aq, V, i, cc, W, l, cd, ar, X, E, ce, cf, cg, as int32
	var Y, at, ch, n, f, g, F, au, ci, cj, ck, cl, av, cm, aw, cn int32
	var co, d, ax, ay, cp, G, cq, az, cr, aA, cs, ct, j, cu, H, cv int32
	var aB, cw, aC, cx, cy, p, aD, cz, cA, I, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, cB, cC, cD, cE int32
	var q, aW, Z, aX, aY, aZ, J, a0, a1, o, k, a2, t, a3, u, a4 int32
	var c, h, a5, cF, aa, cG, v, a6, a7, cH, cI, cJ, a8, e, cK, cL int32
	var cM, cN, a9, cO, ba, ab, bb, ac, ad, bc, bd, ae, be, cP, w, bf int32
	var af, ag, bg, cQ, bh, ah, r, cR, cS, cT, K, ai, bi, aj, bj, cU int32
	var bk, ak, bl, cV, bm, x, al, cW, L, bn, bo, cX, cY, N, bp, bq int32
	var br, bs, bt, bu, am, O, bv, bw, bx, by, P, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, y, z, A, bI, bJ, Q, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, s, R, bX, bY, S, bZ, b0, b1, B int32
	var cZ int64
	_, _, _, _, _ = cb, cg, ck, cE, cY
	an = 0
	b2 = m.G0
	b = b2 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	b3 = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	if l3 == an {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto B
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 83137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 122975
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, E+122397, b+32)
	a = m.M
b:
	b1 = m.G1
	Fn6319(m, b1+83093, 409, b1+2662)
	a = m.M
	B = 0
g:
	m.G0 = b + 112
	return B
C:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
D:
	F = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if F != 0 {
		goto T
	}
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 51498
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, au+76502, b)
	a = m.M
	o = 411
c:
	k = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = 0
	if k != 0 {
		goto U
	}
	a2 = 0
	c = a2
	h = a2
h:
	a5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[120])))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cF, aa, cG)
	a = m.M
	if v == 0 {
		goto V
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		e = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
	e = v
E:
	if c == e {
		L = 1
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+84))
	if -1 < cL {
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cM&64 == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if -1 < a9 {
		goto F
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if cO&64 == 0 {
		goto F
	}
	ba = 1
	if c == e {
		w = ba
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto W
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= bb {
		goto X
	}
	bf = 0
Y:
	L = bf
i:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if k == 0 {
		goto H
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cX == h {
		goto H
	}
	cY = m.Env.PyException_SetTraceback(m, k, h)
	a = m.M
H:
	N = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = k
	if N == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if L != 0 {
		goto Z
	}
	am = 0
	y = am
	z = am
	A = am
	bI = o
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = n
	if Q == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if y == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	if A == 0 {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto r
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	bW = m.G1
	Fn6319(m, bW+83093, bI, bW+2662)
	a = m.M
	s = 0
I:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		B = s
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		B = s
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		B = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = s
	goto g
ab:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
ad:
	ch = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	f = Y
	g = ch
	goto D
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(i)+92))
	W = cc
ae:
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
		goto af
	}
	cd = m.G5
	if l != cd {
		goto ab
	}
af:
	ar = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ar != 0 {
		W = ar
		goto ae
	}
	X = 0
	n = X
	f = X
	g = X
	goto D
B:
	if l2 != 1 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	goto t
Q:
	b6 = m.G1
	b7 = Fn6475(m, l3, ao, b+96, b+92, l2, C, b6+83137)
	a = m.M
	if b7 < 0 {
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b8 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D + 83137
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D + 122975
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, D+122397, b+64)
	a = m.M
	goto b
R:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	b4 = m.G1
	b5 = Fn6475(m, l3, ao, b+96, b+92, l2, C, b4+83137)
	a = m.M
	if 0 <= b5 {
		goto t
	}
	goto C
a:
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		s = bF
		goto I
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	s = bH
	goto I
u:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
T:
	cl = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[131])))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aw == 0 {
		goto ai
	}
	cn = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, F, av)
	a = m.M
	d = cn
aj:
	ax = 411
	if d == 0 {
		o = ax
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
ak:
	cp = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if G != 0 {
		goto al
	}
	aU = cp + 10804
	aV = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	cB = m.G1
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, cB+76502, b+16)
	a = m.M
	q = aV
J:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto v
	}
	Z = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		aY = Z
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX
an:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	J = 412
	if q == 0 {
		o = J
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		o = J
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		o = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	o = J
	goto c
ai:
	co = m.Env.PyObject_GetAttr(m, F, av)
	a = m.M
	d = co
	goto aj
al:
	cq = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[132])))
	cr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aA == 0 {
		goto ao
	}
	cs = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, G, az)
	a = m.M
	j = cs
ap:
	if j != 0 {
		goto aq
	}
	q = 0
	goto J
ao:
	ct = m.Env.PyObject_GetAttr(m, G, az)
	a = m.M
	j = ct
	goto ap
aq:
	cu = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if H == 0 {
		aU = cu + 51498
		aV = j
		goto am
	}
	cv = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[133])))
	cw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aC == 0 {
		goto ar
	}
	cx = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, H, aB)
	a = m.M
	p = cx
as:
	if p == 0 {
		q = j
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	aD = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	I = m.Env.PyObject_VectorcallMethod(m, cA, b+96, int32(-2147483644), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto K
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto L
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto M
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto N
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if I == 0 {
		o = ax
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aM {
		goto O
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aN
	if aN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if f == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if g == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT == 0 {
		goto u
	}
	goto a
ar:
	cy = m.Env.PyObject_GetAttr(m, H, aB)
	a = m.M
	p = cy
	goto as
U:
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
at:
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == 0 {
		c = t
		h = 0
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		c = t
		h = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a4 + 1
	c = t
	h = u
	goto h
V:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto au
	}
	cH = m.G11
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, a7, cI)
	a = m.M
	if cJ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a8 = Fn6322(m, aa)
	a = m.M
	if a8 != 0 {
		e = a8
		goto E
	}
av:
	y = c
	z = h
	A = k
	bI = 414
	goto aa
j:
	cW = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	L = cW
	goto i
F:
	if a9&67108864 == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= af {
		goto aw
	}
	al = 0
P:
	L = al
	goto i
d:
	bf = w
	goto Y
W:
	ae = c
ax:
	if ae == 0 {
		goto ay
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if be != e {
		ae = be
		goto ax
	}
	w = ba
	goto d
X:
	ac = ab + 16
	ad = bb + -1
az:
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	bd = base.B2i32(bc == e)
	if bc == e {
		w = bd
		goto d
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto az
	}
	w = bd
	goto d
ay:
	cP = m.G14
	w = base.B2i32(e == cP)
	goto d
aw:
	ag = e + 16
	bg = af
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c == cQ {
		goto aB
	}
	bh = bg + -1
	if bh != 0 {
		ag = ag + 4
		bg = bh
		goto aA
	}
	ah = 0
aC:
	r = *(*int32)(unsafe.Add(a, uint32(e+16+ah<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	if -1 < cS {
		goto e
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if cT&64 == 0 {
		goto e
	}
	K = 1
	if c == r {
		x = K
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ai == 0 {
		goto aD
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if bi < 1 {
		goto e
	}
	aj = ai + 16
	bj = bi
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cU == r {
		x = K
		goto f
	}
	bk = bj + -1
	if bk == 0 {
		goto e
	}
	aj = aj + 4
	bj = bk
	goto aE
aB:
	al = 1
	goto P
f:
	al = x
	goto P
aF:
	x = 0
	goto f
e:
	bm = ah + 1
	if bm != af {
		ah = bm
		goto aC
	}
	goto aF
aD:
	ak = c
aG:
	if ak == 0 {
		goto aH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+128))
	if bl != r {
		ak = bl
		goto aG
	}
	x = K
	goto f
aH:
	cV = m.G14
	if r == cV {
		x = K
		goto f
	}
	goto e
Z:
	O = *(*int32)(unsafe.Add(a, uint32(i)+88))
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = bv
	if O == bv {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	by = *(*int32)(unsafe.Add(a, uint32(i)+92))
	P = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = n
	if P == 0 {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cx = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81589
	b6 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	if -1 < l2 {
		goto H
	}
	aF = h + 7131
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if -1 < l2 {
		goto J
	}
	aG = h + 30144
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, h+122397, b)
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
	Fn6585(m, aR+81573, 296, aR+1461)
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
	cb = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[140])))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[141])))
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
	bv = Fn6577(m, t, bt, bu)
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
	Fn6585(m, bA+81573, c, bA+1461)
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
	bP = Fn6721(m, l3, l1+l2<<2, b+64, v, b+32|4, v, Q, bO+81589, v)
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
	w = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[139])))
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
	y = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[139])))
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
	aF = h + 6181
	goto I
J:
	aG = h + 122975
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	I = 322
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	p = Fn6577(m, cl, b+68, -2147483647)
	a = m.M
	if p == aW {
		c = I
		goto a
	}
	aa = 0
	Fn6620(m, p, aa, aa, aa)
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
	aV = Fn6588(m, Z)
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
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[140])))
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[141])))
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
	f = Fn6577(m, r, a7, a8)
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
	bk = Fn6577(m, s, bi, bj)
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
	a2 = Fn6588(m, ab)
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
func Fn9429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	cd = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 25297
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+122397, b)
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
	Fn8947(m, bz+25263, 1326, bz+918)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 25297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30144
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, G+122397, b+32)
	a = m.M
	goto f
a:
	aF = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[148])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[149])))
	if aG < 1 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b1 != 80 {
		goto A
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[149]))) = aI
	v = *(*int32)(unsafe.Add(a, uint32(aH+952004+aI<<2)+uint32(_consts[150])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	w = Fn9271(m, b5, b4+5629, b6, c, b7, b8, b9)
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
	bD = Fn9245(m, l3, l1+l2<<2, b+64, W, b+112, l2, R, bC+25297, W)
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
	Fn8947(m, aX+25263, 1326, aX+918)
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
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bD, b, d, e, bE, q, F, Z, aa, ao, ab, ap, ac, aq, bF int32
	var bG, ar, G, as, t, at, H, au, u, av, I, aw, v, ax, bH, ay int32
	var bI, az, w, aA, bJ, aB, bK, aC, x, aD, bL, J, aE, y, aF, bM int32
	var aG, bN, aH, z, aI, bO, aJ, bP, aK, A, aL, bQ, aM, bR, aN, B int32
	var bS, ad, bT, ae, bU, af, aO, ag, aP, ah, aQ, K, aR, L, aS, N int32
	var aT, bV, aU, bW, bX, bY, aV, bZ, b0, b1, O, aW, b2, r, b3, aX int32
	var b4, aY, b5, P, b6, b7, Q, b8, b9, ca, f, g, h, i, j, k int32
	var l, n, o, aZ, R, ai, aj, ak, a0, cb, a1, a2, S, cc, cd, a3 int32
	var a4, a5, a6, c, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, ce, C, cf, cg, ch, ci, cj, T, bk, bl, D, bm, bn, bo, bp int32
	var bq, br, p, al, U, bs, bt, bu, bv, bw, am, V, ck, cl, cm, W int32
	var an, X, bx, by, bz, bA, bB, bC, E int32
	var s, cn, co, cp, cq, cr, cs int64
	_, _, _ = ca, cc, cm
	Y = 0
	bD = m.G0
	b = bD - 176
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == Y {
		E = Y
		goto b
	}
	e = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	cn = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	F = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < F {
		W = F
		goto d
	}
	if Z == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 54412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30144
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, Q+122397, b)
	a = m.M
	W = 0
d:
	an = W
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+128+an)))
	if X == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
e:
	bz = an + 4
	if bz != 48 {
		an = bz
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bC = m.G1
	Fn8947(m, bC+54378, 1759, bC+918)
	a = m.M
	E = Y
b:
	m.G0 = b + 176
	return E
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 54412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 30144
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, V+122397, b+32)
	a = m.M
	W = F
	goto d
a:
	aZ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[164])))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[165])))
	if a0 < 1 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cb != 72 {
		goto n
	}
	a1 = m.G1
	a2 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[165]))) = a2
	S = *(*int32)(unsafe.Add(a, uint32(a1+952004+a2<<2)+uint32(_consts[166])))
	base.MemoryFill(m, S, int32(0), int32(72))
	cc = m.Env.PyObject_Init(m, S, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, S)
	a = m.M
	c = S
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a7 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7 + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a8 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a9 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a9 + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ba + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bc + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bh + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bi + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
G:
	ce = m.G2
	C = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[167])))
	ch = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[169])))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[155])))
	T = Fn9271(m, cf, ce+5638, cg, c, ch, ci, cj)
	a = m.M
	if T == 0 {
		D = c
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		p = T
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl == 0 {
		bq = T
		br = c
		goto o
	}
	p = T
c:
	al = 0
H:
	U = *(*int32)(unsafe.Add(a, uint32(b+128+al)))
	if U == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	bu = al + 4
	if bu != 48 {
		al = bu
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		E = p
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		E = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = p
	goto b
i:
	if l2 != 3 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aO {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aO + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aP {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aR {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aR + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aT {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	bV = m.G30
	aU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aU {
		goto O
	}
	bW = m.G30
	*(*int32)(unsafe.Add(a, uint32(bW))) = aU + 1
O:
	bX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bX
	bY = m.G31
	aV = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aV {
		goto P
	}
	bZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aV + 1
P:
	b0 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b0
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[163])))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	b2 = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b2)))
	if r < 1073741824 {
		goto R
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
S:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
p:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	b6 = m.G30
	b7 = m.G31
	f = L
	g = P
	h = K
	i = O
	j = N
	k = b6
	l = b7
	n = P
	o = P
	goto a
j:
	bF = m.G1
	bG = Fn9245(m, l3, l1+l2<<2, b+64, d, b+128, l2, Z, bF+54412, 1)
	a = m.M
	if bG < 0 {
		W = F
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ar != 0 {
		t = ar
		goto T
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	t = G
T:
	at = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if at != 0 {
		u = at
		goto V
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = au + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	u = H
V:
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if av != 0 {
		v = av
		goto X
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	v = I
X:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ax != 0 {
		w = ax
		goto Z
	}
	bH = m.G30
	ay = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ay {
		goto aa
	}
	bI = m.G30
	*(*int32)(unsafe.Add(a, uint32(bI))) = ay + 1
aa:
	az = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	w = az
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aA != 0 {
		x = aA
		goto ab
	}
	bJ = m.G31
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aB {
		goto ac
	}
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(bK))) = aB + 1
ac:
	aC = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC
	x = aC
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aD != 0 {
		y = aD
		goto ad
	}
	bL = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[163])))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aE + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	y = J
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aF != 0 {
		z = aF
		goto af
	}
	bM = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aG {
		goto ag
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aG + 1
ag:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	z = aH
af:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aI != 0 {
		A = aI
		goto ah
	}
	bO = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aJ {
		goto ai
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aJ + 1
ai:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	A = aK
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aL != 0 {
		B = aL
		goto aj
	}
	bQ = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aM {
		goto ak
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM + 1
ak:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	B = aN
aj:
	if 2 < uint32(l2) {
		f = u
		g = B
		h = t
		i = y
		j = v
		k = w
		l = x
		n = z
		o = A
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bS != 0 {
		goto al
	}
	am = l2
	goto f
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aq + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	goto k
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	goto l
al:
	ad = l2 + 1
	if ad == 3 {
		f = u
		g = B
		h = t
		i = y
		j = v
		k = w
		l = x
		n = z
		o = A
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+128+ad<<2)))
	if bT == 0 {
		am = ad
		goto f
	}
	ae = l2 + 2
	if ae == 3 {
		f = u
		g = B
		h = t
		i = y
		j = v
		k = w
		l = x
		n = z
		o = A
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+128+ae<<2)))
	if bU == 0 {
		am = ae
		goto f
	}
	f = u
	g = B
	h = t
	i = y
	j = v
	k = w
	l = x
	n = z
	o = A
	goto a
ap:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = r + 2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	if 1073741821 < r {
		goto p
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = r + 3
	goto p
R:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	if r != 1073741823 {
		goto ap
	}
	goto S
o:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	p = bq
	goto c
g:
	bm = m.G1
	Fn8947(m, bm+54378, 1759, bm+918)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		p = 0
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	bp = 0
	if bo != 0 {
		p = bp
		goto c
	}
	bq = bp
	br = D
	goto o
n:
	cd = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a3 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a3 != 0 {
		c = a3
		goto t
	}
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		D = a4
		goto g
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	D = a6
	goto g
}
func Fn9750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, aS, b, e, aT, aU, I, aV, aW, aX, aY, J, v, aZ, K, a0 int32
	var a1, l, L, N, a2, p, a3, q, a4, O, a5, a6, w, a7, P, a8 int32
	var a9, f, Q, R, S, ba, bb, T, U, x, V, W, X, bc, Y, y int32
	var bd, Z, be, bf, g, aa, ab, bg, bh, bi, r, ac, z, ad, ae, af int32
	var ag, ah, bj, ai, bk, s, aj, ak, al, A, am, bl, an, B, bm, ao int32
	var bn, bo, n, k, ap, bp, aq, C, bq, ar, br, bs, o, as, at, bt int32
	var bu, au, D, bv, av, bw, bx, h, aw, ax, by, bz, bA, t, ay, E int32
	var az, aA, aB, aC, aD, bB, bC, bD, bE, bF, bG, aE, aF, bH, bI, aG int32
	var F, bJ, aH, bK, bL, i, aI, aJ, bM, bN, bO, u, aK, G, aL, aM int32
	var aN, aO, aP, H, bP, bQ, bR, bS, bT, bU, c, d, bV, aQ, bW, aR int32
	j = 0
	aS = m.G0
	b = aS - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aT {
	case 0:
		goto r
	case 1:
		goto s
	default:
		aR = j
	}
t:
	m.G0 = b + 48
	return aR
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = bW
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9587(m, l0)
	a = m.M
	goto l
a:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bV == 0 {
		goto b
	}
	aQ = m.G1
	Fn9739(m)
	a = m.M
	Fn9575(m, aQ+13872, d, aQ+1036)
	a = m.M
	goto b
c:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9692(m, k, bP, bQ, bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9553(m, bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9553(m, bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9553(m, bU)
	a = m.M
	c = k
	d = H
	goto a
u:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bH = m.G5
	if n == bH {
		goto d
	}
	bI = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[173])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aH == 0 {
		goto v
	}
	bK = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, F, aG)
	a = m.M
	i = bK
w:
	aI = 276
	if i == 0 {
		c = l1
		d = aI
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
x:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	u = m.Env.PyObject_VectorcallMethod(m, bO, b+12, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto e
	}
	G = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		aM = G
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL
y:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if u == 0 {
		c = l1
		d = aI
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	goto b
n:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn9741(m, k, b+28, b+24, b+20)
	a = m.M
	Fn9691(m, k, b+40, b+36, b+32)
	a = m.M
	bp = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[173])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ar == ap {
		goto z
	}
	br = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, C, aq)
	a = m.M
	o = br
A:
	if o != 0 {
		goto B
	}
	H = 275
	goto c
f:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[173])))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ao == am {
		goto C
	}
	bn = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, B, an)
	a = m.M
	n = bn
D:
	if n != 0 {
		goto u
	}
	c = l1
	d = 275
	goto a
s:
	if l2 == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < al {
		A = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	A = l2
	goto f
r:
	aU = m.G5
	if l2 == aU {
		goto E
	}
	I = 263
	if l2 == 0 {
		c = l1
		d = I
		goto a
	}
	aV = m.G1
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+77816)
	a = m.M
	c = l1
	d = I
	goto a
E:
	aY = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[170])))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if K == 0 {
		goto F
	}
	a0 = m.T0[K].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	l = a0
G:
	if l != 0 {
		goto H
	}
	c = l1
	d = 267
	goto a
F:
	a1 = m.Env.PyObject_GetAttr(m, v, J)
	a = m.M
	l = a1
	goto G
H:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	a2 = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if l == a2 {
		goto I
	}
	a4 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[170])))
	if q == 0 {
		goto J
	}
	a5 = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, O)
	a = m.M
	w = a5
K:
	if w != 0 {
		goto L
	}
	c = l1
	d = 268
	goto a
I:
	a7 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[171])))
	if q == 0 {
		goto M
	}
	a8 = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, P)
	a = m.M
	f = a8
N:
	Q = 270
	if f == 0 {
		c = l1
		d = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
O:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	T = m.Env.PyObject_VectorcallMethod(m, bb, b+12, int32(-2147483647), S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto g
	}
	x = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		W = x
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V
P:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if T == 0 {
		c = l1
		d = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	bc = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[173])))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Z == 0 {
		goto Q
	}
	be = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, y, Y)
	a = m.M
	g = be
R:
	aa = 271
	if g == 0 {
		c = l1
		d = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
S:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = m.Env.PyObject_VectorcallMethod(m, bi, b+12, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	z = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		ae = z
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad
T:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if r == 0 {
		c = l1
		d = aa
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = Fn9738(m, l0, bj, b+44)
	a = m.M
	if ai == 1 {
		goto U
	}
	if ai != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = bk
	goto f
J:
	a6 = m.Env.PyObject_GetAttr(m, p, O)
	a = m.M
	w = a6
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	goto b
M:
	a9 = m.Env.PyObject_GetAttr(m, p, P)
	a = m.M
	f = a9
	goto N
Q:
	bf = m.Env.PyObject_GetAttr(m, y, Y)
	a = m.M
	g = bf
	goto R
U:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
C:
	bo = m.Env.PyObject_GetAttr(m, B, an)
	a = m.M
	n = bo
	goto D
z:
	bs = m.Env.PyObject_GetAttr(m, C, aq)
	a = m.M
	o = bs
	goto A
B:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bt = m.G5
	if o == bt {
		goto j
	}
	bu = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[173])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if av == 0 {
		goto V
	}
	bw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, D, au)
	a = m.M
	h = bw
W:
	aw = 276
	if h == 0 {
		H = aw
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ax + 1
X:
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	t = m.Env.PyObject_VectorcallMethod(m, bA, b+12, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto k
	}
	E = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		aA = E
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto k
	}
	aA = az
Y:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if t == 0 {
		H = aw
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9692(m, k, bB, bC, bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9603(m, k, bE, bF, bG)
	a = m.M
	c = k
	d = 273
	goto a
V:
	bx = m.Env.PyObject_GetAttr(m, D, au)
	a = m.M
	h = bx
	goto W
v:
	bL = m.Env.PyObject_GetAttr(m, F, aG)
	a = m.M
	i = bL
	goto w
}
func Fn9753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, X, bx, t, Y, I, Z, J, aa, K, by, bz, L, ab, N int32
	var ac, u, bA, bB, bC, O, bD, bE, ad, P, Q, ae, bF, af, ag, R int32
	var i, j, bG, bH, bI, bJ, ah, p, c, v, bK, ai, bL, aj, bM, bN int32
	var d, ak, bO, bP, w, al, S, am, an, ao, ap, aq, bQ, ar, bR, as int32
	var bS, bT, bU, bV, at, bW, au, bX, av, bY, bZ, b0, b1, aw, b2, ax int32
	var b3, ay, b4, b5, b6, b7, az, k, aA, f, T, b8, aB, aC, U, aD int32
	var q, aE, V, aF, aG, aH, aI, g, h, W, b9, aJ, ca, aK, cb, cc int32
	var cd, ce, aL, cf, aM, cg, aN, ch, ci, cj, ck, aO, cl, aP, cm, aQ int32
	var cn, co, cp, cq, aR, aS, x, aT, aU, aV, aW, aX, aY, l, y, z int32
	var cr, cs, A, aZ, a0, a1, a2, a3, a4, a5, a6, n, a7, B, a8, a9 int32
	var ba, bb, bc, bd, C, be, bf, D, bg, bh, E, bi, bj, bk, bl, e int32
	var bm, o, bn, bo, bp, bq, r, F, ct, cu, cv, G, br, bs, H, bt int32
	var bu, bv, s int32
	var cw int64
	_, _, _ = bC, cs, cv
	bw = m.G0
	b = bw - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	cw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	if l3 == 0 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto t
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto u
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30144
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, u+122397, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	bv = m.G1
	Fn9575(m, bv+6260, 288, bv+1036)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30144
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, F+122397, b+32)
	a = m.M
	goto c
H:
	r = i + 2
	goto b
I:
	r = i + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	bK = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[178])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aj == v {
		goto J
	}
	bM = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = bM
K:
	if d == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	w = m.Env.PyObject_VectorcallMethod(m, bP, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto i
	}
	S = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		an = S
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am
M:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if w == 0 {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[171])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if as == 0 {
		goto N
	}
	bS = m.G5
	bT = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, bS)
	a = m.M
	at = bT
O:
	if 0 <= at {
		goto P
	}
	e = 292
a:
	bm = m.G1
	Fn9575(m, bm+6260, e, bm+1036)
	a = m.M
	o = 0
x:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if p == 0 {
		s = o
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		s = o
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		s = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = o
	goto e
z:
	ad = (2 - l2) & 3
	if ad == 0 {
		R = l2
		goto Q
	}
	P = l2
	Q = b + 72 + l2<<2
	ae = ad
R:
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bF == 0 {
		r = P
		goto b
	}
	af = P + 1
	ag = ae + -1
	if ag != 0 {
		P = af
		Q = Q + 4
		ae = ag
		goto R
	}
	R = af
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = R
	j = b + 72 + R<<2
S:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if bG == 0 {
		r = i
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bH != 0 {
		goto T
	}
	r = i + 1
	goto b
E:
	O = 0
	bD = m.G1
	bE = Fn9685(m, l3, Y, b+56, O, b+72, l2, t, bD+6504, O)
	a = m.M
	if bE < O {
		goto c
	}
	goto z
t:
	if l2 != 2 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto f
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = 0
	by = m.G1
	bz = Fn9685(m, l3, Y, b+56, K, b+72, l2, t, by+6504, K)
	a = m.M
	if bz < K {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
F:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto u
T:
	bI = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bI == 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bJ == 0 {
		goto I
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto S
	}
	goto f
J:
	bN = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bN
	goto K
A:
	Fn9691(m, k, b+92, b+88, b+84)
	a = m.M
	b9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[171])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aK == 0 {
		goto Y
	}
	cb = m.G5
	cc = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, cb)
	a = m.M
	aL = cc
Z:
	if 0 <= aL {
		goto aa
	}
	n = 292
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = W
	if B == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if C == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		e = n
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		e = n
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		e = n
		goto a
	}
	bk = n
	bl = E
ab:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	e = bk
	goto a
g:
	aI = 0
	g = aI
	h = aI
	W = T
	goto A
ac:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		o = aF
		goto x
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	o = aH
	goto x
v:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(k)+92))
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = T
	if f == T {
		goto ad
	}
	b8 = m.G5
	if f != b8 {
		goto ae
	}
ad:
	if f == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto g
N:
	bU = m.G5
	bV = m.Env.PyObject_SetAttr(m, c, ar, bU)
	a = m.M
	at = bV
	goto O
P:
	bW = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[180])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if av == 0 {
		goto af
	}
	bY = m.G5
	bZ = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, bY)
	a = m.M
	aw = bZ
ag:
	if 0 <= aw {
		goto ah
	}
	e = 293
	goto a
af:
	b0 = m.G5
	b1 = m.Env.PyObject_SetAttr(m, c, au, b0)
	a = m.M
	aw = b1
	goto ag
ah:
	b2 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[178])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if ay == 0 {
		goto ai
	}
	b4 = m.G5
	b5 = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, b4)
	a = m.M
	az = b5
aj:
	if 0 <= az {
		goto ac
	}
	e = 294
	goto a
ai:
	b6 = m.G5
	b7 = m.Env.PyObject_SetAttr(m, c, ax, b6)
	a = m.M
	az = b7
	goto aj
ae:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ak:
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q != 0 {
		goto al
	}
	V = 0
C:
	g = V
	h = U
	W = f
	goto A
al:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		V = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
	V = q
	goto C
Y:
	cd = m.G5
	ce = m.Env.PyObject_SetAttr(m, c, aJ, cd)
	a = m.M
	aL = ce
	goto Z
aa:
	cf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[180])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aN == 0 {
		goto am
	}
	ch = m.G5
	ci = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, ch)
	a = m.M
	aO = ci
an:
	if 0 <= aO {
		goto ao
	}
	n = 293
	goto B
am:
	cj = m.G5
	ck = m.Env.PyObject_SetAttr(m, c, aM, cj)
	a = m.M
	aO = ck
	goto an
ao:
	cl = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[178])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aQ == 0 {
		goto ap
	}
	cn = m.G5
	co = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, cn)
	a = m.M
	aR = co
aq:
	if 0 <= aR {
		goto ar
	}
	n = 294
	goto B
ap:
	cp = m.G5
	cq = m.Env.PyObject_SetAttr(m, c, aP, cp)
	a = m.M
	aR = cq
	goto aq
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = W
	if x == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if cr == l {
		goto D
	}
	cs = m.Env.PyException_SetTraceback(m, z, l)
	a = m.M
D:
	A = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = z
	if A == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	a3 = 290
	if l == 0 {
		e = a3
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		e = a3
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	a6 = 290
	if a5 != 0 {
		e = a6
		goto a
	}
	bk = a6
	bl = l
	goto ab
}
func Fn10955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, bF, b, w, R, S, ai, T, aj, U, ak, V, al, bG, bH, am int32
	var bI, an, bJ, ao, j, ap, bK, aq, bL, ar, k, as, bM, at, bN, au int32
	var l, av, bO, aw, bP, ax, n, bQ, W, bR, X, bS, x, ay, Y, Z int32
	var az, aa, aA, ab, aB, bT, aC, bU, aD, aE, bV, i, bW, aF, bX, aG int32
	var bY, y, o, bZ, aH, aI, b0, b1, b2, p, q, r, s, aJ, f, aK int32
	var b3, b4, b5, z, aL, aM, aN, aO, aP, b6, ac, b7, t, aQ, aR, b8 int32
	var b9, ca, aS, d, cb, cc, ad, ae, aT, aU, aV, aW, e, c, aX, aY int32
	var cd, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, af, a9, ba, h int32
	var bb, u, A, bc, bd, B, be, bf, C, bg, bh, D, bi, bj, E, bk int32
	var bl, F, bm, bn, G, bo, bp, ag, H, ce, cf, cg, I, bq, br, J int32
	var bs, bt, K, bu, bv, L, bw, bx, N, by, bz, O, bA, bB, P, bC int32
	var bD, bE, v int32
	var ah, ch, ci, cj, ck int64
	_, _, _ = bZ, b2, cg
	Q = 0
	bF = m.G0
	b = bF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	w = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	if l3 == Q {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7412
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	bZ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto K
	}
	aH = o + 6181
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	if l2 < 3 {
		goto M
	}
	aI = 4
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+122397, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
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
	Fn10781(m, bE+7309, 69, bE+884)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 7412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+122397, b+32)
	a = m.M
	goto e
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aK + 1
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	z = m.Env.PyObject_VectorcallMethod(m, b5, b+96, int32(-2147483646), int32(0))
	a = m.M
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
	if z != 0 {
		goto P
	}
	h = 71
a:
	bb = m.G1
	Fn10781(m, bb+7309, h, bb+884)
	a = m.M
	u = 0
Q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		v = u
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		v = u
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		v = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = u
	goto d
u:
	switch l2 + -3 {
	case 0:
		Y = Q
		goto A
	case 1:
		goto R
	default:
		goto J
	}
v:
	bG = m.G1
	bH = Fn10947(m, l3, l1+l2<<2, b+96, b+64, l2, R, bG+7412)
	a = m.M
	if bH < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am != 0 {
		j = am
		goto S
	}
	bI = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < an {
		goto T
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an + 1
T:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	j = ao
S:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ap != 0 {
		k = ap
		goto U
	}
	bK = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aq {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aq + 1
V:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	k = ar
U:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as != 0 {
		l = as
		goto W
	}
	bM = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < at {
		goto X
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = at + 1
X:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	l = au
W:
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av != 0 {
		n = av
		goto Y
	}
	bO = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aw {
		goto Z
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aw + 1
Z:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	n = ax
Y:
	if 2 < uint32(l2) {
		p = n
		q = j
		r = k
		s = l
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bQ != 0 {
		goto aa
	}
	ag = l2
	goto l
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	goto x
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto y
aa:
	W = l2 + 1
	if W == 3 {
		p = n
		q = j
		r = k
		s = l
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+64+W<<2)))
	if bR == 0 {
		ag = W
		goto l
	}
	X = l2 + 2
	if X == 3 {
		p = n
		q = j
		r = k
		s = l
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+64+X<<2)))
	if bS == 0 {
		ag = X
		goto l
	}
	p = n
	q = j
	r = k
	s = l
	goto b
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	if Y != 0 {
		aE = Y
		goto ai
	}
	bT = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aC {
		goto aj
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aC + 1
aj:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = aD
ai:
	bV = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(bV)))
	if i < 1073741824 {
		goto ak
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
al:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
B:
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	p = y
	q = aE
	r = y
	s = y
	goto b
R:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Y = x
	goto A
an:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	if 1073741821 < i {
		goto B
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = i + 3
	goto B
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	if i != 1073741823 {
		goto an
	}
	goto al
K:
	aH = o + 7131
	goto L
M:
	aI = 3
	goto N
P:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[186])))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[187])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b6, ac, b7)
	a = m.M
	if t == 0 {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		d = t
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
	d = t
D:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G43
	if cb == cc {
		goto ap
	}
	e = d
	c = 0
	aX = b + 96 | 4
	aY = -2147483642
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	cd = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[188])))
	if g == 0 {
		goto ar
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
as:
	a0 = m.Env.PyObject_Vectorcall(m, e, aX, aY, g)
	a = m.M
	if c == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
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
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if a0 != 0 {
		u = a0
		goto Q
	}
	h = 72
	goto a
ao:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto G
	}
	b8 = m.G11
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aR, b9)
	a = m.M
	if ca != 0 {
		goto at
	}
	h = 72
	goto a
G:
	aS = Fn10802(m, ac)
	a = m.M
	if aS != 0 {
		d = aS
		goto D
	}
	h = 72
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT + 1
au:
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU + 1
av:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	e = ad
	c = ae
	aX = b + 96
	aY = 7
	goto aq
ar:
	if c == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	af = 72
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		h = af
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		h = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = af
	goto a
}
func Fn11895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, S, bz, F, G, T, H, U, I, bA, bB, V, bC, W, bD int32
	var X, J, bE, u, bF, bG, bH, v, Y, Z, w, aa, K, L, ab, bI int32
	var ac, bJ, ad, o, bK, ae, c, bL, af, bM, bN, p, bO, ag, ah, ai int32
	var bP, bQ, bR, x, aj, ak, al, bS, bT, am, an, ao, ap, bU, bV, g int32
	var aq, ar, bW, bX, bY, bZ, as, at, au, av, aw, ax, ay, az, b0, aA int32
	var b1, aB, b2, b3, d, aC, b4, b5, q, N, aD, aE, aF, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, aG, aH, ce, r, j, aI, aJ, cf, aK, cg, aL int32
	var ch, ci, aM, aN, aO, cj, aP, ck, aQ, cl, cm, s, aR, aS, cn, co int32
	var aT, cp, aU, cq, cr, f, aV, cs, k, aW, ct, cu, h, aX, aY, aZ int32
	var a0, a1, a2, O, P, Q, R, y, z, A, a3, a4, l, n, a5, a6 int32
	var cv, cw, cx, cy, a7, a8, a9, ba, bb, bc, bd, cz, be, cA, bf, cB int32
	var cC, cD, cE, bg, cF, bh, cG, bi, cH, cI, bj, bk, bl, bm, B, C int32
	var bn, bo, bp, bq, e, br, i, D, bs, bt, E, bu, bv, t int32
	var cJ, cK, cL, bw, bx int64
	var cM float64
	_, _, _ = bH, bO, bR
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	cJ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto h
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 55850
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	ag = p + 6181
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto K
	}
	ah = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto M
	}
	ai = p + 30144
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, p+122397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	al = m.G1
	Fn11698(m, al+55719, 192, al+1643)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
n:
	an = 0
	if an <= am {
		goto O
	}
	e = 214
a:
	br = m.G1
	Fn11698(m, br+55719, e, br+1643)
	a = m.M
	i = an
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = i
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		t = i
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = i
	goto e
P:
	bS = m.G30
	bT = m.Env.PyObject_SetAttr(m, c, ae, bS)
	a = m.M
	am = bT
	goto n
f:
	bK = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[191])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if af == 0 {
		goto P
	}
	bM = m.G30
	bN = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, bM)
	a = m.M
	am = bN
	goto n
k:
	switch l2 + -1 {
	case 0:
		K = 0
		goto o
	case 1:
		goto Q
	default:
		goto H
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
l:
	I = 0
	bA = m.G1
	bB = Fn11866(m, l3, l1+l2<<2, b+56, I, b+72, l2, F, bA+55850, I)
	a = m.M
	if bB < I {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V != 0 {
		J = V
		goto R
	}
	bC = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < W {
		goto S
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = W + 1
S:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	J = X
R:
	if l2 != 0 {
		o = J
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bE != 0 {
		o = J
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 55850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, u+122397, b+32)
	a = m.M
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto l
G:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if K != 0 {
		o = K
		goto f
	}
	bI = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ac {
		goto W
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ac + 1
W:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	o = ad
	goto f
Q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	K = w
	goto o
I:
	ag = p + 7131
	goto J
K:
	ah = 1
	goto L
M:
	ai = p + 122975
	goto N
O:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
Y:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if g == 0 {
		e = 215
		goto a
	}
	bW = m.G31
	if g == bW {
		goto q
	}
	bX = m.G30
	if g == bX {
		goto q
	}
	bY = m.G5
	if g != bY {
		goto Z
	}
q:
	bZ = m.G31
	au = base.B2i32(g == bZ)
aa:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if au == 0 {
		goto ab
	}
	ax = m.G30
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		i = ax
		goto b
	}
	az = m.G30
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	i = az
	goto b
s:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	e = bp
	goto a
t:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		e = B
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		e = B
		goto a
	}
	bp = B
	bq = C
	goto s
u:
	cz = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[196])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if bf == 0 {
		goto ac
	}
	cB = m.G31
	cC = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, cB)
	a = m.M
	bg = cC
ad:
	if 0 <= bg {
		goto ae
	}
	e = 230
	goto a
af:
	cv = m.G31
	if h == cv {
		goto v
	}
	cw = m.G30
	if h == cw {
		goto v
	}
	cx = m.G5
	if h != cx {
		goto ag
	}
v:
	cy = m.G31
	a8 = base.B2i32(h == cy)
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if a8 == 0 {
		goto u
	}
	bb = m.G31
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		i = bb
		goto b
	}
	bd = m.G31
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	i = bd
	goto b
g:
	if n == 0 {
		e = l
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		e = l
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 == 0 {
		bp = l
		bq = n
		goto s
	}
	e = l
	goto a
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		l = y
		n = A
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		l = y
		n = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = y
	n = A
	goto g
y:
	if Q == 0 {
		l = P
		n = R
		goto g
	}
	y = P
	z = Q
	A = R
	goto x
Z:
	as = 0
	at = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if as <= at {
		au = at
		goto aa
	}
	P = 215
	Q = g
	R = as
	goto y
ab:
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[193])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aB == 0 {
		goto ai
	}
	b2 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	d = b2
aj:
	if d != 0 {
		goto ak
	}
	e = 217
	goto a
ai:
	b3 = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	d = b3
	goto aj
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = m.G36
	b5 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[194])))
	if aC != b4 {
		goto al
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N&1 == 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		j = q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	j = q
z:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	cf = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[193])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aL == 0 {
		goto an
	}
	ch = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, j)
	a = m.M
	aM = ch
ao:
	if 0 <= aM {
		goto ap
	}
	B = 217
	C = j
	goto t
c:
	if r != 0 {
		j = r
		goto z
	}
	y = 217
	z = d
	A = 0
	goto x
aq:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aE != 0 {
		goto ar
	}
	aH = aG
as:
	ce = m.Env.PyLong_FromLong(m, aH+1)
	a = m.M
	r = ce
	goto c
al:
	cb = m.G35
	if aC != cb {
		goto at
	}
	cM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cc = m.Env.PyFloat_FromDouble(m, base.F64_add(cM, float64(1)))
	a = m.M
	r = cc
	goto c
am:
	aE = N & 2
	aF = int32(uint32(N) >> 3)
	if aF == 1 {
		goto aq
	}
	if aF != 2 {
		goto au
	}
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bw = cK<<30 | cL
	if aE != 0 {
		goto av
	}
	bx = bw
aw:
	b6 = m.Env.PyLong_FromLongLong(m, bx+1)
	a = m.M
	r = b6
	goto c
au:
	b7 = m.G36
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	r = ca
	goto c
av:
	bx = 0 - bw
	goto aw
at:
	cd = m.Env.PyNumber_InPlaceAdd(m, d, q)
	a = m.M
	r = cd
	goto c
ar:
	aH = 0 - aG
	goto as
an:
	ci = m.Env.PyObject_SetAttr(m, c, aK, j)
	a = m.M
	aM = ci
	goto ao
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cj = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[195])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aQ == 0 {
		goto ax
	}
	cl = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	s = cl
ay:
	if s != 0 {
		goto az
	}
	e = 223
	goto a
ax:
	cm = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	s = cm
	goto ay
az:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cn = m.G5
	if s == cn {
		goto u
	}
	co = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[195])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aU == 0 {
		goto aA
	}
	cq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	f = cq
aB:
	if f != 0 {
		goto aC
	}
	e = 224
	goto a
aA:
	cr = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	f = cr
	goto aB
aC:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	cs = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[198])))
	if k != 0 {
		goto aE
	}
	O = f
aF:
	P = 224
	Q = O
	R = O
	goto y
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
aG:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[199])))
	h = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), k)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if h != 0 {
		goto af
	}
	O = 0
	goto aF
ag:
	a7 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a7 {
		a8 = a7
		goto ah
	}
	B = 224
	C = h
	goto t
ac:
	cD = m.G31
	cE = m.Env.PyObject_SetAttr(m, c, be, cD)
	a = m.M
	bg = cE
	goto ad
ae:
	cF = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[197])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bi == 0 {
		goto aH
	}
	cH = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, o)
	a = m.M
	bj = cH
aI:
	if 0 <= bj {
		goto aJ
	}
	e = 231
	goto a
aH:
	cI = m.Env.PyObject_SetAttr(m, c, bh, o)
	a = m.M
	bj = cI
	goto aI
aJ:
	bk = m.G31
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		i = bk
		goto b
	}
	bm = m.G31
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl + 1
	i = bm
	goto b
}
func Fn11939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, bR, b, c, bS, bT, ar, X, bU, bV, bW, bX, Y, o, bY, as int32
	var Z, at, aa, au, bZ, v, w, x, b0, av, ab, b1, aw, b2, b3, e int32
	var ax, ay, b4, b5, y, az, ac, aA, aB, aC, aD, aE, aF, aG, b6, K int32
	var aH, aI, ad, ae, af, aJ, aK, ag, z, A, B, aL, aM, aN, aO, aP int32
	var aQ, aR, b7, b8, b9, ca, j, ah, ai, cb, aS, cc, aT, cd, L, p int32
	var q, aj, aU, ak, ce, aV, cf, cg, d, al, aW, aX, ch, ci, C, am int32
	var aY, aZ, a0, cj, ck, cl, cm, cn, co, cp, cq, cr, r, a1, a2, G int32
	var a3, a4, a5, H, cs, ct, cu, cv, a6, a7, a8, a9, cw, ba, f, bb int32
	var an, cx, cy, ao, bc, bd, be, cz, ap, N, bf, bg, D, k, bh, bi int32
	var cA, bj, aq, cB, bk, cC, cD, bl, bm, bn, bo, bp, E, O, P, cE int32
	var cF, Q, bq, br, bs, bt, bu, bv, I, s, t, u, bw, R, bx, by int32
	var bz, bA, bB, bC, S, T, g, h, i, U, bD, bE, l, n, J, V int32
	var bF, bG, W, bH, bI, bJ, bK, bL, bM, cG, bN, cH, bO int32
	var cI, cJ, bP, bQ int64
	var cK float64
	_ = cF
	F = 0
	bR = m.G0
	b = bR - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bS {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bO = F
	}
L:
	m.G0 = b + 32
	return bO
y:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bO = cH
	goto L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11712(m, l0)
	a = m.M
	goto y
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == 0 {
		goto b
	}
	bN = m.G1
	Fn11914(m)
	a = m.M
	Fn11698(m, bN+77430, J, bN+1643)
	a = m.M
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		l = g
		n = h
		J = i
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		l = g
		n = h
		J = i
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bE
	if bE != 0 {
		l = g
		n = h
		J = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = g
	n = h
	J = i
	goto c
e:
	g = 0
	h = S
	i = T
	goto a
f:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = L
	if R == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if p == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if q == 0 {
		g = s
		h = t
		i = u
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		g = s
		h = t
		i = u
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		g = s
		h = t
		i = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = s
	h = t
	i = u
	goto a
n:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[200])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if bk == 0 {
		goto M
	}
	cC = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, aq, bj, k)
	a = m.M
	bl = cC
N:
	bm = 0
	if bm <= bl {
		goto O
	}
	s = k
	t = bm
	u = al
	goto f
d:
	if D == 0 {
		s = aW
		t = d
		u = al
		goto f
	}
	k = D
	goto n
A:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
Q:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	ao = m.Env.PyObject_VectorcallMethod(m, cy, b+8, int32(-2147483647), an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if ao != 0 {
		ap = ao
		goto o
	}
	l = an
	n = 0
	J = 639
	goto c
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aZ != 0 {
		goto S
	}
	a9 = a8
T:
	cw = m.Env.PyLong_FromLong(m, a9+1)
	a = m.M
	D = cw
	goto d
U:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = m.G31
	if H == cs {
		goto C
	}
	ct = m.G30
	if H == ct {
		goto C
	}
	cu = m.G5
	if H != cu {
		goto V
	}
C:
	cv = m.G31
	ba = base.B2i32(H == cv)
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if r == 0 {
		S = ai
		T = ah
		goto e
	}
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
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	Fn11732(m, r, G, G, G)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	g = a5
	h = G
	i = ah
	goto a
W:
	cr = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	r = cr
	goto D
g:
	aj = m.G1
	Fn11698(m, aj+77395, 632, aj+1643)
	a = m.M
	Fn11877(m, l1, b+24, b+16, b+20)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[200])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aV == 0 {
		goto X
	}
	cf = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ak, aU)
	a = m.M
	d = cf
Y:
	al = 634
	aW = 0
	if d != 0 {
		goto Z
	}
	s = aW
	t = 0
	u = al
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	if A == aL {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if z == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if B == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = m.G5
	if b7 != b8 {
		goto U
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[202])))
	j = Fn11685(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ah = 638
	ai = 0
	if j == ai {
		S = ai
		T = ah
		goto e
	}
	cb = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[203])))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aT == 0 {
		goto W
	}
	cd = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	r = cd
	goto D
K:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aJ
	if l2 == aJ {
		L = ad
		p = ae
		q = af
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		ag = l2
		z = ad
		A = ae
		B = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	ag = l2
	z = ad
	A = ae
	B = af
	goto p
J:
	bT = m.G5
	if l2 == bT {
		goto aa
	}
	ar = 627
	X = 0
	if l2 == X {
		S = X
		T = ar
		goto e
	}
	bU = m.G1
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.Env.PyErr_SetString(m, bW, bU+77816)
	a = m.M
	S = X
	T = ar
	goto e
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = bX
ab:
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if o == 0 {
		goto ac
	}
	bY = m.G5
	if o != bY {
		goto ad
	}
ac:
	as = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if as != 0 {
		Y = as
		goto ab
	}
	Z = 0
	v = Z
	w = Z
	x = Z
ae:
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[204])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aw == 0 {
		goto af
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, ab, av)
	a = m.M
	e = b2
ag:
	if e == 0 {
		L = v
		p = w
		q = x
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ah:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	y = m.Env.PyObject_VectorcallMethod(m, b5, b+8, int32(-2147483647), ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az < 1073741824 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
t:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	if y == aD {
		L = v
		p = w
		q = x
		goto g
	}
	aE = Fn11913(m, l0, y, b+28)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto G
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if aE == 1 {
		goto aj
	}
	if aE != 0 {
		L = v
		p = w
		q = x
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ag = b6
	z = v
	A = w
	B = x
	goto p
ad:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = at + 1
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
al:
	bZ = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	v = o
	w = aa
	x = bZ
	goto ae
af:
	b3 = m.Env.PyObject_GetAttr(m, ab, av)
	a = m.M
	e = b3
	goto ag
ai:
	ac = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aB = ac
an:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto t
am:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA
	goto an
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto y
X:
	cg = m.Env.PyObject_GetAttr(m, ak, aU)
	a = m.M
	d = cg
	goto Y
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = m.G36
	ci = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[194])))
	if aX != ch {
		goto ao
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am&1 == 0 {
		goto ap
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		k = C
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
	k = C
	goto n
ao:
	co = m.G35
	if aX != co {
		goto aq
	}
	cK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cp = m.Env.PyFloat_FromDouble(m, base.F64_add(cK, float64(1)))
	a = m.M
	D = cp
	goto d
ap:
	aZ = am & 2
	a0 = int32(uint32(am) >> 3)
	if a0 == 1 {
		goto R
	}
	if a0 != 2 {
		goto ar
	}
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bP = cI<<30 | cJ
	if aZ != 0 {
		goto as
	}
	bQ = bP
at:
	cj = m.Env.PyLong_FromLongLong(m, bQ+1)
	a = m.M
	D = cj
	goto d
ar:
	ck = m.G36
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	D = cn
	goto d
as:
	bQ = 0 - bP
	goto at
aq:
	cq = m.Env.PyNumber_InPlaceAdd(m, d, C)
	a = m.M
	D = cq
	goto d
V:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if a6 <= a7 {
		ba = a7
		goto A
	}
	g = 0
	h = a6
	i = 639
	goto a
S:
	a9 = 0 - a8
	goto T
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	if N == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
P:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(be <= 1073741823) {
		ap = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = cz
	goto o
M:
	cD = m.Env.PyObject_SetAttr(m, aq, bj, k)
	a = m.M
	bl = cD
	goto N
O:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bp = m.Env.PyThreadState_Get(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P == 0 {
		goto I
	}
	cE = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cE == E {
		goto I
	}
	cF = m.Env.PyException_SetTraceback(m, P, E)
	a = m.M
I:
	Q = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = P
	if Q == 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto x
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	s = I
	t = I
	u = 635
	goto f
}
func Fn12648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cG = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[206])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 64276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 122975
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, y+122397, b)
	a = m.M
b:
	by = m.G1
	Fn12445(m, by+64185, 574, by+854)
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
	af = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[208])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[208])))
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
	Fn12445(m, bs+64185, e, bs+854)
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
	W = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[207])))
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
	bC = Fn12564(m, l3, l1+l2<<2, b+64, G, b+60, l2, E, bB+64276, G)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 64276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122975
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+122397, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[209])))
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
	as = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[210])))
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
	au = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[211])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[212])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[209])))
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
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[213])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[214])))
	J = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[215])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[216])))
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
	aX = Fn12448(m, J)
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
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	a8 = 0
	A = Fn12434(m, u, a6, a7, a8)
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
func Fn14088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, bD, b, c, bE, bF, af, bG, bH, bI, bJ, r, ag, bK, bL, bM int32
	var ah, ai, bN, bO, k, aj, ak, al, x, bP, am, an, t, bQ, ao, ap int32
	var bR, bS, aq, d, bT, ar, as, u, at, au, av, H, bU, aw, v, bV int32
	var I, P, ax, ay, az, aA, y, D, aB, aC, aD, E, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, bW, Q, w, bX, aN, R, aO, S, aP, bY, g int32
	var h, i, bZ, b0, aQ, b1, b2, b3, b4, j, aR, b5, T, b6, aS, b7 int32
	var b8, U, b9, ca, cb, cc, aT, F, aU, aV, aW, aX, aY, aZ, cd, J int32
	var a0, a1, V, W, X, Y, a2, Z, z, aa, l, A, a3, K, a4, a5 int32
	var a6, a7, a8, a9, ba, ce, bb, cf, bc, cg, bd, ch, ci, cj, be, ck int32
	var cl, cm, cn, B, bf, bg, bh, bi, co, cp, bj, bk, n, s, o, e int32
	var p, ab, bl, cq, cr, cs, G, q, bm, bn, bo, bp, ct, cu, cv, cw int32
	var cx, ac, bq, br, cy, cz, cA, cB, ad, cC, ae, cD, cE, bs, bt, cF int32
	var f, L, bu, bv, N, bw, bx, O, by, bz, cG, bA, cH, bB int32
	var bC int64
	_, _ = bM, b3
	C = 0
	bD = m.G0
	b = bD - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bE {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bB = C
	}
H:
	m.G0 = b + 48
	return bB
p:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB = cH
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13817(m, l0)
	a = m.M
	goto p
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if N == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == 0 {
		goto c
	}
	Fn14073(m, 0)
	a = m.M
	bA = m.G1
	Fn13806(m, bA+38811, f, bA+2690)
	a = m.M
	goto c
b:
	Fn13761(m, s)
	a = m.M
	ab = 0
	Fn13761(m, ab)
	a = m.M
	Fn13761(m, ab)
	a = m.M
	bl = m.G1
	Fn13806(m, bl+38774, 102, bl+2690)
	a = m.M
	Fn14074(m, l1, b+36, b+40, b+32)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs
	G = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if G == ab {
		goto h
	}
	q = Fn13843(m, e, G, 0)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if q == 0 {
		goto h
	}
	ct = m.G31
	if q == ct {
		goto s
	}
	cu = m.G30
	if q == cu {
		goto s
	}
	cv = m.G5
	if q != cv {
		goto I
	}
s:
	cw = m.G31
	ac = base.B2i32(q == cw)
J:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if ac < 0 {
		goto h
	}
	if ac != 0 {
		goto K
	}
	cy = m.Env.PyThreadState_Get(m)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn13834(m, cy, cz, cA, cB)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
h:
	Fn14086(m, l1, n, o, p)
	a = m.M
	f = 101
	goto a
i:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		f = x
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = x
	goto a
L:
	co = m.G4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetObject(m, cp, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto i
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	K = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aa
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	if K == a4 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	if z == 0 {
		goto l
	}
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
	if A == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	if l == bb {
		goto d
	}
	cf = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[218])))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if bd != 0 {
		goto M
	}
	ch = m.Env.PyObject_Call(m, l, bc, int32(0))
	a = m.M
	B = ch
u:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if B != 0 {
		goto N
	}
	f = 101
	goto a
G:
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bC
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bC
	if l2 != 0 {
		goto O
	}
	n = V
	s = 0
	o = Y
	e = W
	p = X
	goto b
F:
	bF = m.G5
	if l2 == bF {
		goto P
	}
	af = 100
	if l2 == 0 {
		f = af
		goto a
	}
	bG = m.G1
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+77816)
	a = m.M
	f = af
	goto a
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if r == 0 {
		ag = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ag + 66154
		bK = m.G15
		bL = *(*int32)(unsafe.Add(a, uint32(bK)))
		bM = m.Env.PyErr_Format(m, bL, ag+76502, b)
		a = m.M
		f = 101
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
Q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	k = m.Env.PyObject_VectorcallMethod(m, bO, b+20, int32(-2147483647), ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	x = 101
	if k == al {
		f = x
		goto a
	}
	bP = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[220])))
	t = m.Env.X_PyType_Lookup(m, am, an)
	a = m.M
	if t == 0 {
		goto R
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+136))
	if ao != 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		d = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
	d = t
x:
	bT = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[221])))
	u = m.Env.X_PyType_Lookup(m, ar, as)
	a = m.M
	if u == 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+136))
	if au != 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aw = at
	v = u
V:
	bV = m.G43
	if aw == bV {
		goto W
	}
	y = 0
	D = v
	aB = b + 24
	aC = -2147483648
X:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	E = Fn13804(m, D, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	if y == aD {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if E == aI {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Q = bW
Y:
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	if w == 0 {
		goto Z
	}
	bX = m.G5
	if w != bX {
		goto aa
	}
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aN != 0 {
		Q = aN
		goto Y
	}
	R = 0
	g = R
	h = R
	i = R
ab:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if b0 != 0 {
		goto ac
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 91684
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, aQ+76502, b+16)
	a = m.M
	n = g
	s = 0
	o = h
	e = d
	p = i
	goto b
S:
	aq = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, t, k, am)
	a = m.M
	if aq == 0 {
		f = x
		goto a
	}
	d = aq
	goto x
R:
	bR = m.G4
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetObject(m, bS, an)
	a = m.M
	f = x
	goto a
T:
	H = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, u, k, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	if H == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aw = bU
	v = H
	goto V
W:
	I = *(*int32)(unsafe.Add(a, uint32(v)+8))
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	y = P
	D = I
	aB = b + 20
	aC = 1
	goto X
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
af:
	S = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aP + 1
ag:
	bY = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	g = S
	h = w
	i = bY
	goto ab
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = m.Env.PyDict_Copy(m, b4)
	a = m.M
	if j == 0 {
		n = g
		s = 0
		o = h
		e = d
		p = i
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b6)+64))
	if aS == 0 {
		goto ah
	}
	b7 = m.G1
	b8 = m.Env.Py_EnterRecursiveCall(m, b7+19140)
	a = m.M
	if b8 != 0 {
		n = g
		s = j
		o = h
		e = d
		p = i
		goto b
	}
	U = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, T, aR, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if U == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	F = U
aj:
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
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = Fn14083(m, l0, F, b+44)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if aX == 1 {
		goto ak
	}
	if aX != 0 {
		n = g
		s = aW
		o = h
		e = d
		p = i
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = cd
	z = g
	aa = h
	l = d
	A = i
	goto j
ah:
	aT = m.Env.PyObject_Call(m, T, aR, j)
	a = m.M
	if aT == 0 {
		n = g
		s = j
		o = h
		e = d
		p = i
		goto b
	}
	F = aT
	goto aj
ai:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 != 0 {
		n = g
		s = j
		o = h
		e = d
		p = i
		goto b
	}
	ca = m.G1
	cb = m.G12
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+55227)
	a = m.M
	n = g
	s = j
	o = h
	e = d
	p = i
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto p
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a2 {
		Z = l2
		z = V
		aa = Y
		l = W
		A = X
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2 + 1
	Z = l2
	z = V
	aa = Y
	l = W
	A = X
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	goto c
M:
	ci = m.G1
	cj = m.Env.Py_EnterRecursiveCall(m, ci+19140)
	a = m.M
	if cj != 0 {
		goto E
	}
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, l, bc, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be != 0 {
		B = be
		goto u
	}
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck != 0 {
		goto E
	}
	cl = m.G1
	cm = m.G12
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+55227)
	a = m.M
E:
	B = 0
	goto u
N:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
K:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn13761(m, cC)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn13761(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	cE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn13761(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn14086(m, l1, n, o, p)
	a = m.M
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		goto c
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = bt + 1
	goto c
I:
	cx = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	ac = cx
	goto J
}
