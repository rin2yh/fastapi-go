//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p95"
	"unsafe"
)

func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 658
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 98896
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, P+98279, b)
	a = m.M
b:
	ak = m.G1
	Fn393(m, ak+639, 4089, ak+1936)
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
	Fn393(m, bp+639, q, bp+1936)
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
	bv = Fn529(m, l3, l1+l2<<2, b+64, V, b+60, l2, T, bu+658, V)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 98896
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, N+98279, b+32)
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
	aj = Fn415(m, W)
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
	k = Fn404(m, I, aI, aJ)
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
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn393(m, bm+10123, 4478, bm+1936)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 10142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98279, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 4494
	y = c
g:
	a7 = m.G1
	Fn393(m, a7+10123, x, a7+1936)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn529(m, l3, af, b+64, T, b+80, l2, B, bt+10142, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn529(m, l3, af, b+64, P, b+80, l2, B, bo+10142, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 4494
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn393(m, a1+10123, 4494, a1+1936)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn415(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 4495
	l = d
	goto b
Q:
	ab = 4494
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[17])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 4495
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn404(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn406(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn393(m, aX+10123, 4497, aX+1936)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 69860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn393(m, bm+69841, 4501, bm+1936)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 69860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98279, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 4515
	y = c
g:
	a7 = m.G1
	Fn393(m, a7+69841, x, a7+1936)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn529(m, l3, af, b+64, T, b+80, l2, B, bt+69860, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn529(m, l3, af, b+64, P, b+80, l2, B, bo+69860, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 4515
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn393(m, a1+69841, 4515, a1+1936)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn415(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 4516
	l = d
	goto b
Q:
	ab = 4515
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[20])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 4516
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn404(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn406(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn393(m, aX+69841, 4518, aX+1936)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 2531
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn393(m, bm+2512, 5026, bm+1936)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 2531
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98279, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 5051
	y = c
g:
	a7 = m.G1
	Fn393(m, a7+2512, x, a7+1936)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn529(m, l3, af, b+64, T, b+80, l2, B, bt+2531, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn529(m, l3, af, b+64, P, b+80, l2, B, bo+2531, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 5051
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn393(m, a1+2512, 5051, a1+1936)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn415(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 5052
	l = d
	goto b
Q:
	ab = 5051
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[21])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 5052
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn404(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn406(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn393(m, aX+2512, 5054, aX+1936)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 35182
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn393(m, bm+35163, 5370, bm+1936)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 35182
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98279, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 5401
	y = c
g:
	a7 = m.G1
	Fn393(m, a7+35163, x, a7+1936)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn529(m, l3, af, b+64, T, b+80, l2, B, bt+35182, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn529(m, l3, af, b+64, P, b+80, l2, B, bo+35182, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 5401
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn393(m, a1+35163, 5401, a1+1936)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn415(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 5402
	l = d
	goto b
Q:
	ab = 5401
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[22])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 5402
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn404(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn406(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn393(m, aX+35163, 5404, aX+1936)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 15710
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn393(m, bm+15691, 5576, bm+1936)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 15710
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98279, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 5592
	y = c
g:
	a7 = m.G1
	Fn393(m, a7+15691, x, a7+1936)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn529(m, l3, af, b+64, T, b+80, l2, B, bt+15710, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn529(m, l3, af, b+64, P, b+80, l2, B, bo+15710, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 5592
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn393(m, a1+15691, 5592, a1+1936)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn415(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 5593
	l = d
	goto b
Q:
	ab = 5592
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[23])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 5593
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn404(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn406(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn393(m, aX+15691, 5595, aX+1936)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, W, bl, w, X, H, Y, I, Z, J, bm, bn, K, aa, L int32
	var ab, x, bo, bp, bq, N, br, bs, ac, O, P, ad, bt, ae, af, Q int32
	var p, q, bu, bv, bw, bx, ag, ah, by, d, bz, R, bA, t, ai, aj int32
	var bB, bC, bD, ak, f, bE, al, bF, am, bG, bH, g, S, bI, an, bJ int32
	var ao, bK, bL, j, bM, ap, bN, aq, bO, bP, k, bQ, bR, T, U, ar int32
	var as, at, au, av, r, h, aw, bS, l, ax, e, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, bT, aK, bU, aL, bV, bW, c, bX, bY int32
	var aM, y, aN, bZ, b0, b1, aO, z, aP, aQ, b2, aR, aS, aT, b3, aU int32
	var aV, A, s, n, o, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, B, V, ba, i, C, bb, bc, D, bd, be, u, E, b4 int32
	var b5, b6, F, bf, bg, G, bh, bi, bj, v int32
	var b7 int64
	_, _ = bq, b6
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	b7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto r
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto s
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 89660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24710
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, x+98279, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bj = m.G1
	Fn1375(m, bj+89586, 698, bj+2201)
	a = m.M
	v = 0
f:
	m.G0 = b + 96
	return v
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 89660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24710
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, E+98279, b+32)
	a = m.M
	goto d
J:
	u = p + 2
	goto a
K:
	u = p + 3
	goto a
g:
	ah = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[26])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[27])))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bz, R, bA)
	a = m.M
	if t == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		f = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	f = t
t:
	bE = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[28])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if am == 0 {
		goto M
	}
	bG = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	g = bG
N:
	S = 0
	if g != 0 {
		goto O
	}
	A = 701
	s = f
	n = 0
	o = S
j:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if g == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	a4 = m.G1
	Fn1375(m, a4+89586, A, a4+2201)
	a = m.M
	i = 0
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = i
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		v = i
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		v = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = i
	goto f
v:
	ac = (2 - l2) & 3
	if ac == 0 {
		Q = l2
		goto P
	}
	O = l2
	P = b + 56 + l2<<2
	ad = ac
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if bt == 0 {
		u = O
		goto a
	}
	ae = O + 1
	af = ad + -1
	if af != 0 {
		O = ae
		P = P + 4
		ad = af
		goto Q
	}
	Q = ae
P:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = Q
	q = b + 56 + Q<<2
R:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if bu == 0 {
		u = p
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bv != 0 {
		goto S
	}
	u = p + 1
	goto a
G:
	N = 0
	br = m.G1
	bs = Fn1500(m, l3, X, b+64, N, b+56, l2, w, br+89660, N)
	a = m.M
	if bs < N {
		goto d
	}
	goto v
r:
	if l2 != 2 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto g
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = 0
	bm = m.G1
	bn = Fn1500(m, l3, X, b+64, J, b+56, l2, w, bm+89660, J)
	a = m.M
	if bn < J {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
H:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto s
S:
	bw = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bw == 0 {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bx == 0 {
		goto K
	}
	ag = p + 4
	if ag != 2 {
		p = ag
		q = q + 16
		goto R
	}
	goto g
w:
	if 1073741823 < V {
		i = B
		goto b
	}
	ba = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		i = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = B
	goto b
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a8 <= 1073741823 {
		goto X
	}
	i = e
	goto b
o:
	a5 = m.G1
	Fn1375(m, a5+89586, 699, a5+2201)
	a = m.M
	i = 0
	goto b
L:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Y
	}
	bB = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aj, bC)
	a = m.M
	if bD == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ak = Fn1378(m, R)
	a = m.M
	if ak == 0 {
		goto o
	}
	f = ak
	goto t
M:
	bH = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	g = bH
	goto N
O:
	bI = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[29])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ao == 0 {
		goto Z
	}
	bK = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	j = bK
aa:
	if j != 0 {
		goto ab
	}
	A = 702
	s = f
	n = 0
	o = S
	goto j
Z:
	bL = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	j = bL
	goto aa
ab:
	bM = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[30])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aq == 0 {
		goto ac
	}
	bO = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	k = bO
ad:
	if k != 0 {
		goto ae
	}
	A = 703
	s = f
	n = j
	o = S
	goto j
ac:
	bP = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	k = bP
	goto ad
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G43
	if bQ == bR {
		goto af
	}
	av = b + 64 | 4
	r = f
	h = 0
	aw = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bS = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[31])))
	if l == 0 {
		goto ah
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
ai:
	e = m.Env.PyObject_Vectorcall(m, r, av, aw, l)
	a = m.M
	if h == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if e == 0 {
		goto o
	}
	bT = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[32])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aL == 0 {
		goto aj
	}
	bV = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	c = bV
ak:
	if c == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G20
	if bX != bY {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM <= y {
		goto D
	}
	if y <= aM>>1 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bZ+y<<2))) = e
	goto c
af:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
an:
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
ao:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto E
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	av = b + 64
	r = T
	h = U
	aw = 2
	goto ag
ah:
	if h == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	A = 699
	s = r
	n = j
	o = k
	goto j
aj:
	bW = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	c = bW
	goto ak
h:
	aT = m.G1
	Fn1375(m, aT+89586, 706, aT+2201)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	B = 0
	V = b3
	goto w
F:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
D:
	b2 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= b2 {
		goto c
	}
	goto F
al:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = 0
	z = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483646), aO)
	a = m.M
	if z == aO {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
X:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	B = e
	V = a9
	goto w
}
func Fn2331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cK = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 98896
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, E+98279, b)
	a = m.M
b:
	bg = m.G1
	Fn1958(m, bg+84879, 455, bg+1003)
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
	Fn1910(m, q)
	a = m.M
	Fn1910(m, p)
	a = m.M
	Fn1910(m, n)
	a = m.M
	Fn1910(m, o)
	a = m.M
	Fn1910(m, r)
	a = m.M
	bd = m.G1
	Fn1958(m, bd+84879, s, bd+1003)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[35])))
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
	bk = Fn2256(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, bj+85637, Y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 98896
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+98279, b+32)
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
	as = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[36])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[38])))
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
	f = Fn1968(m, u, b+64|4, -2147483648, ab)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[37])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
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
	a3 = Fn2311(m, b+64, 9, cG+cH+cI+cJ+26, a0<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(a0)>>(uint(S)%32))&T|(aZ<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(aZ)>>(uint(S)%32))&T)|(a1<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(a1)>>(uint(S)%32))&T)|(a2<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(a2)>>(uint(S)%32))&T))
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
	aS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[44])))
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
	j = Fn1968(m, w, b+64|4, -2147483648, 0)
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
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[45])))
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
	h = Fn1968(m, v, b+64|4, -2147483648, K)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[37])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[37])))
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
func Fn2368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bk, b, bl, D, E, N, F, bm, bn, k, t, bo, bp, bq, u int32
	var O, c, br, P, bs, Q, bt, bu, v, bv, bw, bx, R, S, by, bz int32
	var T, U, bA, V, bB, W, bC, bD, bE, bF, X, Y, bG, G, bH, p int32
	var Z, aa, bI, bJ, bK, ab, h, bL, ac, bM, ad, bN, bO, i, w, ae int32
	var bP, bQ, H, I, af, ag, ah, ai, l, q, aj, ak, bR, al, x, am int32
	var an, ao, ap, aq, ar, as, bS, bT, bU, y, at, au, av, aw, bV, ax int32
	var bW, ay, bX, bY, n, az, aA, bZ, aB, b0, J, b1, r, aC, aD, b2 int32
	var b3, b4, aE, aF, aG, j, b5, aH, b6, aI, b7, b8, e, aJ, aK, b9 int32
	var aL, ca, aM, cb, cc, f, cd, ce, aN, aO, aP, cf, z, K, aQ, g int32
	var cg, aR, ch, ci, aS, cj, ck, cl, cm, aT, aU, A, aV, aW, aX, aY int32
	var aZ, a0, cn, a1, co, a2, cp, cq, cr, cs, a3, a4, a5, a6, B, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, d, bg, o, C, bh, bi, bj, s int32
	var ct int64
	_, _ = bq, bx
	L = 0
	bk = m.G0
	b = bk - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	bl = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	if l3 == L {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 36714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, v+98279, b)
	a = m.M
b:
	bj = m.G1
	Fn1958(m, bj+36680, 661, bj+1003)
	a = m.M
	s = 0
d:
	m.G0 = b + 64
	return s
l:
	U = 0
	if U <= T {
		goto J
	}
	d = 668
a:
	bg = m.G1
	Fn1958(m, bg+36680, d, bg+1003)
	a = m.M
	o = U
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		s = o
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		s = o
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		s = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = o
	goto d
K:
	by = m.G30
	bz = m.Env.PyObject_SetAttr(m, c, P, by)
	a = m.M
	T = bz
	goto l
L:
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
f:
	br = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[46])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if Q == 0 {
		goto K
	}
	bt = m.G30
	bu = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, bt)
	a = m.M
	T = bu
	goto l
j:
	if l2 != 1 {
		goto I
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto f
k:
	F = 0
	bm = m.G1
	bn = Fn2256(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, bm+36714, F)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn < F {
		goto L
	}
	if l2 != 0 {
		c = k
		goto f
	}
	if k != 0 {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 36714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, t+98279, b+32)
	a = m.M
	goto b
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto k
J:
	bA = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if W == 0 {
		goto O
	}
	bC = m.G5
	bD = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, bC)
	a = m.M
	X = bD
P:
	if 0 <= X {
		goto Q
	}
	d = 669
	goto a
O:
	bE = m.G5
	bF = m.Env.PyObject_SetAttr(m, c, V, bE)
	a = m.M
	X = bF
	goto P
Q:
	Y = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[48])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bG, G, bH)
	a = m.M
	if p == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		h = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	h = p
n:
	bL = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[50])))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ad == 0 {
		goto S
	}
	bN = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, h, ac)
	a = m.M
	i = bN
T:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto U
	}
	if 1073741823 < w {
		goto o
	}
	ae = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = m.G43
	if bP == bQ {
		goto V
	}
	l = 0
	q = i
	aj = b + 60
	ak = -2147483647
W:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	al = 0
	x = Fn1968(m, q, aj, ak, al)
	a = m.M
	if l == al {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if x != 0 {
		goto X
	}
	d = 670
	goto a
R:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto q
	}
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, aa, bJ)
	a = m.M
	if bK != 0 {
		goto Y
	}
	d = 670
	goto a
q:
	ab = Fn1978(m, G)
	a = m.M
	if ab != 0 {
		h = ab
		goto n
	}
	d = 670
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
S:
	bO = m.Env.PyObject_GetAttr(m, h, ac)
	a = m.M
	i = bO
	goto T
r:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	d = bf
	goto a
c:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb <= 1073741823 {
		goto Z
	}
	d = 674
	goto a
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if e != 0 {
		goto c
	}
	d = 674
	goto a
u:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		o = a4
		goto m
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	o = a6
	goto m
h:
	b5 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[54])))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aI == 0 {
		goto aa
	}
	b7 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	e = b7
ab:
	if e == 0 {
		B = j
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	b9 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[52])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aM == 0 {
		goto ac
	}
	cb = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	f = cb
ad:
	if f == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = m.G21
	if cd != ce {
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN <= 1073741823 {
		goto af
	}
	g = f
i:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if aR == 0 {
		goto ag
	}
	ch = m.G1
	ci = m.Env.Py_EnterRecursiveCall(m, ch+15237)
	a = m.M
	if ci != 0 {
		goto e
	}
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, e, g, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aS != 0 {
		A = aS
		goto w
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj != 0 {
		goto e
	}
	ck = m.G1
	cl = m.G12
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+46857)
	a = m.M
	goto e
U:
	if w <= 1073741823 {
		goto ah
	}
	d = 670
	goto a
V:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	l = I
	q = H
	aj = b + 56
	ak = 2
	goto W
X:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto y
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
ak:
	bS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bU, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if y == 0 {
		d = 671
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	bV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[52])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ay == 0 {
		goto al
	}
	bX = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	n = bX
am:
	if n != 0 {
		goto an
	}
	d = 673
	goto a
al:
	bY = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	n = bY
	goto am
an:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	bZ = m.G5
	if n == bZ {
		goto u
	}
	aB = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[48])))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[53])))
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b0, J, b1)
	a = m.M
	if r == 0 {
		goto ao
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		j = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
	j = r
	goto h
ao:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto C
	}
	b2 = m.G11
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aD, b3)
	a = m.M
	if b4 != 0 {
		goto ap
	}
	d = 674
	goto a
C:
	aE = Fn1978(m, J)
	a = m.M
	if aE != 0 {
		j = aE
		goto h
	}
	d = 674
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ah:
	aF = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	aG = 670
	if aF == 0 {
		be = h
		bf = aG
		goto r
	}
	d = aG
	goto a
aa:
	b8 = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	e = b8
	goto ab
ac:
	cc = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cc
	goto ad
D:
	if 1073741823 < K {
		g = z
		goto i
	}
	aQ = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		g = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = z
	goto i
ae:
	aP = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if aP == 0 {
		B = f
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	z = aP
	K = cf
	goto D
af:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	z = f
	K = aO
	goto D
w:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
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
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	cn = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[52])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if a2 == 0 {
		goto aq
	}
	cp = m.G5
	cq = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, cp)
	a = m.M
	a3 = cq
ar:
	if 0 <= a3 {
		goto u
	}
	d = 675
	goto a
ag:
	aT = 0
	aU = m.Env.PyObject_Call(m, e, g, aT)
	a = m.M
	if aU == aT {
		goto e
	}
	A = aU
	goto w
aq:
	cr = m.G5
	cs = m.Env.PyObject_SetAttr(m, c, a1, cr)
	a = m.M
	a3 = cs
	goto ar
Z:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	bd = 674
	if bc != 0 {
		d = bd
		goto a
	}
	be = e
	bf = bd
	goto r
}
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	cj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 10033
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	b3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	aY = o + 5792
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
	b6 = m.Env.PyErr_Format(m, b5, o+98279, b)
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
	Fn1958(m, bx+9999, 1386, bx+1003)
	a = m.M
	by = 0
y:
	m.G0 = b + 160
	return by
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 10033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24710
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Q+98279, b+32)
	a = m.M
	R = t
	goto c
a:
	a0 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[62])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[63])))
	if a1 < 1 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 168 {
		goto m
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[63]))) = a3
	N = *(*int32)(unsafe.Add(a, uint32(a2+787972+a3<<2)+uint32(_consts[64])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	O = Fn2282(m, cb, ca+1081, cc, c, cd, ce, cf)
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
	bC = Fn2256(m, l3, l1+l2<<2, b+64, Y, b+112, l2, T, bB+10033, Y)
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
	w = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[61])))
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
	y = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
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
	A = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[61])))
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
	H = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[61])))
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	bX = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[61])))
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	bY = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[61])))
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
	aY = o + 6863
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
	Fn1958(m, bk+9999, 1386, bk+1003)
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
func Fn3260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bC, b, bD, L, N, aa, bE, bF, n, B, bG, bH, bI, C, ab int32
	var e, bJ, ac, bK, ad, bL, D, bM, bN, bO, ae, af, bP, i, bQ, bR int32
	var bS, bT, ag, ah, ai, aj, ak, al, am, an, bU, ao, bV, ap, bW, bX int32
	var g, aq, bY, bZ, ar, as, at, au, O, E, b0, av, b1, F, P, G int32
	var H, aw, I, d, u, o, p, b2, b3, ax, b4, Q, ay, R, az, S int32
	var aA, T, aB, aC, b5, b6, b7, aD, aE, aF, aG, aH, aI, aJ, c, aK int32
	var aL, aM, aN, b8, b9, j, aO, aP, aQ, ca, cb, cc, cd, aR, aS, aT int32
	var aU, ce, aV, cf, aW, cg, ch, f, aX, ci, cj, aY, U, ck, aZ, a0 int32
	var cl, cm, cn, co, cp, cq, cr, cs, a1, a2, ct, h, a3, a4, cu, a5 int32
	var cv, a6, cw, cx, a7, a8, a9, ba, cy, cz, cA, bb, J, bc, bd, be int32
	var bf, cB, bg, cC, bh, cD, bi, cE, cF, bj, bk, bl, bm, v, w, r int32
	var x, bn, bo, y, z, q, l, bp, bq, br, bs, bt, V, W, bu, X int32
	var Y, s, t, bv, bw, k, K, bx, by, bz, A int32
	var cG, cH, cI, bA, bB int64
	var cJ float64
	_, _ = bI, bO
	Z = 0
	bC = m.G0
	b = bC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	bD = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	if l3 == Z {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 5244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, D+98279, b)
	a = m.M
a:
	bz = m.G1
	Fn3033(m, bz+5220, 437, bz+1449)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
o:
	if i != 0 {
		goto J
	}
	bt = 439
K:
	V = bt
	W = 0
p:
	bu = m.G1
	Fn3033(m, bu+5220, V, bu+1449)
	a = m.M
	X = W
	Y = 0
L:
	if X == 0 {
		k = Y
		goto b
	}
	s = X
	t = Y
h:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		k = t
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = t
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		A = k
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		A = k
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = k
	goto e
M:
	bP = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	i = bP
	goto o
N:
	if n == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	bJ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[71])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ad == 0 {
		goto M
	}
	bL = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	i = bL
	goto o
m:
	if l2 != 1 {
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	e = C
	goto i
n:
	bE = m.G1
	bF = Fn3205(m, l3, l1+l2<<2, b+56, b+52, l2, L, bE+5244)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bF < 0 {
		goto N
	}
	if l2 != 0 {
		e = n
		goto i
	}
	if n != 0 {
		e = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 5244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+98279, b+32)
	a = m.M
	goto a
H:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto n
J:
	bQ = m.G31
	if i == bQ {
		goto q
	}
	bR = m.G30
	if i == bR {
		goto q
	}
	bS = m.G5
	if i != bS {
		goto Q
	}
q:
	bT = m.G31
	ai = base.B2i32(i == bT)
R:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ai != 0 {
		goto S
	}
	al = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		k = al
		goto b
	}
	an = m.G30
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	k = an
	goto b
c:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if l == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	V = y
	W = z
	goto p
f:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if x == 0 {
		V = v
		W = w
		goto p
	}
	y = v
	z = w
	q = x
	l = 0
	goto c
u:
	v = bk
	w = bl
	r = bm
	x = 0
	goto f
Q:
	ag = 0
	ah = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ag <= ah {
		ai = ah
		goto R
	}
	bk = 439
	bl = ag
	bm = i
	goto u
S:
	bU = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[71])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ap == 0 {
		goto T
	}
	bW = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	g = bW
U:
	if g != 0 {
		goto V
	}
	bt = 442
	goto K
T:
	bX = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	g = bX
	goto U
V:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G20
	if aq == bY {
		goto W
	}
	bZ = m.G21
	if aq != bZ {
		goto X
	}
W:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar <= 1073741823 {
		goto Y
	}
	I = 0
	d = g
	u = 0
k:
	o = I
	p = 0
Z:
	if u != 0 {
		goto aa
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G20
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b2 != b3 {
		goto ab
	}
	if ax <= o {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b4+o<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ay < 1073741824 {
		S = Q
		aA = ay
		goto v
	}
	T = Q
w:
	aJ = o + 1
	c = T
ac:
	if p == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ad:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, b9, b+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aQ = 0
	if j != 0 {
		goto ae
	}
	y = 443
	z = c
	q = d
	l = aQ
	goto c
y:
	if 1073741823 < P {
		I = F
		d = G
		u = H
		goto k
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		I = F
		d = G
		u = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	I = F
	d = G
	u = H
	goto k
X:
	au = 442
	O = 0
	E = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if E == O {
		bk = au
		bl = O
		bm = g
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if av == 0 {
		v = au
		w = O
		r = g
		x = E
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	F = -1
	P = b1
	G = E
	H = av
	goto y
Y:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	at = 0
	F = at
	P = as
	G = g
	H = at
	goto y
af:
	ce = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[73])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aW == 0 {
		goto ag
	}
	cg = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, e, aV)
	a = m.M
	f = cg
ah:
	if f == 0 {
		bj = aQ
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G36
	cj = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[74])))
	if aX != ci {
		goto ai
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U&1 == 0 {
		goto aj
	}
	ck = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = ck
d:
	if h != 0 {
		goto ak
	}
	v = 444
	w = c
	r = f
	x = d
	goto f
g:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aF = m.G30
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		aI = aF
		goto al
	}
	aH = m.G30
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	aI = aH
al:
	X = p
	Y = aI
	goto L
aa:
	aB = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aB != 0 {
		aJ = o
		c = aB
		goto ac
	}
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto g
	}
	b5 = m.G22
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = Fn3067(m, aC, b6)
	a = m.M
	if b7 != 0 {
		goto am
	}
	y = 442
	z = p
	q = d
	l = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
	T = S
	goto w
ab:
	if ax <= o {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+16+o<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < az {
		T = R
		goto w
	}
	S = R
	aA = az
	goto v
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ae:
	ca = m.G31
	if j == ca {
		goto B
	}
	cb = m.G30
	if j == cb {
		goto B
	}
	cc = m.G5
	if j != cc {
		goto an
	}
B:
	cd = m.G31
	aS = base.B2i32(j == cd)
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aS != 0 {
		o = aJ
		p = c
		goto Z
	}
	goto af
an:
	aR = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aR {
		aS = aR
		goto ao
	}
	v = 443
	w = c
	r = j
	x = d
	goto f
ag:
	ch = m.Env.PyObject_GetAttr(m, e, aV)
	a = m.M
	f = ch
	goto ah
z:
	y = 444
	z = c
	q = d
	l = bj
	goto c
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aZ != 0 {
		goto aq
	}
	a2 = a1
ar:
	ct = m.Env.PyLong_FromLong(m, a2+-1)
	a = m.M
	h = ct
	goto d
ai:
	cq = m.G35
	if aX != cq {
		goto as
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cr = m.Env.PyFloat_FromDouble(m, base.F64_add(cJ, float64(-1)))
	a = m.M
	h = cr
	goto d
aj:
	aZ = U & 2
	a0 = int32(uint32(U) >> 3)
	if a0 == 1 {
		goto ap
	}
	if a0 != 2 {
		goto at
	}
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	bA = cH<<30 | cI
	if aZ != 0 {
		goto au
	}
	bB = bA
av:
	cl = m.Env.PyLong_FromLongLong(m, bB+-1)
	a = m.M
	h = cl
	goto d
at:
	cm = m.G36
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+48))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	cp = m.T0[co].(func(*base.Module, int32, int32) int32)(m, f, aY)
	a = m.M
	h = cp
	goto d
au:
	bB = 0 - bA
	goto av
as:
	cs = m.Env.PyNumber_InPlaceSubtract(m, f, aY)
	a = m.M
	h = cs
	goto d
aq:
	a2 = 0 - a1
	goto ar
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cu = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[73])))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if a6 == 0 {
		goto aw
	}
	cw = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, e, a5, h)
	a = m.M
	a7 = cw
ax:
	if a7 < 0 {
		bj = h
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
ay:
	cy = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cy
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bb = 0
	J = m.Env.PyObject_VectorcallMethod(m, cA, b+56, int32(-2147483646), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if J != 0 {
		goto az
	}
	y = 445
	z = c
	q = d
	l = bb
	goto c
aw:
	cx = m.Env.PyObject_SetAttr(m, e, a5, h)
	a = m.M
	a7 = cx
	goto ax
az:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	cB = m.G31
	bg = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < bg {
		goto aA
	}
	cC = m.G31
	*(*int32)(unsafe.Add(a, uint32(cC))) = bg + 1
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	cD = m.G31
	if 1073741823 < bh {
		s = c
		t = cD
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	cE = m.G31
	if bi != 0 {
		s = c
		t = cE
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cF = m.G31
	s = c
	t = cF
	goto h
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cl = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 61755
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 98896
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+98279, c)
	a = m.M
e:
	bc = m.G1
	Fn3033(m, bc+61692, 462, bc+1449)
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
	af = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[76])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b8
	F = 464
	b9 = m.G25
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	u = Fn3032(m, ca, c+68, -2147483647)
	a = m.M
	if u == aI {
		g = F
		goto b
	}
	aJ = 0
	Fn3066(m, u, aJ, aJ)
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
	Fn3033(m, a9+61692, g, a9+1449)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[73])))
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
	bg = Fn3205(m, l3, l1+l2<<2, c+64, c+60, l2, J, bf+61755)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 61755
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 98896
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, w+98279, c+32)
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
	bP = Fn3263(m, d, b)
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
	bE = Fn3247(m, d, b)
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
		bS = Fn3264(m, d, b)
		a = m.M
		e = bS
		goto a
	}
	bT = m.G37
	if ay != bT {
		goto f
	}
	bU = Fn3265(m, d, b)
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
		m.Env.PyErr_SetString(m, cd, cb+46286)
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
	G = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[78])))
	W = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[79])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[80])))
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
func Fn3968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	b9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 7790
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	bS = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto I
	}
	aL = n + 5792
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
	bV = m.Env.PyErr_Format(m, bU, n+98279, b)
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
	Fn3792(m, by+7685, 94, by+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 7790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, D+98279, b+32)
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[85])))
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
	Fn3792(m, a9+7685, a8, a9+969)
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
	bC = Fn3958(m, l3, l1+l2<<2, b+96, b+64, l2, K, bB+7790)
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
	aL = n + 6863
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
	bZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[86])))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[87])))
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
	a3 = Fn3797(m, p, a1, a2)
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
	aW = Fn3813(m, ac)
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
func Fn4052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bk, b, bl, C, D, L, bm, bn, n, t, bo, bp, bq, u, N int32
	var c, br, O, bs, P, bt, v, bu, bv, bw, Q, R, bx, e, S, by int32
	var bz, bA, bB, T, U, V, W, bC, X, bD, Y, bE, bF, f, bG, bH int32
	var bI, bJ, Z, aa, ab, ac, bK, ad, bL, ae, bM, bN, bO, bP, af, ag int32
	var bQ, ah, bR, ai, bS, bT, h, bU, aj, bV, ak, bW, bX, o, bY, bZ int32
	var w, al, am, an, ao, ap, aq, ar, as, b0, at, b1, au, b2, b3, g int32
	var av, aw, ax, b4, b5, i, ay, E, az, aA, aB, b6, b7, b8, b9, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, ca, F, cb, q, aN, aO int32
	var cc, cd, ce, aP, j, cf, aQ, cg, aR, ch, ci, k, x, aS, cj, ck int32
	var G, H, aT, aU, aV, aW, r, p, aX, aY, cl, cm, y, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, z, A, bb, bc, I, J, d int32
	var bd, be, bf, bg, l, B, bh, bi, bj, s int32
	var cn int64
	_, _ = bq, bw
	K = 0
	bk = m.G0
	b = bk - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	bl = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == K {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 54530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, v+98279, b)
	a = m.M
b:
	bj = m.G1
	Fn3792(m, bj+54327, 859, bj+969)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
l:
	S = 860
	if e == 0 {
		d = S
		goto a
	}
	by = m.G31
	if e == by {
		goto m
	}
	bz = m.G30
	if e == bz {
		goto m
	}
	bA = m.G5
	if e != bA {
		goto J
	}
m:
	bB = m.G31
	U = base.B2i32(e == bB)
K:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if U != 0 {
		goto o
	}
	bC = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[90])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if Y == 0 {
		goto L
	}
	bE = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	f = bE
M:
	if f == 0 {
		d = S
		goto a
	}
	bG = m.G31
	if f == bG {
		goto p
	}
	bH = m.G30
	if f == bH {
		goto p
	}
	bI = m.G5
	if f != bI {
		goto N
	}
p:
	bJ = m.G31
	aa = base.B2i32(f == bJ)
O:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if aa == 0 {
		goto o
	}
	bK = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[90])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if ae == 0 {
		goto P
	}
	bM = m.G30
	bN = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, bM)
	a = m.M
	af = bN
Q:
	if 0 <= af {
		goto R
	}
	d = 862
a:
	bd = m.G1
	Fn3792(m, bd+54327, d, bd+969)
	a = m.M
	l = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = l
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		s = l
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = l
	goto c
S:
	bx = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	e = bx
	goto l
T:
	if n == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
f:
	br = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if P == 0 {
		goto S
	}
	bt = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	e = bt
	goto l
j:
	if l2 != 1 {
		goto I
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	c = u
	goto f
k:
	bm = m.G1
	bn = Fn3958(m, l3, l1+l2<<2, b+64, b+60, l2, C, bm+54530)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bn < 0 {
		goto T
	}
	if l2 != 0 {
		c = n
		goto f
	}
	if n != 0 {
		c = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 54530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, t+98279, b+32)
	a = m.M
	goto b
H:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
o:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		l = be
		goto d
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	l = bg
	goto d
g:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = J
	goto a
r:
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		d = A
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		d = A
		goto a
	}
	I = z
	J = A
	goto g
s:
	z = ba
	A = 860
	goto r
J:
	T = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if T < 0 {
		ba = e
		goto s
	}
	U = T
	goto K
L:
	bF = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	f = bF
	goto M
N:
	Z = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if Z < 0 {
		ba = f
		goto s
	}
	aa = Z
	goto O
P:
	bO = m.G30
	bP = m.Env.PyObject_SetAttr(m, c, ad, bO)
	a = m.M
	af = bP
	goto Q
R:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
W:
	bQ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[91])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ai == 0 {
		goto X
	}
	bS = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	h = bS
Y:
	if h == 0 {
		goto t
	}
	bU = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[92])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ak == 0 {
		goto Z
	}
	bW = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	o = bW
aa:
	if o == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if w != 0 {
		goto ab
	}
	d = 863
	goto a
X:
	bT = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	h = bT
	goto Y
x:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aJ == 0 {
		goto e
	}
	aM = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[86])))
	F = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[94])))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, ca, F, cb)
	a = m.M
	if q == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		j = q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aN + 1
	j = q
z:
	cf = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[95])))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aR == 0 {
		goto ad
	}
	ch = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, j, aQ)
	a = m.M
	k = ch
ae:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto af
	}
	if 1073741823 < x {
		goto A
	}
	aS = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ck = m.G43
	if cj == ck {
		goto ag
	}
	r = k
	p = 0
	aX = b + 68
	aY = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	y = Fn3797(m, r, aX, aY)
	a = m.M
	if p == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if y != 0 {
		goto ai
	}
	d = 865
	goto a
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aF = 863
	if h == 0 {
		d = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		d = aF
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	aI = 863
	if aH == 0 {
		I = h
		J = aI
		goto g
	}
	d = aI
	goto a
Z:
	bX = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	o = bX
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto D
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	b0 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[97])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if au == 0 {
		goto aj
	}
	b2 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	g = b2
ak:
	av = 864
	if g == 0 {
		d = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
al:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	i = m.Env.PyObject_VectorcallMethod(m, b5, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto i
	}
	E = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		aA = E
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto i
	}
	aA = az
am:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if i == 0 {
		d = av
		goto a
	}
	b6 = m.G31
	if i == b6 {
		goto E
	}
	b7 = m.G30
	if i == b7 {
		goto E
	}
	b8 = m.G5
	if i != b8 {
		goto an
	}
E:
	b9 = m.G31
	aJ = base.B2i32(i == b9)
	goto x
aj:
	b3 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	g = b3
	goto ak
an:
	aC = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aC {
		aJ = aC
		goto x
	}
	z = i
	A = 864
	goto r
af:
	if x <= 1073741823 {
		goto ao
	}
	d = 865
	goto a
e:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		l = a5
		goto d
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	l = a7
	goto d
ac:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto F
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aO, cd)
	a = m.M
	if ce != 0 {
		goto ap
	}
	d = 865
	goto a
F:
	aP = Fn3813(m, F)
	a = m.M
	if aP != 0 {
		j = aP
		goto z
	}
	d = 865
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ad:
	ci = m.Env.PyObject_GetAttr(m, j, aQ)
	a = m.M
	k = ci
	goto ae
ag:
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aU + 1
ar:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	r = G
	p = H
	aX = b + 64
	aY = 3
	goto ah
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
ao:
	a8 = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	a9 = 865
	if a8 != 0 {
		d = a9
		goto a
	}
	I = j
	J = a9
	goto g
}
func Fn4054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	br = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	b9 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 89170
	bB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ah = p + 5792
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
	aj = p + 24710
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, p+98279, b)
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
	Fn3792(m, am+88768, 877, am+969)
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
	Fn3792(m, bl+88768, g, bl+969)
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
	af = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[101])))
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
	bt = Fn3958(m, l3, l1+l2<<2, b+64, b+56, l2, J, bs+89170)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 98896
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, x+98279, b+32)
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
	ah = p + 6863
	goto H
I:
	ai = 1
	goto J
K:
	aj = p + 98896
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
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[102])))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bK = m.G17
	if bJ == bK {
		r = C
		goto X
	}
	aq = Fn3996(m, C, bI)
	a = m.M
	if aq == 0 {
		goto u
	}
	r = aq
X:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[103])))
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
	bP = m.G69
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[104])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[101])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[105])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[106])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[106])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[107])))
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
func Fn4059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cl = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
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
	bH = Fn3958(m, l3, l1+l2<<2, b+64, b+80, an, R, bG+35476)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 35476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24710
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, L+98279, b+32)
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
	Fn3792(m, bE+35320, 928, bE+969)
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
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[110])))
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
	Fn3792(m, bm+35320, x, bm+969)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 35476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24710
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, H+98279, b)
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
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[97])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[93])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[111])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[112])))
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
	cd = m.Env.Py_EnterRecursiveCall(m, cc+15237)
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
	m.Env.PyErr_SetString(m, ch, cf+46857)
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
func Fn4322(m *base.Module) int32 {
	a := m.M
	var ak, b, E, c, r, al, am, an, ao, ap, F, j, aq, ar, as, at int32
	var au, av, aw, ax, G, s, ay, az, aA, aB, aC, H, f, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, I, g, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, J, e, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, K, L, A, ba, bb, bc, bd, N, d, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, O, P, B, bt, bu, bv int32
	var bw, Q, n, bx, by, bz, bA, bB, bC, bD, R, o, bE, bF, bG, bH int32
	var bI, bJ, S, h, bK, bL, bM, bN, bO, bP, bQ, bR, bS, T, k, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, U, i, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, V, t, ca, cb, cc, cd, ce, W, u, cf, cg, ch, ci, cj int32
	var X, p, ck, cl, cm, cn, co, cp, Y, l, cq, cr, cs, ct, cu, cv int32
	var cw, cx, Z, v, cy, cz, cA, cB, cC, aa, w, cD, cE, cF, cG, cH int32
	var ab, q, cI, cJ, cK, cL, cM, cN, ac, x, cO, cP, cQ, cR, cS, ad int32
	var y, cT, cU, cV, cW, cX, ae, af, ag, C, ah, D, ai, aj, z int32
	ak = m.G0
	b = ak - 144
	m.G0 = b
	E = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = E
		goto b
	}
	r = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	F = Fn4345(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	G = Fn4345(m, b+88, b+96, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124]))) = G
	if G == 0 {
		goto a
	}
	s = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	H = Fn4345(m, b+84, b+96, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	I = Fn4345(m, b+80, b+96, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = I
	if I == 0 {
		goto a
	}
	g = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	J = Fn4345(m, b+76, b+96, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	K = Fn4345(m, b+72, b+96, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = K
	if K == 0 {
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	A = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	N = Fn4345(m, b+68, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156]))) = N
	if N == L {
		goto a
	}
	d = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	O = Fn4345(m, b+64, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))) = O
	if O == 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	B = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115])))
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	Q = Fn4345(m, b+60, b+96, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[164]))) = Q
	if Q == P {
		goto a
	}
	n = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	R = Fn4345(m, b+56, b+96, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168]))) = R
	if R == 0 {
		goto a
	}
	o = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	S = Fn4345(m, b+52, b+96, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173]))) = S
	if S == 0 {
		goto a
	}
	h = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	T = Fn4345(m, b+48, b+96, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	U = Fn4345(m, b+44, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186]))) = U
	if U == 0 {
		goto a
	}
	i = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	V = Fn4345(m, b+40, b+96, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191]))) = V
	if V == 0 {
		goto a
	}
	t = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	W = Fn4345(m, b+36, b+96, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195]))) = W
	if W == 0 {
		goto a
	}
	u = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	X = Fn4345(m, b+32, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199]))) = X
	if X == 0 {
		goto a
	}
	p = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	co = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	cp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	Y = Fn4345(m, b+28, b+96, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	Z = Fn4345(m, b+24, b+96, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[208])))
	aa = Fn4345(m, b+20, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[209]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212])))
	ab = Fn4345(m, b+16, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	cM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	cN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[217])))
	ac = Fn4345(m, b+12, b+96, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218]))) = ac
	if ac == 0 {
		goto a
	}
	x = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[220])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221])))
	ad = Fn4345(m, b+8, b+96, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222]))) = ad
	if ad == 0 {
		goto a
	}
	y = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	ae = Fn4345(m, b+4, b+96, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226]))) = ae
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		z = 0
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	C = 0
	if ag == C {
		aj = C
		goto c
	}
	z = C
b:
	m.G0 = b + 144
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = aj
	goto b
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		z = E
		goto b
	}
	D = -1
	ai = ah + D
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		z = D
		goto b
	}
	aj = D
	goto c
}
func Fn4488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	ck = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+98279, b)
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
	Fn4344(m, bl+79566, 119, bl+1095)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, z+98279, b+32)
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
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[230])))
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
	Fn4344(m, a3+79566, e, a3+1095)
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
	bv = Fn4471(m, l3, U, b+64, P, b+96, l2, u, bu+81865, P)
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
	bq = Fn4471(m, l3, U, b+64, J, b+96, l2, u, bp+81865, J)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[231])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[232])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[136])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[136])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[137])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[137])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[138])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[138])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[233])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[234])))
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
func Fn4808(m *base.Module, l0 int32) {
	a := m.M
	var c, h, i, j, f, d, k, l, n, o, b, p, e, q, g, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if h == 0 {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if i&64 == 0 {
		d = c
		goto d
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		b = f
		goto a
	}
	d = f
d:
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != k+2679 {
		b = d
		goto a
	}
	n = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = o
a:
	p = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235])))
	if 7 < e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 8 {
		goto c
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(g+810052+e<<2+2384))) = l0
	return
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto b
}
func Fn6352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[237])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, t+98279, b)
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
	Fn6214(m, bo+80105, 108, bo+2050)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, C+98279, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[238])))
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
	Fn6214(m, bb+80105, c, bb+2050)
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
	bw = Fn6335(m, l3, Z, b+64, b+80, l2, s, bv+81865, ah)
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
	br = Fn6335(m, l3, Z, b+64, b+80, l2, s, bq+81865, ad)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[239])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[240])))
	R = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[241])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[242])))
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
	h = Fn6204(m, p, aF, aG)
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
	aM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[243])))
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
	m.Env.PyErr_SetString(m, b1, bZ+46286)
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
	ax = Fn6217(m, R)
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
	x = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[244])))
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[245])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[246])))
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
func Fn7720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, K, bx, L, N, Y, O, Z, P, by, bz, aa, bA, ab, bB int32
	var ac, u, ad, bC, ae, bD, af, v, bE, Q, bF, R, ag, S, ah, bG int32
	var w, bH, ai, bI, T, x, bJ, bK, bL, y, z, U, aj, e, c, bM int32
	var ak, bN, al, bO, bP, d, am, bQ, bR, bS, bT, an, ao, ap, aq, bU int32
	var ar, bV, as, bW, bX, r, at, au, av, bY, aw, bZ, ax, b0, b1, l int32
	var V, ay, b2, az, b3, aA, b4, b5, f, aB, aC, b6, aD, b7, aE, b8 int32
	var b9, g, ca, cb, W, X, aF, aG, aH, aI, n, h, aJ, aK, cc, q int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, A int32
	var a0, a1, i, j, k, o, a2, a3, a4, a5, a6, a7, a8, a9, p, ba int32
	var s, bb, bc, B, bd, be, C, bf, bg, D, bh, bi, E, bj, bk, bl int32
	var F, cd, ce, cf, G, bm, bn, H, bo, bp, I, bq, br, J, bs, bt int32
	var bu, t int32
	var bv, cg, ch int64
	_, _ = bL, cf
	bw = m.G0
	b = bw - 112
	m.G0 = b
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	K = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	cg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	if l3 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 50417
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24710
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, x+98279, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bu = m.G1
	Fn7465(m, bu+50404, 1093, bu+1473)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 50417
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24710
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, F+98279, b+32)
	a = m.M
	goto f
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
H:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = U
j:
	bM = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[250])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if al == 0 {
		goto I
	}
	bO = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	d = bO
J:
	am = 1096
	if d == 0 {
		p = am
		goto a
	}
	bQ = m.G31
	if d == bQ {
		goto t
	}
	bR = m.G30
	if d == bR {
		goto t
	}
	bS = m.G5
	if d != bS {
		goto K
	}
t:
	bT = m.G31
	ao = base.B2i32(d == bT)
L:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if ao == 0 {
		goto M
	}
	bU = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[250])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if as == 0 {
		goto N
	}
	bW = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	r = bW
O:
	if r != 0 {
		goto P
	}
	p = 1097
a:
	ba = m.G1
	Fn7465(m, ba+50404, p, ba+1473)
	a = m.M
	s = 0
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = s
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		t = s
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		t = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = s
	goto d
p:
	if l2 != 2 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	bG = m.G30
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	if w < 1073741824 {
		goto T
	}
	bH = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
w:
	T = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	y = T
	z = T
	goto e
q:
	P = 0
	by = m.G1
	bz = Fn7598(m, l3, l1+l2<<2, b+80, P, b+64, l2, L, by+50417, P)
	a = m.M
	if bz < P {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 0 {
		u = aa
		goto U
	}
	bA = m.G30
	ab = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ab {
		goto V
	}
	bB = m.G30
	*(*int32)(unsafe.Add(a, uint32(bB))) = ab + 1
V:
	ac = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	u = ac
U:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad != 0 {
		v = ad
		goto W
	}
	bC = m.G30
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ae {
		goto X
	}
	bD = m.G30
	*(*int32)(unsafe.Add(a, uint32(bD))) = ae + 1
X:
	af = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	v = af
W:
	if 1 < uint32(l2) {
		y = u
		z = v
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bE == 0 {
		bl = l2
		goto s
	}
	Q = l2 + 1
	if Q == 2 {
		y = u
		z = v
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+64+Q<<2)))
	if bF == 0 {
		bl = Q
		goto s
	}
	y = u
	z = v
	goto e
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto q
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto r
T:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(ai))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if w == 1073741823 {
		goto w
	}
	bI = m.G30
	*(*int32)(unsafe.Add(a, uint32(bI))) = w + 2
	goto w
x:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	p = a8
	goto a
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if k == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		p = i
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		p = i
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		p = i
		goto a
	}
	a8 = i
	a9 = j
	goto x
aa:
	A = 1098
	if h == 0 {
		i = A
		j = f
		k = g
		o = n
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		i = A
		j = f
		k = g
		o = n
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		i = A
		j = f
		k = g
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = A
	j = f
	k = g
	o = n
	goto b
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		p = am
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	aZ = 1096
	if aY == 0 {
		a8 = aZ
		a9 = d
		goto x
	}
	p = aZ
	goto a
M:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
ac:
	bY = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[251])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ax == 0 {
		goto ad
	}
	b0 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = b0
ae:
	V = 1099
	if l != 0 {
		goto af
	}
	ay = 0
	i = V
	j = ay
	k = ay
	o = e
	goto b
I:
	bP = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	d = bP
	goto J
K:
	an = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if an < 0 {
		goto ab
	}
	ao = an
	goto L
N:
	bX = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	r = bX
	goto O
P:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		c = r
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		c = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = r
	goto j
ad:
	b1 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = b1
	goto ae
af:
	b2 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[252])))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aA == 0 {
		goto ag
	}
	b4 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l, az)
	a = m.M
	f = b4
ah:
	if f != 0 {
		goto ai
	}
	i = V
	j = 0
	k = l
	o = e
	goto b
ag:
	b5 = m.Env.PyObject_GetAttr(m, l, az)
	a = m.M
	f = b5
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	b6 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[253])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aE == 0 {
		goto aj
	}
	b8 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	g = b8
ak:
	if g != 0 {
		goto al
	}
	i = V
	j = f
	k = 0
	o = e
	goto b
aj:
	b9 = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	g = b9
	goto ak
al:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cb = m.G43
	if ca == cb {
		goto am
	}
	n = e
	h = 0
	aJ = b + 80 | 4
	aK = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cc = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[254])))
	if q == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
ao:
	aM = m.Env.PyObject_Vectorcall(m, n, aJ, aK, q)
	a = m.M
	if h == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if aM != 0 {
		s = aM
		goto Q
	}
	p = 1098
	goto a
am:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	n = W
	h = X
	aJ = b + 80
	aK = 2
	goto an
}
func Fn7729(m *base.Module, l0 int32) int32 {
	a := m.M
	var a5, b, a6, T, a7, a8, a9, U, V, x, D, W, X, Y, Z, aa int32
	var ab, E, ba, bb, bc, bd, F, ac, G, ad, be, ae, H, bf, af, bg int32
	var ag, ah, ai, aj, I, ak, al, J, y, K, L, am, bh, an, ao, z int32
	var bi, A, bj, ap, aq, ar, B, as, r, o, bk, at, au, bl, av, bm int32
	var aw, N, bn, bo, bp, ax, bq, ay, s, az, aA, aB, aC, br, bs, aD int32
	var bt, bu, bv, bw, O, bx, by, bz, bA, P, bB, bC, aE, bD, bE, f int32
	var Q, bF, bG, e, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, g int32
	var p, aF, bS, bT, bU, aG, aH, t, bV, bW, bX, bY, j, bZ, aI, b0 int32
	var b1, b2, aJ, aK, u, b3, b4, b5, b6, k, b7, aL, b8, b9, ca, aM int32
	var aN, v, cb, cc, cd, ce, l, cf, aO, cg, ch, ci, aP, aQ, w, cj int32
	var ck, cl, cm, n, cn, aR, co, cp, cq, aS, aT, q, aU, cr, cs, ct int32
	var aV, aW, h, i, aX, aY, aZ, c, d, cu, a0, cv, cw, R, a1, C int32
	var cx, a2, a3, cy, cz, cA, cB, cC, cD, a4, S int32
	var cE, cF, cG int64
	_, _, _, _, _ = be, bZ, b7, cf, cn
	a5 = m.G0
	b = a5 - 256
	m.G0 = b
	a6 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[255])))
	if T == 0 {
		goto m
	}
	if T != l0 {
		goto n
	}
	S = 0
e:
	m.G0 = b + 256
	return S
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
o:
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[255]))) = l0
	x = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[256]))) = x
	D = 0
	if x != 0 {
		goto p
	}
	c = D
	d = 1
a:
	cu = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[255])))
	if a0 == 0 {
		goto q
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[256])))
	if c^1|base.B2i32(cw == 0) != 0 {
		C = a0
		goto r
	}
	R = m.G1
	Fn7735(m, R+46900, d, R+2357)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[255])))
	if a1 == 0 {
		goto b
	}
	C = a1
r:
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[255]))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[255])))
	if cD != 0 {
		goto s
	}
	a4 = -1
t:
	S = a4
	goto e
n:
	a7 = m.G1
	a8 = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+96839)
	a = m.M
	S = -1
	goto e
p:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
u:
	X = m.G1
	Y = m.Env.PyImport_AddModuleRef(m, X+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[257]))) = Y
	if Y == 0 {
		c = D
		d = 1
		goto a
	}
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[258]))) = aa
	if aa == 0 {
		c = D
		d = 1
		goto a
	}
	ab = 0
	E = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[255])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[257])))
	bc = m.Env.PyObject_SetAttrString(m, ba, E+83040, bb)
	a = m.M
	if !(ab <= bc) {
		c = ab
		d = 1
		goto a
	}
	bd = m.G7
	F = *(*int32)(unsafe.Add(a, uint32(bd)))
	if F&-65536 == 51314688 {
		goto v
	}
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(F) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(F)>>(uint(ac)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G + 46905
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 50801
	ad = b + 48
	be = m.Env.PyOS_snprintf(m, ad, int32(200), G+74492, b+ac)
	a = m.M
	ae = 1
	H = 0
	bf = m.Env.PyErr_WarnEx(m, H, ad, ae)
	a = m.M
	if bf < H {
		c = H
		d = ae
		goto a
	}
v:
	af = 0
	bg = m.G1
	ag = m.Env.PyTuple_New(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[259]))) = ag
	if ag == 0 {
		c = af
		d = 1
		goto a
	}
	ah = 0
	ai = m.G1
	aj = m.Env.PyBytes_FromStringAndSize(m, ai+98896, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[260]))) = aj
	if aj == 0 {
		c = ah
		d = 1
		goto a
	}
	I = 0
	ak = m.G1
	al = m.Env.PyUnicode_FromStringAndSize(m, ak+98896, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[261]))) = al
	if al == I {
		c = I
		d = 1
		goto a
	}
	J = 0
	y = J
	K = J
	L = J
w:
	am = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(am+482400+y))))
	an = bh & 31
	ao = 0
	z = m.Env.PyUnicode_DecodeUTF8(m, am+482592+K, an, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	if z == ao {
		A = z
		goto f
	}
	if uint32(L) < 3 {
		A = z
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	A = bi
f:
	if A != 0 {
		goto x
	}
	c = 0
	d = 1
	goto a
y:
	ar = m.G1
	B = ar + 482592 + ap
	as = m.Env.PyBytes_FromStringAndSize(m, B, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[262]))) = as
	r = 1
	o = 0
	if as == o {
		c = o
		d = r
		goto a
	}
	bk = m.G1
	at = 29
	au = m.Env.PyBytes_FromStringAndSize(m, B+at, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[263]))) = au
	if au == 0 {
		c = o
		d = r
		goto a
	}
	bl = m.G1
	av = m.Env.PyBytes_FromStringAndSize(m, B+58, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[264]))) = av
	if av == 0 {
		c = o
		d = r
		goto a
	}
	bm = m.G1
	aw = m.Env.PyBytes_FromStringAndSize(m, B+87, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[265]))) = aw
	if aw == 0 {
		c = o
		d = r
		goto a
	}
	N = 100
z:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn+834596+N)))
	bp = m.Env.PyObject_Hash(m, bo)
	a = m.M
	if bp == -1 {
		c = o
		d = r
		goto a
	}
	ax = N + 4
	if ax != 304 {
		N = ax
		goto z
	}
	bq = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	ay = 1
	s = m.Env.PyTuple_Pack(m, ay, b)
	a = m.M
	if s == 0 {
		goto A
	}
	az = m.G1
	aA = Fn7730(m, 0, az+735792, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[266]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		aD = aA
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[266])))
	aD = bs
B:
	if aD != 0 {
		goto g
	}
A:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto g
	}
	c = ay
	d = 1
	goto a
x:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj+834596+y+100))) = A
	ap = K + an
	aq = L + 1
	if aq != 47 {
		y = y + 4
		K = ap
		L = aq
		goto w
	}
	goto y
g:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu != 0 {
		goto c
	}
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[267])))
	if bw == 0 {
		goto D
	}
	O = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[255])))
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[268])))
	bz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[269])))
	bA = m.Env.PyObject_SetAttr(m, bx, by, bz)
	a = m.M
	if bA < 0 {
		goto c
	}
D:
	P = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if P == 0 {
		goto c
	}
	bB = m.G1
	bC = m.Env.PyDict_GetItemString(m, P, bB+46905)
	a = m.M
	if bC != 0 {
		goto E
	}
	aE = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[255])))
	bE = m.Env.PyDict_SetItemString(m, P, aE+46905, bD)
	a = m.M
	if bE < 0 {
		goto c
	}
E:
	f = m.G1
	Q = m.G9
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270]))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271]))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272]))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273]))) = f + 834880
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274]))) = f + 834860
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275]))) = f + 834808
	bF = Fn7731(m)
	a = m.M
	if bF < 0 {
		goto c
	}
	bG = Fn7732(m)
	a = m.M
	if bG < 0 {
		goto c
	}
	e = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cG
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	g = 1
	p = Fn7733(m, b+48, 17)
	a = m.M
	if p != 0 {
		goto F
	}
	c = g
	d = 7
	goto a
c:
	aZ = 1
	c = aZ
	d = aZ
	goto a
F:
	aF = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[256])))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[290])))
	bU = m.Env.PyDict_SetItem(m, bS, bT, p)
	a = m.M
	if 0 <= bU {
		goto G
	}
	h = p
	i = 7
d:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		c = g
		d = i
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		c = g
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = g
	d = i
	goto a
G:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	t = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[291])))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[256])))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[292])))
	j = Fn7734(m, t+735728, bV, bW, bX, bY)
	a = m.M
	if j == 0 {
		c = g
		d = 31
		goto a
	}
	bZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	aI = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[256])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[284])))
	b2 = m.Env.PyDict_SetItem(m, b0, b1, j)
	a = m.M
	if !(0 <= b2) {
		h = j
		i = 31
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	u = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[285])))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[256])))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[293])))
	k = Fn7734(m, u+735744, b3, b4, b5, b6)
	a = m.M
	if k == 0 {
		c = g
		d = 39
		goto a
	}
	b7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	aL = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[256])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[285])))
	ca = m.Env.PyDict_SetItem(m, b8, b9, k)
	a = m.M
	if !(0 <= ca) {
		h = k
		i = 39
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	v = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[282])))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[291])))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[256])))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[294])))
	l = Fn7734(m, v+735760, cb, cc, cd, ce)
	a = m.M
	if l == 0 {
		c = g
		d = 47
		goto a
	}
	cf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[256])))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[282])))
	ci = m.Env.PyDict_SetItem(m, cg, ch, l)
	a = m.M
	if !(0 <= ci) {
		h = l
		i = 47
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	w = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[283])))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[291])))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[256])))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[295])))
	n = Fn7734(m, w+735776, cj, ck, cl, cm)
	a = m.M
	if n == 0 {
		c = g
		d = 55
		goto a
	}
	cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	aR = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[256])))
	cp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[283])))
	cq = m.Env.PyDict_SetItem(m, co, cp, n)
	a = m.M
	if !(0 <= cq) {
		h = n
		i = 55
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto c
	}
	aU = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[256])))
	cs = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[296])))
	ct = m.Env.PyDict_SetItem(m, cr, cs, q)
	a = m.M
	if !(0 <= ct) {
		h = q
		i = 1
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
q:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy != 0 {
		goto b
	}
	cz = m.G1
	cA = m.G3
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetString(m, cB, cz+46900)
	a = m.M
	goto b
s:
	a4 = 0
	goto t
}
func Fn7936(m *base.Module) int32 {
	a := m.M
	var a4, b, L, a5, N, O, a6, P, Q, a7, R, S, T, a8, U, V int32
	var d, a9, ba, bb, W, c, bc, bd, be, X, Y, bf, Z, aa, bg, ab int32
	var ac, e, bh, bi, ad, ae, bj, af, bk, ag, ah, ai, aj, bl, ak, al int32
	var f, bm, bn, am, an, bo, ao, ap, aq, bp, ar, as, g, bq, br, at int32
	var h, bs, bt, au, bu, i, av, j, bv, bw, aw, k, bx, by, ax, l int32
	var bz, bA, ay, n, bB, bC, az, o, bD, bE, aA, p, bF, bG, aB, q int32
	var bH, bI, aC, r, bJ, bK, aD, s, bL, bM, aE, t, bN, bO, aF, u int32
	var bP, bQ, aG, v, bR, bS, aH, w, bT, bU, aI, x, bV, bW, aJ, y int32
	var bX, bY, aK, z, bZ, b0, aL, A, b1, b2, aM, B, b3, b4, aN, C int32
	var b5, b6, aO, D, b7, b8, aP, E, b9, ca, aQ, F, cb, cc, aR, G int32
	var cd, ce, aS, aT, cf, aU, H, cg, ch, aV, aW, ci, aX, I, cj, ck int32
	var aY, J, cl, cm, aZ, K, cn, co, a0, a1, cp, a2, a3 int32
	a4 = m.G0
	b = a4 - 16
	m.G0 = b
	L = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	N = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[298]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	P = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[300]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[301])))
	R = m.G5
	S = m.Env.PySlice_New(m, a7, R, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[302]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[303])))
	U = m.G5
	V = m.Env.PySlice_New(m, U, a8, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[304]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	bb = m.G5
	W = m.Env.PySlice_New(m, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305]))) = W
	if W == 0 {
		goto a
	}
	c = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	X = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	Z = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[311]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[301])))
	ab = m.G5
	ac = m.Env.PySlice_New(m, ab, bg, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[312]))) = ac
	if ac == 0 {
		goto a
	}
	e = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	ad = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[315]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	af = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[317]))) = af
	if af == 0 {
		goto a
	}
	bk = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[319]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[320])))
	ak = m.G5
	al = m.Env.PySlice_New(m, bl, ak, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[321]))) = al
	if al == 0 {
		goto a
	}
	f = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	am = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[323]))) = am
	if am == 0 {
		goto a
	}
	an = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[320])))
	ao = m.G5
	ap = m.Env.PySlice_New(m, ao, bo, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[324]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[325])))
	ar = m.G5
	as = m.Env.PySlice_New(m, ar, bp, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[326]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	at = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329]))) = at
	if at == 0 {
		goto a
	}
	h = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	au = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[332]))) = au
	if au == 0 {
		goto a
	}
	bu = m.G1
	i = m.G5
	av = m.Env.PySlice_New(m, i, i, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[333]))) = av
	if av == 0 {
		goto a
	}
	j = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	aw = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[336]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ax = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[339]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	ay = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342]))) = ay
	if ay == 0 {
		goto a
	}
	n = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	az = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[345]))) = az
	if az == 0 {
		goto a
	}
	o = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	aA = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[347]))) = aA
	if aA == 0 {
		goto a
	}
	p = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	aB = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[350]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	aC = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[352]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aD = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[354]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	aE = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[356]))) = aE
	if aE == 0 {
		goto a
	}
	t = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	aF = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[358]))) = aF
	if aF == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	aG = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[361]))) = aG
	if aG == 0 {
		goto a
	}
	v = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	aH = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[364]))) = aH
	if aH == 0 {
		goto a
	}
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	aI = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[367]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	aJ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[369]))) = aJ
	if aJ == 0 {
		goto a
	}
	y = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	aK = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[372]))) = aK
	if aK == 0 {
		goto a
	}
	z = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	aL = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[375]))) = aL
	if aL == 0 {
		goto a
	}
	A = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	aM = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[378]))) = aM
	if aM == 0 {
		goto a
	}
	B = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	aN = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[379]))) = aN
	if aN == 0 {
		goto a
	}
	C = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	aO = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[382]))) = aO
	if aO == 0 {
		goto a
	}
	D = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	aP = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[384]))) = aP
	if aP == 0 {
		goto a
	}
	E = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	aQ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[386]))) = aQ
	if aQ == 0 {
		goto a
	}
	F = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	aR = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[388]))) = aR
	if aR == 0 {
		goto a
	}
	G = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	aS = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[390]))) = aS
	if aS == 0 {
		goto a
	}
	aT = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	aU = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[392]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	aV = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[395]))) = aV
	if aV == 0 {
		goto a
	}
	aW = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	aX = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[396]))) = aX
	if aX == 0 {
		goto a
	}
	I = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	aY = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[398]))) = aY
	if aY == 0 {
		goto a
	}
	J = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	aZ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[401]))) = aZ
	if aZ == 0 {
		goto a
	}
	K = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	a0 = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[403]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	a2 = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[405]))) = a2
	if a2 != 0 {
		a3 = 0
		goto b
	}
a:
	a3 = -1
b:
	m.G0 = b + 16
	return a3
}
func Fn9552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bs, b, bt, O, P, ab, Q, bu, bv, p, B, bw, bx, by, C int32
	var ac, g, bz, ad, bA, ae, bB, D, bC, bD, bE, af, ag, bF, d, ah int32
	var bG, R, bH, u, ai, aj, bI, bJ, bK, ak, l, bL, al, bM, am, bN int32
	var bO, h, an, ao, ap, bP, bQ, j, aq, S, ar, as, at, bR, bS, bT int32
	var bU, au, av, aw, ax, ay, az, bV, T, bW, v, aA, aB, bX, bY, bZ int32
	var aC, k, b0, aD, b1, aE, b2, b3, n, E, aF, b4, b5, U, V, aG int32
	var aH, aI, aJ, aK, s, w, aL, aM, F, aN, aO, aP, aQ, aR, aS, c int32
	var b6, aT, b7, aU, b8, b9, i, ca, cb, cc, cd, aV, aW, aX, aY, aZ int32
	var a0, a1, ce, cf, q, cg, a2, ch, a3, ci, cj, r, a4, a5, a6, a7 int32
	var a8, a9, ck, cl, cm, cn, ba, bb, co, W, bc, cp, cq, bd, be, x int32
	var t, y, z, bf, bg, G, H, I, bh, bi, bj, bk, bl, e, f, bm int32
	var J, K, X, bn, cr, Y, Z, L, bo, o, N, bp, bq, br, A int32
	var cs int64
	_, _ = by, bE
	aa = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bt = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	if l3 == aa {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 75254
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, D+98279, b)
	a = m.M
b:
	br = m.G1
	Fn9448(m, br+75086, 66, br+741)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
m:
	if d != 0 {
		goto G
	}
	e = 71
	f = 0
a:
	bm = m.G1
	Fn9448(m, bm+75086, e, bm+741)
	a = m.M
	J = f
	K = 0
n:
	if J == 0 {
		o = K
		goto d
	}
	X = J
	bn = K
H:
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = cr
	Z = X
	L = bn
I:
	if 1073741823 < Y {
		o = L
		goto d
	}
	bo = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo
	if bo != 0 {
		o = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	o = L
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		A = o
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		A = o
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		A = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = o
	goto c
J:
	bF = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bF
	goto m
K:
	if p == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
f:
	bz = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[407])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ae == 0 {
		goto J
	}
	bB = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bB
	goto m
k:
	if l2 != 1 {
		goto F
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	g = C
	goto f
l:
	Q = 0
	bu = m.G1
	bv = Fn9537(m, l3, l1+l2<<2, b+56, Q, b+52, l2, O, bu+75254, Q)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < Q {
		goto K
	}
	if l2 != 0 {
		g = p
		goto f
	}
	if p != 0 {
		g = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 75254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+98279, b+32)
	a = m.M
	goto b
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto l
G:
	ah = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[408])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[409])))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bG, R, bH)
	a = m.M
	if u == 0 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		l = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	l = u
o:
	bL = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[410])))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if am == 0 {
		goto O
	}
	bN = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l, al)
	a = m.M
	h = bN
P:
	if h != 0 {
		goto Q
	}
	G = l
	H = 72
	I = d
R:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		e = H
		f = I
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		e = H
		f = I
		goto a
	}
	bj = G
	bk = H
	bl = I
S:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	e = bk
	f = bl
	goto a
N:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto p
	}
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, aj, bJ)
	a = m.M
	if bK != 0 {
		goto T
	}
	e = 72
	f = d
	goto a
p:
	ak = Fn9455(m, R)
	a = m.M
	if ak != 0 {
		l = ak
		goto o
	}
	e = 72
	f = d
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
O:
	bO = m.Env.PyObject_GetAttr(m, l, al)
	a = m.M
	h = bO
	goto P
Q:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	j = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto g
	}
	S = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		as = S
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto g
	}
	as = ar
V:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if j == 0 {
		e = 72
		f = d
		goto a
	}
	bR = m.G31
	if j == bR {
		goto r
	}
	bS = m.G30
	if j == bS {
		goto r
	}
	bT = m.G5
	if j != bT {
		goto W
	}
r:
	bU = m.G31
	aw = base.B2i32(j == bU)
X:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if aw == 0 {
		goto Y
	}
	c = d
h:
	b6 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[412])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aU == 0 {
		goto Z
	}
	b8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, g, aT)
	a = m.M
	i = b8
aa:
	if i != 0 {
		goto ab
	}
	e = 74
	f = c
	goto a
e:
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if x == 0 {
		e = y
		f = z
		goto a
	}
	G = x
	H = y
	I = z
	goto R
W:
	au = 0
	av = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if au <= av {
		aw = av
		goto X
	}
	x = au
	t = j
	y = 72
	z = d
	goto e
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if aZ == 0 {
		goto ac
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[413])))
	q = m.Env.PyNumber_Add(m, c, cf)
	a = m.M
	if q != 0 {
		goto ad
	}
	e = 75
	f = c
	goto a
ae:
	if E <= 1073741823 {
		goto af
	}
	e = 73
	f = d
	goto a
Y:
	az = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[408])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[409])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if v == 0 {
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		k = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
	k = v
w:
	b0 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[414])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aE == 0 {
		goto ah
	}
	b2 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	n = b2
ai:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto ae
	}
	if 1073741823 < E {
		goto x
	}
	aF = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b5 = m.G43
	if b4 == b5 {
		goto aj
	}
	aK = b + 60
	s = 0
	w = n
	aL = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aM = 0
	F = Fn9439(m, w, aK, aL, aM)
	a = m.M
	if s == aM {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if F != 0 {
		goto al
	}
	e = 73
	f = d
	goto a
ag:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto z
	}
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aB, bY)
	a = m.M
	if bZ != 0 {
		goto am
	}
	e = 73
	f = d
	goto a
z:
	aC = Fn9455(m, T)
	a = m.M
	if aC != 0 {
		k = aC
		goto w
	}
	e = 73
	f = d
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ah:
	b3 = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	n = b3
	goto ai
aj:
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
an:
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	aK = b + 56
	s = V
	w = U
	aL = 2
	goto ak
al:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		c = F
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		c = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = F
	goto h
Z:
	b9 = m.Env.PyObject_GetAttr(m, g, aT)
	a = m.M
	i = b9
	goto aa
ab:
	ca = m.G31
	if i == ca {
		goto B
	}
	cb = m.G30
	if i == cb {
		goto B
	}
	cc = m.G5
	if i != cc {
		goto ap
	}
B:
	cd = m.G31
	aZ = base.B2i32(i == cd)
	goto u
ap:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aV <= aW {
		aZ = aW
		goto u
	}
	x = aV
	t = i
	y = 74
	z = c
	goto e
af:
	aX = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	aY = 73
	if aX != 0 {
		e = aY
		f = d
		goto a
	}
	bj = k
	bk = aY
	bl = d
	goto S
j:
	X = c
	bn = a5
	goto H
ac:
	ck = m.G31
	if c == ck {
		goto C
	}
	cl = m.G30
	if c == cl {
		goto C
	}
	cm = m.G5
	if c != cm {
		goto aq
	}
C:
	cn = m.G31
	bb = base.B2i32(c == cn)
ar:
	if bb != 0 {
		goto as
	}
	co = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[415])))
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if bc <= 1073741823 {
		goto at
	}
	J = c
	K = W
	goto n
ad:
	cg = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[412])))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a3 == 0 {
		goto au
	}
	ci = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	r = ci
av:
	a4 = 75
	if r != 0 {
		goto aw
	}
	x = 0
	t = q
	y = a4
	z = c
	goto e
au:
	cj = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	r = cj
	goto av
aw:
	a5 = Fn9553(m, q, r)
	a = m.M
	if a5 == 0 {
		x = r
		t = q
		y = a4
		z = c
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto j
aq:
	ba = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto ar
	}
	e = 76
	f = c
	goto a
as:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd <= 1073741823 {
		goto ax
	}
	o = c
	goto d
at:
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[415])))
	J = c
	K = cq
	goto n
ax:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	Y = be
	Z = c
	L = c
	goto I
}
