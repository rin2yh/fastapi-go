//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p75"
	"unsafe"
)

func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, bN, b, ae, Q, R, af, S, ag, T, ah, U, bO, bP, ai, bQ int32
	var aj, bR, ak, A, bS, V, bT, B, al, W, X, am, Y, an, bU, ao int32
	var bV, ap, t, bW, aq, ar, bX, bY, bZ, g, as, q, r, b0, Z, b1 int32
	var u, at, au, b2, b3, b4, av, e, b5, aw, b6, ax, b7, b8, f, b9 int32
	var ay, ca, az, cb, cc, h, cd, ce, C, n, aA, aB, aC, aD, cf, aE int32
	var aa, cg, aF, o, v, w, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, ch, ci, cj, ck, aT, aU, aV, aW, s, p, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, ab, cl, cm, D, a7, a8, a9, ba int32
	var i, bb, bc, cn, co, c, bd, be, E, bf, bg, bh, cp, cq, cr, cs int32
	var ct, bi, ac, ad, bj, bk, F, cu, cv, G, bl, bm, bn, bo, bp, cw int32
	var cx, bq, br, bs, bt, j, k, bu, x, y, bv, bw, bx, by, l, H int32
	var bz, bA, I, bB, bC, J, bD, bE, bF, K, cy, cz, cA, L, bG, bH int32
	var N, bI, bJ, O, bK, bL, bM, z int32
	var cB, cC int64
	_, _, _ = bW, bZ, cA
	P = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	if l3 == P {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto g
	}
	if Q == 0 {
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
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 54232
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	bW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aq = t + 7248
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 2 {
		goto U
	}
	ar = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, t+94797, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bM = m.G1
	Fn262(m, bM+54212, 41, bM+2556)
	a = m.M
	z = 0
d:
	m.G0 = b + 96
	return z
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 54232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24961
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, K+94797, b+32)
	a = m.M
	goto g
b:
	as = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	Z = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b0, Z, b1)
	a = m.M
	if u == 0 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		e = u
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	e = u
x:
	b5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ax == 0 {
		goto X
	}
	b7 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, r, aw)
	a = m.M
	f = b7
Y:
	if f != 0 {
		goto Z
	}
	s = e
	p = 0
j:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if f == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a3 = m.G1
	Fn262(m, a3+54212, 49, a3+2556)
	a = m.M
aa:
	l = 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		z = l
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		z = l
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		z = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = l
	goto d
s:
	switch l2 + -2 {
	case 0:
		W = P
		goto z
	case 1:
		goto ab
	default:
		goto R
	}
t:
	U = 0
	bO = m.G1
	bP = Fn309(m, l3, l1+l2<<2, b+64, U, b+80, l2, Q, bO+54232, U)
	a = m.M
	if bP < U {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai != 0 {
		A = ai
		goto ac
	}
	bQ = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aj {
		goto ad
	}
	bR = m.G11
	*(*int32)(unsafe.Add(a, uint32(bR))) = aj + 1
ad:
	ak = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	A = ak
ac:
	if 1 < uint32(l2) {
		g = A
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bS == 0 {
		bF = l2
		goto w
	}
	V = l2 + 1
	if V == 2 {
		g = A
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+80+V<<2)))
	if bT == 0 {
		bF = V
		goto w
	}
	g = A
	goto b
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	goto t
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	goto u
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto v
z:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	if W != 0 {
		g = W
		goto b
	}
	bU = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ao {
		goto aj
	}
	bV = m.G11
	*(*int32)(unsafe.Add(a, uint32(bV))) = ao + 1
aj:
	ap = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	g = ap
	goto b
ab:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	W = B
	goto z
S:
	aq = t + 7675
	goto T
U:
	ar = 2
	goto V
A:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto B
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if x == 0 {
		l = y
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		l = y
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		l = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = y
	goto e
a:
	bu = m.G1
	Fn262(m, bu+54212, k, bu+2556)
	a = m.M
	x = j
	y = 0
	goto A
C:
	if a5 == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
al:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483647), ab)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if D != 0 {
		goto am
	}
	j = ab
	k = 51
	goto a
o:
	a4 = m.G1
	Fn262(m, a4+54212, 49, a4+2556)
	a = m.M
	goto aa
W:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto an
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, au, b3)
	a = m.M
	if b4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	av = Fn268(m, Z)
	a = m.M
	if av == 0 {
		goto o
	}
	e = av
	goto x
X:
	b8 = m.Env.PyObject_GetAttr(m, r, aw)
	a = m.M
	f = b8
	goto Y
Z:
	b9 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[6])))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if az == 0 {
		goto ao
	}
	cb = m.T0[az].(func(*base.Module, int32, int32) int32)(m, r, ay)
	a = m.M
	h = cb
ap:
	if h != 0 {
		goto aq
	}
	s = e
	p = 0
	goto j
ao:
	cc = m.Env.PyObject_GetAttr(m, r, ay)
	a = m.M
	h = cc
	goto ap
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = m.G21
	if cd != ce {
		goto ar
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aA + 1
as:
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
at:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cf = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[7])))
	if aE == 0 {
		goto au
	}
	o = aE
	v = C
	w = n
	aG = b + 64
	aH = 2
av:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
aw:
	d = m.Env.PyObject_Vectorcall(m, v, aG, aH, o)
	a = m.M
	if w == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto F
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto G
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto H
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if d == 0 {
		goto o
	}
	ch = m.G12
	if g == ch {
		goto J
	}
	ci = m.G11
	if g == ci {
		goto J
	}
	cj = m.G5
	if g != cj {
		goto ax
	}
J:
	ck = m.G12
	a5 = base.B2i32(g == ck)
	goto C
au:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto K
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	s = C
	p = h
	goto j
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	cg = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[7])))
	if aF == aa {
		s = e
		p = h
		goto j
	}
	o = aF
	v = e
	w = aa
	aG = b + 68
	aH = -2147483647
	goto av
ax:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aT <= aU {
		a5 = aU
		goto C
	}
	j = aT
	k = 50
	goto a
f:
	i = 0
q:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
ay:
	bc = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	E = 52
	if c != 0 {
		goto az
	}
	j = i
	k = E
	goto a
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
aA:
	if 1073741823 < ac {
		j = c
		k = E
		goto a
	}
	bt = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		j = c
		k = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = c
	k = E
	goto a
aB:
	if 1073741823 < F {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
aC:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bq = m.Env.PyObject_VectorcallMethod(m, cx, b+64, int32(-2147483647), bp)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if bq != 0 {
		x = c
		y = bq
		goto A
	}
	j = c
	k = 54
	goto a
az:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
aD:
	if i == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	cp = m.G12
	if c == cp {
		goto N
	}
	cq = m.G11
	if c == cq {
		goto N
	}
	cr = m.G5
	if c != cr {
		goto aE
	}
N:
	cs = m.G12
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = ct
	bj = base.B2i32(c == cs)
aF:
	if 1073741823 < ad {
		goto O
	}
	bk = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj == 0 {
		goto aB
	}
	if 1073741823 < F {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	G = m.Env.PyObject_VectorcallMethod(m, cv, b+64, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if G != 0 {
		goto aH
	}
	j = c
	k = 53
	goto a
aE:
	bi = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi < 0 {
		goto aA
	}
	ad = ac
	bj = bi
	goto aF
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		i = c
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		i = c
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = c
	goto q
}
func Fn2098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn3009(m *base.Module) int32 {
	a := m.M
	var F, b, q, j, g, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, r, h, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, s, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, t, i, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, u, d, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, v, e, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, w, f, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, x, k, di, dj, dk, dl, dm, dn, do, y int32
	var l, dp, dq, dr, ds, dt, du, z, A, B, o, C, p, D, E, n int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS int64
	F = m.G0
	b = F - 224
	m.G0 = b
	q = -1
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		n = q
		goto b
	}
	g = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dw
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	dx = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dx
	r = Fn3025(m, b+72, b+80, ak, aj, ai, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	dA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	s = Fn3025(m, b+64, b+80, aO, aN, aM, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = s
	if s == 0 {
		goto a
	}
	c = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	dD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	t = Fn3025(m, b+56, b+80, bj, bi, bh, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	dE = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dF
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	dG = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	u = Fn3025(m, b+48, b+80, bN, bM, bL, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58]))) = u
	if u == 0 {
		goto a
	}
	d = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	dI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cb
	dJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = base.I64_rotl(dJ, int64(32))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	dK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dK
	v = Fn3025(m, b+40, b+80, ch, cg, cf, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	dM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dM
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	dN = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dN
	w = Fn3025(m, b+32, b+80, cM, cL, cK, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
	dP = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dP
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = da
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = de
	df = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	dQ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dQ
	x = Fn3025(m, b+24, b+80, dh, dg, df, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	dR = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dR
	dm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	y = Fn3025(m, b+16, b+80, dm, dn, do, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dr
	dS = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dS
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	z = Fn3025(m, b+8, b+80, ds, dt, du, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 224
	return n
c:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, v, bS, w, aj, Q, ak, R, al, S, am, T, an, U, ao int32
	var V, ap, bT, bU, W, aq, X, ar, Y, as, Z, at, aa, au, ab, av int32
	var x, bV, bW, bX, bY, bZ, aw, ac, ax, ad, b0, ay, az, ae, n, o int32
	var b1, b2, b3, b4, aA, b5, aB, aC, h, b6, b7, b8, c, b9, aD, ca int32
	var cb, aE, aF, aG, cc, af, cd, r, aH, aI, ce, cf, cg, aJ, i, ch int32
	var ci, ag, ah, aK, aL, aM, aN, p, aO, f, aP, cj, k, aQ, l, aR int32
	var aS, aT, aU, aV, aW, ck, aX, cl, aY, cm, cn, aZ, a0, a1, co, cp int32
	var cq, cr, a2, a3, a4, a5, a6, cs, a7, ct, a8, cu, cv, j, cw, a9 int32
	var cx, ba, cy, cz, g, bb, bc, s, d, cA, bd, cB, be, cC, cD, bf int32
	var bg, bh, bi, bj, bk, y, z, bl, bm, A, B, bn, bo, bp, bq, e int32
	var br, q, C, bs, bt, D, bu, bv, E, bw, bx, F, by, bz, G, bA int32
	var bB, H, bC, bD, t, I, cE, cF, cG, J, bE, bF, K, bG, bH, L int32
	var bI, bJ, N, bK, bL, O, bM, bN, P, bO, bP, bQ, u int32
	var ai, cH, cI, cJ int64
	_, _ = bX, cG
	bR = m.G0
	b = bR - 128
	m.G0 = b
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	v = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	cH = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto t
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24961
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, x+94797, b)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bQ = m.G1
	Fn3327(m, bQ+73319, 14, bQ+838)
	a = m.M
	u = 0
f:
	m.G0 = b + 128
	return u
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 24961
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, I+94797, b+32)
	a = m.M
	goto d
R:
	t = o + 2
	goto b
S:
	t = o + 3
	goto b
g:
	b5 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[89])))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aD == 0 {
		goto T
	}
	ca = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, aC)
	a = m.M
	aE = ca
U:
	aF = 0
	if aF <= aE {
		goto V
	}
	e = 22
a:
	br = m.G1
	Fn3327(m, br+73319, e, br+838)
	a = m.M
	q = aF
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		u = q
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		u = q
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	u = q
	goto f
A:
	aw = (2 - l2) & 3
	if aw == 0 {
		ae = l2
		goto W
	}
	ac = b + 96 + l2<<2
	ax = aw
	ad = l2
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b0 == 0 {
		t = ad
		goto b
	}
	ay = ad + 1
	az = ax + -1
	if az != 0 {
		ac = ac + 4
		ax = az
		ad = ay
		goto X
	}
	ae = ay
W:
	if uint32(l2+-3) < 3 {
		goto g
	}
	n = b + 96 + ae<<2
	o = ae
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b1 == 0 {
		t = o
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b2 != 0 {
		goto Z
	}
	t = o + 1
	goto b
O:
	bY = m.G1
	bZ = Fn3427(m, l3, aj, b+64, b+96, l2, w, bY+74495)
	a = m.M
	if bZ < 0 {
		goto d
	}
	goto A
t:
	if l2 != 6 {
		goto Q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	goto g
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	bT = m.G1
	bU = Fn3427(m, l3, aj, b+64, b+96, l2, w, bT+74495)
	a = m.M
	if bU < 0 {
		goto d
	}
	if 5 < uint32(l2) {
		goto g
	}
	goto A
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	goto u
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	goto v
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto w
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto x
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto y
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b3 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if b4 == 0 {
		goto S
	}
	aA = o + 4
	if aA != 6 {
		n = n + 16
		o = aA
		goto Y
	}
	goto g
T:
	cb = m.Env.PyObject_SetAttr(m, c, aB, aC)
	a = m.M
	aE = cb
	goto U
V:
	aG = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[90])))
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[91])))
	cd = *(*int32)(unsafe.Add(a, uint32(af)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cc, af, cd)
	a = m.M
	if r == 0 {
		goto am
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		i = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	i = r
B:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = m.G21
	if ch == ci {
		goto an
	}
	p = i
	aO = b + 64 | 4
	f = 0
	aP = -2147483648
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	cj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[92])))
	if k == 0 {
		goto ap
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
aq:
	l = m.Env.PyObject_Vectorcall(m, p, aO, aP, k)
	a = m.M
	if f == 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if l != 0 {
		goto ar
	}
	e = 24
	goto a
am:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto E
	}
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aI, cf)
	a = m.M
	if cg != 0 {
		goto as
	}
	e = 24
	goto a
E:
	aJ = Fn3330(m, af)
	a = m.M
	if aJ != 0 {
		i = aJ
		goto B
	}
	e = 24
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
at:
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
au:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	p = ag
	aO = b + 64
	f = ah
	aP = 1
	goto ao
G:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	e = bp
	goto a
H:
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		e = A
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		e = A
		goto a
	}
	bp = A
	bq = B
	goto G
I:
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		e = y
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		e = y
		goto a
	}
	bp = y
	bq = z
	goto G
J:
	if a5 == 0 {
		goto av
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
	d = h
c:
	cA = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[93])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if be == 0 {
		goto aw
	}
	cC = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, d)
	a = m.M
	bf = cC
ax:
	if 0 <= bf {
		goto ay
	}
	A = 29
	B = d
	goto H
ap:
	if f == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	y = 24
	z = p
	goto I
ar:
	ck = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[94])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aY == 0 {
		goto az
	}
	cm = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, l)
	a = m.M
	aZ = cm
aA:
	if 0 <= aZ {
		goto aB
	}
	A = 24
	B = l
	goto H
az:
	cn = m.Env.PyObject_SetAttr(m, c, aX, l)
	a = m.M
	aZ = cn
	goto aA
aB:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	co = m.G12
	if h == co {
		goto L
	}
	cp = m.G11
	if h == cp {
		goto L
	}
	cq = m.G5
	if h != cq {
		goto aC
	}
L:
	cr = m.G12
	a5 = base.B2i32(h == cr)
	goto J
aC:
	a2 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a2 {
		a5 = a2
		goto J
	}
	e = 29
	goto a
av:
	cs = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[95])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a8 == 0 {
		goto aD
	}
	cu = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	j = cu
aE:
	if j != 0 {
		goto aF
	}
	e = 29
	goto a
aD:
	cv = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	j = cv
	goto aE
aF:
	cw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[96])))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if ba == 0 {
		goto aG
	}
	cy = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, j, a9)
	a = m.M
	g = cy
aH:
	if g != 0 {
		goto aI
	}
	y = 29
	z = j
	goto I
aG:
	cz = m.Env.PyObject_GetAttr(m, j, a9)
	a = m.M
	g = cz
	goto aH
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		d = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
	goto c
aw:
	cD = m.Env.PyObject_SetAttr(m, c, bd, d)
	a = m.M
	bf = cD
	goto ax
ay:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto N
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		q = bi
		goto z
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	q = bk
	goto z
}
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bM, b, bN, O, P, ah, Q, bO, bP, n, E, bQ, bR, bS, F int32
	var ai, u, aj, G, ak, bT, al, am, j, bU, H, bV, bW, bX, an, ao int32
	var bY, ap, aq, ar, as, at, au, d, R, bZ, b0, g, S, T, av, aw int32
	var ax, U, b1, b2, ay, az, aA, b3, aB, b4, b5, aC, v, b6, b7, b8 int32
	var b9, aD, V, w, ca, cb, cc, cd, aE, aF, x, ce, cf, cg, ch, W int32
	var ci, X, aG, y, cj, ck, cl, cm, c, aH, I, cn, co, aI, aJ, Y int32
	var cp, cq, cr, cs, ct, aK, aL, cu, aM, cv, cw, aN, cx, aO, aP, cy int32
	var aQ, cz, cA, aR, aS, cB, Z, cC, z, aT, aU, cD, cE, cF, aV, h int32
	var cG, cH, aa, ab, aW, aX, aY, aZ, A, a0, q, a1, cI, o, a2, a3 int32
	var a4, a5, cJ, a6, cK, a7, cL, cM, a8, a9, ba, cN, bb, ac, cO, bc int32
	var cP, cQ, k, cR, bd, cS, be, cT, cU, bf, bg, bh, bi, cV, ad, cW int32
	var B, bj, bk, cX, cY, cZ, bl, i, c0, c1, ae, af, bm, bn, bo, bp int32
	var C, r, bq, br, J, bs, bt, bu, bv, bw, bx, by, bz, K, bA, bB int32
	var bC, e, f, bD, s, t, bE, bF, bG, bH, p, l, bI, bJ, L, bK int32
	var bL, D int32
	var c2, N int64
	_, _, _ = bS, bU, bX
	ag = 0
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bN = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == ag {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 49214
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 95378
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, H+94797, b)
	a = m.M
b:
	au = m.G1
	Fn5134(m, au+49204, 896, au+2003)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
c:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		D = l
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		D = l
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		D = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = l
	goto d
F:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw != 0 {
		goto G
	}
	e = R
	f = 910
a:
	bD = m.G1
	Fn5134(m, bD+49204, f, bD+2003)
	a = m.M
	s = e
	t = 0
l:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if s == 0 {
		p = d
		l = t
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		p = d
		l = t
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		p = d
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = d
	l = t
	goto c
e:
	av = m.G1
	Fn5134(m, av+49204, S, av+2003)
	a = m.M
	p = T
	l = 0
	goto c
n:
	R = 0
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[100])))
	g = Fn5116(m, b0, R, R)
	a = m.M
	if g != 0 {
		goto F
	}
	S = 908
	T = d
	goto e
o:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+152))
	ap = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if ap != 0 {
		d = ap
		goto n
	}
	aq = 896
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		S = aq
		T = ar
		goto e
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	S = aq
	T = at
	goto e
H:
	if n == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
f:
	aj = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[98])))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[99])))
	if ak < 1 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bT != 36 {
		goto o
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[99]))) = am
	j = *(*int32)(unsafe.Add(a, uint32(al+855796+am<<2)+2868))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	N = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(j))) = N
	bU = m.Env.PyObject_Init(m, j, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	d = j
	goto n
i:
	if l2 != 1 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	u = F
	goto f
j:
	Q = 0
	bO = m.G1
	bP = Fn5294(m, l3, l1+l2<<2, b+64, Q, b+60, l2, O, bO+49214, Q)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bP < Q {
		goto H
	}
	if l2 != 0 {
		u = n
		goto f
	}
	if n != 0 {
		u = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 49214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 95378
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+94797, b+32)
	a = m.M
	goto b
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
K:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ay = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483647), U)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ay == 0 {
		e = U
		f = 911
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ay
	b3 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aB {
		goto L
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aB + 1
L:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b5
	aC = 0
	v = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	aD = Fn5118(m, v+716648, aC, b6, d, b7, b8, b9)
	a = m.M
	if aD == 0 {
		e = aC
		f = 914
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	V = 0
	w = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106])))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
	aE = Fn5118(m, w+716664, V, ca, V, cb, cc, cd)
	a = m.M
	if aE == 0 {
		e = V
		f = 937
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	aF = 0
	x = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108])))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103])))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	W = Fn5118(m, x+716680, aF, ce, d, cf, cg, ch)
	a = m.M
	if W == 0 {
		e = aF
		f = 943
		goto a
	}
	ci = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = X
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W
	y = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103])))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	c = Fn5118(m, y+716696, 0, cj, d, ck, cl, cm)
	a = m.M
	if c == 0 {
		e = 0
		f = 999
		goto a
	}
	aH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[113])))
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[114])))
	co = m.Env.PyObject_GetOptionalAttr(m, u, cn, b+64)
	a = m.M
	if co != 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aI {
		Y = I
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aI + 1
	Y = I
q:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[115])))
	cs = m.Env.PyDict_SetItem(m, cq, cr, u)
	a = m.M
	if 0 <= cs {
		goto O
	}
	e = c
	f = 1006
	goto a
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ != 0 {
		Y = aJ
		goto q
	}
	e = c
	f = 1005
	goto a
O:
	ct = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[116])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if aM == 0 {
		goto P
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, aL)
	a = m.M
	aN = cv
Q:
	if 0 <= aN {
		goto R
	}
	e = c
	f = 1007
	goto a
P:
	cw = m.Env.PyObject_SetAttr(m, c, aK, aL)
	a = m.M
	aN = cw
	goto Q
R:
	cx = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[117])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if aQ == 0 {
		goto S
	}
	cz = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, aP)
	a = m.M
	aR = cz
T:
	if 0 <= aR {
		goto U
	}
	e = c
	f = 1008
	goto a
S:
	cA = m.Env.PyObject_SetAttr(m, c, aO, aP)
	a = m.M
	aR = cA
	goto T
U:
	aS = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[104])))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[118])))
	cC = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cB, Z, cC)
	a = m.M
	if z == 0 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		h = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	h = z
r:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cH = m.G21
	if cG == cH {
		goto W
	}
	A = h
	a0 = b + 68
	q = 0
	a1 = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	o = Fn5122(m, A, a0, a1)
	a = m.M
	if q == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if o != 0 {
		goto Y
	}
	e = c
	f = 1009
	goto a
V:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto t
	}
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aU, cE)
	a = m.M
	if cF != 0 {
		goto Z
	}
	e = c
	f = 1009
	goto a
t:
	aV = Fn5132(m, Z)
	a = m.M
	if aV != 0 {
		h = aV
		goto r
	}
	e = c
	f = 1009
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
W:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aW {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + 1
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	A = aa
	a0 = b + 64
	q = ab
	a1 = 2
	goto X
Y:
	cJ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[119])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if a7 == 0 {
		goto ac
	}
	cL = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, o)
	a = m.M
	a8 = cL
ad:
	if 0 <= a8 {
		goto ae
	}
	bz = 1009
	K = o
af:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	bC = m.G1
	Fn5134(m, bC+49204, bz, bC+2003)
	a = m.M
	s = c
	t = 0
	goto l
ac:
	cM = m.Env.PyObject_SetAttr(m, c, a6, o)
	a = m.M
	a8 = cM
	goto ad
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	cN = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[120])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bc == 0 {
		goto ag
	}
	cP = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ac, bb)
	a = m.M
	k = cP
ah:
	if k != 0 {
		goto ai
	}
	e = c
	f = 1010
	goto a
ag:
	cQ = m.Env.PyObject_GetAttr(m, ac, bb)
	a = m.M
	k = cQ
	goto ah
ai:
	cR = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[121])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if be == 0 {
		goto aj
	}
	cT = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, k)
	a = m.M
	bf = cT
ak:
	if 0 <= bf {
		goto al
	}
	bz = 1010
	K = k
	goto af
aj:
	cU = m.Env.PyObject_SetAttr(m, c, bd, k)
	a = m.M
	bf = cU
	goto ak
al:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bi = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[104])))
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[122])))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ad, cW)
	a = m.M
	if B == 0 {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		i = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bj + 1
	i = B
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G21
	if c0 == c1 {
		goto an
	}
	C = i
	r = 0
	bq = b + 68
	br = -2147483646
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	J = Fn5122(m, C, bq, br)
	a = m.M
	if r == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if J != 0 {
		goto ap
	}
	e = c
	f = 1011
	goto a
am:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto A
	}
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bk, cY)
	a = m.M
	if cZ != 0 {
		goto aq
	}
	e = c
	f = 1011
	goto a
A:
	bl = Fn5132(m, ad)
	a = m.M
	if bl != 0 {
		i = bl
		goto y
	}
	e = c
	f = 1011
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
an:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bm {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bm + 1
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + 1
as:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	C = ae
	r = af
	bq = b + 64
	br = 3
	goto ao
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
at:
	s = c
	t = c
	goto l
}
func Fn5417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, bO, b, e, am, an, bP, bQ, bR, bS, ao, ap, bT, R, bU, t int32
	var aq, ar, bV, bW, bX, as, S, g, bY, bZ, C, D, at, au, av, aw int32
	var u, ax, r, ay, az, c, aA, aB, aC, aD, aE, T, aF, aG, aH, U int32
	var aI, aJ, b0, b1, b2, aK, h, aL, b3, b4, b5, aM, V, b6, b7, v int32
	var aN, aO, aP, aQ, aR, aS, E, aT, aU, j, w, b8, W, k, b9, aV int32
	var X, aW, Y, aX, ca, l, n, o, x, aY, cb, cc, cd, aZ, a0, a1 int32
	var a2, ce, cf, cg, ch, p, a3, a4, a5, a6, a7, a8, a9, s, ci, cj int32
	var ck, cl, cm, ba, y, Z, bb, cn, co, cp, cq, cr, cs, ct, aa, F int32
	var cu, cv, cw, cx, bc, cy, cz, cA, ab, ac, cB, f, cC, bd, cD, cE int32
	var cF, cG, cH, ad, ae, be, bf, bg, bh, bi, bj, z, af, cI, bk, bl int32
	var bm, ag, bn, bo, cJ, cK, cL, cM, ah, cN, cO, cP, cQ, cR, G, bp int32
	var bq, cS, cT, cU, br, cV, bs, ai, aj, ak, H, q, I, J, K, bt int32
	var bu, L, bv, bw, N, bx, by, O, bz, bA, P, bB, bC, Q, bD, bE int32
	var bF, bG, bH, cW, al, cX, cY, i, bI, bJ, A, B, bK, bL, bM, bN int32
	_, _, _, _, _, _, _ = bR, b2, b5, cd, cp, cF, cU
	d = 0
	bO = m.G0
	b = bO - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if am != 0 {
		goto D
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 43819
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, an+55760, b)
	a = m.M
	aF = 0
	aG = 922
E:
	aH = 0
	H = aH
	q = aF
	I = aG
	J = aH
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if K == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if L == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if P == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bH = m.G1
	Fn5134(m, bH+49229, I, bH+2003)
	a = m.M
	bJ = 0
	A = H
	B = J
F:
	if A == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	m.G0 = b + 160
	return bJ
b:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bI + 1
G:
	bJ = i
	A = j
	B = i
	goto F
H:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn5093(m, cW)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	cX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5093(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	cY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn5093(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	Fn5125(m, w, n, l, o)
	a = m.M
	i = G
	goto b
a:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	W = b8
I:
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	if k == 0 {
		goto J
	}
	b9 = m.G5
	if k != b9 {
		goto K
	}
J:
	aV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aV != 0 {
		W = aV
		goto I
	}
	X = 0
	l = X
	n = X
	o = X
L:
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if x != 0 {
		goto M
	}
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY + 58832
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, aY+55760, b+64)
	a = m.M
N:
	s = 0
	Fn5093(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = s
	ci = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn5093(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	cj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5093(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	ck = m.G46
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = Fn5124(m, w, cl)
	a = m.M
	if cm != 0 {
		goto O
	}
	ai = s
	aj = 928
	ak = 0
p:
	Fn5125(m, w, n, l, o)
	a = m.M
	H = j
	q = ai
	I = aj
	J = ak
	goto c
P:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aI != 0 {
		goto Q
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 43819
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aJ+55760, b+80)
	a = m.M
R:
	H = c
	q = U
	I = 924
	J = 0
	goto c
D:
	bS = m.G5
	if am == bS {
		j = d
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[104])))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[123])))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bT, R, bU)
	a = m.M
	if t == ao {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	g = t
U:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G21
	if bY == bZ {
		goto V
	}
	u = g
	ax = b + 116
	r = 0
	ay = -2147483648
W:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	c = Fn5122(m, u, ax, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	if r == az {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if c != 0 {
		goto P
	}
	T = aC
r:
	aF = T
	aG = 923
	goto E
S:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto s
	}
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, ar, bW)
	a = m.M
	if bX != 0 {
		goto X
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	T = as
	goto r
s:
	S = Fn5132(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	if S != 0 {
		g = S
		goto U
	}
	T = 0
	goto r
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
V:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
Y:
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = D
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	u = D
	ax = b + 112
	r = C
	ay = 1
	goto W
aa:
	if aK == 0 {
		j = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h != 0 {
		goto ab
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL + 58832
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aL+55760, b+96)
	a = m.M
	aP = U
ac:
	H = c
	q = aP
	I = 925
	J = 0
	goto c
Q:
	aK = Fn5407(m, aI, c)
	a = m.M
	if 0 <= aK {
		goto aa
	}
	goto R
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
ae:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if E == 0 {
		j = c
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		j = c
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		j = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = c
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
af:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	v = m.Env.PyObject_VectorcallMethod(m, b7, b+112, int32(-2147483647), V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if v != 0 {
		goto ad
	}
	aP = V
	goto ac
K:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
ah:
	ca = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	n = Y
	o = ca
	goto L
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto w
	}
	ce = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, x, l1)
	a = m.M
	p = ce
x:
	if p == 0 {
		goto N
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	if n == a3 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if o == 0 {
		i = p
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		i = p
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
	goto b
w:
	if a0 == 0 {
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if cf != 0 {
		cg = Fn5325(m, x, l1)
		a = m.M
		p = cg
		goto x
	}
ai:
	ch = Fn5326(m, x, l1)
	a = m.M
	p = ch
	goto x
O:
	ba = m.G1
	Fn5134(m, ba+49229, 928, ba+2003)
	a = m.M
	Fn5345(m, w, b+156, b+148, b+152)
	a = m.M
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5123(m, y, b+144, b+140, b+136)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if Z != 0 {
		goto aj
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb + 224
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, bb+55760, b+48)
	a = m.M
y:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5093(m, cx)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	cy = m.G46
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = Fn5124(m, y, cz)
	a = m.M
	if cA != 0 {
		goto ak
	}
	ag = 931
z:
	bn = 0
	bo = ag
al:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5125(m, y, cJ, cK, cL)
	a = m.M
	ai = bn
	aj = bo
	ak = bc
	goto p
A:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bp != 0 {
		goto am
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq + 58832
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bq+55760, b+32)
	a = m.M
	bs = s
an:
	ai = bs
	aj = 934
	ak = G
	goto p
aj:
	cq = m.G5
	if Z == cq {
		cr = m.G1
		cs = m.G10
		ct = *(*int32)(unsafe.Add(a, uint32(cs)))
		m.Env.PyErr_SetString(m, ct, cr+58113)
		a = m.M
		goto y
	}
	aa = Fn5418(m, Z, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	if aa == 0 {
		goto y
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	cu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn5093(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	cv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn5093(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5093(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	G = aa
	goto A
ao:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5093(m, cM)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	cN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5093(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5093(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	cP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5125(m, y, cP, cQ, cR)
	a = m.M
	G = bk
	goto A
ak:
	ab = m.G1
	Fn5134(m, ab+49229, 931, ab+2003)
	a = m.M
	Fn5345(m, y, b+132, b+128, b+124)
	a = m.M
	ac = 933
	cB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[124])))
	f = Fn5119(m, cB)
	a = m.M
	if f == 0 {
		ag = ac
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cC == 0 {
		bd = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 224
		cD = m.G16
		cE = *(*int32)(unsafe.Add(a, uint32(cD)))
		cF = m.Env.PyErr_Format(m, cE, bd+55760, b+16)
		a = m.M
		bn = f
		bo = ac
		goto al
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cH = m.G21
	if cG == cH {
		goto ap
	}
	bi = -2147483646
	bj = b + 116
	z = f
	af = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	cI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	bk = Fn5122(m, z, bj, bi)
	a = m.M
	Fn5093(m, af)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if bk != 0 {
		goto ao
	}
	ag = ac
	goto z
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
as:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bi = 3
	bj = b + 112
	z = ad
	af = ae
	goto aq
am:
	br = 0
	cV = m.Env.PyObject_SetItem(m, bp, l1, G)
	a = m.M
	if br <= cV {
		goto H
	}
	bs = br
	goto an
}
func Fn6086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, L, bQ, z, ad, N, ae, O, af, P, ag, Q, ah, bR, bS int32
	var R, ai, S, aj, T, ak, U, al, A, bT, bU, bV, bW, bX, am, an int32
	var V, ao, W, bY, ap, aq, X, o, p, bZ, b0, b1, b2, ar, as, at int32
	var b3, b4, b5, c, b6, Y, b7, s, au, av, b8, b9, ca, aw, e, cb int32
	var ax, cc, ay, cd, ce, g, B, az, cf, cg, Z, aa, aA, aB, aC, aD int32
	var aE, q, f, aF, ch, l, aG, n, aH, aI, aJ, aK, aL, aM, ci, aN int32
	var cj, aO, ck, cl, aP, aQ, aR, cm, aS, cn, aT, co, cp, cq, cr, aU int32
	var aV, cs, aW, ct, aX, cu, cv, cw, cx, aY, cy, aZ, cz, a0, cA, cB int32
	var h, cC, a1, cD, a2, cE, cF, j, a3, a4, cG, a5, cH, a6, cI, cJ int32
	var a7, a8, a9, cK, ba, cL, bb, cM, cN, i, cO, bc, cP, bd, cQ, cR int32
	var k, be, bf, cS, bg, cT, bh, cU, cV, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, t, u, bs, bt, v, w, bu, bv, ab, ac, d, bw, r int32
	var C, bx, by, D, bz, bA, E, bB, bC, F, bD, bE, x, G, cW, cX int32
	var cY, H, bF, bG, I, bH, bI, J, bJ, bK, K, bL, bM, bN, y int32
	var bO, cZ, c0 int64
	_, _ = bV, cY
	bP = m.G0
	b = bP - 112
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	L = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 66831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24961
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+94797, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bN = m.G1
	Fn5971(m, bN+66821, 125, bN+3376)
	a = m.M
	y = 0
e:
	m.G0 = b + 112
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 66831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24961
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, G+94797, b+32)
	a = m.M
	goto c
L:
	x = p + 2
	goto b
M:
	x = p + 3
	goto b
f:
	at = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[128])))
	Y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[129])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Y, b7)
	a = m.M
	if s == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	e = s
v:
	cb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[130])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ay == 0 {
		goto O
	}
	cd = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	g = cd
P:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < B {
		goto w
	}
	az = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G21
	if cf == cg {
		goto R
	}
	aE = b + 64 | 4
	q = g
	f = 0
	aF = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[131])))
	if l == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
U:
	n = m.Env.PyObject_Vectorcall(m, q, aE, aF, l)
	a = m.M
	if f == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if n != 0 {
		goto V
	}
	d = 126
a:
	bw = m.G1
	Fn5971(m, bw+66821, d, bw+3376)
	a = m.M
	r = 0
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		y = r
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		y = r
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		y = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = r
	goto e
A:
	am = 0
	an = (am - l2) & 3
	if an == am {
		X = l2
		goto W
	}
	V = b + 96 + l2<<2
	ao = an
	W = l2
X:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if bY == 0 {
		x = W
		goto b
	}
	ap = W + 1
	aq = ao + -1
	if aq != 0 {
		V = V + 4
		ao = aq
		W = ap
		goto X
	}
	X = ap
W:
	if uint32(l2+-1) < 3 {
		goto f
	}
	o = b + 96 + X<<2
	p = X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if bZ == 0 {
		x = p
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b0 != 0 {
		goto Z
	}
	x = p + 1
	goto b
I:
	bW = m.G1
	bX = Fn6072(m, l3, ad, b+64, b+96, l2, z, bW+66831)
	a = m.M
	if bX < 0 {
		goto c
	}
	goto A
r:
	if l2 != 4 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bR = m.G1
	bS = Fn6072(m, l3, ad, b+64, b+96, l2, z, bR+66831)
	a = m.M
	if bS < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto A
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto t
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto u
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b1 == 0 {
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b2 == 0 {
		goto M
	}
	ar = 4
	as = p + ar
	if as != ar {
		o = o + 16
		p = as
		goto Y
	}
	goto f
N:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto B
	}
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, av, b9)
	a = m.M
	if ca != 0 {
		goto ai
	}
	d = 126
	goto a
B:
	aw = Fn5983(m, Y)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	d = 126
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
O:
	ce = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	g = ce
	goto P
n:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	goto a
o:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		d = w
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		d = w
		goto a
	}
	ab = v
	ac = w
	goto n
p:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		d = u
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt == 0 {
		ab = t
		ac = u
		goto n
	}
	d = u
	goto a
Q:
	if B <= 1073741823 {
		goto aj
	}
	d = 126
	goto a
R:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
al:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aE = b + 64
	q = Z
	f = aa
	aF = 3
	goto S
T:
	if f == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	t = q
	u = 126
	goto p
V:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[132])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aO == 0 {
		goto am
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, n)
	a = m.M
	aP = ck
an:
	if 0 <= aP {
		goto ao
	}
	v = n
	w = 126
	goto o
am:
	cl = m.Env.PyObject_SetAttr(m, c, aN, n)
	a = m.M
	aP = cl
	goto an
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[133])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aT == 0 {
		goto ap
	}
	co = m.G5
	cp = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, co)
	a = m.M
	aU = cp
aq:
	aV = 127
	if aU < 0 {
		d = aV
		goto a
	}
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[134])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if aX == 0 {
		goto ar
	}
	cu = m.G5
	cv = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, cu)
	a = m.M
	aY = cv
as:
	if aY < 0 {
		d = aV
		goto a
	}
	cy = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[132])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a0 == 0 {
		goto at
	}
	cA = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	h = cA
au:
	if h != 0 {
		goto av
	}
	d = 128
	goto a
ap:
	cq = m.G5
	cr = m.Env.PyObject_SetAttr(m, c, aS, cq)
	a = m.M
	aU = cr
	goto aq
ar:
	cw = m.G5
	cx = m.Env.PyObject_SetAttr(m, c, aW, cw)
	a = m.M
	aY = cx
	goto as
at:
	cB = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	h = cB
	goto au
av:
	cC = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[135])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a2 == 0 {
		goto aw
	}
	cE = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	j = cE
ax:
	if j != 0 {
		goto ay
	}
	v = h
	w = 128
	goto o
aw:
	cF = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	j = cF
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cG = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[135])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if a6 == 0 {
		goto az
	}
	cI = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, j)
	a = m.M
	a7 = cI
aA:
	if 0 <= a7 {
		goto aB
	}
	t = j
	u = 128
	goto p
az:
	cJ = m.Env.PyObject_SetAttr(m, c, a5, j)
	a = m.M
	a7 = cJ
	goto aA
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cK = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[132])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bb == 0 {
		goto aC
	}
	cM = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	i = cM
aD:
	if i != 0 {
		goto aE
	}
	d = 129
	goto a
aC:
	cN = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	i = cN
	goto aD
aE:
	cO = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[136])))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bd == 0 {
		goto aF
	}
	cQ = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, i, bc)
	a = m.M
	k = cQ
aG:
	if k != 0 {
		goto aH
	}
	t = i
	u = 129
	goto p
aF:
	cR = m.Env.PyObject_GetAttr(m, i, bc)
	a = m.M
	k = cR
	goto aG
aH:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[136])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bh == 0 {
		goto aI
	}
	cU = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, k)
	a = m.M
	bi = cU
aJ:
	if 0 <= bi {
		goto aK
	}
	v = k
	w = 129
	goto o
aI:
	cV = m.Env.PyObject_SetAttr(m, c, bg, k)
	a = m.M
	bi = cV
	goto aJ
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		r = bl
		goto z
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	r = bn
	goto z
aj:
	bq = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	br = 126
	if bq != 0 {
		d = br
		goto a
	}
	ab = e
	ac = br
	goto n
}
func Fn6087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, L, bQ, z, ad, N, ae, O, af, P, ag, Q, ah, bR, bS int32
	var R, ai, S, aj, T, ak, U, al, A, bT, bU, bV, bW, bX, am, an int32
	var V, ao, W, bY, ap, aq, X, o, p, bZ, b0, b1, b2, ar, as, at int32
	var b3, b4, b5, c, b6, Y, b7, s, au, av, b8, b9, ca, aw, e, cb int32
	var ax, cc, ay, cd, ce, g, B, az, cf, cg, Z, aa, aA, aB, aC, aD int32
	var aE, q, f, aF, ch, l, aG, n, aH, aI, aJ, aK, aL, aM, ci, aN int32
	var cj, aO, ck, cl, aP, aQ, aR, cm, aS, cn, aT, co, cp, cq, cr, aU int32
	var aV, cs, aW, ct, aX, cu, cv, cw, cx, aY, cy, aZ, cz, a0, cA, cB int32
	var h, cC, a1, cD, a2, cE, cF, j, a3, a4, cG, a5, cH, a6, cI, cJ int32
	var a7, a8, a9, cK, ba, cL, bb, cM, cN, i, cO, bc, cP, bd, cQ, cR int32
	var k, be, bf, cS, bg, cT, bh, cU, cV, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, t, u, bs, bt, v, w, bu, bv, ab, ac, d, bw, r int32
	var C, bx, by, D, bz, bA, E, bB, bC, F, bD, bE, x, G, cW, cX int32
	var cY, H, bF, bG, I, bH, bI, J, bJ, bK, K, bL, bM, bN, y int32
	var bO, cZ, c0 int64
	_, _ = bV, cY
	bP = m.G0
	b = bP - 112
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	L = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 66802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24961
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+94797, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bN = m.G1
	Fn5971(m, bN+66792, 133, bN+3376)
	a = m.M
	y = 0
e:
	m.G0 = b + 112
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 66802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24961
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, G+94797, b+32)
	a = m.M
	goto c
L:
	x = p + 2
	goto b
M:
	x = p + 3
	goto b
f:
	at = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[128])))
	Y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[132])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Y, b7)
	a = m.M
	if s == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	e = s
v:
	cb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[137])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ay == 0 {
		goto O
	}
	cd = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	g = cd
P:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < B {
		goto w
	}
	az = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G21
	if cf == cg {
		goto R
	}
	aE = b + 64 | 4
	q = g
	f = 0
	aF = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[131])))
	if l == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
U:
	n = m.Env.PyObject_Vectorcall(m, q, aE, aF, l)
	a = m.M
	if f == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if n != 0 {
		goto V
	}
	d = 134
a:
	bw = m.G1
	Fn5971(m, bw+66792, d, bw+3376)
	a = m.M
	r = 0
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		y = r
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		y = r
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		y = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = r
	goto e
A:
	am = 0
	an = (am - l2) & 3
	if an == am {
		X = l2
		goto W
	}
	V = b + 96 + l2<<2
	ao = an
	W = l2
X:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if bY == 0 {
		x = W
		goto b
	}
	ap = W + 1
	aq = ao + -1
	if aq != 0 {
		V = V + 4
		ao = aq
		W = ap
		goto X
	}
	X = ap
W:
	if uint32(l2+-1) < 3 {
		goto f
	}
	o = b + 96 + X<<2
	p = X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if bZ == 0 {
		x = p
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b0 != 0 {
		goto Z
	}
	x = p + 1
	goto b
I:
	bW = m.G1
	bX = Fn6072(m, l3, ad, b+64, b+96, l2, z, bW+66802)
	a = m.M
	if bX < 0 {
		goto c
	}
	goto A
r:
	if l2 != 4 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bR = m.G1
	bS = Fn6072(m, l3, ad, b+64, b+96, l2, z, bR+66802)
	a = m.M
	if bS < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto A
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto t
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto u
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b1 == 0 {
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b2 == 0 {
		goto M
	}
	ar = 4
	as = p + ar
	if as != ar {
		o = o + 16
		p = as
		goto Y
	}
	goto f
N:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto B
	}
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, av, b9)
	a = m.M
	if ca != 0 {
		goto ai
	}
	d = 134
	goto a
B:
	aw = Fn5983(m, Y)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	d = 134
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
O:
	ce = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	g = ce
	goto P
n:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	goto a
o:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		d = w
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		d = w
		goto a
	}
	ab = v
	ac = w
	goto n
p:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		d = u
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt == 0 {
		ab = t
		ac = u
		goto n
	}
	d = u
	goto a
Q:
	if B <= 1073741823 {
		goto aj
	}
	d = 134
	goto a
R:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
al:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aE = b + 64
	q = Z
	f = aa
	aF = 3
	goto S
T:
	if f == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	t = q
	u = 134
	goto p
V:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[132])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aO == 0 {
		goto am
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, n)
	a = m.M
	aP = ck
an:
	if 0 <= aP {
		goto ao
	}
	v = n
	w = 134
	goto o
am:
	cl = m.Env.PyObject_SetAttr(m, c, aN, n)
	a = m.M
	aP = cl
	goto an
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[133])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aT == 0 {
		goto ap
	}
	co = m.G5
	cp = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, co)
	a = m.M
	aU = cp
aq:
	aV = 135
	if aU < 0 {
		d = aV
		goto a
	}
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[134])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if aX == 0 {
		goto ar
	}
	cu = m.G5
	cv = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, cu)
	a = m.M
	aY = cv
as:
	if aY < 0 {
		d = aV
		goto a
	}
	cy = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[132])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a0 == 0 {
		goto at
	}
	cA = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	h = cA
au:
	if h != 0 {
		goto av
	}
	d = 136
	goto a
ap:
	cq = m.G5
	cr = m.Env.PyObject_SetAttr(m, c, aS, cq)
	a = m.M
	aU = cr
	goto aq
ar:
	cw = m.G5
	cx = m.Env.PyObject_SetAttr(m, c, aW, cw)
	a = m.M
	aY = cx
	goto as
at:
	cB = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	h = cB
	goto au
av:
	cC = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[135])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a2 == 0 {
		goto aw
	}
	cE = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	j = cE
ax:
	if j != 0 {
		goto ay
	}
	v = h
	w = 136
	goto o
aw:
	cF = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	j = cF
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cG = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[135])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if a6 == 0 {
		goto az
	}
	cI = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, j)
	a = m.M
	a7 = cI
aA:
	if 0 <= a7 {
		goto aB
	}
	t = j
	u = 136
	goto p
az:
	cJ = m.Env.PyObject_SetAttr(m, c, a5, j)
	a = m.M
	a7 = cJ
	goto aA
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cK = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[132])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bb == 0 {
		goto aC
	}
	cM = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	i = cM
aD:
	if i != 0 {
		goto aE
	}
	d = 137
	goto a
aC:
	cN = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	i = cN
	goto aD
aE:
	cO = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[136])))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bd == 0 {
		goto aF
	}
	cQ = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, i, bc)
	a = m.M
	k = cQ
aG:
	if k != 0 {
		goto aH
	}
	t = i
	u = 137
	goto p
aF:
	cR = m.Env.PyObject_GetAttr(m, i, bc)
	a = m.M
	k = cR
	goto aG
aH:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[136])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bh == 0 {
		goto aI
	}
	cU = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, k)
	a = m.M
	bi = cU
aJ:
	if 0 <= bi {
		goto aK
	}
	v = k
	w = 137
	goto o
aI:
	cV = m.Env.PyObject_SetAttr(m, c, bg, k)
	a = m.M
	bi = cV
	goto aJ
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		r = bl
		goto z
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	r = bn
	goto z
aj:
	bq = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	br = 134
	if bq != 0 {
		d = br
		goto a
	}
	ab = e
	ac = br
	goto n
}
func Fn6093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, bx, b, by, C, D, K, bz, bA, q, w, bB, bC, bD, x, L int32
	var d, bE, N, bF, O, bG, y, bH, bI, bJ, P, Q, bK, e, R, bL int32
	var S, bM, T, bN, bO, u, bP, bQ, c, U, V, W, X, Y, Z, bR int32
	var aa, bS, ab, bT, bU, k, bV, ac, bW, ad, bX, bY, ae, af, ag, bZ int32
	var ah, b0, ai, b1, b2, l, b3, aj, b4, ak, b5, b6, al, am, an, b7 int32
	var ao, b8, ap, b9, ca, g, cb, cc, cd, ce, aq, ar, E, as, at, au int32
	var av, aw, ax, ay, az, cf, z, cg, aA, ch, ci, h, aB, aC, aD, cj int32
	var ck, r, aE, F, aF, aG, aH, cl, aI, cm, aJ, cn, co, aK, aL, aM int32
	var cp, aN, cq, aO, cr, cs, ct, cu, aP, aQ, cv, aR, cw, aS, cx, cy int32
	var cz, cA, aT, cB, aU, cC, cD, cE, cF, aV, cG, aW, cH, aX, cI, cJ int32
	var i, aY, aZ, a0, cK, cL, s, a1, G, a2, a3, a4, cM, a5, cN, a6 int32
	var cO, cP, a7, a8, a9, cQ, ba, cR, bb, cS, cT, j, bc, bd, be, cU int32
	var cV, t, bf, H, bg, bh, bi, cW, bj, cX, bk, cY, cZ, bl, bm, bn int32
	var bo, bp, n, o, bq, br, f, bs, c0, I, A, bt, p, B, bu, bv int32
	var bw, v int32
	var c1 int64
	_, _ = bD, bJ
	J = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	by = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	if l3 == J {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 95378
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, y+94797, b)
	a = m.M
b:
	bw = m.G1
	Fn5971(m, bw+823, 173, bw+3376)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
n:
	if e == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
C:
	bL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[139])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if T == 0 {
		goto D
	}
	bN = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	u = bN
E:
	if u == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		goto o
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[135])))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ab == 0 {
		goto G
	}
	bT = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	k = bT
H:
	if k != 0 {
		goto I
	}
	f = 180
a:
	bs = m.G1
	Fn5971(m, bs+823, f, bs+3376)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	I = c0
	A = 0
J:
	if 1073741823 < I {
		p = A
		goto e
	}
	bt = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		p = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = A
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = p
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		v = p
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = p
	goto d
K:
	bK = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	e = bK
	goto n
L:
	if q == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
g:
	bE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[139])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if O == 0 {
		goto K
	}
	bG = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	e = bG
	goto n
l:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	d = x
	goto g
m:
	bz = m.G1
	bA = Fn6072(m, l3, l1+l2<<2, b+56, b+52, l2, C, bz+833)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < 0 {
		goto L
	}
	if l2 != 0 {
		d = q
		goto g
	}
	if q != 0 {
		d = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 95378
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, w+94797, b+32)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
c:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		f = o
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = o
	goto a
s:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cf = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[132])))
	if ax == 0 {
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aA == 0 {
		goto P
	}
	ch = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	h = ch
Q:
	aB = 183
	if h == 0 {
		f = aB
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
R:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	r = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto h
	}
	F = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		aG = F
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF
S:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if r == 0 {
		f = aB
		goto a
	}
	cl = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[132])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aJ == 0 {
		goto T
	}
	cn = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, r)
	a = m.M
	aK = cn
U:
	if 0 <= aK {
		goto V
	}
	n = r
	o = 183
	goto c
u:
	p = 0
	goto e
o:
	aw = m.G1
	Fn5971(m, aw+823, 179, aw+3376)
	a = m.M
	goto u
D:
	bO = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	u = bO
	goto E
F:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto i
	}
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		at = E
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as
W:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	av = m.G1
	Fn5971(m, av+823, 179, av+3376)
	a = m.M
	goto u
G:
	bU = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	k = bU
	goto H
I:
	bV = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[135])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if ad == 0 {
		goto X
	}
	bX = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, k)
	a = m.M
	ae = bX
Y:
	if 0 <= ae {
		goto Z
	}
	n = k
	o = 180
	goto c
X:
	bY = m.Env.PyObject_SetAttr(m, c, ac, k)
	a = m.M
	ae = bY
	goto Y
Z:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	bZ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[136])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ai == 0 {
		goto aa
	}
	b1 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	l = b1
ab:
	if l != 0 {
		goto ac
	}
	f = 181
	goto a
aa:
	b2 = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	l = b2
	goto ab
ac:
	b3 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[136])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if ak == 0 {
		goto ad
	}
	b5 = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, l)
	a = m.M
	al = b5
ae:
	if 0 <= al {
		goto af
	}
	n = l
	o = 181
	goto c
ad:
	b6 = m.Env.PyObject_SetAttr(m, c, aj, l)
	a = m.M
	al = b6
	goto ae
af:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	b7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[132])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if ap == 0 {
		goto ag
	}
	b9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	g = b9
ah:
	if g != 0 {
		goto ai
	}
	f = 182
	goto a
ag:
	ca = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	g = ca
	goto ah
ai:
	cb = m.G12
	if g == cb {
		goto x
	}
	cc = m.G11
	if g == cc {
		goto x
	}
	cd = m.G5
	if g != cd {
		goto aj
	}
x:
	ce = m.G12
	ax = base.B2i32(g == ce)
	goto s
aj:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ax = aq
		goto s
	}
	n = g
	o = 182
	goto c
f:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo <= 1073741823 {
		goto ak
	}
	p = c
	goto e
O:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if aU == 0 {
		goto al
	}
	cC = m.G5
	cD = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, z, cC)
	a = m.M
	aV = cD
am:
	if 0 <= aV {
		goto an
	}
	f = 186
	goto a
P:
	ci = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	h = ci
	goto Q
T:
	co = m.Env.PyObject_SetAttr(m, c, aI, r)
	a = m.M
	aK = co
	goto U
V:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cp = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[133])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if aO == 0 {
		goto ao
	}
	cr = m.G5
	cs = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, cr)
	a = m.M
	aP = cs
ap:
	aQ = 184
	if aP < 0 {
		f = aQ
		goto a
	}
	cv = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[134])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aS == 0 {
		goto aq
	}
	cx = m.G5
	cy = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, cx)
	a = m.M
	aT = cy
ar:
	if 0 <= aT {
		goto f
	}
	f = aQ
	goto a
ao:
	ct = m.G5
	cu = m.Env.PyObject_SetAttr(m, c, aN, ct)
	a = m.M
	aP = cu
	goto ap
aq:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, c, aR, cz)
	a = m.M
	aT = cA
	goto ar
al:
	cE = m.G5
	cF = m.Env.PyObject_SetAttr(m, c, z, cE)
	a = m.M
	aV = cF
	goto am
an:
	cG = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[133])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aX == 0 {
		goto as
	}
	cI = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	i = cI
at:
	aY = 187
	if i == 0 {
		f = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ + 1
au:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	s = m.Env.PyObject_VectorcallMethod(m, cL, b+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto j
	}
	G = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		a3 = G
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2
av:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if s == 0 {
		f = aY
		goto a
	}
	cM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[133])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a6 == 0 {
		goto aw
	}
	cO = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, s)
	a = m.M
	a7 = cO
ax:
	if 0 <= a7 {
		goto ay
	}
	n = s
	o = 187
	goto c
as:
	cJ = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	i = cJ
	goto at
aw:
	cP = m.Env.PyObject_SetAttr(m, c, a5, s)
	a = m.M
	a7 = cP
	goto ax
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bb == 0 {
		goto az
	}
	cS = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	j = cS
aA:
	bc = 188
	if j == 0 {
		f = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bd + 1
aB:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	t = m.Env.PyObject_VectorcallMethod(m, cV, b+56, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto k
	}
	H = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		bh = H
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg
aC:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if t == 0 {
		f = bc
		goto a
	}
	cW = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[134])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cX)+76))
	if bk == 0 {
		goto aD
	}
	cY = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, t)
	a = m.M
	bl = cY
aE:
	if 0 <= bl {
		goto aF
	}
	n = t
	o = 188
	goto c
az:
	cT = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	j = cT
	goto aA
aD:
	cZ = m.Env.PyObject_SetAttr(m, c, bj, t)
	a = m.M
	bl = cZ
	goto aE
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
ak:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	I = bp
	A = c
	goto J
}
func Fn6493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, aD, co, H, aE, X, aF, Y, aG, Z, cp, cq, aa, aH, ab int32
	var aI, I, cr, cs, ct, ac, cu, cv, aJ, ad, ae, aK, cw, aL, aM, af int32
	var s, t, cx, cy, cz, cA, aN, j, k, cB, ag, q, cC, aO, ah, aP int32
	var ai, aQ, cD, r, e, f, aR, aS, cE, cF, o, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, cG, cH, aj, a1, cI, cJ, p, a2, w, a3, x, a4, i int32
	var c, a5, cK, ak, cL, y, a6, a7, cM, cN, cO, a8, cP, a9, cQ, ba int32
	var cR, cS, g, bb, cT, cU, l, bc, al, bd, be, bf, bg, am, cV, bh int32
	var bi, z, cW, J, bj, bk, bl, bm, cX, cY, cZ, c0, c1, bn, d, c2 int32
	var c3, c4, c5, bo, c6, bp, an, bq, ao, ap, br, bs, aq, bt, c7, A int32
	var bu, ar, as, bv, c8, bw, at, u, c9, da, db, K, au, bx, av, by int32
	var dc, bz, aw, bA, dd, bB, B, ax, de, L, bC, bD, df, dg, N, bE int32
	var bF, bG, bH, bI, bJ, ay, O, bK, bL, bM, dh, az, bN, di, dj, C int32
	var bO, P, bP, bQ, bR, bS, bT, bU, aA, D, E, aB, bV, Q, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, v, R, b7, b8, b9, aC, n int32
	var ca, cb, cc, cd, h, S, ce, cf, T, cg, ch, F, U, dk, dl, dm int32
	var V, ci, cj, W, ck, cl, cm, G int32
	var dn int64
	_, _, _, _ = ct, c1, dg, dm
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aD = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	dn = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	if l3 == 0 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto G
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto H
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 64804
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 24961
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, I+94797, b+16)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if W == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	cm = m.G1
	Fn6298(m, cm+64779, 764, cm+1266)
	a = m.M
	G = 0
i:
	m.G0 = b + 96
	return G
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 64804
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 24961
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, U+94797, b+48)
	a = m.M
	goto g
X:
	F = s + 2
	goto c
Y:
	F = s + 3
	goto c
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ag = cB
Z:
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if q == 0 {
		goto aa
	}
	cC = m.G5
	if q != cC {
		goto ab
	}
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aO != 0 {
		ag = aO
		goto Z
	}
	ah = 0
	r = ah
	e = ah
	f = ah
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
ad:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	o = m.Env.PyObject_VectorcallMethod(m, cF, b+72, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto I
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if o == 0 {
		goto ae
	}
	if f == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	cG = m.G5
	if o != cG {
		goto af
	}
	cH = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[145])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a1 {
		n = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[145])))
	n = cJ
b:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		h = n
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		h = n
		goto a
	}
	cc = o
	cd = n
ag:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	h = cd
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		G = h
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		G = h
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		G = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = h
	goto i
J:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		af = l2
		goto ah
	}
	ad = l2
	ae = b + 88 + l2<<2
	aK = aJ
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cw == 0 {
		F = ad
		goto c
	}
	aL = ad + 1
	aM = aK + -1
	if aM != 0 {
		ad = aL
		ae = ae + 4
		aK = aM
		goto ai
	}
	af = aL
ah:
	if uint32(l2+1) < 3 {
		goto j
	}
	s = af
	t = b + 88 + af<<2
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if cx == 0 {
		F = s
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cy != 0 {
		goto ak
	}
	F = s + 1
	goto c
U:
	ac = 0
	cu = m.G1
	cv = Fn6398(m, l3, aE, b+72, ac, b+88, l2, H, cu+64804, ac)
	a = m.M
	if cv < ac {
		goto g
	}
	goto J
G:
	if l2 != 2 {
		goto W
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	goto j
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = 0
	cp = m.G1
	cq = Fn6398(m, l3, aE, b+72, Z, b+88, l2, H, cp+64804, Z)
	a = m.M
	if cq < Z {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
V:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	goto H
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cz == 0 {
		goto X
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cA == 0 {
		goto Y
	}
	aN = s + 4
	if aN != 2 {
		s = aN
		t = t + 16
		goto aj
	}
	goto j
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + 1
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aQ + 1
aq:
	cD = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	e = cD
	f = ai
	goto ac
k:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto K
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	b9 = m.G1
	Fn6298(m, b9+64779, R, b9+1266)
	a = m.M
	aC = 0
	if o == aC {
		h = aC
		goto a
	}
	n = aC
	goto b
L:
	bV = *(*int32)(unsafe.Add(a, uint32(k)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = r
	if Q == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if D == 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	if aA != 0 {
		v = aA
		R = aB
		goto k
	}
	b6 = m.G1
	Fn6298(m, b6+64779, aB, b6+1266)
	a = m.M
	h = 0
	goto a
v:
	if c == d {
		L = 1
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < c3 {
		goto x
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c4&64 == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c5)+84))
	if -1 < bo {
		goto M
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c6&64 == 0 {
		goto M
	}
	bp = 1
	if c == d {
		A = bp
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if an == 0 {
		goto ar
	}
	bq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if 1 <= bq {
		goto as
	}
	bu = 0
at:
	L = bu
w:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if p == 0 {
		goto O
	}
	df = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if df == i {
		goto O
	}
	dg = m.Env.PyException_SetTraceback(m, p, i)
	a = m.M
O:
	N = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = p
	if N == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if L != 0 {
		goto au
	}
	ay = 0
	aA = ay
	D = ay
	E = ay
	aB = 768
	goto L
P:
	aA = i
	D = p
	E = c
	aB = 769
	goto L
af:
	cP = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[146])))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if ba == 0 {
		goto av
	}
	cR = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, j, a9)
	a = m.M
	g = cR
aw:
	if g == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	l = m.Env.PyObject_VectorcallMethod(m, cU, b+72, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto B
	}
	al = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		be = al
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto B
	}
	be = bd
ay:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if l == 0 {
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if am == 0 {
		goto R
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if cV == 0 {
		goto R
	}
	bh = 775
	bi = m.G5
	z = m.Env.PySlice_New(m, bi, o, bi)
	a = m.M
	if z == 0 {
		v = l
		R = bh
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	J = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, z)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto S
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	if J == 0 {
		v = l
		R = bh
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		n = J
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		n = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = J
	goto b
ae:
	p = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	if p != 0 {
		goto az
	}
	a2 = 0
	i = a2
	c = a2
C:
	a5 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[148])))
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[149])))
	cL = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ak, cL)
	a = m.M
	if y == 0 {
		goto aA
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		d = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
	d = y
	goto v
az:
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a3 + 1
aB:
	x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if x == 0 {
		i = 0
		c = w
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		i = x
		c = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
	i = x
	c = w
	goto C
aA:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aC
	}
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, a7, cN)
	a = m.M
	if cO == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a8 = Fn6301(m, ak)
	a = m.M
	if a8 != 0 {
		d = a8
		goto v
	}
	goto P
av:
	cS = m.Env.PyObject_GetAttr(m, j, a9)
	a = m.M
	g = cS
	goto aw
Q:
	bn = m.G1
	Fn6298(m, bn+64779, 775, bn+1266)
	a = m.M
	n = 0
	goto b
R:
	cX = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = m.G1
	cZ = m.G10
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, cY+58379, b)
	a = m.M
	v = l
	R = 775
	goto k
x:
	de = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	L = de
	goto w
M:
	if bo&67108864 == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ar {
		goto aD
	}
	ax = 0
T:
	L = ax
	goto w
d:
	bu = A
	goto at
ar:
	aq = c
aE:
	if aq == 0 {
		goto aF
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if bt != d {
		aq = bt
		goto aE
	}
	A = bp
	goto d
as:
	ao = an + 16
	ap = bq + -1
aG:
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	bs = base.B2i32(br == d)
	if br == d {
		A = bs
		goto d
	}
	if ap != 0 {
		ao = ao + 4
		ap = ap + -1
		goto aG
	}
	A = bs
	goto d
aF:
	c7 = m.G18
	A = base.B2i32(d == c7)
	goto d
aD:
	as = d + 16
	bv = ar
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if c == c8 {
		goto aI
	}
	bw = bv + -1
	if bw != 0 {
		as = as + 4
		bv = bw
		goto aH
	}
	at = 0
aJ:
	u = *(*int32)(unsafe.Add(a, uint32(d+16+at<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+84))
	if -1 < da {
		goto e
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if db&64 == 0 {
		goto e
	}
	K = 1
	if c == u {
		B = K
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if au == 0 {
		goto aK
	}
	bx = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bx < 1 {
		goto e
	}
	av = au + 16
	by = bx
aL:
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if dc == u {
		B = K
		goto f
	}
	bz = by + -1
	if bz == 0 {
		goto e
	}
	av = av + 4
	by = bz
	goto aL
aI:
	ax = 1
	goto T
f:
	ax = B
	goto T
aM:
	B = 0
	goto f
e:
	bB = at + 1
	if bB != ar {
		at = bB
		goto aJ
	}
	goto aM
aK:
	aw = c
aN:
	if aw == 0 {
		goto aO
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if bA != u {
		aw = bA
		goto aN
	}
	B = K
	goto f
aO:
	dd = m.G18
	if u == dd {
		B = K
		goto f
	}
	goto e
au:
	O = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = bK
	if O == bK {
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto D
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	dh = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[145])))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		C = az
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bN + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[145])))
	C = dj
aP:
	bO = *(*int32)(unsafe.Add(a, uint32(k)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = r
	if P == 0 {
		goto E
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto F
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if e == 0 {
		h = C
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		h = C
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU == 0 {
		cc = e
		cd = C
		goto ag
	}
	h = C
	goto a
}
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bO, b, bP, U, V, af, W, bQ, bR, k, x, bS, bT, bU, y int32
	var ag, c, z, ah, bV, X, bW, u, ai, A, bX, bY, bZ, aj, ak, al int32
	var b0, b1, b2, am, g, b3, an, b4, ao, b5, b6, ap, B, C, aq, b7 int32
	var ar, b8, as, b9, ca, d, cb, cc, cd, ce, at, Y, au, av, cf, aw int32
	var cg, ax, ch, ci, cj, ck, ay, az, aA, cl, cm, D, aB, aC, aD, aE int32
	var cn, aF, co, aG, cp, cq, e, cr, cs, ct, cu, aH, aI, cv, aJ, cw int32
	var aK, cx, cy, cz, cA, aL, aM, aN, cB, cC, E, aO, aP, aQ, aR, aS int32
	var aT, aU, F, p, aV, h, Z, cD, aW, aX, aa, aY, v, aZ, ab, a0 int32
	var i, ac, j, cE, a1, cF, a2, cG, cH, f, cI, cJ, cK, cL, a3, a4 int32
	var cM, a5, cN, a6, cO, cP, cQ, cR, a7, a8, a9, cS, cT, G, ba, bb int32
	var bc, bd, be, H, bf, bg, bh, bi, bj, bk, q, I, J, cU, cV, K int32
	var bl, bm, bn, bo, bp, bq, ad, L, br, N, bs, bt, bu, bv, bw, bx int32
	var O, by, bz, bA, P, bB, bC, bD, Q, bE, bF, R, S, l, n, o int32
	var bG, r, s, t, bH, bI, bJ, bK, T, bL, bM, bN, w int32
	var cW int64
	_, _, _ = bU, bZ, cV
	ae = 0
	bO = m.G0
	b = bO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	bP = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == ae {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 54467
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 95378
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, A+94797, b)
	a = m.M
b:
	bN = m.G1
	Fn6298(m, bN+54369, 1075, bN+1266)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
h:
	if s == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T == 0 {
		w = t
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		w = t
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bM
	if bM != 0 {
		w = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = t
	goto c
a:
	bG = m.G1
	Fn6298(m, bG+54369, o, bG+1266)
	a = m.M
	r = l
	s = n
	t = 0
	goto h
d:
	l = 0
	n = R
	o = S
	goto a
D:
	R = 0
	S = 1077
	goto d
k:
	b3 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[152])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if ao == 0 {
		goto Q
	}
	b5 = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, g)
	a = m.M
	ap = b5
R:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap < B {
		goto S
	}
	if 1073741823 < C {
		goto E
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	b7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[153])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if as == 0 {
		goto T
	}
	b9 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	d = b9
U:
	if d != 0 {
		goto V
	}
	F = 1079
l:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z
	if h == Z {
		goto W
	}
	cD = m.G5
	if h != cD {
		goto X
	}
W:
	if h == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a0 = 0
	i = a0
	ac = Z
	j = a0
Y:
	Fn6399(m, p, b+76, b+72, b+68)
	a = m.M
	cE = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[154])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a2 == 0 {
		goto Z
	}
	cG = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	f = cG
aa:
	if f != 0 {
		goto ab
	}
	L = 1084
n:
	br = *(*int32)(unsafe.Add(a, uint32(p)+92))
	N = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ac
	if N == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == bD {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	l = f
	n = d
	o = L
	goto a
ac:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto ad
	}
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, al, b1)
	a = m.M
	if b2 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	am = Fn6301(m, X)
	a = m.M
	if am == 0 {
		goto D
	}
	g = am
	goto k
ae:
	if k == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
u:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	ah = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[148])))
	X = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[151])))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bV, X, bW)
	a = m.M
	if u == z {
		goto ac
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		g = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	g = u
	goto k
B:
	if l2 != 1 {
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	c = y
	goto u
C:
	W = 0
	bQ = m.G1
	bR = Fn6398(m, l3, l1+l2<<2, b+56, W, b+52, l2, U, bQ+54467, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < W {
		goto ae
	}
	if l2 != 0 {
		c = k
		goto u
	}
	if k != 0 {
		c = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 54467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 95378
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, x+94797, b+32)
	a = m.M
	goto b
O:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	goto C
Q:
	b6 = m.Env.PyObject_SetAttr(m, c, an, g)
	a = m.M
	ap = b6
	goto R
F:
	if av == 0 {
		goto e
	}
	cf = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[153])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if ax == 0 {
		goto ah
	}
	ch = m.G5
	ci = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, ch)
	a = m.M
	ay = ci
ai:
	if 0 <= ay {
		goto aj
	}
	F = 1081
	goto l
S:
	Y = 1077
	if 1073741823 < C {
		R = B
		S = Y
		goto d
	}
	au = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		R = B
		S = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	R = B
	S = Y
	goto d
T:
	ca = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	d = ca
	goto U
V:
	cb = m.G12
	if d == cb {
		goto G
	}
	cc = m.G11
	if d == cc {
		goto G
	}
	cd = m.G5
	if d != cd {
		goto ak
	}
G:
	ce = m.G12
	av = base.B2i32(d == ce)
	goto F
ak:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= at {
		av = at
		goto F
	}
	F = 1080
	goto l
e:
	cn = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[154])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aG == 0 {
		goto al
	}
	cp = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	e = cp
am:
	if e != 0 {
		goto an
	}
	l = 0
	n = d
	o = 1084
	goto a
ah:
	cj = m.G5
	ck = m.Env.PyObject_SetAttr(m, c, aw, cj)
	a = m.M
	ay = ck
	goto ai
aj:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
ao:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto H
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if D == 0 {
		F = 1082
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
al:
	cq = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	e = cq
	goto am
an:
	cr = m.G12
	if e == cr {
		goto I
	}
	cs = m.G11
	if e == cs {
		goto I
	}
	ct = m.G5
	if e != ct {
		goto ap
	}
I:
	cu = m.G12
	aI = base.B2i32(e == cu)
aq:
	if aI == 0 {
		goto f
	}
	cv = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[154])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aK == 0 {
		goto ar
	}
	cx = m.G5
	cy = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, cx)
	a = m.M
	aL = cy
as:
	if 0 <= aL {
		goto at
	}
	l = e
	n = d
	o = 1086
	goto a
ap:
	aH = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto aq
	}
	l = e
	n = d
	o = 1085
	goto a
f:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		r = e
		s = d
		t = aS
		goto h
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	r = e
	s = d
	t = aU
	goto h
ar:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, c, aJ, cz)
	a = m.M
	aL = cA
	goto as
at:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
au:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	E = m.Env.PyObject_VectorcallMethod(m, cC, b+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto J
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if E == 0 {
		l = e
		n = d
		o = 1087
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
X:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aY + 1
av:
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if v != 0 {
		goto aw
	}
	ab = 0
K:
	i = ab
	ac = h
	j = aa
	goto Y
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		ab = v
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
	ab = v
	goto K
Z:
	cH = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	f = cH
	goto aa
ab:
	cI = m.G12
	if f == cI {
		goto L
	}
	cJ = m.G11
	if f == cJ {
		goto L
	}
	cK = m.G5
	if f != cK {
		goto ax
	}
L:
	cL = m.G12
	a4 = base.B2i32(f == cL)
ay:
	if a4 == 0 {
		goto g
	}
	cM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[154])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a6 == 0 {
		goto az
	}
	cO = m.G5
	cP = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, cO)
	a = m.M
	a7 = cP
aA:
	if 0 <= a7 {
		goto aB
	}
	L = 1086
	goto n
ax:
	a3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto ay
	}
	L = 1085
	goto n
g:
	be = *(*int32)(unsafe.Add(a, uint32(p)+92))
	H = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ac
	if H == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if cU == q {
		goto M
	}
	cV = m.Env.PyException_SetTraceback(m, J, q)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = J
	if K == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	l = f
	n = d
	o = F
	goto a
az:
	cQ = m.G5
	cR = m.Env.PyObject_SetAttr(m, c, a5, cQ)
	a = m.M
	a7 = cR
	goto aA
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aC:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	G = m.Env.PyObject_VectorcallMethod(m, cT, b+56, int32(-2147483647), a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto N
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if G == 0 {
		L = 1087
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto g
}
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b3, b, aq, ar, c, b4, V, W, as, at, au, b5, b6, g, av int32
	var aw, ax, ay, az, aA, aB, aC, H, aD, d, I, X, aE, aF, b7, Y int32
	var w, Z, e, f, aG, aH, aI, aJ, b8, b9, x, aK, aL, aa, aM, aN int32
	var aO, ca, ab, cb, y, aP, cc, aQ, aR, cd, ce, cf, aS, J, aT, cg int32
	var ac, z, aU, ch, ci, A, cj, ad, j, ck, aV, ae, aW, af, aX, cl int32
	var k, l, n, aY, cm, ag, cn, B, aZ, a0, co, cp, cq, a1, ah, a2 int32
	var h, cr, a3, cs, a4, ct, cu, i, cv, cw, cx, a5, cy, cz, o, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, K, C, cA int32
	var cB, cC, cD, ai, aj, cE, p, cF, bk, cG, bl, cH, cI, q, bm, bn int32
	var bo, bp, bq, cJ, cK, cL, r, br, cM, cN, D, bs, bt, bu, bv, bw int32
	var E, bx, cO, cP, ak, al, am, by, bz, bA, bB, bC, an, ao, ap, s int32
	var t, L, N, bD, bE, O, bF, bG, P, bH, bI, Q, bJ, bK, bL, bM int32
	var bN, bO, bP, F, u, v, bQ, bR, bS, bT, R, bU, bV, bW, bX, bY int32
	var bZ, S, cQ, cR, cS, T, cT, cU, cV, b0, b1, b2, G int32
	var cW int64
	_, _ = cS, cV
	U = 0
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	aq = 1
	if aq < l2 {
		goto Q
	}
	ar = aq
R:
	c = m.Env.PyTuple_FromArray(m, l1+4, ar+-1)
	a = m.M
	if c == 0 {
		G = U
		goto c
	}
	b4 = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto a
	}
	if V == 0 {
		goto v
	}
	if l2 == 0 {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
S:
	at = 1
	if l2 < at {
		goto U
	}
	au = at
V:
	b5 = m.G1
	b6 = Fn6942(m, l3, l1+l2<<2, b+56, b+52, au, V, b5+34385)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b6 < 0 {
		goto W
	}
	if 0 < l2 {
		d = g
		goto d
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto X
	}
	aw = l2
	ax = av
Y:
	if g == 0 {
		goto w
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto Y
	}
	aA = ay
X:
	if uint32(l2+6) < 7 {
		d = g
		goto d
	}
	aB = aA + -1
Z:
	if g == 0 {
		goto w
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto Z
	}
	d = g
d:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		aF = X
		goto aa
	}
	aE = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = aE
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b7 < 1 {
		ak = aF
		al = 0
		am = I
		goto x
	}
	Y = 0
	w = Y
	Z = Y
	e = Y
ab:
	f = *(*int32)(unsafe.Add(a, uint32(c+16+Z<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ac:
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	x = m.Env.PyObject_VectorcallMethod(m, b9, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if x != 0 {
		goto ae
	}
	s = 0
	t = aa
	L = e
	N = 27
f:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if s == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bP = m.G1
	Fn6886(m, bP+34371, N, bP+3352)
	a = m.M
	F = 0
	u = f
	v = L
A:
	if u == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if v == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		G = F
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = F
c:
	m.G0 = b + 80
	return G
Q:
	ar = l2
	goto R
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto B
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	b2 = m.G1
	Fn6886(m, b2+34371, 25, b2+3352)
	a = m.M
	G = U
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 34385
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 95378
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, T+94797, b+32)
	a = m.M
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 34385
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 95378
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, S+94797, b)
	a = m.M
	goto a
W:
	if g == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
v:
	if l2 < 1 {
		goto af
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	d = H
	goto d
U:
	au = l2
	goto V
o:
	Fn6891(m, A, l, k, n)
	a = m.M
	s = an
	t = ao
	L = e
	N = ap
	goto f
C:
	an = C
	ao = 0
	ap = bC
	goto o
x:
	if 1073741823 < ak {
		goto D
	}
	by = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		F = bz
		u = al
		v = am
		goto A
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	F = bB
	u = al
	v = am
	goto A
ah:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = cP
	al = f
	am = E
	goto x
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	aO = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[158])))
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[159])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ab, cb)
	a = m.M
	if y == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP < 1073741824 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cc = m.G5
	if y != cc {
		goto p
	}
	E = e
q:
	bx = Z + 1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx < cO {
		w = f
		Z = bx
		e = E
		goto ab
	}
	goto ah
p:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ad = cj
ak:
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	if j == 0 {
		goto al
	}
	ck = m.G5
	if j != ck {
		goto am
	}
al:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aV != 0 {
		ad = aV
		goto ak
	}
	ae = 0
	k = ae
	l = ae
	n = ae
an:
	aY = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[158])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[159])))
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ag, cn)
	a = m.M
	if B == 0 {
		goto ao
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	h = B
aq:
	cr = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[160])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a4 == 0 {
		goto ar
	}
	ct = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, a3)
	a = m.M
	i = ct
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto at
	}
	K = h
r:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	Fn6875(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6875(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	cB = m.G4
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = Fn6885(m, A, cC)
	a = m.M
	if cD != 0 {
		goto au
	}
	bC = 30
	goto C
F:
	if 1073741823 < ac {
		goto G
	}
	aU = ac + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ch = m.G5
	if z != ch {
		goto p
	}
	E = e
	goto q
ai:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto H
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aR, ce)
	a = m.M
	if cf != 0 {
		goto av
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = aS
aw:
	s = 0
	t = aT
	L = e
	N = 28
	goto f
aj:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	ac = aQ
	z = y
	goto F
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	ac = cg
	z = J
	goto F
H:
	J = Fn6903(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	if J != 0 {
		goto ax
	}
	aT = aa
	goto aw
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ci = m.G5
	if z == ci {
		E = e
		goto q
	}
	goto p
am:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aW + 1
ay:
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
az:
	cl = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = af
	n = cl
	goto an
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cN, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	if D != 0 {
		goto aB
	}
	s = 0
	t = bu
	L = r
	N = 33
	goto f
ao:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto J
	}
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, a0, cp)
	a = m.M
	if cq != 0 {
		goto aC
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	K = a1
	goto r
J:
	ah = Fn6903(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	a2 = 0
	if ah == a2 {
		K = a2
		goto r
	}
	h = ah
	goto aq
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cu = m.Env.PyObject_GetAttr(m, f, a3)
	a = m.M
	i = cu
	goto as
at:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+87)))
	if cw&16 == 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a5 == 0 {
		goto K
	}
	cy = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	o = cy
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	if o != 0 {
		goto aE
	}
	K = h
	goto r
K:
	cz = m.Env.PyObject_GetAttr(m, h, i)
	a = m.M
	o = cz
	goto aD
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	if e == ba {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	if l == bd {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if n == 0 {
		r = o
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		r = o
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		r = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = o
	goto b
au:
	ai = m.G1
	Fn6886(m, ai+34371, 30, ai+3352)
	a = m.M
	Fn6887(m, A, b+68, b+72, b+76)
	a = m.M
	aj = 32
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	p = Fn6888(m, cE)
	a = m.M
	if p == 0 {
		bC = aj
		goto C
	}
	cF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[160])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bl == 0 {
		goto aF
	}
	cH = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, f, bk)
	a = m.M
	q = cH
aG:
	if q == 0 {
		an = C
		ao = p
		ap = aj
		goto o
	}
	bm = Fn6943(m, p, q)
	a = m.M
	if bm != 0 {
		goto aH
	}
	an = q
	ao = p
	ap = aj
	goto o
aF:
	cI = m.Env.PyObject_GetAttr(m, f, bk)
	a = m.M
	q = cI
	goto aG
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	Fn6875(m, e)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6875(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6875(m, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6875(m, cL)
	a = m.M
	Fn6891(m, A, l, k, n)
	a = m.M
	r = bm
	goto b
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	E = r
	goto q
}
func Fn8382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, b, aL, cw, K, aM, aa, aN, ab, aO, cx, cy, ac, aP, ad, aQ int32
	var L, cz, cA, cB, cC, cD, aR, ae, af, aS, cE, aT, aU, ag, B, C int32
	var cF, cG, cH, cI, aV, aW, d, c, cJ, ah, cK, E, aX, aY, cL, cM int32
	var cN, aZ, r, a0, a1, a2, cO, N, a3, cP, a4, cQ, a5, cR, cS, h int32
	var ai, aj, cT, a6, cU, a7, cV, cW, s, a8, a9, ba, bb, bc, bd, cX int32
	var be, O, P, cY, cZ, c0, bf, g, c1, Q, c2, c3, c4, bg, i, bh int32
	var c5, c6, bi, F, c7, c8, bj, bk, bl, bm, bn, G, bo, bp, bq, br int32
	var bs, c9, da, H, bt, bu, D, bv, bw, bx, db, by, dc, bz, dd, de int32
	var j, ak, al, df, bA, dg, bB, dh, di, t, bC, bD, bE, bF, bG, bH int32
	var dj, R, dk, bI, dl, dm, k, am, S, dn, bJ, do, bK, dp, dq, u int32
	var T, bL, bM, bN, bO, dr, bP, ds, dt, l, an, ao, du, bQ, dv, bR int32
	var dw, dx, v, bS, bT, bU, bV, bW, bX, dy, bY, dz, bZ, dA, dB, n int32
	var ap, U, dC, b0, dD, b1, dE, dF, w, b2, b3, b4, b5, V, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aq, ar, as, at, ci, au int32
	var av, aw, ax, o, p, cj, ay, x, y, z, A, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, ck, aK, cl, e, f, cm, cn, q, W, co int32
	var cp, I, X, dG, dH, dI, Y, cq, cr, Z, cs, ct, cu, J int32
	var dJ int64
	_, _ = cB, dI
	cv = m.G0
	b = cv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aL = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	dJ = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	if l3 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto m
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto n
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 24961
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, L+94797, b)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cu = m.G1
	Fn8063(m, cu+68930, 708, cu+1558)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 24961
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, X+94797, b+32)
	a = m.M
	goto e
M:
	I = B + 2
	goto d
N:
	I = B + 3
	goto d
h:
	aW = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[164])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[165])))
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ah, cK)
	a = m.M
	if E == 0 {
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		r = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
	r = E
o:
	a0 = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if a0 != -1 {
		goto P
	}
	au = r
	av = 0
	aw = 709
p:
	ax = 0
	aE = ax
	aF = au
	aG = ax
	aH = ax
	aI = av
	aJ = aw
q:
	Fn8022(m, aF)
	a = m.M
	Fn8022(m, aE)
	a = m.M
	Fn8022(m, aG)
	a = m.M
	Fn8022(m, aI)
	a = m.M
	Fn8022(m, aH)
	a = m.M
	ck = m.G1
	Fn8063(m, ck+68930, aJ, ck+1558)
	a = m.M
	aK = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cl == aK {
		q = aK
		goto i
	}
	e = aK
	f = cl
a:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		q = e
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		q = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		J = q
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		J = q
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		J = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	J = q
	goto g
r:
	aR = (2 - l2) & 3
	if aR == 0 {
		ag = l2
		goto Q
	}
	ae = l2
	af = b + 64 + l2<<2
	aS = aR
R:
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if cE == 0 {
		I = ae
		goto d
	}
	aT = ae + 1
	aU = aS + -1
	if aU != 0 {
		ae = aT
		af = af + 4
		aS = aU
		goto R
	}
	ag = aT
Q:
	if uint32(l2+1) < 3 {
		goto h
	}
	B = ag
	C = b + 64 + ag<<2
S:
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if cF == 0 {
		I = B
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cG != 0 {
		goto T
	}
	I = B + 1
	goto d
J:
	cC = m.G1
	cD = Fn8248(m, l3, aM, b+80, b+64, l2, K, cC+69088)
	a = m.M
	if cD < 0 {
		goto e
	}
	goto r
m:
	if l2 != 2 {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aP {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto h
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	cx = m.G1
	cy = Fn8248(m, l3, aM, b+80, b+64, l2, K, cx+69088)
	a = m.M
	if cy < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto n
T:
	cH = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cH == 0 {
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cI == 0 {
		goto N
	}
	aV = B + 4
	if aV != 2 {
		B = aV
		C = C + 16
		goto S
	}
	goto h
k:
	aE = az
	aF = 0
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
	goto q
c:
	az = 0
	aA = x
	aB = y
	aC = z
	aD = A
	goto k
s:
	ay = 0
	x = ay
	y = ay
	z = ay
	A = 709
	goto c
O:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto Y
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aY, cM)
	a = m.M
	if cN == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aZ = Fn8070(m, ah)
	a = m.M
	if aZ == 0 {
		goto s
	}
	r = aZ
	goto o
b:
	cj = 0
	x = cj
	y = cj
	z = o
	A = p
	goto c
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if a0 != 0 {
		goto Z
	}
	cO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[166])))
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a3 + 1
aa:
	if c != 0 {
		e = N
		f = c
		goto a
	}
	q = N
	goto i
Z:
	cP = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[167])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a5 == 0 {
		goto ab
	}
	cR = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	h = cR
ac:
	ai = 711
	aj = 0
	if h == aj {
		o = aj
		p = ai
		goto b
	}
	cT = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[167])))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a7 == 0 {
		goto ad
	}
	cV = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, d, a6)
	a = m.M
	s = cV
ae:
	if s == 0 {
		au = h
		av = aj
		aw = ai
		goto p
	}
	a8 = 0
	a9 = Fn8269(m, h, s)
	a = m.M
	if a9 < a8 {
		aq = s
		ar = h
		as = a8
		at = ai
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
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
	if a9 == 0 {
		goto af
	}
	cX = m.G1
	be = 713
	O = 0
	P = m.Env.PyObject_Str(m, c)
	a = m.M
	if P == O {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[168])))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c0 = m.G20
	if cZ == c0 {
		g = P
		goto ag
	}
	bf = Fn8249(m, P, cY)
	a = m.M
	if bf == 0 {
		goto w
	}
	g = bf
ag:
	c1 = m.G1
	Q = m.Env.PyObject_Str(m, d)
	a = m.M
	if Q == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[168])))
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c4 = m.G20
	if c3 == c4 {
		i = Q
		goto ah
	}
	bg = Fn8249(m, Q, c2)
	a = m.M
	if bg == 0 {
		goto x
	}
	i = bg
ah:
	bh = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	F = 712
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = 25
	bl = 31
	bm = 2
	bn = 7
	G = Fn8292(m, b+80, 4, c7+c8+33, bj<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bj)>>(uint(bm)%32))&bn|(bi<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bi)>>(uint(bm)%32))&bn))
	a = m.M
	if G == 0 {
		x = g
		y = O
		z = i
		A = F
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	H = Fn8056(m, da, b+76, -2147483647)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if H == 0 {
		o = bs
		p = F
		goto b
	}
	D = 0
	Fn8097(m, H, D, D, D)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		o = D
		p = F
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		o = D
		p = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bx = 0
	x = bx
	y = bx
	z = D
	A = F
	goto c
ab:
	cS = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	h = cS
	goto ac
ad:
	cW = m.Env.PyObject_GetAttr(m, d, a6)
	a = m.M
	s = cW
	goto ae
l:
	ci = 0
	aE = aq
	aF = ar
	aG = ci
	aH = ci
	aI = as
	aJ = at
	goto q
w:
	ch = 0
	x = ch
	y = O
	z = ch
	A = be
	goto c
x:
	x = g
	y = O
	z = 0
	A = be
	goto c
af:
	db = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[171])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bz == 0 {
		goto ai
	}
	dd = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	j = dd
aj:
	ak = 714
	al = 0
	if j == al {
		o = al
		p = ak
		goto b
	}
	df = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[171])))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bB == 0 {
		goto ak
	}
	dh = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, d, bA)
	a = m.M
	t = dh
al:
	if t == 0 {
		b2 = j
		b3 = al
		b4 = ak
		goto B
	}
	bC = 0
	bD = Fn8269(m, j, t)
	a = m.M
	if bD < bC {
		cd = j
		ce = t
		cf = bC
		cg = ak
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bD == 0 {
		goto am
	}
	dk = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[171])))
	if R == 0 {
		goto an
	}
	dl = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	k = dl
ao:
	am = 715
	S = 0
	if k == S {
		o = S
		p = am
		goto b
	}
	dn = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[171])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bK == 0 {
		goto ap
	}
	dp = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, bJ)
	a = m.M
	u = dp
aq:
	if u != 0 {
		goto ar
	}
	x = 0
	y = k
	z = S
	A = am
	goto c
ai:
	de = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	j = de
	goto aj
ak:
	di = m.Env.PyObject_GetAttr(m, d, bA)
	a = m.M
	t = di
	goto al
C:
	az = cd
	aA = 0
	aB = ce
	aC = cf
	aD = cg
	goto k
as:
	ca = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		e = ca
		f = c
		goto a
	}
	cc = m.G11
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	e = cc
	f = c
	goto a
at:
	V = Fn8356(m, n, w)
	a = m.M
	if V == 0 {
		aq = n
		ar = w
		as = U
		at = ap
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto F
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		e = V
		f = c
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		e = V
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = V
	f = c
	goto a
B:
	b5 = 0
	az = b2
	aA = b5
	aB = b5
	aC = b3
	aD = b4
	goto k
am:
	dr = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[172])))
	if R == 0 {
		goto au
	}
	ds = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	l = ds
av:
	an = 716
	ao = 0
	if l == ao {
		o = ao
		p = an
		goto b
	}
	du = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[172])))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bR == 0 {
		goto aw
	}
	dw = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	v = dw
ax:
	if v == 0 {
		au = l
		av = ao
		aw = an
		goto p
	}
	bS = 0
	bT = Fn8269(m, l, v)
	a = m.M
	if bT < bS {
		aq = v
		ar = l
		as = bS
		at = an
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	if bT == 0 {
		goto as
	}
	dy = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[172])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bZ == 0 {
		goto ay
	}
	dA = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	n = dA
az:
	ap = 717
	U = 0
	if n == U {
		o = U
		p = ap
		goto b
	}
	dC = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[172])))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if b1 == 0 {
		goto aA
	}
	dE = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	w = dE
aB:
	if w != 0 {
		goto at
	}
	b2 = n
	b3 = U
	b4 = ap
	goto B
an:
	dm = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	k = dm
	goto ao
ap:
	dq = m.Env.PyObject_GetAttr(m, d, bJ)
	a = m.M
	u = dq
	goto aq
ar:
	T = Fn8356(m, k, u)
	a = m.M
	if T == 0 {
		cd = u
		ce = k
		cf = S
		cg = am
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		e = T
		f = c
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		e = T
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = T
	f = c
	goto a
au:
	dt = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	l = dt
	goto av
aw:
	dx = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	v = dx
	goto ax
ay:
	dB = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	n = dB
	goto az
aA:
	dF = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	w = dF
	goto aB
}
func Fn8488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bQ, c, bR, Z, aa, as, bS, bT, x, N, bU, bV, bW, O, at int32
	var A, au, P, av, bX, aw, ax, E, bY, Q, bZ, b0, b1, ay, az, ab int32
	var b2, aA, aB, aC, aD, aE, aF, b, aG, b3, R, b4, aH, b5, aI, b6 int32
	var b7, t, S, ac, ad, ae, af, b8, b9, aJ, ca, aK, cb, cc, ag, cd int32
	var aL, ah, ce, aM, cf, cg, q, ch, F, ci, aN, cj, aO, ck, cl, r int32
	var cm, aP, aQ, aR, T, aS, cn, aT, aU, B, co, cp, aV, aW, aX, aY int32
	var u, aZ, a0, cq, G, cr, cs, ct, cu, cv, k, a1, a2, a3, a4, cw int32
	var cx, ai, cy, cz, cA, cB, H, a5, a6, a7, cC, a8, cD, cE, a9, cF int32
	var aj, d, ba, bb, cG, cH, cI, cJ, bc, bd, cK, be, y, bf, cL, bg int32
	var ak, cM, bh, cN, cO, s, cP, U, V, cQ, cR, cS, cT, bi, cU, bj int32
	var cV, cW, j, cX, bk, bl, bm, W, bn, cY, bo, bp, C, cZ, c0, bq int32
	var br, bs, bt, v, bu, bv, c1, I, c2, c3, c4, c5, c6, l, bw, bx int32
	var by, bz, c7, c8, al, c9, da, db, dc, J, X, bA, bB, dd, bC, de int32
	var df, bD, dg, bE, w, bF, bG, K, dh, di, dj, am, dk, an, e, f int32
	var g, h, i, bH, ao, ap, aq, n, o, p, bI, bJ, D, z, bK, bL int32
	var Y, bM, bN, L int32
	var dl, bO, bP int64
	_, _, _, _, _, _, _ = bW, bY, b1, co, cF, cZ, dg
	ar = 0
	bQ = m.G0
	c = bQ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ar
	bR = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dl
	if l3 == ar {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 53236
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + 95378
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, Q+94797, c)
	a = m.M
c:
	aF = m.G1
	Fn8063(m, aF+53147, 2092, aF+1558)
	a = m.M
	L = 0
d:
	m.G0 = c + 80
	return L
e:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Y == 0 {
		L = z
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		L = z
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		L = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	L = z
	goto d
b:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		D = o
		z = p
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		D = o
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = o
	z = p
	goto e
n:
	if ao == 0 {
		D = ap
		z = aq
		goto e
	}
	n = ao
	o = ap
	p = aq
	goto b
a:
	Fn8022(m, f)
	a = m.M
	Fn8022(m, h)
	a = m.M
	bH = m.G1
	Fn8063(m, bH+53147, i, bH+1558)
	a = m.M
	ao = e
	ap = g
	aq = 0
	goto n
F:
	b8 = m.G5
	if t == b8 {
		goto G
	}
	b9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[186])))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aK == 0 {
		goto H
	}
	cb = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, t, aJ)
	a = m.M
	ag = cb
I:
	if ag != 0 {
		ao = t
		ap = b
		aq = ag
		goto n
	}
	e = t
	f = 0
	g = b
	h = S
	i = 2111
	goto a
f:
	e = 0
	f = ac
	g = ad
	h = ae
	i = af
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		R = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = b3
J:
	b4 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[176])))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aI == 0 {
		goto K
	}
	b6 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, R, aH)
	a = m.M
	t = b6
L:
	S = 0
	if t != 0 {
		goto F
	}
	ac = 0
	ad = b
	ae = S
	af = 2109
	goto f
p:
	ab = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+152))
	aA = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, P, ab)
	a = m.M
	if aA != 0 {
		b = aA
		goto o
	}
	aB = 2092
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD <= 1073741823 {
		goto M
	}
	ac = ab
	ad = aC
	ae = 0
	af = aB
	goto f
N:
	if x == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
g:
	au = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[174])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[175])))
	if av < 1 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bX != 12 {
		goto p
	}
	aw = m.G1
	ax = av + -1
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[175]))) = ax
	E = *(*int32)(unsafe.Add(a, uint32(aw+897540+ax<<2)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	bY = m.Env.PyObject_Init(m, E, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	b = E
	goto o
k:
	if l2 != 1 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	A = O
	goto g
l:
	bS = m.G1
	bT = Fn8248(m, l3, l1+l2<<2, c+64, c+76, l2, Z, bS+53236)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bT < 0 {
		goto N
	}
	if l2 != 0 {
		A = x
		goto g
	}
	if x != 0 {
		A = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N + 53236
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N + 95378
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, N+94797, c+32)
	a = m.M
	goto c
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto l
M:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	ac = ab
	ad = aE
	ae = 0
	af = aB
	goto f
K:
	b7 = m.Env.PyObject_GetAttr(m, R, aH)
	a = m.M
	t = b7
	goto L
G:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[177])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto Q
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, ah, aL)
	a = m.M
	q = cf
R:
	ch = m.G5
	F = 2113
	if q != 0 {
		goto S
	}
	e = ch
	f = 0
	g = b
	h = S
	i = F
	goto a
H:
	cc = m.Env.PyObject_GetAttr(m, t, aJ)
	a = m.M
	ag = cc
	goto I
Q:
	cg = m.Env.PyObject_GetAttr(m, ah, aL)
	a = m.M
	q = cg
	goto R
S:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[178])))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aO == 0 {
		goto T
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, q, aN)
	a = m.M
	r = ck
U:
	cm = m.G5
	if r == 0 {
		e = cm
		f = q
		g = b
		h = S
		i = F
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aR = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[179])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[180])))
	if aS < 1 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cn != 20 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[180]))) = aU
	B = *(*int32)(unsafe.Add(a, uint32(aT+897540+aU<<2)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(B))) = bO
	co = m.Env.PyObject_Init(m, B, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	u = B
V:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
X:
	cq = m.G2
	G = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[182])))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[183])))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[184])))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[185])))
	k = Fn8267(m, cr, cq+4457, cs, u, ct, cu, cv)
	a = m.M
	if k == 0 {
		H = u
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(cx)
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	if cw == ai {
		goto Y
	}
	cy = m.G1
	cz = m.G24
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+49784)
	a = m.M
	cB = m.G5
	e = cB
	f = k
	g = b
	h = ai
	i = F
	goto a
T:
	cl = m.Env.PyObject_GetAttr(m, q, aN)
	a = m.M
	r = cl
	goto U
i:
	e = an
	f = 0
	g = b
	h = r
	i = a5
	goto a
Y:
	a9 = m.G5
	cF = Fn8079(m, k, a9, c+64)
	a = m.M
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(aj)
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == aj {
		e = a9
		f = k
		g = b
		h = aj
		i = F
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cG = m.G12
	if d == cG {
		goto v
	}
	cH = m.G11
	if d == cH {
		goto v
	}
	cI = m.G5
	if d != cI {
		goto Z
	}
v:
	cJ = m.G12
	be = base.B2i32(d == cJ)
aa:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if be == 0 {
		goto ab
	}
	if 1073741823 < y {
		goto w
	}
	bf = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	cL = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[177])))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bh == 0 {
		goto ac
	}
	cN = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, ak, bg)
	a = m.M
	s = cN
ad:
	cP = m.G5
	U = 2114
	V = 0
	if s != 0 {
		goto ae
	}
	e = cP
	f = 0
	g = b
	h = V
	i = U
	goto a
h:
	a5 = 2113
	a6 = m.G1
	Fn8063(m, a6+30940, a5, a6+1558)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	cC = m.G5
	if 1073741823 < a7 {
		an = cC
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	cD = m.G5
	if a8 != 0 {
		an = cD
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cE = m.G5
	an = cE
	goto i
r:
	cp = *(*int32)(unsafe.Add(a, uint32(T)+152))
	aV = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if aV != 0 {
		u = aV
		goto V
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		H = aW
		goto h
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	H = aY
	goto h
Z:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	cK = m.G5
	if bc <= bd {
		be = bd
		goto aa
	}
	e = cK
	f = bc
	g = b
	h = d
	i = F
	goto a
x:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	dk = m.G5
	n = dk
	o = b
	p = am
	goto b
ae:
	cT = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[189])))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bj == 0 {
		goto af
	}
	cV = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, s, bi)
	a = m.M
	j = cV
ag:
	cX = m.G5
	if j != 0 {
		goto ah
	}
	e = cX
	f = 0
	g = b
	h = s
	i = U
	goto a
ab:
	cQ = m.G5
	if 1073741823 < y {
		n = cQ
		o = b
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	cR = m.G5
	if y == 1073741823 {
		n = cR
		o = b
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	cS = m.G5
	if y == 0 {
		am = d
		goto x
	}
	n = cS
	o = b
	p = d
	goto b
ac:
	cO = m.Env.PyObject_GetAttr(m, ak, bg)
	a = m.M
	s = cO
	goto ad
af:
	cW = m.Env.PyObject_GetAttr(m, s, bi)
	a = m.M
	j = cW
	goto ag
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bm = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[190])))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[191])))
	if bn < 1 {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cY != 20 {
		goto z
	}
	bo = m.G1
	bp = bn + -1
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[191]))) = bp
	C = *(*int32)(unsafe.Add(a, uint32(bo+897540+bp<<2)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(C))) = bP
	cZ = m.Env.PyObject_Init(m, C, W)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	v = C
ai:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bu + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
ak:
	c1 = m.G2
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[181])))
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[193])))
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[184])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185])))
	l = Fn8267(m, c2, c1+4458, c3, v, c4, c5, c6)
	a = m.M
	if l == 0 {
		J = v
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto A
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(c8)
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	if c7 != al {
		c9 = m.G1
		da = m.G24
		db = *(*int32)(unsafe.Add(a, uint32(da)))
		m.Env.PyErr_SetString(m, db, c9+49784)
		a = m.M
		dc = m.G5
		e = dc
		f = al
		g = b
		h = l
		i = U
		goto a
	}
	bD = m.G5
	dg = Fn8079(m, l, bD, c+64)
	a = m.M
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(bE)
	w = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if w != 0 {
		goto al
	}
	e = bD
	f = bE
	g = b
	h = l
	i = U
	goto a
j:
	X = 2114
	bA = m.G1
	Fn8063(m, bA+30940, X, bA+1558)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	dd = m.G5
	if 1073741823 < bB {
		e = dd
		f = j
		g = b
		h = V
		i = X
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	de = m.G5
	if bC != 0 {
		e = de
		f = j
		g = b
		h = V
		i = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	df = m.G5
	e = df
	f = j
	g = b
	h = V
	i = X
	goto a
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+152))
	bq = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, W, 0)
	a = m.M
	if bq != 0 {
		v = bq
		goto ai
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		J = br
		goto j
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	J = bt
	goto j
al:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	dh = m.G5
	if 1073741823 < K {
		n = dh
		o = b
		p = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	di = m.G5
	if K == 1073741823 {
		n = di
		o = b
		p = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	dj = m.G5
	if K != 0 {
		n = dj
		o = b
		p = w
		goto b
	}
	am = w
	goto x
}
func Fn8947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, c, ak, bs, N, O, al, P, am, bt, bu, an, bv, ao, bw, ap int32
	var Q, bx, A, by, bz, bA, B, aq, ar, C, as, R, S, at, bB, au int32
	var bC, av, b, aw, o, bD, bE, ax, bF, bG, l, bH, ay, az, aA, bI int32
	var bJ, bK, D, aB, aC, aD, bL, bM, T, bN, bO, aE, bP, f, bQ, bR int32
	var bS, bT, bU, E, aF, aG, bV, bW, bX, aH, bY, bZ, F, U, aI, aJ int32
	var aK, aL, p, V, G, b0, b1, b2, W, b3, X, b4, b5, aM, b6, g int32
	var b7, b8, b9, ca, cb, H, aN, aO, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, aP, cm, cn, Y, co, cp, cq, cr, aQ, cs, ct, cu, cv, cw int32
	var cx, cy, aR, cz, cA, cB, cC, cD, h, cE, cF, cG, cH, cI, I, aS int32
	var aT, Z, aa, j, cJ, cK, cL, aU, ab, cM, q, cN, cO, ac, cP, cQ int32
	var cR, cS, aV, i, cT, cU, cV, cW, cX, ad, aW, aX, aY, aZ, cY, a0 int32
	var cZ, c0, c1, c2, r, ae, a1, a2, c3, a3, c4, c5, c6, c7, c8, a4 int32
	var c9, a5, da, s, db, a6, J, a7, a8, t, dc, dd, k, de, df, af int32
	var ag, a9, ba, bb, bc, ah, bd, u, be, dg, dh, v, bf, bg, w, ai int32
	var bh, bi, d, e, bj, bk, bl, di, aj, bm, dj, dk, n, K, bn, bo int32
	var L, bp, bq, x int32
	var dl int64
	var dm, dn, y, z float64
	_, _, _ = bA, bH, bK
	br = m.G0
	c = br - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ak = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bs
	dl = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dl
	if l3 == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto k
	}
	if N == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 58590
	bH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	ay = l + 7248
J:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	if l2 < 1 {
		goto K
	}
	az = 2
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	if l2 < 1 {
		goto M
	}
	aA = l + 24961
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, l+94797, c)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if D == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	aD = m.G1
	Fn8838(m, aD+58583, 86, aD+3178)
	a = m.M
	x = 0
g:
	m.G0 = c + 80
	return x
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if K == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if L == 0 {
		x = n
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		x = n
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		x = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = n
	goto g
h:
	di = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[196])))
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bm {
		n = aj
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + 1
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[196])))
	n = dk
	goto m
b:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto h
c:
	Fn8822(m, d)
	a = m.M
	bj = m.G1
	Fn8838(m, bj+58583, e, bj+3178)
	a = m.M
	n = 0
	goto m
a:
	cM = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[197])))
	cN = m.G5
	if q != cN {
		goto O
	}
	cO = m.G5
	if b == cO {
		goto b
	}
o:
	aV = 90
	i = m.Env.PyObject_RichCompare(m, b, q, int32(3))
	a = m.M
	if i == 0 {
		d = b
		e = aV
		goto c
	}
	cT = m.G12
	if i == cT {
		goto v
	}
	cU = m.G11
	if i == cU {
		goto v
	}
	cV = m.G5
	if i != cV {
		goto P
	}
v:
	cW = m.G12
	ad = base.B2i32(i == cW)
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if ad < 0 {
		d = b
		e = aV
		goto c
	}
	aY = ad
R:
	if aY == 0 {
		goto b
	}
	aZ = 0
	cY = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[196])))
	if b == a0 {
		J = aZ
		goto p
	}
	cZ = m.G5
	if b == cZ {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = m.G20
	if c0 != c1 {
		goto S
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c2 != 1 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = r & 32
	a1 = int32(uint32(r)>>2) & 7
	if a1 == 1 {
		goto T
	}
	if a1 != 2 {
		goto U
	}
	if ae == 0 {
		goto V
	}
	if r&64 != 0 {
		goto W
	}
	a2 = 28
X:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a2))))
	s = c3
i:
	if s == 67 {
		J = aZ
		goto p
	}
x:
	J = 1
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	if J == 0 {
		goto h
	}
	t = 91
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[198])))
	k = Fn8841(m, dd)
	a = m.M
	if k != 0 {
		goto Y
	}
	d = 0
	e = t
	goto c
q:
	if ab == 0 {
		goto b
	}
	goto a
z:
	if aU != 0 {
		goto a
	}
	goto b
Z:
	cJ = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	ab = cK - cL
	goto q
d:
	if 0 <= j {
		aU = j
		goto z
	}
	d = b
	e = 90
	goto c
r:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	j = Z
	goto d
e:
	cD = m.G5
	h = m.Env.PyObject_RichCompare(m, b, cD, int32(3))
	a = m.M
	if h != 0 {
		goto aa
	}
	d = b
	e = 90
	goto c
ab:
	bV = m.G34
	if o != bV {
		goto ac
	}
	bW = m.G5
	if b == bW {
		goto b
	}
	bX = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = m.G34
	if aH != bY {
		goto ad
	}
	bZ = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if F != U {
		goto ae
	}
	p = int32(uint32(F) >> 3)
af:
	if p == 0 {
		goto b
	}
	if p == 1 {
		goto Z
	}
	V = p
	G = p<<2 + 8
ag:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b+G)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+G)))
	W = b1 - b2
	if uint32(V) < 2 {
		ab = W
		goto q
	}
	if W == 0 {
		V = V + -1
		G = G + -4
		goto ag
	}
	ab = W
	goto q
ah:
	bL = m.G34
	if ax != bL {
		goto e
	}
	bM = m.G5
	y = *(*float64)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if 15 < uint32(T) {
		goto ai
	}
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if base.F64_ne(y, base.F64_convert_i32_s(bO*(1-T&3))) != 0 {
		goto a
	}
	goto b
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 1
aj:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G33
	if o != bD {
		goto ab
	}
	bE = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = m.G33
	if ax != bF {
		goto ah
	}
	bG = m.G5
	dm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	dn = *(*float64)(unsafe.Add(a, uint32(bG)+8))
	if base.F64_ne(dm, dn) != 0 {
		goto a
	}
	goto b
s:
	switch l2 + -1 {
	case 0:
		R = 0
		goto A
	case 1:
		goto ak
	default:
		goto H
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if B == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
t:
	bt = m.G1
	bu = Fn8934(m, l3, l1+l2<<2, c+56, c+72, l2, N, bt+58590)
	a = m.M
	if bu < 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if an != 0 {
		Q = an
		goto al
	}
	bv = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ao {
		goto am
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao + 1
am:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ap
	Q = ap
al:
	if l2 != 0 {
		b = Q
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bx != 0 {
		b = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 58590
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 7675
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 95378
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, A+94797, c+32)
	a = m.M
	goto k
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = P
	goto t
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	goto u
A:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	if R != 0 {
		b = R
		goto j
	}
	bB = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < au {
		goto aq
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = au + 1
aq:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = av
	b = av
	goto j
ak:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	R = C
	goto A
I:
	ay = l + 7675
	goto J
K:
	az = 1
	goto L
M:
	aA = l + 95378
	goto N
ai:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(y)<<1) {
		goto a
	}
	aE = T & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto as
	}
	if 1 < uint32(aE) {
		goto a
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		goto a
	}
at:
	bP = m.G5
	f = m.Env.PyObject_RichCompare(m, b, bP, int32(3))
	a = m.M
	if f != 0 {
		goto au
	}
	d = b
	e = 90
	goto c
as:
	if aE == 0 {
		goto a
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto at
au:
	bQ = m.G12
	if f == bQ {
		goto B
	}
	bR = m.G11
	if f == bR {
		goto B
	}
	bS = m.G5
	if f != bS {
		goto av
	}
B:
	bT = m.G12
	E = base.B2i32(f == bT)
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		j = E
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		Z = E
		aa = f
		goto r
	}
	j = E
	goto d
av:
	bU = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	E = bU
	goto aw
ac:
	cc = m.G20
	if o != cc {
		goto ax
	}
	cd = m.G5
	if b == cd {
		goto b
	}
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	cg = m.G20
	if cf != cg {
		goto e
	}
	ch = m.G5
	ci = m.Env.PyUnicode_Equal(m, b, ch)
	a = m.M
	if ci == 0 {
		goto a
	}
	goto b
ad:
	b3 = m.G33
	if aH != b3 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b4 = m.G5
	z = *(*float64)(unsafe.Add(a, uint32(b4)+8))
	if 15 < uint32(X) {
		goto ay
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_eq(z, base.F64_convert_i32_s(b5*(1-X&3))) != 0 {
		goto b
	}
	goto a
ae:
	aI = 3
	aJ = F & aI
	if aJ != U&aI {
		goto a
	}
	aK = 3
	aL = int32(uint32(F) >> (uint(aK) % 32))
	if base.B2i32(aL-int32(uint32(U)>>(uint(aK)%32)) != 0)&base.B2i32(aJ != 1) != 0 {
		goto a
	}
	p = aL
	goto af
ay:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(z)<<1) {
		goto a
	}
	aM = X & 3
	if base.F64_ge(z, float64(0)) == 0 {
		goto az
	}
	if 1 < uint32(aM) {
		goto a
	}
	if base.F64_lt(z, float64(1.073741824e+09)) != 0 {
		goto a
	}
aA:
	b6 = m.G5
	g = m.Env.PyObject_RichCompare(m, b, b6, int32(3))
	a = m.M
	if g != 0 {
		goto aB
	}
	d = b
	e = 90
	goto c
az:
	if aM == 0 {
		goto a
	}
	if base.F64_gt(z, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aA
aB:
	b7 = m.G12
	if g == b7 {
		goto C
	}
	b8 = m.G11
	if g == b8 {
		goto C
	}
	b9 = m.G5
	if g != b9 {
		goto aC
	}
C:
	ca = m.G12
	H = base.B2i32(g == ca)
aD:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		j = H
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO == 0 {
		Z = H
		aa = g
		goto r
	}
	j = H
	goto d
aC:
	cb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	H = cb
	goto aD
ax:
	cj = m.G35
	if o != cj {
		goto aE
	}
	ck = m.G5
	if b == ck {
		goto b
	}
	cl = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = m.G35
	if aP != cm {
		goto aF
	}
	cn = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if Y != co {
		goto a
	}
	cp = m.G5
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+16)))
	if cq != cr {
		goto a
	}
	if Y == 1 {
		goto b
	}
	aQ = 16
	cs = m.G5
	ct = m.Env.Memcmp(m, b+aQ, cs+aQ, Y)
	a = m.M
	if ct != 0 {
		goto a
	}
	goto b
aE:
	cw = m.G36
	if o != cw {
		goto e
	}
	cx = m.G5
	if b == cx {
		goto b
	}
	cy = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	cz = m.G36
	if aR != cz {
		goto aG
	}
	cA = Fn8949(m, b)
	a = m.M
	if cA != 0 {
		goto a
	}
	goto b
aF:
	cu = m.G36
	if aP != cu {
		goto e
	}
	cv = Fn8948(m, b)
	a = m.M
	if cv != 0 {
		goto a
	}
	goto b
aG:
	cB = m.G35
	if aR != cB {
		goto e
	}
	cC = Fn8950(m, b)
	a = m.M
	aU = cC
	goto z
aa:
	cE = m.G12
	if h == cE {
		goto D
	}
	cF = m.G11
	if h == cF {
		goto D
	}
	cG = m.G5
	if h != cG {
		goto aH
	}
D:
	cH = m.G12
	I = base.B2i32(h == cH)
aI:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		j = I
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		j = I
		goto d
	}
	Z = I
	aa = h
	goto r
aH:
	cI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	I = cI
	goto aI
O:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = m.G33
	if ac == cP {
		goto o
	}
	cQ = m.G34
	if ac != cQ {
		goto aJ
	}
	if b == q {
		goto b
	}
	goto o
aJ:
	cR = m.G20
	if ac != cR {
		goto o
	}
	if b == q {
		goto b
	}
	cS = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	aY = base.B2i32(cS == 0)
	goto R
P:
	cX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ad = cX
	goto Q
S:
	db = m.Env.PyObject_RichCompare(m, b, a0, int32(3))
	a = m.M
	a6 = Fn8951(m, db)
	a = m.M
	if 0 <= a6 {
		J = a6
		goto p
	}
	d = b
	e = 90
	goto c
U:
	if ae == 0 {
		goto aK
	}
	if r&64 != 0 {
		goto aL
	}
	a4 = 28
aM:
	a5 = b + a4
aN:
	da = *(*int32)(unsafe.Add(a, uint32(a5)))
	s = da
	goto i
V:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	s = c8
	goto i
T:
	if ae == 0 {
		goto aO
	}
	if r&64 != 0 {
		goto aP
	}
	a3 = 28
aQ:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a3))))
	s = c4
	goto i
W:
	a2 = 20
	goto X
aO:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	s = c6
	goto i
aP:
	a3 = 20
	goto aQ
aK:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a5 = c9
	goto aN
aL:
	a4 = 20
	goto aM
Y:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	df = m.G21
	if de == df {
		goto aR
	}
	ah = 0
	bd = c + 60
	u = k
	be = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ah
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dh
	v = Fn8842(m, u, bd, be)
	a = m.M
	Fn8822(m, ah)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	w = 0
	if v == w {
		d = w
		e = t
		goto c
	}
	ai = 0
	Fn8883(m, v, ai, ai, ai)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		d = w
		e = t
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		d = w
		e = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = w
	e = t
	goto c
aR:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a9 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a9 + 1
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ba {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ba + 1
aU:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	ah = ag
	bd = c + 56
	u = af
	be = 2
	goto aS
}
func Fn9476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bO, b, bP, S, T, am, bQ, bR, l, F, bS, bT, bU, G, an int32
	var e, U, bV, ao, bW, ap, bX, H, bY, bZ, b0, aq, ar, b1, h, b2 int32
	var b3, b4, b5, as, at, au, av, aw, b6, I, b7, ax, b8, b9, n, x int32
	var ay, az, ca, aA, cb, cc, i, k, cd, aB, aC, o, ce, aD, aE, aF int32
	var c, cf, aG, aH, p, aI, aJ, aK, J, cg, q, aL, ch, K, V, aM int32
	var aN, aO, aP, y, u, aQ, aR, aS, z, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, A, ci, W, r, cj, a2, X, a3, Y, a4, ck, L, s, t int32
	var cl, a5, cm, a6, cn, co, d, Z, cp, cq, cr, aa, a7, a8, ab, cs int32
	var ac, B, a9, ba, C, ct, ad, ae, bb, bc, af, ag, ah, D, j, bd int32
	var be, bf, bg, cu, cv, cw, cx, bh, bi, bj, N, ai, bk, bl, bm, bn int32
	var bo, bp, cy, bq, cz, br, cA, cB, aj, bs, bt, cC, ak, cD, cE, bu int32
	var cF, cG, cH, cI, v, bv, bw, bx, by, cJ, cK, bz, bA, bB, bC, bD int32
	var cL, cM, f, O, bE, bF, w, P, bG, bH, Q, bI, bJ, bK, g, R int32
	var bL, bM, bN, E int32
	var cN int64
	_, _ = bU, b0
	al = 0
	bO = m.G0
	b = bO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	bP = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	if l3 == al {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 78756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 95378
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, H+94797, b)
	a = m.M
c:
	bN = m.G1
	Fn9351(m, bN+78506, 224, bN+3646)
	a = m.M
	E = 0
e:
	m.G0 = b + 80
	return E
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if h != 0 {
		goto L
	}
	w = 225
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bK = m.G1
	Fn9351(m, bK+78506, w, bK+3646)
	a = m.M
	g = 0
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		E = g
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		E = g
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		E = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = g
	goto e
M:
	b1 = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	h = b1
	goto r
N:
	if l == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
h:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	bV = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[201])))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ap == U {
		goto M
	}
	bX = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	h = bX
	goto r
p:
	if l2 != 1 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	e = G
	goto h
q:
	bQ = m.G1
	bR = Fn9438(m, l3, l1+l2<<2, b+56, b+52, l2, S, bQ+78756)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < 0 {
		goto N
	}
	if l2 != 0 {
		e = l
		goto h
	}
	if l != 0 {
		e = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 78756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 95378
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, F+94797, b+32)
	a = m.M
	goto c
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto q
L:
	b2 = m.G12
	if h == b2 {
		goto s
	}
	b3 = m.G11
	if h == b3 {
		goto s
	}
	b4 = m.G5
	if h != b4 {
		goto Q
	}
s:
	b5 = m.G12
	at = base.B2i32(h == b5)
R:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if at == aw {
		goto S
	}
	b7 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[202])))
	if I == 0 {
		goto T
	}
	b8 = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	n = b8
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	if n != 0 {
		goto V
	}
	w = 226
	goto d
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		w = f
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		w = f
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		w = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	w = f
	goto d
Q:
	as = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= as {
		at = as
		goto R
	}
	f = 225
	goto a
S:
	ca = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[203])))
	if I == 0 {
		goto W
	}
	cb = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	i = cb
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	k = 227
	if i == 0 {
		f = k
		goto a
	}
	cd = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[204])))
	o = m.Env.X_PyType_Lookup(m, aB, aC)
	a = m.M
	if o == 0 {
		goto Y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+136))
	if aD != 0 {
		goto Z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		c = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE + 1
	c = o
u:
	cf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[205])))
	p = m.Env.X_PyType_Lookup(m, aG, aH)
	a = m.M
	if p == 0 {
		goto aa
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+136))
	if aJ != 0 {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	q = p
	aL = aI
ad:
	ch = m.G21
	if aL == ch {
		goto ae
	}
	y = q
	u = 0
	aQ = b + 60
	aR = -2147483648
af:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	z = Fn9344(m, y, aQ, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	if u == aS {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if z == aX {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(A)+92))
	W = ci
ag:
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	if r == 0 {
		goto ah
	}
	cj = m.G5
	if r != cj {
		goto ai
	}
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a2 != 0 {
		W = a2
		goto ag
	}
	X = 0
	L = X
	s = X
	t = X
aj:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[202])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a6 == 0 {
		goto ak
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, e, a5)
	a = m.M
	d = cn
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	Z = 0
	if d == Z {
		ad = Z
		ae = Z
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G30
	if cp != cq {
		goto z
	}
	cr = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if cr == 0 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		a8 = aa
		goto am
	}
	a7 = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	a8 = a7
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	ac = a8
	B = d
an:
	if 1073741823 < ac {
		goto A
	}
	a9 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	C = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	if C != 0 {
		goto ao
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = ct
	ae = ba
y:
	Fn9332(m, ad)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	Fn9332(m, ae)
	a = m.M
	bc = m.G1
	Fn9351(m, bc+78506, 228, bc+3646)
	a = m.M
	Fn9457(m, A, b+72, b+76, b+68)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	D = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if D == bb {
		goto k
	}
	j = Fn9387(m, c, D)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	if j == 0 {
		goto k
	}
	cu = m.G12
	if j == cu {
		goto D
	}
	cv = m.G11
	if j == cv {
		goto D
	}
	cw = m.G5
	if j != cw {
		goto ap
	}
D:
	cx = m.G12
	aj = base.B2i32(j == cx)
aq:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if aj < 0 {
		goto k
	}
	if aj != 0 {
		goto ar
	}
	cC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9376(m, cC, af, ag, ah)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
k:
	Fn9469(m, A, s, L, t)
	a = m.M
	f = k
	goto a
T:
	b9 = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	n = b9
	goto U
V:
	x = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if x == 0 {
		f = 226
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		g = x
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		g = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = x
	goto b
W:
	cc = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	i = cc
	goto X
Y:
	cL = m.G4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetObject(m, cM, aC)
	a = m.M
	f = k
	goto a
Z:
	aF = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, o, i, aB)
	a = m.M
	if aF == 0 {
		f = k
		goto a
	}
	c = aF
	goto u
ar:
	Fn9332(m, af)
	a = m.M
	Fn9332(m, ag)
	a = m.M
	Fn9332(m, ah)
	a = m.M
	Fn9469(m, A, s, L, t)
	a = m.M
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		g = bB
		goto b
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	g = bD
	goto b
j:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		f = k
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
	goto a
aa:
	cJ = m.G4
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetObject(m, cK, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
ab:
	J = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, p, i, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q = J
	aL = cg
	goto ad
ae:
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
as:
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aN + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	y = K
	u = V
	aQ = b + 56
	aR = 1
	goto af
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a3 + 1
au:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
av:
	ck = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	L = r
	s = Y
	t = ck
	goto aj
ak:
	co = m.Env.PyObject_GetAttr(m, e, a5)
	a = m.M
	d = co
	goto al
l:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if v == 0 {
		f = k
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		g = C
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		g = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = C
	goto b
aw:
	cD = m.G1
	cE = m.Env.Py_EnterRecursiveCall(m, cD+12646)
	a = m.M
	if cE != 0 {
		goto H
	}
	bu = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		v = bu
		goto l
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF != 0 {
		goto H
	}
	cG = m.G1
	cH = m.G14
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+45831)
	a = m.M
H:
	v = 0
	goto l
ap:
	cB = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aj = cB
	goto aq
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	bj = *(*int32)(unsafe.Add(a, uint32(A)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = L
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	if N == ai {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	cy = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[206])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cz)+64))
	if br != 0 {
		goto aw
	}
	cA = m.Env.PyObject_Call(m, c, bq, int32(0))
	a = m.M
	v = cA
	goto l
z:
	ab = m.Env.PySequence_List(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab == 0 {
		ad = 0
		ae = d
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = cs
	B = ab
	goto an
}
func Fn10320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, b, at, cc, F, au, W, av, X, aw, cd, ce, Y, ax, Z, ay int32
	var G, cf, cg, ch, ci, cj, az, aa, ab, aA, ck, aB, aC, ac, p, q int32
	var cl, cm, cn, co, aD, cp, aE, c, ad, cq, aF, cr, cs, g, aG, ct int32
	var aH, cu, aI, cv, cw, i, H, cx, aJ, cy, aK, cz, cA, d, cB, aL int32
	var cC, aM, cD, cE, f, cF, aN, cG, aO, cH, cI, h, aP, cJ, ae, cK int32
	var A, aQ, aR, cL, cM, cN, aS, j, cO, aT, cP, aU, cQ, cR, l, I int32
	var aV, cS, cT, af, ag, aW, aX, aY, aZ, r, a0, n, a1, cU, o, a2 int32
	var e, a3, a4, a5, a6, a7, a8, a9, ba, ah, bb, bc, bd, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, J, be, bf, ai, c3, K, bg, bh, bi, k, c4 int32
	var c5, aj, ak, bj, bk, bl, bm, B, s, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, L, N int32
	var O, P, Q, al, am, an, ao, ap, aq, bI, t, u, v, w, ar, x int32
	var y, z, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, as, b1, C, R, b2, b3, S, b4, b5, D, T, c6 int32
	var c7, c8, U, b6, b7, V, b8, b9, ca, E int32
	var c9 int64
	_, _ = ch, c8
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	c9 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	if l3 == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto t
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 24961
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+94797, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
g:
	ca = m.G1
	Fn10200(m, ca+8947, 372, ca+1213)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, T+94797, b+32)
	a = m.M
	goto c
R:
	D = p + 2
	goto a
S:
	D = p + 3
	goto a
f:
	cp = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[209])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aF == 0 {
		goto T
	}
	cr = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, ad, aE)
	a = m.M
	g = cr
U:
	aG = 373
	if g == 0 {
		as = aG
		goto v
	}
	ct = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[210])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aI == 0 {
		goto V
	}
	cv = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	i = cv
W:
	H = 0
	if i != 0 {
		goto X
	}
	bE = 374
Y:
	bF = 0
	bG = bE
Z:
	bH = 0
	L = H
	N = bF
	O = bG
	P = bH
	Q = bH
h:
	al = L
	am = N
	an = O
	ao = P
	ap = Q
	aq = 0
w:
	bI = 0
	t = bI
	u = al
	v = bI
	w = am
	ar = an
	x = ao
	y = ap
	z = aq
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if w == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	as = ar
v:
	b1 = m.G1
	Fn10200(m, b1+8947, as, b1+1213)
	a = m.M
	C = 0
aa:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		E = C
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		E = C
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = C
	goto e
z:
	az = (2 - l2) & 3
	if az == 0 {
		ac = l2
		goto ab
	}
	aa = l2
	ab = b + 56 + l2<<2
	aA = az
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ck == 0 {
		D = aa
		goto a
	}
	aB = aa + 1
	aC = aA + -1
	if aC != 0 {
		aa = aB
		ab = ab + 4
		aA = aC
		goto ac
	}
	ac = aB
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = ac
	q = b + 56 + ac<<2
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if cl == 0 {
		D = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cm != 0 {
		goto ae
	}
	D = p + 1
	goto a
O:
	ci = m.G1
	cj = Fn10285(m, l3, au, b+64, b+56, l2, F, ci+9265)
	a = m.M
	if cj < 0 {
		goto c
	}
	goto z
t:
	if l2 != 2 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto f
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cd = m.G1
	ce = Fn10285(m, l3, au, b+64, b+56, l2, F, cd+9265)
	a = m.M
	if ce < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto u
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cn == 0 {
		goto R
	}
	co = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if co == 0 {
		goto S
	}
	aD = p + 4
	if aD != 2 {
		p = aD
		q = q + 16
		goto ad
	}
	goto f
T:
	cs = m.Env.PyObject_GetAttr(m, ad, aE)
	a = m.M
	g = cs
	goto U
V:
	cw = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	i = cw
	goto W
X:
	cx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[211])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aK == 0 {
		goto aj
	}
	cz = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	d = cz
ak:
	if d != 0 {
		goto al
	}
	bE = 375
	goto Y
aj:
	cA = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	d = cA
	goto ak
al:
	cB = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[212])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aM == 0 {
		goto am
	}
	cD = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	f = cD
an:
	if f != 0 {
		goto ao
	}
	bF = d
	bG = 376
	goto Z
am:
	cE = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cE
	goto an
ao:
	cF = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[213])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aO == 0 {
		goto ap
	}
	cH = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	h = cH
aq:
	if h != 0 {
		goto ar
	}
	L = H
	N = d
	O = 377
	P = f
	Q = 0
	goto h
ap:
	cI = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	h = cI
	goto aq
ar:
	aP = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[214])))
	ae = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[215])))
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ae, cK)
	a = m.M
	if A == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		j = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	j = A
A:
	cO = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[216])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aU == 0 {
		goto at
	}
	cQ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	l = cQ
au:
	I = 378
	if l != 0 {
		goto av
	}
	aV = 0
	t = j
	u = H
	v = aV
	w = d
	ar = I
	x = f
	y = h
	z = aV
	goto x
B:
	L = H
	N = d
	O = 378
	P = f
	Q = h
	goto h
as:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aw
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aR, cM)
	a = m.M
	if cN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn10203(m, ae)
	a = m.M
	if aS == 0 {
		goto B
	}
	j = aS
	goto A
at:
	cR = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	l = cR
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cT = m.G21
	if cS == cT {
		goto ax
	}
	r = j
	a0 = b + 68
	n = 0
	a1 = -2147483648
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cU = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[217])))
	if o == 0 {
		bb = r
		bc = l
		bd = n
		goto az
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
aA:
	e = m.Env.PyObject_Vectorcall(m, r, a0, a1, o)
	a = m.M
	if n == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if e != 0 {
		goto aB
	}
	ah = 0
	bb = ah
	bc = ah
	bd = ah
az:
	t = bb
	u = 0
	v = bc
	w = d
	ar = I
	x = f
	y = h
	z = bd
	goto x
ax:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	r = af
	a0 = b + 64
	n = ag
	a1 = 1
	goto ay
aB:
	cV = m.G5
	if e == cV {
		cW = m.G1
		cX = m.G10
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		m.Env.PyErr_SetString(m, cY, cW+55662)
		a = m.M
		cZ = m.G5
		al = cZ
		am = d
		an = I
		ao = f
		ap = h
		aq = 0
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = m.G9
	if c0 != c1 {
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c2 != 1 {
		goto aF
	}
	k = e
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = m.G21
	if c4 == c5 {
		goto aG
	}
	B = g
	s = 0
	bn = b + 64 | 4
	bo = -2147483644
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bp = m.Env.PyObject_VectorcallDict(m, B, bn, bo, k)
	a = m.M
	if s == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if bp != 0 {
		C = bp
		goto aa
	}
	as = aG
	goto v
M:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = bi
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c3 = m.G9
	K = Fn10190(m, c3, b+68, -2147483647, ai)
	a = m.M
	if K != 0 {
		goto aI
	}
	al = e
	am = d
	an = 373
	ao = f
	ap = h
	aq = ai
	goto w
aF:
	J = m.Env.PyDict_Copy(m, e)
	a = m.M
	if J == 0 {
		L = e
		N = d
		O = I
		P = f
		Q = h
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		k = J
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf == 0 {
		bi = J
		goto M
	}
	k = J
	goto b
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		k = K
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		k = K
		goto b
	}
	bi = K
	goto M
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bj + 1
aJ:
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	B = aj
	s = ak
	bn = b + 64
	bo = 5
	goto aH
}
func Fn10322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, b, at, cc, F, au, W, av, X, aw, cd, ce, Y, ax, Z, ay int32
	var G, cf, cg, ch, ci, cj, az, aa, ab, aA, ck, aB, aC, ac, p, q int32
	var cl, cm, cn, co, aD, cp, aE, c, ad, cq, aF, cr, cs, g, aG, ct int32
	var aH, cu, aI, cv, cw, i, H, cx, aJ, cy, aK, cz, cA, d, cB, aL int32
	var cC, aM, cD, cE, f, cF, aN, cG, aO, cH, cI, h, aP, cJ, ae, cK int32
	var A, aQ, aR, cL, cM, cN, aS, j, cO, aT, cP, aU, cQ, cR, l, I int32
	var aV, cS, cT, af, ag, aW, aX, aY, aZ, r, a0, n, a1, cU, o, a2 int32
	var e, a3, a4, a5, a6, a7, a8, a9, ba, ah, bb, bc, bd, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, J, be, bf, ai, c3, K, bg, bh, bi, k, c4 int32
	var c5, aj, ak, bj, bk, bl, bm, B, s, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, L, N int32
	var O, P, Q, al, am, an, ao, ap, aq, bI, t, u, v, w, ar, x int32
	var y, z, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, as, b1, C, R, b2, b3, S, b4, b5, D, T, c6 int32
	var c7, c8, U, b6, b7, V, b8, b9, ca, E int32
	var c9 int64
	_, _ = ch, c8
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	c9 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	if l3 == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto t
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 24961
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+94797, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
g:
	ca = m.G1
	Fn10200(m, ca+8850, 411, ca+1213)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, T+94797, b+32)
	a = m.M
	goto c
R:
	D = p + 2
	goto a
S:
	D = p + 3
	goto a
f:
	cp = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[218])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aF == 0 {
		goto T
	}
	cr = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, ad, aE)
	a = m.M
	g = cr
U:
	aG = 412
	if g == 0 {
		as = aG
		goto v
	}
	ct = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[210])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aI == 0 {
		goto V
	}
	cv = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	i = cv
W:
	H = 0
	if i != 0 {
		goto X
	}
	bE = 413
Y:
	bF = 0
	bG = bE
Z:
	bH = 0
	L = H
	N = bF
	O = bG
	P = bH
	Q = bH
h:
	al = L
	am = N
	an = O
	ao = P
	ap = Q
	aq = 0
w:
	bI = 0
	t = bI
	u = al
	v = bI
	w = am
	ar = an
	x = ao
	y = ap
	z = aq
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if w == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	as = ar
v:
	b1 = m.G1
	Fn10200(m, b1+8850, as, b1+1213)
	a = m.M
	C = 0
aa:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		E = C
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		E = C
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = C
	goto e
z:
	az = (2 - l2) & 3
	if az == 0 {
		ac = l2
		goto ab
	}
	aa = l2
	ab = b + 56 + l2<<2
	aA = az
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ck == 0 {
		D = aa
		goto a
	}
	aB = aa + 1
	aC = aA + -1
	if aC != 0 {
		aa = aB
		ab = ab + 4
		aA = aC
		goto ac
	}
	ac = aB
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = ac
	q = b + 56 + ac<<2
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if cl == 0 {
		D = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cm != 0 {
		goto ae
	}
	D = p + 1
	goto a
O:
	ci = m.G1
	cj = Fn10285(m, l3, au, b+64, b+56, l2, F, ci+9265)
	a = m.M
	if cj < 0 {
		goto c
	}
	goto z
t:
	if l2 != 2 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto f
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cd = m.G1
	ce = Fn10285(m, l3, au, b+64, b+56, l2, F, cd+9265)
	a = m.M
	if ce < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto u
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cn == 0 {
		goto R
	}
	co = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if co == 0 {
		goto S
	}
	aD = p + 4
	if aD != 2 {
		p = aD
		q = q + 16
		goto ad
	}
	goto f
T:
	cs = m.Env.PyObject_GetAttr(m, ad, aE)
	a = m.M
	g = cs
	goto U
V:
	cw = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	i = cw
	goto W
X:
	cx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[211])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aK == 0 {
		goto aj
	}
	cz = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	d = cz
ak:
	if d != 0 {
		goto al
	}
	bE = 414
	goto Y
aj:
	cA = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	d = cA
	goto ak
al:
	cB = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[212])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aM == 0 {
		goto am
	}
	cD = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	f = cD
an:
	if f != 0 {
		goto ao
	}
	bF = d
	bG = 415
	goto Z
am:
	cE = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cE
	goto an
ao:
	cF = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[213])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aO == 0 {
		goto ap
	}
	cH = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	h = cH
aq:
	if h != 0 {
		goto ar
	}
	L = H
	N = d
	O = 416
	P = f
	Q = 0
	goto h
ap:
	cI = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	h = cI
	goto aq
ar:
	aP = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[214])))
	ae = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[215])))
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ae, cK)
	a = m.M
	if A == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		j = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	j = A
A:
	cO = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[216])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aU == 0 {
		goto at
	}
	cQ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	l = cQ
au:
	I = 417
	if l != 0 {
		goto av
	}
	aV = 0
	t = j
	u = H
	v = aV
	w = d
	ar = I
	x = f
	y = h
	z = aV
	goto x
B:
	L = H
	N = d
	O = 417
	P = f
	Q = h
	goto h
as:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aw
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aR, cM)
	a = m.M
	if cN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn10203(m, ae)
	a = m.M
	if aS == 0 {
		goto B
	}
	j = aS
	goto A
at:
	cR = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	l = cR
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cT = m.G21
	if cS == cT {
		goto ax
	}
	r = j
	a0 = b + 68
	n = 0
	a1 = -2147483648
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cU = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[217])))
	if o == 0 {
		bb = r
		bc = l
		bd = n
		goto az
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
aA:
	e = m.Env.PyObject_Vectorcall(m, r, a0, a1, o)
	a = m.M
	if n == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if e != 0 {
		goto aB
	}
	ah = 0
	bb = ah
	bc = ah
	bd = ah
az:
	t = bb
	u = 0
	v = bc
	w = d
	ar = I
	x = f
	y = h
	z = bd
	goto x
ax:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	r = af
	a0 = b + 64
	n = ag
	a1 = 1
	goto ay
aB:
	cV = m.G5
	if e == cV {
		cW = m.G1
		cX = m.G10
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		m.Env.PyErr_SetString(m, cY, cW+55662)
		a = m.M
		cZ = m.G5
		al = cZ
		am = d
		an = I
		ao = f
		ap = h
		aq = 0
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = m.G9
	if c0 != c1 {
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c2 != 1 {
		goto aF
	}
	k = e
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = m.G21
	if c4 == c5 {
		goto aG
	}
	B = g
	s = 0
	bn = b + 64 | 4
	bo = -2147483644
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bp = m.Env.PyObject_VectorcallDict(m, B, bn, bo, k)
	a = m.M
	if s == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if bp != 0 {
		C = bp
		goto aa
	}
	as = aG
	goto v
M:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = bi
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c3 = m.G9
	K = Fn10190(m, c3, b+68, -2147483647, ai)
	a = m.M
	if K != 0 {
		goto aI
	}
	al = e
	am = d
	an = 412
	ao = f
	ap = h
	aq = ai
	goto w
aF:
	J = m.Env.PyDict_Copy(m, e)
	a = m.M
	if J == 0 {
		L = e
		N = d
		O = I
		P = f
		Q = h
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		k = J
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf == 0 {
		bi = J
		goto M
	}
	k = J
	goto b
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		k = K
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		k = K
		goto b
	}
	bi = K
	goto M
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bj + 1
aJ:
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	B = aj
	s = ak
	bn = b + 64
	bo = 5
	goto aH
}
func Fn10331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, b, at, cc, F, au, W, av, X, aw, cd, ce, Y, ax, Z, ay int32
	var G, cf, cg, ch, ci, cj, az, aa, ab, aA, ck, aB, aC, ac, p, q int32
	var cl, cm, cn, co, aD, cp, aE, c, ad, cq, aF, cr, cs, g, aG, ct int32
	var aH, cu, aI, cv, cw, i, H, cx, aJ, cy, aK, cz, cA, d, cB, aL int32
	var cC, aM, cD, cE, f, cF, aN, cG, aO, cH, cI, h, aP, cJ, ae, cK int32
	var A, aQ, aR, cL, cM, cN, aS, j, cO, aT, cP, aU, cQ, cR, l, I int32
	var aV, cS, cT, af, ag, aW, aX, aY, aZ, r, a0, n, a1, cU, o, a2 int32
	var e, a3, a4, a5, a6, a7, a8, a9, ba, ah, bb, bc, bd, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, J, be, bf, ai, c3, K, bg, bh, bi, k, c4 int32
	var c5, aj, ak, bj, bk, bl, bm, B, s, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, L, N int32
	var O, P, Q, al, am, an, ao, ap, aq, bI, t, u, v, w, ar, x int32
	var y, z, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, as, b1, C, R, b2, b3, S, b4, b5, D, T, c6 int32
	var c7, c8, U, b6, b7, V, b8, b9, ca, E int32
	var c9 int64
	_, _ = ch, c8
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	c9 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	if l3 == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto t
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 24961
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+94797, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
g:
	ca = m.G1
	Fn10200(m, ca+9200, 549, ca+1213)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, T+94797, b+32)
	a = m.M
	goto c
R:
	D = p + 2
	goto a
S:
	D = p + 3
	goto a
f:
	cp = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[219])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aF == 0 {
		goto T
	}
	cr = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, ad, aE)
	a = m.M
	g = cr
U:
	aG = 550
	if g == 0 {
		as = aG
		goto v
	}
	ct = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[210])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aI == 0 {
		goto V
	}
	cv = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	i = cv
W:
	H = 0
	if i != 0 {
		goto X
	}
	bE = 551
Y:
	bF = 0
	bG = bE
Z:
	bH = 0
	L = H
	N = bF
	O = bG
	P = bH
	Q = bH
h:
	al = L
	am = N
	an = O
	ao = P
	ap = Q
	aq = 0
w:
	bI = 0
	t = bI
	u = al
	v = bI
	w = am
	ar = an
	x = ao
	y = ap
	z = aq
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if w == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	as = ar
v:
	b1 = m.G1
	Fn10200(m, b1+9200, as, b1+1213)
	a = m.M
	C = 0
aa:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		E = C
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		E = C
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = C
	goto e
z:
	az = (2 - l2) & 3
	if az == 0 {
		ac = l2
		goto ab
	}
	aa = l2
	ab = b + 56 + l2<<2
	aA = az
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ck == 0 {
		D = aa
		goto a
	}
	aB = aa + 1
	aC = aA + -1
	if aC != 0 {
		aa = aB
		ab = ab + 4
		aA = aC
		goto ac
	}
	ac = aB
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = ac
	q = b + 56 + ac<<2
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if cl == 0 {
		D = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cm != 0 {
		goto ae
	}
	D = p + 1
	goto a
O:
	ci = m.G1
	cj = Fn10285(m, l3, au, b+64, b+56, l2, F, ci+9265)
	a = m.M
	if cj < 0 {
		goto c
	}
	goto z
t:
	if l2 != 2 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto f
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cd = m.G1
	ce = Fn10285(m, l3, au, b+64, b+56, l2, F, cd+9265)
	a = m.M
	if ce < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto u
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cn == 0 {
		goto R
	}
	co = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if co == 0 {
		goto S
	}
	aD = p + 4
	if aD != 2 {
		p = aD
		q = q + 16
		goto ad
	}
	goto f
T:
	cs = m.Env.PyObject_GetAttr(m, ad, aE)
	a = m.M
	g = cs
	goto U
V:
	cw = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	i = cw
	goto W
X:
	cx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[211])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aK == 0 {
		goto aj
	}
	cz = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	d = cz
ak:
	if d != 0 {
		goto al
	}
	bE = 552
	goto Y
aj:
	cA = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	d = cA
	goto ak
al:
	cB = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[212])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aM == 0 {
		goto am
	}
	cD = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	f = cD
an:
	if f != 0 {
		goto ao
	}
	bF = d
	bG = 553
	goto Z
am:
	cE = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cE
	goto an
ao:
	cF = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[213])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aO == 0 {
		goto ap
	}
	cH = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	h = cH
aq:
	if h != 0 {
		goto ar
	}
	L = H
	N = d
	O = 554
	P = f
	Q = 0
	goto h
ap:
	cI = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	h = cI
	goto aq
ar:
	aP = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[214])))
	ae = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[215])))
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ae, cK)
	a = m.M
	if A == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		j = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	j = A
A:
	cO = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[216])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aU == 0 {
		goto at
	}
	cQ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	l = cQ
au:
	I = 555
	if l != 0 {
		goto av
	}
	aV = 0
	t = j
	u = H
	v = aV
	w = d
	ar = I
	x = f
	y = h
	z = aV
	goto x
B:
	L = H
	N = d
	O = 555
	P = f
	Q = h
	goto h
as:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aw
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aR, cM)
	a = m.M
	if cN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn10203(m, ae)
	a = m.M
	if aS == 0 {
		goto B
	}
	j = aS
	goto A
at:
	cR = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	l = cR
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cT = m.G21
	if cS == cT {
		goto ax
	}
	r = j
	a0 = b + 68
	n = 0
	a1 = -2147483648
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cU = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[217])))
	if o == 0 {
		bb = r
		bc = l
		bd = n
		goto az
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
aA:
	e = m.Env.PyObject_Vectorcall(m, r, a0, a1, o)
	a = m.M
	if n == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if e != 0 {
		goto aB
	}
	ah = 0
	bb = ah
	bc = ah
	bd = ah
az:
	t = bb
	u = 0
	v = bc
	w = d
	ar = I
	x = f
	y = h
	z = bd
	goto x
ax:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	r = af
	a0 = b + 64
	n = ag
	a1 = 1
	goto ay
aB:
	cV = m.G5
	if e == cV {
		cW = m.G1
		cX = m.G10
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		m.Env.PyErr_SetString(m, cY, cW+55662)
		a = m.M
		cZ = m.G5
		al = cZ
		am = d
		an = I
		ao = f
		ap = h
		aq = 0
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = m.G9
	if c0 != c1 {
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c2 != 1 {
		goto aF
	}
	k = e
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = m.G21
	if c4 == c5 {
		goto aG
	}
	B = g
	s = 0
	bn = b + 64 | 4
	bo = -2147483644
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bp = m.Env.PyObject_VectorcallDict(m, B, bn, bo, k)
	a = m.M
	if s == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if bp != 0 {
		C = bp
		goto aa
	}
	as = aG
	goto v
M:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = bi
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c3 = m.G9
	K = Fn10190(m, c3, b+68, -2147483647, ai)
	a = m.M
	if K != 0 {
		goto aI
	}
	al = e
	am = d
	an = 550
	ao = f
	ap = h
	aq = ai
	goto w
aF:
	J = m.Env.PyDict_Copy(m, e)
	a = m.M
	if J == 0 {
		L = e
		N = d
		O = I
		P = f
		Q = h
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		k = J
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf == 0 {
		bi = J
		goto M
	}
	k = J
	goto b
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		k = K
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		k = K
		goto b
	}
	bi = K
	goto M
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bj + 1
aJ:
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	B = aj
	s = ak
	bn = b + 64
	bo = 5
	goto aH
}
func Fn11994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, bV, b, bW, aj, ak, aw, al, bX, bY, p, W, bZ, b0, b1, X int32
	var ax, d, b2, ay, b3, az, b4, Y, b5, b6, b7, aA, aB, b8, q, aC int32
	var G, am, aD, aE, c, b9, aF, ca, aG, cb, A, aH, cc, cd, ce, cf int32
	var cg, ch, aI, ci, aJ, cj, ck, B, aK, aL, Z, an, cl, cm, cn, aM int32
	var aN, co, cp, r, aO, aP, aQ, aR, aa, cq, aS, aT, cr, aU, cs, aV int32
	var ct, cu, f, aW, ab, aX, cv, aY, aZ, j, cw, cx, a0, a1, a2, a3 int32
	var a4, a5, a6, s, a7, cy, H, cz, cA, cB, cC, cD, C, a8, a9, ba int32
	var bb, cE, I, ac, bc, bd, be, bf, bg, cF, bh, cG, bi, cH, cI, g int32
	var cJ, bj, cK, bk, cL, cM, k, bl, bm, cN, ao, ad, cO, cP, cQ, bn int32
	var e, bo, bp, cR, bq, cS, br, cT, cU, h, cV, bs, cW, bt, cX, cY int32
	var t, bu, bv, cZ, ae, c0, c1, c2, bw, i, bx, by, c3, c4, l, ap int32
	var c5, c6, c7, bz, bA, c8, c9, da, aq, ar, as, at, bB, af, bC, bD int32
	var bE, bF, bG, bH, J, K, L, bI, u, n, v, w, x, bJ, bK, N int32
	var O, P, Q, bL, bM, R, S, T, D, E, F, bN, bO, U, ag, bP int32
	var au, y, z, bQ, bR, o, ah, bS, bT, bU, V int32
	var db, ai int64
	_, _, _, _, _ = b1, b7, cb, cg, cw
	av = 0
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bW = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	if l3 == av {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto a
	}
	if aj == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y + 95378
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, Y+94797, b+16)
	a = m.M
a:
	bU = m.G1
	Fn11778(m, bU+77450, 329, bU+2537)
	a = m.M
	V = 0
f:
	m.G0 = b + 112
	return V
p:
	if q != 0 {
		goto K
	}
	aC = m.G1
	Fn11778(m, aC+77450, 330, aC+2537)
	a = m.M
L:
	o = 0
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		V = o
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bS {
		V = o
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		V = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	V = o
	goto f
M:
	b8 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	q = b8
	goto p
N:
	if p == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
k:
	b2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[221])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if az == 0 {
		goto M
	}
	b4 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	q = b4
	goto p
n:
	if l2 != 1 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	d = X
	goto k
o:
	al = 0
	bX = m.G1
	bY = Fn11892(m, l3, l1+l2<<2, b+80, al, b+76, l2, aj, bX+77959, al)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bY < al {
		goto N
	}
	if l2 != 0 {
		d = p
		goto k
	}
	if p != 0 {
		d = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 95378
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, W+94797, b+48)
	a = m.M
	goto a
I:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto o
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		o = y
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		o = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = y
	goto g
h:
	bP = m.G1
	Fn11778(m, bP+77450, ag, bP+2537)
	a = m.M
	au = 0
	if U == au {
		o = au
		goto g
	}
	y = au
	z = U
	goto c
i:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		U = E
		ag = F
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		U = E
		ag = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	U = E
	ag = F
	goto h
j:
	if R == 0 {
		U = S
		ag = T
		goto h
	}
	D = R
	E = S
	F = T
	goto i
l:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		R = N
		S = O
		T = Q
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		R = N
		S = O
		T = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	R = N
	S = O
	T = Q
	goto j
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if w == 0 {
		R = u
		S = v
		T = x
		goto j
	}
	N = u
	O = v
	P = w
	Q = x
	goto l
d:
	bI = m.G1
	Fn11778(m, bI+77450, L, bI+2537)
	a = m.M
	y = 0
	z = c
	goto c
e:
	u = 0
	n = J
	v = c
	w = aa
	x = K
	goto b
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	cF = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[227])))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bi == 0 {
		goto R
	}
	cH = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	g = cH
S:
	if g != 0 {
		goto T
	}
	L = 333
	goto d
m:
	ac = 332
	bc = m.G1
	Fn11778(m, bc+31925, ac, bc+2537)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		J = f
		K = ac
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		J = f
		K = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = f
	K = ac
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
U:
	cy = m.G2
	H = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[228])))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[229])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[230])))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[231])))
	cD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[232])))
	C = Fn11977(m, cz, cy+6502, cA, s, cB, cC, cD)
	a = m.M
	if C == 0 {
		I = s
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	cE = m.Env.PyList_Extend(m, c, C)
	a = m.M
	if cE != -1 {
		goto Q
	}
	D = C
	E = c
	F = 332
	goto i
K:
	G = m.Env.PyObject_Repr(m, q)
	a = m.M
	if G == 0 {
		am = 0
		u = am
		n = q
		v = am
		w = am
		x = 330
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b9))) = G
	aF = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[222])))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[223])))
	cb = m.Env.PyObject_GetOptionalAttr(m, ca, aG, b+80)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A != 0 {
		goto W
	}
	aH = 331
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc != 0 {
		L = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	cd = m.G1
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, cd+64208, b)
	a = m.M
	L = aH
	goto d
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	a6 = m.G1
	Fn11778(m, a6+77450, 330, a6+2537)
	a = m.M
	goto L
W:
	ch = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[224])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aJ == 0 {
		goto X
	}
	cj = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	B = cj
Y:
	if B != 0 {
		goto Z
	}
	N = 0
	O = c
	P = A
	Q = 331
	goto l
X:
	ck = m.Env.PyObject_GetAttr(m, d, aI)
	a = m.M
	B = ck
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aK = b + 84
	aL = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[225])))
	an = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[226])))
	if an != cl {
		goto aa
	}
	aM = 24
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(Z+aM)))
	if aN == 0 {
		goto x
	}
	co = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, Z, aK, -2147483646, 0)
	a = m.M
	r = co
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if r != 0 {
		goto ad
	}
	L = 331
	goto d
x:
	cp = m.Env.PyObject_VectorcallDict(m, Z, aK, int32(-2147483646), int32(0))
	a = m.M
	r = cp
	goto ac
aa:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if cm&8 == 0 {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(an)+28))
	aM = cn
	goto ab
ad:
	aa = 0
	cq = m.Env.PyList_Extend(m, c, r)
	a = m.M
	if cq == -1 {
		u = 0
		n = r
		v = c
		w = aa
		x = 331
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	cr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[233])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aV == 0 {
		goto ae
	}
	ct = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	f = ct
af:
	if f != 0 {
		goto ag
	}
	L = 332
	goto d
ae:
	cu = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	f = cu
	goto af
ag:
	aW = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[234])))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[235])))
	if aX < 1 {
		goto ah
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if cv == 36 {
		aY = m.G1
		aZ = aX + -1
		*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[235]))) = aZ
		j = *(*int32)(unsafe.Add(a, uint32(aY+935412+aZ<<2)+1676))
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = ai
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = ai
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = ai
		*(*int64)(unsafe.Add(a, uint32(j))) = ai
		cw = m.Env.PyObject_Init(m, j, ab)
		a = m.M
		m.Env.PyObject_GC_Track(m, j)
		a = m.M
		s = j
		goto s
	}
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	a0 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if a0 != 0 {
		s = a0
		goto s
	}
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		I = a1
		goto m
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	I = a3
	goto m
R:
	cI = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	g = cI
	goto S
T:
	cJ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[236])))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bk == 0 {
		goto ai
	}
	cL = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, g, bj)
	a = m.M
	k = cL
aj:
	if k != 0 {
		goto ak
	}
	D = g
	E = c
	F = 333
	goto i
ai:
	cM = m.Env.PyObject_GetAttr(m, g, bj)
	a = m.M
	k = cM
	goto aj
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cN = m.G1
	ao = 333
	ad = m.Env.PyObject_Str(m, k)
	a = m.M
	if ad == 0 {
		J = k
		K = ao
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[237])))
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cQ = m.G20
	if cP == cQ {
		e = ad
		goto al
	}
	bn = Fn11982(m, ad, cO)
	a = m.M
	if bn == 0 {
		J = k
		K = ao
		goto e
	}
	e = bn
al:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cR = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[227])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if br == 0 {
		goto am
	}
	cT = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	h = cT
an:
	if h != 0 {
		goto ao
	}
	D = e
	E = c
	F = 334
	goto i
am:
	cU = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	h = cU
	goto an
ao:
	cV = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[238])))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bt == 0 {
		goto ap
	}
	cX = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, h, bs)
	a = m.M
	t = cX
aq:
	if t != 0 {
		goto ar
	}
	u = e
	n = h
	v = c
	w = aa
	x = 334
	goto b
ap:
	cY = m.Env.PyObject_GetAttr(m, h, bs)
	a = m.M
	t = cY
	goto aq
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	cZ = m.G1
	ae = m.Env.PyObject_Str(m, t)
	a = m.M
	if ae == 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[237])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c2 = m.G20
	if c1 == c2 {
		i = ae
		goto as
	}
	bw = Fn11982(m, ae, c0)
	a = m.M
	if bw == 0 {
		goto E
	}
	i = bw
as:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[239])))
	l = m.Env.PyUnicode_Join(m, c4, c)
	a = m.M
	if l != 0 {
		goto at
	}
	u = e
	n = i
	v = c
	w = aa
	x = 335
	goto b
E:
	N = e
	O = c
	P = t
	Q = 334
	goto l
at:
	ap = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	da = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = 25
	ar = 31
	as = 2
	at = 7
	bB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	af = Fn11983(m, b+80, 6, c8+c9+da+3, bA<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bA)>>(uint(as)%32))&at|(bz<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bz)>>(uint(as)%32))&at)|(bB<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bB)>>(uint(as)%32))&at))
	a = m.M
	if af == 0 {
		u = e
		n = i
		v = c
		w = l
		x = ao
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		y = af
		z = c
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		y = af
		z = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = af
	z = c
	goto c
}
