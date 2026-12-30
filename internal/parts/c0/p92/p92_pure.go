//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p91"
	"unsafe"
)

func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, bt, T, U, ac, V, bu, bv, o, N, bw, bx, by, O int32
	var ad, c, ae, bz, W, bA, H, af, P, bB, bC, bD, ag, ah, ai, bE int32
	var bF, bG, aj, ak, e, bH, al, bI, am, bJ, bK, h, X, bL, an, bM int32
	var ao, bN, bO, d, bP, ap, bQ, aq, bR, bS, f, Q, bT, ar, bU, as int32
	var bV, bW, g, Y, bX, at, bY, au, bZ, b0, i, R, av, b1, aw, b2 int32
	var ax, b3, b4, j, b5, ay, b6, az, b7, b8, l, b9, aA, ca, aB, cb int32
	var cc, p, cd, aC, ce, aD, cf, cg, r, ch, ci, Z, aa, aE, aF, aG int32
	var aH, I, aI, s, aJ, k, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, J, K, t, u int32
	var v, w, x, y, a6, z, A, B, C, D, E, F, G, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, q int32
	var bp, n, S, bq, br, L int32
	var cj int64
	_, _ = by, bD
	ab = 0
	bs = m.G0
	b = bs - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bt = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	if l3 == ab {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 569
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 125401
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, P+124823, b)
	a = m.M
b:
	ak = m.G1
	Fn389(m, ak+550, 4089, ak+2451)
	a = m.M
	L = 0
e:
	m.G0 = b + 112
	return L
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		L = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		L = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		L = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	L = n
	goto e
a:
	bp = m.G1
	Fn389(m, bp+550, q, bp+2451)
	a = m.M
	n = 0
	goto c
f:
	bH = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if am == 0 {
		goto I
	}
	bJ = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	h = bJ
J:
	X = 4091
	if h == 0 {
		goto r
	}
	bL = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ao == 0 {
		goto K
	}
	bN = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	d = bN
L:
	if d == 0 {
		goto r
	}
	bP = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[5])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aq == 0 {
		goto M
	}
	bR = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	f = bR
N:
	if f != 0 {
		goto O
	}
	Q = 0
	t = d
	u = Q
	v = Q
	w = X
	x = Q
	y = Q
d:
	a6 = 0
	z = t
	A = u
	B = v
	C = w
	D = x
	E = y
	F = a6
	G = a6
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if h == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if z == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if B == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if F == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if G == 0 {
		q = C
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		q = C
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = C
	goto a
P:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto u
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ai, bF)
	a = m.M
	if bG != 0 {
		goto Q
	}
	q = 4091
	goto a
R:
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
n:
	ae = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	W = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	bA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, bz, W, bA)
	a = m.M
	if H == 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		e = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
	e = H
	goto f
p:
	if l2 != 1 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	c = O
	goto n
q:
	V = 0
	bu = m.G1
	bv = Fn526(m, l3, l1+l2<<2, b+64, V, b+60, l2, T, bu+569, V)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bv < V {
		goto R
	}
	if l2 != 0 {
		c = o
		goto n
	}
	if o != 0 {
		c = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 125401
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, N+124823, b+32)
	a = m.M
	goto b
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto q
u:
	aj = Fn411(m, W)
	a = m.M
	if aj != 0 {
		e = aj
		goto f
	}
	q = 4091
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
I:
	bK = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	h = bK
	goto J
r:
	K = 0
	t = K
	u = K
	v = K
	w = X
	x = K
	y = K
	goto d
K:
	bO = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	d = bO
	goto L
M:
	bS = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	f = bS
	goto N
O:
	bT = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[6])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if as == 0 {
		goto U
	}
	bV = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	g = bV
V:
	if g != 0 {
		goto W
	}
	Y = 0
	t = d
	u = f
	v = Y
	w = X
	x = Y
	y = Y
	goto d
U:
	bW = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	g = bW
	goto V
W:
	bX = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[7])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if au == 0 {
		goto X
	}
	bZ = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	i = bZ
Y:
	R = 4092
	if i != 0 {
		goto Z
	}
	av = 0
	t = d
	u = f
	v = g
	w = R
	x = av
	y = av
	goto d
X:
	b0 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	i = b0
	goto Y
Z:
	b1 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[8])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if ax == 0 {
		goto aa
	}
	b3 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	j = b3
ab:
	if j != 0 {
		goto ac
	}
	t = d
	u = f
	v = g
	w = R
	x = i
	y = 0
	goto d
aa:
	b4 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	j = b4
	goto ab
ac:
	b5 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[9])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if az == 0 {
		goto ad
	}
	b7 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	l = b7
ae:
	if l == 0 {
		t = d
		u = f
		v = g
		w = R
		x = i
		y = j
		goto d
	}
	b9 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[10])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aB == 0 {
		goto af
	}
	cb = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	p = cb
ag:
	if p != 0 {
		goto ah
	}
	z = d
	A = f
	B = g
	C = R
	D = i
	E = j
	F = l
	G = 0
	goto s
ad:
	b8 = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	l = b8
	goto ae
af:
	cc = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	p = cc
	goto ag
ah:
	cd = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[11])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aD == 0 {
		goto ai
	}
	cf = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	r = cf
aj:
	if r != 0 {
		goto ak
	}
	z = d
	A = f
	B = g
	C = 4093
	D = i
	E = j
	F = l
	G = p
	goto s
ai:
	cg = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	r = cg
	goto aj
ak:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G43
	if ch == ci {
		goto al
	}
	I = e
	aI = b + 64 | 4
	s = 0
	aJ = -2147483639
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	k = Fn400(m, I, aI, aJ)
	a = m.M
	if s == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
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
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if k != 0 {
		goto an
	}
	q = 4091
	goto a
al:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aE + 1
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	I = Z
	aI = b + 64
	s = aa
	aJ = 10
	goto am
an:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= J {
		n = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	if J == 1073741823 {
		n = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = k
	goto c
}
func Fn911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bJ, b, bK, ac, ad, at, ae, bL, bM, o, J, bN, bO, bP, K int32
	var au, f, bQ, s, bR, bS, L, bT, bU, bV, av, aw, af, bW, bX, bY int32
	var bZ, ax, g, b0, b1, b2, b3, b4, ag, ay, az, aA, aB, b5, aC, b6 int32
	var j, b7, b8, c, t, aD, aE, aF, b9, ca, u, v, aG, aH, ah, ai int32
	var aI, aJ, e, N, h, O, aj, cb, cc, p, aK, P, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, cd, ak, ce, w, aU, aV, cf, cg, ch, aW, aX int32
	var ci, al, cj, x, aY, aZ, ck, cl, cm, a0, a1, a2, a3, am, a4, k int32
	var cn, an, a5, Q, co, cp, cq, a6, i, a7, a8, cr, a9, ao, R, cs int32
	var ct, cu, ba, l, bb, cv, cw, bc, cx, cy, ap, bd, be, bf, bg, y int32
	var bh, bi, bj, bk, cz, cA, z, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var d, bu, bv, A, S, T, U, V, bw, bx, W, X, Y, Z, by, bz int32
	var B, C, D, E, F, G, bA, bB, H, aa, bC, aq, ar, bD, q, r int32
	var bE, bF, n, ab, bG, bH, bI, I int32
	var cB int64
	_, _ = bP, bV
	as = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bK = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == as {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 106283
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 125401
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, L+124823, b)
	a = m.M
b:
	bI = m.G1
	Fn389(m, bI+106230, 6508, bI+2451)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		I = n
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bG {
		I = n
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	if bH != 0 {
		I = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = n
	goto e
d:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		n = r
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		n = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto c
j:
	bD = m.G1
	Fn389(m, bD+106230, ar, bD+2451)
	a = m.M
	q = c
	r = 0
	goto d
f:
	bC = m.G1
	Fn389(m, bC+106230, aa, bC+2451)
	a = m.M
	aq = 0
	if H == aq {
		n = aq
		goto c
	}
	q = H
	r = aq
	goto d
k:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		H = E
		aa = G
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		H = E
		aa = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	H = E
	aa = G
	goto f
g:
	if C == 0 {
		H = B
		aa = D
		goto f
	}
	E = B
	F = C
	G = D
	goto k
t:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		B = W
		C = X
		D = Z
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		B = W
		C = X
		D = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	B = W
	C = X
	D = Z
	goto g
l:
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if U == 0 {
		B = S
		C = T
		D = V
		goto g
	}
	W = S
	X = T
	Y = U
	Z = V
	goto t
v:
	bv = 0
	A = i
	S = ao
	T = bv
	U = bv
	V = a9
	goto l
a:
	bu = m.G1
	Fn389(m, bu+106230, d, bu+2451)
	a = m.M
	n = 0
	goto c
w:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	d = bs
	goto a
m:
	cn = m.G1
	an = 0
	a5 = 6514
	Q = m.Env.PyObject_Repr(m, k)
	a = m.M
	if Q == an {
		E = an
		F = k
		G = a5
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[14])))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cq = m.G17
	if cp == cq {
		i = Q
		goto M
	}
	a6 = Fn799(m, Q, co)
	a = m.M
	if a6 == 0 {
		E = an
		F = k
		G = a5
		goto k
	}
	i = a6
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	cr = m.G1
	a9 = 6514
	ao = 0
	R = m.Env.PyObject_Repr(m, f)
	a = m.M
	if R == ao {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[14])))
	ct = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cu = m.G17
	if ct == cu {
		l = R
		goto N
	}
	ba = Fn799(m, R, cs)
	a = m.M
	if ba == 0 {
		goto v
	}
	l = ba
N:
	bb = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	cx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = 25
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	be = 31
	bf = 2
	bg = 7
	y = Fn553(m, b+64, 4, cx+cy+ap, bd<<(uint(ap)%32)>>(uint(be)%32)+int32(uint32(bd)>>(uint(bf)%32))&bg|(bc<<(uint(ap)%32)>>(uint(be)%32)+int32(uint32(bc)>>(uint(bf)%32))&bg))
	a = m.M
	if y != 0 {
		goto O
	}
	A = i
	S = ao
	T = l
	U = 0
	V = a9
	goto l
P:
	am = 0
	a4 = 6512
	if e == am {
		W = c
		X = am
		Y = h
		Z = a4
		goto t
	}
	A = e
	S = c
	T = am
	U = h
	V = a4
	goto l
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		d = aC
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	a3 = 6510
	if a2 == 0 {
		bs = a3
		bt = j
		goto w
	}
	d = a3
	goto a
R:
	aX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[1])))
	al = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[17])))
	cj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ci, al, cj)
	a = m.M
	if x == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		k = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
	k = x
	goto m
h:
	aB = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	aC = 6510
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[19])))
	j = Fn384(m, b6, b+64, 1)
	a = m.M
	if j == 0 {
		d = aC
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[18])))
	c = Fn386(m, j, b8)
	a = m.M
	if c == 0 {
		goto Q
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G43
	if b9 == ca {
		goto U
	}
	e = 0
	N = b + 68
	h = c
	O = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aj = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	p = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	if p == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
V:
	P = m.Env.PyObject_Vectorcall(m, h, N, O, p)
	a = m.M
	if e == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if P != 0 {
		goto W
	}
	ar = 6512
	goto j
B:
	if aA == 0 {
		goto R
	}
	goto h
i:
	ax = 6509
	g = m.Env.PyObject_RichCompare(m, f, s, int32(2))
	a = m.M
	if g == 0 {
		d = ax
		goto a
	}
	b0 = m.G31
	if g == b0 {
		goto C
	}
	b1 = m.G30
	if g == b1 {
		goto C
	}
	b2 = m.G5
	if g != b2 {
		goto X
	}
C:
	b3 = m.G31
	ag = base.B2i32(g == b3)
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto D
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if ag < 0 {
		d = ax
		goto a
	}
	aA = ag
	goto B
Z:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bW = m.G35
	if af == bW {
		goto i
	}
	bX = m.G36
	if af != bX {
		goto aa
	}
	if f == s {
		goto h
	}
	goto i
ab:
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
q:
	bQ = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[13])))
	bR = m.G5
	if s != bR {
		goto Z
	}
	bS = m.G5
	if f != bS {
		goto i
	}
	goto h
r:
	if l2 != 1 {
		goto L
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	f = K
	goto q
s:
	ae = 0
	bL = m.G1
	bM = Fn526(m, l3, l1+l2<<2, b+64, ae, b+52, l2, ac, bL+106283, ae)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < ae {
		goto ab
	}
	if l2 != 0 {
		f = o
		goto q
	}
	if o != 0 {
		f = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 106283
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 125401
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, J+124823, b+32)
	a = m.M
	goto b
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	goto s
aa:
	bY = m.G17
	if af != bY {
		goto i
	}
	if f == s {
		goto h
	}
	bZ = m.Env.PyUnicode_Equal(m, f, s)
	a = m.M
	aA = base.B2i32(bZ != 0)
	goto B
X:
	b4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ag = b4
	goto Y
U:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
af:
	ah = 2
	ai = b + 64
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		e = v
		N = ai
		h = u
		O = ah
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		e = v
		N = ai
		h = u
		O = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = v
	N = ai
	h = u
	O = ah
	goto o
W:
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	aT = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[1])))
	ak = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[22])))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ak, ce)
	a = m.M
	if w == 0 {
		goto ag
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		q = c
		r = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aU + 1
	q = c
	r = w
	goto d
ag:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto F
	}
	cf = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aV, cg)
	a = m.M
	if ch != 0 {
		goto ah
	}
	ar = 6513
	goto j
F:
	aW = Fn411(m, ak)
	a = m.M
	if aW != 0 {
		q = c
		r = aW
		goto d
	}
	ar = 6513
	goto j
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto G
	}
	ck = m.G11
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm != 0 {
		goto ai
	}
	d = 6514
	goto a
G:
	a0 = Fn411(m, al)
	a = m.M
	if a0 != 0 {
		k = a0
		goto m
	}
	d = 6514
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
O:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	cz = m.G4
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	z = Fn400(m, cA, b+60, -2147483647)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bn = 6514
	if z == 0 {
		d = bn
		goto a
	}
	bo = 0
	Fn402(m, z, bo, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		d = bn
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	br = 6514
	if bq != 0 {
		d = br
		goto a
	}
	bs = br
	bt = z
	goto w
}
func Fn2005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, bN, b, d, bO, bP, au, bQ, bR, bS, bT, bU, bV, bW, j, bX int32
	var av, af, aw, ax, bY, bZ, ay, b0, az, ag, b1, aA, b2, b3, k, aB int32
	var aC, b4, v, b5, P, b6, aD, b7, b8, g, b9, aE, ca, aF, cb, cc int32
	var e, ah, aG, aH, aI, ai, cd, aJ, aK, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, Q, cp, aj, R, aL, f, aM, cq, cr, cs, aN, w int32
	var aO, aP, ct, cu, x, aQ, aR, S, aS, aT, aU, cv, aV, cw, cx, ak int32
	var cy, aW, al, cz, aX, cA, cB, aY, aZ, cC, am, cD, y, a0, a1, cE int32
	var cF, cG, a2, T, a3, U, V, a4, a5, W, X, Y, Z, aa, a6, a7 int32
	var z, A, B, C, i, a8, cH, an, cI, D, a9, ba, cJ, cK, cL, bb int32
	var l, n, bc, cM, cN, cO, ao, E, bd, be, bf, bg, bh, bi, cP, bj int32
	var ap, ab, bk, bl, o, h, p, aq, cQ, cR, ar, as, bm, bn, bo, bp int32
	var bq, F, br, q, bs, bt, bu, bv, bw, bx, by, bz, bA, ac, bB, bC int32
	var bD, r, s, t, u, bE, bF, G, H, I, J, K, L, bG, bH, N int32
	var O, ad, ae, bI, bJ, c, cS, bK, cT, bL int32
	var bM, cU int64
	at = 0
	bN = m.G0
	b = bN - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bO {
	case 0:
		goto G
	case 1:
		goto H
	default:
		bL = at
	}
I:
	m.G0 = b + 32
	return bL
m:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = cT
	goto I
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1897(m, l0)
	a = m.M
	goto m
a:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto b
	}
	bK = m.G1
	Fn2001(m)
	a = m.M
	Fn1884(m, bK+98952, c, bK+1201)
	a = m.M
	goto b
n:
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		c = ad
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	if bJ != 0 {
		c = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	c = ad
	goto a
c:
	if O == 0 {
		c = N
		goto a
	}
	ad = N
	ae = O
	goto n
g:
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		N = J
		O = L
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		N = J
		O = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	N = J
	O = L
	goto c
d:
	if H == 0 {
		N = G
		O = I
		goto c
	}
	J = G
	K = H
	L = I
	goto g
e:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		G = s
		H = t
		I = u
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		G = s
		H = t
		I = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = s
	H = t
	I = u
	goto d
o:
	bD = 0
	r = i
	s = 184
	t = bD
	u = bD
	goto e
h:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G43
	if cQ == cR {
		goto J
	}
	bq = b + 4
	F = h
	br = -2147483646
	q = aq
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	bs = Fn1883(m, F, bq, br)
	a = m.M
	if q == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if bs != 0 {
		goto L
	}
	c = 184
	goto a
j:
	a8 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[25])))
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[27])))
	cI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cH, an, cI)
	a = m.M
	if D == 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		l = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a9 + 1
	l = D
s:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
N:
	cU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cU
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	ao = 0
	E = m.Env.PyObject_VectorcallMethod(m, cO, b, int32(-2147483644), ao)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bf = 184
	if E == 0 {
		r = i
		s = bf
		t = l
		u = ao
		goto e
	}
	bg = Fn2000(m, l0, E, b+28)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto u
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if bg == 1 {
		goto O
	}
	if bg != 0 {
		r = i
		s = bf
		t = l
		u = ao
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	o = cP
	h = i
	p = l
	aq = bj
	goto h
f:
	if z == 0 {
		G = A
		H = B
		I = C
		goto d
	}
	r = z
	s = A
	t = B
	u = C
	goto e
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		z = W
		A = X
		B = Z
		C = aa
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a7
	if a7 != 0 {
		z = W
		A = X
		B = Z
		C = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	z = W
	A = X
	B = Z
	C = aa
	goto f
H:
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bM
	U = *(*int32)(unsafe.Add(a, uint32(d)+40))
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = bM
	if l2 == 0 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		o = l2
		h = T
		p = V
		aq = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4 + 1
	o = l2
	h = T
	p = V
	aq = U
	goto h
G:
	bP = m.G5
	if l2 == bP {
		goto Q
	}
	au = 167
	if l2 == 0 {
		c = au
		goto a
	}
	bQ = m.G1
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+79133)
	a = m.M
	c = au
	goto a
Q:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[23])))
	if bU == 0 {
		goto w
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[29])))
	j = Fn1876(m, bW)
	a = m.M
	if j != 0 {
		goto R
	}
	c = 174
	goto a
w:
	b0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[24])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aA == 0 {
		goto S
	}
	b2 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, ag, az)
	a = m.M
	k = b2
T:
	if k != 0 {
		goto U
	}
	c = 175
	goto a
R:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = m.Env.PyObject_IsInstance(m, bX, j)
	a = m.M
	if av == -1 {
		af = 0
		W = af
		X = 174
		Y = j
		Z = af
		aa = af
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if av != 0 {
		goto w
	}
	bY = m.G23
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ay = 0
	Fn1918(m, bZ, ay, ay)
	a = m.M
	c = 174
	goto a
S:
	b3 = m.Env.PyObject_GetAttr(m, ag, az)
	a = m.M
	k = b3
	goto T
U:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	b4 = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if k != b4 {
		goto V
	}
	b6 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[30])))
	if P == 0 {
		goto W
	}
	b7 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, v, aD)
	a = m.M
	g = b7
X:
	if g != 0 {
		goto Y
	}
	c = 177
	goto a
V:
	cv = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[24])))
	if P == 0 {
		goto Z
	}
	cw = m.T0[P].(func(*base.Module, int32, int32) int32)(m, v, aV)
	a = m.M
	ak = cw
aa:
	if ak != 0 {
		goto ab
	}
	c = 181
	goto a
W:
	b8 = m.Env.PyObject_GetAttr(m, v, aD)
	a = m.M
	g = b8
	goto X
Y:
	b9 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[31])))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aF == 0 {
		goto ac
	}
	cb = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	e = cb
ad:
	ah = 0
	aG = 177
	if e == ah {
		J = aG
		K = g
		L = ah
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G17
	if ai != cd {
		goto ae
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ <= 1073741823 {
		goto af
	}
	f = e
k:
	aM = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = Fn1992(m, b, cs+30, aN<<25>>31+int32(uint32(aN)>>2)&7)
	a = m.M
	if w == 0 {
		J = aG
		K = f
		L = ah
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	ct = m.G6
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	x = Fn1883(m, cu, b+24, -2147483647)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	S = 176
	if x == 0 {
		c = S
		goto a
	}
	aS = 0
	Fn1918(m, x, aS, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		c = S
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = S
	goto a
ac:
	cc = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	e = cc
	goto ad
C:
	if 1073741823 < aj {
		f = R
		goto k
	}
	aL = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		f = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = R
	goto k
ae:
	ce = m.G36
	if ai != ce {
		goto ag
	}
	cf = m.G36
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+44))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Q = ch
D:
	if Q != 0 {
		goto ah
	}
	ad = 177
	ae = e
	goto n
af:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	aj = aK
	R = e
	goto C
ag:
	ci = m.G35
	if ai == ci {
		cj = m.G35
		ck = *(*int32)(unsafe.Add(a, uint32(cj)+44))
		cl = m.T0[ck].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		Q = cl
		goto D
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[34])))
	co = m.Env.PyObject_Format(m, e, cn)
	a = m.M
	Q = co
	goto D
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = cp
	R = Q
	goto C
Z:
	cx = m.Env.PyObject_GetAttr(m, v, aV)
	a = m.M
	ak = cx
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	cy = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[24])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if aX == 0 {
		goto ai
	}
	cA = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, al, aW, 0)
	a = m.M
	aY = cA
aj:
	if 0 <= aY {
		goto ak
	}
	c = 182
	goto a
ai:
	cB = m.Env.PyObject_SetAttr(m, al, aW, int32(0))
	a = m.M
	aY = cB
	goto aj
ak:
	aZ = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[25])))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[26])))
	cD = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cC, am, cD)
	a = m.M
	if y == 0 {
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		i = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
	i = y
	goto j
al:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto E
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, a1, cF)
	a = m.M
	if cG != 0 {
		goto am
	}
	c = 184
	goto a
E:
	a2 = Fn1887(m, am)
	a = m.M
	if a2 != 0 {
		i = a2
		goto j
	}
	c = 184
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
P:
	a5 = 184
	if a3 == 0 {
		z = T
		A = a5
		B = V
		C = U
		goto f
	}
	W = T
	X = a5
	Y = a3
	Z = V
	aa = U
	goto v
M:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto an
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, ba, cK)
	a = m.M
	if cL == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	bb = Fn1887(m, an)
	a = m.M
	if bb == 0 {
		goto o
	}
	l = bb
	goto s
O:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == ap {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
J:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bm + 1
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bn + 1
ap:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bq = b
	F = ar
	br = 3
	q = as
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs
	if ac == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto b
}
func Fn3039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, p, bK, P, Q, aj, R, ak, S, al, T, am, U, an, V int32
	var ao, bL, bM, ap, bN, aq, bO, ar, q, as, bP, at, bQ, au, r, av int32
	var bR, aw, bS, ax, s, ay, bT, az, bU, aA, t, bV, W, bW, d, u int32
	var aB, aC, v, aD, aE, aF, w, aG, aH, aI, aJ, x, aK, X, Y, Z int32
	var aa, ab, aL, ac, aM, bX, aN, bY, aO, ad, bZ, aP, b0, aQ, ae, b1 int32
	var aR, b2, aS, af, b3, aT, b4, aU, k, b5, aV, aW, b6, b7, b8, f int32
	var g, h, i, aX, y, ag, ah, aY, b9, aZ, a0, j, ca, cb, a1, a2 int32
	var a3, a4, c, a5, a6, a7, a8, a9, ba, cc, l, cd, ce, cf, cg, ch int32
	var z, bb, bc, n, bd, be, bf, bg, bh, bi, e, A, bj, bk, B, bl int32
	var bm, C, bn, bo, D, bp, bq, E, br, bs, F, bt, bu, bv, G, ci int32
	var cj, ck, H, bw, bx, I, by, bz, J, bA, bB, K, bC, bD, L, bE int32
	var bF, N, bG, bH, bI, o int32
	var ai, cl, cm, cn, O int64
	_, _, _, _ = b5, b8, ca, ck
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	p = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	cl = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52516
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	b5 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aV = k + 6360
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 2 {
		goto I
	}
	aW = 6
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, k+124823, b)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bI = m.G1
	Fn2382(m, bI+52491, 773, bI+2328)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 52516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30796
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, G+124823, b+32)
	a = m.M
	goto e
a:
	aX = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[39])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[40])))
	if aY < 1 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if b9 != 32 {
		goto y
	}
	aZ = m.G1
	a0 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40]))) = a0
	j = *(*int32)(unsafe.Add(a, uint32(aZ+933860+a0<<2)+uint32(_consts[46])))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(j))) = O
	ca = m.Env.PyObject_Init(m, j, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a5 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a9 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ba + 1
Q:
	cc = m.G2
	l = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	z = Fn2895(m, cd, cc+1427, ce, c, cf, cg, ch)
	a = m.M
	if z == 0 {
		n = c
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		e = z
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc == 0 {
		bh = c
		bi = z
		goto z
	}
	e = z
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		o = e
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		o = e
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = e
	goto c
q:
	d = 0
	switch l2 + -2 {
	case 0:
		X = d
		Y = d
		Z = d
		aa = d
		goto A
	case 1:
		aH = d
		aI = d
		aJ = d
		goto B
	case 2:
		aE = d
		aF = d
		goto C
	case 3:
		aC = d
		goto D
	case 4:
		goto R
	default:
		goto F
	}
r:
	bL = m.G1
	bM = Fn2878(m, l3, l1+l2<<2, b+64, b+96, l2, P, bL+52516)
	a = m.M
	if bM < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		q = ap
		goto S
	}
	bN = m.G61
	aq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aq {
		goto T
	}
	bO = m.G61
	*(*int32)(unsafe.Add(a, uint32(bO))) = aq + 1
T:
	ar = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	q = ar
S:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		r = as
		goto U
	}
	bP = m.G61
	at = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < at {
		goto V
	}
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bQ))) = at + 1
V:
	au = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	r = au
U:
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av != 0 {
		s = av
		goto W
	}
	bR = m.G61
	aw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aw {
		goto X
	}
	bS = m.G61
	*(*int32)(unsafe.Add(a, uint32(bS))) = aw + 1
X:
	ax = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	s = ax
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ay != 0 {
		t = ay
		goto Y
	}
	bT = m.G61
	az = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < az {
		goto Z
	}
	bU = m.G61
	*(*int32)(unsafe.Add(a, uint32(bU))) = az + 1
Z:
	aA = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	t = aA
Y:
	if 1 < uint32(l2) {
		f = r
		g = q
		h = s
		i = t
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bV == 0 {
		bv = l2
		goto x
	}
	W = l2 + 1
	if W == 2 {
		f = r
		g = q
		h = s
		i = t
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bW == 0 {
		bv = W
		goto x
	}
	f = r
	g = q
	h = s
	i = t
	goto a
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	goto r
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	goto s
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	goto t
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto v
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto w
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aL + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Y != 0 {
		ad = Y
		goto ai
	}
	bX = m.G61
	aN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aN {
		goto aj
	}
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(bY))) = aN + 1
aj:
	aO = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	ad = aO
ai:
	if X != 0 {
		ae = X
		goto ak
	}
	bZ = m.G61
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aP {
		goto al
	}
	b0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b0))) = aP + 1
al:
	aQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	ae = aQ
ak:
	if Z != 0 {
		af = Z
		goto am
	}
	b1 = m.G61
	aR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aR {
		goto an
	}
	b2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b2))) = aR + 1
an:
	aS = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	af = aS
am:
	if aa != 0 {
		f = ae
		g = ad
		h = af
		i = aa
		goto a
	}
	b3 = m.G61
	aT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aT {
		goto ao
	}
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b4))) = aT + 1
ao:
	aU = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	f = ae
	g = ad
	h = af
	i = aU
	goto a
B:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	X = aJ
	Y = x
	Z = aI
	aa = aH
	goto A
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	aH = aE
	aI = aF
	aJ = w
	goto B
D:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	aE = aC
	aF = v
	goto C
R:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	aC = u
	goto D
G:
	aV = k + 7330
	goto H
I:
	aW = 2
	goto J
z:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	e = bi
	goto d
k:
	bd = m.G1
	Fn2382(m, bd+52491, 773, bd+2328)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		e = 0
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	bg = 0
	if bf != 0 {
		e = bg
		goto d
	}
	bh = n
	bi = bg
	goto z
y:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+152))
	a1 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if a1 != 0 {
		c = a1
		goto K
	}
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
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, bL, b, f, bM, bN, ag, bO, bP, bQ, ah, bR, Q, bS, z, ai int32
	var aj, bT, bU, bV, ak, n, bW, al, J, am, bX, an, R, bY, ao, bZ int32
	var b0, S, T, ap, aq, ar, b1, U, b2, A, as, at, b3, b4, b5, au int32
	var V, av, j, b6, aw, b7, ax, b8, b9, d, ay, az, ca, aA, W, cb int32
	var aB, cc, cd, k, aC, ce, aD, cf, aE, cg, ch, e, aF, aG, aH, aI int32
	var aJ, aK, ci, aL, X, cj, aM, ck, cl, g, cm, cn, Y, Z, aN, aO int32
	var aP, aQ, l, aR, aS, h, co, cp, p, aT, B, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, aa, a8, a9, ba, ab, bb, bc int32
	var cq, ac, i, cr, bd, be, cs, K, bf, bg, ct, q, cu, cv, ad, ae int32
	var bh, bi, bj, bk, r, y, bl, bm, cw, cx, s, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, L, bx, by, C, N, bz, bA, t, o, u, v int32
	var w, bB, bC, D, E, F, G, bD, bE, H, I, x, bF, bG, O, P int32
	var bH, bI, c, cy, bJ, cz, bK int32
	af = 0
	bL = m.G0
	b = bL - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bM {
	case 0:
		goto H
	case 1:
		goto I
	default:
		bK = af
	}
J:
	m.G0 = b + 32
	return bK
m:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = cz
	goto J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto m
a:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cy == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	bJ = m.G1
	Fn2382(m, bJ+80145, c, bJ+2328)
	a = m.M
	goto b
n:
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		c = O
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = O
	goto a
d:
	if x == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if I == 0 {
		c = H
		goto a
	}
	O = H
	P = I
	goto n
g:
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		H = E
		I = F
		x = G
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		H = E
		I = F
		x = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	H = E
	I = F
	x = G
	goto d
c:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if t == 0 {
		H = u
		I = v
		x = w
		goto d
	}
	D = t
	E = u
	F = v
	G = w
	goto g
K:
	t = r
	o = q
	u = 883
	v = y
	w = 0
	goto c
L:
	C = 0
	N = 882
	if h == C {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = l
	o = g
	u = N
	v = C
	w = e
	goto c
p:
	if q != 0 {
		goto M
	}
	O = 883
	P = i
	goto n
N:
	ct = m.Env.PyObject_GetAttr(m, ac, bd)
	a = m.M
	q = ct
	goto p
O:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
q:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		ac = ba
		i = ab
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ac = bc
	i = cq
P:
	cr = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[53])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if be == 0 {
		goto N
	}
	cs = m.T0[be].(func(*base.Module, int32, int32) int32)(m, ac, bd)
	a = m.M
	q = cs
	goto p
i:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = m.Env.PyObject_IsInstance(m, bW, n)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if al == -1 {
		goto Q
	}
	if 1073741823 < J {
		goto r
	}
	am = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if al == 0 {
		goto e
	}
	bX = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[51])))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if ao == 0 {
		goto R
	}
	bZ = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, R, an)
	a = m.M
	S = bZ
S:
	if S != 0 {
		goto T
	}
	c = 880
	goto a
I:
	if l2 != 0 {
		goto q
	}
	c = 882
	goto a
H:
	bN = m.G5
	if l2 == bN {
		goto U
	}
	ag = 878
	if l2 == 0 {
		c = ag
		goto a
	}
	bO = m.G1
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.Env.PyErr_SetString(m, bQ, bO+79133)
	a = m.M
	c = ag
	goto a
U:
	ah = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[47])))
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bR, Q, bS)
	a = m.M
	if z == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		n = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ai + 1
	n = z
	goto i
V:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto s
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aj, bU)
	a = m.M
	if bV != 0 {
		goto W
	}
	c = 879
	goto a
s:
	ak = Fn2385(m, Q)
	a = m.M
	if ak != 0 {
		n = ak
		goto i
	}
	c = 879
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
j:
	b6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[50])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ax == 0 {
		goto X
	}
	b8 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, j, aw)
	a = m.M
	d = b8
Y:
	if d != 0 {
		goto Z
	}
	aF = 0
	aG = j
	aH = 882
aa:
	aI = 0
	t = aF
	o = aG
	u = aH
	v = aI
	w = aI
	goto c
Q:
	V = 879
	if 1073741823 < J {
		c = V
		goto a
	}
	av = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		c = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = V
	goto a
e:
	ar = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[47])))
	U = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b1, U, b2)
	a = m.M
	if A == 0 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		j = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
	j = A
	goto j
R:
	b0 = m.Env.PyObject_GetAttr(m, R, an)
	a = m.M
	S = b0
	goto S
T:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
ab:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, at, b4)
	a = m.M
	if b5 != 0 {
		goto ac
	}
	c = 882
	goto a
t:
	au = Fn2385(m, U)
	a = m.M
	if au != 0 {
		j = au
		goto j
	}
	c = 882
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	b9 = m.Env.PyObject_GetAttr(m, j, aw)
	a = m.M
	d = b9
	goto Y
ad:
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
	ci = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[53])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aM == 0 {
		goto ae
	}
	ck = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, X, aL)
	a = m.M
	g = ck
af:
	if g != 0 {
		goto ag
	}
	D = d
	E = 882
	F = 0
	G = e
	goto g
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ca = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[51])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aB == 0 {
		goto ah
	}
	cc = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	k = cc
ai:
	if k != 0 {
		goto aj
	}
	aC = 0
	D = d
	E = 882
	F = aC
	G = aC
	goto g
ah:
	cd = m.Env.PyObject_GetAttr(m, W, aA)
	a = m.M
	k = cd
	goto ai
aj:
	ce = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[52])))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aE == 0 {
		goto ak
	}
	cg = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	e = cg
al:
	if e != 0 {
		goto ad
	}
	aF = d
	aG = k
	aH = 882
	goto aa
ak:
	ch = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	e = ch
	goto al
ae:
	cl = m.Env.PyObject_GetAttr(m, X, aL)
	a = m.M
	g = cl
	goto af
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G43
	if cm == cn {
		goto am
	}
	l = d
	aR = -2147483646
	aS = b | 4
	h = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	co = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	cp = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[54])))
	if p == 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
ao:
	B = m.Env.PyObject_Vectorcall(m, l, aS, aR, p)
	a = m.M
	if h == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a4 = 882
	if B == 0 {
		c = a4
		goto a
	}
	a5 = Fn2889(m, l0, B, b+28)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if a5 == 1 {
		goto O
	}
	if a5 != 0 {
		c = a4
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto q
am:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ap:
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
aq:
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
	l = Y
	aR = 3
	aS = b
	h = Z
	goto an
M:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = m.G43
	if cu == cv {
		goto ar
	}
	r = 0
	y = i
	bl = b + 4
	bm = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[54])))
	if s == 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bn + 1
at:
	bo = m.Env.PyObject_Vectorcall(m, y, bl, bm, s)
	a = m.M
	if r == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bo != 0 {
		goto au
	}
	c = 883
	goto a
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bh + 1
av:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	r = ae
	y = ad
	bl = b
	bm = 2
	goto as
au:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	if L == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
}
func Fn3062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, bL, b, f, bM, bN, ag, bO, bP, bQ, ah, bR, Q, bS, z, ai int32
	var aj, bT, bU, bV, ak, n, bW, al, J, am, bX, an, R, bY, ao, bZ int32
	var b0, S, T, ap, aq, ar, b1, U, b2, A, as, at, b3, b4, b5, au int32
	var V, av, j, b6, aw, b7, ax, b8, b9, d, ay, az, ca, aA, W, cb int32
	var aB, cc, cd, k, aC, ce, aD, cf, aE, cg, ch, e, aF, aG, aH, aI int32
	var aJ, aK, ci, aL, X, cj, aM, ck, cl, g, cm, cn, Y, Z, aN, aO int32
	var aP, aQ, l, aR, aS, h, co, cp, p, aT, B, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, aa, a8, a9, ba, ab, bb, bc int32
	var cq, ac, i, cr, bd, be, cs, K, bf, bg, ct, q, cu, cv, ad, ae int32
	var bh, bi, bj, bk, r, y, bl, bm, cw, cx, s, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, L, bx, by, C, N, bz, bA, t, o, u, v int32
	var w, bB, bC, D, E, F, G, bD, bE, H, I, x, bF, bG, O, P int32
	var bH, bI, c, cy, bJ, cz, bK int32
	af = 0
	bL = m.G0
	b = bL - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bM {
	case 0:
		goto H
	case 1:
		goto I
	default:
		bK = af
	}
J:
	m.G0 = b + 32
	return bK
m:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = cz
	goto J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto m
a:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cy == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	bJ = m.G1
	Fn2382(m, bJ+85257, c, bJ+2328)
	a = m.M
	goto b
n:
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		c = O
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = O
	goto a
d:
	if x == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if I == 0 {
		c = H
		goto a
	}
	O = H
	P = I
	goto n
g:
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		H = E
		I = F
		x = G
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		H = E
		I = F
		x = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	H = E
	I = F
	x = G
	goto d
c:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if t == 0 {
		H = u
		I = v
		x = w
		goto d
	}
	D = t
	E = u
	F = v
	G = w
	goto g
K:
	t = r
	o = q
	u = 890
	v = y
	w = 0
	goto c
L:
	C = 0
	N = 889
	if h == C {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = l
	o = g
	u = N
	v = C
	w = e
	goto c
p:
	if q != 0 {
		goto M
	}
	O = 890
	P = i
	goto n
N:
	ct = m.Env.PyObject_GetAttr(m, ac, bd)
	a = m.M
	q = ct
	goto p
O:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
q:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		ac = ba
		i = ab
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ac = bc
	i = cq
P:
	cr = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[53])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if be == 0 {
		goto N
	}
	cs = m.T0[be].(func(*base.Module, int32, int32) int32)(m, ac, bd)
	a = m.M
	q = cs
	goto p
i:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = m.Env.PyObject_IsInstance(m, bW, n)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if al == -1 {
		goto Q
	}
	if 1073741823 < J {
		goto r
	}
	am = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if al == 0 {
		goto e
	}
	bX = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[51])))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if ao == 0 {
		goto R
	}
	bZ = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, R, an)
	a = m.M
	S = bZ
S:
	if S != 0 {
		goto T
	}
	c = 887
	goto a
I:
	if l2 != 0 {
		goto q
	}
	c = 889
	goto a
H:
	bN = m.G5
	if l2 == bN {
		goto U
	}
	ag = 885
	if l2 == 0 {
		c = ag
		goto a
	}
	bO = m.G1
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.Env.PyErr_SetString(m, bQ, bO+79133)
	a = m.M
	c = ag
	goto a
U:
	ah = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[47])))
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bR, Q, bS)
	a = m.M
	if z == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		n = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ai + 1
	n = z
	goto i
V:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto s
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aj, bU)
	a = m.M
	if bV != 0 {
		goto W
	}
	c = 886
	goto a
s:
	ak = Fn2385(m, Q)
	a = m.M
	if ak != 0 {
		n = ak
		goto i
	}
	c = 886
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
j:
	b6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[50])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ax == 0 {
		goto X
	}
	b8 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, j, aw)
	a = m.M
	d = b8
Y:
	if d != 0 {
		goto Z
	}
	aF = 0
	aG = j
	aH = 889
aa:
	aI = 0
	t = aF
	o = aG
	u = aH
	v = aI
	w = aI
	goto c
Q:
	V = 886
	if 1073741823 < J {
		c = V
		goto a
	}
	av = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		c = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = V
	goto a
e:
	ar = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[47])))
	U = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b1, U, b2)
	a = m.M
	if A == 0 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		j = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
	j = A
	goto j
R:
	b0 = m.Env.PyObject_GetAttr(m, R, an)
	a = m.M
	S = b0
	goto S
T:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
ab:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, at, b4)
	a = m.M
	if b5 != 0 {
		goto ac
	}
	c = 889
	goto a
t:
	au = Fn2385(m, U)
	a = m.M
	if au != 0 {
		j = au
		goto j
	}
	c = 889
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	b9 = m.Env.PyObject_GetAttr(m, j, aw)
	a = m.M
	d = b9
	goto Y
ad:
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
	ci = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[53])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aM == 0 {
		goto ae
	}
	ck = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, X, aL)
	a = m.M
	g = ck
af:
	if g != 0 {
		goto ag
	}
	D = d
	E = 889
	F = 0
	G = e
	goto g
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ca = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[51])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aB == 0 {
		goto ah
	}
	cc = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	k = cc
ai:
	if k != 0 {
		goto aj
	}
	aC = 0
	D = d
	E = 889
	F = aC
	G = aC
	goto g
ah:
	cd = m.Env.PyObject_GetAttr(m, W, aA)
	a = m.M
	k = cd
	goto ai
aj:
	ce = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[55])))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aE == 0 {
		goto ak
	}
	cg = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	e = cg
al:
	if e != 0 {
		goto ad
	}
	aF = d
	aG = k
	aH = 889
	goto aa
ak:
	ch = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	e = ch
	goto al
ae:
	cl = m.Env.PyObject_GetAttr(m, X, aL)
	a = m.M
	g = cl
	goto af
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G43
	if cm == cn {
		goto am
	}
	l = d
	aR = -2147483646
	aS = b | 4
	h = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	co = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	cp = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[54])))
	if p == 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
ao:
	B = m.Env.PyObject_Vectorcall(m, l, aS, aR, p)
	a = m.M
	if h == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a4 = 889
	if B == 0 {
		c = a4
		goto a
	}
	a5 = Fn2889(m, l0, B, b+28)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if a5 == 1 {
		goto O
	}
	if a5 != 0 {
		c = a4
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto q
am:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ap:
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
aq:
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
	l = Y
	aR = 3
	aS = b
	h = Z
	goto an
M:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = m.G43
	if cu == cv {
		goto ar
	}
	r = 0
	y = i
	bl = b + 4
	bm = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[54])))
	if s == 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bn + 1
at:
	bo = m.Env.PyObject_Vectorcall(m, y, bl, bm, s)
	a = m.M
	if r == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bo != 0 {
		goto au
	}
	c = 890
	goto a
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bh + 1
av:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	r = ae
	y = ad
	bl = b
	bm = 2
	goto as
au:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	if L == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
}
func Fn4350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, c, g, D, E, l, F, G, H, I, n, h, J, o, K int32
	var L, b, i, p, N, O, P, e, q, j, r, s, t, u, v, w int32
	var f, x, y, z, d, Q, A, R, B int32
	var S int64
	k = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch D {
	case 0:
		goto g
	case 1:
		goto h
	default:
		B = k
	}
i:
	m.G0 = c + 32
	return B
e:
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = R
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4020(m, l0)
	a = m.M
	goto e
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if Q == 0 {
		goto b
	}
	A = m.G1
	Fn4235(m)
	a = m.M
	Fn4009(m, A+98952, d, A+2358)
	a = m.M
	goto b
h:
	if l2 != 0 {
		goto j
	}
	d = 682
	goto a
g:
	E = m.G5
	if l2 == E {
		goto k
	}
	l = 676
	if l2 == 0 {
		d = l
		goto a
	}
	F = m.G1
	G = m.G10
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+79133)
	a = m.M
	d = l
	goto a
k:
	I = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if o == 0 {
		goto l
	}
	K = m.T0[o].(func(*base.Module, int32, int32) int32)(m, h, n)
	a = m.M
	b = K
m:
	i = 682
	if b == 0 {
		d = i
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	S = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = S
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	e = m.Env.PyObject_VectorcallMethod(m, P, c, int32(-2147483644), int32(0))
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	j = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		s = j
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto c
	}
	s = r
o:
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if e == 0 {
		d = i
		goto a
	}
	u = Fn4244(m, l0, e, c+28)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if u == 1 {
		goto p
	}
	if u != 0 {
		d = i
		goto a
	}
	goto b
l:
	L = m.Env.PyObject_GetAttr(m, h, n)
	a = m.M
	b = L
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
j:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	goto b
}
func Fn4912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, a6, b, d, k, l, I, n, J, o, K, p, L, q, N, r int32
	var O, s, P, t, Q, u, R, a7, a8, a9, ba, S, bb, bc, bd, be int32
	var T, bf, bg, bh, bi, U, bj, bk, bl, bm, V, bn, bo, bp, bq, W int32
	var br, bs, bt, bu, X, bv, bw, bx, by, Y, bz, bA, bB, bC, Z, bD int32
	var bE, bF, bG, aa, bH, bI, bJ, v, bK, c, w, ab, ac, x, ad, ae int32
	var af, y, ag, ah, ai, aj, z, ak, al, am, an, ao, A, ap, aq, ar int32
	var as, at, au, B, av, aw, ax, ay, az, aA, aB, C, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, D, aK, E, aL, bL, aM, bM, bN, bO, aN, bP, bQ int32
	var bR, aO, bS, bT, bU, aP, bV, bW, bX, aQ, bY, bZ, b0, aR, b1, b2 int32
	var b3, aS, b4, b5, b6, g, b7, aT, b8, b9, e, ca, aU, aV, cb, cc int32
	var cd, ce, aW, cf, F, h, aX, aY, cg, aZ, a0, i, ch, ci, cj, G int32
	var j, a1, a2, a3, a4, a5 int32
	var f, ck, cl, cm, cn, co, cp int64
	_, _, _ = ca, cd, cj
	H = 0
	a6 = m.G0
	b = a6 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	d = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == H {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 30796
	ca = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aU = e + 6360
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto B
	}
	aV = 9
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, e+124823, b)
	a = m.M
b:
	G = 0
D:
	j = *(*int32)(unsafe.Add(a, uint32(b+112+G)))
	if j == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	a3 = G + 4
	if a3 != 44 {
		G = a3
		goto D
	}
	a4 = m.G1
	Fn4633(m, a4+103769, 161, a4+2676)
	a = m.M
	a5 = 0
E:
	m.G0 = b + 160
	return a5
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 30796
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, i+124823, b+32)
	a = m.M
	goto b
a:
	ce = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aW {
		goto F
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aW + 1
F:
	F = 0
G:
	h = *(*int32)(unsafe.Add(a, uint32(b+112+F)))
	if h == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	cg = m.G5
	aZ = F + 4
	if aZ != 44 {
		F = aZ
		goto G
	}
	a5 = cg
	goto E
e:
	c = 1
	switch l2 + -2 {
	case 0:
		aD = c
		aE = c
		aF = c
		aG = c
		aH = c
		aI = c
		aJ = c
		goto p
	case 1:
		aw = c
		ax = c
		ay = c
		az = c
		aA = c
		aB = c
		goto q
	case 2:
		aq = c
		ar = c
		as = c
		at = c
		au = c
		goto r
	case 3:
		al = c
		am = c
		an = c
		ao = c
		goto s
	case 4:
		ah = c
		ai = c
		aj = c
		goto t
	case 5:
		ae = c
		af = c
		goto u
	case 6:
		ac = c
		goto v
	case 7:
		goto H
	default:
		goto y
	}
f:
	a7 = m.G1
	a8 = Fn4894(m, l3, l1+l2<<2, b+64, b+112, l2, k, a7+104311)
	a = m.M
	if a8 < 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 != 0 {
		goto I
	}
	ba = m.G61
	S = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < S {
		goto J
	}
	bb = m.G61
	*(*int32)(unsafe.Add(a, uint32(bb))) = S + 1
J:
	bc = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
I:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd != 0 {
		goto K
	}
	be = m.G61
	T = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < T {
		goto L
	}
	bf = m.G61
	*(*int32)(unsafe.Add(a, uint32(bf))) = T + 1
L:
	bg = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
K:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bh != 0 {
		goto M
	}
	bi = m.G61
	U = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < U {
		goto N
	}
	bj = m.G61
	*(*int32)(unsafe.Add(a, uint32(bj))) = U + 1
N:
	bk = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
M:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bl != 0 {
		goto O
	}
	bm = m.G61
	V = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < V {
		goto P
	}
	bn = m.G61
	*(*int32)(unsafe.Add(a, uint32(bn))) = V + 1
P:
	bo = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
O:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bp != 0 {
		goto Q
	}
	bq = m.G61
	W = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < W {
		goto R
	}
	br = m.G61
	*(*int32)(unsafe.Add(a, uint32(br))) = W + 1
R:
	bs = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bt != 0 {
		goto S
	}
	bu = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < X {
		goto T
	}
	bv = m.G61
	*(*int32)(unsafe.Add(a, uint32(bv))) = X + 1
T:
	bw = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
S:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bx != 0 {
		goto U
	}
	by = m.G61
	Y = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Y {
		goto V
	}
	bz = m.G61
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y + 1
V:
	bA = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bB != 0 {
		goto W
	}
	bC = m.G61
	Z = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Z {
		goto X
	}
	bD = m.G61
	*(*int32)(unsafe.Add(a, uint32(bD))) = Z + 1
X:
	bE = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
W:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bF != 0 {
		goto Y
	}
	bG = m.G61
	aa = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aa {
		goto Z
	}
	bH = m.G61
	*(*int32)(unsafe.Add(a, uint32(bH))) = aa + 1
Z:
	bI = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bI
Y:
	if 1 < uint32(l2) {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bJ == 0 {
		a0 = l2
		goto o
	}
	v = l2 + 1
	if v == 2 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+112+v<<2)))
	if bK == 0 {
		a0 = v
		goto o
	}
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	goto f
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	goto g
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	goto h
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	goto i
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	goto l
n:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	goto m
x:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	goto n
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aL + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if aJ == 0 {
		goto al
	}
	bL = m.G61
	aM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aM {
		goto am
	}
	bM = m.G61
	*(*int32)(unsafe.Add(a, uint32(bM))) = aM + 1
am:
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
al:
	if aI == 0 {
		goto an
	}
	bO = m.G61
	aN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aN {
		goto ao
	}
	bP = m.G61
	*(*int32)(unsafe.Add(a, uint32(bP))) = aN + 1
ao:
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
an:
	if aG == 0 {
		goto ap
	}
	bR = m.G61
	aO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aO {
		goto aq
	}
	bS = m.G61
	*(*int32)(unsafe.Add(a, uint32(bS))) = aO + 1
aq:
	bT = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bT
ap:
	if aF == 0 {
		goto ar
	}
	bU = m.G61
	aP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aP {
		goto as
	}
	bV = m.G61
	*(*int32)(unsafe.Add(a, uint32(bV))) = aP + 1
as:
	bW = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
ar:
	if aD == 0 {
		goto at
	}
	bX = m.G61
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aQ {
		goto au
	}
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(bY))) = aQ + 1
au:
	bZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
at:
	if aE == 0 {
		goto av
	}
	b0 = m.G61
	aR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aR {
		goto aw
	}
	b1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b1))) = aR + 1
aw:
	b2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
av:
	if aH == 0 {
		goto ax
	}
	b3 = m.G61
	aS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aS {
		goto ay
	}
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b4))) = aS + 1
ay:
	b5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b5
ax:
	b6 = m.G61
	g = *(*int32)(unsafe.Add(a, uint32(b6)))
	if g < 1073741824 {
		goto az
	}
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
w:
	b9 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	aD = ay
	aE = ax
	aF = az
	aG = aA
	aH = aw
	aI = aB
	aJ = 0
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
	aB = 0
	goto q
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	aq = al
	ar = am
	as = an
	at = ao
	au = 0
	goto r
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	al = ah
	am = ai
	an = aj
	ao = 0
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ah = ae
	ai = af
	aj = 0
	goto t
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	ae = ac
	af = 0
	goto u
H:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	ac = 0
	goto v
az:
	aT = m.G61
	*(*int32)(unsafe.Add(a, uint32(aT))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	if g == 1073741823 {
		goto w
	}
	b8 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b8))) = g + 2
	goto w
z:
	aU = e + 7330
	goto A
B:
	aV = 2
	goto C
}
func Fn4920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, d, bf, g, l, n, H, o, I, p, J, q, K, r, L int32
	var s, N, t, O, u, P, v, Q, bg, bh, bi, bj, R, bk, bl, bm int32
	var bn, S, bo, bp, bq, br, T, bs, bt, bu, bv, U, bw, bx, by, bz int32
	var V, bA, bB, bC, bD, W, bE, bF, bG, bH, X, bI, bJ, bK, bL, Y int32
	var bM, bN, bO, bP, Z, bQ, bR, bS, h, bT, bU, bV, c, w, aa, ab int32
	var x, ac, ad, ae, y, af, ag, ah, ai, z, aj, ak, al, am, an, A int32
	var ao, ap, aq, ar, as, at, B, au, av, aw, ax, ay, az, aA, C, aB int32
	var aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, E, aS, bW, aT, bX, bY, bZ, aU, b0, b1, b2, aV, b3, b4, b5 int32
	var aW, b6, b7, b8, aX, b9, ca, cb, aY, cc, cd, ce, aZ, cf, cg, ch int32
	var a0, ci, cj, ck, a1, cl, cm, cn, a2, co, F, i, a3, a4, cp, a5 int32
	var e, cq, a6, a7, a8, cr, cs, ct, j, G, k, a9, ba, bb, bc, bd int32
	var f, cu, cv, cw, cx, cy int64
	_, _, _ = bV, cq, ct
	be = m.G0
	b = be - 160
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	d = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	cu = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
		goto e
	}
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < g {
		j = g
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 104311
	cq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	a6 = e + 6360
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto A
	}
	a7 = 9
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto C
	}
	a8 = e + 30796
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, e+124823, b)
	a = m.M
	j = 0
a:
	G = j
E:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+G)))
	if k == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	bb = G + 4
	if bb != 40 {
		G = bb
		goto E
	}
	bc = m.G1
	Fn4633(m, bc+103819, 243, bc+2676)
	a = m.M
	bd = 0
F:
	m.G0 = b + 160
	return bd
c:
	cn = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a2 {
		goto G
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = a2 + 1
G:
	F = 0
H:
	i = *(*int32)(unsafe.Add(a, uint32(b+112+F)))
	if i == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	cp = m.G5
	a5 = F + 4
	if a5 != 40 {
		F = a5
		goto H
	}
	bd = cp
	goto F
e:
	c = 1
	switch l2 + -1 {
	case 0:
		aK = c
		aL = c
		aM = c
		aN = c
		aO = c
		aP = c
		aQ = c
		aR = c
		goto o
	case 1:
		aC = c
		aD = c
		aE = c
		aF = c
		aG = c
		aH = c
		aI = c
		goto p
	case 2:
		av = c
		aw = c
		ax = c
		ay = c
		az = c
		aA = c
		goto q
	case 3:
		ap = c
		aq = c
		ar = c
		as = c
		at = c
		goto r
	case 4:
		ak = c
		al = c
		am = c
		an = c
		goto s
	case 5:
		ag = c
		ah = c
		ai = c
		goto t
	case 6:
		ad = c
		ae = c
		goto u
	case 7:
		ab = c
		goto v
	case 8:
		goto I
	default:
		goto x
	}
f:
	bg = m.G1
	bh = Fn4894(m, l3, l1+l2<<2, b+64, b+112, l2, l, bg+104311)
	a = m.M
	if bh < 0 {
		j = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bi != 0 {
		goto J
	}
	bj = m.G61
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < R {
		goto K
	}
	bk = m.G61
	*(*int32)(unsafe.Add(a, uint32(bk))) = R + 1
K:
	bl = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
J:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm != 0 {
		goto L
	}
	bn = m.G61
	S = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < S {
		goto M
	}
	bo = m.G61
	*(*int32)(unsafe.Add(a, uint32(bo))) = S + 1
M:
	bp = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
L:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bq != 0 {
		goto N
	}
	br = m.G61
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < T {
		goto O
	}
	bs = m.G61
	*(*int32)(unsafe.Add(a, uint32(bs))) = T + 1
O:
	bt = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
N:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bu != 0 {
		goto P
	}
	bv = m.G61
	U = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < U {
		goto Q
	}
	bw = m.G61
	*(*int32)(unsafe.Add(a, uint32(bw))) = U + 1
Q:
	bx = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
P:
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if by != 0 {
		goto R
	}
	bz = m.G61
	V = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < V {
		goto S
	}
	bA = m.G61
	*(*int32)(unsafe.Add(a, uint32(bA))) = V + 1
S:
	bB = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
R:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bC != 0 {
		goto T
	}
	bD = m.G61
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < W {
		goto U
	}
	bE = m.G61
	*(*int32)(unsafe.Add(a, uint32(bE))) = W + 1
U:
	bF = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
T:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bG != 0 {
		goto V
	}
	bH = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < X {
		goto W
	}
	bI = m.G61
	*(*int32)(unsafe.Add(a, uint32(bI))) = X + 1
W:
	bJ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bJ
V:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK != 0 {
		goto X
	}
	bL = m.G61
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Y {
		goto Y
	}
	bM = m.G61
	*(*int32)(unsafe.Add(a, uint32(bM))) = Y + 1
Y:
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
X:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bO != 0 {
		goto Z
	}
	bP = m.G61
	Z = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Z {
		goto aa
	}
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Z + 1
aa:
	bR = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
Z:
	if l2 != 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bS != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, h+124823, b+32)
	a = m.M
	j = g
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto f
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	goto h
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	goto i
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	goto j
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	goto l
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	goto m
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if aR == 0 {
		goto al
	}
	bW = m.G61
	aT = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aT {
		goto am
	}
	bX = m.G61
	*(*int32)(unsafe.Add(a, uint32(bX))) = aT + 1
am:
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
al:
	if aQ == 0 {
		goto an
	}
	bZ = m.G61
	aU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aU {
		goto ao
	}
	b0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b0))) = aU + 1
ao:
	b1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
an:
	if aO == 0 {
		goto ap
	}
	b2 = m.G61
	aV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aV {
		goto aq
	}
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b3))) = aV + 1
aq:
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
ap:
	if aN == 0 {
		goto ar
	}
	b5 = m.G61
	aW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aW {
		goto as
	}
	b6 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b6))) = aW + 1
as:
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
ar:
	if aM == 0 {
		goto at
	}
	b8 = m.G61
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aX {
		goto au
	}
	b9 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b9))) = aX + 1
au:
	ca = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
at:
	if aK == 0 {
		goto av
	}
	cb = m.G61
	aY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aY {
		goto aw
	}
	cc = m.G61
	*(*int32)(unsafe.Add(a, uint32(cc))) = aY + 1
aw:
	cd = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cd
av:
	if aL == 0 {
		goto ax
	}
	ce = m.G61
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aZ {
		goto ay
	}
	cf = m.G61
	*(*int32)(unsafe.Add(a, uint32(cf))) = aZ + 1
ay:
	cg = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
ax:
	if aP == 0 {
		goto az
	}
	ch = m.G61
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < a0 {
		goto aA
	}
	ci = m.G61
	*(*int32)(unsafe.Add(a, uint32(ci))) = a0 + 1
aA:
	cj = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
az:
	ck = m.G61
	a1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a1 {
		goto aB
	}
	cl = m.G61
	*(*int32)(unsafe.Add(a, uint32(cl))) = a1 + 1
aB:
	cm = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cm
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	aK = aE
	aL = aD
	aM = aF
	aN = aG
	aO = aH
	aP = aC
	aQ = aI
	aR = 0
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	aC = av
	aD = aw
	aE = ax
	aF = ay
	aG = az
	aH = aA
	aI = 0
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = 0
	goto q
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	ap = ak
	aq = al
	ar = am
	as = an
	at = 0
	goto r
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	ak = ag
	al = ah
	am = ai
	an = 0
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ag = ad
	ah = ae
	ai = 0
	goto t
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	ad = ab
	ae = 0
	goto u
I:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	ab = 0
	goto v
y:
	a6 = e + 7330
	goto z
A:
	a7 = 1
	goto B
C:
	a8 = e + 125401
	goto D
}
func Fn4921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, d, bf, g, l, n, H, o, I, p, J, q, K, r, L int32
	var s, N, t, O, u, P, v, Q, bg, bh, bi, bj, R, bk, bl, bm int32
	var bn, S, bo, bp, bq, br, T, bs, bt, bu, bv, U, bw, bx, by, bz int32
	var V, bA, bB, bC, bD, W, bE, bF, bG, bH, X, bI, bJ, bK, bL, Y int32
	var bM, bN, bO, bP, Z, bQ, bR, bS, h, bT, bU, bV, c, w, aa, ab int32
	var x, ac, ad, ae, y, af, ag, ah, ai, z, aj, ak, al, am, an, A int32
	var ao, ap, aq, ar, as, at, B, au, av, aw, ax, ay, az, aA, C, aB int32
	var aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, E, aS, bW, aT, bX, bY, bZ, aU, b0, b1, b2, aV, b3, b4, b5 int32
	var aW, b6, b7, b8, aX, b9, ca, cb, aY, cc, cd, ce, aZ, cf, cg, ch int32
	var a0, ci, cj, ck, a1, cl, cm, cn, a2, co, F, i, a3, a4, cp, a5 int32
	var e, cq, a6, a7, a8, cr, cs, ct, j, G, k, a9, ba, bb, bc, bd int32
	var f, cu, cv, cw, cx, cy int64
	_, _, _ = bV, cq, ct
	be = m.G0
	b = be - 160
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	d = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	cu = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
		goto e
	}
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < g {
		j = g
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 104311
	cq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	a6 = e + 6360
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto A
	}
	a7 = 9
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto C
	}
	a8 = e + 30796
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, e+124823, b)
	a = m.M
	j = 0
a:
	G = j
E:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+G)))
	if k == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	bb = G + 4
	if bb != 40 {
		G = bb
		goto E
	}
	bc = m.G1
	Fn4633(m, bc+103819, 257, bc+2676)
	a = m.M
	bd = 0
F:
	m.G0 = b + 160
	return bd
c:
	cn = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a2 {
		goto G
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = a2 + 1
G:
	F = 0
H:
	i = *(*int32)(unsafe.Add(a, uint32(b+112+F)))
	if i == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	cp = m.G5
	a5 = F + 4
	if a5 != 40 {
		F = a5
		goto H
	}
	bd = cp
	goto F
e:
	c = 1
	switch l2 + -1 {
	case 0:
		aK = c
		aL = c
		aM = c
		aN = c
		aO = c
		aP = c
		aQ = c
		aR = c
		goto o
	case 1:
		aC = c
		aD = c
		aE = c
		aF = c
		aG = c
		aH = c
		aI = c
		goto p
	case 2:
		av = c
		aw = c
		ax = c
		ay = c
		az = c
		aA = c
		goto q
	case 3:
		ap = c
		aq = c
		ar = c
		as = c
		at = c
		goto r
	case 4:
		ak = c
		al = c
		am = c
		an = c
		goto s
	case 5:
		ag = c
		ah = c
		ai = c
		goto t
	case 6:
		ad = c
		ae = c
		goto u
	case 7:
		ab = c
		goto v
	case 8:
		goto I
	default:
		goto x
	}
f:
	bg = m.G1
	bh = Fn4894(m, l3, l1+l2<<2, b+64, b+112, l2, l, bg+104311)
	a = m.M
	if bh < 0 {
		j = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bi != 0 {
		goto J
	}
	bj = m.G61
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < R {
		goto K
	}
	bk = m.G61
	*(*int32)(unsafe.Add(a, uint32(bk))) = R + 1
K:
	bl = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
J:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm != 0 {
		goto L
	}
	bn = m.G61
	S = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < S {
		goto M
	}
	bo = m.G61
	*(*int32)(unsafe.Add(a, uint32(bo))) = S + 1
M:
	bp = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
L:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bq != 0 {
		goto N
	}
	br = m.G61
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < T {
		goto O
	}
	bs = m.G61
	*(*int32)(unsafe.Add(a, uint32(bs))) = T + 1
O:
	bt = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
N:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bu != 0 {
		goto P
	}
	bv = m.G61
	U = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < U {
		goto Q
	}
	bw = m.G61
	*(*int32)(unsafe.Add(a, uint32(bw))) = U + 1
Q:
	bx = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
P:
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if by != 0 {
		goto R
	}
	bz = m.G61
	V = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < V {
		goto S
	}
	bA = m.G61
	*(*int32)(unsafe.Add(a, uint32(bA))) = V + 1
S:
	bB = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
R:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bC != 0 {
		goto T
	}
	bD = m.G61
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < W {
		goto U
	}
	bE = m.G61
	*(*int32)(unsafe.Add(a, uint32(bE))) = W + 1
U:
	bF = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
T:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bG != 0 {
		goto V
	}
	bH = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < X {
		goto W
	}
	bI = m.G61
	*(*int32)(unsafe.Add(a, uint32(bI))) = X + 1
W:
	bJ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bJ
V:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK != 0 {
		goto X
	}
	bL = m.G61
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Y {
		goto Y
	}
	bM = m.G61
	*(*int32)(unsafe.Add(a, uint32(bM))) = Y + 1
Y:
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
X:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bO != 0 {
		goto Z
	}
	bP = m.G61
	Z = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Z {
		goto aa
	}
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Z + 1
aa:
	bR = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
Z:
	if l2 != 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bS != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, h+124823, b+32)
	a = m.M
	j = g
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto f
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	goto h
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	goto i
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	goto j
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	goto l
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	goto m
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if aR == 0 {
		goto al
	}
	bW = m.G61
	aT = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aT {
		goto am
	}
	bX = m.G61
	*(*int32)(unsafe.Add(a, uint32(bX))) = aT + 1
am:
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
al:
	if aQ == 0 {
		goto an
	}
	bZ = m.G61
	aU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aU {
		goto ao
	}
	b0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b0))) = aU + 1
ao:
	b1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
an:
	if aO == 0 {
		goto ap
	}
	b2 = m.G61
	aV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aV {
		goto aq
	}
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b3))) = aV + 1
aq:
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
ap:
	if aN == 0 {
		goto ar
	}
	b5 = m.G61
	aW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aW {
		goto as
	}
	b6 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b6))) = aW + 1
as:
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
ar:
	if aM == 0 {
		goto at
	}
	b8 = m.G61
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aX {
		goto au
	}
	b9 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b9))) = aX + 1
au:
	ca = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
at:
	if aK == 0 {
		goto av
	}
	cb = m.G61
	aY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aY {
		goto aw
	}
	cc = m.G61
	*(*int32)(unsafe.Add(a, uint32(cc))) = aY + 1
aw:
	cd = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cd
av:
	if aL == 0 {
		goto ax
	}
	ce = m.G61
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aZ {
		goto ay
	}
	cf = m.G61
	*(*int32)(unsafe.Add(a, uint32(cf))) = aZ + 1
ay:
	cg = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
ax:
	if aP == 0 {
		goto az
	}
	ch = m.G61
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < a0 {
		goto aA
	}
	ci = m.G61
	*(*int32)(unsafe.Add(a, uint32(ci))) = a0 + 1
aA:
	cj = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
az:
	ck = m.G61
	a1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a1 {
		goto aB
	}
	cl = m.G61
	*(*int32)(unsafe.Add(a, uint32(cl))) = a1 + 1
aB:
	cm = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cm
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	aK = aE
	aL = aD
	aM = aF
	aN = aG
	aO = aH
	aP = aC
	aQ = aI
	aR = 0
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	aC = av
	aD = aw
	aE = ax
	aF = ay
	aG = az
	aH = aA
	aI = 0
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = 0
	goto q
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	ap = ak
	aq = al
	ar = am
	as = an
	at = 0
	goto r
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	ak = ag
	al = ah
	am = ai
	an = 0
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ag = ad
	ah = ae
	ai = 0
	goto t
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	ad = ab
	ae = 0
	goto u
I:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	ab = 0
	goto v
y:
	a6 = e + 7330
	goto z
A:
	a7 = 1
	goto B
C:
	a8 = e + 125401
	goto D
}
func Fn4926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bh, e, t, bi, bj, Y, bk, bl, bm, bn, Z, F, bo, aa, bp int32
	var bq, g, p, br, bs, bt, bu, ab, ac, ad, ae, af, bv, ag, G, bw int32
	var ah, bx, by, h, bz, bA, bB, bC, ai, aj, ak, al, am, bD, an, H int32
	var bE, ao, bF, bG, i, ap, aq, bH, bI, c, ar, I, as, at, au, bJ int32
	var av, J, bK, aw, bL, bM, b, u, bN, ax, bO, bP, K, ay, bQ, az int32
	var aA, l, bR, bS, bT, bU, bV, z, aB, aC, bW, A, aD, bX, v, L int32
	var aE, N, aF, aG, aH, aI, w, aJ, O, P, Q, bY, bZ, R, aK, b0 int32
	var S, aL, b1, aM, aN, n, b2, b3, b4, b5, b6, B, aO, aP, b7, b8 int32
	var b9, aQ, ca, cb, aR, cc, cd, ce, cf, cg, aS, ch, ci, cj, ck, o int32
	var cl, cm, cn, co, cp, C, aT, aU, T, U, q, cq, cr, x, aV, D int32
	var d, aW, aX, aY, aZ, a0, a1, cs, E, a2, V, ct, cu, y, a3, a4 int32
	var a5, a6, W, a7, a8, a9, ba, cv, k, j, bb, bc, bd, be, f, cw int32
	var bf, cx, bg int32
	var cy, cz, r, s float64
	X = 0
	bh = m.G0
	e = bh - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bi {
	case 0:
		goto z
	case 1:
		goto A
	default:
		bg = X
	}
B:
	m.G0 = e + 16
	return bg
n:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = cx
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto n
b:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cw == 0 {
		goto f
	}
	bf = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, bf+60133, f, bf+2676)
	a = m.M
	goto f
d:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		f = p
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		f = p
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		f = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = p
	goto b
C:
	Fn4656(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
h:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		goto f
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = ba + 1
	goto f
D:
	E = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[70])))
	y = m.Env.PyObject_VectorcallMethod(m, cu, e+4, int32(-2147483647), V)
	a = m.M
	Fn4580(m, E)
	a = m.M
	a3 = 320
	if y == V {
		f = a3
		goto b
	}
	a4 = Fn4904(m, l0, y, e+12)
	a = m.M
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
	if a4 == 1 {
		goto C
	}
	if a4 != 0 {
		f = a3
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto h
j:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		goto f
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = a1 + 1
	goto f
a:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if d == 0 {
		goto D
	}
	goto j
i:
	d = base.B2i32(D < 1)
	goto a
k:
	if x != 0 {
		goto F
	}
	d = 1
	goto a
c:
	d = 0
	goto a
G:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = cq - cr
	goto k
A:
	if l2 != 0 {
		goto h
	}
	f = 320
	goto b
z:
	bj = m.G5
	if l2 == bj {
		goto H
	}
	Y = 316
	if l2 == 0 {
		f = Y
		goto b
	}
	bk = m.G1
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+79133)
	a = m.M
	f = Y
	goto b
H:
	bn = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[71])))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aa == 0 {
		goto I
	}
	bp = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, F, Z)
	a = m.M
	g = bp
J:
	p = 317
	if g == 0 {
		f = p
		goto b
	}
	br = m.G31
	if g == br {
		goto s
	}
	bs = m.G30
	if g == bs {
		goto s
	}
	bt = m.G5
	if g != bt {
		goto K
	}
s:
	bu = m.G31
	ad = base.B2i32(g == bu)
L:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if ad != 0 {
		goto j
	}
	bv = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[72])))
	G = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ah == 0 {
		goto M
	}
	bx = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, G, ag)
	a = m.M
	h = bx
N:
	if h == 0 {
		f = p
		goto b
	}
	bz = m.G31
	if h == bz {
		goto u
	}
	bA = m.G30
	if h == bA {
		goto u
	}
	bB = m.G5
	if h != bB {
		goto O
	}
u:
	bC = m.G31
	ak = base.B2i32(h == bC)
P:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if ak == 0 {
		goto j
	}
	bD = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[73])))
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ao == 0 {
		goto Q
	}
	bF = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, H, an)
	a = m.M
	i = bF
R:
	if i == 0 {
		f = p
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
S:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bI, e+4, int32(-2147483647), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto l
	}
	I = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		at = I
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto l
	}
	at = as
T:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if c == 0 {
		f = p
		goto b
	}
	bJ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[72])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aw == 0 {
		goto U
	}
	bL = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, J, av)
	a = m.M
	b = bL
V:
	if b != 0 {
		goto W
	}
	k = c
	j = 0
	goto d
I:
	bq = m.Env.PyObject_GetAttr(m, F, Z)
	a = m.M
	g = bq
	goto J
K:
	ab = 0
	ac = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ac < ab {
		k = g
		j = ab
		goto d
	}
	ad = ac
	goto L
M:
	by = m.Env.PyObject_GetAttr(m, G, ag)
	a = m.M
	h = by
	goto N
O:
	ai = 0
	aj = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aj < ai {
		k = h
		j = ai
		goto d
	}
	ak = aj
	goto P
Q:
	bG = m.Env.PyObject_GetAttr(m, H, an)
	a = m.M
	i = bG
	goto R
U:
	bM = m.Env.PyObject_GetAttr(m, J, av)
	a = m.M
	b = bM
	goto V
W:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G35
	if u != bN {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = m.G35
	if ax != bO {
		goto Y
	}
	cy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_le(cy, cz) == 0 {
		goto c
	}
	d = 1
	goto a
e:
	if q < 0 {
		k = c
		j = b
		goto d
	}
	d = q
	goto a
m:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	q = T
	goto e
g:
	o = m.Env.PyObject_RichCompare(m, c, b, int32(1))
	a = m.M
	if o == 0 {
		k = c
		j = b
		goto d
	}
	cl = m.G31
	if o == cl {
		goto w
	}
	cm = m.G30
	if o == cm {
		goto w
	}
	cn = m.G5
	if o != cn {
		goto Z
	}
w:
	co = m.G31
	C = base.B2i32(o == co)
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		q = C
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		q = C
		goto e
	}
	T = C
	U = o
	goto m
X:
	bW = m.G36
	if u != bW {
		goto ab
	}
	A = 1
	if c == b {
		d = A
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = m.G36
	if aD != bX {
		goto ac
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != L {
		goto ad
	}
	w = int32(uint32(v) >> 3)
ae:
	if w == 0 {
		d = A
		goto a
	}
	if w == 1 {
		goto G
	}
	aJ = w<<2 + 8
	O = c + aJ
	P = w
	Q = b + aJ
af:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bY - bZ
	if uint32(P) < 2 {
		x = R
		goto k
	}
	aK = -4
	if R == 0 {
		O = O + aK
		P = P + -1
		Q = Q + aK
		goto af
	}
	x = R
	goto k
Y:
	bP = m.G36
	if ax != bP {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(K) {
		goto ag
	}
	ay = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_le(r, base.F64_convert_i32_s(bQ*(ay-K&3))) == 0 {
		goto c
	}
	d = ay
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ah
	}
	if base.F64_le(r, float64(0)) == 0 {
		goto c
	}
	d = 1
	goto a
ah:
	az = K & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ai
	}
	aA = 1
	if uint32(aA) < uint32(az) {
		goto c
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		d = aA
		goto a
	}
aj:
	l = m.Env.PyObject_RichCompare(m, c, b, int32(1))
	a = m.M
	if l == 0 {
		k = c
		j = b
		goto d
	}
	bR = m.G31
	if l == bR {
		goto x
	}
	bS = m.G30
	if l == bS {
		goto x
	}
	bT = m.G5
	if l != bT {
		goto ak
	}
x:
	bU = m.G31
	z = base.B2i32(l == bU)
al:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		q = z
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC == 0 {
		T = z
		U = l
		goto m
	}
	q = z
	goto e
ai:
	if az == 0 {
		d = 1
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aj
ak:
	bV = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	z = bV
	goto al
ab:
	b7 = m.G17
	if u != b7 {
		goto am
	}
	if c != b {
		goto an
	}
	d = 1
	goto a
ac:
	b0 = m.G35
	if aD != b0 {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ao
	}
	aL = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ge(s, base.F64_convert_i32_s(b1*(aL-S&3))) != 0 {
		d = aL
		goto a
	}
	goto c
ad:
	aE = 3
	N = v & aE
	aF = L & aE
	if !(uint32(N) <= uint32(aF)) {
		D = -1
		goto i
	}
	if !(uint32(aF) <= uint32(N)) {
		D = 1
		goto i
	}
	aG = 3
	aH = int32(uint32(v) >> (uint(aG) % 32))
	aI = (aH - int32(uint32(L)>>(uint(aG)%32))) * (1 - N)
	if aI != 0 {
		D = aI
		goto i
	}
	w = aH
	goto ae
ao:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto ap
	}
	if base.F64_ge(s, float64(0)) == 0 {
		goto c
	}
	d = A
	goto a
ap:
	aM = S & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto aq
	}
	aN = 1
	if uint32(aN) < uint32(aM) {
		d = aN
		goto a
	}
	if base.F64_lt(s, float64(1.073741824e+09)) != 0 {
		goto c
	}
ar:
	n = m.Env.PyObject_RichCompare(m, c, b, int32(1))
	a = m.M
	if n == 0 {
		k = c
		j = b
		goto d
	}
	b2 = m.G31
	if n == b2 {
		goto y
	}
	b3 = m.G30
	if n == b3 {
		goto y
	}
	b4 = m.G5
	if n != b4 {
		goto as
	}
y:
	b5 = m.G31
	B = base.B2i32(n == b5)
at:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		q = B
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP == 0 {
		T = B
		U = n
		goto m
	}
	q = B
	goto e
aq:
	if aM == 0 {
		goto c
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) != 0 {
		d = A
		goto a
	}
	goto ar
as:
	b6 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	B = b6
	goto at
am:
	cb = m.G37
	if u != cb {
		goto au
	}
	if c != b {
		goto av
	}
	d = 1
	goto a
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = m.G17
	if b8 != b9 {
		goto g
	}
	aQ = m.Env.PyUnicode_Compare(m, c, b)
	a = m.M
	if aQ != -1 {
		goto aw
	}
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca != 0 {
		k = c
		j = b
		goto d
	}
aw:
	d = base.B2i32(aQ < 1)
	goto a
au:
	cg = m.G38
	if u != cg {
		goto g
	}
	if c != b {
		goto ax
	}
	d = 1
	goto a
av:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = m.G37
	if aR == cc {
		cd = Fn4927(m, c, b)
		a = m.M
		d = cd
		goto a
	}
	ce = m.G38
	if aR != ce {
		goto g
	}
	cf = Fn4928(m, c, b)
	a = m.M
	d = cf
	goto a
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = m.G38
	if aS == ch {
		ci = Fn4929(m, c, b)
		a = m.M
		d = ci
		goto a
	}
	cj = m.G37
	if aS != cj {
		goto g
	}
	ck = Fn4930(m, c, b)
	a = m.M
	d = ck
	goto a
Z:
	cp = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	C = cp
	goto aa
F:
	if v&2 != 0 {
		goto ay
	}
	aV = x
az:
	D = aV
	goto i
ay:
	aV = 0 - x
	goto az
}
func Fn7936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bx, b, by, R, S, ab, bz, bA, t, H, bB, bC, bD, I, ac int32
	var g, bE, ad, bF, ae, bG, J, bH, bI, bJ, af, ag, bK, d, ah, bL int32
	var bM, bN, bO, ai, aj, ak, al, am, bP, T, bQ, B, an, ao, bR, bS int32
	var bT, ap, aq, ar, as, j, bU, at, bV, au, bW, bX, e, av, aw, bY int32
	var ax, bZ, ay, b0, b1, k, az, b2, aA, b3, aB, b4, b5, c, K, aC int32
	var aD, aE, aF, aG, U, b6, aH, aI, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, L, ci, N, V, aJ, f, cj, ck, W, y, cl, cm, s int32
	var aK, aL, X, cn, co, cp, aM, cq, cr, aN, aO, aP, aQ, aR, l, aS int32
	var aT, aU, aV, cs, ct, Y, Z, aW, aX, aY, aZ, h, n, a0, a1, cu int32
	var cv, a2, cw, u, a3, O, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, P, C, bh, bi, z, D, E, F, bj, bk, o, p, q int32
	var r, bl, bm, v, w, x, bn, bo, bp, bq, br, bs, i, bt, A, Q int32
	var bu, bv, bw, G int32
	var cx int64
	_, _ = bD, bJ
	aa = 0
	bx = m.G0
	b = bx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	by = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	if l3 == aa {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 113715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 125401
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, J+124823, b)
	a = m.M
b:
	bw = m.G1
	Fn7794(m, bw+113543, 205, bw+729)
	a = m.M
	G = 0
d:
	m.G0 = b + 128
	return G
n:
	ah = 206
	if d == 0 {
		i = ah
		goto a
	}
	bL = m.G31
	if d == bL {
		goto o
	}
	bM = m.G30
	if d == bM {
		goto o
	}
	bN = m.G5
	if d != bN {
		goto H
	}
o:
	bO = m.G31
	aj = base.B2i32(d == bO)
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if aj != 0 {
		goto e
	}
	am = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[77])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[78])))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, bP, T, bQ)
	a = m.M
	if B == 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		j = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
	j = B
q:
	bU = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[79])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if au == 0 {
		goto K
	}
	bW = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, at)
	a = m.M
	e = bW
L:
	if e != 0 {
		goto M
	}
	aC = j
	aD = 207
N:
	aE = 0
	z = aC
	D = aE
	E = aE
	F = aD
f:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if e == 0 {
		v = D
		w = E
		x = F
		goto g
	}
	o = D
	p = E
	q = e
	r = F
c:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		v = o
		w = p
		x = r
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		v = o
		w = p
		x = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = o
	w = p
	x = r
g:
	if w == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	if v == 0 {
		i = x
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		i = x
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		i = x
		goto a
	}
	br = v
	bs = x
O:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	i = bs
a:
	bt = m.G1
	Fn7794(m, bt+113543, i, bt+729)
	a = m.M
	A = 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		G = A
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		G = A
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		G = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = A
	goto d
P:
	bK = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bK
	goto n
Q:
	if t == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
i:
	bE = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[76])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ae == 0 {
		goto P
	}
	bG = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bG
	goto n
l:
	if l2 != 1 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	g = I
	goto i
m:
	bz = m.G1
	bA = Fn7905(m, l3, l1+l2<<2, b+96, b+60, l2, R, bz+113715)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bA < 0 {
		goto Q
	}
	if l2 != 0 {
		g = t
		goto i
	}
	if t != 0 {
		g = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 113715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 125401
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+124823, b+32)
	a = m.M
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto m
T:
	P = 207
	C = 0
	if h == C {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = C
	p = l
	q = n
	r = P
	goto c
e:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		A = be
		goto s
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	A = bg
	goto s
U:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		i = ah
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 206
	if ar == 0 {
		br = d
		bs = as
		goto O
	}
	i = as
	goto a
H:
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < 0 {
		goto U
	}
	aj = ai
	goto I
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto t
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ao, bS)
	a = m.M
	if bT != 0 {
		goto V
	}
	i = 207
	goto a
t:
	ap = Fn7797(m, T)
	a = m.M
	if ap != 0 {
		j = ap
		goto q
	}
	i = 207
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	bX = m.Env.PyObject_GetAttr(m, j, at)
	a = m.M
	e = bX
	goto L
W:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G17
	if U != b6 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH <= 1073741823 {
		goto Y
	}
	f = c
j:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	y = Fn7787(m, ck, b+100, -2147483647)
	a = m.M
	if y != 0 {
		goto Z
	}
	z = f
	D = W
	E = 0
	F = K
	goto f
M:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bY = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[80])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ay == 0 {
		goto aa
	}
	b0 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	k = b0
ab:
	if k != 0 {
		goto ac
	}
	az = 0
	o = az
	p = az
	q = e
	r = 208
	goto c
aa:
	b1 = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	k = b1
	goto ab
ac:
	b2 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[81])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aB == 0 {
		goto ad
	}
	b4 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, k, aA)
	a = m.M
	c = b4
ae:
	K = 208
	if c != 0 {
		goto W
	}
	aC = k
	aD = K
	goto N
ad:
	b5 = m.Env.PyObject_GetAttr(m, k, aA)
	a = m.M
	c = b5
	goto ae
w:
	if 1073741823 < V {
		f = N
		goto j
	}
	aJ = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		f = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = N
	goto j
X:
	b7 = m.G36
	if U != b7 {
		goto af
	}
	b8 = m.G36
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+44))
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = ca
x:
	if L != 0 {
		goto ag
	}
	o = 0
	p = c
	q = e
	r = 208
	goto c
Y:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	N = c
	V = aI
	goto w
af:
	cb = m.G35
	if U == cb {
		cc = m.G35
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = ce
		goto x
	}
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[82])))
	ch = m.Env.PyObject_Format(m, c, cg)
	a = m.M
	L = ch
	goto x
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L
	V = ci
	goto w
Z:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[84])))
	s = m.Env.PyObject_Format(m, y, cm)
	a = m.M
	if s == 0 {
		z = f
		D = W
		E = y
		F = K
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	X = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aN = 25
	aO = 31
	aP = 2
	aQ = 7
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = Fn7907(m, b+96, 5, cq+cr+15, aM<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aM)>>(uint(aP)%32))&aQ|(aR<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aR)>>(uint(aP)%32))&aQ))
	a = m.M
	if l == 0 {
		z = f
		D = s
		E = 0
		F = K
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ct = m.G43
	if cs == ct {
		goto ah
	}
	h = 0
	n = e
	a0 = b + 64 | 4
	a1 = -2147483646
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	cu = m.G72
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	a2 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	u = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[89])))
	if u == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
aj:
	O = m.Env.PyObject_Vectorcall(m, n, a0, a1, u)
	a = m.M
	if h == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if O != 0 {
		goto ak
	}
	i = 207
	goto a
ah:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	h = Z
	n = Y
	a0 = b + 64
	a1 = 3
	goto ai
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
}
func Fn7949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bx, b, by, R, S, ab, bz, bA, t, H, bB, bC, bD, I, ac int32
	var g, bE, ad, bF, ae, bG, J, bH, bI, bJ, af, ag, bK, d, ah, bL int32
	var bM, bN, bO, ai, aj, ak, al, am, bP, T, bQ, B, an, ao, bR, bS int32
	var bT, ap, aq, ar, as, j, bU, at, bV, au, bW, bX, e, av, aw, bY int32
	var ax, bZ, ay, b0, b1, k, az, b2, aA, b3, aB, b4, b5, c, K, aC int32
	var aD, aE, aF, aG, U, b6, aH, aI, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, L, ci, N, V, aJ, f, cj, ck, W, y, cl, cm, s int32
	var aK, aL, X, cn, co, cp, aM, cq, cr, aN, aO, aP, aQ, aR, l, aS int32
	var aT, aU, aV, cs, ct, Y, Z, aW, aX, aY, aZ, h, n, a0, a1, cu int32
	var cv, a2, cw, u, a3, O, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, P, C, bh, bi, z, D, E, F, bj, bk, o, p, q int32
	var r, bl, bm, v, w, x, bn, bo, bp, bq, br, bs, i, bt, A, Q int32
	var bu, bv, bw, G int32
	var cx int64
	_, _ = bD, bJ
	aa = 0
	bx = m.G0
	b = bx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	by = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	if l3 == aa {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 113715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 125401
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, J+124823, b)
	a = m.M
b:
	bw = m.G1
	Fn7794(m, bw+113598, 358, bw+729)
	a = m.M
	G = 0
d:
	m.G0 = b + 128
	return G
n:
	ah = 359
	if d == 0 {
		i = ah
		goto a
	}
	bL = m.G31
	if d == bL {
		goto o
	}
	bM = m.G30
	if d == bM {
		goto o
	}
	bN = m.G5
	if d != bN {
		goto H
	}
o:
	bO = m.G31
	aj = base.B2i32(d == bO)
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if aj != 0 {
		goto e
	}
	am = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[77])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[78])))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, bP, T, bQ)
	a = m.M
	if B == 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		j = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
	j = B
q:
	bU = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[79])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if au == 0 {
		goto K
	}
	bW = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, at)
	a = m.M
	e = bW
L:
	if e != 0 {
		goto M
	}
	aC = j
	aD = 360
N:
	aE = 0
	z = aC
	D = aE
	E = aE
	F = aD
f:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if e == 0 {
		v = D
		w = E
		x = F
		goto g
	}
	o = D
	p = E
	q = e
	r = F
c:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		v = o
		w = p
		x = r
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		v = o
		w = p
		x = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = o
	w = p
	x = r
g:
	if w == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	if v == 0 {
		i = x
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		i = x
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		i = x
		goto a
	}
	br = v
	bs = x
O:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	i = bs
a:
	bt = m.G1
	Fn7794(m, bt+113598, i, bt+729)
	a = m.M
	A = 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		G = A
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		G = A
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		G = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = A
	goto d
P:
	bK = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bK
	goto n
Q:
	if t == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
i:
	bE = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[76])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ae == 0 {
		goto P
	}
	bG = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bG
	goto n
l:
	if l2 != 1 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	g = I
	goto i
m:
	bz = m.G1
	bA = Fn7905(m, l3, l1+l2<<2, b+96, b+60, l2, R, bz+113715)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bA < 0 {
		goto Q
	}
	if l2 != 0 {
		g = t
		goto i
	}
	if t != 0 {
		g = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 113715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 125401
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+124823, b+32)
	a = m.M
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto m
T:
	P = 360
	C = 0
	if h == C {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = C
	p = l
	q = n
	r = P
	goto c
e:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		A = be
		goto s
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	A = bg
	goto s
U:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		i = ah
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 359
	if ar == 0 {
		br = d
		bs = as
		goto O
	}
	i = as
	goto a
H:
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < 0 {
		goto U
	}
	aj = ai
	goto I
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto t
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ao, bS)
	a = m.M
	if bT != 0 {
		goto V
	}
	i = 360
	goto a
t:
	ap = Fn7797(m, T)
	a = m.M
	if ap != 0 {
		j = ap
		goto q
	}
	i = 360
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	bX = m.Env.PyObject_GetAttr(m, j, at)
	a = m.M
	e = bX
	goto L
W:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G17
	if U != b6 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH <= 1073741823 {
		goto Y
	}
	f = c
j:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	y = Fn7787(m, ck, b+100, -2147483647)
	a = m.M
	if y != 0 {
		goto Z
	}
	z = f
	D = W
	E = 0
	F = K
	goto f
M:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bY = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[80])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ay == 0 {
		goto aa
	}
	b0 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	k = b0
ab:
	if k != 0 {
		goto ac
	}
	az = 0
	o = az
	p = az
	q = e
	r = 361
	goto c
aa:
	b1 = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	k = b1
	goto ab
ac:
	b2 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[81])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aB == 0 {
		goto ad
	}
	b4 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, k, aA)
	a = m.M
	c = b4
ae:
	K = 361
	if c != 0 {
		goto W
	}
	aC = k
	aD = K
	goto N
ad:
	b5 = m.Env.PyObject_GetAttr(m, k, aA)
	a = m.M
	c = b5
	goto ae
w:
	if 1073741823 < V {
		f = N
		goto j
	}
	aJ = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		f = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = N
	goto j
X:
	b7 = m.G36
	if U != b7 {
		goto af
	}
	b8 = m.G36
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+44))
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = ca
x:
	if L != 0 {
		goto ag
	}
	o = 0
	p = c
	q = e
	r = 361
	goto c
Y:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	N = c
	V = aI
	goto w
af:
	cb = m.G35
	if U == cb {
		cc = m.G35
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = ce
		goto x
	}
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[82])))
	ch = m.Env.PyObject_Format(m, c, cg)
	a = m.M
	L = ch
	goto x
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L
	V = ci
	goto w
Z:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[84])))
	s = m.Env.PyObject_Format(m, y, cm)
	a = m.M
	if s == 0 {
		z = f
		D = W
		E = y
		F = K
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	X = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aN = 25
	aO = 31
	aP = 2
	aQ = 7
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = Fn7907(m, b+96, 5, cq+cr+15, aM<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aM)>>(uint(aP)%32))&aQ|(aR<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aR)>>(uint(aP)%32))&aQ))
	a = m.M
	if l == 0 {
		z = f
		D = s
		E = 0
		F = K
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ct = m.G43
	if cs == ct {
		goto ah
	}
	h = 0
	n = e
	a0 = b + 64 | 4
	a1 = -2147483646
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	cu = m.G72
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	a2 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	u = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[89])))
	if u == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
aj:
	O = m.Env.PyObject_Vectorcall(m, n, a0, a1, u)
	a = m.M
	if h == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if O != 0 {
		goto ak
	}
	i = 360
	goto a
ah:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	h = Z
	n = Y
	a0 = b + 64
	a1 = 3
	goto ai
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
}
func Fn8837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bz, b, af, ag, e, L, bA, r, N, ah, ai, O, bB, bC, aj int32
	var ak, al, P, Q, R, S, am, T, an, U, bD, ao, ap, aq, V, ar int32
	var bE, W, as, at, bF, au, bG, av, bH, aw, s, ax, bI, ay, bJ, az int32
	var t, aA, bK, aB, bL, aC, u, aD, X, Y, aE, bM, aF, aG, Z, i int32
	var j, bN, bO, bP, bQ, aH, aa, aI, bR, aJ, bS, bT, bU, v, bV, aK int32
	var bW, ab, bX, k, l, n, aL, w, ac, aM, bY, aN, aO, f, bZ, x int32
	var b0, b1, b2, b3, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, y, z int32
	var g, A, b4, c, b5, aY, B, aZ, a0, o, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, h, C, bb, bc, D, bd, be, E, bf, bg, F, bh int32
	var bi, bj, bk, p, G, b6, b7, b8, bl, b9, ca, cb, H, bm, bn, I int32
	var bo, bp, J, bq, br, K, bs, bt, bu, bv, bw, q int32
	var bx, cc, cd, ad, by int64
	_, _, _, _ = bZ, b2, b8, cb
	ae = 0
	bz = m.G0
	b = bz - 144
	m.G0 = b
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	af = 1
	if af < l2 {
		goto x
	}
	ag = af
y:
	e = m.Env.PyTuple_FromArray(m, l1+4, ag+-1)
	a = m.M
	if e == 0 {
		q = ae
		goto b
	}
	L = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	cc = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	if l3 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto p
	}
	if l2 == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
z:
	ai = 1
	if l2 < ai {
		goto B
	}
	O = ai
C:
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if bC&4 == 0 {
		goto D
	}
	aj = 2
	ak = l1 + l2<<(uint(aj)%32)
	al = O << (uint(aj) % 32)
	P = b + 80 + al
	Q = 0
E:
	R = Q << 2
	S = *(*int32)(unsafe.Add(a, uint32(l3+16+R)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if am == 0 {
		goto F
	}
	T = P + 4
	an = am
	U = b + 112 + al
G:
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if bD == S {
		goto H
	}
	ao = 4
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if ap != 0 {
		T = T + ao
		an = ap
		U = U + ao
		goto G
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aq = Fn8838(m, S, b+80, P, b+140)
	a = m.M
	if aq != 1 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(ak+R)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+112+bE<<2))) = V
K:
	at = Q + 1
	if at != r {
		Q = at
		goto E
	}
L:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if au != 0 {
		s = au
		goto M
	}
	bG = m.G30
	av = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < av {
		goto N
	}
	bH = m.G30
	*(*int32)(unsafe.Add(a, uint32(bH))) = av + 1
N:
	aw = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	s = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ax != 0 {
		t = ax
		goto O
	}
	bI = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ay {
		goto P
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ay + 1
P:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	t = az
O:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA != 0 {
		u = aA
		goto Q
	}
	bK = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aB {
		goto R
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aB + 1
R:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	u = aC
Q:
	if 0 < l2 {
		k = u
		l = s
		n = t
		goto d
	}
	aD = (1 - l2) & 3
	if aD == 0 {
		Z = l2
		goto S
	}
	X = l2
	Y = b + 112 + l2<<2
	aE = aD
T:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bM == 0 {
		p = X
		goto e
	}
	aF = X + 1
	aG = aE + -1
	if aG != 0 {
		X = aF
		Y = Y + 4
		aE = aG
		goto T
	}
	Z = aF
S:
	if uint32(l2+2) < 3 {
		k = u
		l = s
		n = t
		goto d
	}
	i = Z
	j = b + 112 + Z<<2
U:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if bN == 0 {
		p = i
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bO != 0 {
		goto V
	}
	p = i + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 93268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 125401
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, G+124823, b+32)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bu {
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
	bw = m.G1
	Fn8751(m, bw+93225, 27, bw+2773)
	a = m.M
	q = ae
b:
	m.G0 = b + 144
	return q
x:
	ag = l2
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl + 93268
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, bl+125357, b+64)
	a = m.M
	goto c
X:
	p = i + 2
	goto e
Y:
	p = i + 3
	goto e
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bj {
		q = h
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		q = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = h
	goto b
r:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	h = ba
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if z == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a5 + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	if A == 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a6 + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		h = c
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		h = c
		goto a
	}
	a9 = d
	ba = c
	goto r
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto n
o:
	a1 = m.G1
	Fn8751(m, a1+93225, 27, a1+2773)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		h = 0
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	a4 = 0
	if a3 != 0 {
		h = a4
		goto a
	}
	a9 = o
	ba = a4
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aU + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aV + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + 1
ae:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	g = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	A = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[95])))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
	c = m.Env.X_PyObject_GC_New(m, b4)
	a = m.M
	if c == 0 {
		o = d
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	b5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5 + 5461
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
af:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(B)
	by = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	if g == B {
		goto Z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a0 + 1
	goto n
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aP = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aP != 0 {
		d = aP
		goto u
	}
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		o = aQ
		goto o
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	o = aS
	goto o
I:
	if aq != -1 {
		goto W
	}
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 93268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125401
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, x+124823, b)
	a = m.M
	goto f
d:
	aL = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[97])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[98])))
	if aM < 1 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bY != 28 {
		goto v
	}
	aN = m.G1
	aO = aM + -1
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[98]))) = aO
	f = *(*int32)(unsafe.Add(a, uint32(aN+978260+aO<<2)+412))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(f))) = ad
	bZ = m.Env.PyObject_Init(m, f, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	d = f
	goto u
p:
	if l2 < 1 {
		goto ah
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bR = m.G30
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aJ {
		goto aj
	}
	bS = m.G30
	*(*int32)(unsafe.Add(a, uint32(bS))) = aJ + 1
aj:
	bT = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	bU = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(bU)))
	if v < 1073741824 {
		goto ak
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
w:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	bX = m.G30
	k = ab
	l = bX
	n = ab
	goto d
B:
	O = l2
	goto C
D:
	bF = Fn8839(m, l3, b+80, b+112, O, r)
	a = m.M
	if bF < 0 {
		goto c
	}
	goto L
H:
	W = *(*int32)(unsafe.Add(a, uint32(ak+R)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
al:
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	goto K
V:
	bP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bP == 0 {
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bQ == 0 {
		goto Y
	}
	aH = i + 4
	if aH != 1 {
		i = aH
		j = j + 16
		goto U
	}
	k = u
	l = s
	n = t
	goto d
ak:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	if v == 1073741823 {
		goto w
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = v + 2
	goto w
}
func Fn9567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bh, b, bi, W, X, am, Y, bj, bk, t, C, bl, bm, bn, D int32
	var an, d, bo, ao, bp, ap, bq, E, br, bs, bt, aq, ar, bu, l, x int32
	var y, bv, as, bw, at, bx, by, e, au, av, Z, bz, aw, ax, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, F, G, bL, aa, H, ay, c int32
	var bM, az, bN, aA, bO, bP, u, ab, f, aB, aC, ac, bQ, aD, aE, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, I, ad, b2, J, ae, aF int32
	var g, b3, aG, b4, aH, b5, b6, v, K, h, aI, aJ, af, b7, aK, aL int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, L, aM, aN, aO, aP int32
	var aQ, cj, N, ag, aR, i, ck, aS, cl, aT, cm, cn, w, j, aU, aV int32
	var ah, co, aW, aX, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, O int32
	var ai, aj, cA, P, ak, aY, k, z, cB, cC, cD, cE, cF, aZ, cG, cH int32
	var cI, cJ, a0, Q, R, S, T, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, U, n, o, p, q, r, s, bd, A, V, be, bf, bg int32
	var B int32
	var cK int64
	_, _ = bn, bt
	al = 0
	bh = m.G0
	b = bh - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bi = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	if l3 == al {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 125401
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, E+124823, b)
	a = m.M
b:
	bg = m.G1
	Fn9193(m, bg+107244, 455, bg+967)
	a = m.M
	B = 0
c:
	m.G0 = b + 112
	return B
l:
	x = 457
	if l != 0 {
		goto G
	}
	y = 0
	n = y
	o = y
	p = y
	q = y
	r = y
	s = x
a:
	Fn9145(m, q)
	a = m.M
	Fn9145(m, p)
	a = m.M
	Fn9145(m, n)
	a = m.M
	Fn9145(m, o)
	a = m.M
	Fn9145(m, r)
	a = m.M
	bd = m.G1
	Fn9193(m, bd+107244, s, bd+967)
	a = m.M
	A = 0
H:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		B = A
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < be {
		B = A
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bf
	if bf != 0 {
		B = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	B = A
	goto c
I:
	bu = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	l = bu
	goto l
J:
	if t == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
f:
	bo = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[100])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ap == 0 {
		goto I
	}
	bq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	l = bq
	goto l
j:
	if l2 != 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	d = D
	goto f
k:
	Y = 0
	bj = m.G1
	bk = Fn9492(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, bj+108023, Y)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk < Y {
		goto J
	}
	if l2 != 0 {
		d = t
		goto f
	}
	if t != 0 {
		d = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125401
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+124823, b+32)
	a = m.M
	goto b
E:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto k
G:
	bv = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[101])))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if at == 0 {
		goto M
	}
	bx = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l, as)
	a = m.M
	e = bx
N:
	if e == 0 {
		bc = l
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = m.G17
	if Z != bz {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw <= 1073741823 {
		goto P
	}
	c = e
g:
	bM = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[103])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aA == 0 {
		goto Q
	}
	bO = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	u = bO
R:
	if u == 0 {
		bc = c
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = 0
	f = Fn9203(m, u, b+64|4, -2147483648, ab)
	a = m.M
	if f != 0 {
		goto S
	}
	aN = ab
	aO = u
	aP = 0
	aQ = x
T:
	n = 0
	o = aN
	p = aO
	q = c
	r = aP
	s = aQ
	goto a
M:
	by = m.Env.PyObject_GetAttr(m, l, as)
	a = m.M
	e = by
	goto N
m:
	U = 0
	n = U
	o = U
	p = U
	q = bc
	r = U
	s = x
	goto a
o:
	if 1073741823 < aa {
		c = H
		goto g
	}
	ay = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		c = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = H
	goto g
O:
	bA = m.G36
	if Z != bA {
		goto U
	}
	bB = m.G36
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+44))
	bD = m.T0[bC].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = bD
p:
	if F != 0 {
		goto V
	}
	G = 0
	n = G
	o = G
	p = e
	q = G
	r = G
	s = x
	goto a
P:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	aa = ax
	H = e
	goto o
U:
	bE = m.G35
	if Z == bE {
		bF = m.G35
		bG = *(*int32)(unsafe.Add(a, uint32(bF)+44))
		bH = m.T0[bG].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = bH
		goto p
	}
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[102])))
	bK = m.Env.PyObject_Format(m, e, bJ)
	a = m.M
	F = bK
	goto p
V:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = bL
	H = F
	goto o
Q:
	bP = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	u = bP
	goto R
d:
	z = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = 25
	R = 31
	S = 2
	T = 7
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a3 = Fn9547(m, b+64, 9, cG+cH+cI+cJ+26, a0<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(a0)>>(uint(S)%32))&T|(aZ<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(aZ)>>(uint(S)%32))&T)|(a1<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(a1)>>(uint(S)%32))&T)|(a2<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(a2)>>(uint(S)%32))&T))
	a = m.M
	if a3 != 0 {
		goto W
	}
	n = i
	o = k
	p = g
	q = c
	r = 0
	s = x
	goto a
q:
	if 1073741823 < ak {
		k = P
		goto d
	}
	aY = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		k = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = P
	goto d
X:
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	P = O
	ak = cA
	goto q
h:
	n = ai
	o = 0
	p = g
	q = c
	r = aj
	s = 458
	goto a
e:
	ck = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[109])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aT == 0 {
		goto Y
	}
	cm = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	w = cm
Z:
	if w == 0 {
		ai = i
		aj = K
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	j = Fn9203(m, w, b+64|4, -2147483648, 0)
	a = m.M
	if j != 0 {
		goto aa
	}
	n = i
	o = w
	p = g
	q = c
	r = 0
	s = 458
	goto a
r:
	if 1073741823 < ag {
		i = N
		goto e
	}
	aR = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		i = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = N
	goto e
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	N = L
	ag = cj
	goto r
S:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G17
	if ac != bQ {
		goto ac
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD <= 1073741823 {
		goto ad
	}
	g = f
i:
	b3 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[110])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aH == 0 {
		goto ae
	}
	b5 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	v = b5
af:
	if v == 0 {
		aM = ab
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = 0
	h = Fn9203(m, v, b+64|4, -2147483648, K)
	a = m.M
	if h == K {
		ai = v
		aj = K
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b7 = m.G17
	if af != b7 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK <= 1073741823 {
		goto ah
	}
	i = h
	goto e
v:
	if 1073741823 < ae {
		g = J
		goto i
	}
	aF = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		g = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = J
	goto i
ac:
	bR = m.G36
	if ac != bR {
		goto ai
	}
	bS = m.G36
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+44))
	bU = m.T0[bT].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	I = bU
w:
	if I != 0 {
		goto aj
	}
	ad = 0
	n = f
	o = ad
	p = ad
	q = c
	r = ad
	s = x
	goto a
ad:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	J = f
	ae = aE
	goto v
ai:
	bV = m.G35
	if ac == bV {
		bW = m.G35
		bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
		bY = m.T0[bX].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		I = bY
		goto w
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[102])))
	b1 = m.Env.PyObject_Format(m, f, b0)
	a = m.M
	I = b1
	goto w
aj:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	J = I
	ae = b2
	goto v
ae:
	b6 = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	v = b6
	goto af
t:
	aN = aM
	aO = g
	aP = 0
	aQ = 458
	goto T
ag:
	b8 = m.G36
	if af != b8 {
		goto ak
	}
	b9 = m.G36
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	L = cb
x:
	if L != 0 {
		goto ab
	}
	aM = h
	goto t
ah:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	N = h
	ag = aL
	goto r
ak:
	cc = m.G35
	if af == cc {
		cd = m.G35
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		L = cf
		goto x
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[102])))
	ci = m.Env.PyObject_Format(m, h, ch)
	a = m.M
	L = ci
	goto x
Y:
	cn = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	w = cn
	goto Z
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = m.G17
	if ah != co {
		goto al
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if aW <= 1073741823 {
		goto am
	}
	k = j
	goto d
al:
	cp = m.G36
	if ah != cp {
		goto an
	}
	cq = m.G36
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+44))
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	O = cs
z:
	if O != 0 {
		goto X
	}
	ai = i
	aj = j
	goto h
am:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	P = j
	ak = aX
	goto q
an:
	ct = m.G35
	if ah == ct {
		cu = m.G35
		cv = *(*int32)(unsafe.Add(a, uint32(cu)+44))
		cw = m.T0[cv].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		O = cw
		goto z
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[102])))
	cz = m.Env.PyObject_Format(m, j, cy)
	a = m.M
	O = cz
	goto z
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	A = a3
	goto H
}
func Fn9678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, d, bA, t, T, U, aj, V, ak, W, al, X, am, Y, bB int32
	var bC, an, bD, ao, bE, ap, u, aq, bF, ar, bG, as, v, at, bH, w int32
	var au, x, av, bI, y, aw, z, ax, bJ, A, ay, B, az, bK, aA, bL int32
	var aB, C, aC, bM, aD, bN, aE, D, aF, bO, aG, bP, aH, E, bQ, Z int32
	var bR, aa, F, aI, aJ, G, aK, ab, ac, ad, aL, ae, aM, bS, aN, bT int32
	var aO, aP, bU, aQ, bV, aR, aS, bW, H, aT, bX, I, aU, bY, J, aV int32
	var bZ, e, b0, aW, b1, aX, b2, K, o, b3, aY, aZ, b4, b5, b6, f int32
	var g, h, i, j, k, l, n, a0, L, af, ag, a1, b7, a2, a3, N int32
	var b8, b9, a4, a5, a6, a7, c, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, ca, p, cb, cc, cd, ce, cf, O, bi, bj, q, bk, bl, bm, bn int32
	var bo, bp, r, ah, P, bq, br, bs, bt, Q, cg, ch, ci, R, ai, S int32
	var bu, bv, bw, bx, by int32
	var s, cj, ck, cl, cm, cn int64
	_, _, _, _ = b3, b6, b8, ci
	bz = m.G0
	b = bz - 160
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	d = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	cj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == 0 {
		goto g
	}
	t = 0
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < t {
		R = t
		goto c
	}
	if T == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 10748
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	b3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	aY = o + 6360
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto v
	}
	aZ = 4
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, o+124823, b)
	a = m.M
	R = 0
c:
	ai = R
x:
	S = *(*int32)(unsafe.Add(a, uint32(b+112+ai)))
	if S == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
d:
	bw = ai + 4
	if bw != 40 {
		ai = bw
		goto x
	}
	bx = m.G1
	Fn9193(m, bx+10714, 1386, bx+967)
	a = m.M
	by = 0
y:
	m.G0 = b + 160
	return by
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 10748
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 30796
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Q+124823, b+32)
	a = m.M
	R = t
	goto c
a:
	a0 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[118])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[119])))
	if a1 < 1 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 168 {
		goto m
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[119]))) = a3
	N = *(*int32)(unsafe.Add(a, uint32(a2+981428+a3<<2)+uint32(_consts[120])))
	base.MemoryFill(m, N, int32(0), int32(168))
	b8 = m.Env.PyObject_Init(m, N, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	c = N
z:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ag
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a8 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8 + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = af
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a9 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a9 + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ba + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = h
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bb + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = j
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bd + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bf + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + 1
J:
	ca = m.G2
	p = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	O = Fn9518(m, cb, ca+5790, cc, c, cd, ce, cf)
	a = m.M
	if O == 0 {
		q = c
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		r = O
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj == 0 {
		bo = O
		bp = c
		goto n
	}
	r = O
b:
	ah = 0
K:
	P = *(*int32)(unsafe.Add(a, uint32(b+112+ah)))
	if P == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	bs = ah + 4
	if bs != 40 {
		ah = bs
		goto K
	}
	by = r
	goto y
g:
	aa = 0
	switch l2 + -2 {
	case 0:
		ab = aa
		ac = aa
		goto o
	case 1:
		aJ = aa
		goto p
	case 2:
		goto L
	default:
		goto s
	}
h:
	Y = 0
	bB = m.G1
	bC = Fn9492(m, l3, l1+l2<<2, b+64, Y, b+112, l2, T, bB+10748, Y)
	a = m.M
	if bC < Y {
		R = t
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an != 0 {
		u = an
		goto M
	}
	bD = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ao {
		goto N
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ao + 1
N:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	u = ap
M:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aq != 0 {
		v = aq
		goto O
	}
	bF = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ar {
		goto P
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ar + 1
P:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	v = as
O:
	at = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if at != 0 {
		x = at
		goto Q
	}
	bH = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[117])))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	x = w
Q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		z = av
		goto S
	}
	bI = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[117])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	z = y
S:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ax != 0 {
		B = ax
		goto U
	}
	bJ = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[117])))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ay + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	B = A
U:
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az != 0 {
		C = az
		goto W
	}
	bK = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aA {
		goto X
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aA + 1
X:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	C = aB
W:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aC != 0 {
		D = aC
		goto Y
	}
	bM = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aD {
		goto Z
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aD + 1
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	D = aE
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF != 0 {
		E = aF
		goto aa
	}
	bO = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aG {
		goto ab
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aG + 1
ab:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	E = aH
aa:
	if 1 < uint32(l2) {
		f = E
		g = u
		h = v
		i = x
		j = z
		k = B
		l = C
		n = D
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bQ == 0 {
		bt = l2
		goto l
	}
	Z = l2 + 1
	if Z == 2 {
		f = E
		g = u
		h = v
		i = x
		j = z
		k = B
		l = C
		n = D
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+112+Z<<2)))
	if bR == 0 {
		bt = Z
		goto l
	}
	f = E
	g = u
	h = v
	i = x
	j = z
	k = B
	l = C
	n = D
	goto a
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	goto h
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	goto i
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	goto j
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto k
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ab != 0 {
		aP = ab
		goto ai
	}
	bS = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aN {
		goto aj
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aN + 1
aj:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = aO
ai:
	if ac != 0 {
		aS = ac
		goto ak
	}
	bU = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aQ {
		goto al
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aQ + 1
al:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	aS = aR
ak:
	bW = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[117])))
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	bX = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[117])))
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	bY = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[117])))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	bZ = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if e < 1073741824 {
		goto ap
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
aq:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
q:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	f = K
	g = aP
	h = aS
	i = H
	j = I
	k = J
	l = K
	n = K
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	ab = G
	ac = aJ
	goto o
L:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	aJ = F
	goto p
at:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	if 1073741821 < e {
		goto q
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = e + 3
	goto q
ap:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	if e != 1073741823 {
		goto at
	}
	goto aq
t:
	aY = o + 7330
	goto u
v:
	aZ = 2
	goto w
n:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	r = bo
	goto b
e:
	bk = m.G1
	Fn9193(m, bk+10714, 1386, bk+967)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		r = 0
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	bn = 0
	if bm != 0 {
		r = bn
		goto b
	}
	bo = bn
	bp = q
	goto n
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+152))
	a4 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if a4 != 0 {
		c = a4
		goto z
	}
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		q = a5
		goto e
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	q = a7
	goto e
}
func Fn10500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bd, c, be, J, K, Z, bf, bg, l, w, bh, bi, bj, x, aa int32
	var f, bk, ab, bl, ac, bm, y, bn, bo, bp, ad, ae, bq, d, p, br int32
	var af, bs, ag, bt, bu, b, q, bv, ah, bw, bx, L, ai, by, aj, ak int32
	var bz, al, am, bA, r, N, an, O, ao, ap, aq, ar, s, as, P, Q int32
	var R, bB, bC, S, at, bD, bE, bF, bG, bH, au, bI, bJ, T, av, bK int32
	var z, U, A, bL, bM, V, aw, bN, B, ax, bO, bP, bQ, ay, bR, bS int32
	var bT, bU, i, bV, bW, bX, bY, bZ, C, az, aA, b0, b1, t, aB, D int32
	var j, b2, b3, b4, b5, b6, E, aC, aD, k, e, aE, aF, aG, aH, aI int32
	var b7, b8, F, b9, ca, u, aJ, aK, aL, n, cb, cc, cd, aM, aN, aO int32
	var G, W, ce, cf, cg, aP, aQ, ch, ci, h, aR, aS, aT, aU, aV, cj int32
	var ck, H, aW, X, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var g, a9, v, ba, bb, bc, I int32
	var cl int64
	var cm, cn, o float64
	_, _ = bj, bp
	Y = 0
	bd = m.G0
	c = bd - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	be = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cl
	if l3 == Y {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 75676
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 125401
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+124823, c)
	a = m.M
e:
	bc = m.G1
	Fn10270(m, bc+75566, 462, bc+1767)
	a = m.M
	I = 0
j:
	m.G0 = c + 80
	return I
o:
	p = 463
	if d == 0 {
		g = p
		goto b
	}
	br = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[127])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ag == 0 {
		goto C
	}
	bt = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, f, af)
	a = m.M
	b = bt
D:
	if b == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G35
	if q != bv {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = m.G35
	if ah != bw {
		goto F
	}
	cm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ge(cm, cn) == 0 {
		goto c
	}
	e = 1
a:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	if e == 0 {
		goto G
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aI
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b8
	F = 464
	b9 = m.G25
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	u = Fn10269(m, ca, c+68, -2147483647)
	a = m.M
	if u == aI {
		g = F
		goto b
	}
	aJ = 0
	Fn10303(m, u, aJ, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		g = F
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = F
b:
	a9 = m.G1
	Fn10270(m, a9+75566, g, a9+1767)
	a = m.M
	v = 0
r:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		I = v
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		I = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = v
	goto j
H:
	bq = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	d = bq
	goto o
I:
	if l == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
h:
	bk = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[129])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ac == 0 {
		goto H
	}
	bm = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	d = bm
	goto o
m:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		f = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
	f = x
	goto h
n:
	bf = m.G1
	bg = Fn10443(m, l3, l1+l2<<2, c+64, c+60, l2, J, bf+75676)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bg < 0 {
		goto I
	}
	if l2 != 0 {
		f = l
		goto h
	}
	if l != 0 {
		f = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 75676
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 125401
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, w+124823, c+32)
	a = m.M
	goto e
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	goto n
C:
	bu = m.Env.PyObject_GetAttr(m, f, af)
	a = m.M
	b = bu
	goto D
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if b == 0 {
		g = p
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		g = p
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	if a8 != 0 {
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = p
	goto b
d:
	if k < 0 {
		goto g
	}
	e = k
	goto a
t:
	j = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if j == 0 {
		goto g
	}
	b2 = m.G31
	if j == b2 {
		goto u
	}
	b3 = m.G30
	if j == b3 {
		goto u
	}
	b4 = m.G5
	if j != b4 {
		goto K
	}
u:
	b5 = m.G31
	E = base.B2i32(j == b5)
L:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		k = E
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		k = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = E
	goto d
i:
	e = int32(uint32(D^-1) >> 31)
	goto a
k:
	if t != 0 {
		goto M
	}
	e = 1
	goto a
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = b0 - b1
	goto k
f:
	i = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if i == 0 {
		goto g
	}
	bV = m.G31
	if i == bV {
		goto v
	}
	bW = m.G30
	if i == bW {
		goto v
	}
	bX = m.G5
	if i != bX {
		goto O
	}
v:
	bY = m.G31
	C = base.B2i32(i == bY)
P:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		k = C
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		k = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = C
	goto d
Q:
	bQ = m.G38
	if q != bQ {
		goto f
	}
	if d != b {
		goto R
	}
	e = 1
	goto a
S:
	bO = m.G38
	if av != bO {
		goto f
	}
	bP = Fn10501(m, d, b)
	a = m.M
	e = bP
	goto a
c:
	e = 0
	goto a
E:
	bz = m.G36
	if q != bz {
		goto T
	}
	al = 1
	if d == b {
		e = al
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = m.G36
	if am != bA {
		goto U
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != N {
		goto V
	}
	s = int32(uint32(r) >> 3)
W:
	if s == 0 {
		e = al
		goto a
	}
	if s == 1 {
		goto N
	}
	as = s<<2 + 8
	P = s
	Q = d + as
	R = b + as
X:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	S = bB - bC
	if uint32(P) < 2 {
		t = S
		goto k
	}
	at = -4
	if S == 0 {
		P = P + -1
		Q = Q + at
		R = R + at
		goto X
	}
	t = S
	goto k
F:
	bx = m.G36
	if ah != bx {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(L) {
		goto Y
	}
	ai = 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ge(o, base.F64_convert_i32_s(by*(ai-L&3))) == 0 {
		goto c
	}
	e = ai
	goto a
Y:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto Z
	}
	if base.F64_ge(o, float64(0)) == 0 {
		goto c
	}
	e = 1
	goto a
Z:
	aj = L & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto aa
	}
	ak = 1
	if uint32(ak) < uint32(aj) {
		e = ak
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto t
aa:
	if aj == 0 {
		goto c
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto t
	}
	e = 1
	goto a
T:
	bF = m.G17
	if q != bF {
		goto ab
	}
	if d != b {
		goto ac
	}
	e = 1
	goto a
U:
	bD = m.G35
	if am != bD {
		goto f
	}
	bE = Fn10485(m, d, b)
	a = m.M
	k = bE
	goto d
V:
	an = 3
	O = r & an
	ao = N & an
	if !(uint32(O) <= uint32(ao)) {
		D = -1
		goto i
	}
	if !(uint32(ao) <= uint32(O)) {
		D = 1
		goto i
	}
	ap = 3
	aq = int32(uint32(r) >> (uint(ap) % 32))
	ar = (aq - int32(uint32(N)>>(uint(ap)%32))) * (1 - O)
	if ar != 0 {
		D = ar
		goto i
	}
	s = aq
	goto W
ab:
	bJ = m.G37
	if q != bJ {
		goto Q
	}
	T = 1
	if d == b {
		e = T
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = m.G37
	if av != bK {
		goto S
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z < U {
		goto ad
	}
	A = U
ae:
	if A != 0 {
		goto af
	}
	if z == 0 {
		goto c
	}
	e = T
	goto a
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = m.G17
	if bG != bH {
		goto f
	}
	au = m.Env.PyUnicode_Compare(m, d, b)
	a = m.M
	if au != -1 {
		goto ag
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		goto g
	}
ag:
	e = int32(uint32(au^-1) >> 31)
	goto a
af:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	V = bL - bM
	if A < 2 {
		B = V
		goto w
	}
	if V != 0 {
		B = V
		goto w
	}
	aw = 16
	bN = m.Env.Memcmp(m, d+aw, b+aw, A)
	a = m.M
	B = bN
w:
	if B != 0 {
		goto ah
	}
	ax = z - U
ai:
	if -1 < ax {
		e = T
		goto a
	}
	goto c
ad:
	A = z
	goto ae
ah:
	ax = B
	goto ai
R:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = m.G38
	if ay == bR {
		bS = Fn10502(m, d, b)
		a = m.M
		e = bS
		goto a
	}
	bT = m.G37
	if ay != bT {
		goto f
	}
	bU = Fn10503(m, d, b)
	a = m.M
	e = bU
	goto a
O:
	bZ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	C = bZ
	goto P
M:
	if r&2 != 0 {
		goto aj
	}
	aB = t
ak:
	D = aB
	goto i
aj:
	aB = 0 - t
	goto ak
K:
	b6 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	E = b6
	goto L
G:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		cb = m.G1
		cc = m.G6
		cd = *(*int32)(unsafe.Add(a, uint32(cc)))
		m.Env.PyErr_SetString(m, cd, cb+55529)
		a = m.M
		g = 465
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	aN = c + 68
	aO = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[130])))
	W = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[131])))
	if W != ce {
		goto am
	}
	aP = 24
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(G+aP)))
	if aQ == 0 {
		goto x
	}
	ch = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, aN, -2147483646, 0)
	a = m.M
	h = ch
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	aT = 465
	if h == 0 {
		g = aT
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
ap:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aV
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	H = m.Env.PyObject_VectorcallMethod(m, ck, c+64, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto l
	}
	X = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		aY = X
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX
aq:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if H == 0 {
		g = aT
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		v = a2
		goto r
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	v = a4
	goto r
x:
	ci = m.Env.PyObject_VectorcallDict(m, G, aN, int32(-2147483646), int32(0))
	a = m.M
	h = ci
	goto ao
am:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if cf&8 == 0 {
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aP = cg
	goto an
}
func Fn11209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, s, bA, K, L, ah, N, ai, O, aj, P, ak, Q, al, R int32
	var am, bB, bC, an, bD, ao, bE, ap, j, aq, bF, ar, bG, as, k, at int32
	var bH, au, bI, av, l, bJ, S, bK, T, bL, e, t, aw, ax, u, ay int32
	var az, aA, v, aB, U, V, W, X, aC, Y, aD, Z, aE, bM, aF, bN int32
	var aG, aa, bO, aH, bP, aI, ab, bQ, aJ, bR, aK, n, bS, aL, aM, bT int32
	var bU, bV, f, g, h, aN, d, aO, bW, bX, bY, w, aP, aQ, aR, aS int32
	var aT, bZ, ac, b0, o, aU, aV, b1, b2, b3, aW, c, b4, b5, ad, ae int32
	var aX, aY, aZ, a0, p, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, q int32
	var x, ba, bb, y, bc, bd, z, be, bf, A, bg, bh, B, bi, bj, C int32
	var bk, bl, af, D, b6, b7, b8, E, bm, bn, F, bo, bp, G, bq, br int32
	var H, bs, bt, I, bu, bv, J, bw, bx, by, r int32
	var ag, b9, ca, cb int64
	_, _, _ = bS, bV, b8
	bz = m.G0
	b = bz - 128
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	s = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	b9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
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
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 8257
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	bS = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto I
	}
	aL = n + 6360
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 3 {
		goto K
	}
	aM = 6
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, n+124823, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	by = m.G1
	Fn11032(m, by+8152, 94, by+933)
	a = m.M
	r = 0
c:
	m.G0 = b + 128
	return r
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 8257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, D+124823, b+32)
	a = m.M
	goto d
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
M:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	w = m.Env.PyObject_VectorcallMethod(m, bY, b+96, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if w != 0 {
		goto N
	}
	a8 = 96
O:
	a9 = m.G1
	Fn11032(m, a9+8152, a8, a9+933)
	a = m.M
	q = 0
P:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		r = q
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		r = q
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = q
	goto c
q:
	e = 0
	switch l2 + -3 {
	case 0:
		U = e
		V = e
		W = e
		goto y
	case 1:
		az = e
		aA = e
		goto z
	case 2:
		ax = e
		goto A
	case 3:
		goto Q
	default:
		goto H
	}
r:
	bB = m.G1
	bC = Fn11199(m, l3, l1+l2<<2, b+96, b+64, l2, K, bB+8257)
	a = m.M
	if bC < 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		j = an
		goto R
	}
	bD = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ao {
		goto S
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ao + 1
S:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	j = ap
R:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq != 0 {
		k = aq
		goto T
	}
	bF = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ar {
		goto U
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ar + 1
U:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	k = as
T:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at != 0 {
		l = at
		goto V
	}
	bH = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < au {
		goto W
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = au + 1
W:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	l = av
V:
	if 2 < uint32(l2) {
		f = k
		g = j
		h = l
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bJ != 0 {
		goto X
	}
	af = l2
	goto j
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	goto v
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto w
X:
	S = l2 + 1
	if S == 3 {
		f = k
		g = j
		h = l
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bK == 0 {
		af = S
		goto j
	}
	T = l2 + 2
	if T == 3 {
		f = k
		g = j
		h = l
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if bL == 0 {
		af = T
		goto j
	}
	f = k
	g = j
	h = l
	goto a
y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	if V != 0 {
		aa = V
		goto ah
	}
	bM = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aF {
		goto ai
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF + 1
ai:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	aa = aG
ah:
	if U != 0 {
		ab = U
		goto aj
	}
	bO = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aH {
		goto ak
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aH + 1
ak:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	ab = aI
aj:
	if W != 0 {
		f = ab
		g = aa
		h = W
		goto a
	}
	bQ = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aJ {
		goto al
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aJ + 1
al:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	f = ab
	g = aa
	h = aK
	goto a
z:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = aA
	V = v
	W = az
	goto y
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	az = ax
	aA = u
	goto z
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	ax = t
	goto A
I:
	aL = n + 7330
	goto J
K:
	aM = 3
	goto L
N:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aT = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[138])))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[139])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ac, b0)
	a = m.M
	if o == 0 {
		goto ap
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		c = o
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aU + 1
	c = o
C:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G43
	if b4 == b5 {
		goto aq
	}
	p = c
	i = 0
	a1 = b + 96 | 4
	a2 = -2147483642
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	a3 = Fn11037(m, p, a1, a2)
	a = m.M
	if i == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if a3 != 0 {
		q = a3
		goto P
	}
E:
	a8 = 97
	goto O
ap:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto as
	}
	b1 = m.G11
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aV, b2)
	a = m.M
	if b3 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aW = Fn11053(m, ac)
	a = m.M
	if aW == 0 {
		goto E
	}
	c = aW
	goto C
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
at:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY + 1
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	p = ad
	i = ae
	a1 = b + 96
	a2 = 7
	goto ar
}
func Fn11295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, U, br, V, J, K, W, L, X, bs, bt, Y, w, Z, N int32
	var bu, x, bv, bw, bx, y, aa, ab, z, ac, O, P, ad, A, ae, d int32
	var by, af, c, bz, ag, bA, p, bB, ah, ai, aj, bC, bD, bE, B, ak int32
	var al, am, bF, q, an, ao, bG, ap, bH, C, bI, bJ, bK, aq, r, bL int32
	var bM, i, ar, as, bN, bO, Q, R, at, au, av, aw, h, j, ax, ay int32
	var bP, bQ, bR, o, az, D, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var bS, aK, bT, aL, bU, bV, e, aM, aN, aO, bW, bX, E, aP, S, aQ int32
	var aR, aS, aT, aU, bY, aV, bZ, aW, b0, b1, s, aX, aY, b2, b3, aZ int32
	var b4, a0, b5, b6, f, a1, a2, b7, b8, F, a3, T, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, u, bc, bd, be, k, n, l, bf, bg, bh, bi, G int32
	var bj, bk, g, bl, t, H, bm, bn, I, bo, bp, v int32
	var b9 int64
	_, _, _ = bx, bB, bE
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	b9 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto g
	}
	if J == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 113715
	bB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ah = p + 6360
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto I
	}
	ai = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto K
	}
	aj = p + 30796
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, p+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	am = m.G1
	Fn11032(m, am+113206, 877, am+933)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
q:
	if q != 0 {
		goto M
	}
	g = 878
a:
	bl = m.G1
	Fn11032(m, bl+113206, g, bl+933)
	a = m.M
	t = 0
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		v = t
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		v = t
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = t
	goto e
N:
	bF = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	q = bF
	goto q
f:
	by = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[142])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ag == 0 {
		goto N
	}
	bA = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	q = bA
	goto q
n:
	switch l2 + -1 {
	case 0:
		O = 0
		goto s
	case 1:
		goto O
	default:
		goto F
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
o:
	bs = m.G1
	bt = Fn11199(m, l3, l1+l2<<2, b+64, b+56, l2, J, bs+113715)
	a = m.M
	if bt < 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y != 0 {
		N = Y
		goto P
	}
	w = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	N = w
P:
	if l2 != 0 {
		d = N
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu != 0 {
		d = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 113715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 125401
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, x+124823, b+32)
	a = m.M
	goto g
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	goto o
E:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto p
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if O != 0 {
		d = O
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	d = A
	goto f
O:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	O = z
	goto s
G:
	ah = p + 7330
	goto H
I:
	ai = 1
	goto J
K:
	aj = p + 125401
	goto L
M:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bG = m.G5
	if q == bG {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
W:
	bH = m.G1
	C = m.Env.PyObject_Repr(m, c)
	a = m.M
	if C == 0 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[143])))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bK = m.G17
	if bJ == bK {
		r = C
		goto X
	}
	aq = Fn11237(m, C, bI)
	a = m.M
	if aq == 0 {
		goto u
	}
	r = aq
X:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[144])))
	i = m.Env.PyUnicode_Concat(m, bM, r)
	a = m.M
	if i != 0 {
		goto Y
	}
	k = r
	n = d
	l = 0
c:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if k == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	G = 879
	if l == 0 {
		g = G
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		g = G
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		g = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = G
	goto a
u:
	be = 0
	k = be
	n = d
	l = be
	goto c
Z:
	u = 0
	if h == u {
		k = u
		n = j
		l = i
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		k = u
		n = j
		l = i
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		k = u
		n = j
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = u
	n = j
	l = i
	goto c
b:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		t = a9
		goto r
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	t = bb
	goto r
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = m.G43
	if bN == bO {
		goto aa
	}
	h = 0
	j = d
	ax = b + 64 | 4
	ay = -2147483646
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bP = m.G72
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[145])))
	if o == 0 {
		goto Z
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
ac:
	D = m.Env.PyObject_Vectorcall(m, j, ax, ay, o)
	a = m.M
	if h == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if D != 0 {
		goto ad
	}
	g = 879
	goto a
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ae:
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
af:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	h = R
	j = Q
	ax = b + 64
	ay = 3
	goto ab
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	bS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[142])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aL == 0 {
		goto ag
	}
	bU = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	e = bU
ah:
	aM = 880
	if e == 0 {
		g = aM
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
ai:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	E = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto l
	}
	S = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		aR = S
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ
aj:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if E == 0 {
		g = aM
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	bY = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[147])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aW == 0 {
		goto ak
	}
	b0 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	s = b0
al:
	if s != 0 {
		goto am
	}
	g = 881
	goto a
ag:
	bV = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	e = bV
	goto ah
ak:
	b1 = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	s = b1
	goto al
am:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	b2 = m.G5
	if s == b2 {
		goto b
	}
	b3 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[147])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if a0 == 0 {
		goto an
	}
	b5 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	f = b5
ao:
	a1 = 882
	if f == 0 {
		g = a1
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	F = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto m
	}
	T = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		a5 = T
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4
aq:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if F == 0 {
		g = a1
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
an:
	b6 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	f = b6
	goto ao
}
func Fn11300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, bF, b, ag, ah, o, ai, R, S, aj, T, ak, U, al, am, an int32
	var bG, bH, ao, ap, V, W, bI, X, Y, u, v, bJ, bK, bL, bM, aq int32
	var Z, ar, aa, as, ab, at, H, bN, bO, bP, d, au, ac, ad, av, bQ int32
	var bR, g, aw, ax, bS, bT, bU, bV, ay, az, aA, aB, aC, aD, aE, bW int32
	var aF, bX, aG, bY, bZ, i, b0, aH, b1, aI, b2, b3, c, aJ, aK, p int32
	var aL, aM, aN, e, aO, aP, aQ, f, b4, aR, b5, aS, b6, b7, q, w int32
	var b8, b9, ca, aT, aU, cb, aV, ae, cc, cd, aW, ce, cf, cg, ch, aX int32
	var I, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, h, j, k, l, n, be, bf, B, C, D, E, bg, bh, r, s int32
	var t, bi, bj, bk, bl, x, bm, af, bn, y, z, bo, bp, A, J, bq int32
	var br, K, bs, bt, bu, bv, F, L, ci, cj, ck, N, bw, bx, O, by int32
	var bz, P, bA, bB, bC, bD, bE, G int32
	var cl, cm int64
	_, _ = bP, ck
	Q = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = 3
	if ag < l2 {
		goto G
	}
	ah = ag
H:
	o = m.Env.PyTuple_FromArray(m, l1+12, ah+-3)
	a = m.M
	if o == 0 {
		G = Q
		goto c
	}
	ai = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto q
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
I:
	am = 3
	if l2 < am {
		goto O
	}
	an = am
P:
	bG = m.G1
	bH = Fn11199(m, l3, l1+l2<<2, b+64, b+80, an, R, bG+42147)
	a = m.M
	if bH < 0 {
		goto q
	}
	if 2 < l2 {
		goto d
	}
	ao = 3
	ap = l2 & ao
	if ap == ao {
		Y = l2
		goto Q
	}
	V = b + 80 + l2<<2
	W = 0
R:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if bI == 0 {
		goto S
	}
	X = W + 1
	if ap^X != 3 {
		V = V + 4
		W = X
		goto R
	}
	Y = l2 + X
Q:
	if uint32(l2) < 3 {
		goto d
	}
	u = Y
	v = b + 80 + Y<<2
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if bJ == 0 {
		F = u
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bK != 0 {
		goto U
	}
	F = u + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 42147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30796
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, L+124823, b+32)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	bE = m.G1
	Fn11032(m, bE+41991, 928, bE+933)
	a = m.M
	G = Q
c:
	m.G0 = b + 96
	return G
G:
	ah = l2
	goto H
V:
	F = u + 2
	goto e
W:
	F = u + 3
	goto e
S:
	F = l2 + W
	goto e
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
X:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g = m.Env.PyObject_VectorcallMethod(m, bR, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if g != 0 {
		goto Y
	}
	x = 929
b:
	bm = m.G1
	Fn11032(m, bm+41991, x, bm+933)
	a = m.M
	af = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bn == af {
		A = af
		goto j
	}
	y = bn
	z = af
k:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		A = z
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		A = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	A = z
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= bu {
		G = A
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		G = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	G = A
	goto c
p:
	if l2 < 3 {
		goto Z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	goto d
O:
	an = l2
	goto P
U:
	bL = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bL == 0 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bM == 0 {
		goto W
	}
	aq = u + 4
	if aq != 3 {
		u = aq
		v = v + 16
		goto T
	}
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 42147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 30796
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, H+124823, b)
	a = m.M
	goto f
Y:
	bS = m.G31
	if g == bS {
		goto t
	}
	bT = m.G30
	if g == bT {
		goto t
	}
	bU = m.G5
	if g != bU {
		goto ad
	}
t:
	bV = m.G31
	aA = base.B2i32(g == bV)
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if aA != 0 {
		goto af
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE < 1073741824 {
		a8 = aE
		goto v
	}
	y = d
	z = aD
	goto k
g:
	if s == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		x = t
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		x = t
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		x = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	x = t
	goto b
o:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		r = B
		s = D
		t = E
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		r = B
		s = D
		t = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = B
	s = D
	t = E
	goto g
a:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if k == 0 {
		r = j
		s = l
		t = n
		goto g
	}
	B = j
	C = k
	D = l
	E = n
	goto o
x:
	bd = 0
	h = ba
	j = bb
	k = bd
	l = bd
	n = bc
	goto a
ad:
	ay = 0
	az = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ay <= az {
		aA = az
		goto ae
	}
	ba = g
	bb = ay
	bc = 929
	goto x
v:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	y = d
	z = a9
	goto k
af:
	bW = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[152])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aG == 0 {
		goto ag
	}
	bY = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	i = bY
ah:
	if i != 0 {
		goto ai
	}
	x = 931
	goto b
ag:
	bZ = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	i = bZ
	goto ah
ai:
	b0 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[153])))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aI == 0 {
		goto aj
	}
	b2 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	c = b2
ak:
	if c != 0 {
		goto al
	}
	ba = i
	bb = 0
	bc = 931
	goto x
aj:
	b3 = m.Env.PyObject_GetAttr(m, i, aH)
	a = m.M
	c = b3
	goto ak
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		aL = 0
		B = aL
		C = c
		D = aL
		E = 931
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ac
	e = m.Env.PyNumber_Add(m, p, o)
	a = m.M
	if e == 0 {
		aO = 0
		h = p
		j = aO
		k = c
		l = aO
		n = 931
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		B = 0
		C = c
		D = e
		E = 931
		goto o
	}
	b4 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[154])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aS == 0 {
		goto ao
	}
	b6 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	q = b6
ap:
	w = 931
	if q != 0 {
		goto aq
	}
	h = f
	j = 0
	k = c
	l = e
	n = w
	goto a
ao:
	b7 = m.Env.PyObject_GetAttr(m, d, aR)
	a = m.M
	q = b7
	goto ap
aq:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[155])))
	ca = m.Env.PyDict_SetItem(m, f, b9, q)
	a = m.M
	if ca < 0 {
		h = f
		j = q
		k = c
		l = e
		n = w
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cb)+64))
	if aV == 0 {
		goto ar
	}
	ae = 0
	cc = m.G1
	cd = m.Env.Py_EnterRecursiveCall(m, cc+19531)
	a = m.M
	if cd != 0 {
		h = f
		j = ae
		k = c
		l = e
		n = w
		goto a
	}
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, e, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aW != 0 {
		I = aW
		goto B
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce != 0 {
		h = f
		j = ae
		k = c
		l = e
		n = w
		goto a
	}
	cf = m.G1
	cg = m.G12
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+56327)
	a = m.M
	h = f
	j = ae
	k = c
	l = e
	n = w
	goto a
B:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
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
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741824 <= a7 {
		y = d
		z = a6
		goto k
	}
	a8 = a7
	goto v
ar:
	aX = m.Env.PyObject_Call(m, c, e, f)
	a = m.M
	if aX != 0 {
		I = aX
		goto B
	}
	h = f
	j = 0
	k = c
	l = e
	n = w
	goto a
}
func Fn11730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, E, bo, u, U, F, V, G, W, H, X, I, Y, J, bp int32
	var bq, K, Z, L, aa, N, ab, O, ac, v, br, bs, bt, P, bu, bv int32
	var ad, ae, Q, af, R, bw, ag, ah, S, l, n, bx, by, bz, bA, ai int32
	var aj, bB, ak, al, d, f, c, bC, am, bD, bE, an, T, bF, ao, bG int32
	var ap, bH, bI, aq, bJ, ar, bK, as, bL, bM, at, bN, au, bO, av, bP int32
	var bQ, g, bR, aw, bS, ax, bT, bU, ay, az, aA, bV, aB, bW, aC, bX int32
	var bY, h, bZ, aD, b0, aE, b1, b2, aF, aG, aH, b3, aI, b4, aJ, b5 int32
	var b6, i, b7, aK, b8, aL, b9, ca, aM, aN, aO, aP, aQ, cb, cc, j int32
	var aR, aS, cd, aT, ce, aU, cf, cg, aV, aW, aX, aY, aZ, a0, o, p int32
	var a1, a2, e, a3, a4, q, r, a5, a6, k, w, a7, a8, x, a9, ba int32
	var y, bb, bc, s, z, ch, ci, cj, A, bd, be, B, bf, bg, C, bh int32
	var bi, D, bj, bk, bl, t int32
	var bm, ck, cl int64
	_, _ = bt, cj
	bn = m.G0
	b = bn - 112
	m.G0 = b
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	E = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	ck = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	bl = m.G1
	Fn11585(m, bl+100975, 119, bl+1119)
	a = m.M
	t = 0
e:
	m.G0 = b + 112
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, z+124823, b+32)
	a = m.M
	goto c
B:
	s = n + 2
	goto b
C:
	s = n + 3
	goto b
f:
	bB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[159])))
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if am == 0 {
		goto D
	}
	bD = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, f)
	a = m.M
	an = bD
E:
	T = 0
	if T <= an {
		goto F
	}
	e = 120
a:
	a3 = m.G1
	Fn11585(m, a3+100975, e, a3+1119)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a4 == 0 {
		k = T
		goto j
	}
	q = a4
	r = T
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		k = r
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = r
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		t = k
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		t = k
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		t = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = k
	goto e
s:
	ad = 0
	ae = (ad - l2) & 3
	if ae == ad {
		S = l2
		goto G
	}
	Q = b + 96 + l2<<2
	af = ae
	R = l2
H:
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bw == 0 {
		s = R
		goto b
	}
	ag = R + 1
	ah = af + -1
	if ah != 0 {
		Q = Q + 4
		af = ah
		R = ag
		goto H
	}
	S = ag
G:
	if uint32(l2+-1) < 3 {
		goto f
	}
	l = b + 96 + S<<2
	n = S
I:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if bx == 0 {
		s = n
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if by != 0 {
		goto J
	}
	s = n + 1
	goto b
y:
	P = 0
	bu = m.G1
	bv = Fn11713(m, l3, U, b+64, P, b+96, l2, u, bu+104311, P)
	a = m.M
	if bv < P {
		goto c
	}
	goto s
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto f
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = 0
	bp = m.G1
	bq = Fn11713(m, l3, U, b+64, J, b+96, l2, u, bp+104311, J)
	a = m.M
	if bq < J {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto s
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bz == 0 {
		goto B
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bA == 0 {
		goto C
	}
	ai = 4
	aj = n + ai
	if aj != ai {
		l = l + 16
		n = aj
		goto I
	}
	goto f
D:
	bE = m.Env.PyObject_SetAttr(m, c, ak, f)
	a = m.M
	an = bE
	goto E
F:
	bF = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[160])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if ap == 0 {
		goto S
	}
	bH = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, d)
	a = m.M
	aq = bH
T:
	if 0 <= aq {
		goto U
	}
	e = 121
	goto a
S:
	bI = m.Env.PyObject_SetAttr(m, c, ao, d)
	a = m.M
	aq = bI
	goto T
U:
	bJ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[161])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bK)+76))
	if as == 0 {
		goto V
	}
	bL = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, al)
	a = m.M
	at = bL
W:
	if 0 <= at {
		goto X
	}
	e = 122
	goto a
V:
	bM = m.Env.PyObject_SetAttr(m, c, ar, al)
	a = m.M
	at = bM
	goto W
X:
	bN = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[162])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if av == 0 {
		goto Y
	}
	bP = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	g = bP
Z:
	if g != 0 {
		goto aa
	}
	e = 123
	goto a
Y:
	bQ = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	g = bQ
	goto Z
aa:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[162])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if ax == 0 {
		goto ab
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, g)
	a = m.M
	ay = bT
ac:
	if 0 <= ay {
		goto ad
	}
	o = 123
	p = g
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		e = o
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto a
ab:
	bU = m.Env.PyObject_SetAttr(m, c, aw, g)
	a = m.M
	ay = bU
	goto ac
ad:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bV = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[163])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aC == 0 {
		goto ae
	}
	bX = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	h = bX
af:
	if h != 0 {
		goto ag
	}
	e = 124
	goto a
ae:
	bY = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	h = bY
	goto af
ag:
	bZ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[163])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aE == 0 {
		goto ah
	}
	b1 = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, h)
	a = m.M
	aF = b1
ai:
	if 0 <= aF {
		goto aj
	}
	o = 124
	p = h
	goto m
ah:
	b2 = m.Env.PyObject_SetAttr(m, c, aD, h)
	a = m.M
	aF = b2
	goto ai
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b3 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[164])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aJ == 0 {
		goto ak
	}
	b5 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	i = b5
al:
	if i != 0 {
		goto am
	}
	e = 125
	goto a
ak:
	b6 = m.Env.PyObject_GetAttr(m, d, aI)
	a = m.M
	i = b6
	goto al
am:
	b7 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[164])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if aL == 0 {
		goto an
	}
	b9 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, i)
	a = m.M
	aM = b9
ao:
	if 0 <= aM {
		goto ap
	}
	o = 125
	p = i
	goto m
an:
	ca = m.Env.PyObject_SetAttr(m, c, aK, i)
	a = m.M
	aM = ca
	goto ao
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + 1
aq:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483647), aQ)
	a = m.M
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
	if j == 0 {
		e = 126
		goto a
	}
	cd = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[166])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ce)+76))
	if aU == 0 {
		goto ar
	}
	cf = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, j)
	a = m.M
	aV = cf
as:
	if 0 <= aV {
		goto at
	}
	o = 126
	p = j
	goto m
ar:
	cg = m.Env.PyObject_SetAttr(m, c, aT, j)
	a = m.M
	aV = cg
	goto as
at:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		q = c
		r = aY
		goto r
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	q = c
	r = a0
	goto r
}
func Fn12225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, ae, by, x, af, L, ag, N, ah, O, bz, bA, P, ai, Q int32
	var aj, y, bB, bC, bD, R, bE, bF, ak, S, T, al, bG, am, an, U int32
	var k, l, bH, bI, bJ, bK, ao, ap, aq, ar, bL, V, bM, q, as, at int32
	var bN, bO, bP, au, d, bQ, av, bR, aw, bS, bT, e, ax, ay, bU, bV int32
	var W, X, az, aA, aB, aC, r, n, aD, aE, aF, j, aG, aH, aI, aJ int32
	var bW, aK, z, bX, bY, bZ, aL, c, b0, aM, Y, A, b1, b2, b3, aN int32
	var f, Z, b4, b5, b6, aO, b7, b8, aP, aQ, aR, aS, aT, s, B, C int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, b9, ca, t, a2, a3, D, aa, a4 int32
	var a5, a6, cb, ab, cc, u, a7, a8, cd, ce, cf, a9, ba, g, cg, E int32
	var bb, bc, bd, be, bf, bg, h, bh, F, ac, bi, bj, bk, bl, ad, o int32
	var p, bm, bn, i, G, bo, bp, H, bq, br, v, I, ch, ci, cj, J int32
	var bs, bt, K, bu, bv, bw, w int32
	var ck int64
	_, _ = bD, cj
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ae = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	ck = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 58743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+124823, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bw = m.G1
	Fn11952(m, bw+58729, 1101, bw+1743)
	a = m.M
	w = 0
e:
	m.G0 = b + 112
	return w
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 58743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30796
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+124823, b+32)
	a = m.M
	goto c
H:
	v = k + 2
	goto b
I:
	v = k + 3
	goto b
f:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[169])))
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[170])))
	bM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bL, V, bM)
	a = m.M
	if q == 0 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		d = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	d = q
q:
	bQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[171])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aw == 0 {
		goto K
	}
	bS = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	e = bS
L:
	if e != 0 {
		goto M
	}
	F = d
	ac = 0
	bi = 1102
N:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bl = m.G1
	Fn11952(m, bl+58729, bi, bl+1743)
	a = m.M
	ad = 0
	if ac == ad {
		i = ad
		goto g
	}
	o = ad
	p = ac
i:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		i = o
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		i = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		w = i
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		w = i
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		w = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = i
	goto e
s:
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto O
	}
	S = l2
	T = b + 64 + l2<<2
	al = ak
P:
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if bG == 0 {
		v = S
		goto b
	}
	am = S + 1
	an = al + -1
	if an != 0 {
		S = am
		T = T + 4
		al = an
		goto P
	}
	U = am
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = U
	l = b + 64 + U<<2
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH == 0 {
		v = k
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bI != 0 {
		goto R
	}
	v = k + 1
	goto b
E:
	R = 0
	bE = m.G1
	bF = Fn12121(m, l3, af, b+80, R, b+64, l2, x, bE+58743, R)
	a = m.M
	if bF < R {
		goto c
	}
	goto s
o:
	if l2 != 2 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto f
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = 0
	bz = m.G1
	bA = Fn12121(m, l3, af, b+80, O, b+64, l2, x, bz+58743, O)
	a = m.M
	if bA < O {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	goto p
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bJ == 0 {
		goto H
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bK == 0 {
		goto I
	}
	ao = k + 4
	if ao != 2 {
		k = ao
		l = l + 16
		goto Q
	}
	goto f
k:
	o = 0
	p = j
	goto i
a:
	bh = m.G1
	Fn11952(m, bh+58729, h, bh+1743)
	a = m.M
	goto k
l:
	cg = m.Env.PyObject_DelItem(m, g, ar)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if cg < 0 {
		goto W
	}
	if 1073741823 < E {
		goto t
	}
	bb = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		o = bc
		p = j
		goto i
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	o = be
	p = j
	goto i
m:
	ba = m.G1
	Fn11952(m, ba+58729, 1102, ba+1743)
	a = m.M
	i = 0
	goto g
J:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto X
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, at, bO)
	a = m.M
	if bP == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	au = Fn11955(m, V)
	a = m.M
	if au == 0 {
		goto m
	}
	d = au
	goto q
K:
	bT = m.Env.PyObject_GetAttr(m, d, av)
	a = m.M
	e = bT
	goto L
M:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G43
	if bU == bV {
		goto Y
	}
	r = e
	n = 0
	aD = b + 84
	aE = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aF = 0
	j = Fn11940(m, r, aD, aE, aF)
	a = m.M
	if n == aF {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if j == 0 {
		goto m
	}
	if j == aq {
		goto aa
	}
	bW = m.G1
	aK = 1104
	z = m.Env.PyObject_Repr(m, aq)
	a = m.M
	if z == 0 {
		h = aK
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[172])))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bZ = m.G17
	if bY == bZ {
		c = z
		goto ab
	}
	aL = Fn12131(m, z, bX)
	a = m.M
	if aL == 0 {
		h = aK
		goto a
	}
	c = aL
ab:
	b0 = m.G1
	aM = 1105
	Y = 0
	A = m.Env.PyObject_Repr(m, j)
	a = m.M
	if A == Y {
		B = Y
		C = aM
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[172])))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = m.G17
	if b2 == b3 {
		f = A
		goto ac
	}
	aN = Fn12131(m, A, b1)
	a = m.M
	if aN == 0 {
		B = Y
		C = aM
		goto w
	}
	f = aN
ac:
	Z = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = 25
	aR = 31
	aS = 2
	aT = 7
	s = Fn12158(m, b+80, 5, b7+b8+47, aP<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aP)>>(uint(aS)%32))&aT|(aO<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aO)>>(uint(aS)%32))&aT))
	a = m.M
	if s != 0 {
		goto ad
	}
	B = f
	C = 1104
w:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if B != 0 {
		F = B
		ac = j
		bi = C
		goto N
	}
	aW = m.G1
	Fn11952(m, aW+58729, C, aW+1743)
	a = m.M
	goto k
Y:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
af:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	r = W
	n = X
	aD = b + 80
	aE = 2
	goto Z
aa:
	a6 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[169])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[170])))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ab, cc)
	a = m.M
	if u == 0 {
		goto ag
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		g = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a7 + 1
	g = u
	goto l
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	t = Fn11940(m, ca, b+76, -2147483647, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	D = 1104
	if t == 0 {
		h = D
		goto a
	}
	aa = 0
	Fn11986(m, t, aa, aa, aa)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		h = D
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = D
	goto a
ag:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto C
	}
	cd = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, a8, ce)
	a = m.M
	if cf != 0 {
		goto ah
	}
	h = 1106
	goto a
C:
	a9 = Fn11955(m, ab)
	a = m.M
	if a9 != 0 {
		g = a9
		goto l
	}
	h = 1106
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
W:
	if 1073741823 < E {
		goto D
	}
	bf = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bg = m.G1
	Fn11952(m, bg+58729, 1106, bg+1743)
	a = m.M
	goto k
}
func Fn13600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bp, b, Y, s, Z, G, aa, H, ab, I, ac, bq, ad, br, J int32
	var ae, K, af, L, ag, t, bs, bt, bu, bv, ah, bw, ai, aj, N, O int32
	var bx, P, Q, j, k, by, bz, bA, bB, ak, bC, al, am, an, e, bD int32
	var ao, bE, bF, ap, aq, bG, ar, bH, as, bI, bJ, at, au, bK, R, bL int32
	var o, av, aw, bM, bN, bO, ax, f, bP, ay, bQ, az, bR, bS, g, u int32
	var aA, bT, bU, S, T, aB, aC, aD, aE, l, p, aF, aG, aH, h, aI int32
	var aJ, aK, aL, v, bV, aM, bW, aN, bX, bY, aO, w, aP, i, bZ, b0 int32
	var b1, aQ, aR, aS, x, U, b2, b3, b4, aT, aU, b5, b6, d, aV, aW int32
	var aX, aY, aZ, b7, b8, y, a0, V, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, W, ba, c, bb, n, z, bc, bd, A, be, bf, B, bg, bh, q int32
	var C, b9, ca, cb, D, bi, bj, E, bk, bl, F, bm, bn, bo, r int32
	var cc, cd int64
	_, _ = bu, cb
	X = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == X {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, t+124823, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	bo = m.G1
	Fn13461(m, bo+101714, 108, bo+2597)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, C+124823, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
F:
	q = l2 + O
	goto b
f:
	bC = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[178])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if ao == 0 {
		goto G
	}
	bE = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, e, al, an)
	a = m.M
	ap = bE
H:
	aq = 0
	if aq <= ap {
		goto I
	}
	c = 109
a:
	bb = m.G1
	Fn13461(m, bb+101714, c, bb+2597)
	a = m.M
	n = aq
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		r = n
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		r = n
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		r = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = n
	goto e
q:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		Q = l2
		goto J
	}
	N = b + 80 + l2<<2
	O = 0
K:
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if bx == 0 {
		goto F
	}
	P = O + 1
	if aj^P != 3 {
		N = N + 4
		O = P
		goto K
	}
	Q = l2 + P
J:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + Q<<2
	k = Q
L:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if by == 0 {
		q = k
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bz != 0 {
		goto M
	}
	q = k + 1
	goto b
A:
	bv = m.G1
	ah = 0
	bw = Fn13583(m, l3, Z, b+64, b+80, l2, s, bv+104311, ah)
	a = m.M
	if bw < ah {
		goto c
	}
	goto q
m:
	if l2 != 3 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	bq = m.G1
	ad = 0
	br = Fn13583(m, l3, Z, b+64, b+80, l2, s, bq+104311, ad)
	a = m.M
	if br < ad {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto n
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto o
M:
	bA = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bA == 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bB == 0 {
		goto E
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto L
	}
	goto f
G:
	bF = m.Env.PyObject_SetAttr(m, e, al, an)
	a = m.M
	ap = bF
	goto H
I:
	bG = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[179])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bH)+76))
	if as == 0 {
		goto T
	}
	bI = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, e, ar, am)
	a = m.M
	at = bI
U:
	if 0 <= at {
		goto V
	}
	c = 110
	goto a
T:
	bJ = m.Env.PyObject_SetAttr(m, e, ar, am)
	a = m.M
	at = bJ
	goto U
V:
	au = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[180])))
	R = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[181])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bK, R, bL)
	a = m.M
	if o == 0 {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		f = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
	f = o
r:
	bP = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[182])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if az == 0 {
		goto X
	}
	bR = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, ay)
	a = m.M
	g = bR
Y:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto Z
	}
	if 1073741823 < u {
		goto s
	}
	aA = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bU = m.G43
	if bT == bU {
		goto aa
	}
	l = 0
	p = g
	aF = b + 68
	aG = -2147483648
ab:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	h = Fn13451(m, p, aF, aG)
	a = m.M
	if l == aH {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	v = 111
	if h == 0 {
		c = v
		goto a
	}
	bV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[183])))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aN == 0 {
		goto ac
	}
	bX = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, e, aM, h)
	a = m.M
	aO = bX
ad:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO < 0 {
		goto ae
	}
	if 1073741823 < w {
		goto u
	}
	aP = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto af
	}
	bZ = m.G1
	b0 = m.G6
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+55529)
	a = m.M
	c = 112
	goto a
W:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto v
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, aw, bN)
	a = m.M
	if bO != 0 {
		goto ag
	}
	c = 111
	goto a
v:
	ax = Fn13464(m, R)
	a = m.M
	if ax != 0 {
		f = ax
		goto r
	}
	c = 111
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
X:
	bS = m.Env.PyObject_GetAttr(m, f, ay)
	a = m.M
	g = bS
	goto Y
Z:
	W = 111
	if 1073741823 < u {
		c = W
		goto a
	}
	ba = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = W
	goto a
aa:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
ai:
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
	l = T
	p = S
	aF = b + 64
	aG = 1
	goto ab
ac:
	bY = m.Env.PyObject_SetAttr(m, e, aM, h)
	a = m.M
	aO = bY
	goto ad
ae:
	if 1073741823 < w {
		c = v
		goto a
	}
	a9 = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = v
	goto a
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aR = b + 68
	aS = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[184])))
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[185])))
	if U != b2 {
		goto ak
	}
	aT = 24
al:
	aU = *(*int32)(unsafe.Add(a, uint32(x+aT)))
	if aU == 0 {
		goto x
	}
	b5 = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, aR, -2147483646, 0)
	a = m.M
	d = b5
am:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aX = 112
	if d == 0 {
		c = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
an:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	y = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto l
	}
	V = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		a2 = V
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1
ao:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if y == 0 {
		c = aX
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		n = a6
		goto p
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	n = a8
	goto p
x:
	b6 = m.Env.PyObject_VectorcallDict(m, x, aR, int32(-2147483646), int32(0))
	a = m.M
	d = b6
	goto am
ak:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if b3&8 == 0 {
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aT = b4
	goto al
}
func Fn14537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bP, b, au, av, aa, ab, aw, ac, ax, ad, ay, ae, bQ, bR, az int32
	var E, aA, F, bS, af, bT, G, aB, ag, ah, aC, ai, aD, H, aE, w int32
	var bU, aF, aG, bV, bW, bX, d, aH, u, aI, c, aJ, aK, bY, bZ, v int32
	var aL, b0, aM, aN, b1, aO, b2, aP, b3, b4, k, aQ, aR, b5, b6, aS int32
	var aT, I, b7, aU, aV, e, aj, g, f, b8, b9, aW, ca, ak, aX, al int32
	var aY, am, aZ, an, a0, a1, cb, cc, cd, a2, a3, a4, a5, J, l, a6 int32
	var a7, a8, ce, cf, x, y, a9, ba, ao, ap, bb, bc, K, i, n, L int32
	var bd, h, be, bf, bg, bh, bi, bj, N, bk, cg, ch, bl, bm, aq, ar int32
	var as, bn, bo, bp, bq, O, z, A, B, C, br, bs, bt, bu, o, p int32
	var q, bv, ci, at, P, Q, R, bw, r, s, t, bx, by, bz, bA, j int32
	var S, bB, bC, T, bD, bE, U, bF, bG, bH, V, cj, ck, cl, W, bI int32
	var bJ, X, bK, bL, Y, bM, bN, bO, D int32
	var cm, cn int64
	_, _, _ = bU, bX, cl
	Z = 0
	bP = m.G0
	b = bP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	au = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == Z {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 7122
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30796
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	aF = w + 6360
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 2 {
		goto J
	}
	aG = 3
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, w+124823, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	bO = m.G1
	Fn14474(m, bO+7117, 171, bO+760)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 7122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 30796
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, V+124823, b+32)
	a = m.M
	goto g
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aI = 0
	c = m.Env.PyList_New(m, aI)
	a = m.M
	if c != 0 {
		goto L
	}
	aJ = m.G1
	Fn14474(m, aJ+7117, 172, aJ+760)
	a = m.M
	j = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		D = j
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bF {
		D = j
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bG
	if bG != 0 {
		D = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	D = j
	goto d
r:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto w
	case 1:
		goto M
	default:
		goto G
	}
s:
	ae = 0
	bQ = m.G1
	bR = Fn14522(m, l3, l1+l2<<2, b+64, ae, b+80, l2, aa, bQ+7122, ae)
	a = m.M
	if bR < ae {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if az != 0 {
		F = az
		goto N
	}
	E = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	F = E
N:
	if 1 < uint32(l2) {
		d = F
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bS == 0 {
		bH = l2
		goto v
	}
	af = l2 + 1
	if af == 2 {
		d = F
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+80+af<<2)))
	if bT == 0 {
		bH = af
		goto v
	}
	d = F
	goto b
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	goto s
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto t
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	goto u
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	if ag != 0 {
		d = ag
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aE + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	d = H
	goto b
M:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	ag = G
	goto w
H:
	aF = w + 7330
	goto I
J:
	aG = 2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[189])))
	v = Fn14476(m, bZ, b+68, -2147483647, aK)
	a = m.M
	if v != 0 {
		goto W
	}
	o = 0
	p = aI
	q = 173
a:
	bv = m.G1
	Fn14474(m, bv+7117, q, bv+760)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	at = ci
	P = 0
	Q = o
	R = p
X:
	if 1073741823 < at {
		r = P
		s = Q
		t = R
		goto l
	}
	bw = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		r = P
		s = Q
		t = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = P
	s = Q
	t = R
l:
	if t == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if s == 0 {
		j = r
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		j = r
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		j = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	goto e
W:
	aL = 0
	b0 = m.Env.PyObject_SetItem(m, aH, v, c)
	a = m.M
	if aL <= b0 {
		goto Y
	}
	bn = v
	bo = aL
	bp = 173
Z:
	bq = 0
	O = bn
	z = bq
	A = bq
	B = bo
	C = bp
aa:
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	if z == 0 {
		o = A
		p = B
		q = C
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		o = A
		p = B
		q = C
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		o = A
		p = B
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = A
	p = B
	q = C
	goto a
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b1 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[190])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aP == 0 {
		goto ab
	}
	b3 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	k = b3
ac:
	aQ = 0
	if k != 0 {
		goto ad
	}
	o = aQ
	p = 0
	q = 174
	goto a
ab:
	b4 = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	k = b4
	goto ac
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b5 = m.G20
	if aR == b5 {
		goto ae
	}
	b6 = m.G21
	if aR != b6 {
		goto af
	}
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		aT = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS + 1
	aT = 0
ag:
	aV = 0
	e = u
	aj = aT
ah:
	g = aV
	f = 0
n:
	if aj != 0 {
		goto ai
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 != b9 {
		goto aj
	}
	if aW <= g {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(ca+g<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aX < 1073741824 {
		am = ak
		aZ = aX
		goto z
	}
	an = ak
A:
	J = g + 1
	l = an
ak:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
al:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G43
	if ce == cf {
		goto am
	}
	K = -2147483646
	i = 0
	n = d
	L = b + 68
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bd = 0
	h = Fn14476(m, n, L, K, bd)
	a = m.M
	if i == bd {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	bi = 176
	if h != 0 {
		goto an
	}
	aq = 0
	ar = l
	as = bi
C:
	O = e
	z = aq
	A = ar
	B = k
	C = as
	goto aa
ao:
	bn = I
	bo = k
	bp = 175
	goto Z
af:
	I = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if I == 0 {
		o = aQ
		p = k
		q = 175
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	if aU == 0 {
		goto ao
	}
	aV = -1
	e = I
	aj = aU
	goto ah
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 <= 1073741823 {
		goto ap
	}
	r = c
	s = f
	t = k
	goto l
ai:
	a0 = m.T0[aj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if a0 != 0 {
		J = g
		l = a0
		goto ak
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto f
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn14538(m, a1, cc)
	a = m.M
	if cd != 0 {
		goto aq
	}
	aq = 0
	ar = f
	as = 175
	goto C
z:
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
	an = am
	goto A
aj:
	if aW <= g {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+16+g<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aY {
		an = al
		goto A
	}
	am = al
	aZ = aY
	goto z
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ap:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	at = a5
	P = c
	Q = f
	R = k
	goto X
am:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a9 + 1
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ba + 1
as:
	ao = 3
	ap = b + 64
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		K = ao
		i = y
		n = x
		L = ap
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		K = ao
		i = y
		n = x
		L = ap
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = ao
	i = y
	n = x
	L = ap
	goto p
an:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj <= N {
		goto E
	}
	if N <= bj>>1 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cg+N<<2))) = h
au:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		g = J
		f = l
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		g = J
		f = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = J
	f = l
	goto n
E:
	ch = m.Env.PyList_Append(m, c, h)
	a = m.M
	if ch != -1 {
		goto au
	}
	aq = h
	ar = l
	as = bi
	goto C
}
