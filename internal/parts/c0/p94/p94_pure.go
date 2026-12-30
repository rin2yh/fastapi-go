//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p93"
	"unsafe"
)

func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 43432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, w+98279, b)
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
	Fn393(m, bq+43413, 1842, bq+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 43432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, D+98279, b+32)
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
	Fn393(m, bh+43413, f, bh+1936)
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
	bB = Fn529(m, l3, X, b+64, L, b+56, l2, v, bA+43432, L)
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
	bw = Fn529(m, l3, X, b+64, I, b+56, l2, v, bv+43432, I)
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
	ak = Fn415(m, Q)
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
	j = Fn404(m, r, ar, as)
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
	aG = Fn428(m, b0)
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
		cj = Fn539(m, g, d)
		a = m.M
		h = cj
		goto C
	}
az:
	ck = Fn540(m, g, d)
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
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, ax, b, ay, A, B, L, C, az, aA, h, r, aB, aC, aD, s int32
	var N, c, aE, O, aF, P, aG, t, aH, aI, aJ, Q, R, aK, i, j int32
	var aL, u, aM, aN, aO, S, d, T, U, aP, V, aQ, W, aR, aS, k int32
	var X, aT, v, aU, aV, aW, Y, e, Z, aa, aX, ab, aY, ac, aZ, a0 int32
	var f, a1, w, a2, a3, a4, ad, g, ae, af, D, a5, ag, a6, ah, ai int32
	var x, a7, a8, a9, E, F, G, aj, ak, H, I, al, am, an, ao, ap int32
	var aq, ar, J, l, n, o, p, as, at, y, z, au, av, aw, q int32
	var ba int64
	_, _ = aD, aJ
	K = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	ay = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == K {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+98279, b)
	a = m.M
a:
	aw = m.G1
	Fn393(m, aw+84922, 5718, aw+1936)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
g:
	j = 0
	if i == j {
		l = j
		n = j
		o = j
		p = j
		goto b
	}
	aL = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[12])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G17
	if aN == aO {
		d = u
		goto t
	}
	S = Fn802(m, u, aM)
	a = m.M
	if S == 0 {
		goto h
	}
	d = S
t:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[13])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto u
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	k = aR
v:
	if k != 0 {
		goto w
	}
	X = 0
	H = X
	I = X
j:
	l = d
	n = 0
	o = H
	p = I
b:
	Fn373(m, n)
	a = m.M
	Fn373(m, l)
	a = m.M
	Fn373(m, o)
	a = m.M
	Fn373(m, p)
	a = m.M
	as = m.G1
	Fn393(m, as+84922, 5719, as+1936)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		q = j
		goto c
	}
	y = at
	z = j
x:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		q = z
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		q = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = z
	goto c
y:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto g
z:
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	aE = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[11])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if P == 0 {
		goto y
	}
	aG = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aG
	goto g
e:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto d
f:
	C = 0
	az = m.G1
	aA = Fn529(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, az+85637, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA < C {
		goto z
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+98279, b+32)
	a = m.M
	goto a
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
h:
	J = 0
	l = J
	n = i
	o = J
	p = J
	goto b
u:
	aS = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	k = aS
	goto v
k:
	ar = 0
	l = d
	n = k
	o = ar
	p = ar
	goto b
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	y = c
	z = ak
	goto x
w:
	aT = m.G1
	v = m.Env.PyObject_Repr(m, k)
	a = m.M
	if v == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[12])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G17
	if aV == aW {
		e = v
		goto D
	}
	Y = Fn802(m, v, aU)
	a = m.M
	if Y == 0 {
		goto k
	}
	e = Y
D:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aX = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[14])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ac == 0 {
		goto E
	}
	aZ = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = aZ
F:
	if f != 0 {
		goto G
	}
	H = e
	I = 0
	goto j
E:
	a0 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = a0
	goto F
G:
	a1 = m.G1
	w = m.Env.PyObject_Repr(m, f)
	a = m.M
	if w == 0 {
		l = d
		n = f
		o = e
		p = 0
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[12])))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a4 = m.G17
	if a3 == a4 {
		g = w
		goto p
	}
	ad = Fn802(m, w, a2)
	a = m.M
	if ad != 0 {
		g = ad
		goto p
	}
	l = d
	n = f
	o = e
	p = 0
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	D = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	ag = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	x = 7
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = 25
	F = 31
	G = 2
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = Fn556(m, b+64, x, a7+a8+a9+6, ai<<(uint(E)%32)>>(uint(F)%32)+int32(uint32(ai)>>(uint(G)%32))&x|(ah<<(uint(E)%32)>>(uint(F)%32)+int32(uint32(ah)>>(uint(G)%32))&x)|(aj<<(uint(E)%32)>>(uint(F)%32)+int32(uint32(aj)>>(uint(G)%32))&x))
	a = m.M
	if ak != 0 {
		goto C
	}
	H = e
	I = g
	goto j
}
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 6798
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + 24710
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, H+98279, b+48)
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
	Fn393(m, cg+6787, 5799, cg+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 6798
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 24710
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, aj+98279, b+80)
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
	Fn393(m, aS+6787, 5804, aS+1936)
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
	cq = Fn529(m, l3, aH, b+104, ar, b+120, l2, G, cp+6798, ar)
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
	cl = Fn529(m, l3, aH, b+104, ao, b+120, l2, G, ck+6798, ao)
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
	Fn393(m, b3+6787, ad, b3+1936)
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
	q = Fn595(m, i, j, br)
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
	r = Fn890(m, q, aR)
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
	Fn393(m, bO+6787, 5804, bO+1936)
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
	c0 = Fn558(m)
	a = m.M
	if c0 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bG = m.G1
	if h != 0 {
		goto an
	}
	bH = 24710
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG + bH
	c1 = m.G25
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, bG+49421, b+32)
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
	cD = m.Env.PyErr_Format(m, cC, cA+98363, b)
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
	a2 = 24710
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1 + a2
	cE = m.G25
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, a1+49421, b+16)
	a = m.M
	aD = aw
	aE = a0
	goto p
au:
	a2 = 98896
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
	cJ = Fn561(m, cI)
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
	Fn393(m, bm+6787, 5805, bm+1936)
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
	K = Fn595(m, d, r, bA)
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
	bH = 98896
	goto ao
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
	bG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bG
	cT = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 2776
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 24710
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, B+98279, c)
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
	Fn1375(m, bE+2745, 709, bE+2201)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O + 2776
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O + 24710
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, O+98279, c+32)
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
	at = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[23])))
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
	Fn1375(m, bt+2745, w, bt+2201)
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
	bN = Fn1500(m, l3, aj, c+56, W, c+72, l2, A, bM+2776, W)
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
	bI = Fn1500(m, l3, aj, c+56, T, c+72, l2, A, bH+2776, T)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24])))
	ah = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[25])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[26])))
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
	b6 = Fn1397(m, aI, b5)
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
	aT = Fn1378(m, ah)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[27])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[28])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[28])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[29])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[30])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[28])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[29])))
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
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bK, b, bL, P, Q, am, R, bM, bN, n, B, bO, bP, bQ, C int32
	var an, c, S, ao, bR, T, bS, t, ap, D, bT, bU, bV, aq, ar, as int32
	var bW, bX, bY, U, at, u, bZ, b0, au, av, aw, V, b1, b2, ax, b3 int32
	var b4, v, W, ay, az, aA, E, b5, X, o, b6, aB, Y, aC, Z, aD int32
	var b7, r, e, f, aE, aF, b8, aa, b9, w, aG, aH, ca, cb, cc, aI int32
	var g, cd, aJ, ce, aK, cf, cg, h, aL, aM, aN, ch, ab, ci, x, aO int32
	var aP, cj, ck, cl, aQ, i, cm, aR, cn, aS, co, cp, s, aT, aU, aV int32
	var cq, cr, y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, cs, ba, ct, cu, ac, F, bb, bc, bd, p, be, bf, bg, bh, bi int32
	var bj, cv, G, q, k, cw, bk, cx, cy, cz, cA, cB, ad, bl, bm, ae int32
	var cC, bn, af, bo, cD, cE, ag, ah, ai, cF, H, cG, cH, z, aj, bp int32
	var bq, d, br, I, bs, bt, bu, bv, bw, bx, l, J, by, bz, bA, bB int32
	var j, K, bC, bD, L, bE, bF, bG, ak, bH, N, O, bI, bJ, A int32
	var cI int64
	_, _ = bQ, bV
	al = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bL = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == al {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 8407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+98279, b)
	a = m.M
c:
	at = m.G1
	Fn1958(m, at+8387, 91, at+1003)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
t:
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		A = O
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		A = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = O
	goto e
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bG = m.G1
	Fn1958(m, bG+8387, j, bG+1003)
	a = m.M
	ak = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH == ak {
		A = ak
		goto e
	}
	N = bH
	O = ak
	goto t
u:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[32])))
	au = m.Env.PyObject_HasAttrWithError(m, u, b0)
	a = m.M
	if au != -1 {
		goto N
	}
	l = 92
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		j = l
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		j = l
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		j = l
		goto a
	}
	bA = J
	bB = l
O:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	j = bB
	goto a
P:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto v
	}
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, as, bX)
	a = m.M
	if bY != 0 {
		goto Q
	}
	j = 92
	goto a
R:
	if n == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
k:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	ao = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[33])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[34])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if t == S {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	u = t
	goto u
r:
	if l2 != 1 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	c = C
	goto k
s:
	R = 0
	bM = m.G1
	bN = Fn2256(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bM+8407, R)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bN < R {
		goto R
	}
	if l2 != 0 {
		c = n
		goto k
	}
	if n != 0 {
		c = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 8407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+98279, b+32)
	a = m.M
	goto c
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto s
v:
	U = Fn1978(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		u = U
		goto u
	}
	j = 92
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
N:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if au != 0 {
		goto V
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	ax = 93
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	v = Fn1968(m, b4, b+68, -2147483647, V)
	a = m.M
	if v == V {
		j = ax
		goto a
	}
	W = 0
	Fn2007(m, v, W, W, W)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		j = ax
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	aA = 93
	if az == 0 {
		bA = v
		bB = aA
		goto O
	}
	j = aA
	goto a
V:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	X = b5
W:
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	if o == 0 {
		goto X
	}
	b6 = m.G5
	if o != b6 {
		goto Y
	}
X:
	aB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aB != 0 {
		X = aB
		goto W
	}
	Y = 0
	r = Y
	e = Y
	f = Y
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aa:
	aF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[33])))
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[34])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b8, aa, b9)
	a = m.M
	if w == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
x:
	cd = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[36])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aK == 0 {
		goto ac
	}
	cf = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	h = cf
ad:
	if h == 0 {
		bd = g
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[33])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[34])))
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ab, ci)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		i = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	i = x
A:
	cm = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[32])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aS == 0 {
		goto af
	}
	co = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	s = co
ag:
	if s == 0 {
		F = i
		goto B
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aV = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, cr, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if y == 0 {
		goto ah
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if e == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	cs = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ba {
		goto ai
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = ba + 1
ai:
	cu = m.G5
	N = c
	O = cu
	goto t
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ak:
	b7 = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	r = o
	e = Z
	f = b7
	goto Z
d:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cv = m.G63
	G = 96
	if bj == 0 {
		d = G
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	if q == k {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if bk&67108864 == 0 {
		goto al
	}
	cx = Fn1976(m, q, k)
	a = m.M
	ag = cx
H:
	if ag == 0 {
		d = G
		goto b
	}
o:
	ah = m.G1
	Fn1958(m, ah+8387, 96, ah+1003)
	a = m.M
	Fn1959(m, E, b+92, b+84, b+88)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	H = 98
	cG = m.G25
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	z = Fn1968(m, cH, b+68, -2147483647, ai)
	a = m.M
	if z == ai {
		d = H
		goto b
	}
	aj = 0
	Fn2007(m, z, aj, aj, aj)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		d = H
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		d = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = H
b:
	br = *(*int32)(unsafe.Add(a, uint32(E)+92))
	I = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = r
	if I == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		l = d
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		l = d
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		l = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
	goto f
g:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if p == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	p = bd
	goto g
J:
	bd = 0
	goto y
ab:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto am
	}
	ca = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aH, cb)
	a = m.M
	if cc == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aI = Fn1978(m, aa)
	a = m.M
	if aI == 0 {
		goto J
	}
	g = aI
	goto x
ac:
	cg = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	h = cg
	goto ad
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		p = F
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		p = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = F
	goto g
K:
	F = 0
	goto B
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto an
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aP, ck)
	a = m.M
	if cl == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aQ = Fn1978(m, ab)
	a = m.M
	if aQ == 0 {
		goto K
	}
	i = aQ
	goto A
af:
	cp = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	s = cp
	goto ag
ah:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto d
al:
	cy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	if -1 < cz {
		goto h
	}
	if -1 < bk {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cA&1073741824 == 0 {
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cB&64 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ad == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bl < 1 {
		d = G
		goto b
	}
	bm = bl
	ae = ad + 16
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cC == k {
		goto o
	}
	bn = bm + -1
	if bn == 0 {
		d = G
		goto b
	}
	bm = bn
	ae = ae + 4
	goto ap
h:
	cE = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ag = cE
	goto H
ao:
	af = q
aq:
	if af == 0 {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, uint32(af)+128))
	if bo != k {
		af = bo
		goto aq
	}
	goto o
ar:
	cD = m.G14
	ag = base.B2i32(k == cD)
	goto H
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	cn = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 46269
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 24710
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, Q+98279, b)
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
	Fn1958(m, bC+46235, 1759, bC+1003)
	a = m.M
	E = Y
b:
	m.G0 = b + 176
	return E
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 46269
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 24710
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, V+98279, b+32)
	a = m.M
	W = F
	goto d
a:
	aZ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[49])))
	if a0 < 1 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cb != 72 {
		goto n
	}
	a1 = m.G1
	a2 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[49]))) = a2
	S = *(*int32)(unsafe.Add(a, uint32(a1+787972+a2<<2)+uint32(_consts[50])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[51])))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
	ch = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
	T = Fn2282(m, cf, ce+1089, cg, c, ch, ci, cj)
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
	O = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[47])))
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
	bG = Fn2256(m, l3, l1+l2<<2, b+64, d, b+128, l2, Z, bF+46269, 1)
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
	J = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[47])))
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
	Fn1958(m, bm+46235, 1759, bm+1003)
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
func Fn3966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ch = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7144
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	bZ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto K
	}
	aH = o + 5792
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
	b2 = m.Env.PyErr_Format(m, b1, o+98279, b)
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
	Fn3792(m, bE+7041, 69, bE+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 7144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+98279, b+32)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[60])))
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
	Fn3792(m, bb+7041, h, bb+969)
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
	bH = Fn3958(m, l3, l1+l2<<2, b+96, b+64, l2, R, bG+7144)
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
	aH = o + 6863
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
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[61])))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[62])))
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
	g = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[63])))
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
	aS = Fn3813(m, ac)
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
func Fn3979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, by, b, e, j, I, J, al, K, am, L, an, N, ao, O, ap int32
	var P, aq, Q, ar, R, as, S, at, bz, bA, bB, bC, au, bD, bE, bF int32
	var bG, av, bH, bI, bJ, bK, T, aw, bL, U, ax, ay, k, az, f, aA int32
	var bM, aB, bN, aC, g, bO, V, bP, W, bQ, X, aD, Y, aE, Z, aF int32
	var aa, aG, ab, aH, ac, aI, ad, aJ, ae, aK, af, aL, bR, bS, aM, bT int32
	var bU, bV, bW, aN, bX, bY, bZ, b0, ag, aO, b1, ah, aP, aQ, l, aR int32
	var ai, aS, b2, aT, b3, aU, h, b4, aV, aW, b5, b6, b7, c, d, b8 int32
	var b9, ca, cb, cc, cd, ce, n, o, aX, aY, p, aZ, a0, q, a1, a2 int32
	var r, a3, a4, s, a5, a6, t, a7, a8, u, a9, ba, v, bb, bc, w int32
	var bd, be, aj, x, cf, cg, ch, y, bf, bg, z, bh, bi, A, bj, bk int32
	var B, bl, bm, C, bn, bo, D, bp, bq, E, br, bs, F, bt, bu, G int32
	var bv, bw, bx, i int32
	var H, ci, cj, ck, cl, cm int64
	_, _, _ = b4, b7, ch
	ak = 0
	by = m.G0
	b = by - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	e = m.G1
	ci = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ak {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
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
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	case 9:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 41904
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	b4 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto N
	}
	aV = h + 5792
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 3 {
		goto P
	}
	aW = 9
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, h+98279, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	bx = m.G1
	Fn3792(m, bx+41858, 168, bx+969)
	a = m.M
	i = 0
c:
	m.G0 = b + 160
	return i
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 41904
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24710
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, x+98279, b+32)
	a = m.M
	goto d
a:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = Fn3980(m, b8, b9, ca, cb, cc, cd, ce, c, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if q == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if r == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if v == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if w == 0 {
		i = n
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		i = n
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		i = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = n
	goto c
v:
	switch l2 + -3 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto R
	default:
		goto M
	}
w:
	bz = m.G1
	bA = Fn3958(m, l3, l1+l2<<2, b+64, b+112, l2, I, bz+41904)
	a = m.M
	if bA < 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB != 0 {
		goto S
	}
	bC = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < au {
		goto T
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = au + 1
T:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
S:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF != 0 {
		goto U
	}
	bG = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < av {
		goto V
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = av + 1
V:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bJ != 0 {
		goto W
	}
	bK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[69])))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
W:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		goto Y
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay != 0 {
		f = ay
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	f = k
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA != 0 {
		g = aA
		goto ac
	}
	bM = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aB {
		goto ad
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aB + 1
ad:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	g = aC
ac:
	if 2 < uint32(l2) {
		c = f
		d = g
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bO != 0 {
		goto ae
	}
	aj = l2
	goto m
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto w
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	goto x
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	goto y
A:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	goto z
B:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto A
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	goto B
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	goto C
E:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	goto D
L:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	goto E
ae:
	V = l2 + 1
	if V == 3 {
		c = f
		d = g
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+112+V<<2)))
	if bP == 0 {
		aj = V
		goto m
	}
	W = l2 + 2
	if W == 3 {
		c = f
		d = g
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+112+W<<2)))
	if bQ == 0 {
		aj = W
		goto m
	}
	c = f
	d = g
	goto a
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bR != 0 {
		goto ar
	}
	bS = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aM {
		goto as
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aM + 1
as:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV != 0 {
		goto at
	}
	bW = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aN {
		goto au
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aN + 1
au:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
at:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bZ != 0 {
		goto av
	}
	b0 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[69])))
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
av:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b1 != 0 {
		goto ax
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aQ != 0 {
		ai = aQ
		goto az
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	ai = l
az:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aS != 0 {
		c = ai
		d = aS
		goto a
	}
	b2 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aT {
		goto aB
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aT + 1
aB:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	c = ai
	d = aU
	goto a
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	goto F
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	goto G
I:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	goto H
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	goto I
K:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	goto J
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	goto K
N:
	aV = h + 6863
	goto O
P:
	aW = 3
	goto Q
}
func Fn5619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, p, bO, W, X, aj, Y, ak, Z, al, aa, bP, bQ, am, bR int32
	var an, bS, ao, u, ap, bT, aq, bU, ar, v, as, bV, at, bW, au, w int32
	var av, bX, aw, bY, ax, x, ay, bZ, az, b0, aA, y, aB, b1, aC, b2 int32
	var aD, z, b3, ab, b4, A, aE, ac, ad, aF, ae, aG, b5, aH, b6, aI int32
	var aJ, b7, g, b8, aK, aL, b9, aM, ca, cb, aN, af, cc, cd, aO, q int32
	var ce, aP, aQ, cf, cg, ch, ci, cj, ag, ck, cl, h, i, j, k, l int32
	var n, o, aR, B, ah, ai, aS, cm, aT, aU, d, cn, co, aV, aW, aX int32
	var aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, cp, r, cq, cr, cs, ct int32
	var cu, C, a7, a8, s, a9, ba, bb, bc, bd, be, e, D, bf, bg, E int32
	var bh, bi, F, bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br int32
	var bs, K, bt, bu, bv, L, cv, cw, cx, N, bw, bx, O, by, bz, P int32
	var bA, bB, Q, bC, bD, R, bE, bF, S, bG, bH, T, bI, bJ, U, bK int32
	var bL, bM, t int32
	var V, cy, cz, cA, cB, f int64
	_, _, _, _ = ce, ch, cn, cx
	bN = m.G0
	b = bN - 144
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	p = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	cy = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 41835
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	ce = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aP = q + 5792
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if l2 < 2 {
		goto I
	}
	aQ = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, q+98279, b)
	a = m.M
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if O == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if T == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if U == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bM = m.G1
	Fn5456(m, bM+41792, 223, bM+939)
	a = m.M
	t = 0
b:
	m.G0 = b + 144
	return t
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 41835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24710
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, L+98279, b+32)
	a = m.M
	goto e
c:
	aR = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[75])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[76])))
	if aS < 1 {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cm != 60 {
		goto z
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[76]))) = aU
	d = *(*int32)(unsafe.Add(a, uint32(aT+815524+aU<<2)+2560))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	cn = m.Env.PyObject_Init(m, d, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a2 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
S:
	cp = m.G2
	r = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	C = Fn5608(m, cq, cp+3145, cr, c, cs, ct, cu)
	a = m.M
	if C == 0 {
		s = c
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		e = C
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 == 0 {
		bd = C
		be = c
		goto A
	}
	e = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if J == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if K == 0 {
		t = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		t = e
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		t = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = e
	goto b
B:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
	if 1073741823 < ag {
		goto T
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ag + 1
T:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	i = h
	j = aJ
	k = h
	l = h
	n = h
	o = h
	goto c
C:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ag = cj
	goto B
u:
	switch l2 + -2 {
	case 0:
		ac = 0
		goto D
	case 1:
		goto U
	default:
		goto F
	}
v:
	aa = 0
	bP = m.G1
	bQ = Fn5575(m, l3, l1+l2<<2, b+64, aa, b+112, l2, W, bP+41835, aa)
	a = m.M
	if bQ < aa {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am != 0 {
		u = am
		goto V
	}
	bR = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < an {
		goto W
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = an + 1
W:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	u = ao
V:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap != 0 {
		v = ap
		goto X
	}
	bT = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aq {
		goto Y
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	v = ar
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as != 0 {
		w = as
		goto Z
	}
	bV = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < at {
		goto aa
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	w = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		x = av
		goto ab
	}
	bX = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aw {
		goto ac
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	x = ax
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		y = ay
		goto ad
	}
	bZ = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az {
		goto ae
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = az + 1
ae:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	y = aA
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aB != 0 {
		z = aB
		goto af
	}
	b1 = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aC {
		goto ag
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aC + 1
ag:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	z = aD
af:
	if 1 < uint32(l2) {
		i = z
		j = u
		k = v
		l = w
		n = x
		o = y
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if b3 == 0 {
		bv = l2
		goto y
	}
	ab = l2 + 1
	if ab == 2 {
		i = z
		j = u
		k = v
		l = w
		n = x
		o = y
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+112+ab<<2)))
	if b4 == 0 {
		bv = ab
		goto y
	}
	i = z
	j = u
	k = v
	l = w
	n = x
	o = y
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto w
E:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto x
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ac != 0 {
		aJ = ac
		goto am
	}
	b5 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aH {
		goto an
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aH + 1
an:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = aI
am:
	b7 = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	if g < 1073741824 {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b8
ap:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	af = b9
aq:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	if 1073741823 < af {
		goto C
	}
	cd = m.G5
	aO = af + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aO
	ag = aO
	goto B
U:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	ac = A
	goto D
as:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	if g < 1073741822 {
		goto at
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	goto C
ao:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	if g != 1073741823 {
		goto as
	}
	goto ap
at:
	cb = m.G5
	aN = g + 3
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN
	af = aN
	goto aq
G:
	aP = q + 6863
	goto H
I:
	aQ = 2
	goto J
A:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = bd
	goto d
m:
	a9 = m.G1
	Fn5456(m, a9+41792, 223, a9+939)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		e = 0
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	bc = 0
	if bb != 0 {
		e = bc
		goto d
	}
	bd = bc
	be = s
	goto A
z:
	co = *(*int32)(unsafe.Add(a, uint32(B)+152))
	aV = m.T0[co].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto K
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		s = aW
		goto m
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	s = aY
	goto m
}
func Fn5659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cG = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 54530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, y+98279, b)
	a = m.M
b:
	by = m.G1
	Fn5456(m, by+54439, 574, by+939)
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
	af = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[84])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[84])))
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
	Fn5456(m, bs+54439, e, bs+939)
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
	W = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[83])))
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
	bC = Fn5575(m, l3, l1+l2<<2, b+64, G, b+60, l2, E, bB+54530, G)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 54530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+98279, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[85])))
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
	as = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[86])))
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
	au = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[87])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[88])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[85])))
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
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[89])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[90])))
	J = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[91])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92])))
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
	aX = Fn5459(m, J)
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
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	a8 = 0
	A = Fn5445(m, u, a6, a7, a8)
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
func Fn7099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6828(m, l0)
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
	Fn7084(m, 0)
	a = m.M
	bA = m.G1
	Fn6817(m, bA+33568, f, bA+2180)
	a = m.M
	goto c
b:
	Fn6772(m, s)
	a = m.M
	ab = 0
	Fn6772(m, ab)
	a = m.M
	Fn6772(m, ab)
	a = m.M
	bl = m.G1
	Fn6817(m, bl+33531, 102, bl+2180)
	a = m.M
	Fn7085(m, l1, b+36, b+40, b+32)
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
	q = Fn6854(m, e, G, 0)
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
	Fn6845(m, cy, cz, cA, cB)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
h:
	Fn7097(m, l1, n, o, p)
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
	bc = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[94])))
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
	m.Env.PyErr_SetString(m, bI, bG+64609)
	a = m.M
	f = af
	goto a
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if r == 0 {
		ag = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ag + 55428
		bK = m.G15
		bL = *(*int32)(unsafe.Add(a, uint32(bK)))
		bM = m.Env.PyErr_Format(m, bL, ag+63452, b)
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[95])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[96])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[97])))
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
	E = Fn6815(m, D, aB, aC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 74698
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, aQ+63452, b+16)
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
	b8 = m.Env.Py_EnterRecursiveCall(m, b7+15237)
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
	aX = Fn7094(m, l0, F, b+44)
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
	m.Env.PyErr_SetString(m, cc, ca+46857)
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
	cj = m.Env.Py_EnterRecursiveCall(m, ci+15237)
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
	m.Env.PyErr_SetString(m, cn, cl+46857)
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
	Fn6772(m, cC)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6772(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	cE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6772(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn7097(m, l1, n, o, p)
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
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, al, bH, B, am, U, an, V, ao, W, bI, bJ, X, ap, Y int32
	var aq, C, bK, bL, bM, Z, bN, bO, ar, aa, ab, as, bP, at, au, ac int32
	var r, s, bQ, bR, bS, bT, av, bU, f, u, bV, bW, bX, aw, ax, ay int32
	var az, aA, bY, aB, bZ, aC, b0, b1, c, aD, b2, ad, b3, v, aE, aF int32
	var b4, b5, b6, aG, h, b7, aH, b8, aI, b9, ca, i, D, aJ, aK, cb int32
	var cc, ae, af, aL, aM, aN, aO, aP, t, w, aQ, cd, ce, e, aR, aS int32
	var aT, aU, cf, cg, aV, E, aW, ch, aX, ci, cj, ck, ag, F, aY, aZ int32
	var a0, a1, a2, a3, a4, cl, ah, cm, x, a5, a6, cn, co, cp, a7, d int32
	var cq, a8, cr, a9, ai, cs, ct, aj, ba, cu, cv, cw, cx, bb, bc, g int32
	var bd, be, cy, cz, bf, G, bg, cA, bh, cB, cC, cD, ak, H, bi, bj int32
	var bk, bl, bm, bn, bo, bp, I, J, K, L, y, N, O, bq, br, l int32
	var n, o, bs, bt, p, q, bu, bv, j, bw, k, P, bx, by, Q, bz int32
	var bA, z, R, cE, cF, cG, S, bB, bC, T, bD, bE, bF, A int32
	var cH int64
	_, _ = bM, cG
	bG = m.G0
	b = bG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	al = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	cH = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	if l3 == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto p
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto q
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 70620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, C+98279, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	bF = m.G1
	Fn7966(m, bF+70593, 1601, bF+1698)
	a = m.M
	A = 0
e:
	m.G0 = b + 80
	return A
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 70620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 24710
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+98279, b+32)
	a = m.M
	goto c
N:
	z = r + 2
	goto b
O:
	z = r + 3
	goto b
f:
	bU = m.G31
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bU == u {
		goto r
	}
	bV = m.G30
	if u == bV {
		goto r
	}
	bW = m.G5
	if u != bW {
		goto P
	}
r:
	bX = m.G31
	ax = base.B2i32(u == bX)
Q:
	if ax == 0 {
		goto R
	}
	ay = m.G30
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		k = ay
		goto g
	}
	aA = m.G30
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	k = aA
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		A = k
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		A = k
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	A = k
	goto e
s:
	ar = (2 - l2) & 3
	if ar == 0 {
		ac = l2
		goto S
	}
	aa = l2
	ab = b + 72 + l2<<2
	as = ar
T:
	bP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bP == 0 {
		z = aa
		goto b
	}
	at = aa + 1
	au = as + -1
	if au != 0 {
		aa = at
		ab = ab + 4
		as = au
		goto T
	}
	ac = at
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	r = ac
	s = b + 72 + ac<<2
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if bQ == 0 {
		z = r
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bR != 0 {
		goto V
	}
	z = r + 1
	goto b
K:
	Z = 0
	bN = m.G1
	bO = Fn8112(m, l3, am, b+56, Z, b+72, l2, B, bN+70620, Z)
	a = m.M
	if bO < Z {
		goto c
	}
	goto s
p:
	if l2 != 2 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto f
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = 0
	bI = m.G1
	bJ = Fn8112(m, l3, am, b+56, W, b+72, l2, B, bI+70620, W)
	a = m.M
	if bJ < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
L:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto q
V:
	bS = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bS == 0 {
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bT == 0 {
		goto O
	}
	av = r + 4
	if av != 2 {
		r = av
		s = s + 16
		goto U
	}
	goto f
a:
	bw = m.G1
	Fn7966(m, bw+70593, j, bw+1698)
	a = m.M
	k = 0
	goto g
P:
	aw = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto Q
	}
	j = 1602
	goto a
R:
	bY = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[100])))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aC == 0 {
		goto aa
	}
	b0 = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	c = b0
ab:
	if c != 0 {
		goto ac
	}
	j = 1604
	goto a
aa:
	b1 = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	c = b1
	goto ab
ac:
	aD = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[101])))
	ad = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ad, b3)
	a = m.M
	if v == 0 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		h = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
	h = v
t:
	b7 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[103])))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aI == 0 {
		goto ae
	}
	b9 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, h, aH)
	a = m.M
	i = b9
af:
	D = 1604
	if i == 0 {
		I = c
		J = h
		K = D
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G43
	if cb == cc {
		goto ag
	}
	aP = b + 60
	t = 0
	w = i
	aQ = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	e = Fn7958(m, w, aP, aQ)
	a = m.M
	if t == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if e != 0 {
		goto ai
	}
	I = c
	J = 0
	K = D
m:
	L = 0
	y = I
	N = J
	O = K
w:
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if L == 0 {
		p = N
		q = O
		goto o
	}
	l = L
	n = N
	o = O
h:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		p = n
		q = o
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		p = n
		q = o
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = n
	q = o
o:
	if p == 0 {
		j = q
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		j = q
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		j = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto a
y:
	I = c
	J = 0
	K = 1604
	goto m
ad:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto aj
	}
	b4 = m.G11
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aF, b5)
	a = m.M
	if b6 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aG = Fn7969(m, ad)
	a = m.M
	if aG == 0 {
		goto y
	}
	h = aG
	goto t
ae:
	ca = m.Env.PyObject_GetAttr(m, h, aH)
	a = m.M
	i = ca
	goto af
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
al:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aP = b + 56
	t = af
	w = ae
	aQ = 2
	goto ah
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G20
	if cf != cg {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV <= E {
		goto A
	}
	if E <= aV>>1 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ch+E<<2))) = e
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	a4 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[101])))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[105])))
	cm = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ah, cm)
	a = m.M
	if x == 0 {
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		d = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
	d = x
D:
	cq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[106])))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+64))
	if a9 == 0 {
		goto ap
	}
	ai = 1606
	cs = m.G1
	ct = m.Env.Py_EnterRecursiveCall(m, cs+15237)
	a = m.M
	if ct == 0 {
		goto aq
	}
	l = d
	n = 0
	o = ai
	goto h
am:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ag = 0
	F = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483646), ag)
	a = m.M
	if F == ag {
		L = e
		y = c
		N = ag
		O = D
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto i
A:
	aX = 0
	ci = m.Env.PyList_Append(m, c, e)
	a = m.M
	if ci < aX {
		L = e
		y = c
		N = aX
		O = D
		goto w
	}
	goto i
ao:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto E
	}
	cn = m.G11
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, a6, co)
	a = m.M
	if cp != 0 {
		goto ar
	}
	j = 1606
	goto a
E:
	a7 = Fn7969(m, ah)
	a = m.M
	if a7 != 0 {
		d = a7
		goto D
	}
	j = 1606
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
F:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cz = m.G20
	if cy != cz {
		goto as
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bf <= G {
		goto H
	}
	if G <= bf>>1 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bg + 1
at:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G + 1
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cA+G<<2))) = g
j:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	bm = m.G31
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		k = bm
		goto g
	}
	bo = m.G31
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	k = bo
	goto g
ap:
	bb = 0
	bc = m.Env.PyObject_Call(m, d, a8, bb)
	a = m.M
	if bc != 0 {
		g = bc
		goto F
	}
	l = d
	n = bb
	o = 1606
	goto h
aq:
	aj = 0
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, d, a8, aj)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ba != 0 {
		g = ba
		goto F
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu != 0 {
		l = d
		n = aj
		o = ai
		goto h
	}
	cv = m.G1
	cw = m.G12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+46857)
	a = m.M
	l = d
	n = aj
	o = ai
	goto h
J:
	I = g
	J = bp
	K = 1606
	goto m
as:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ak = 0
	H = m.Env.PyObject_VectorcallMethod(m, cD, b+56, int32(-2147483646), ak)
	a = m.M
	if H == ak {
		bp = ak
		goto J
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto j
H:
	bh = 0
	cB = m.Env.PyList_Append(m, f, g)
	a = m.M
	if bh <= cB {
		goto j
	}
	bp = bh
	goto J
}
func Fn8368(m *base.Module) int32 {
	a := m.M
	var am, b, G, c, p, an, ao, ap, aq, ar, as, H, d, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, I, q, aH, aI, aJ int32
	var aK, aL, aM, J, j, aN, aO, aP, aQ, aR, aS, aT, K, x, aU, aV int32
	var aW, aX, aY, L, r, aZ, a0, a1, a2, a3, a4, N, s, a5, a6, a7 int32
	var a8, a9, ba, O, k, bb, bc, bd, be, bf, bg, bh, P, e, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, Q, l, bu, bv, bw, bx int32
	var by, bz, bA, R, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ, S, y int32
	var bK, bL, bM, bN, T, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var U, z, bY, bZ, b0, b1, b2, V, A, b3, b4, b5, b6, b7, W, B int32
	var b8, b9, ca, cb, cc, X, t, cd, ce, cf, cg, ch, Y, u, ci, cj int32
	var ck, cl, cm, cn, Z, v, co, cp, cq, cr, cs, ct, aa, C, cu, cv int32
	var cw, cx, cy, ab, h, cz, cA, cB, cC, cD, cE, cF, cG, ac, n, cH int32
	var cI, cJ, cK, cL, cM, cN, ad, i, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var ae, o, cW, cX, cY, cZ, c0, c1, c2, af, w, c3, c4, c5, c6, c7 int32
	var c8, ag, ah, ai, E, aj, F, ak, al, D int32
	var c9, da, db, dc int64
	am = m.G0
	b = am - 176
	m.G0 = b
	G = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		D = G
		goto b
	}
	p = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	H = Fn8379(m, b+108, b+112, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	I = Fn8379(m, b+104, b+112, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	J = Fn8379(m, b+100, b+112, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	K = Fn8379(m, b+96, b+112, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))) = K
	if K == 0 {
		goto a
	}
	x = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[143])))
	L = Fn8379(m, b+92, b+112, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	N = Fn8379(m, b+88, b+112, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	O = Fn8379(m, b+84, b+112, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	P = Fn8379(m, b+80, b+112, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161]))) = P
	if P == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	Q = Fn8379(m, b+76, b+112, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172]))) = Q
	if Q == 0 {
		goto a
	}
	l = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	R = Fn8379(m, b+72, b+112, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	S = Fn8379(m, b+68, b+112, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186]))) = S
	if S == 0 {
		goto a
	}
	y = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	db = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(db, int64(32))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[190])))
	T = Fn8379(m, b+64, b+112, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191]))) = T
	if T == 0 {
		goto a
	}
	f = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	U = Fn8379(m, b+60, b+112, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199]))) = U
	if U == 0 {
		goto a
	}
	z = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[201])))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[202])))
	V = Fn8379(m, b+56, b+112, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203]))) = V
	if V == 0 {
		goto a
	}
	A = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[205])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[202])))
	W = Fn8379(m, b+52, b+112, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206]))) = W
	if W == 0 {
		goto a
	}
	B = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[208])))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[209])))
	X = Fn8379(m, b+48, b+112, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[210]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	dc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dc
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111])))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	Y = Fn8379(m, b+44, b+112, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[217])))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	Z = Fn8379(m, b+40, b+112, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[221])))
	aa = Fn8379(m, b+36, b+112, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[222]))) = aa
	if aa == 0 {
		goto a
	}
	C = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224])))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[225])))
	ab = Fn8379(m, b+32, b+112, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[226]))) = ab
	if ab == 0 {
		goto a
	}
	h = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	ac = Fn8379(m, b+28, b+112, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233]))) = ac
	if ac == 0 {
		goto a
	}
	n = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	cN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	ad = Fn8379(m, b+24, b+112, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237]))) = ad
	if ad == 0 {
		goto a
	}
	i = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	ae = Fn8379(m, b+20, b+112, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241]))) = ae
	if ae == 0 {
		goto a
	}
	o = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	af = Fn8379(m, b+16, b+112, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[245]))) = af
	if af == 0 {
		goto a
	}
	w = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[248])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[249])))
	ag = Fn8379(m, b+12, b+112, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[250]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		D = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	E = 0
	if ai == E {
		al = E
		goto c
	}
	D = E
b:
	m.G0 = b + 176
	return D
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		D = G
		goto b
	}
	F = -1
	ak = aj + F
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		D = F
		goto b
	}
	al = F
	goto c
}
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bg, b, bh, C, D, N, bi, bj, k, w, bk, bl, bm, x, O int32
	var l, q, y, bn, bo, bp, P, Q, R, S, bq, T, br, E, bs, r int32
	var U, V, bt, bu, bv, W, bw, bx, f, X, by, bz, c, Y, Z, d int32
	var aa, bA, z, bB, bC, bD, ab, bE, ac, ad, bF, bG, bH, bI, ae, af int32
	var bJ, ag, ah, bK, ai, bL, aj, bM, ak, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, F, bX, al, am, bY, an, ao, bZ, b0, b1, ap, b2, aq int32
	var ar, b3, b4, as, b5, b6, b7, at, au, b8, av, b9, aw, ca, ax, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, g, ay, az, aA, G, n, aB int32
	var aC, aD, aE, j, aF, aG, aH, aI, h, cl, aJ, cm, aK, cn, co, e int32
	var aL, aM, aN, aO, aP, cp, cq, cr, cs, ct, cu, cv, o, cw, cx, s int32
	var aQ, aR, cy, cz, H, I, aS, aT, aU, aV, t, p, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, A, a5, a6, a7, a8, a9, ba, u, bb, i, B int32
	var bc, bd, v int32
	var cA int64
	var cB, cC, be, J, cD, bf, K, cE float64
	_, _, _, _, _ = bm, bp, bV, cj, ct
	L = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	bh = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	if l3 == L {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 78
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 98896
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+98279, b+48)
	a = m.M
b:
	ba = m.G1
	Fn8378(m, ba+61, 192, ba+1789)
	a = m.M
	v = 0
f:
	m.G0 = b + 112
	return v
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		v = i
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		v = i
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		v = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = i
	goto f
t:
	i = 0
	goto c
d:
	bb = m.G1
	Fn8378(m, bb+61, u, bb+1789)
	a = m.M
	goto t
M:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto u
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bq = m.G5
	if q != bq {
		goto N
	}
	T = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[253])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[254])))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, br, E, bs)
	a = m.M
	if r == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		h = r
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
	h = r
v:
	cl = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[255])))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aK == 0 {
		goto P
	}
	cn = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, h, aJ)
	a = m.M
	e = cn
Q:
	if e == 0 {
		A = h
		goto w
	}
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
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if aO == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP != 0 {
		goto S
	}
R:
	cp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = m.G1
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+67404, b)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a9 = m.G1
	Fn8378(m, a9+61, 196, a9+1789)
	a = m.M
	goto t
T:
	if k == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	q = Fn8420(m, l, 9, 0)
	a = m.M
	if q != 0 {
		goto M
	}
	u = 194
	goto d
r:
	if l2 != 1 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	l = x
	goto l
s:
	bi = m.G1
	bj = Fn8419(m, l3, l1+l2<<2, b+104, b+100, l2, C, bi+78)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj < 0 {
		goto T
	}
	if l2 != 0 {
		l = k
		goto l
	}
	if k != 0 {
		l = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w + 78
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w + 98896
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+98279, b+80)
	a = m.M
	goto b
K:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto s
N:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[135])))
	f = Fn8371(m, bx)
	a = m.M
	if f != 0 {
		goto W
	}
	u = 199
	goto d
O:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto z
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, V, bu)
	a = m.M
	if bv != 0 {
		goto X
	}
	u = 196
	goto d
z:
	W = Fn8384(m, E)
	a = m.M
	if W != 0 {
		h = W
		goto v
	}
	u = 196
	goto d
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
W:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+104, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto A
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if c != 0 {
		goto Z
	}
	aD = 201
aa:
	aE = m.G1
	Fn8378(m, aE+61, aD, aE+1789)
	a = m.M
	j = 0
g:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if c == 0 {
		i = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		i = j
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		i = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = j
	goto c
Z:
	d = Fn8420(m, l, 9, 0)
	a = m.M
	if d == 0 {
		aD = 202
		goto aa
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G35
	if aa != bA {
		goto ab
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = m.G35
	if z != bB {
		goto ac
	}
	cB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.Env.PyFloat_FromDouble(m, base.F64_sub(cB, cC))
	a = m.M
	g = bC
a:
	if g != 0 {
		n = g
		goto e
	}
h:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aA = m.G1
	Fn8378(m, aA+61, 202, aA+1789)
	a = m.M
	j = 0
	goto g
e:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		j = n
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		j = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = n
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	n = c
	goto e
ab:
	bW = m.G36
	if aa != bW {
		goto ad
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G36
	if F != bX {
		goto ae
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(al) {
		goto af
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(am) {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = bY * (1 - am&3)
	if an != 0 {
		goto ag
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ao {
		n = c
		goto e
	}
	G = ao
	goto m
ac:
	bD = m.G36
	if z != bD {
		goto ah
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ab) {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = bE * (1 - ab&3)
	if ac != 0 {
		goto aj
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad < 1073741824 {
		G = ad
		goto m
	}
	n = c
	goto e
ah:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if bH&1 == 0 {
		goto n
	}
	bI = m.G35
	ae = *(*int32)(unsafe.Add(a, uint32(bI)+48))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto n
	}
	bJ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = bJ
	goto a
o:
	cD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bG = m.Env.PyFloat_FromDouble(m, base.F64_sub(cD, J))
	a = m.M
	g = bG
	goto a
ai:
	be = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(be, float64(-1)) != 0 {
		J = be
		goto o
	}
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF != 0 {
		goto h
	}
	J = float64(-1)
	goto o
aj:
	J = base.F64_convert_i32_s(ac)
	goto o
n:
	ag = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if ag == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto i
	}
	bK = m.G41
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if bK != ai {
		g = ai
		goto a
	}
	bL = m.G41
	aj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aj {
		goto i
	}
	bM = m.G41
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ak
	if ak != 0 {
		goto i
	}
	bN = m.G41
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 45
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 104
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, bS+98679, b+16)
	a = m.M
	goto h
ad:
	ck = m.Env.PyNumber_Subtract(m, c, d)
	a = m.M
	g = ck
	goto a
p:
	at = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if at == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto j
	}
	b8 = m.G41
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if b8 != av {
		g = av
		goto a
	}
	b9 = m.G41
	aw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aw {
		goto j
	}
	ca = m.G41
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ax
	if ax != 0 {
		goto j
	}
	cb = m.G41
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 45
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 104
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, cg+98679, b+32)
	a = m.M
	goto h
ae:
	b4 = m.G35
	if F != b4 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(as) {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = base.F64_convert_i32_s(b5 * (1 - as&3))
E:
	cE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b7 = m.Env.PyFloat_FromDouble(m, base.F64_sub(K, cE))
	a = m.M
	g = b7
	goto a
D:
	b2 = m.G36
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if aq == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto p
	}
	b3 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = b3
	goto a
af:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b1&1 == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap < 1073741824 {
		G = ap
		goto m
	}
	n = c
	goto e
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.Env.PyLong_FromSsize_t(m, bZ*(1-al&3)-an)
	a = m.M
	g = b0
	goto a
ak:
	bf = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bf, float64(-1)) != 0 {
		K = bf
		goto E
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 != 0 {
		goto h
	}
	K = float64(-1)
	goto E
P:
	co = m.Env.PyObject_GetAttr(m, h, aJ)
	a = m.M
	e = co
	goto Q
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if e == 0 {
		goto k
	}
	goto y
S:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[256])))
	o = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, cv)
	a = m.M
	if o == 0 {
		goto y
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[257])))
	s = m.Env.PyNumber_Add(m, o, cx)
	a = m.M
	if s == 0 {
		A = o
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto G
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G43
	if cy == cz {
		goto al
	}
	t = e
	p = 0
	aW = b + 108
	aX = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	aY = Fn8385(m, t, aW, aX)
	a = m.M
	if p == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	if aY != 0 {
		i = aY
		goto c
	}
	u = 196
	goto d
al:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
an:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	t = H
	p = I
	aW = b + 104
	aX = 2
	goto am
}
func Fn8504(m *base.Module) int32 {
	a := m.M
	var al, b, F, c, A, am, an, ao, ap, G, B, aq, ar, as, at, au int32
	var H, g, av, aw, ax, ay, az, aA, aB, aC, I, h, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, J, f, aL, aM, aN, aO, aP, aQ, aR, aS, aT, K int32
	var i, aU, aV, aW, aX, aY, aZ, a0, a1, L, w, a2, a3, a4, a5, a6 int32
	var a7, N, x, a8, a9, ba, bb, bc, bd, O, e, be, bf, bg, bh, bi int32
	var P, bj, bk, bl, bm, Q, l, bn, bo, bp, bq, br, bs, bt, R, n int32
	var bu, bv, bw, bx, by, bz, bA, S, y, bB, bC, bD, bE, bF, bG, T int32
	var z, bH, bI, bJ, bK, bL, bM, U, o, bN, bO, bP, bQ, bR, bS, bT int32
	var V, p, bU, bV, bW, bX, bY, bZ, b0, W, q, b1, b2, b3, b4, b5 int32
	var b6, b7, X, r, b8, b9, ca, cb, cc, cd, ce, Y, s, cf, cg, ch int32
	var ci, cj, ck, cl, Z, j, cm, cn, co, cp, cq, cr, cs, ct, aa, t int32
	var cu, cv, cw, cx, cy, cz, cA, ab, u, cB, cC, cD, cE, cF, cG, cH int32
	var ac, v, cI, cJ, cK, cL, cM, cN, cO, ad, k, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, ae, d, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var af, ag, ah, D, ai, E, aj, ak, C int32
	var c8 int64
	al = m.G0
	b = al - 128
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		C = F
		goto b
	}
	A = m.G1
	c8 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[260])))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[261])))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[262])))
	G = Fn8518(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[263]))) = G
	if G == 0 {
		goto a
	}
	B = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[260])))
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[266])))
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
	H = Fn8518(m, b+88, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274])))
	I = Fn8518(m, b+84, b+96, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[275]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	J = Fn8518(m, b+80, b+96, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285])))
	K = Fn8518(m, b+76, b+96, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	L = Fn8518(m, b+72, b+96, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291]))) = L
	if L == 0 {
		goto a
	}
	w = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[260])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[294])))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[295])))
	N = Fn8518(m, b+68, b+96, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[296]))) = N
	if N == 0 {
		goto a
	}
	x = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[260])))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[300])))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[301])))
	O = Fn8518(m, b+64, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[302]))) = O
	if O == 0 {
		goto a
	}
	e = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	Q = Fn8518(m, b+60, b+96, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308]))) = Q
	if Q == 0 {
		goto a
	}
	l = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260])))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	R = Fn8518(m, b+56, b+96, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[260])))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[316])))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[317])))
	S = Fn8518(m, b+52, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[318]))) = S
	if S == 0 {
		goto a
	}
	y = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[320])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[321])))
	T = Fn8518(m, b+48, b+96, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[322]))) = T
	if T == 0 {
		goto a
	}
	z = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[260])))
	bL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[325])))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[326])))
	U = Fn8518(m, b+44, b+96, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[327]))) = U
	if U == 0 {
		goto a
	}
	o = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[329])))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[330])))
	V = Fn8518(m, b+40, b+96, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[331]))) = V
	if V == 0 {
		goto a
	}
	p = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[333])))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[334])))
	W = Fn8518(m, b+36, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[335]))) = W
	if W == 0 {
		goto a
	}
	q = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[260])))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[337])))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[338])))
	X = Fn8518(m, b+32, b+96, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[339]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[260])))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[341])))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[326])))
	Y = Fn8518(m, b+28, b+96, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[342]))) = Y
	if Y == 0 {
		goto a
	}
	s = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[260])))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[344])))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[345])))
	Z = Fn8518(m, b+24, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[346]))) = Z
	if Z == 0 {
		goto a
	}
	j = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[325])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[348])))
	aa = Fn8518(m, b+20, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[349]))) = aa
	if aa == 0 {
		goto a
	}
	t = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[260])))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[329])))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[351])))
	ab = Fn8518(m, b+16, b+96, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[352]))) = ab
	if ab == 0 {
		goto a
	}
	u = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260])))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[333])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[354])))
	ac = Fn8518(m, b+12, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[355]))) = ac
	if ac == 0 {
		goto a
	}
	v = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[260])))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[337])))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[357])))
	ad = Fn8518(m, b+8, b+96, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[358]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[341])))
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[361])))
	ae = Fn8518(m, b+4, b+96, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[362]))) = ae
	if ae == 0 {
		goto a
	}
	d = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c7
	af = Fn8518(m, b, b+96, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[370]))) = af
	if af == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		C = 0
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	D = 0
	if ah == D {
		ak = D
		goto c
	}
	C = D
b:
	m.G0 = b + 128
	return C
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = ak
	goto b
a:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		C = F
		goto b
	}
	E = -1
	aj = ai + E
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		C = E
		goto b
	}
	ak = E
	goto c
}
func Fn8605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bD, b, bE, ad, ae, as, af, bF, bG, k, K, bH, bI, bJ, L int32
	var at, i, ag, c, au, N, bK, bL, bM, av, aw, ax, bN, ay, bO, az int32
	var bP, bQ, d, O, bR, aA, bS, bT, bU, aB, bV, bW, aC, bX, aD, aE int32
	var aF, aG, l, aH, aI, bY, bZ, ah, ai, aJ, aK, b0, P, Q, z, aj int32
	var ak, f, aL, aM, aN, aO, R, n, o, b1, al, aP, aQ, am, aR, aS int32
	var b2, p, aT, b3, b4, e, aU, aV, aW, aX, b5, b6, aY, b7, b8, b9 int32
	var ca, cb, an, aZ, cc, cd, a0, a1, a2, a3, ce, g, a4, cf, a5, cg int32
	var a6, ch, ci, h, ao, cj, a7, ck, a8, cl, cm, q, a9, ba, cn, co int32
	var r, cp, cq, A, bb, bc, bd, be, bf, bg, bh, cr, bi, bj, cs, ct int32
	var cu, cv, B, C, D, bk, bl, S, bm, bn, s, t, u, v, T, U int32
	var V, W, X, bo, bp, E, F, G, w, x, y, bq, br, Y, Z, aa int32
	var bs, bt, ap, bu, ab, bv, bw, bx, aq, H, I, by, bz, j, ac, bA int32
	var bB, bC, J int32
	var cw int64
	_, _, _, _, _ = bJ, bM, bU, ca, cv
	ar = 0
	bD = m.G0
	b = bD - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	bE = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	if l3 == ar {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 98896
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, N+98279, b+48)
	a = m.M
a:
	bC = m.G1
	Fn8517(m, bC+85450, 64, bC+2022)
	a = m.M
	J = 0
c:
	m.G0 = b + 128
	return J
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		J = j
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bA {
		J = j
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB
	if bB != 0 {
		J = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	J = j
	goto c
G:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	bN = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[372])))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if az == ax {
		goto H
	}
	bP = m.T0[az].(func(*base.Module, int32, int32) int32)(m, i, ay)
	a = m.M
	d = bP
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	O = 0
	if d == O {
		T = O
		goto f
	}
	bR = m.G5
	if d != bR {
		goto J
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 20833
	bS = m.G4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aA+98539, b)
	a = m.M
	T = O
f:
	U = 0
	V = c
	W = 66
	X = T
K:
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		E = U
		F = W
		G = X
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bp
	if bp != 0 {
		E = U
		F = W
		G = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	E = U
	F = W
	G = X
g:
	if E == 0 {
		Y = F
		Z = G
		goto h
	}
	w = E
	x = F
	y = G
i:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		Y = x
		Z = y
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		Y = x
		Z = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	Y = x
	Z = y
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ap = Z
	bu = Y
L:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bx = m.G1
	Fn8517(m, bx+85450, bu, bx+2022)
	a = m.M
	aq = 0
	if ap == aq {
		j = aq
		goto b
	}
	H = ap
	I = aq
r:
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		j = I
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		j = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = I
	goto b
M:
	if k == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	c = m.Env.PyList_New(m, ag)
	a = m.M
	if c != 0 {
		goto G
	}
	au = m.G1
	Fn8517(m, au+85450, 65, au+2022)
	a = m.M
	j = ag
	goto b
p:
	if l2 != 1 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	i = L
	goto l
q:
	af = 0
	bF = m.G1
	bG = Fn8592(m, l3, l1+l2<<2, b+104, af, b+100, l2, ad, bF+85637, af)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bG < af {
		goto M
	}
	if l2 != 0 {
		i = k
		goto l
	}
	if k != 0 {
		i = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 98896
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, K+98279, b+80)
	a = m.M
	goto a
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	goto q
H:
	bQ = m.Env.PyObject_GetAttr(m, i, ay)
	a = m.M
	d = bQ
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G9
	bW = m.G1
	if aB == bV {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[373])))
	bX = m.G28
	if aB != bX {
		goto Q
	}
P:
	aD = m.Env.PyDict_Size(m, d)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE <= 1073741823 {
		goto R
	}
	z = d
	aj = 1
	ak = aD
s:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	if z == 0 {
		T = O
		goto f
	}
	f = z
	aL = aj
	aM = ak
S:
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
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	n = R
	o = R
T:
	b1 = Fn8600(m, f, aM, b+124, b+116, b+120, aL)
	a = m.M
	switch b1 + 1 {
	case 0:
		B = n
		C = 66
		D = o
		goto U
	case 1:
		goto V
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if n == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	b2 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	e = m.Env.PyObject_VectorcallMethod(m, b4, b+104, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	if e == aW {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G17
	if aX == b5 {
		goto w
	}
	b6 = m.G5
	if e == b6 {
		goto w
	}
	aY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, aY+24481, b+16)
	a = m.M
v:
	B = am
	C = 65
	D = al
U:
	if D == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	S = 0
	if B != 0 {
		goto X
	}
	s = f
	t = c
	u = C
	v = S
d:
	if t == 0 {
		E = s
		F = u
		G = v
		goto g
	}
	U = s
	V = t
	W = u
	X = v
	goto K
x:
	f = l
	aL = aG
	aM = 0
	goto S
Q:
	if aC == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aG = 0
	l = m.Env.PyObject_VectorcallMethod(m, aC, b+104, int32(-2147483647), aG)
	a = m.M
	if l != 0 {
		goto Z
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	T = aH
	goto f
R:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + aF
	z = d
	aj = aF
	ak = aD
	goto s
e:
	z = P
	aj = 0
	ak = Q
	goto s
Y:
	b0 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	P = b0
	Q = 0
	goto e
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = m.G21
	if aI == bY {
		goto x
	}
	bZ = m.G20
	if aI == bZ {
		goto x
	}
	ah = m.Env.PyObject_GetIter(m, l)
	a = m.M
	ai = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		P = ah
		Q = ai
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		P = ah
		Q = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	P = ah
	Q = ai
	goto e
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	Fn8499(m, o)
	a = m.M
	Fn8499(m, n)
	a = m.M
	ce = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[376])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
aa:
	cf = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[377])))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if a6 == 0 {
		goto ab
	}
	ch = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	h = ch
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	ao = 67
	if h != 0 {
		goto ad
	}
	w = g
	x = ao
	y = c
	goto i
w:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cb <= an {
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an + 1
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cc+an<<2))) = e
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	n = am
	o = al
	goto T
ae:
	cd = m.Env.PyList_Append(m, c, e)
	a = m.M
	if cd != 0 {
		goto v
	}
	goto ag
ab:
	ci = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	h = ci
	goto ac
ad:
	cj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[378])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if a8 == 0 {
		goto ah
	}
	cl = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, h, a7)
	a = m.M
	q = cl
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q != 0 {
		goto aj
	}
	w = g
	x = ao
	y = c
	goto i
ah:
	cm = m.Env.PyObject_GetAttr(m, h, a7)
	a = m.M
	q = cm
	goto ai
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[379])))
	r = m.Env.PyUnicode_Join(m, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	if r == 0 {
		w = g
		x = ao
		y = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cq, b+104, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if A == 0 {
		ap = c
		bu = 67
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cr = m.G17
	if bh == cr {
		H = c
		I = A
		goto r
	}
	bi = m.G5
	if A == bi {
		H = c
		I = bi
		goto r
	}
	bj = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, bj+24481, b+32)
	a = m.M
	s = 0
	t = A
	u = 67
	v = c
	goto d
X:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(bm <= 1073741823) {
		s = f
		t = c
		u = C
		v = S
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		s = f
		t = c
		u = C
		v = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = f
	t = c
	u = C
	v = S
	goto d
}
func Fn8700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, aj, bJ, T, U, ak, V, al, bK, bL, am, bM, E, an, W int32
	var bN, F, bO, bP, bQ, G, ao, ap, H, aq, X, Y, ar, bR, I, as int32
	var r, c, at, bS, bT, bU, bV, n, bW, au, av, aw, bX, bY, bZ, J int32
	var ax, ay, az, aA, aB, aC, b0, Z, aD, b1, b2, b3, b4, aE, b5, b6 int32
	var aF, K, aG, aH, aI, aJ, j, aK, b7, aa, b8, s, aL, aM, b9, ca int32
	var cb, aN, g, cc, cd, ab, ac, aO, aP, aQ, aR, aS, t, o, aT, e int32
	var aU, aV, aW, aX, aY, aZ, ce, cf, L, a0, ad, a1, a2, a3, cg, N int32
	var ch, ci, cj, a4, f, ck, ae, O, cl, cm, cn, a5, k, P, co, cp int32
	var cq, a6, cr, cs, af, a7, a8, a9, ba, bb, bc, bd, ag, ct, h, Q int32
	var be, bf, cu, bg, bh, bi, p, ah, u, v, ai, bj, cv, bk, bl, bm int32
	var cw, bn, bo, bp, bq, br, bs, cx, cy, cz, bt, bu, q, bv, bw, bx int32
	var by, w, x, y, bz, z, A, B, bA, bB, l, d, i, bC, bD, R int32
	var bE, bF, S, bG, bH, C, D int32
	var cA int64
	_, _, _ = bQ, bW, bZ
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	cA = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68464
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	au = n + 5792
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	if l2 < 1 {
		goto M
	}
	av = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	if l2 < 1 {
		goto O
	}
	aw = n + 24710
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, n+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	az = m.G1
	Fn8647(m, az+68447, 59, az+2104)
	a = m.M
	C = b
	D = 0
e:
	m.G0 = C + 96
	return D
a:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if R == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if S == 0 {
		C = d
		D = i
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		C = d
		D = i
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		C = d
		D = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	C = d
	D = i
	goto e
t:
	if B == 0 {
		l = z
		d = b
		i = A
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		l = z
		d = b
		i = A
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		l = z
		d = b
		i = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = z
	d = b
	i = A
	goto a
c:
	bz = m.G1
	Fn8647(m, bz+68447, y, bz+2104)
	a = m.M
	z = w
	A = 0
	B = x
	goto t
u:
	if aC != 0 {
		goto Q
	}
	b0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[382])))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		l = c
		d = b
		i = Z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[382])))
	l = c
	d = b
	i = b2
	goto a
R:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aC = aB
		goto u
	}
	w = c
	x = aA
	y = 65
	goto c
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
S:
	bS = m.G31
	if c == bS {
		goto v
	}
	bT = m.G30
	if c == bT {
		goto v
	}
	bU = m.G5
	if c != bU {
		goto R
	}
v:
	bV = m.G31
	aC = base.B2i32(c == bV)
	goto u
p:
	switch l2 + -1 {
	case 0:
		X = 0
		goto w
	case 1:
		goto T
	default:
		goto J
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
q:
	bK = m.G1
	bL = Fn8694(m, l3, l1+l2<<2, b+64, b+56, l2, T, bK+68464)
	a = m.M
	if bL < 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am != 0 {
		W = am
		goto U
	}
	bM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[383])))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	W = E
U:
	if l2 != 0 {
		r = W
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bN != 0 {
		r = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 68464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+98279, b+32)
	a = m.M
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	goto q
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto r
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	if X != 0 {
		r = X
		goto f
	}
	bR = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[383])))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	r = I
	goto f
T:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	X = H
	goto w
K:
	au = n + 6863
	goto L
M:
	av = 1
	goto N
O:
	aw = n + 98896
	goto P
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+87)))
	if b4&16 != 0 {
		goto ab
	}
	j = c
k:
	aK = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[384])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[385])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b7, aa, b8)
	a = m.M
	if s == 0 {
		goto ac
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		g = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aL + 1
	g = s
x:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G43
	if cc == cd {
		goto ad
	}
	aS = b + 68
	t = g
	o = 0
	aT = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	e = Fn8674(m, t, aS, aT)
	a = m.M
	if o == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
af:
	aZ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	L = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto m
	}
	ad = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		a2 = ad
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1
ag:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if L == 0 {
		goto z
	}
	cg = m.G1
	N = m.Env.PyObject_Str(m, r)
	a = m.M
	if N == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[388])))
	ci = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cj = m.G17
	if ci == cj {
		f = N
		goto ah
	}
	a4 = Fn8701(m, N, ch)
	a = m.M
	if a4 == 0 {
		goto b
	}
	f = a4
ah:
	ck = m.G1
	ae = 0
	O = m.Env.PyObject_Str(m, L)
	a = m.M
	if O == ae {
		q = ae
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[388])))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = m.G17
	if cm == cn {
		k = O
		goto ai
	}
	a5 = Fn8701(m, O, cl)
	a = m.M
	if a5 == 0 {
		q = ae
		goto n
	}
	k = a5
ai:
	P = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = 7
	a7 = cr + cs + af
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a9 = 25
	ba = 31
	bb = 2
	bc = a8<<(uint(a9)%32)>>(uint(ba)%32) + int32(uint32(a8)>>(uint(bb)%32))&af | (a6<<(uint(a9)%32)>>(uint(ba)%32) + int32(uint32(a6)>>(uint(bb)%32))&af)
	bd = 4
	if bc < bd {
		goto aj
	}
	ag = bd
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(P+544288+ag<<2)))
	h = m.Env.PyUnicode_New(m, a7, ct)
	a = m.M
	if h == 0 {
		goto g
	}
	Q = ag >> 1
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if be&32 == 0 {
		goto al
	}
	if be&64 != 0 {
		goto am
	}
	bf = 28
an:
	bg = h + bf
ao:
	bh = int32(base.Ui32(int32(2147483647)) >> (uint(Q) % 32))
	if bh < a7 {
		goto A
	}
	bi = 0
	p = bi
	ah = bi
ap:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+ah)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v == 0 {
		bn = p
		goto aq
	}
	if bh-v < p {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ai&32 == 0 {
		goto ar
	}
	if ai&64 != 0 {
		goto as
	}
	bj = 28
at:
	bk = u + bj
au:
	if int32(uint32(ai)>>2)&7 != int32(1)<<(uint(Q)%32) {
		goto av
	}
	bl = v << (uint(Q) % 32)
	if bl == 0 {
		goto o
	}
	base.MemoryCopy(m, int32(int64(bg)+int64(p<<(uint(Q)%32))), bk, bl)
o:
	bn = v + p
aq:
	bo = ah + 4
	if bo != 20 {
		p = bn
		ah = bo
		goto ap
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	z = j
	A = h
	B = L
	goto t
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	K = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if K == 0 {
		w = c
		x = aF
		y = 68
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		j = K
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		j = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = K
	goto k
E:
	w = j
	x = 0
	y = 69
	goto c
ac:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ax
	}
	b9 = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aM, ca)
	a = m.M
	if cb == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aN = Fn8653(m, aa)
	a = m.M
	if aN == 0 {
		goto E
	}
	g = aN
	goto x
ad:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP + 1
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aS = b + 64
	t = ab
	o = ac
	aT = 2
	goto ae
z:
	w = j
	x = 0
	y = 69
	goto c
b:
	w = j
	x = L
	y = 70
	goto c
n:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if q == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
g:
	q = k
	goto n
aj:
	ag = bc
	goto ak
al:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bg = cu
	goto ao
am:
	bf = 20
	goto an
H:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
A:
	cx = m.G1
	cy = m.G44
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+52967)
	a = m.M
	goto H
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bk = cv
	goto au
as:
	bj = 20
	goto at
av:
	bm = 0
	cw = m.Env.PyUnicode_CopyCharacters(m, h, p, u, bm, v)
	a = m.M
	if cw < bm {
		goto H
	}
	goto o
	goto o
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bP, b, bQ, S, T, ao, bR, bS, s, J, bT, bU, bV, K, ap int32
	var e, aq, bW, bX, t, L, bY, bZ, b0, ar, as, at, b1, b2, c, au int32
	var av, aw, ax, ay, b3, az, b4, aA, b5, b6, b7, aB, b8, aC, aD, U int32
	var aE, n, b9, V, u, ca, aF, W, aG, X, aH, cb, v, d, f, aI int32
	var aJ, cc, cd, x, aK, aL, ce, aM, aN, aO, Y, cf, cg, ch, aP, aQ int32
	var aR, aS, aT, aU, aV, ci, aW, cj, Z, aa, ab, w, o, ck, aX, cl int32
	var cm, cn, co, cp, ac, cq, aY, ad, aZ, cr, a0, ae, a1, cs, ct, af int32
	var cu, h, a2, a3, cv, a4, g, a5, i, a6, a7, a8, a9, E, ba, bb int32
	var bc, bd, j, k, l, be, bf, ag, cw, cx, cy, bg, bh, bi, bj, bk int32
	var bl, bm, N, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ah, ai, aj int32
	var bx, y, z, A, B, C, by, O, bz, bA, bB, bC, bD, bE, bF, bG int32
	var p, D, q, F, G, bH, bI, bJ, bK, cz, ak, P, H, cA, al, Q int32
	var am, bL, r, R, bM, bN, bO, I int32
	var cB int64
	_, _ = bV, b0
	an = 0
	bP = m.G0
	b = bP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bQ = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == an {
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
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 12634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 98896
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, L+98279, b)
	a = m.M
b:
	bO = m.G1
	Fn8957(m, bO+12619, 47, bO+1199)
	a = m.M
	I = 0
f:
	m.G0 = b + 64
	return I
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		I = r
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		I = r
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		I = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	I = r
	goto f
A:
	if 1073741823 < al {
		r = Q
		goto c
	}
	bL = al + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bL
	if bL != 0 {
		r = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	r = Q
	goto c
g:
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	al = cA
	Q = P
	am = H
	goto A
d:
	if q == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	cz = m.G1
	Fn8957(m, cz+12619, G, F)
	a = m.M
	ak = 0
	if D == ak {
		r = ak
		goto c
	}
	P = ak
	H = D
	goto g
O:
	b4 = m.G5
	if c != b4 {
		goto P
	}
	aA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[394])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[395])))
	b7 = m.Env.PyObject_SetItem(m, e, b5, b6)
	a = m.M
	if -1 < b7 {
		goto Q
	}
	aB = m.G1
	Fn8957(m, aB+12619, 52, aB+1199)
	a = m.M
	b8 = m.G5
	P = 0
	H = b8
	goto g
B:
	b3 = m.G1
	az = 0
	p = az
	D = az
	q = ay
	F = b3 + 1199
	G = 49
	goto d
R:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
S:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[396])))
	c = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), t)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto C
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto D
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if c != 0 {
		goto O
	}
	ay = 0
	goto B
T:
	if s == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
k:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
U:
	bW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	bX = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[397])))
	if t != 0 {
		goto R
	}
	ay = e
	goto B
y:
	if l2 != 1 {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	e = K
	goto k
z:
	bR = m.G1
	bS = Fn8997(m, l3, l1+l2<<2, b+56, b+52, l2, S, bR+12634)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS < 0 {
		goto T
	}
	if l2 != 0 {
		e = s
		goto k
	}
	if s != 0 {
		e = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 12634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 98896
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+98279, b+32)
	a = m.M
	goto b
M:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto z
P:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	V = b9
X:
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	if u == 0 {
		goto Y
	}
	ca = m.G5
	if u != ca {
		goto Z
	}
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aF != 0 {
		V = aF
		goto X
	}
	W = 0
	v = W
	d = W
	f = W
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ab:
	aJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, cd, b+56, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto E
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	ce = m.G1
	if x == 0 {
		goto ac
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	aO = 0
	Y = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[394])))
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[395])))
	ch = m.Env.PyObject_SetItem(m, e, cf, cg)
	a = m.M
	if aO <= ch {
		goto ad
	}
	ah = Y + 1199
	ai = 61
	aj = aO
G:
	bx = 0
	y = bx
	z = bx
	A = ah
	B = ai
	C = aj
H:
	by = *(*int32)(unsafe.Add(a, uint32(n)+92))
	O = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = v
	if O == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if C == 0 {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = y
	D = c
	q = z
	F = A
	G = B
	goto d
Q:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		r = aC
		goto c
	}
	U = m.G5
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aE
	al = aE
	Q = U
	am = U
	goto A
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
ae:
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aH + 1
af:
	cb = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	v = u
	d = X
	f = cb
	goto aa
I:
	bw = 0
	y = bw
	z = bw
	A = ab
	B = aa
	C = Z
	goto H
a:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		P = bt
		H = c
		goto g
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	P = bv
	H = c
	goto g
o:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
ac:
	aV = 57
	ci = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+88))
	cj = m.G89
	Z = 0
	if aW != 0 {
		goto ag
	}
	ah = ci + 1199
	ai = aV
	aj = Z
	goto G
ad:
	if d == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU == 0 {
		goto o
	}
	goto a
ag:
	if x != 0 {
		goto ah
	}
	aa = 57
ai:
	if x != 0 {
		goto aj
	}
	ab = ce + 1199
ak:
	w = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cj)))
	if w == o {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	if aX&67108864 == 0 {
		goto al
	}
	cl = Fn9006(m, w, o)
	a = m.M
	af = cl
J:
	if af == 0 {
		goto I
	}
r:
	cu = m.G1
	Fn8957(m, cu+12619, aa, ab)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(n)+88))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = a2
	if h != 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	j = a4
	k = a2
	l = cv
e:
	if l == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	ag = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[394])))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[400])))
	cy = m.Env.PyObject_SetItem(m, e, cw, cx)
	a = m.M
	if 0 <= cy {
		goto an
	}
	y = h
	z = j
	A = ag + 1199
	B = 59
	C = k
	goto H
ah:
	aa = 0
	goto ai
aj:
	ab = 0
	goto ak
al:
	cm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+84))
	if -1 < cn {
		goto h
	}
	if -1 < aX {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if co&1073741824 == 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cp&64 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if ac == 0 {
		goto ao
	}
	cq = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 1 <= aY {
		goto ap
	}
	ah = cq + 1199
	ai = aV
	aj = Z
	goto G
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, w, o)
	a = m.M
	af = ct
	goto J
ao:
	ae = w
aq:
	if ae == 0 {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a1 != o {
		ae = a1
		goto aq
	}
	goto r
ap:
	ad = ac + 16
	aZ = aY
as:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cr == o {
		goto r
	}
	a0 = aZ + -1
	if a0 != 0 {
		ad = ad + 4
		aZ = a0
		goto as
	}
	goto I
ar:
	cs = m.G14
	af = base.B2i32(o == cs)
	goto J
am:
	g = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a5 + 1
at:
	i = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	if i == 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = h
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if i == 0 {
		j = 0
		k = g
		l = E
		goto e
	}
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		j = i
		k = g
		l = E
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		j = i
		k = g
		l = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	k = g
	l = E
	goto e
L:
	if i != 0 {
		goto aw
	}
	j = 0
	k = g
	l = E
	goto e
an:
	if k == 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = v
	if N == 0 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto w
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if f == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bz, b, G, t, aa, H, ab, I, ac, J, ad, K, ae, L, af int32
	var bA, bB, N, ag, O, ah, P, ai, Q, aj, R, ak, u, bC, bD, bE int32
	var bF, bG, al, S, am, T, bH, an, ao, U, i, j, bI, bJ, bK, bL int32
	var ap, bM, aq, ar, V, as, bN, c, bO, at, bP, bQ, au, av, bR, aw int32
	var bS, ax, bT, bU, ay, az, aA, f, bV, aB, bW, aC, bX, bY, aD, aE int32
	var aF, bZ, aG, b0, aH, b1, b2, aI, g, b3, aJ, b4, aK, b5, b6, aL int32
	var aM, aN, aO, b7, W, b8, n, aP, aQ, b9, ca, cb, aR, e, cc, cd int32
	var X, Y, aS, aT, aU, aV, o, aW, k, aX, h, aY, aZ, a0, a1, ce int32
	var a2, cf, a3, cg, ch, a4, a5, a6, a7, a8, a9, p, q, ba, bb, d int32
	var bc, l, v, bd, be, w, bf, bg, x, bh, bi, y, bj, bk, z, bl int32
	var bm, r, A, ci, cj, ck, B, bn, bo, C, bp, bq, D, br, bs, E int32
	var bt, bu, F, bv, bw, bx, s int32
	var by, cl, cm, cn int64
	_, _ = bE, ck
	Z = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	G = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == Z {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto p
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, u+98279, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	bx = m.G1
	Fn9254(m, bx+79991, 418, bx+1766)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, A+98279, b+32)
	a = m.M
	goto c
H:
	r = j + 2
	goto b
I:
	r = j + 3
	goto b
f:
	bM = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[404])))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if at == 0 {
		goto J
	}
	bP = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, as)
	a = m.M
	au = bP
K:
	av = 0
	if av <= au {
		goto L
	}
	d = 419
a:
	bc = m.G1
	Fn9254(m, bc+79991, d, bc+1766)
	a = m.M
	l = av
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		s = l
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		s = l
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto e
v:
	al = (1 - l2) & 3
	if al == 0 {
		U = l2
		goto M
	}
	S = b + 96 + l2<<2
	am = al
	T = l2
N:
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH == 0 {
		r = T
		goto b
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		S = S + 4
		am = ao
		T = an
		goto N
	}
	U = an
M:
	if uint32(l2+-2) < 3 {
		goto f
	}
	i = b + 96 + U<<2
	j = U
O:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if bI == 0 {
		r = j
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bJ != 0 {
		goto P
	}
	r = j + 1
	goto b
E:
	bF = m.G1
	bG = Fn9343(m, l3, aa, b+64, b+96, l2, t, bF+81865)
	a = m.M
	if bG < 0 {
		goto c
	}
	goto v
p:
	if l2 != 5 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto f
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	bA = m.G1
	bB = Fn9343(m, l3, aa, b+64, b+96, l2, t, bA+81865)
	a = m.M
	if bB < 0 {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto v
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto r
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto s
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	goto t
P:
	bK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bK == 0 {
		goto H
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bL == 0 {
		goto I
	}
	ap = j + 4
	if ap != 5 {
		i = i + 16
		j = ap
		goto O
	}
	goto f
J:
	bQ = m.Env.PyObject_SetAttr(m, c, aq, as)
	a = m.M
	au = bQ
	goto K
L:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[405])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if ax == 0 {
		goto aa
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, V)
	a = m.M
	ay = bT
ab:
	if 0 <= ay {
		goto ac
	}
	d = 420
	goto a
aa:
	bU = m.Env.PyObject_SetAttr(m, c, aw, V)
	a = m.M
	ay = bU
	goto ab
ac:
	az = 421
	aA = m.Env.PyObject_Size(m, V)
	a = m.M
	if aA == -1 {
		d = az
		goto a
	}
	f = m.Env.PyLong_FromSsize_t(m, aA)
	a = m.M
	if f == 0 {
		d = az
		goto a
	}
	bV = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[406])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aC == 0 {
		goto ad
	}
	bX = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, f)
	a = m.M
	aD = bX
ae:
	if 0 <= aD {
		goto af
	}
	p = 421
	q = f
w:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		d = p
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = p
	goto a
ad:
	bY = m.Env.PyObject_SetAttr(m, c, aB, f)
	a = m.M
	aD = bY
	goto ae
af:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bZ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[407])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aH == 0 {
		goto ag
	}
	b1 = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, ar)
	a = m.M
	aI = b1
ah:
	if 0 <= aI {
		goto ai
	}
	d = 422
	goto a
ag:
	b2 = m.Env.PyObject_SetAttr(m, c, aG, ar)
	a = m.M
	aI = b2
	goto ah
ai:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		d = 423
		goto a
	}
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[408])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aK == 0 {
		goto aj
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, g)
	a = m.M
	aL = b5
ak:
	if 0 <= aL {
		goto al
	}
	p = 423
	q = g
	goto w
aj:
	b6 = m.Env.PyObject_SetAttr(m, c, aJ, g)
	a = m.M
	aL = b6
	goto ak
al:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aO = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[409])))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[410])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, b7, W, b8)
	a = m.M
	if n == 0 {
		goto am
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		e = n
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
	e = n
z:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G43
	if cc == cd {
		goto an
	}
	o = e
	aW = b + 68
	k = 0
	aX = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = Fn9246(m, o, aW, aX)
	a = m.M
	if k == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if h != 0 {
		goto ap
	}
	d = 424
	goto a
am:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	b9 = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aQ, ca)
	a = m.M
	if cb != 0 {
		goto aq
	}
	d = 424
	goto a
B:
	aR = Fn9257(m, W)
	a = m.M
	if aR != 0 {
		e = aR
		goto z
	}
	d = 424
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
an:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = X
	aW = b + 64
	k = Y
	aX = 2
	goto ao
ap:
	ce = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[411])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if a3 == 0 {
		goto at
	}
	cg = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, h)
	a = m.M
	a4 = cg
au:
	if 0 <= a4 {
		goto av
	}
	p = 424
	q = h
	goto w
at:
	ch = m.Env.PyObject_SetAttr(m, c, a2, h)
	a = m.M
	a4 = ch
	goto au
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		l = a7
		goto u
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	l = a9
	goto u
}
func Fn9605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, bH, b, g, Z, aa, l, ab, ac, bI, Q, R, ad, ae, af, bJ int32
	var bK, n, ag, ah, ai, aj, ak, al, am, an, ao, ap, D, aq, E, bL int32
	var bM, bN, h, t, bO, bP, bQ, ar, as, at, F, S, bR, bS, bT, au int32
	var av, bU, bV, o, aw, ax, bW, ay, bX, az, bY, bZ, e, aA, aB, aC int32
	var i, b0, aD, T, U, b1, b2, aE, b3, b4, b5, b6, aF, G, aG, aH int32
	var aI, aJ, aK, aL, b7, aM, b8, aN, b9, ca, j, H, cb, aO, cc, aP int32
	var cd, ce, f, I, aQ, cf, aR, aS, aT, aU, cg, V, ch, A, aV, aW int32
	var ci, cj, ck, aX, aY, k, cl, aZ, cm, a0, cn, co, p, J, a1, cp int32
	var cq, W, X, a2, a3, a4, a5, a6, a7, y, B, a8, a9, ba, bb, bc int32
	var bd, Y, be, q, cr, bf, cs, bg, ct, cu, bh, bi, bj, bk, bl, bm int32
	var bn, r, u, v, w, bo, bp, K, L, N, bq, br, c, d, bs, z int32
	var C, bt, bu, O, bv, bw, bx, by, bz, bA, bB, P, cv, cw, cx, bC int32
	var bD, bE, bF, bG, x int32
	var cy int64
	_, _ = bN, cx
	s = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == s {
		x = s
		goto c
	}
	Z = 1
	if Z < l2 {
		goto F
	}
	aa = Z
G:
	l = m.Env.PyTuple_FromArray(m, l1+4, aa+-1)
	a = m.M
	if l != 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		x = s
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac == 0 {
		bB = s
		goto j
	}
	x = s
c:
	m.G0 = b + 80
	return x
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bG = m.G1
	Fn9448(m, bG+12211, 492, bG+741)
	a = m.M
	x = s
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 98896
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, P+98279, b+32)
	a = m.M
	goto b
j:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = bB
	goto c
H:
	bI = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto n
	}
	if l2 == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
I:
	ae = 1
	if l2 < ae {
		goto K
	}
	af = ae
L:
	bJ = m.G1
	bK = Fn9537(m, l3, l1+l2<<2, b+64, g, b+60, af, Q, bJ+12525, 1)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK < 0 {
		goto M
	}
	if 0 < l2 {
		h = n
		goto e
	}
	ag = (1 - l2) & 7
	if ag == 0 {
		al = l2
		goto N
	}
	ah = l2
	ai = ag
O:
	if n == 0 {
		goto m
	}
	aj = ah + 1
	ak = ai + -1
	if ak != 0 {
		ah = aj
		ai = ak
		goto O
	}
	al = aj
N:
	if uint32(l2+6) < 7 {
		h = n
		goto e
	}
	am = al + -1
P:
	if n == 0 {
		goto m
	}
	an = am + 8
	if an != 0 {
		am = an
		goto P
	}
	h = n
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto Q
	}
	bO = m.G1
	bP = m.G6
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.Env.PyErr_SetString(m, bQ, bO+46286)
	a = m.M
R:
	c = 0
	d = 493
a:
	bs = m.G1
	Fn9448(m, bs+12211, d, bs+741)
	a = m.M
	z = c
	C = 0
o:
	if z == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		x = C
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		x = C
		goto c
	}
	bB = C
	goto j
F:
	aa = l2
	goto G
n:
	if l2 < 1 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	h = D
	goto e
K:
	af = l2
	goto L
M:
	if n == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 98896
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+98279, b)
	a = m.M
	goto b
U:
	bW = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[413])))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if az == 0 {
		goto V
	}
	bY = m.T0[az].(func(*base.Module, int32, int32) int32)(m, o, ay)
	a = m.M
	e = bY
W:
	if e != 0 {
		goto X
	}
	aA = 0
	r = o
	u = aA
	v = 493
	w = aA
d:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if w == 0 {
		c = u
		d = v
		goto a
	}
	K = u
	L = v
	N = w
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		c = K
		d = L
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		c = K
		d = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = K
	d = L
	goto a
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	as = b + 68
	at = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[414])))
	S = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[415])))
	if S != bR {
		goto aa
	}
	au = 24
ab:
	av = *(*int32)(unsafe.Add(a, uint32(F+au)))
	if av == 0 {
		goto r
	}
	bU = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, as, -2147483646, 0)
	a = m.M
	o = bU
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if o != 0 {
		goto U
	}
	goto R
r:
	bV = m.Env.PyObject_VectorcallDict(m, F, as, int32(-2147483646), int32(0))
	a = m.M
	o = bV
	goto ac
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bS&8 == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)+28))
	au = bT
	goto ab
V:
	bZ = m.Env.PyObject_GetAttr(m, o, ay)
	a = m.M
	e = bZ
	goto W
X:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	i = m.Env.PyDict_Copy(m, g)
	a = m.M
	if i == 0 {
		K = 0
		L = 493
		N = e
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+64))
	if aD == 0 {
		goto ad
	}
	T = 0
	U = 493
	b1 = m.G1
	b2 = m.Env.Py_EnterRecursiveCall(m, b1+15237)
	a = m.M
	if b2 != 0 {
		r = i
		u = T
		v = U
		w = e
		goto d
	}
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, e, l, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aE != 0 {
		G = aE
		goto u
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		r = i
		u = T
		v = U
		w = e
		goto d
	}
	b4 = m.G1
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+46857)
	a = m.M
	r = i
	u = T
	v = U
	w = e
	goto d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	b7 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[416])))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aN == 0 {
		goto ae
	}
	b9 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	j = b9
af:
	H = 494
	if j != 0 {
		goto ag
	}
	c = 0
	d = H
	goto a
ad:
	aF = m.Env.PyObject_Call(m, e, l, i)
	a = m.M
	if aF != 0 {
		G = aF
		goto u
	}
	r = i
	u = 0
	v = 493
	w = e
	goto d
ae:
	ca = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	j = ca
	goto af
ag:
	cb = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[417])))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aP == 0 {
		goto ah
	}
	cd = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, j, aO)
	a = m.M
	f = cd
ai:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < I {
		goto y
	}
	aQ = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cf = m.G5
	if f != cf {
		goto ak
	}
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		q = aR
		goto z
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	q = aT
z:
	cr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[418])))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if bg == 0 {
		goto al
	}
	ct = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, h, bf, q)
	a = m.M
	bh = ct
am:
	bi = 0
	if bi <= bh {
		goto an
	}
	r = q
	u = f
	v = 495
	w = bi
	goto d
ah:
	ce = m.Env.PyObject_GetAttr(m, j, aO)
	a = m.M
	f = ce
	goto ai
h:
	cl = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[419])))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a0 == 0 {
		goto ao
	}
	cn = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, k, aZ)
	a = m.M
	p = cn
ap:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if p == 0 {
		goto aq
	}
	if 1073741823 < J {
		goto A
	}
	a1 = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cq = m.G43
	if cp == cq {
		goto ar
	}
	a6 = -2147483647
	a7 = b + 68
	y = 0
	B = p
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	a8 = 0
	a9 = Fn9439(m, B, a7, a6, a8)
	a = m.M
	if y == a8 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if a9 != 0 {
		q = a9
		goto z
	}
	c = f
	d = 495
	goto a
aj:
	if I <= 1073741823 {
		goto at
	}
	c = 0
	d = H
	goto a
ak:
	aU = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[420])))
	V = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[421])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cg, V, ch)
	a = m.M
	if A == 0 {
		goto au
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		k = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aV + 1
	k = A
	goto h
au:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto C
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aW, cj)
	a = m.M
	if ck != 0 {
		goto av
	}
	c = f
	d = 495
	goto a
C:
	aX = Fn9455(m, V)
	a = m.M
	if aX != 0 {
		k = aX
		goto h
	}
	c = f
	d = 495
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
at:
	aY = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		c = 0
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = 0
	d = H
	goto a
ao:
	co = m.Env.PyObject_GetAttr(m, k, aZ)
	a = m.M
	p = co
	goto ap
aq:
	Y = 495
	if 1073741823 < J {
		c = f
		d = Y
		goto a
	}
	be = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		c = f
		d = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = f
	d = Y
	goto a
ar:
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + 1
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	a6 = 2
	a7 = b + 64
	y = X
	B = W
	goto as
al:
	cu = m.Env.PyObject_SetAttr(m, h, bf, q)
	a = m.M
	bh = cu
	goto am
an:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		z = f
		C = bl
		goto o
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	z = f
	C = bn
	goto o
}
func Fn9942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cg, b, ch, af, ag, aI, ah, ci, cj, u, O, ck, cl, cm, P int32
	var aJ, k, aK, j, Q, cn, co, cp, aL, aM, cq, aN, cr, aO, cs, ct int32
	var e, aP, aQ, cu, cv, aR, aS, aT, R, cw, aU, ai, aj, aV, cx, S int32
	var ak, T, U, aW, V, d, y, aX, v, g, h, cy, cz, aY, cA, al int32
	var aZ, am, a0, an, a1, ao, a2, a3, cB, cC, cD, ap, a4, a5, a6, a7 int32
	var a8, a9, ba, c, bb, cE, cF, bc, bd, W, be, cG, bf, aq, bg, bh int32
	var z, cH, cI, cJ, cK, ar, bi, bj, cL, cM, cN, X, bk, as, bl, bm int32
	var at, bn, A, B, bo, bp, f, bq, br, cO, au, w, C, bs, cP, cQ int32
	var bt, bu, bv, bw, bx, l, n, by, bz, bA, bB, cR, bC, cS, bD, cT int32
	var cU, i, bE, av, bF, cV, cW, x, bG, aw, bH, bI, bJ, cX, ax, cY int32
	var ay, bK, bL, Y, az, aA, bM, bN, bO, cZ, bP, bQ, c0, c1, c2, Z int32
	var bR, bS, bT, bU, aa, ab, ac, ad, bV, aB, D, aC, aD, aE, aF, aG int32
	var bW, bX, E, F, G, H, I, J, bY, bZ, o, p, q, r, s, t int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, K, cc, L, ae int32
	var cd, ce, cf, N int32
	var c3 int64
	_, _, _, _, _ = cm, cp, cK, cN, c2
	aH = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	ch = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	if l3 == aH {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto a
	}
	if af == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 22754
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 98896
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, Q+98279, b+48)
	a = m.M
a:
	cf = m.G1
	Fn9771(m, cf+22732, 484, cf+2156)
	a = m.M
	N = 0
c:
	m.G0 = b + 128
	return N
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = L
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cd {
		N = L
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		N = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = L
	goto c
b:
	cc = m.G1
	Fn9771(m, cc+22732, K, cc+2156)
	a = m.M
	L = aK
	goto w
Q:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[423])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto R
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, k, aN)
	a = m.M
	e = cs
S:
	if e != 0 {
		goto T
	}
	aP = 0
	ai = aP
	aj = aP
x:
	aV = 0
	o = ai
	p = 493
	q = 0
	r = aj
	s = aV
	t = aV
d:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if o == 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if s == 0 {
		K = p
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		K = p
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		K = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	K = p
	goto b
U:
	if u == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
m:
	aK = 0
	j = m.Env.PyList_New(m, aK)
	a = m.M
	if j != 0 {
		goto Q
	}
	K = 492
	goto b
u:
	if l2 != 1 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	k = P
	goto m
v:
	ah = 0
	ci = m.G1
	cj = Fn9873(m, l3, l1+l2<<2, b+112, ah, b+108, l2, af, ci+22754, ah)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cj < ah {
		goto U
	}
	if l2 != 0 {
		k = u
		goto m
	}
	if u != 0 {
		k = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 22754
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 98896
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, O+98279, b+80)
	a = m.M
	goto a
O:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	goto v
R:
	ct = m.Env.PyObject_GetAttr(m, k, aN)
	a = m.M
	e = ct
	goto S
e:
	aX = 0
	v = V
	g = aX
	h = aX
X:
	if y != 0 {
		goto Y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = m.G20
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cy != cz {
		goto Z
	}
	if aY <= v {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cA+v<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aZ < 1073741824 {
		an = al
		a1 = aZ
		goto z
	}
	ao = al
A:
	ba = v + 1
	c = ao
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G21
	if bb == cE {
		goto ab
	}
	cF = m.G20
	if bb != cF {
		goto ac
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc != 2 {
		z = bc
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < be {
		bf = bd
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = be + 1
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = cG
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bg <= 1073741823 {
		bm = W
		at = aq
		bn = bg
		goto C
	}
	A = W
	B = aq
D:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		l = A
		n = B
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp == 0 {
		bv = c
		bw = A
		bx = B
		goto E
	}
	l = A
	n = B
g:
	if g == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	cR = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[424])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bD == 0 {
		goto ae
	}
	cT = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, k, bC)
	a = m.M
	i = cT
af:
	bE = 492
	av = 0
	if i == av {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	x = m.Env.PyObject_VectorcallMethod(m, cW, b+112, int32(-2147483645), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto p
	}
	aw = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		bI = aw
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH
ah:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if x == 0 {
		goto F
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cX <= ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax + 1
	cY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cY+ax<<2))) = x
	Y = 0
q:
	az = 0
	if Y == az {
		v = ba
		g = l
		h = n
		goto X
	}
	aB = x
	D = l
	aC = n
	aD = bE
	aE = av
	aF = az
	aG = az
G:
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	E = aC
	F = aB
	G = aD
	H = aE
	I = aF
	J = aG
aj:
	if E == 0 {
		o = F
		p = G
		q = H
		r = d
		s = I
		t = J
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		o = F
		p = G
		q = H
		r = d
		s = I
		t = J
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		o = F
		p = G
		q = H
		r = d
		s = I
		t = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = F
	p = G
	q = H
	r = d
	s = I
	t = J
	goto d
I:
	if 1073741823 < ak {
		V = S
		d = T
		y = U
		goto e
	}
	aW = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		V = S
		d = T
		y = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = S
	d = T
	y = U
	goto e
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	S = -1
	ak = cx
	T = R
	U = aU
	goto I
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = m.G20
	if aQ == cu {
		goto al
	}
	cv = m.G21
	if aQ != cv {
		goto am
	}
al:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto an
	}
	V = 0
	d = e
	y = 0
	goto e
am:
	R = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if R != 0 {
		goto ao
	}
	ai = e
	aj = 0
	goto x
an:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 0
	S = aT
	ak = aS
	T = e
	U = aT
	goto I
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cw)+112))
	if aU != 0 {
		goto ak
	}
	ai = e
	aj = R
	goto x
r:
	bV = 493
	if g == 0 {
		E = h
		F = aa
		G = bV
		H = ab
		I = ac
		J = ad
		goto aj
	}
	aB = aa
	D = g
	aC = h
	aD = bV
	aE = ab
	aF = ac
	aG = ad
	goto G
J:
	aa = 0
	ab = bS
	ac = bT
	ad = bU
	goto r
h:
	bR = 0
	aa = c
	ab = bR
	ac = bR
	ad = Z
	goto r
K:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	cZ = Fn9908(m)
	a = m.M
	if cZ != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = m.G1
	if w != 0 {
		goto aq
	}
	bQ = 24710
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + bQ
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bP+49421, b+32)
	a = m.M
ap:
	bS = w
	bT = 0
	bU = 0
	goto J
as:
	aA = 0
	aB = aA
	D = l
	aC = n
	aD = bE
	aE = av
	aF = aA
	aG = aA
	goto G
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if g == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	L = j
	goto w
Y:
	a2 = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a2 != 0 {
		ba = v
		c = a2
		goto aa
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto f
	}
	cB = m.G22
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = Fn9795(m, a3, cC)
	a = m.M
	if cD != 0 {
		goto at
	}
	ap = 0
	bS = ap
	bT = ap
	bU = ap
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
	ao = an
	goto A
Z:
	if aY <= v {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a0 {
		ao = am
		goto A
	}
	an = am
	a1 = a0
	goto z
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	l = bw
	n = bx
	goto g
ac:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto au
	}
	Z = 0
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(at))) = bn + 1
	A = bm
	B = at
	goto D
av:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bk + 1
aw:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= bl {
		A = X
		B = as
		goto D
	}
	bm = X
	at = as
	bn = bl
	goto C
B:
	if z < 3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G25
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+98363, b)
	a = m.M
	Z = 0
	goto h
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh == 2 {
		goto av
	}
	z = bh
	goto B
ax:
	ar = 0
	if z < ar {
		Z = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	bi = m.G1
	if z == 1 {
		goto ay
	}
	bj = 24710
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + bj
	cL = m.G25
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bi+49421, b+16)
	a = m.M
	Z = ar
	goto h
ay:
	bj = 98896
	goto az
au:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	w = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w == 0 {
		bM = 0
		goto K
	}
	C = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		bM = 1
		goto K
	}
	bs = 0
	cP = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn9907(m, cP, 2)
	a = m.M
	if !(bs <= cQ) {
		aa = bs
		ab = w
		ac = f
		ad = C
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		l = w
		n = C
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		l = w
		n = C
		goto g
	}
	bv = f
	bw = w
	bx = C
	goto E
ae:
	cU = m.Env.PyObject_GetAttr(m, k, bC)
	a = m.M
	i = cU
	goto af
F:
	goto as
ai:
	ay = m.Env.PyList_Append(m, j, x)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		Y = ay
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		Y = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	Y = ay
	goto q
aq:
	bQ = 98896
	goto ar
}
func Fn9943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cj, b, ck, af, ag, aI, ah, cl, cm, v, O, cn, co, cp, P int32
	var aJ, n, aK, k, Q, cq, cr, cs, aL, aM, ct, aN, cu, aO, cv, cw int32
	var e, aP, aQ, cx, cy, aR, aS, aT, R, cz, aU, ai, aj, aV, cA, ak int32
	var S, T, U, aW, V, d, y, aX, g, w, h, cB, cC, aY, cD, al int32
	var aZ, am, a0, a1, an, ao, a2, a3, cE, cF, cG, ap, a4, a5, a6, a7 int32
	var a8, a9, c, ba, bb, cH, cI, bc, bd, W, be, cJ, bf, aq, bg, bh int32
	var z, cK, cL, cM, cN, ar, bi, bj, cO, cP, cQ, X, bk, as, bl, bm int32
	var bn, at, A, B, bo, bp, f, bq, br, cR, au, x, C, bs, cS, cT int32
	var bt, bu, bv, bw, bx, i, o, by, bz, bA, bB, cU, bC, cV, bD, cW int32
	var cX, j, bE, av, bF, cY, cZ, aw, bG, ax, bH, bI, bJ, l, bK, c0 int32
	var ay, c1, az, bL, bM, Y, aA, bN, bO, bP, bQ, bR, c2, bS, bT, c3 int32
	var c4, c5, Z, bU, bV, bW, bX, aa, ab, ac, ad, bY, D, aB, aC, aD int32
	var aE, aF, aG, bZ, b0, E, F, G, H, I, J, b1, b2, p, q, r int32
	var s, t, u, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, K int32
	var cf, L, ae, cg, ch, ci, N int32
	var c6 int64
	_, _, _, _, _ = cp, cs, cN, cQ, c5
	aH = 0
	cj = m.G0
	b = cj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	ck = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	if l3 == aH {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto a
	}
	if af == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 20833
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 98896
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, Q+98279, b+48)
	a = m.M
a:
	ci = m.G1
	Fn9771(m, ci+20811, 495, ci+2156)
	a = m.M
	N = 0
c:
	m.G0 = b + 128
	return N
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = L
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		N = L
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		N = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = L
	goto c
b:
	cf = m.G1
	Fn9771(m, cf+20811, K, cf+2156)
	a = m.M
	L = aK
	goto w
R:
	ct = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[423])))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aO == 0 {
		goto S
	}
	cv = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, n, aN)
	a = m.M
	e = cv
T:
	if e != 0 {
		goto U
	}
	aP = 0
	ai = aP
	aj = aP
x:
	aV = 0
	p = 0
	q = ai
	r = 504
	s = aj
	t = aV
	u = aV
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if q == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if t == 0 {
		K = r
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		K = r
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		K = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	K = r
	goto b
V:
	if v == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
m:
	aK = 0
	k = m.Env.PyList_New(m, aK)
	a = m.M
	if k != 0 {
		goto R
	}
	K = 503
	goto b
u:
	if l2 != 1 {
		goto Q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	n = P
	goto m
v:
	ah = 0
	cl = m.G1
	cm = Fn9873(m, l3, l1+l2<<2, b+112, ah, b+108, l2, af, cl+20833, ah)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cm < ah {
		goto V
	}
	if l2 != 0 {
		n = v
		goto m
	}
	if v != 0 {
		n = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 20833
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 98896
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, O+98279, b+80)
	a = m.M
	goto a
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	goto v
S:
	cw = m.Env.PyObject_GetAttr(m, n, aN)
	a = m.M
	e = cw
	goto T
e:
	aX = 0
	g = aX
	w = V
	h = aX
Y:
	if y != 0 {
		goto Z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = m.G20
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cB != cC {
		goto aa
	}
	if aY <= w {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cD+w<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aZ < 1073741824 {
		a1 = aZ
		an = al
		goto z
	}
	ao = al
A:
	c = ao
	ba = w + 1
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G21
	if bb == cH {
		goto ac
	}
	cI = m.G20
	if bb != cI {
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc != 2 {
		z = bc
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < be {
		bf = bd
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = be + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = cJ
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bg <= 1073741823 {
		bm = W
		bn = bg
		at = aq
		goto C
	}
	A = W
	B = aq
D:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		i = A
		o = B
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp == 0 {
		bv = A
		bw = c
		bx = B
		goto E
	}
	i = A
	o = B
g:
	if g == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	cU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[424])))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bD == 0 {
		goto af
	}
	cW = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, n, bC)
	a = m.M
	j = cW
ag:
	bE = 503
	av = 0
	if j == av {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bF + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	aw = m.Env.PyObject_VectorcallMethod(m, cZ, b+112, int32(-2147483645), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto p
	}
	ax = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		bI = ax
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH
ai:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if aw == 0 {
		goto F
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bN = aw
		goto G
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c0 <= ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ay + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c1+ay<<2))) = l
	Y = 0
q:
	aA = 0
	if Y == aA {
		g = i
		w = ba
		h = o
		goto Y
	}
	D = i
	aB = l
	aC = aA
	aD = o
	aE = bE
	aF = av
	aG = aA
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	E = aB
	F = aC
	G = aE
	H = aF
	I = aG
	J = aD
al:
	if J == 0 {
		p = E
		q = F
		r = G
		s = d
		t = H
		u = I
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		p = E
		q = F
		r = G
		s = d
		t = H
		u = I
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		p = E
		q = F
		r = G
		s = d
		t = H
		u = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = E
	q = F
	r = G
	s = d
	t = H
	u = I
	goto d
J:
	if 1073741823 < ak {
		V = S
		d = T
		y = U
		goto e
	}
	aW = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		V = S
		d = T
		y = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = S
	d = T
	y = U
	goto e
am:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = cA
	S = -1
	T = R
	U = aU
	goto J
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G20
	if aQ == cx {
		goto an
	}
	cy = m.G21
	if aQ != cy {
		goto ao
	}
an:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto ap
	}
	V = 0
	d = e
	y = 0
	goto e
ao:
	R = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if R != 0 {
		goto aq
	}
	ai = e
	aj = 0
	goto x
ap:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 0
	ak = aS
	S = aT
	T = e
	U = aT
	goto J
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cz)+112))
	if aU != 0 {
		goto am
	}
	ai = e
	aj = R
	goto x
r:
	bY = 504
	if g == 0 {
		E = aa
		F = ab
		G = bY
		H = ac
		I = ad
		J = h
		goto al
	}
	D = g
	aB = aa
	aC = ab
	aD = h
	aE = bY
	aF = ac
	aG = ad
	goto H
K:
	aa = bV
	ab = 0
	ac = bW
	ad = bX
	goto r
h:
	bU = 0
	aa = bU
	ab = c
	ac = bU
	ad = Z
	goto r
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	c2 = Fn9908(m)
	a = m.M
	if c2 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP
	bS = m.G1
	if x != 0 {
		goto as
	}
	bT = 24710
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + bT
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bS+49421, b+32)
	a = m.M
ar:
	bV = x
	bW = 0
	bX = 0
	goto K
G:
	bO = 0
	D = i
	aB = bO
	aC = bN
	aD = o
	aE = bE
	aF = av
	aG = bO
	goto H
au:
	bN = 0
	goto G
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto N
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if g == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	L = k
	goto w
Z:
	a2 = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a2 != 0 {
		c = a2
		ba = w
		goto ab
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto f
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = Fn9795(m, a3, cF)
	a = m.M
	if cG != 0 {
		goto av
	}
	ap = 0
	bV = ap
	bW = ap
	bX = ap
	goto K
z:
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
	ao = an
	goto A
aa:
	if aY <= w {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+w<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a0 {
		ao = am
		goto A
	}
	a1 = a0
	an = am
	goto z
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	i = bv
	o = bx
	goto g
ad:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aw
	}
	Z = 0
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(at))) = bn + 1
	A = bm
	B = at
	goto D
ax:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bk + 1
ay:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= bl {
		A = X
		B = as
		goto D
	}
	bm = X
	bn = bl
	at = as
	goto C
B:
	if z < 3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cK = m.G1
	cL = m.G25
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, cK+98363, b)
	a = m.M
	Z = 0
	goto h
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh == 2 {
		goto ax
	}
	z = bh
	goto B
az:
	ar = 0
	if z < ar {
		Z = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	bi = m.G1
	if z == 1 {
		goto aA
	}
	bj = 24710
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + bj
	cO = m.G25
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, bi+49421, b+16)
	a = m.M
	Z = ar
	goto h
aA:
	bj = 98896
	goto aB
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	x = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		bP = 0
		goto L
	}
	C = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		bP = 1
		goto L
	}
	bs = 0
	cS = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cT = Fn9907(m, cS, 2)
	a = m.M
	if !(bs <= cT) {
		aa = x
		ab = bs
		ac = f
		ad = C
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		i = x
		o = C
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		i = x
		o = C
		goto g
	}
	bv = x
	bw = f
	bx = C
	goto E
af:
	cX = m.Env.PyObject_GetAttr(m, n, bC)
	a = m.M
	j = cX
	goto ag
F:
	goto au
ak:
	az = m.Env.PyList_Append(m, k, l)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		Y = az
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		Y = az
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	Y = az
	goto q
as:
	bT = 98896
	goto at
}
