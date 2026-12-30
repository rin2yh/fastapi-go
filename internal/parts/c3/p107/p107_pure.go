//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p106"
	"unsafe"
)

func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bG, b, bH, Z, aa, ap, ab, bI, bJ, k, I, bK, bL, bM, J int32
	var aq, r, ac, bN, ar, bO, as, bP, K, bQ, bR, bS, at, au, bT, c int32
	var ad, bU, av, bV, bW, bX, aw, bY, bZ, ax, b0, ay, az, aA, aB, l int32
	var aC, aD, b1, b2, ae, af, aE, aF, b3, L, N, x, ag, ah, aG, aH int32
	var aI, j, aJ, aK, aL, aM, y, g, h, d, b4, s, aN, aO, e, aP int32
	var aQ, aR, aS, b5, b6, f, aT, aU, aV, aW, aX, b7, ai, b8, z, aY int32
	var aZ, a0, b9, ca, cb, O, cc, aj, A, a1, a2, a3, cd, ak, ce, B int32
	var a4, a5, cf, cg, ch, a6, i, ci, cj, P, al, a7, a8, a9, ba, bb int32
	var C, bc, bd, be, ck, Q, bf, bg, bh, bi, R, bj, bk, bl, bm, bn int32
	var bo, bp, am, an, S, T, U, V, bq, br, n, o, p, q, W, bs int32
	var bt, D, E, F, G, X, bu, bv, bw, t, u, v, w, bx, by, bz int32
	var bA, bB, bC, Y, bD, bE, bF, H int32
	var cl int64
	_, _, _ = bM, bS, bX
	ao = 0
	bG = m.G0
	b = bG - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	bH = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	if l3 == ao {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 19608
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 104833
	bQ = m.G12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+104287, b+16)
	a = m.M
a:
	bF = m.G1
	Fn269(m, bF+19581, 444, bF+2151)
	a = m.M
	H = 0
b:
	m.G0 = b + 112
	return H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if c != 0 {
		goto L
	}
	ad = 0
	D = ad
	E = ad
	F = ad
	G = 445
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
f:
	bw = m.G1
	Fn269(m, bw+19581, G, bw+2151)
	a = m.M
	t = D
	u = E
	v = 0
	w = F
t:
	if t == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	if u == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	if w == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		H = v
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bD {
		H = v
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bE
	if bE != 0 {
		H = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	H = v
	goto b
M:
	bT = m.Env.PyObject_GetAttr(m, r, ar)
	a = m.M
	c = bT
	goto s
N:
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
j:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	bN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if as == ac {
		goto M
	}
	bP = m.T0[as].(func(*base.Module, int32, int32) int32)(m, r, ar)
	a = m.M
	c = bP
	goto s
q:
	if l2 != 1 {
		goto K
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	r = J
	goto j
r:
	ab = 0
	bI = m.G1
	bJ = Fn401(m, l3, l1+l2<<2, b+80, ab, b+76, l2, Z, bI+19608, ab)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bJ < ab {
		goto N
	}
	if l2 != 0 {
		r = k
		goto j
	}
	if k != 0 {
		r = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 19608
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 104833
	bK = m.G12
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, I+104287, b+48)
	a = m.M
	goto a
J:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto r
L:
	bU = m.G5
	if c != bU {
		goto Q
	}
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 16426
	bV = m.G4
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, av+104538, b)
	a = m.M
R:
	aG = 0
	aH = 445
S:
	aI = 0
	n = aG
	o = aI
	p = aI
	q = aH
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W == 0 {
		D = n
		E = o
		F = p
		G = q
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		D = n
		E = o
		F = p
		G = q
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bt
	if bt != 0 {
		D = n
		E = o
		F = p
		G = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	D = n
	E = o
	F = p
	G = q
	goto c
u:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	g = y
	h = y
	d = y
d:
	b4 = Fn413(m, j, aJ, b+108, b+100, b+104, aK)
	a = m.M
	switch b4 + 1 {
	case 0:
		S = g
		T = h
		U = d
		V = 445
		goto T
	case 1:
		goto U
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if g == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if h == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
V:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	f = m.Env.PyObject_VectorcallMethod(m, b6, b+80, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if f != 0 {
		goto W
	}
	am = d
	an = 446
x:
	S = s
	T = e
	U = am
	V = an
T:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		n = S
		o = T
		p = U
		q = V
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		n = S
		o = T
		p = U
		q = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = S
	o = T
	p = U
	q = V
	goto k
y:
	j = l
	aJ = 0
	aK = aB
	goto u
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G11
	bZ = m.G1
	if aw == bY {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	b0 = m.G33
	if aw != b0 {
		goto Y
	}
X:
	ay = m.Env.PyDict_Size(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 1073741823 {
		goto Z
	}
	x = c
	ag = ay
	ah = 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	if x != 0 {
		j = x
		aJ = ag
		aK = ah
		goto u
	}
	goto R
Y:
	if ax == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aB = 0
	l = m.Env.PyObject_VectorcallMethod(m, ax, b+80, int32(-2147483647), aB)
	a = m.M
	if l != 0 {
		goto ab
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	aG = aC
	aH = 445
	goto S
Z:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az + aA
	x = c
	ag = ay
	ah = aA
	goto z
e:
	x = L
	ag = N
	ah = 0
	goto z
aa:
	b3 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	L = b3
	N = 0
	goto e
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b1 = m.G31
	if aD == b1 {
		goto y
	}
	b2 = m.G32
	if aD == b2 {
		goto y
	}
	ae = m.Env.PyObject_GetIter(m, l)
	a = m.M
	af = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		L = ae
		N = af
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		L = ae
		N = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = ae
	N = af
	goto e
n:
	am = f
	an = 448
	goto x
U:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto A
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		t = g
		u = h
		v = bn
		w = d
		goto t
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	t = g
	u = h
	v = bp
	w = d
	goto t
W:
	if d == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aX = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	ai = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[5])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ai, b8)
	a = m.M
	if z == 0 {
		goto ac
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if aY < 1073741824 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if f == z {
		g = s
		h = e
		d = f
		goto d
	}
B:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	a3 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[6])))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ak, ce)
	a = m.M
	if B == a2 {
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		i = B
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a4 + 1
	i = B
C:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = m.G21
	if ci == cj {
		goto af
	}
	bb = 0
	C = i
	bc = -2147483645
	bd = b + 80 | 4
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	be = 0
	ck = Fn255(m, C, bd, bc, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == be {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	g = s
	h = e
	d = f
	goto d
F:
	if 1073741823 < aj {
		goto G
	}
	a1 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if f == A {
		g = s
		h = e
		d = f
		goto d
	}
	goto B
ac:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto H
	}
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, a0, ca)
	a = m.M
	if cb != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
ai:
	am = f
	an = 447
	goto x
ad:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	aj = aZ
	A = z
	goto F
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	aj = cc
	A = O
	goto F
H:
	O = Fn272(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if O != 0 {
		goto aj
	}
	goto ai
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if f == A {
		g = s
		h = e
		d = f
		goto d
	}
	goto B
ae:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ak
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, a5, cg)
	a = m.M
	if ch == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a6 = Fn272(m, ak)
	a = m.M
	if a6 == 0 {
		goto n
	}
	i = a6
	goto C
af:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bb = P
	C = al
	bc = 4
	bd = b + 80
	goto ag
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, e, a8, n, o, G, p, H, q, a9, ba, I, bb, J, bc int32
	var K, r, L, bd, N, be, O, s, P, bf, Q, bg, R, t, S, bh int32
	var T, bi, U, u, V, bj, g, W, v, X, bk, Y, bl, Z, w, aa int32
	var bm, ab, bn, ac, x, ad, bo, ae, bp, af, y, ag, bq, ah, br, ai int32
	var z, bs, A, bt, B, bu, bv, bw, bx, h, by, bz, bA, aj, i, bB int32
	var bC, bD, C, ak, bE, bF, bG, bH, bI, D, j, al, am, an, ao, bJ int32
	var bK, c, ap, bL, bM, bN, aq, k, ar, bO, as, bP, at, au, bQ, av int32
	var bR, aw, bS, bT, ax, bU, ay, bV, az, bW, bX, aA, bY, aB, bZ, aC int32
	var b0, b1, aD, b2, aE, b3, aF, b4, b5, aG, b6, aH, b7, aI, b8, b9 int32
	var aJ, ca, aK, cb, aL, cc, cd, aM, ce, aN, cf, aO, cg, ch, aP, ci int32
	var aQ, cj, aR, ck, cl, aS, cm, aT, cn, aU, co, cp, aV, cq, aW, cr int32
	var aX, cs, ct, aY, aZ, a0, a1, d, a2, E, F, l, a3, a4, a5, a6 int32
	var f, cu, cv, cw, cx, cy, cz int64
	_, _, _, _ = bx, bA, bD, bI
	a7 = m.G0
	b = a7 - 208
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	e = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	cu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	if l3 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 21920
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, h+104287, b+16)
	a = m.M
b:
	D = 0
o:
	j = *(*int32)(unsafe.Add(a, uint32(b+160+D)))
	if j == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	an = D + 4
	if an != 48 {
		D = an
		goto o
	}
	ao = m.G1
	Fn543(m, ao+77386, 187, ao+1637)
	a = m.M
	a6 = 0
p:
	m.G0 = b + 208
	return a6
q:
	bJ = m.G27
	bK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ap {
		goto r
	}
	bL = m.G27
	*(*int32)(unsafe.Add(a, uint32(bL))) = ap + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[15])))
	aq = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	k = m.Env.PyObject_VectorcallMethod(m, bN, b+96, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		goto i
	}
	bO = m.G27
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = as
	if as != 0 {
		goto i
	}
	bP = m.G27
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
i:
	if k != 0 {
		goto s
	}
	d = 202
a:
	a2 = m.G1
	Fn543(m, a2+77386, d, a2+1637)
	a = m.M
	E = 0
j:
	F = 0
t:
	l = *(*int32)(unsafe.Add(a, uint32(b+160+F)))
	if l == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	a5 = F + 4
	if a5 != 48 {
		F = a5
		goto t
	}
	a6 = E
	goto p
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if C != 0 {
		goto q
	}
	ak = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	bG = m.G12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, ak+96090, b+48)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 21920
	bB = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, i+104287, b+64)
	a = m.M
	goto b
f:
	if l2 != 2 {
		goto n
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 80351
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = m.G12
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+96090, b)
	a = m.M
	goto b
g:
	q = 0
	a9 = m.G1
	ba = Fn672(m, l3, l1+l2<<2, b+96, q, b+160, l2, n, a9+80351, q)
	a = m.M
	if ba < q {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if I != 0 {
		r = I
		goto u
	}
	bb = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < J {
		goto v
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = J + 1
v:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	r = K
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if L != 0 {
		s = L
		goto w
	}
	bd = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < N {
		goto x
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = N + 1
x:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	s = O
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if P != 0 {
		t = P
		goto y
	}
	bf = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Q {
		goto z
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Q + 1
z:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R
	t = R
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if S != 0 {
		u = S
		goto A
	}
	bh = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < T {
		goto B
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = T + 1
B:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	u = U
A:
	V = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if V != 0 {
		v = V
		goto C
	}
	bj = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	v = g
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if X != 0 {
		w = X
		goto E
	}
	bk = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Y {
		goto F
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = Y + 1
F:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z
	w = Z
E:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aa != 0 {
		x = aa
		goto G
	}
	bm = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto H
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
H:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ac
	x = ac
G:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ad != 0 {
		y = ad
		goto I
	}
	bo = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ae {
		goto J
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ae + 1
J:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af
	y = af
I:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ag != 0 {
		z = ag
		goto K
	}
	bq = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ah {
		goto L
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ah + 1
L:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	z = ai
K:
	if 2 <= uint32(l2) {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if bs == 0 {
		aj = l2
		goto k
	}
	A = l2 + 1
	if A == 2 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+160+A<<2)))
	if bt != 0 {
		goto e
	}
	aj = A
	goto k
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	goto h
s:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	bQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[14])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aw == 0 {
		goto O
	}
	bS = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, C)
	a = m.M
	ax = bS
P:
	if 0 <= ax {
		goto Q
	}
	d = 203
	goto a
O:
	bT = m.Env.PyObject_SetAttr(m, c, av, C)
	a = m.M
	ax = bT
	goto P
Q:
	bU = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[17])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if az == 0 {
		goto R
	}
	bW = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, r)
	a = m.M
	aA = bW
S:
	if 0 <= aA {
		goto T
	}
	d = 204
	goto a
R:
	bX = m.Env.PyObject_SetAttr(m, c, ay, r)
	a = m.M
	aA = bX
	goto S
T:
	bY = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[18])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aC == 0 {
		goto U
	}
	b0 = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, s)
	a = m.M
	aD = b0
V:
	if 0 <= aD {
		goto W
	}
	d = 205
	goto a
U:
	b1 = m.Env.PyObject_SetAttr(m, c, aB, s)
	a = m.M
	aD = b1
	goto V
W:
	b2 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[19])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if aF == 0 {
		goto X
	}
	b4 = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, t)
	a = m.M
	aG = b4
Y:
	if 0 <= aG {
		goto Z
	}
	d = 206
	goto a
X:
	b5 = m.Env.PyObject_SetAttr(m, c, aE, t)
	a = m.M
	aG = b5
	goto Y
Z:
	b6 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[20])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b7)+76))
	if aI == 0 {
		goto aa
	}
	b8 = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, u)
	a = m.M
	aJ = b8
ab:
	if 0 <= aJ {
		goto ac
	}
	d = 207
	goto a
aa:
	b9 = m.Env.PyObject_SetAttr(m, c, aH, u)
	a = m.M
	aJ = b9
	goto ab
ac:
	ca = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[21])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if aL == 0 {
		goto ad
	}
	cc = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, v)
	a = m.M
	aM = cc
ae:
	if 0 <= aM {
		goto af
	}
	d = 208
	goto a
ad:
	cd = m.Env.PyObject_SetAttr(m, c, aK, v)
	a = m.M
	aM = cd
	goto ae
af:
	ce = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[22])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aO == 0 {
		goto ag
	}
	cg = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, w)
	a = m.M
	aP = cg
ah:
	if 0 <= aP {
		goto ai
	}
	d = 209
	goto a
ag:
	ch = m.Env.PyObject_SetAttr(m, c, aN, w)
	a = m.M
	aP = ch
	goto ah
ai:
	ci = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[23])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aR == 0 {
		goto aj
	}
	ck = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, x)
	a = m.M
	aS = ck
ak:
	if 0 <= aS {
		goto al
	}
	d = 210
	goto a
aj:
	cl = m.Env.PyObject_SetAttr(m, c, aQ, x)
	a = m.M
	aS = cl
	goto ak
al:
	cm = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[24])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aU == 0 {
		goto am
	}
	co = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, y)
	a = m.M
	aV = co
an:
	if 0 <= aV {
		goto ao
	}
	d = 211
	goto a
am:
	cp = m.Env.PyObject_SetAttr(m, c, aT, y)
	a = m.M
	aV = cp
	goto an
ao:
	cq = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[25])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aX == 0 {
		goto ap
	}
	cs = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, z)
	a = m.M
	aY = cs
aq:
	if 0 <= aY {
		goto ar
	}
	d = 212
	goto a
ap:
	ct = m.Env.PyObject_SetAttr(m, c, aW, z)
	a = m.M
	aY = ct
	goto aq
ar:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		E = aZ
		goto j
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	E = a1
	goto j
}
func Fn1449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, U, bo, A, V, I, W, J, X, bp, bq, K, Y, L, Z int32
	var B, br, bs, bt, bu, bv, aa, N, O, ab, bw, ac, ad, P, s, t int32
	var bx, by, bz, bA, ae, af, bB, c, bC, Q, bD, x, ag, ah, bE, bF int32
	var bG, ai, d, bH, aj, bI, ak, bJ, bK, e, R, bL, al, bM, am, bN int32
	var bO, f, bP, an, bQ, ao, bR, bS, h, bT, ap, bU, aq, bV, bW, i int32
	var bX, ar, bY, as, bZ, b0, j, b1, b2, S, T, at, au, av, aw, u int32
	var ax, g, ay, b3, k, az, C, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, v, l, n, o, p, q, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, r, bd, w, D, be, bf, E, bg, bh, y, F, b4 int32
	var b5, b6, G, bi, bj, H, bk, bl, bm, z int32
	var b7 int64
	_, _ = bt, b6
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	b7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto p
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto q
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21920
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+104287, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	bm = m.G1
	Fn1222(m, bm+95044, 210, bm+1806)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21920
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+104287, b+32)
	a = m.M
	goto c
I:
	y = s + 2
	goto b
J:
	y = s + 3
	goto b
f:
	af = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[28])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bC, Q, bD)
	a = m.M
	if x == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		d = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
	d = x
r:
	bH = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[30])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ak == 0 {
		goto L
	}
	bJ = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bJ
M:
	R = 0
	if e != 0 {
		goto N
	}
	aX = 214
O:
	aY = aX
	aZ = 0
P:
	a0 = 0
	v = d
	l = aY
	n = aZ
	o = a0
	p = a0
	q = R
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if e == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if q == 0 {
		r = l
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		r = l
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		r = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = l
a:
	bd = m.G1
	Fn1222(m, bd+95044, r, bd+1806)
	a = m.M
	w = 0
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		z = w
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		z = w
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		z = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	z = w
	goto e
u:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto Q
	}
	N = l2
	O = b + 56 + l2<<2
	ab = aa
R:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if bw == 0 {
		y = N
		goto b
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto R
	}
	P = ac
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	s = P
	t = b + 56 + P<<2
S:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if bx == 0 {
		y = s
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if by != 0 {
		goto T
	}
	y = s + 1
	goto b
F:
	bu = m.G1
	bv = Fn1434(m, l3, V, b+64, b+56, l2, A, bu+96072)
	a = m.M
	if bv < 0 {
		goto c
	}
	goto u
p:
	if l2 != 2 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	bp = m.G1
	bq = Fn1434(m, l3, V, b+64, b+56, l2, A, bp+96072)
	a = m.M
	if bq < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
G:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto q
T:
	bz = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bz == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bA == 0 {
		goto J
	}
	ae = s + 4
	if ae != 2 {
		s = ae
		t = t + 16
		goto S
	}
	goto f
K:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto v
	}
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ah, bF)
	a = m.M
	if bG != 0 {
		goto Y
	}
	r = 212
	goto a
v:
	ai = Fn1225(m, Q)
	a = m.M
	if ai != 0 {
		d = ai
		goto r
	}
	r = 212
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
L:
	bK = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = bK
	goto M
N:
	bL = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[31])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if am == 0 {
		goto Z
	}
	bN = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	f = bN
aa:
	if f != 0 {
		goto ab
	}
	aX = 215
	goto O
Z:
	bO = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	f = bO
	goto aa
ab:
	bP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ao == 0 {
		goto ac
	}
	bR = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	h = bR
ad:
	if h != 0 {
		goto ae
	}
	aY = 216
	aZ = f
	goto P
ac:
	bS = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	h = bS
	goto ad
ae:
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[33])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto af
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	i = bV
ag:
	if i != 0 {
		goto ah
	}
	v = d
	l = 217
	n = f
	o = h
	p = 0
	q = R
	goto h
af:
	bW = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	i = bW
	goto ag
ah:
	bX = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[34])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if as == 0 {
		goto ai
	}
	bZ = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = bZ
aj:
	if j != 0 {
		goto ak
	}
	v = d
	l = 218
	n = f
	o = h
	p = i
	q = R
	goto h
ai:
	b0 = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = b0
	goto aj
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G21
	if b1 == b2 {
		goto al
	}
	u = d
	ax = b + 64 | 4
	g = 0
	ay = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	b3 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[35])))
	if k == 0 {
		goto an
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ao:
	C = m.Env.PyObject_Vectorcall(m, u, ax, ay, k)
	a = m.M
	if g == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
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
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if C != 0 {
		goto ap
	}
	r = 212
	goto a
al:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
aq:
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
ar:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto D
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	u = S
	ax = b + 64
	g = T
	ay = 2
	goto am
an:
	if g == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	v = u
	l = 212
	n = f
	o = h
	p = i
	q = j
	goto h
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		w = aS
		goto t
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	w = aU
	goto t
}
func Fn1745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bi, b, bj, O, P, aa, bk, bl, n, F, bm, bn, bo, G, ab int32
	var g, bp, ac, Q, bq, ad, br, H, bs, bt, bu, ae, af, bv, k, ag int32
	var bw, R, bx, x, ah, ai, by, bz, bA, aj, o, ak, al, am, an, ao int32
	var bB, ap, bC, aq, bD, bE, l, bF, ar, bG, as, bH, bI, p, I, at int32
	var au, av, aw, ax, bJ, S, bK, y, ay, az, bL, bM, bN, aA, h, bO int32
	var bP, T, U, aB, aC, aD, aE, z, aF, t, aG, e, aH, aI, aJ, aK int32
	var A, bQ, bR, bS, bT, aL, aM, aN, q, aO, aP, J, bU, bV, aQ, aR int32
	var d, bW, bX, bY, bZ, aS, aT, aU, r, aV, aW, b0, V, b1, B, aX int32
	var aY, b2, b3, b4, aZ, W, i, b5, b6, X, Y, a0, a1, a2, a3, u int32
	var C, a4, a5, j, a6, a7, a8, a9, D, v, s, w, ba, bb, K, L int32
	var bc, bd, f, be, c, N, bf, bg, bh, E int32
	var b7 int64
	_, _ = bo, bu
	Z = 0
	bi = m.G0
	b = bi - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	bj = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == Z {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 17459
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 104833
	bs = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, H+104287, b)
	a = m.M
c:
	bh = m.G1
	Fn1622(m, bh+17440, 188, bh+2331)
	a = m.M
	E = 0
d:
	m.G0 = b + 64
	return E
k:
	if k != 0 {
		goto G
	}
	f = 199
b:
	be = m.G1
	Fn1622(m, be+17440, f, be+2331)
	a = m.M
	c = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		E = c
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		E = c
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		E = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = c
	goto d
H:
	bv = m.Env.PyObject_GetAttr(m, Q, ac)
	a = m.M
	k = bv
	goto k
I:
	if n == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
f:
	bp = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ad == 0 {
		goto H
	}
	br = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, Q, ac)
	a = m.M
	k = br
	goto k
i:
	if l2 != 1 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	g = G
	goto f
j:
	bk = m.G1
	bl = Fn1721(m, l3, l1+l2<<2, b+56, b+52, l2, O, bk+17459)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bl < 0 {
		goto I
	}
	if l2 != 0 {
		g = n
		goto f
	}
	if n != 0 {
		g = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 17459
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 104833
	bm = m.G12
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, F+104287, b+32)
	a = m.M
	goto c
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto j
G:
	ag = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	R = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if x == 0 {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		o = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
	o = x
l:
	ak = m.Env.PySequence_Contains(m, o, k)
	a = m.M
	if 0 <= ak {
		goto M
	}
	v = o
	s = k
	w = 199
e:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if v == 0 {
		f = w
		goto b
	}
	K = v
	L = w
N:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		f = L
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		f = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	f = L
	goto b
n:
	v = 0
	s = k
	w = 199
	goto e
L:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto O
	}
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ai, bz)
	a = m.M
	if bA == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aj = Fn1634(m, R)
	a = m.M
	if aj == 0 {
		goto n
	}
	o = aj
	goto l
M:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if ak != 1 {
		goto P
	}
	bB = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[41])))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aq == 0 {
		goto Q
	}
	bD = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, g, ap)
	a = m.M
	l = bD
R:
	if l != 0 {
		goto S
	}
	f = 200
	goto b
P:
	ax = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[38])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, S, bK)
	a = m.M
	if y == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		h = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
	h = y
q:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = m.G21
	if bO == bP {
		goto U
	}
	z = h
	aF = b + 60
	t = 0
	aG = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	e = Fn1628(m, z, aF, aG)
	a = m.M
	if t == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = 202
	if e == 0 {
		f = A
		goto b
	}
	bQ = m.G9
	if e == bQ {
		goto s
	}
	bR = m.G10
	if e == bR {
		goto s
	}
	bS = m.G5
	if e != bS {
		goto W
	}
s:
	bT = m.G9
	aN = base.B2i32(e == bT)
X:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN != 0 {
		goto Y
	}
	if 1073741823 < q {
		goto t
	}
	aO = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[42])))
	bU = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[41])))
	bV = m.Env.PyObject_GetOptionalAttr(m, g, bU, b+56)
	a = m.M
	if bV != 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		d = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ + 1
	d = J
u:
	bW = m.G9
	if d == bW {
		goto v
	}
	bX = m.G10
	if d == bX {
		goto v
	}
	bY = m.G5
	if d != bY {
		goto aa
	}
v:
	bZ = m.G9
	aU = base.B2i32(d == bZ)
ab:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 0 {
		goto ac
	}
	if 1073741823 < r {
		goto w
	}
	aV = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[43])))
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b0, V, b1)
	a = m.M
	if B == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		i = B
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX + 1
	i = B
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b6 = m.G21
	if b5 == b6 {
		goto ae
	}
	u = 0
	C = i
	a4 = b + 60
	a5 = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	j = Fn1628(m, C, a4, a5)
	a = m.M
	if u == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if j == 0 {
		f = A
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	if D == 1073741823 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = j
	goto a
Q:
	bE = m.Env.PyObject_GetAttr(m, g, ap)
	a = m.M
	l = bE
	goto R
S:
	bF = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[44])))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if as == 0 {
		goto ag
	}
	bH = m.T0[as].(func(*base.Module, int32, int32) int32)(m, g, ar)
	a = m.M
	p = bH
ah:
	if p != 0 {
		goto ai
	}
	K = l
	L = 200
	goto N
ag:
	bI = m.Env.PyObject_GetAttr(m, g, ar)
	a = m.M
	p = bI
	goto ah
ai:
	I = Fn1738(m, l, p)
	a = m.M
	if I == 0 {
		v = l
		s = p
		w = 200
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		c = I
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = I
	goto a
T:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto A
	}
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, az, bM)
	a = m.M
	if bN != 0 {
		goto aj
	}
	f = 202
	goto b
A:
	aA = Fn1634(m, S)
	a = m.M
	if aA != 0 {
		h = aA
		goto q
	}
	f = 202
	goto b
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
al:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	z = T
	aF = b + 56
	t = U
	aG = 2
	goto V
W:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aL <= aM {
		aN = aM
		goto X
	}
	v = aL
	s = e
	w = 202
	goto e
C:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	c = W
	goto a
aa:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aS <= aT {
		aU = aT
		goto ab
	}
	v = aS
	s = d
	w = 202
	goto e
Y:
	if q <= 1073741823 {
		goto am
	}
	c = e
	goto a
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		f = A
		goto b
	}
	d = aR
	goto u
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q == 0 {
		W = e
		goto C
	}
	c = e
	goto a
ac:
	if r <= 1073741823 {
		goto an
	}
	c = d
	goto a
ad:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ao
	}
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aY, b3)
	a = m.M
	if b4 == 0 {
		f = A
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aZ = Fn1634(m, V)
	a = m.M
	if aZ == 0 {
		f = A
		goto b
	}
	i = aZ
	goto x
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		W = d
		goto C
	}
	c = d
	goto a
ae:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a0 + 1
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a1 + 1
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	u = Y
	C = X
	a4 = b + 56
	a5 = 2
	goto af
}
func Fn1975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, as, bK, I, at, T, au, U, av, V, bL, bM, W, aw, X int32
	var ax, J, bN, bO, bP, Y, bQ, bR, ay, Z, aa, az, bS, aA, aB, ab int32
	var k, l, bT, bU, bV, bW, aC, c, z, aD, bX, bY, aE, aF, K, bZ int32
	var aG, aH, aI, d, ac, i, h, b0, b1, aJ, b2, ad, aK, ae, aL, aM int32
	var af, ag, aN, aO, b3, b4, b5, aP, aQ, aR, aS, aT, aU, n, aV, aW int32
	var b6, b7, aX, b8, b9, aY, e, aZ, ah, ca, cb, a0, a1, j, A, a2 int32
	var a3, ai, cc, a4, a5, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var o, a6, aj, co, cp, ak, al, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, L, f, g, am, cB, cC, cD, a7, cE, cF, a8, a9, ba, bb int32
	var bc, B, bd, be, bf, bg, an, cG, cH, C, bh, bi, N, p, bj, bk int32
	var q, r, ao, ap, aq, ar, bl, bm, bn, bo, D, s, t, u, v, w int32
	var bp, bq, br, bs, bt, bu, bv, bw, E, F, bx, x, y, by, bz, O int32
	var bA, bB, P, bC, bD, G, Q, cI, cJ, cK, R, bE, bF, S, bG, bH int32
	var bI, H int32
	var cL int64
	_, _ = bP, cK
	bJ = m.G0
	b = bJ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	as = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	cL = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	if l3 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto r
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 58921
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21920
	bN = m.G12
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, J+104287, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	bI = m.G1
	Fn1817(m, bI+58903, 162, bI+1609)
	a = m.M
	H = 0
e:
	m.G0 = b + 112
	return H
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 58921
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21920
	cI = m.G12
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, Q+104287, b+32)
	a = m.M
	goto c
L:
	G = k + 2
	goto b
M:
	G = k + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bX = m.G32
	if aD == bX {
		goto N
	}
	bY = m.G31
	if aD != bY {
		goto O
	}
N:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		aF = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	aF = 0
P:
	aI = 0
	d = z
	ac = aF
Q:
	i = aI
	h = 0
R:
	if ac != 0 {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G32
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 != b1 {
		goto T
	}
	if aJ <= i {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b2+i<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aK < 1073741824 {
		aM = aK
		af = ad
		goto t
	}
	ag = ad
u:
	aU = i + 1
	n = ag
U:
	if h == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	b6 = m.Env.PyObject_GetOptionalAttr(m, n, c, b+80)
	a = m.M
	if b6 != 0 {
		goto V
	}
	b7 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aX {
		goto W
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aX + 1
W:
	b9 = m.G5
	j = b9
	A = 0
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if A == 0 {
		i = aU
		h = n
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G27
	if ai != cc {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 <= 1073741823 {
		goto Y
	}
	f = c
	g = c
l:
	am = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = 25
	ba = 31
	bb = 2
	bc = 7
	B = Fn1960(m, b+80, 5, cE+cF+88, a8<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(a8)>>(uint(bb)%32))&bc|(a7<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(a7)>>(uint(bb)%32))&bc))
	a = m.M
	if B != 0 {
		goto Z
	}
	D = d
	s = 0
	t = n
	u = 169
	v = f
	w = g
w:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if s == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if v == 0 {
		E = t
		F = u
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		E = t
		F = u
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		E = t
		F = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	E = t
	F = u
i:
	bx = m.G1
	Fn1817(m, bx+58903, F, bx+1609)
	a = m.M
	x = 0
	y = E
y:
	if y == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		H = x
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		H = x
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		H = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = x
	goto e
z:
	ay = (2 - l2) & 3
	if ay == 0 {
		ab = l2
		goto aa
	}
	Z = l2
	aa = b + 64 + l2<<2
	az = ay
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bS == 0 {
		G = Z
		goto b
	}
	aA = Z + 1
	aB = az + -1
	if aB != 0 {
		Z = aA
		aa = aa + 4
		az = aB
		goto ab
	}
	ab = aA
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = ab
	l = b + 64 + ab<<2
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if bT == 0 {
		G = k
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bU != 0 {
		goto ad
	}
	G = k + 1
	goto b
I:
	Y = 0
	bQ = m.G1
	bR = Fn1956(m, l3, at, b+80, Y, b+64, l2, I, bQ+58921, Y)
	a = m.M
	if bR < Y {
		goto c
	}
	goto z
r:
	if l2 != 2 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto f
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = 0
	bL = m.G1
	bM = Fn1956(m, l3, at, b+80, V, b+64, l2, I, bL+58921, V)
	a = m.M
	if bM < V {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto s
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bV == 0 {
		goto L
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bW == 0 {
		goto M
	}
	aC = k + 4
	if aC != 2 {
		k = aC
		l = l + 16
		goto ac
	}
	goto f
A:
	D = d
	s = bm
	t = n
	u = bn
	v = 0
	w = bo
	goto w
q:
	bl = 0
	D = ao
	s = ap
	t = aq
	u = ar
	v = bl
	w = bl
	goto w
O:
	K = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if K == 0 {
		E = 0
		F = 166
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	if aG != 0 {
		aI = -1
		d = K
		ac = aG
		goto Q
	}
	aH = 0
	ao = K
	ap = aH
	aq = aH
	ar = 166
	goto q
a:
	ao = d
	ap = q
	aq = n
	ar = r
	goto q
g:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		x = aR
		y = h
		goto y
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	x = aT
	y = h
	goto y
S:
	aN = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aN != 0 {
		aU = i
		n = aN
		goto U
	}
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto g
	}
	b3 = m.G23
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn1842(m, aO, b4)
	a = m.M
	if b5 != 0 {
		goto ai
	}
	ao = d
	ap = 0
	aq = h
	ar = 166
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
	ag = af
	goto u
T:
	if aJ <= i {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		ag = ae
		goto u
	}
	aM = aL
	af = ae
	goto t
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
V:
	aY = 167
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e == 0 {
		q = 0
		r = aY
		goto a
	}
	aZ = m.G9
	ah = base.B2i32(e == aZ)
	if e == aZ {
		j = e
		A = ah
		goto h
	}
	ca = m.G10
	if e == ca {
		j = e
		A = ah
		goto h
	}
	cb = m.G5
	if e == cb {
		j = e
		A = ah
		goto h
	}
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a1 < a0 {
		bm = e
		bn = aY
		bo = a0
		goto A
	}
	j = e
	A = a1
	goto h
aj:
	cq = m.G28
	if aj != cq {
		goto ak
	}
	cr = m.G28
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = ct
C:
	if L != 0 {
		f = L
		g = o
		goto l
	}
	bm = a6
	bn = 170
	bo = o
	goto A
D:
	if 1073741823 < ak {
		f = c
		g = al
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	f = c
	g = al
	goto l
X:
	cd = m.G28
	if ai != cd {
		goto al
	}
	ce = m.G28
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = cg
E:
	a6 = 0
	if o != 0 {
		goto am
	}
	q = a6
	r = 169
	goto a
Y:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	ak = a5
	al = c
	goto D
al:
	ch = m.G29
	if ai == ch {
		ci = m.G29
		cj = *(*int32)(unsafe.Add(a, uint32(ci)+44))
		ck = m.T0[cj].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		o = ck
		goto E
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[50])))
	cn = m.Env.PyObject_Format(m, c, cm)
	a = m.M
	o = cn
	goto E
am:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G27
	if aj != co {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = cp
	al = o
	goto D
ak:
	cu = m.G29
	if aj == cu {
		cv = m.G29
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
		cx = m.T0[cw].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = cx
		goto C
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[50])))
	cA = m.Env.PyObject_Format(m, c, cz)
	a = m.M
	L = cA
	goto C
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	cG = m.G13
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	C = Fn1810(m, cH, b+76, -2147483647, an)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	N = 168
	if C == 0 {
		q = an
		r = N
		goto a
	}
	p = 0
	Fn1853(m, C, p, p, p)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		q = p
		r = N
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		q = p
		r = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = p
	r = N
	goto a
}
func Fn2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bE, b, bF, R, S, ao, T, bG, bH, i, z, bI, bJ, bK, A int32
	var ap, d, aq, bL, bM, ar, U, bN, bO, e, as, at, B, bP, bQ, bR int32
	var au, av, bS, bT, bU, bV, aw, ax, ay, az, aA, bW, bX, V, bY, bZ int32
	var aB, aC, b0, W, b1, r, aD, aE, b2, b3, b4, aF, X, c, b5, aG int32
	var b6, b7, b8, aH, b9, ca, aI, cb, aJ, aK, aL, aM, j, aN, aO, cc int32
	var cd, Y, Z, aP, aQ, ce, C, D, s, aa, ab, f, aR, aS, aT, aU int32
	var E, k, l, cf, p, aV, aW, q, aX, aY, ac, cg, ch, ci, aZ, cj int32
	var ck, g, cl, cm, F, ad, a0, a1, a2, a3, t, a4, a5, a6, ae, cn int32
	var G, a7, a8, a9, ba, h, co, cp, cq, cr, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, cs, af, bl, ct, cu, bm, u, v, w, x, bn, bo int32
	var ag, ah, H, I, J, K, bp, bq, br, ai, aj, bs, bt, bu, L, bv int32
	var bw, bx, ak, al, am, N, O, P, by, bz, n, o, bA, bB, Q, bC int32
	var bD, y int32
	var cv int64
	_, _, _ = bK, bR, b8
	an = 0
	bE = m.G0
	b = bE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	bF = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	if l3 == an {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto a
	}
	if R == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 56610
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 104833
	bP = m.G12
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, B+104287, b+16)
	a = m.M
a:
	br = m.G1
	Fn1817(m, br+56592, 661, br+1609)
	a = m.M
	y = 0
b:
	m.G0 = b + 96
	return y
c:
	if o == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		y = n
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		y = n
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		y = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = n
	goto b
s:
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		n = N
		o = P
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		n = N
		o = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	n = N
	o = P
	goto c
t:
	if al == 0 {
		n = ak
		o = am
		goto c
	}
	N = ak
	O = al
	P = am
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	bx = m.G1
	Fn1817(m, bx+56592, bu, bx+1609)
	a = m.M
	ak = 0
	al = bs
	am = bt
	goto t
h:
	bs = 0
	bt = ai
	bu = aj
	goto u
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	bs = I
	bt = H
	bu = J
	goto u
j:
	H = 0
	I = ag
	J = ah
	goto d
k:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		H = u
		I = w
		J = x
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		H = u
		I = w
		J = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	H = u
	I = w
	J = x
	goto d
v:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[52])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[53])))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b0, W, b1)
	a = m.M
	if r == aB {
		goto N
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	c = r
P:
	b5 = m.G5
	if c != b5 {
		goto Q
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 16426
	b6 = m.G4
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aG+104538, b)
	a = m.M
R:
	ag = 0
	ah = 666
	goto j
S:
	bS = m.G9
	if e == bS {
		goto w
	}
	bT = m.G10
	if e == bT {
		goto w
	}
	bU = m.G5
	if e != bU {
		goto T
	}
w:
	bV = m.G9
	ay = base.B2i32(e == bV)
U:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if ay != 0 {
		goto v
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[54])))
	V = 0
	bY = m.G40
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	Fn1853(m, bZ, bX, V, V)
	a = m.M
	ag = V
	ah = 665
	goto j
V:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[55])))
	if bM == aq {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
W:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bO, b+72, int32(-2147483647), U)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto y
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if e != 0 {
		goto S
	}
	ai = U
	aj = 665
	goto h
q:
	if l2 != 1 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	d = A
	goto l
r:
	T = 0
	bG = m.G1
	bH = Fn1956(m, l3, l1+l2<<2, b+72, T, b+68, l2, R, bG+56610, T)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bH < T {
		goto V
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 56610
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 104833
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, z+104287, b+48)
	a = m.M
	goto a
L:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto r
T:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aw <= ax {
		ay = ax
		goto U
	}
	u = aw
	v = e
	w = 0
	x = 665
	goto k
N:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto z
	}
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aE, b3)
	a = m.M
	if b4 != 0 {
		goto Z
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	ai = aF
	aj = 666
	goto h
z:
	X = Fn1820(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	if X != 0 {
		c = X
		goto P
	}
	ai = 0
	aj = 666
	goto h
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
A:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	k = E
	l = E
aa:
	cf = Fn1981(m, f, aR, b+88, b+84, b+92, aS)
	a = m.M
	switch cf + 1 {
	case 0:
		u = k
		v = f
		w = l
		x = 666
		goto k
	case 1:
		goto ab
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if k == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+87)))
	if ch&16 == ac {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aZ == 0 {
		goto C
	}
	cj = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	g = cj
ac:
	if g == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G21
	if cl == cm {
		goto ad
	}
	t = g
	a4 = 0
	a5 = -2147483648
	a6 = b + 76
ae:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	cn = Fn1810(m, t, a6, a5, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == ae {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h == 0 {
		goto o
	}
	co = m.G9
	if h == co {
		goto E
	}
	cp = m.G10
	if h == cp {
		goto E
	}
	cq = m.G5
	if h != cq {
		goto af
	}
E:
	cr = m.G9
	bc = base.B2i32(h == cr)
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	if bc == bf {
		k = q
		l = p
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	N = q
	O = p
	P = q
	goto s
H:
	f = j
	aR = 0
	aS = aM
	goto A
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G11
	ca = m.G1
	if aH == b9 {
		goto ai
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[57])))
	cb = m.G33
	if aH != cb {
		goto aj
	}
ai:
	aJ = m.Env.PyDict_Size(m, c)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK <= 1073741823 {
		goto ak
	}
	s = c
	aa = aJ
	ab = 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	if s != 0 {
		f = s
		aR = aa
		aS = ab
		goto A
	}
	goto R
aj:
	if aI == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aM = 0
	j = m.Env.PyObject_VectorcallMethod(m, aI, b+72, int32(-2147483647), aM)
	a = m.M
	if j != 0 {
		goto am
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	ag = aN
	ah = 666
	goto j
ak:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + aL
	s = c
	aa = aJ
	ab = aL
	goto I
e:
	s = C
	aa = D
	ab = 0
	goto I
al:
	ce = m.Env.PyObject_GetIter(m, c)
	a = m.M
	C = ce
	D = 0
	goto e
am:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = m.G31
	if aO == cc {
		goto H
	}
	cd = m.G32
	if aO == cd {
		goto H
	}
	Y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	Z = 0
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		C = Y
		D = Z
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		C = Y
		D = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = Y
	D = Z
	goto e
o:
	u = q
	v = f
	w = p
	x = 667
	goto k
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	cs = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[58])))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bl {
		bm = af
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bl + 1
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[58])))
	bm = cu
an:
	ak = bm
	al = l
	am = k
	goto t
C:
	ck = m.Env.PyObject_GetAttr(m, d, p)
	a = m.M
	g = ck
	goto ac
ad:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a0 + 1
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1 + 1
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	t = ad
	a4 = F
	a5 = 1
	a6 = b + 72
	goto ae
af:
	bb = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bb < 0 {
		goto o
	}
	bc = bb
	goto ag
}
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bw, b, bx, R, S, ak, T, by, bz, q, F, bA, bB, bC, G int32
	var al, c, bD, am, bE, an, bF, H, bG, bH, bI, ao, ap, bJ, h, aq int32
	var bK, U, bL, w, ar, as, bM, bN, bO, at, k, au, I, av, aw, i int32
	var bP, V, r, bQ, ax, W, ay, X, az, bR, l, d, e, bS, bT, bU int32
	var bV, aA, Y, aB, aC, aD, bW, Z, bX, x, aE, aF, bY, bZ, b0, aG int32
	var n, aH, J, aI, b1, K, aJ, b2, b3, aK, aL, aM, aa, aN, s, aO int32
	var b4, o, f, b5, aP, b6, b7, b8, b9, ca, aQ, ab, aR, ac, ad, aS int32
	var aT, ae, aU, cb, y, aV, cc, af, cd, ce, cf, cg, ch, ci, L, aW int32
	var aX, aY, z, aZ, N, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, cj, ag, ck, A, bd, be, cl, cm, cn, bf, j, co, cp, B int32
	var C, bg, bh, ah, ai, bi, bj, p, t, O, P, bk, bl, bm, bn, bo int32
	var bp, g, bq, u, D, br, bs, v, Q, bt, bu, bv, E int32
	var cq int64
	_, _ = bC, bI
	aj = 0
	bw = m.G0
	b = bw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	bx = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == aj {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto c
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 104833
	bG = m.G12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, H+104287, b)
	a = m.M
c:
	bv = m.G1
	Fn1817(m, bv+507, 676, bv+1609)
	a = m.M
	E = 0
g:
	m.G0 = b + 64
	return E
u:
	if h != 0 {
		goto N
	}
	g = 683
a:
	bq = m.G1
	Fn1817(m, bq+507, g, bq+1609)
	a = m.M
	u = 0
d:
	if h == 0 {
		v = u
		goto i
	}
	D = u
v:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		v = D
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		v = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = D
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		E = v
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bt {
		E = v
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu
	if bu != 0 {
		E = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = v
	goto g
O:
	bJ = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	h = bJ
	goto u
P:
	if q == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
j:
	bD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[60])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if an == 0 {
		goto O
	}
	bF = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	h = bF
	goto u
s:
	if l2 != 1 {
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	c = G
	goto j
t:
	T = 0
	by = m.G1
	bz = Fn1956(m, l3, l1+l2<<2, b+56, T, b+52, l2, R, by+525, T)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bz < T {
		goto P
	}
	if l2 != 0 {
		c = q
		goto j
	}
	if q != 0 {
		c = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 104833
	bA = m.G12
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, F+104287, b+32)
	a = m.M
	goto c
L:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto t
N:
	aq = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[52])))
	U = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[61])))
	bL = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bK, U, bL)
	a = m.M
	if w == 0 {
		goto S
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		k = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
	k = w
w:
	au = m.Env.PySequence_Contains(m, k, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if au < 0 {
		goto T
	}
	if 1073741823 < I {
		goto x
	}
	av = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if au != 1 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		D = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	D = c
	goto v
S:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto y
	}
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, as, bN)
	a = m.M
	if bO != 0 {
		goto V
	}
	g = 684
	goto a
y:
	at = Fn1820(m, U)
	a = m.M
	if at != 0 {
		k = at
		goto w
	}
	g = 684
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
e:
	bc = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[52])))
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[62])))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ag, ck)
	a = m.M
	if A == 0 {
		goto W
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		j = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
	j = A
z:
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = m.G21
	if co == cp {
		goto X
	}
	p = 0
	t = j
	O = -2147483647
	P = b + 60
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bk = 0
	bl = Fn1810(m, t, P, O, bk)
	a = m.M
	if p == bk {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if bl != 0 {
		u = bl
		goto d
	}
	g = 694
	goto a
B:
	if d == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if e == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	N = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l
	if N == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e != 0 {
		goto Y
	}
	u = z
	goto d
b:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+88))
	b4 = m.G12
	if aO == 0 {
		goto Z
	}
	o = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b4)))
	if o == f {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if aP&67108864 == 0 {
		goto aa
	}
	b6 = Fn1964(m, o, f)
	a = m.M
	af = b6
D:
	if af != 0 {
		goto q
	}
Z:
	cd = m.G22
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = Fn1958(m, i, ce)
	a = m.M
	if cf != 0 {
		goto q
	}
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = Fn1958(m, i, ch)
	a = m.M
	if ci == 0 {
		goto ab
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aW
	if L == aW {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	Fn1962(m, i, d, l, e)
	a = m.M
	goto e
E:
	if aC != 0 {
		goto B
	}
	aD = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[52])))
	Z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[63])))
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Z, bX)
	a = m.M
	if x == 0 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		n = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
	n = x
F:
	aH = m.Env.PySequence_Contains(m, n, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if aH < 0 {
		goto ad
	}
	if 1073741823 < J {
		goto G
	}
	aI = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if aH != 1 {
		goto B
	}
	b1 = m.G31
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != b1 {
		goto ae
	}
	if 1073741823 < K {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
af:
	z = c
	goto C
T:
	Y = 684
	if 1073741823 < I {
		g = Y
		goto a
	}
	aB = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		g = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = Y
	goto a
U:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(i)+92))
	V = bP
ag:
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if r == 0 {
		goto ah
	}
	bQ = m.G5
	if r != bQ {
		goto ai
	}
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if ax != 0 {
		V = ax
		goto ag
	}
	W = 0
	l = W
	d = W
	e = W
aj:
	bS = m.G9
	if c == bS {
		goto H
	}
	bT = m.G10
	if c == bT {
		goto H
	}
	bU = m.G5
	if c != bU {
		goto ak
	}
H:
	bV = m.G9
	aC = base.B2i32(c == bV)
	goto E
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
al:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
am:
	bR = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	l = r
	d = X
	e = bR
	goto aj
ak:
	aA = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aA {
		aC = aA
		goto E
	}
	s = 687
	goto b
ac:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto I
	}
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aF, bZ)
	a = m.M
	if b0 != 0 {
		goto an
	}
	s = 687
	goto b
I:
	aG = Fn1820(m, Z)
	a = m.M
	if aG != 0 {
		n = aG
		goto F
	}
	s = 687
	goto b
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ad:
	aa = 687
	if 1073741823 < J {
		s = aa
		goto b
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		s = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = aa
	goto b
ae:
	if 1073741823 < K {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
ao:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483647), aJ)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto J
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aK != 0 {
		z = aK
		goto C
	}
	s = 689
	goto b
ab:
	Fn1962(m, i, d, l, e)
	a = m.M
	g = s
	goto a
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto h
	}
	if -1 < aP {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if b9&1073741824 == 0 {
		goto h
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ca&64 == 0 {
		goto h
	}
	aQ = 1
	if o == f {
		y = aQ
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ab == 0 {
		goto ap
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= aR {
		goto aq
	}
	aV = 0
ar:
	af = aV
	goto D
h:
	cc = m.Env.PyErr_GivenExceptionMatches(m, o, f)
	a = m.M
	af = cc
	goto D
f:
	aV = y
	goto ar
ap:
	ae = o
as:
	if ae == 0 {
		goto at
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if aU != f {
		ae = aU
		goto as
	}
	y = aQ
	goto f
aq:
	ac = ab + 16
	ad = aR + -1
au:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	aT = base.B2i32(aS == f)
	if aS == f {
		y = aT
		goto f
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto au
	}
	y = aT
	goto f
at:
	cb = m.G18
	y = base.B2i32(f == cb)
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(a4 <= 1073741823) {
		u = z
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		u = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = z
	goto d
W:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto K
	}
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, be, cm)
	a = m.M
	if cn != 0 {
		goto av
	}
	g = 694
	goto a
K:
	bf = Fn1820(m, ag)
	a = m.M
	if bf != 0 {
		j = bf
		goto z
	}
	g = 694
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
X:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bg + 1
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bh + 1
ax:
	ah = 2
	ai = b + 56
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		p = C
		t = B
		O = ah
		P = ai
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		p = C
		t = B
		O = ah
		P = ai
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = C
	t = B
	O = ah
	P = ai
	goto k
}
func Fn2336(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, a5, b, a6, V, a7, a8, a9, W, X, s, C, Y, Z, aa, ab int32
	var ac, ad, D, ba, bb, bc, bd, E, ae, F, af, be, ag, G, bf, ah int32
	var bg, ai, aj, ak, al, H, am, an, I, t, J, K, ao, bh, ap, aq int32
	var u, bi, v, bj, ar, as, at, au, av, L, w, bk, aw, N, bl, bm int32
	var bn, ax, bo, bp, ay, n, az, aA, aB, aC, bq, br, aD, bs, bt, O int32
	var bu, aE, bv, bw, bx, P, by, bz, bA, bB, Q, bC, bD, aF, bE, bF int32
	var i, aG, bG, bH, bI, bJ, R, bK, bL, bM, bN, h, S, bO, bP, bQ int32
	var bR, o, aH, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, x, b2, b3 int32
	var b4, b5, aI, b6, b7, b8, b9, ca, f, aJ, aK, cb, cc, cd, y, ce int32
	var cf, cg, ch, g, ci, p, aL, cj, ck, aM, cl, aN, aO, j, aP, aQ int32
	var cm, cn, co, aR, aS, q, r, cp, cq, cr, aT, aU, aV, c, d, z int32
	var aW, aX, k, l, A, aY, aZ, cs, a0, ct, cu, T, a1, B, cv, a2 int32
	var a3, cw, cx, cy, cz, cA, cB, a4, U int32
	_, _ = be, ci
	e = 0
	a5 = m.G0
	b = a5 - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	a6 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[65])))
	if V == e {
		goto l
	}
	if V == l0 {
		U = e
		goto g
	}
	a7 = m.G1
	a8 = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+101807)
	a = m.M
	U = -1
g:
	m.G0 = b + 272
	return U
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < W {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + 1
m:
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[65]))) = l0
	s = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[66]))) = s
	C = 0
	if s != 0 {
		goto n
	}
	c = C
	d = 1
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		k = c
		l = d
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		k = c
		l = d
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		k = c
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = c
	l = d
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	cs = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[65])))
	if a0 == 0 {
		goto o
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[66])))
	if k^1|base.B2i32(cu == 0) != 0 {
		B = a0
		goto p
	}
	T = m.G1
	Fn2344(m, T+40563, l, T+2121)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[65])))
	if a1 == 0 {
		goto c
	}
	B = a1
p:
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[65]))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
c:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[65])))
	if cB != 0 {
		goto q
	}
	a4 = -1
r:
	U = a4
	goto g
n:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y + 1
s:
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[67]))) = aa
	if aa == 0 {
		c = C
		d = 1
		goto a
	}
	ab = m.G1
	ac = m.Env.PyImport_AddModuleRef(m, ab+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[68]))) = ac
	if ac == 0 {
		c = C
		d = 1
		goto a
	}
	ad = 0
	D = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[67])))
	bc = m.Env.PyObject_SetAttrString(m, ba, D+84169, bb)
	a = m.M
	if !(ad <= bc) {
		c = ad
		d = 1
		goto a
	}
	bd = m.G7
	E = *(*int32)(unsafe.Add(a, uint32(bd)))
	if E&-65536 == 51314688 {
		goto t
	}
	ae = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(E) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(E)>>(uint(ae)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F + 40568
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 46433
	af = b + 64
	be = m.Env.PyOS_snprintf(m, af, int32(200), F+68343, b+ae)
	a = m.M
	ag = 1
	G = 0
	bf = m.Env.PyErr_WarnEx(m, G, af, ag)
	a = m.M
	if bf < G {
		c = G
		d = ag
		goto a
	}
t:
	ah = 0
	bg = m.G1
	ai = m.Env.PyTuple_New(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[69]))) = ai
	if ai == 0 {
		c = ah
		d = 1
		goto a
	}
	aj = 0
	ak = m.G1
	al = m.Env.PyBytes_FromStringAndSize(m, ak+104833, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[70]))) = al
	if al == 0 {
		c = aj
		d = 1
		goto a
	}
	H = 0
	am = m.G1
	an = m.Env.PyUnicode_FromStringAndSize(m, am+104833, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[71]))) = an
	if an == H {
		c = H
		d = 1
		goto a
	}
	I = 0
	t = I
	J = I
	K = I
u:
	ao = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ao+188592+t))))
	ap = bh & 31
	aq = 0
	u = m.Env.PyUnicode_DecodeUTF8(m, ao+188864+J, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	if u == aq {
		v = u
		goto h
	}
	if uint32(K) < 20 {
		v = u
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = bi
h:
	if v != 0 {
		goto v
	}
	c = 0
	d = 1
	goto a
w:
	at = m.G1
	au = at + 188864 + ar
	av = m.Env.PyBytes_FromStringAndSize(m, au, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[72]))) = av
	L = 1
	w = 0
	if av == w {
		c = w
		d = L
		goto a
	}
	bk = m.G1
	aw = m.Env.PyBytes_FromStringAndSize(m, au+2, int32(141))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[73]))) = aw
	if aw == 0 {
		c = w
		d = L
		goto a
	}
	N = 88
x:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl+893140+N)))
	bn = m.Env.PyObject_Hash(m, bm)
	a = m.M
	if bn == -1 {
		c = w
		d = L
		goto a
	}
	ax = N + 4
	if ax != 364 {
		N = ax
		goto x
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo != 0 {
		goto b
	}
	bp = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	ay = 1
	n = m.Env.PyTuple_Pack(m, ay, b)
	a = m.M
	if n == 0 {
		goto y
	}
	az = m.G1
	aA = Fn2337(m, 0, az+711712, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[74]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		aD = aA
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[74])))
	aD = br
z:
	if aD != 0 {
		goto i
	}
y:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto i
	}
	c = ay
	d = 1
	goto a
v:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj+893140+t+88))) = v
	ar = J + ap
	as = K + 1
	if as != 67 {
		t = t + 4
		J = ar
		K = as
		goto u
	}
	goto w
b:
	aV = 1
	c = aV
	d = aV
	goto a
i:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		goto b
	}
	O = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[74])))
	aE = Fn2337(m, bu, O+711800, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[75]))) = aE
	if aE != 0 {
		goto B
	}
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv != 0 {
		goto b
	}
B:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[76])))
	if bx == 0 {
		goto C
	}
	P = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[65])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[77])))
	bA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	bB = m.Env.PyObject_SetAttr(m, by, bz, bA)
	a = m.M
	if bB < 0 {
		goto b
	}
C:
	Q = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if Q == 0 {
		goto b
	}
	bC = m.G1
	bD = m.Env.PyDict_GetItemString(m, Q, bC+40568)
	a = m.M
	if bD != 0 {
		goto D
	}
	aF = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[65])))
	bF = m.Env.PyDict_SetItemString(m, Q, aF+40568, bE)
	a = m.M
	if bF < 0 {
		goto b
	}
D:
	i = m.G1
	aG = m.G11
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = i + 893480
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82]))) = i + 893408
	bG = Fn2338(m)
	a = m.M
	if bG < 0 {
		goto b
	}
	bH = Fn2339(m)
	a = m.M
	if bH < 0 {
		goto b
	}
	bI = Fn2340(m)
	a = m.M
	if bI < 0 {
		goto b
	}
	bJ = Fn2341(m)
	a = m.M
	if bJ < 0 {
		goto b
	}
	R = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[66])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[83])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[84])))
	bN = m.Env.PyDict_SetItem(m, bK, bL, bM)
	a = m.M
	if bN < 0 {
		goto b
	}
	h = 1
	S = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[85])))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86])))
	bR = m.Env.PyDict_SetItem(m, bO, bP, bQ)
	a = m.M
	if !(0 <= bR) {
		c = h
		d = 3
		goto a
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2342(m, o, b+60, b+56, b+52)
	a = m.M
	aH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[66])))
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[87])))
	bU = m.G9
	bV = m.Env.PyDict_SetItem(m, bS, bT, bU)
	a = m.M
	if -1 < bV {
		goto E
	}
	bW = m.G4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = Fn2343(m, o, bX)
	a = m.M
	if bY != 0 {
		goto F
	}
	q = 0
	r = 11
G:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2346(m, o, cp, cq, cr)
	a = m.M
	if q == 0 {
		c = h
		d = r
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		c = h
		d = r
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		c = h
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = h
	d = r
	goto a
j:
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	aJ = 16
	if f == 0 {
		c = h
		d = aJ
		goto a
	}
	aK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[88])))
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[89])))
	cd = m.Env.PyDict_SetItem(m, f, cb, cc)
	a = m.M
	if cd < 0 {
		c = h
		d = aJ
		goto a
	}
	y = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	g = Fn2347(m, ce, cf, cg, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g != 0 {
		goto H
	}
	k = 1
	l = 16
	goto d
F:
	x = m.G1
	Fn2344(m, x+40568, 11, x+2121)
	a = m.M
	Fn2345(m, o, b+48, b+44, b+40)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	b4 = m.G10
	b5 = m.Env.PyDict_SetItem(m, b2, b3, b4)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 <= b5 {
		goto I
	}
	q = aI
	r = 13
	goto G
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2335(m, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2335(m, b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2335(m, b1)
	a = m.M
	goto j
I:
	Fn2335(m, aI)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2335(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2335(m, b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2346(m, o, b8, b9, ca)
	a = m.M
	goto j
H:
	ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	if p == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	aL = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[66])))
	ck = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	cl = m.Env.PyDict_SetItem(m, cj, ck, g)
	a = m.M
	if !(aM <= cl) {
		c = 1
		d = 16
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	j = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		aP = 1
		k = aP
		l = aP
		goto d
	}
	aQ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[66])))
	cn = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[93])))
	co = m.Env.PyDict_SetItem(m, cm, cn, j)
	a = m.M
	if co < 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
o:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto c
	}
	cx = m.G1
	cy = m.G3
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+40563)
	a = m.M
	goto c
q:
	a4 = 0
	goto r
}
func Fn2798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bv, b, h, q, l, bw, bx, X, by, Y, bz, Z, r, aa, bA int32
	var ab, bB, ac, s, ad, bC, ae, bD, af, t, ag, bE, ah, bF, ai, u int32
	var aj, bG, ak, bH, al, v, am, bI, an, bJ, ao, w, ap, bK, aq, bL int32
	var ar, x, as, bM, at, bN, au, y, av, bO, aw, bP, ax, z, ay, bQ int32
	var az, bR, aA, A, aB, bS, aC, bT, aD, B, aE, bU, aF, bV, aG, C int32
	var aH, bW, aI, bX, aJ, bY, c, bZ, aK, b0, aL, b1, aM, b2, aN, b3 int32
	var aO, b4, aP, b5, aQ, b6, aR, b7, aS, b8, aT, b9, aU, ca, aV, cb int32
	var d, aW, n, cc, cd, ce, aX, D, o, aY, aZ, a0, a1, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, a2, cf, S, cg, k, a3 int32
	var a4, ch, ci, cj, a5, f, ck, cl, T, U, a6, a7, a8, a9, e, g int32
	var ba, bb, bc, cm, i, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, V, p, br, bs, bt, bu int32
	var j, cn, co, cp, cq, cr, cs, ct int64
	_ = ce
	W = 0
	bv = m.G0
	b = bv - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	h = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	if l3 == W {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto g
	}
	if q == 0 {
		goto f
	}
	if l2 != 0 {
		goto h
	}
	l = 0
	bw = m.G1
	bx = Fn2754(m, l3, l1+l2<<2, b+96, l, b+32, l, q, bw+70830, l)
	a = m.M
	if bx < l {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if X != 0 {
		r = X
		goto p
	}
	by = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Y {
		goto q
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y + 1
q:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	r = Z
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aa != 0 {
		s = aa
		goto r
	}
	bA = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ab {
		goto s
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ab + 1
s:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	s = ac
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad != 0 {
		t = ad
		goto t
	}
	bC = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ae {
		goto u
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ae + 1
u:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	t = af
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag != 0 {
		u = ag
		goto v
	}
	bE = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ah {
		goto w
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ah + 1
w:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	u = ai
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aj != 0 {
		v = aj
		goto x
	}
	bG = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ak {
		goto y
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ak + 1
y:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	v = al
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am != 0 {
		w = am
		goto z
	}
	bI = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < an {
		goto A
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an + 1
A:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	w = ao
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap != 0 {
		x = ap
		goto B
	}
	bK = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aq {
		goto C
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aq + 1
C:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	x = ar
B:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as != 0 {
		y = as
		goto D
	}
	bM = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < at {
		goto E
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = at + 1
E:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	y = au
D:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av != 0 {
		z = av
		goto F
	}
	bO = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aw {
		goto G
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aw + 1
G:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	z = ax
F:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay != 0 {
		A = ay
		goto H
	}
	bQ = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < az {
		goto I
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = az + 1
I:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	A = aA
H:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB != 0 {
		B = aB
		goto J
	}
	bS = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aC {
		goto K
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aC + 1
K:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	B = aD
J:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE != 0 {
		C = aE
		goto L
	}
	bU = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aF {
		goto M
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aF + 1
M:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	C = aG
L:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH != 0 {
		E = r
		F = aH
		G = s
		H = t
		I = u
		J = v
		K = w
		L = x
		N = y
		O = z
		P = A
		Q = B
		R = C
		goto i
	}
	bW = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aI {
		goto N
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aI + 1
N:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	E = r
	F = aJ
	G = s
	H = t
	I = u
	J = v
	K = w
	L = x
	N = y
	O = z
	P = A
	Q = B
	R = C
i:
	a2 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[101])))
	S = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[102])))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cf, S, cg)
	a = m.M
	if k == 0 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		f = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + 1
	f = k
j:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = m.G21
	if ck == cl {
		goto P
	}
	e = 0
	g = f
	ba = b + 96 | 4
	bb = -2147483648
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	bc = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	i = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[104])))
	if i == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
S:
	be = m.Env.PyObject_Vectorcall(m, g, ba, bb, i)
	a = m.M
	if e == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if be == 0 {
		goto a
	}
	bq = be
T:
	V = 0
U:
	p = *(*int32)(unsafe.Add(a, uint32(b+32+V)))
	if p == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	bt = V + 4
	if bt != 52 {
		V = bt
		goto U
	}
	bu = bq
V:
	m.G0 = b + 160
	return bu
m:
	D = aX
W:
	o = *(*int32)(unsafe.Add(a, uint32(b+32+D)))
	if o == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	a0 = D + 4
	if a0 != 52 {
		D = a0
		goto W
	}
	a1 = m.G1
	Fn2648(m, a1+70804, 964, a1+2613)
	a = m.M
	bu = 0
	goto V
g:
	aX = 0
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70830
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	cc = m.G12
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, n+104287, b)
	a = m.M
	aX = aW
	goto m
f:
	if l2 != 0 {
		goto h
	}
	bY = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bY)))
	if c < 1073741824 {
		goto X
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
Y:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0
Z:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
aa:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b2
ab:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3
ac:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
ad:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
ae:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
af:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
ag:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
ah:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
ai:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
n:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	O = d
	P = d
	Q = d
	R = d
	goto i
aj:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	if 1073741811 < c {
		goto n
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = c + 13
	goto n
ak:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = c + 11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	if c != 1073741813 {
		goto aj
	}
	goto ai
al:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = c + 10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	if c < 1073741814 {
		goto ak
	}
	goto ah
am:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	if c != 1073741815 {
		goto al
	}
	goto ag
an:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	if c < 1073741816 {
		goto am
	}
	goto af
ao:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	if c != 1073741817 {
		goto an
	}
	goto ae
ap:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	if c < 1073741818 {
		goto ao
	}
	goto ad
aq:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	if c != 1073741819 {
		goto ap
	}
	goto ac
ar:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	if c < 1073741820 {
		goto aq
	}
	goto ab
as:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	if c != 1073741821 {
		goto ar
	}
	goto aa
at:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	if c < 1073741822 {
		goto as
	}
	goto Z
X:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	if c != 1073741823 {
		goto at
	}
	goto Y
a:
	bp = m.G1
	Fn2648(m, bp+70804, 1011, bp+2613)
	a = m.M
	bq = 0
	goto T
O:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto au
	}
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, a4, ci)
	a = m.M
	if cj == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a5 = Fn2664(m, S)
	a = m.M
	if a5 == 0 {
		goto a
	}
	f = a5
	goto j
P:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a6 + 1
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	e = U
	g = T
	ba = b + 96
	bb = 1
	goto Q
R:
	if e == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn3846(m *base.Module) int32 {
	a := m.M
	var ac, b, A, c, n, ad, ae, af, ag, ah, ai, aj, B, o, ak, al int32
	var C, am, an, ao, ap, D, u, aq, E, ar, as, at, au, F, d, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, G int32
	var v, aL, aM, aN, aO, aP, aQ, H, h, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, I, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, J int32
	var e, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, K, p, bs, bt, bu, bv, bw, bx, by, L, q, bz, bA, bB int32
	var bC, bD, bE, bF, N, l, bG, bH, bI, bJ, bK, bL, bM, bN, O, r int32
	var bO, bP, bQ, bR, bS, bT, bU, P, s, bV, bW, bX, bY, bZ, b0, b1 int32
	var Q, t, b2, b3, b4, b5, b6, b7, b8, R, g, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, S, j, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, T, f, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, U, k, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, V int32
	var w, cT, cU, cV, cW, cX, W, X, Y, y, Z, z, aa, ab, x int32
	var cY, cZ, c0, c1 int64
	ac = m.G0
	b = ac - 144
	m.G0 = b
	A = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		x = A
		goto b
	}
	n = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	B = Fn3859(m, b+76, b+80, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	D = Fn3859(m, b+72, b+80, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118]))) = D
	if D == 0 {
		goto a
	}
	u = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	E = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	at = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	F = Fn3859(m, b+68, b+80, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	cY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	G = Fn3859(m, b+64, b+80, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))) = G
	if G == 0 {
		goto a
	}
	v = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142])))
	H = Fn3859(m, b+60, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	cZ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	I = Fn3859(m, b+56, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	J = Fn3859(m, b+52, b+80, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	K = Fn3859(m, b+48, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))) = K
	if K == 0 {
		goto a
	}
	p = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	L = Fn3859(m, b+44, b+80, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175]))) = L
	if L == 0 {
		goto a
	}
	q = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[177])))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[178])))
	N = Fn3859(m, b+40, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[179]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[183])))
	O = Fn3859(m, b+36, b+80, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184]))) = O
	if O == 0 {
		goto a
	}
	r = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	P = Fn3859(m, b+32, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188]))) = P
	if P == 0 {
		goto a
	}
	s = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[191])))
	Q = Fn3859(m, b+28, b+80, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[192]))) = Q
	if Q == 0 {
		goto a
	}
	t = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195])))
	R = Fn3859(m, b+24, b+80, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = c0
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = c1
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	S = Fn3859(m, b+20, b+80, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	T = Fn3859(m, b+16, b+80, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))) = T
	if T == 0 {
		goto a
	}
	f = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	U = Fn3859(m, b+12, b+80, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	V = Fn3859(m, b+8, b+80, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[222])))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[223])))
	W = Fn3859(m, b+4, b+80, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[224]))) = W
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		x = 0
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	y = 0
	if Y == y {
		ab = y
		goto c
	}
	x = y
b:
	m.G0 = b + 144
	return x
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = ab
	goto b
a:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		x = A
		goto b
	}
	z = -1
	aa = Z + z
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		x = z
		goto b
	}
	ab = z
	goto c
}
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bo, b, bp, P, Q, aa, bq, br, r, C, bs, bt, bu, D, ab int32
	var c, bv, bw, bx, by, E, bz, bA, bB, ac, ad, ae, af, ag, ah, bC int32
	var R, ai, bD, bE, F, bF, bG, aj, bH, ak, bI, bJ, q, bK, al, am int32
	var G, bL, bM, bN, an, s, ao, ap, bO, bP, w, H, aq, ar, bQ, bR int32
	var x, as, at, au, S, av, aw, T, ax, bS, U, ay, bT, bU, d, az int32
	var aA, bV, bW, i, aB, aC, V, bX, bY, bZ, b0, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, b1, b2, g, aM, aN, aO, b3, b4, t, aP, b5, b6 int32
	var j, aQ, aR, aS, aT, aU, aV, b7, b8, b9, ca, aW, aX, aY, aZ, a0 int32
	var cb, a1, cc, a2, cd, ce, h, cf, a3, cg, a4, W, ch, ci, a5, cj int32
	var ck, cl, cm, a6, u, a7, a8, cn, co, v, a9, ba, cp, cq, I, bb int32
	var bc, X, J, Y, bd, be, y, z, A, bf, bg, k, l, bh, bi, K int32
	var L, N, e, f, bj, n, o, bk, bl, p, O, bm, bn, B int32
	var cr int64
	_, _ = bu, bB
	Z = 0
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bp = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == Z {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 50544
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104833
	bz = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, E+104287, b)
	a = m.M
c:
	ag = m.G1
	Fn4200(m, ag+50506, 320, ag+784)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		B = p
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		B = p
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		B = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = p
	goto f
e:
	if n == 0 {
		p = o
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		p = o
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
	goto d
a:
	bj = m.G1
	Fn4200(m, bj+50506, f, bj+784)
	a = m.M
	n = e
	o = 0
	goto e
k:
	if ah != 0 {
		goto K
	}
	bC = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[231])))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		p = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[231])))
	p = bE
	goto d
L:
	ae = 0
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ae <= af {
		ah = af
		goto k
	}
	e = ae
	f = 322
	goto a
M:
	if r == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
h:
	bv = m.G9
	if c == bv {
		goto l
	}
	bw = m.G10
	if c == bw {
		goto l
	}
	bx = m.G5
	if c != bx {
		goto L
	}
l:
	by = m.G9
	ah = base.B2i32(c == by)
	goto k
i:
	if l2 != 1 {
		goto J
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto h
j:
	bq = m.G1
	br = Fn4280(m, l3, l1+l2<<2, b+64, b+60, l2, P, bq+50544)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if br < 0 {
		goto M
	}
	if l2 != 0 {
		c = r
		goto h
	}
	if r != 0 {
		c = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 50544
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104833
	bs = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, C+104287, b+32)
	a = m.M
	goto c
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto j
K:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if bF&16 != 0 {
		goto P
	}
	bG = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[232])))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ak == 0 {
		goto Q
	}
	bI = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, F, aj)
	a = m.M
	q = bI
R:
	if q == 0 {
		goto m
	}
	bK = m.G1
	al = 326
	am = 0
	G = m.Env.PyObject_Repr(m, q)
	a = m.M
	if G != 0 {
		goto S
	}
	y = am
	z = q
	A = al
n:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		e = y
		f = A
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg == 0 {
		K = y
		L = z
		N = A
		goto g
	}
	e = y
	f = A
	goto a
m:
	e = 0
	f = 326
	goto a
g:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	e = K
	f = N
	goto a
b:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		e = d
		f = l
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		e = d
		f = l
		goto a
	}
	K = d
	L = k
	N = l
	goto g
o:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if aH == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
T:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		e = d
		f = V
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	b4 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[234])))
	if t == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
W:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[235])))
	j = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483646), t)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if j == 0 {
		e = d
		f = V
		goto a
	}
	b7 = m.G9
	if j == b7 {
		goto v
	}
	b8 = m.G10
	if j == b8 {
		goto v
	}
	b9 = m.G5
	if j != b9 {
		goto X
	}
v:
	ca = m.G9
	aX = base.B2i32(j == ca)
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if aX != 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		n = d
		o = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
	n = d
	o = c
	goto e
Z:
	if 1073741823 < H {
		goto m
	}
	aE = H + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	aF = 0
	aG = 326
	if aE != 0 {
		e = aF
		f = aG
		goto a
	}
	K = aF
	L = s
	N = aG
	goto g
P:
	bS = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[226])))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		d = U
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[226])))
	d = bU
aa:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ab:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	V = 333
	if i == 0 {
		e = d
		f = V
		goto a
	}
	bX = m.G9
	if i == bX {
		goto y
	}
	bY = m.G10
	if i == bY {
		goto y
	}
	bZ = m.G5
	if i != bZ {
		goto ac
	}
y:
	b0 = m.G9
	aH = base.B2i32(i == b0)
	goto o
Q:
	bJ = m.Env.PyObject_GetAttr(m, F, aj)
	a = m.M
	q = bJ
	goto R
S:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[236])))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bN = m.G27
	if bM == bN {
		s = G
		goto z
	}
	an = Fn4290(m, G, bL)
	a = m.M
	if an != 0 {
		s = an
		goto z
	}
	y = am
	z = q
	A = al
	goto n
z:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto A
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[237])))
	w = m.Env.PyUnicode_Concat(m, bP, s)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if w == 0 {
		goto Z
	}
	if 1073741823 < H {
		goto B
	}
	aq = H + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	bQ = m.G12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	x = Fn4192(m, bR, b+68, -2147483647)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	au = 326
	if x == 0 {
		e = ar
		f = au
		goto a
	}
	S = 0
	Fn4236(m, x, S, S)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		e = S
		f = au
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	T = 0
	ax = 326
	if aw == T {
		K = T
		L = x
		N = ax
		goto g
	}
	e = T
	f = ax
	goto a
ac:
	aD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aD {
		aH = aD
		goto o
	}
	k = i
	l = 333
	goto b
D:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if X == 0 {
		e = d
		f = Y
		goto a
	}
	y = d
	z = X
	A = Y
	goto n
q:
	cb = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[228])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if a2 == 0 {
		goto ad
	}
	cd = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	h = cd
ae:
	if h != 0 {
		goto af
	}
	e = d
	f = 338
	goto a
V:
	X = g
	J = g
	Y = 333
	goto D
X:
	aW = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aW {
		aX = aW
		goto Y
	}
	k = j
	l = 333
	goto b
ad:
	ce = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	h = ce
	goto ae
af:
	cf = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[229])))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if a4 == 0 {
		goto ag
	}
	W = 338
	ch = m.G1
	ci = m.Env.Py_EnterRecursiveCall(m, ch+11065)
	a = m.M
	if ci != 0 {
		k = h
		l = W
		goto b
	}
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, h, a3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a5 != 0 {
		u = a5
		goto F
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj != 0 {
		k = h
		l = W
		goto b
	}
	ck = m.G1
	cl = m.G19
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+43629)
	a = m.M
	k = h
	l = W
	goto b
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[230])))
	v = m.Env.PyNumber_Add(m, co, u)
	a = m.M
	if v != 0 {
		goto ah
	}
	X = 0
	J = u
	Y = 338
	goto D
ag:
	a6 = m.Env.PyObject_Call(m, h, a3, int32(0))
	a = m.M
	if a6 != 0 {
		u = a6
		goto F
	}
	k = h
	l = 338
	goto b
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[230])))
	I = m.Env.PyNumber_Add(m, v, cq)
	a = m.M
	if I == 0 {
		k = v
		l = 338
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		n = d
		o = I
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		n = d
		o = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = d
	o = I
	goto e
}
func Fn4617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bz, b, bA, K, L, Z, bB, aa, bC, n, D, bD, bE, bF, E int32
	var ab, N, ac, bG, O, bH, u, ad, F, bI, bJ, bK, ae, af, ag, bL int32
	var bM, bN, ah, f, bO, ai, bP, aj, bQ, bR, g, ak, al, bS, bT, P int32
	var Q, am, an, ao, ap, v, p, aq, ar, as, c, at, au, av, aw, ax int32
	var bU, bV, ay, az, G, aA, bW, aB, R, aC, aD, w, bX, bY, bZ, b0 int32
	var aE, aF, b1, b2, b3, H, aG, S, aH, aI, aJ, T, x, y, aK, aL int32
	var d, aM, aN, b4, U, e, o, b5, b6, aO, aP, aQ, aR, aS, h, i int32
	var q, aT, b7, V, b8, z, aU, aV, b9, ca, cb, aW, aX, aY, r, s int32
	var aZ, a0, a1, j, cc, cd, W, X, a2, a3, a4, a5, a6, A, t, a7 int32
	var a8, a9, ba, bb, bc, bd, I, be, B, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, ce, bo, bp, cf, cg, ch, k, bq, br, bs, bt, bu, bv, l int32
	var J, bw, bx, by, C int32
	var ci int64
	_, _, _, _, _ = bF, bK, b0, b3, ch
	Y = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	bA = m.G1
	ci = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	if l3 == Y {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 62142
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 104833
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, F+104287, b+48)
	a = m.M
a:
	by = m.G1
	Fn4346(m, by+62135, 1456, by+2225)
	a = m.M
	C = 0
d:
	m.G0 = b + 128
	return C
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		C = l
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		C = l
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		C = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = l
	goto d
h:
	l = 0
	goto b
e:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bv = m.G1
	Fn4346(m, bv+62135, 1462, bv+2225)
	a = m.M
	goto h
c:
	if k == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	bs = m.G1
	Fn4346(m, bs+62135, 1462, bs+2225)
	a = m.M
	goto h
t:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ce = Fn4561(m)
	a = m.M
	if ce != 0 {
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	bo = m.G1
	if e != 0 {
		goto L
	}
	bp = 21920
M:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo + bp
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, bo+45284, b+32)
	a = m.M
	k = e
	goto c
v:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if q == 0 {
		l = B
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		l = B
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		l = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = B
	goto b
f:
	be = m.G1
	Fn4346(m, be+62135, I, be+2225)
	a = m.M
	B = 0
	goto v
j:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cd = m.G21
	if cc == cd {
		goto N
	}
	a6 = b + 112 | 4
	A = j
	t = 0
	a7 = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	a8 = 0
	a9 = Fn4371(m, A, a6, a7, a8)
	a = m.M
	if t == a8 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if a9 != 0 {
		B = a9
		goto v
	}
	I = 1464
	goto f
l:
	a1 = m.G1
	Fn4346(m, a1+62135, 1462, a1+2225)
	a = m.M
	goto h
m:
	bO = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[241])))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aj == 0 {
		goto P
	}
	bQ = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	g = bQ
Q:
	if g != 0 {
		goto R
	}
	r = f
	s = 0
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		k = s
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		k = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto c
S:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto T
	}
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, ag, bM)
	a = m.M
	if bN == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ah = Fn4370(m, O)
	a = m.M
	if ah == 0 {
		goto l
	}
	f = ah
	goto m
U:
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
o:
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[239])))
	O = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[240])))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bG, O, bH)
	a = m.M
	if u == 0 {
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		f = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
	f = u
	goto m
q:
	if l2 != 1 {
		goto K
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	N = E
	goto o
r:
	bB = m.G1
	aa = 0
	bC = Fn4490(m, l3, l1+l2<<2, b+112, b+108, l2, K, bB+62142, aa)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bC < aa {
		goto U
	}
	if l2 != 0 {
		N = n
		goto o
	}
	if n != 0 {
		N = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D + 62142
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D + 104833
	bD = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+104287, b+80)
	a = m.M
	goto a
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto r
P:
	bR = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	g = bR
	goto Q
R:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto z
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bT = m.G21
	if bS == bT {
		goto X
	}
	v = g
	p = 0
	aq = b + 116
	ar = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	as = 0
	c = Fn4371(m, v, aq, ar, as)
	a = m.M
	if p == as {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if c == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G31
	if ax == bU {
		goto Z
	}
	bV = m.G32
	if ax != bV {
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay != 2 {
		w = ay
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		aB = az
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = bW
ab:
	R = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if aC <= 1073741823 {
		aI = aC
		aJ = G
		T = R
		goto C
	}
	x = G
	y = R
D:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		h = x
		i = y
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL == 0 {
		aQ = c
		aR = x
		aS = y
		goto E
	}
	h = x
	i = y
g:
	q = Fn4616(m, h, i)
	a = m.M
	if q != 0 {
		goto ac
	}
	I = 1463
	goto f
X:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ad:
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto F
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	v = P
	p = Q
	aq = b + 112
	ar = 2
	goto Y
af:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		r = d
		s = e
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		r = d
		s = e
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = d
	s = e
	goto n
E:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	h = aR
	i = aS
	goto g
aa:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto G
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	e = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e != 0 {
		goto ag
	}
	bl = 0
	goto t
C:
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
	x = aJ
	y = T
	goto D
ah:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
ai:
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aH {
		x = H
		y = S
		goto D
	}
	aI = aH
	aJ = H
	T = S
	goto C
B:
	if w < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bX = m.G1
	bY = m.G22
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, bX+104371, b)
	a = m.M
	goto e
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD == 2 {
		goto ah
	}
	w = aD
	goto B
aj:
	if w < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	aE = m.G1
	if w == 1 {
		goto ak
	}
	aF = 21920
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE + aF
	b1 = m.G22
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, aE+45284, b+16)
	a = m.M
	goto e
ak:
	aF = 104833
	goto al
ag:
	o = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if o == 0 {
		bl = 1
		goto t
	}
	b5 = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b6 = Fn4560(m, b5, 2)
	a = m.M
	if b6 < 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		h = e
		i = o
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		h = e
		i = o
		goto g
	}
	aQ = d
	aR = e
	aS = o
	goto E
ac:
	aT = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[239])))
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[242])))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, V, b8)
	a = m.M
	if z == 0 {
		goto am
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		j = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aU + 1
	j = z
	goto j
am:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto H
	}
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aV, ca)
	a = m.M
	if cb != 0 {
		goto an
	}
	I = 1464
	goto f
H:
	aW = Fn4370(m, V)
	a = m.M
	if aW != 0 {
		j = aW
		goto j
	}
	I = 1464
	goto f
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
N:
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + 1
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	a6 = b + 112
	A = W
	t = X
	a7 = 4
	goto O
L:
	bp = 104833
	goto M
}
func Fn6059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, bX, b, c, bY, ad, ae, az, bZ, b0, n, I, b1, b2, b3, J int32
	var aA, j, aB, b4, af, b5, x, aC, K, b6, b7, b8, aD, aE, aF, b9 int32
	var ca, cb, aG, d, aH, e, y, aI, cc, aJ, f, g, cd, ce, ag, aK int32
	var cf, h, ah, aL, cg, i, aM, aN, aO, aP, ch, ci, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, cj, ck, cl, cm, cn, o, z, A, aZ, a0, ai int32
	var aj, a1, a2, p, L, l, N, a3, O, a4, a5, a6, a7, a8, a9, ba int32
	var co, q, bb, cp, cq, bc, bd, be, bf, bg, bh, B, C, cr, cs, bi int32
	var bj, bk, bl, P, k, ct, ak, cu, al, bm, bn, Q, bo, bp, bq, br int32
	var bs, am, an, D, ao, ap, bt, bu, bv, E, bw, bx, by, bz, bA, aq int32
	var ar, as, at, au, av, aw, ax, R, S, T, U, V, W, X, Y, bB int32
	var bC, r, s, F, t, Z, u, v, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, ay, aa, ab, bO, bP, w, ac, bQ, bR, bS, bT, bU, bV int32
	var bW, G int32
	var cv int64
	_, _ = b3, b8
	H = 0
	bX = m.G0
	b = bX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == H {
		G = H
		goto c
	}
	bY = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	if l3 == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 16586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 104833
	b6 = m.G12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, K+104287, b)
	a = m.M
a:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bW = m.G1
	Fn5898(m, bW+16557, 169, bW+1745)
	a = m.M
	G = H
c:
	m.G0 = b + 80
	return G
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bQ {
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	if bR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
f:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		G = w
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		G = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = w
	goto c
z:
	bO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bO {
		w = ab
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bP
	if bP != 0 {
		w = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = ab
	goto b
d:
	if s == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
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
	if u == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bN = m.G1
	Fn5898(m, bN+16557, Z, bN+1745)
	a = m.M
	ay = 0
	if F == ay {
		w = ay
		goto b
	}
	aa = F
	ab = ay
	goto z
A:
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		r = R
		s = S
		F = T
		t = U
		Z = V
		u = W
		v = Y
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		r = R
		s = S
		F = T
		t = U
		Z = V
		u = W
		v = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	r = R
	s = S
	F = T
	t = U
	Z = V
	u = W
	v = Y
	goto d
B:
	if aw == 0 {
		r = aq
		s = ar
		F = as
		t = at
		Z = au
		u = av
		v = ax
		goto d
	}
	R = aq
	S = ar
	T = as
	U = at
	V = au
	W = av
	X = aw
	Y = ax
	goto A
C:
	by = 0
	if E == by {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	aq = c
	ar = e
	as = by
	at = bv
	au = 170
	av = bw
	aw = d
	ax = bx
	goto B
m:
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	bv = ap
	E = an
	bw = ao
	bx = am
	goto C
E:
	am = bq
	an = i
	D = h
	ao = br
	ap = bs
	goto m
n:
	bp = m.G1
	Fn5898(m, bp+16557, 170, bp+1745)
	a = m.M
	w = 0
	goto b
o:
	aH = 0
	e = m.Env.PyList_New(m, aH)
	a = m.M
	if e != 0 {
		goto P
	}
	y = 0
	R = y
	S = y
	T = y
	U = y
	V = 170
	W = aH
	X = d
	Y = y
	goto A
Q:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto R
	}
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aF, ca)
	a = m.M
	if cb == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aG = Fn5901(m, af)
	a = m.M
	if aG == 0 {
		goto n
	}
	d = aG
	goto o
S:
	if n == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
p:
	aB = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[244])))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[245])))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b4, af, b5)
	a = m.M
	if x == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		d = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	d = x
	goto o
w:
	if l2 != 1 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	j = J
	goto p
x:
	bZ = m.G1
	b0 = Fn6017(m, l3, l1+l2<<2, b+64, c, b+60, l2, ad, bZ+16586, 1)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b0 < 0 {
		goto S
	}
	if l2 != 0 {
		j = n
		goto p
	}
	if n != 0 {
		j = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 16586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 104833
	b1 = m.G12
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, I+104287, b+32)
	a = m.M
	goto a
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto x
P:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	cc = m.Env.PyDict_Size(m, c)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
V:
	f = 0
	g = aI
W:
	cd = m.Env.PyDict_Size(m, c)
	a = m.M
	if cc != cd {
		goto X
	}
	ce = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if ce == 0 {
		goto Y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		h = ag
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = cf
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		i = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = cg
aa:
	if f == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ci = m.G27
	if ch != ci {
		goto ab
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		C = h
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
	C = h
F:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = m.G27
	if cr != cs {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		P = i
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bi + 1
	P = i
G:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k != 0 {
		goto ad
	}
	bq = 0
	br = P
	bs = C
	goto E
ae:
	bo = 0
	bq = k
	br = bo
	bs = bo
	goto E
H:
	am = 0
	an = i
	D = h
	ao = bk
	ap = bl
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	a3 = 0
	O = Fn5893(m, p, N, L, a3)
	a = m.M
	if l == a3 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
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
	if O == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ba + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	co = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[246])))
	if q != 0 {
		goto ag
	}
	bh = j
ah:
	B = 0
	aq = B
	ar = B
	as = O
	at = B
	au = 171
	av = B
	aw = bh
	ax = B
	goto B
ai:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 1
ak:
	ai = 2
	aj = b + 64
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		p = z
		L = ai
		l = A
		N = aj
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		p = z
		L = ai
		l = A
		N = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = z
	L = ai
	l = A
	N = aj
	goto e
X:
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+39568)
	a = m.M
	o = 0
	if f == o {
		bv = o
		E = g
		bw = o
		bx = o
		goto C
	}
	am = o
	an = g
	D = f
	ao = o
	ap = o
	goto m
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto K
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if f == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = m.G21
	if cj == ck {
		goto ai
	}
	p = d
	L = -2147483647
	l = 0
	N = b + 68
	goto e
ab:
	aR = m.Env.PyObject_Str(m, h)
	a = m.M
	if aR != 0 {
		C = aR
		goto F
	}
	aS = 0
	bk = aS
	bl = aS
	goto H
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
al:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[247])))
	bc = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), q)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if bc != 0 {
		aa = O
		ab = bc
		goto z
	}
	bh = 0
	goto ah
ac:
	bj = m.Env.PyObject_Str(m, i)
	a = m.M
	if bj != 0 {
		P = bj
		goto G
	}
	bk = 0
	bl = C
	goto H
ad:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	ct = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ct <= ak {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak + 1
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cu+ak<<2))) = k
	Q = 0
v:
	if Q == 0 {
		f = h
		g = i
		goto W
	}
	goto ae
am:
	al = m.Env.PyList_Append(m, e, k)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		Q = al
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		Q = al
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Q = al
	goto v
}
func Fn6230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, I, br, J, K, Z, L, aa, N, ab, O, ac, bs, bt, ad int32
	var bu, ae, bv, af, r, ag, bw, ah, bx, ai, s, by, P, bz, Q, t int32
	var aj, ak, u, al, R, S, T, am, U, an, bA, ao, bB, ap, V, bC int32
	var aq, bD, ar, n, bE, as, at, bF, bG, bH, k, h, W, g, au, bI int32
	var av, bJ, X, bK, o, aw, ax, bL, bM, bN, bO, bP, ay, d, bQ, az int32
	var bR, aA, bS, bT, e, v, aB, bU, aC, bV, aD, bW, bX, c, w, aE int32
	var aF, aG, bY, bZ, x, aH, Y, aI, aJ, aK, b0, b1, aL, b2, aM, b3 int32
	var f, b4, aN, b5, aO, b6, b7, aP, b8, aQ, b9, aR, ca, cb, aS, cc int32
	var aT, cd, aU, ce, cf, aV, aW, aX, aY, cg, aZ, a0, ch, ci, a1, a2 int32
	var cj, a3, ck, y, i, j, a4, p, l, a5, a6, z, a7, a8, A, a9 int32
	var ba, B, bb, bc, C, bd, be, bf, D, cl, cm, cn, E, bg, bh, F int32
	var bi, bj, G, bk, bl, H, bm, bn, bo, q int32
	var bp, co, cp int64
	_, _, _ = bE, bH, cn
	bq = m.G0
	b = bq - 112
	m.G0 = b
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	I = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	co = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
	}
	if J == 0 {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	bE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	as = n + 5130
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto G
	}
	at = 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bF = m.G12
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, n+104287, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	bo = m.G1
	Fn6191(m, bo+77203, 8, bo+1413)
	a = m.M
	q = 0
d:
	m.G0 = b + 112
	return q
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21920
	cl = m.G12
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, D+104287, b+32)
	a = m.M
	goto f
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
I:
	bI = m.G5
	if h != bI {
		f = h
		goto j
	}
	av = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[254])))
	X = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[255])))
	bK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, X, bK)
	a = m.M
	if o == 0 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		d = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	d = o
u:
	bQ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[256])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aA == 0 {
		goto K
	}
	bS = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	e = bS
L:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto M
	}
	if 1073741823 < v {
		goto v
	}
	aB = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bU = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[257])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aD == 0 {
		goto N
	}
	bW = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	c = bW
O:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto P
	}
	if 1073741823 < w {
		goto w
	}
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aG = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto k
	}
	Y = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		aJ = Y
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI
R:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	b0 = m.G5
	if x == 0 {
		y = b0
		goto e
	}
	b1 = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aL {
		f = x
		goto j
	}
	b2 = m.G5
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM
	if aM != 0 {
		f = x
		goto j
	}
	b3 = m.G5
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	f = x
j:
	b4 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[251])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+76))
	if aO == 0 {
		goto S
	}
	b6 = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, g, aN, W)
	a = m.M
	aP = b6
T:
	if 0 <= aP {
		goto U
	}
	i = f
	j = 11
a:
	a4 = m.G1
	Fn6191(m, a4+77203, j, a4+1413)
	a = m.M
	p = i
	l = 0
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		q = l
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		q = l
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		q = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = l
	goto d
o:
	Q = 0
	switch l2 + -2 {
	case 0:
		R = Q
		S = Q
		goto z
	case 1:
		ak = Q
		goto A
	case 2:
		goto V
	default:
		goto D
	}
p:
	bs = m.G1
	bt = Fn6231(m, l3, l1+l2<<2, b+64, b+96, l2, J, bs+80351)
	a = m.M
	if bt < 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad != 0 {
		r = ad
		goto W
	}
	bu = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ae {
		goto X
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae + 1
X:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	r = af
W:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag != 0 {
		s = ag
		goto Y
	}
	bw = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ah {
		goto Z
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah + 1
Z:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	s = ai
Y:
	if 1 < uint32(l2) {
		k = s
		h = r
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if by == 0 {
		bf = l2
		goto t
	}
	P = l2 + 1
	if P == 2 {
		k = s
		h = r
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bz == 0 {
		bf = P
		goto t
	}
	k = s
	h = r
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
C:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ag
	}
	bA = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ao {
		goto ah
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao + 1
ah:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	V = ap
ag:
	if R != 0 {
		k = R
		h = V
		goto b
	}
	bC = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aq {
		goto ai
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aq + 1
ai:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	k = ar
	h = V
	goto b
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	R = ak
	S = u
	goto z
V:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	ak = t
	goto A
E:
	as = n + 5883
	goto F
G:
	at = 2
	goto H
e:
	i = y
	j = 10
	goto a
B:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ck = m.G5
	y = ck
	goto e
P:
	ci = m.G5
	a1 = 10
	if 1073741823 < w {
		i = ci
		j = a1
		goto a
	}
	a2 = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	cj = m.G5
	if a2 != 0 {
		i = cj
		j = a1
		goto a
	}
	a3 = e
	goto B
M:
	cg = m.G5
	aZ = 10
	if 1073741823 < v {
		i = cg
		j = aZ
		goto a
	}
	a0 = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	ch = m.G5
	if a0 == 0 {
		a3 = d
		goto B
	}
	i = ch
	j = aZ
	goto a
J:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto al
	}
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.G5
	bO = m.Env.PyErr_GivenExceptionMatches(m, ax, bM)
	a = m.M
	if bO == 0 {
		y = bN
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	bP = m.G5
	ay = Fn6232(m, X)
	a = m.M
	if ay == 0 {
		y = bP
		goto e
	}
	d = ay
	goto u
K:
	bT = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	e = bT
	goto L
N:
	bX = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	c = bX
	goto O
S:
	b7 = m.Env.PyObject_SetAttr(m, g, aN, W)
	a = m.M
	aP = b7
	goto T
U:
	b8 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[252])))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aR == 0 {
		goto am
	}
	ca = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, g, aQ, f)
	a = m.M
	aS = ca
an:
	if 0 <= aS {
		goto ao
	}
	i = f
	j = 12
	goto a
am:
	cb = m.Env.PyObject_SetAttr(m, g, aQ, f)
	a = m.M
	aS = cb
	goto an
ao:
	cc = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[253])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aU == 0 {
		goto ap
	}
	ce = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, g, aT, k)
	a = m.M
	aV = ce
aq:
	if 0 <= aV {
		goto ar
	}
	i = f
	j = 13
	goto a
ap:
	cf = m.Env.PyObject_SetAttr(m, g, aT, k)
	a = m.M
	aV = cf
	goto aq
ar:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if !(aX <= 1073741823) {
		p = f
		l = aW
		goto x
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	p = f
	l = aY
	goto x
}
func Fn8021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bu, b, bv, T, U, aj, V, bw, bx, o, C, by, bz, bA, D int32
	var ak, j, p, bB, bC, bD, E, bE, bF, bG, al, am, bH, an, bI, ao int32
	var bJ, bK, s, ap, W, F, bL, d, aq, ar, as, at, bM, bN, au, bO int32
	var n, av, bP, bQ, aw, bR, X, c, ax, ay, az, G, aA, bS, bT, k int32
	var aB, aC, bU, bV, bW, bX, aD, aE, aF, aG, bY, bZ, H, aH, aI, i int32
	var b0, b1, b2, aJ, b3, b4, b5, b6, b7, b8, aK, b9, Y, ca, t, aL int32
	var aM, cb, cc, cd, aN, l, ce, cf, I, u, aO, aP, aQ, aR, cg, aS int32
	var Z, ch, aT, q, v, w, aU, aV, aW, r, aX, aY, aZ, a0, a1, a2 int32
	var ci, a3, cj, a4, ck, cl, a5, a6, a7, aa, ab, ac, cm, a8, cn, a9 int32
	var co, cp, ad, ae, af, ag, ah, J, ba, bb, K, L, N, O, bc, bd int32
	var P, Q, R, be, bf, bg, bh, bi, bj, e, f, g, h, bk, x, y int32
	var z, A, bl, bm, bn, bo, bp, bq, S, br, bs, bt, B int32
	var cq int64
	_, _ = bA, bG
	ai = 0
	bu = m.G0
	b = bu - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	bv = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == ai {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 42691
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104833
	bE = m.G12
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, E+104287, b)
	a = m.M
b:
	bt = m.G1
	Fn7816(m, bt+42657, 116, bt+1028)
	a = m.M
	B = 0
c:
	m.G0 = b + 64
	return B
l:
	if x == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if y == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		B = A
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		B = A
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		B = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = A
	goto c
a:
	bk = m.G1
	Fn7816(m, bk+42657, h, bk+1028)
	a = m.M
	x = e
	y = f
	z = g
	A = p
	goto l
m:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	e = d
	f = bg
	g = bh
	h = bj
	goto a
n:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < be {
		e = d
		f = c
		g = P
		h = R
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bf
	if bf != 0 {
		e = d
		f = c
		g = P
		h = R
		goto a
	}
	bg = c
	bh = P
	bi = Q
	bj = R
	goto m
o:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		e = d
		f = K
		g = L
		h = O
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		e = d
		f = K
		g = L
		h = O
		goto a
	}
	bg = K
	bh = L
	bi = N
	bj = O
	goto m
I:
	K = c
	L = i
	N = l
	O = 130
	goto o
p:
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if ag != 0 {
		K = ae
		L = af
		N = ag
		O = ah
		goto o
	}
	e = d
	f = ae
	g = af
	h = ah
	goto a
J:
	ae = c
	af = i
	ag = I
	ah = 130
	J = u
	goto p
r:
	cm = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[261])))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a9 == 0 {
		goto K
	}
	co = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	ad = co
L:
	if ad == 0 {
		goto M
	}
	x = ac
	y = ab
	z = aa
	A = ad
	goto l
N:
	bH = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[262])))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ao == 0 {
		goto O
	}
	bJ = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, j, an)
	a = m.M
	s = bJ
P:
	ap = 119
	if s != 0 {
		goto Q
	}
	W = 0
	e = W
	f = W
	g = W
	h = ap
	goto a
R:
	if o == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	p = 0
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[261])))
	bD = m.Env.PyObject_HasAttrWithError(m, j, bC)
	a = m.M
	switch bD + 1 {
	case 0:
		e = p
		f = p
		g = p
		h = 118
		goto a
	case 1:
		goto N
	default:
		aa = p
		ab = p
		ac = p
		goto r
	}
j:
	if l2 != 1 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	j = D
	goto h
k:
	V = 0
	bw = m.G1
	bx = Fn8002(m, l3, l1+l2<<2, b+56, V, b+52, l2, T, bw+42691, V)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bx < V {
		goto R
	}
	if l2 != 0 {
		j = o
		goto h
	}
	if o != 0 {
		j = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 42691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104833
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+104287, b+32)
	a = m.M
	goto b
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto k
O:
	bK = m.Env.PyObject_GetAttr(m, j, an)
	a = m.M
	s = bK
	goto P
Q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	bL = m.G11
	d = Fn7827(m, bL, b+60, -2147483647, F)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		as = 0
		e = as
		f = F
		g = as
		h = ap
		goto a
	}
	at = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[263])))
	bN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[264])))
	au = m.Env.PyDict_GetItemWithError(m, d, bN)
	a = m.M
	if au != 0 {
		n = au
		goto t
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		n = bM
		goto t
	}
	e = d
	f = F
	g = 0
	h = 123
	goto a
t:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
U:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[265])))
	aw = m.Env.PyDict_GetItemWithError(m, d, bQ)
	a = m.M
	if aw != 0 {
		c = aw
		goto u
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		c = n
		goto u
	}
	X = 0
	ae = X
	af = X
	ag = X
	ah = 123
	J = n
	goto p
u:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
V:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 2
w:
	aA = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, bT, b+56, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if k == 0 {
		e = d
		f = c
		g = c
		h = 125
		goto a
	}
	bU = m.G9
	if k == bU {
		goto y
	}
	bV = m.G10
	if k == bV {
		goto y
	}
	bW = m.G5
	if k != bW {
		goto W
	}
y:
	bX = m.G9
	aE = base.B2i32(k == bX)
X:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aE != 0 {
		i = c
		goto d
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[266])))
	H = m.Env.PyNumber_InPlaceAdd(m, c, bZ)
	a = m.M
	if H != 0 {
		goto Y
	}
	e = d
	f = c
	g = c
	h = 126
	goto a
W:
	aD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto X
	}
	P = c
	Q = k
	R = 125
	goto n
d:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[268])))
	b2 = m.Env.PyDict_SetItem(m, d, b1, i)
	a = m.M
	if 0 <= b2 {
		goto Z
	}
	e = d
	f = c
	g = i
	h = 127
	goto a
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		i = H
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		i = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = H
	goto d
Z:
	aJ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[269])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[270])))
	b5 = m.Env.PyDict_SetItem(m, d, b3, b4)
	a = m.M
	if !(0 <= b5) {
		e = d
		f = c
		g = i
		h = 128
		goto a
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[264])))
	b8 = m.Env.PyDict_SetItem(m, d, b7, c)
	a = m.M
	if !(0 <= b8) {
		e = d
		f = c
		g = i
		h = 129
		goto a
	}
	aK = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[271])))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[272])))
	ca = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b9, Y, ca)
	a = m.M
	if t == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = t
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
	l = t
A:
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cf = m.G21
	if ce != cf {
		goto ab
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP + 1
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	cg = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[273])))
	if aS == 0 {
		goto J
	}
	q = aS
	v = u
	w = I
	aU = b + 56
	aV = 1
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
af:
	r = m.Env.PyObject_Vectorcall(m, w, aU, aV, q)
	a = m.M
	if v == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if r != 0 {
		goto ag
	}
	e = d
	f = c
	g = i
	h = 130
	goto a
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto E
	}
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aM, cc)
	a = m.M
	if cd != 0 {
		goto ah
	}
	e = d
	f = c
	g = i
	h = 130
	goto a
E:
	aN = Fn7832(m, Y)
	a = m.M
	if aN != 0 {
		l = aN
		goto A
	}
	e = d
	f = c
	g = i
	h = 130
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	ch = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[273])))
	if aT == Z {
		goto I
	}
	q = aT
	v = Z
	w = l
	aU = b + 60
	aV = -2147483648
	goto ae
ag:
	ci = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[261])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a4 == 0 {
		goto ai
	}
	ck = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, j, a3, r)
	a = m.M
	a5 = ck
aj:
	if 0 <= a5 {
		goto ak
	}
	P = i
	Q = r
	R = 130
	goto n
ai:
	cl = m.Env.PyObject_SetAttr(m, j, a3, r)
	a = m.M
	a5 = cl
	goto aj
ak:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	aa = i
	ab = c
	ac = d
	goto r
K:
	cp = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	ad = cp
	goto L
M:
	e = ac
	f = ab
	g = aa
	h = 131
	goto a
}
func Fn8040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, K, bq, o, L, N, ab, O, ac, P, ad, Q, ae, R, br int32
	var bs, af, p, ag, q, ah, r, ai, s, bt, S, bu, T, t, aj, ak int32
	var u, al, U, V, W, am, X, an, v, ao, Y, w, ap, k, bv, aq int32
	var ar, bw, bx, by, h, i, g, bz, bA, bB, c, as, x, at, au, y int32
	var Z, bC, bD, bE, av, aw, bF, bG, e, ax, ay, az, aA, bH, bI, z int32
	var aB, aa, aC, aD, aE, aF, aG, bJ, bK, aH, bL, bM, aI, bN, bO, bP int32
	var f, l, bQ, bR, aJ, A, aK, bS, bT, aL, bU, aM, bV, aN, bW, bX int32
	var aO, bY, aP, bZ, aQ, b0, b1, aR, b2, aS, b3, aT, b4, b5, b6, b7 int32
	var aU, b8, aV, b9, aW, ca, cb, cc, cd, aX, ce, aY, cf, aZ, cg, ch int32
	var ci, cj, a0, a1, a2, a3, a4, d, a5, j, B, a6, a7, C, a8, a9 int32
	var D, ba, bb, E, bc, bd, be, F, ck, cl, cm, G, bf, bg, H, bh int32
	var bi, I, bj, bk, J, bl, bm, bn, n int32
	var bo, cn, co int64
	_, _, _ = bv, by, cm
	bp = m.G0
	b = bp - 112
	m.G0 = b
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	K = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	cn = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21920
	bv = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	aq = k + 5130
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 2 {
		goto E
	}
	ar = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	bw = m.G12
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, k+104287, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	bn = m.G1
	Fn7816(m, bn+74884, 218, bn+1028)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21920
	ck = m.G12
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+104287, b+32)
	a = m.M
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto G
	}
	bz = m.G1
	bA = m.G6
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+43478)
	a = m.M
	d = 219
a:
	a5 = m.G1
	Fn7816(m, a5+74884, d, a5+1028)
	a = m.M
	j = 0
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		n = j
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		n = j
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		n = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = j
	goto d
m:
	T = 0
	switch l2 + -2 {
	case 0:
		U = T
		V = T
		goto t
	case 1:
		ak = T
		goto u
	case 2:
		goto H
	default:
		goto B
	}
n:
	R = 0
	br = m.G1
	bs = Fn8002(m, l3, l1+l2<<2, b+64, R, b+96, l2, L, br+80351, R)
	a = m.M
	if bs < R {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af != 0 {
		q = af
		goto I
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	q = p
I:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah != 0 {
		s = ah
		goto K
	}
	r = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	s = r
K:
	if 1 < uint32(l2) {
		h = s
		i = q
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bt == 0 {
		be = l2
		goto r
	}
	S = l2 + 1
	if S == 2 {
		h = s
		i = q
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bu == 0 {
		be = S
		goto r
	}
	h = s
	i = q
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto S
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	Y = v
S:
	if U != 0 {
		h = U
		i = Y
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	h = w
	i = Y
	goto b
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	U = ak
	V = u
	goto t
H:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	ak = t
	goto u
C:
	aq = k + 5883
	goto D
E:
	ar = 2
	goto F
G:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
X:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	at = b + 68
	au = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[277])))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[278])))
	if Z != bC {
		goto Y
	}
	av = 24
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(y+av)))
	if aw == 0 {
		goto v
	}
	bF = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, at, -2147483646, 0)
	a = m.M
	e = bF
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	az = 219
	if e == 0 {
		d = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	z = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto l
	}
	aa = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		aD = aa
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC
ac:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if z == 0 {
		d = az
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[280])))
	if bK == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bL = m.G11
	bM = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[281])))
	if aH == bL {
		goto ad
	}
	bN = m.G33
	if aH != bN {
		goto ae
	}
ad:
	bO = Fn8014(m, x, aI)
	a = m.M
	f = bO
af:
	l = 220
	if f == 0 {
		d = l
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[282])))
	aJ = Fn8015(m, f, bR)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ < 0 {
		goto ag
	}
	if 1073741823 < A {
		goto z
	}
	aK = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aJ != 0 {
		goto y
	}
	bS = m.G40
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aL = 0
	Fn7866(m, bT, aL, aL)
	a = m.M
	d = l
	goto a
v:
	bG = m.Env.PyObject_VectorcallDict(m, y, at, int32(-2147483646), int32(0))
	a = m.M
	e = bG
	goto aa
Y:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if bD&8 == 0 {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	av = bE
	goto Z
ag:
	if 1073741823 < A {
		d = l
		goto a
	}
	a4 = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = l
	goto a
y:
	bU = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[283])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if aN == 0 {
		goto ah
	}
	bW = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, i)
	a = m.M
	aO = bW
ai:
	if 0 <= aO {
		goto aj
	}
	d = 221
	goto a
ae:
	bP = m.Env.PyObject_GetItem(m, x, aI)
	a = m.M
	f = bP
	goto af
ah:
	bX = m.Env.PyObject_SetAttr(m, c, aM, i)
	a = m.M
	aO = bX
	goto ai
aj:
	bY = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[284])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aQ == 0 {
		goto ak
	}
	b0 = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, h)
	a = m.M
	aR = b0
al:
	if 0 <= aR {
		goto am
	}
	d = 222
	goto a
ak:
	b1 = m.Env.PyObject_SetAttr(m, c, aP, h)
	a = m.M
	aR = b1
	goto al
am:
	b2 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[285])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if aT == 0 {
		goto an
	}
	b4 = m.G10
	b5 = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, b4)
	a = m.M
	aU = b5
ao:
	if 0 <= aU {
		goto ap
	}
	d = 223
	goto a
an:
	b6 = m.G10
	b7 = m.Env.PyObject_SetAttr(m, c, aS, b6)
	a = m.M
	aU = b7
	goto ao
ap:
	b8 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[286])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aW == 0 {
		goto aq
	}
	ca = m.G10
	cb = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, ca)
	a = m.M
	aX = cb
ar:
	if 0 <= aX {
		goto as
	}
	d = 224
	goto a
aq:
	cc = m.G10
	cd = m.Env.PyObject_SetAttr(m, c, aV, cc)
	a = m.M
	aX = cd
	goto ar
as:
	ce = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[287])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aZ == 0 {
		goto at
	}
	cg = m.G5
	ch = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, cg)
	a = m.M
	a0 = ch
au:
	if 0 <= a0 {
		goto av
	}
	d = 225
	goto a
at:
	ci = m.G5
	cj = m.Env.PyObject_SetAttr(m, c, aY, ci)
	a = m.M
	a0 = cj
	goto au
av:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		j = a1
		goto s
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	j = a3
	goto s
}
func Fn8351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, p, bC, N, O, ah, P, ai, Q, aj, R, ak, S, al, T int32
	var am, bD, bE, an, bF, q, ao, r, ap, bG, aq, bH, ar, s, as, bI int32
	var at, bJ, au, t, av, bK, aw, bL, ax, u, bM, U, bN, d, v, ay int32
	var az, w, aA, aB, aC, x, aD, aE, aF, aG, y, aH, V, W, X, Y int32
	var Z, aI, aa, aJ, bO, z, aK, ab, bP, aL, bQ, aM, ac, bR, aN, bS int32
	var aO, ad, bT, aP, bU, aQ, h, bV, aR, aS, bW, bX, bY, e, i, j int32
	var k, l, n, f, bZ, b0, b1, aT, aU, aV, A, ae, b2, b3, b4, aW int32
	var aX, b5, b6, c, aY, aZ, a0, b7, b8, B, a1, af, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, C, bh, bi, D int32
	var bj, bk, E, bl, bm, bn, F, b9, ca, cb, G, bo, bp, H, bq, br int32
	var I, bs, bt, J, bu, bv, K, bw, bx, L, by, bz, bA, o int32
	var ag, cc, cd, ce int64
	_, _, _ = bV, bY, cb
	bB = m.G0
	b = bB - 128
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	p = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	cc = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	if l3 == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto d
	}
	if N == 0 {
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
		goto t
	case 5:
		goto u
	case 6:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	bV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aR = h + 5130
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 2 {
		goto K
	}
	aS = 6
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	bW = m.G12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, h+104287, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bA = m.G1
	Fn8105(m, bA+78503, 189, bA+1715)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21920
	b9 = m.G12
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+104287, b+32)
	a = m.M
	goto d
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto M
	}
	bZ = m.G1
	b0 = m.G6
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+43478)
	a = m.M
w:
	ba = m.G1
	Fn8105(m, ba+78503, 197, ba+1715)
	a = m.M
	g = 0
x:
	if n == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto y
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		o = g
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		o = g
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = g
	goto c
o:
	d = 0
	switch l2 + -2 {
	case 0:
		V = d
		W = d
		X = d
		Y = d
		goto z
	case 1:
		aE = d
		aF = d
		aG = d
		goto A
	case 2:
		aB = d
		aC = d
		goto B
	case 3:
		az = d
		goto C
	case 4:
		goto N
	default:
		goto H
	}
p:
	bD = m.G1
	bE = Fn8316(m, l3, l1+l2<<2, b+64, b+96, l2, N, bD+80351)
	a = m.M
	if bE < 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an != 0 {
		r = an
		goto O
	}
	bF = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[292])))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	r = q
O:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap != 0 {
		s = ap
		goto Q
	}
	bG = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aq {
		goto R
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aq + 1
R:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	s = ar
Q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as != 0 {
		t = as
		goto S
	}
	bI = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < at {
		goto T
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = at + 1
T:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	t = au
S:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av != 0 {
		u = av
		goto U
	}
	bK = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aw {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw + 1
V:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	u = ax
U:
	if 1 < uint32(l2) {
		e = r
		i = s
		j = t
		k = u
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bM == 0 {
		bn = l2
		goto v
	}
	U = l2 + 1
	if U == 2 {
		e = r
		i = s
		j = t
		k = u
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bN == 0 {
		bn = U
		goto v
	}
	e = r
	i = s
	j = t
	k = u
	goto a
q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto p
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto t
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	goto u
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if V != 0 {
		ab = V
		goto ae
	}
	bO = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[292])))
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	ab = z
ae:
	if W != 0 {
		ac = W
		goto ag
	}
	bP = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aL {
		goto ah
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aL + 1
ah:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ac = aM
ag:
	if X != 0 {
		ad = X
		goto ai
	}
	bR = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aN {
		goto aj
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aN + 1
aj:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	ad = aO
ai:
	if Y != 0 {
		e = ab
		i = ac
		j = ad
		k = Y
		goto a
	}
	bT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aP {
		goto ak
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aP + 1
ak:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	e = ab
	i = ac
	j = ad
	k = aQ
	goto a
A:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	V = y
	W = aE
	X = aG
	Y = aF
	goto z
B:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aE = x
	aF = aB
	aG = aC
	goto A
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aA + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aB = az
	aC = w
	goto B
N:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	az = v
	goto C
I:
	aR = h + 5883
	goto J
K:
	aS = 2
	goto L
M:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = b + 68
	aV = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[293])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[294])))
	if ae != b2 {
		goto aq
	}
	aW = 24
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(A+aW)))
	if aX == 0 {
		goto D
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aU, -2147483646, 0)
	a = m.M
	c = b5
as:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if c == 0 {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483642), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto n
	}
	af = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		a3 = af
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2
au:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if B == 0 {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		g = a7
		goto x
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	g = a9
	goto x
D:
	b6 = m.Env.PyObject_VectorcallDict(m, A, aU, int32(-2147483646), int32(0))
	a = m.M
	c = b6
	goto as
aq:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+85)))
	if b3&8 == 0 {
		goto D
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	aW = b4
	goto ar
}
func Fn8701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, H, o, i, p, I, q, j, r, s, t, J, K, L, N, d int32
	var k, u, v, O, w, x, y, e, l, z, A, g, P, B, C, Q int32
	var R, S, h, T, U, D, E, V, f, n, F, G, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if -1 < l1 {
		i = l1
		goto g
	}
	i = o + l1
g:
	if uint32(o) <= uint32(i) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = I + i<<2
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l2
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s {
		b = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	if t != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	return 0
a:
	return b
b:
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto i
	}
	return -1
f:
	J = m.G11
	if c != J {
		goto j
	}
	K = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(K)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if d != 0 {
		goto k
	}
	return -1
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+84))
	w = O & 96
	if w == 32 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		goto c
	}
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
k:
	k = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		b = k
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return k
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if g == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if P == 0 {
		goto e
	}
	if -1 < l1 {
		h = l1
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == 0 {
		h = l1
		goto d
	}
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if C < 0 {
		goto m
	}
	h = C + l1
d:
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, l2)
	a = m.M
	return U
l:
	l = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, l2)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		b = l
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return l
e:
	if w != 32 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E == 0 {
		goto b
	}
	V = Fn8705(m, l0, E, l1, l2)
	a = m.M
	return V
m:
	Q = m.G30
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_ExceptionMatches(m, R)
	a = m.M
	if S == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = l1
	goto d
i:
	n = m.Env.PyObject_SetItem(m, l0, f, l2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		b = n
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = n
	goto a
}
func Fn8781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, bt, N, O, ac, P, bu, bv, o, F, bw, bx, by, G int32
	var ad, Q, ae, H, af, bz, ag, ah, v, bA, I, bB, bC, bD, ai, aj int32
	var bE, ak, al, am, an, ao, ap, c, aq, bF, R, bG, w, ar, as, bH int32
	var bI, bJ, at, h, bK, au, bL, av, bM, bN, j, J, aw, bO, bP, S int32
	var T, ax, ay, az, aA, x, q, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var bQ, U, bR, y, aK, aL, bS, bT, bU, aM, V, aN, i, bV, aO, bW int32
	var aP, bX, bY, k, K, aQ, bZ, b0, W, X, aR, aS, aT, aU, z, r int32
	var aV, aW, b1, aX, g, aY, aZ, a0, a1, s, f, a2, b2, b3, b4, a3 int32
	var b5, b6, b7, A, a4, b8, b9, ca, cb, t, B, cc, cd, Y, Z, a5 int32
	var a6, a7, a8, a9, C, u, ba, bb, l, bc, bd, be, bf, bg, bh, D int32
	var bi, bj, bk, bl, aa, bm, d, e, bn, n, p, bo, bp, L, bq, br int32
	var E int32
	var ce int64
	_, _, _ = by, bA, bD
	ab = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bt = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	if l3 == ab {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 4272
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 104833
	bB = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+104287, b)
	a = m.M
b:
	ap = m.G1
	Fn8478(m, ap+4254, 574, ap+2303)
	a = m.M
	E = 0
d:
	m.G0 = b + 64
	return E
c:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		E = n
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		E = n
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		E = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = n
	goto d
a:
	bn = m.G1
	Fn8478(m, bn+4254, d, bn+2303)
	a = m.M
	n = 0
	p = e
	goto c
o:
	aq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[299])))
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[300])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bF, R, bG)
	a = m.M
	if w == 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		h = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
	h = w
p:
	bK = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[301])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if av == 0 {
		goto G
	}
	bM = m.T0[av].(func(*base.Module, int32, int32) int32)(m, h, au)
	a = m.M
	j = bM
H:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto I
	}
	if 1073741823 < J {
		goto q
	}
	aw = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bP = m.G21
	if bO == bP {
		goto J
	}
	x = j
	q = 0
	aB = b + 60
	aC = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aD = 0
	aE = Fn8476(m, x, aB, aC, aD)
	a = m.M
	if q == aD {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aE != 0 {
		goto L
	}
	d = 577
	e = c
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+152))
	ak = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto o
	}
	al = 574
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		d = al
		e = am
		goto a
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	d = al
	e = ao
	goto a
M:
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
g:
	ae = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[297])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[298])))
	if af < 1 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bz != 12 {
		goto s
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[298]))) = ah
	v = *(*int32)(unsafe.Add(a, uint32(ag+945652+ah<<2)+2972))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	bA = m.Env.PyObject_Init(m, v, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
	goto o
l:
	if l2 != 1 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	Q = G
	goto g
m:
	P = 0
	bu = m.G1
	bv = Fn8676(m, l3, l1+l2<<2, b+56, P, b+52, l2, N, bu+4272, P)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < P {
		goto M
	}
	if l2 != 0 {
		Q = o
		goto g
	}
	if o != 0 {
		Q = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 4272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 104833
	bw = m.G12
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+104287, b+32)
	a = m.M
	goto b
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto m
F:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto t
	}
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, as, bI)
	a = m.M
	if bJ != 0 {
		goto P
	}
	d = 577
	e = c
	goto a
t:
	at = Fn8485(m, R)
	a = m.M
	if at != 0 {
		h = at
		goto p
	}
	d = 577
	e = c
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bN = m.Env.PyObject_GetAttr(m, h, au)
	a = m.M
	j = bN
	goto H
h:
	bV = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[303])))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aP == 0 {
		goto Q
	}
	bX = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, i, aO)
	a = m.M
	k = bX
R:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto S
	}
	if 1073741823 < K {
		goto u
	}
	aQ = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = m.G21
	if bZ == b0 {
		goto T
	}
	z = k
	r = 0
	aV = b + 60
	aW = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	aX = 0
	g = Fn8476(m, z, aV, aW, aX)
	a = m.M
	if r == aX {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	s = 579
	if g == 0 {
		d = s
		e = c
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto e
	}
	a2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[304])))
	b3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[305])))
	b4 = m.Env.PyDict_SetItem(m, f, b2, b3)
	a = m.M
	if b4 < 0 {
		goto e
	}
	a3 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[306])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[307])))
	b7 = m.Env.PyDict_SetItem(m, f, b5, b6)
	a = m.M
	if b7 < 0 {
		goto e
	}
	A = m.G1
	a4 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[308])))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[309])))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[299])))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[310])))
	t = Fn8472(m, A+813856, a4, b8, c, b9, ca, cb)
	a = m.M
	if t == a4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = f
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	if B == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G21
	if cc == cd {
		goto V
	}
	a9 = b + 60
	C = g
	u = 0
	ba = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	bb = 0
	l = Fn8476(m, C, a9, ba, bb)
	a = m.M
	if u == bb {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if l == 0 {
		d = s
		e = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= D {
		n = l
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	if D == 1073741823 {
		n = l
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		n = l
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = l
	p = c
	goto c
I:
	V = 577
	if 1073741823 < J {
		d = V
		e = c
		goto a
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		d = V
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = V
	e = c
	goto a
J:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	x = S
	q = T
	aB = b + 56
	aC = 2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	aJ = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[299])))
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[302])))
	bR = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, U, bR)
	a = m.M
	if y == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
	goto h
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto z
	}
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aL, bT)
	a = m.M
	if bU != 0 {
		goto aa
	}
	d = 579
	e = c
	goto a
z:
	aM = Fn8485(m, U)
	a = m.M
	if aM != 0 {
		i = aM
		goto h
	}
	d = 579
	e = c
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Q:
	bY = m.Env.PyObject_GetAttr(m, i, aO)
	a = m.M
	k = bY
	goto R
S:
	aa = 579
	if 1073741823 < K {
		d = aa
		e = c
		goto a
	}
	bm = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		d = aa
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = aa
	e = c
	goto a
T:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aR + 1
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aS + 1
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	z = W
	r = X
	aV = b + 56
	aW = 2
	goto U
e:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if f == 0 {
		d = s
		e = c
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		d = s
		e = c
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		d = s
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = s
	e = c
	goto a
V:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5 + 1
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a9 = b + 56
	C = Y
	u = Z
	ba = 2
	goto W
}
func Fn10271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, Y, bm, z, Z, N, aa, O, ab, P, bn, bo, Q, ac, R int32
	var ad, A, bp, bq, br, S, bs, bt, ae, T, U, af, bu, ag, ah, V int32
	var k, l, bv, bw, bx, by, ai, aj, B, bz, C, ak, bA, al, am, p int32
	var bB, bC, an, ao, ap, aq, ar, c, as, bD, D, bE, at, bF, au, bG int32
	var bH, f, n, av, q, bI, bJ, bK, bL, r, bM, bN, g, aw, ax, ay int32
	var az, aA, aB, bO, bP, bQ, bR, aC, aD, W, aE, aF, aG, aH, aI, aJ int32
	var h, aK, aL, bS, bT, E, aM, aN, aO, aP, F, bU, bV, s, aQ, aR int32
	var bW, aS, bX, aT, bY, bZ, i, b0, b1, aU, aV, aW, G, b2, b3, t int32
	var aX, aY, b4, b5, b6, aZ, X, b7, a0, b8, b9, j, ca, cb, a1, a2 int32
	var a3, cc, cd, a4, a5, a6, u, v, a7, a8, d, e, a9, o, w, ba int32
	var bb, H, bc, bd, I, be, bf, x, J, ce, cf, cg, K, bg, bh, L int32
	var bi, bj, bk, y int32
	var ch int64
	_, _, _ = br, bB, cg
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Y = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	ch = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto j
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto k
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 9375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21920
	bp = m.G12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, A+104287, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	bk = m.G1
	Fn10080(m, bk+9357, 769, bk+2360)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 9375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21920
	ce = m.G12
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, J+104287, b+32)
	a = m.M
	goto c
C:
	x = k + 2
	goto b
D:
	x = k + 3
	goto b
f:
	aj = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[313])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[314])))
	if ak < 1 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bA != 12 {
		goto l
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[314]))) = am
	p = *(*int32)(unsafe.Add(a, uint32(al+960436+am<<2)+3152))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bB = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		D = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = bD
F:
	bE = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[315])))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if au == 0 {
		goto G
	}
	bG = m.T0[au].(func(*base.Module, int32, int32) int32)(m, D, at)
	a = m.M
	f = bG
H:
	n = 770
	if f == 0 {
		d = c
		e = n
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
I:
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[316])))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[317])))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[318])))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[319])))
	r = Fn10086(m, q+837444, bI, c, bJ, bK, bL)
	a = m.M
	if r == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483645), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		d = c
		e = n
		goto a
	}
	bO = m.G9
	if g == bO {
		goto p
	}
	bP = m.G10
	if g == bP {
		goto p
	}
	bQ = m.G5
	if g != bQ {
		goto K
	}
p:
	bR = m.G9
	aH = base.B2i32(g == bR)
L:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 0 {
		goto M
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 1
N:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	E = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if E != 0 {
		goto O
	}
	d = c
	e = 772
a:
	a9 = m.G1
	Fn10080(m, a9+9357, e, a9+2360)
	a = m.M
	o = 0
	w = d
s:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		y = o
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		y = o
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		y = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = o
	goto e
u:
	ae = (2 - l2) & 3
	if ae == 0 {
		V = l2
		goto P
	}
	T = l2
	U = b + 56 + l2<<2
	af = ae
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if bu == 0 {
		x = T
		goto b
	}
	ag = T + 1
	ah = af + -1
	if ah != 0 {
		T = ag
		U = U + 4
		af = ah
		goto Q
	}
	V = ag
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = V
	l = b + 56 + V<<2
R:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if bv == 0 {
		x = k
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bw != 0 {
		goto S
	}
	x = k + 1
	goto b
z:
	S = 0
	bs = m.G1
	bt = Fn10172(m, l3, Z, b+64, S, b+56, l2, z, bs+9375, S)
	a = m.M
	if bt < S {
		goto c
	}
	goto u
j:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto f
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bn = m.G1
	bo = Fn10172(m, l3, Z, b+64, P, b+56, l2, z, bn+9375, P)
	a = m.M
	if bo < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto k
S:
	bx = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bx == 0 {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if by == 0 {
		goto D
	}
	ai = k + 4
	if ai != 2 {
		k = ai
		l = l + 16
		goto R
	}
	goto f
l:
	bC = *(*int32)(unsafe.Add(a, uint32(B)+152))
	an = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if an != 0 {
		c = an
		goto E
	}
	ao = 769
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		d = ap
		e = ao
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	d = ar
	e = ao
	goto a
G:
	bH = m.Env.PyObject_GetAttr(m, D, at)
	a = m.M
	f = bH
	goto H
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		d = c
		e = v
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		d = c
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = c
	e = v
	goto a
J:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		d = c
		e = n
		goto a
	}
	W = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		aF = W
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		d = c
		e = n
		goto a
	}
	aF = aE
X:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		d = c
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = n
	goto a
K:
	aC = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aC {
		aH = aC
		goto L
	}
	u = g
	v = 770
	goto i
M:
	bW = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[322])))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aT == 0 {
		goto Y
	}
	bY = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, h, aS)
	a = m.M
	i = bY
Z:
	if i != 0 {
		goto aa
	}
	d = c
	e = 774
	goto a
O:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	F = 773
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[323])))
	s = Fn10084(m, bV)
	a = m.M
	if s == 0 {
		d = c
		e = F
		goto a
	}
	Fn10206(m, s, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		d = c
		e = F
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		d = c
		e = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = c
	e = F
	goto a
Y:
	bZ = m.Env.PyObject_GetAttr(m, h, aS)
	a = m.M
	i = bZ
	goto Z
aa:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[324])))
	aU = Fn10244(m, i, b1)
	a = m.M
	if !(0 <= aU) {
		u = i
		v = 774
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if aU == 0 {
		goto ab
	}
	G = 775
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[323])))
	t = Fn10084(m, b3)
	a = m.M
	if t == 0 {
		d = c
		e = G
		goto a
	}
	Fn10206(m, t, 0)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		d = c
		e = G
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		d = c
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = c
	e = G
	goto a
ab:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[325])))
	if b5 == 0 {
		goto x
	}
	b6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[322])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if a0 == 0 {
		goto ac
	}
	b8 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, X, aZ)
	a = m.M
	j = b8
ad:
	if j != 0 {
		goto ae
	}
	d = c
	e = 776
	goto a
x:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		o = a4
		w = c
		goto s
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	o = a6
	w = c
	goto s
ac:
	b9 = m.Env.PyObject_GetAttr(m, X, aZ)
	a = m.M
	j = b9
	goto ad
ae:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[326])))
	a1 = Fn10217(m, j, cb, 1)
	a = m.M
	if !(0 <= a1) {
		u = j
		v = 776
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if a1 != 0 {
		goto x
	}
	cc = m.G40
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Fn10206(m, cd, 0)
	a = m.M
	d = c
	e = 776
	goto a
}
func Fn10306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bx, b, by, H, I, Z, J, bz, bA, k, y, bB, bC, bD, z int32
	var aa, h, ab, bE, K, bF, s, ac, bG, A, bH, bI, bJ, ad, ae, af int32
	var ag, bK, bL, bM, L, bN, N, t, ah, bO, bP, bQ, ai, bR, aj, bS int32
	var bT, c, ak, bU, bV, bW, bX, al, am, an, ao, ap, aq, ar, l, bY int32
	var O, n, bZ, as, P, at, Q, au, b0, o, e, d, av, b1, R, b2 int32
	var u, aw, ax, b3, b4, b5, ay, f, b6, az, b7, aA, b8, b9, q, ca int32
	var cb, S, T, aB, aC, aD, aE, v, r, aF, aG, B, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, w, cc, p, i int32
	var cd, aX, ce, cf, cg, ch, ci, U, aY, V, aZ, cj, a0, W, a1, ck int32
	var cl, X, cm, C, a2, D, a3, a4, a5, E, a6, a7, a8, a9, ba, bb int32
	var bc, F, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, g int32
	var bq, br, bs, bt, j, G, bu, bv, bw, x int32
	var cn int64
	_, _ = bD, bJ
	Y = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	by = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == Y {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 58520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 104833
	bH = m.G12
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, A+104287, b)
	a = m.M
c:
	bw = m.G1
	Fn10080(m, bw+58503, 1194, bw+2360)
	a = m.M
	x = 0
f:
	m.G0 = b + 64
	return x
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		x = j
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		x = j
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		x = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = j
	goto f
b:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		j = br
		goto e
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	j = bt
	goto e
v:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
a:
	bq = m.G1
	Fn10080(m, bq+58503, g, bq+2360)
	a = m.M
	j = 0
	goto e
w:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	g = bp
	goto a
L:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		g = ak
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1195
	if bm != 0 {
		g = bn
		goto a
	}
	bo = c
	bp = bn
	goto w
M:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(l)+92))
	O = bY
N:
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	if n == 0 {
		goto O
	}
	bZ = m.G5
	if n != bZ {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if as != 0 {
		O = as
		goto N
	}
	P = 0
	o = P
	e = P
	d = P
Q:
	av = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[318])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[328])))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b1, R, b2)
	a = m.M
	if u == 0 {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		f = u
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
	f = u
x:
	b6 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[329])))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aA == 0 {
		goto S
	}
	b8 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, h, az)
	a = m.M
	q = b8
T:
	if q == 0 {
		goto U
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = m.G21
	if ca == cb {
		goto V
	}
	v = f
	r = 0
	aF = b + 60
	aG = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	B = Fn10092(m, v, aF, aG)
	a = m.M
	if r == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if B == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if d == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if e == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto b
	}
	goto v
g:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		j = ap
		goto e
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	j = ar
	goto e
m:
	bQ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[329])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aj == 0 {
		goto X
	}
	bS = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, h, ai)
	a = m.M
	c = bS
Y:
	ak = 1195
	if c == 0 {
		g = ak
		goto a
	}
	bU = m.G9
	if c == bU {
		goto B
	}
	bV = m.G10
	if c == bV {
		goto B
	}
	bW = m.G5
	if c != bW {
		goto Z
	}
B:
	bX = m.G9
	am = base.B2i32(c == bX)
aa:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto C
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if am != 0 {
		goto M
	}
	goto g
D:
	if 1073741823 < N {
		goto E
	}
	ah = N + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bO = m.G5
	if t != bO {
		goto m
	}
	goto g
ab:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto F
	}
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ag, bL)
	a = m.M
	if bM != 0 {
		goto ac
	}
	g = 1195
	goto a
ad:
	af = ac + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	N = af
	t = s
	goto D
ae:
	if k == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
n:
	ab = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[318])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[328])))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bE, K, bF)
	a = m.M
	if s == 0 {
		goto ab
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac < 1073741824 {
		goto ad
	}
	bG = m.G5
	if s != bG {
		goto m
	}
	goto g
t:
	if l2 != 1 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	h = z
	goto n
u:
	J = 0
	bz = m.G1
	bA = Fn10172(m, l3, l1+l2<<2, b+56, J, b+52, l2, H, bz+58520, J)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < J {
		goto ae
	}
	if l2 != 0 {
		h = k
		goto n
	}
	if k != 0 {
		h = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 58520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104833
	bB = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+104287, b+32)
	a = m.M
	goto c
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto u
F:
	L = Fn10099(m, K)
	a = m.M
	if L != 0 {
		goto ah
	}
	g = 1195
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bN
	t = L
	goto D
E:
	bP = m.G5
	if t == bP {
		goto g
	}
	goto m
X:
	bT = m.Env.PyObject_GetAttr(m, h, ai)
	a = m.M
	c = bT
	goto Y
Z:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto L
	}
	am = al
	goto aa
P:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
aj:
	b0 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	e = b0
	d = Q
	goto Q
d:
	w = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cc = m.G55
	if w == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int32)(unsafe.Add(a, uint32(cc)))
	if p != i {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	D = w
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = o
	if E == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb == 0 {
		goto v
	}
	goto b
R:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto am
	}
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, ax, b4)
	a = m.M
	if b5 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	ay = Fn10099(m, R)
	a = m.M
	if ay == 0 {
		goto d
	}
	f = ay
	goto x
S:
	b9 = m.Env.PyObject_GetAttr(m, h, az)
	a = m.M
	q = b9
	goto T
U:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
V:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
an:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto G
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	v = S
	r = T
	aF = b + 56
	aG = 2
	goto W
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = o
	if F == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if d == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bh = 1198
	if e == 0 {
		g = bh
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		g = bh
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	bk = 1198
	if bj == 0 {
		bo = e
		bp = bk
		goto w
	}
	g = bk
	goto a
ak:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cd)+84))
	if aX&67108864 == 0 {
		goto ap
	}
	ce = Fn10097(m, p, i)
	a = m.M
	X = ce
H:
	if X == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)+88))
	C = cm
I:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = a2
	if C == a2 {
		goto o
	}
	D = C
	goto al
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if -1 < cg {
		goto i
	}
	if -1 < aX {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if ch&1073741824 == 0 {
		goto i
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ci&64 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if U == 0 {
		goto aq
	}
	aY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aY < 1 {
		goto h
	}
	V = U + 16
	aZ = aY
ar:
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if cj == i {
		C = w
		goto I
	}
	a0 = aZ + -1
	if a0 == 0 {
		goto h
	}
	V = V + 4
	aZ = a0
	goto ar
i:
	cl = m.Env.PyErr_GivenExceptionMatches(m, p, i)
	a = m.M
	X = cl
	goto H
aq:
	W = p
as:
	if W == 0 {
		goto at
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if a1 != i {
		W = a1
		goto as
	}
	C = w
	goto I
at:
	ck = m.G18
	X = base.B2i32(i == ck)
	goto H
}
func Fn11159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, V, br, y, W, K, X, L, Y, bs, bt, N, Z, O, aa int32
	var z, bu, bv, bw, bx, by, ab, P, Q, ac, bz, ad, ae, R, o, p int32
	var bA, bB, bC, bD, af, bE, i, e, ag, ah, ai, bF, bG, aj, bH, bI int32
	var bJ, q, ak, bK, bL, A, al, am, an, ao, ap, aq, bM, f, ar, S int32
	var B, bN, bO, as, at, bP, C, bQ, c, au, av, bR, bS, bT, aw, d int32
	var ax, bU, bV, ay, bW, bX, bY, r, az, bZ, b0, T, U, aA, aB, aC int32
	var aD, u, aE, s, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, b1 int32
	var b2, b3, aQ, g, b4, aR, b5, aS, b6, b7, v, aT, aU, j, aV, b8 int32
	var b9, D, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, E, k int32
	var l, n, a8, a9, ba, bb, bc, bd, be, bf, h, bg, t, F, bh, bi int32
	var G, bj, bk, w, H, ca, cb, cc, I, bl, bm, J, bn, bo, bp, x int32
	var cd int64
	_, _ = bw, cc
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	cd = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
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
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto o
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 94421
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21920
	bu = m.G12
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, z+104287, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bp = m.G1
	Fn11017(m, bp+94411, 284, bp+2551)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 94421
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21920
	ca = m.G12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, H+104287, b+32)
	a = m.M
	goto c
I:
	w = o + 2
	goto b
J:
	w = o + 3
	goto b
f:
	bE = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[332])))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bF = m.G11
	bG = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[333])))
	if ai == bF {
		goto L
	}
	bH = m.G33
	if ai != bH {
		goto M
	}
L:
	bI = Fn11160(m, i, aj)
	a = m.M
	q = bI
N:
	if q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	ak = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	A = m.Env.PyObject_VectorcallMethod(m, bL, b+64, int32(-2147483644), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if A != 0 {
		goto P
	}
	h = 285
a:
	bg = m.G1
	Fn11017(m, bg+94411, h, bg+2551)
	a = m.M
	t = 0
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = t
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		x = t
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		x = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = t
	goto e
s:
	ab = (2 - l2) & 3
	if ab == 0 {
		R = l2
		goto Q
	}
	P = l2
	Q = b + 56 + l2<<2
	ac = ab
R:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bz == 0 {
		w = P
		goto b
	}
	ad = P + 1
	ae = ac + -1
	if ae != 0 {
		P = ad
		Q = Q + 4
		ac = ae
		goto R
	}
	R = ad
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = R
	p = b + 56 + R<<2
S:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if bA == 0 {
		w = o
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bB != 0 {
		goto T
	}
	w = o + 1
	goto b
F:
	bx = m.G1
	by = Fn11118(m, l3, W, b+64, b+56, l2, y, bx+94421)
	a = m.M
	if by < 0 {
		goto c
	}
	goto s
n:
	if l2 != 2 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bs = m.G1
	bt = Fn11118(m, l3, W, b+64, b+56, l2, y, bs+94421)
	a = m.M
	if bt < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
G:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto o
T:
	bC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bC == 0 {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bD == 0 {
		goto J
	}
	af = o + 4
	if af != 2 {
		o = af
		p = p + 16
		goto S
	}
	goto f
M:
	bJ = m.Env.PyObject_GetItem(m, i, aj)
	a = m.M
	q = bJ
	goto N
t:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bf
	goto a
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if l == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		h = n
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		h = n
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		h = n
		goto a
	}
	be = k
	bf = n
	goto t
h:
	k = S
	l = 0
	n = E
	goto g
v:
	E = 288
	goto h
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 <= 1073741823 {
		goto Y
	}
	h = 285
	goto a
P:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	bM = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[332])))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Z:
	S = 0
	B = 289
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[335])))
	as = m.Env.PySequence_Contains(m, i, bO)
	a = m.M
	if as < S {
		E = B
		goto h
	}
	at = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[336])))
	C = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[337])))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, bP, C, bQ)
	a = m.M
	if as != 1 {
		goto aa
	}
	if c == 0 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	d = c
x:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = m.G11
	bV = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[335])))
	if ax == bU {
		goto ac
	}
	bW = m.G33
	if ax != bW {
		goto ad
	}
ac:
	bX = Fn11160(m, i, ay)
	a = m.M
	r = bX
ae:
	az = 288
	if r != 0 {
		goto af
	}
	k = d
	l = 0
	n = az
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	aV = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	D = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483644), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if D != 0 {
		goto ag
	}
	h = 287
	goto a
aa:
	if c == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		g = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
	g = c
A:
	b4 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[338])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aS == 0 {
		goto ai
	}
	b6 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	v = b6
aj:
	if v != 0 {
		goto ak
	}
	k = S
	l = g
	n = B
	goto g
ab:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto al
	}
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, av, bS)
	a = m.M
	if bT == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aw = Fn11023(m, C)
	a = m.M
	if aw == 0 {
		goto v
	}
	d = aw
	goto x
ad:
	bY = m.Env.PyObject_GetItem(m, i, ay)
	a = m.M
	r = bY
	goto ae
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = m.G21
	if bZ == b0 {
		goto am
	}
	u = d
	aE = b + 68
	s = 0
	aF = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aG = Fn11007(m, u, aE, aF)
	a = m.M
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if aG != 0 {
		j = aG
		goto i
	}
	aN = 0
	k = aN
	l = aN
	n = az
	goto g
am:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
ap:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	u = T
	aE = b + 64
	s = U
	aF = 2
	goto an
ah:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto aq
	}
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aP, b2)
	a = m.M
	if b3 == 0 {
		E = B
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aQ = Fn11023(m, C)
	a = m.M
	if aQ == 0 {
		E = B
		goto h
	}
	g = aQ
	goto A
ai:
	b7 = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	v = b7
	goto aj
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		j = v
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		j = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = v
	goto i
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		t = a2
		goto r
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	t = a4
	goto r
Y:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	a7 = 285
	if a6 != 0 {
		h = a7
		goto a
	}
	be = e
	bf = a7
	goto t
}
func Fn11208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bd, d, be, L, N, af, bf, bg, r, A, bh, bi, bj, B, ag int32
	var l, bk, ah, bl, ai, bm, C, bn, bo, bp, aj, ak, bq, c, s, al int32
	var am, br, O, bs, u, an, ao, bt, bu, bv, ap, b, v, bw, aq, bx int32
	var by, P, ar, bz, as, i, bA, bB, bC, bD, bE, D, at, au, bF, av int32
	var bG, E, Q, aw, ax, ay, az, aA, w, aB, R, S, T, bH, bI, aC int32
	var aD, bJ, U, aE, bK, aF, j, bL, bM, bN, bO, bP, F, aG, aH, bQ int32
	var bR, bS, bT, bU, aI, bV, V, bW, bX, bY, W, aJ, bZ, b0, b1, b2 int32
	var aK, b3, b4, b5, b6, k, b7, b8, b9, ca, cb, G, aL, aM, X, Y int32
	var n, cc, cd, e, aN, aO, aP, aQ, ce, aR, cf, aS, cg, ch, t, H int32
	var ci, cj, f, aT, aU, ck, cl, aV, aW, aX, aY, aZ, cm, cn, co, cp int32
	var Z, cq, aa, I, a0, g, cr, cs, a1, a2, a3, ct, J, ab, a4, a5 int32
	var a6, a7, a8, ac, ad, o, p, q, a9, h, K, ba, bb, bc, x int32
	var cu int64
	var cv, cw, y, z float64
	_, _ = bj, bp
	ae = 0
	bd = m.G0
	d = bd - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ae
	be = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cu
	if l3 == ae {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 40580
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C + 104833
	bn = m.G12
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, C+104287, d)
	a = m.M
e:
	bc = m.G1
	Fn11017(m, bc+40545, 417, bc+2551)
	a = m.M
	x = 0
h:
	m.G0 = d + 80
	return x
o:
	s = 420
	al = 0
	if c == al {
		a8 = s
		goto p
	}
	am = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[336])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[340])))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, br, O, bs)
	a = m.M
	if u == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		b = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	b = u
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G29
	if v != bw {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = m.G29
	if aq != bx {
		goto F
	}
	cv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ne(cv, cw) != 0 {
		goto b
	}
	e = 1
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if e == 0 {
		goto G
	}
	ce = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[333])))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aS == 0 {
		goto H
	}
	cg = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l, aR)
	a = m.M
	t = cg
I:
	H = 421
	if t == 0 {
		a8 = H
		goto p
	}
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[341])))
	f = m.Env.PyNumber_Rshift(m, t, cj)
	a = m.M
	if f == 0 {
		ac = t
		ad = H
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = m.G28
	if ck != cl {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aV&1 == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW <= 1073741823 {
		goto L
	}
	g = f
j:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = m.G28
	if cr != cs {
		goto M
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 <= 1073741823 {
		goto N
	}
	h = g
f:
	K = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if K == 0 {
		x = h
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		x = h
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		x = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = h
	goto h
O:
	bq = m.Env.PyObject_GetAttr(m, l, ah)
	a = m.M
	c = bq
	goto o
P:
	if r == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto e
k:
	bk = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[342])))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ai == 0 {
		goto O
	}
	bm = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l, ah)
	a = m.M
	c = bm
	goto o
m:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = B
	l = B
	goto k
n:
	bf = m.G1
	bg = Fn11118(m, l3, l1+l2<<2, d+64, d+76, l2, L, bf+40580)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bg < 0 {
		goto P
	}
	if l2 != 0 {
		l = r
		goto k
	}
	if r != 0 {
		l = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A + 40580
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = A + 104833
	bh = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+104287, d+32)
	a = m.M
	goto e
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = N
	goto n
c:
	Fn10992(m, o)
	a = m.M
	Fn10992(m, p)
	a = m.M
	a9 = m.G1
	Fn11017(m, a9+40545, q, a9+2551)
	a = m.M
	h = al
	goto f
i:
	o = 0
	p = ac
	q = ad
	goto c
p:
	ac = 0
	ad = a8
	goto i
D:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ao, bu)
	a = m.M
	if bv != 0 {
		goto S
	}
	o = c
	p = 0
	q = s
	goto c
u:
	ap = Fn11023(m, O)
	a = m.M
	if ap != 0 {
		b = ap
		goto q
	}
	o = c
	p = 0
	q = s
	goto c
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
T:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = base.B2i32(cc-cd == 0)
	goto a
d:
	if n < 0 {
		o = c
		p = b
		q = s
		goto c
	}
	e = n
	goto a
l:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	n = X
	goto d
g:
	k = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if k == 0 {
		o = c
		p = b
		q = s
		goto c
	}
	b7 = m.G9
	if k == b7 {
		goto v
	}
	b8 = m.G10
	if k == b8 {
		goto v
	}
	b9 = m.G5
	if k != b9 {
		goto U
	}
v:
	ca = m.G9
	G = base.B2i32(k == ca)
V:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		n = G
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		n = G
		goto d
	}
	X = G
	Y = k
	goto l
W:
	b2 = m.G36
	if v != b2 {
		goto g
	}
	if c != b {
		goto X
	}
	e = 1
	goto a
Y:
	b0 = m.G36
	if aI != b0 {
		goto g
	}
	b1 = Fn11209(m, c, b)
	a = m.M
	e = b1
	goto a
b:
	e = 0
	goto a
E:
	bF = m.G28
	if v != bF {
		goto Z
	}
	if c == b {
		e = 1
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = m.G28
	if av != bG {
		goto aa
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != Q {
		goto ab
	}
	w = int32(uint32(E) >> 3)
ac:
	if w == 0 {
		e = 1
		goto a
	}
	if w == 1 {
		goto T
	}
	aB = w<<2 + 8
	R = c + aB
	S = w
	T = b + aB
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	aC = bH - bI
	if uint32(S) < 2 {
		goto ae
	}
	aD = -4
	if aC == 0 {
		R = R + aD
		S = S + -1
		T = T + aD
		goto ad
	}
ae:
	e = base.B2i32(aC == 0)
	goto a
F:
	by = m.G28
	if aq != by {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(P) {
		goto af
	}
	ar = 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ne(y, base.F64_convert_i32_s(bz*(ar-P&3))) != 0 {
		goto b
	}
	e = ar
	goto a
af:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(y)<<1) {
		goto b
	}
	as = P & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(as) {
		goto b
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		goto b
	}
ah:
	i = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if i == 0 {
		o = c
		p = b
		q = s
		goto c
	}
	bA = m.G9
	if i == bA {
		goto w
	}
	bB = m.G10
	if i == bB {
		goto w
	}
	bC = m.G5
	if i != bC {
		goto ai
	}
w:
	bD = m.G9
	D = base.B2i32(i == bD)
aj:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		n = D
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au == 0 {
		X = D
		Y = i
		goto l
	}
	n = D
	goto d
ag:
	if as == 0 {
		goto b
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ah
ai:
	bE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	D = bE
	goto aj
Z:
	bQ = m.G27
	if v != bQ {
		goto ak
	}
	if c != b {
		goto al
	}
	e = 1
	goto a
aa:
	bJ = m.G29
	if av != bJ {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(U) {
		goto am
	}
	aE = 1
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(z, base.F64_convert_i32_s(bK*(aE-U&3))) != 0 {
		goto b
	}
	e = aE
	goto a
ab:
	aw = 3
	ax = E & aw
	if ax != Q&aw {
		e = 0
		goto a
	}
	ay = 0
	az = 3
	aA = int32(uint32(E) >> (uint(az) % 32))
	if base.B2i32(aA-int32(uint32(Q)>>(uint(az)%32)) != ay)&base.B2i32(ax != 1) != 0 {
		e = ay
		goto a
	}
	w = aA
	goto ac
am:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(z)<<1) {
		goto b
	}
	aF = U & 3
	if base.F64_ge(z, float64(0)) == 0 {
		goto an
	}
	if 1 < uint32(aF) {
		goto b
	}
	if base.F64_lt(z, float64(1.073741824e+09)) != 0 {
		goto b
	}
ao:
	j = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if j == 0 {
		o = c
		p = b
		q = s
		goto c
	}
	bL = m.G9
	if j == bL {
		goto x
	}
	bM = m.G10
	if j == bM {
		goto x
	}
	bN = m.G5
	if j != bN {
		goto ap
	}
x:
	bO = m.G9
	F = base.B2i32(j == bO)
aq:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		n = F
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH == 0 {
		X = F
		Y = j
		goto l
	}
	n = F
	goto d
an:
	if aF == 0 {
		goto b
	}
	if base.F64_gt(z, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ao
ap:
	bP = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	F = bP
	goto aq
ak:
	bU = m.G35
	if v != bU {
		goto W
	}
	if c != b {
		goto ar
	}
	e = 1
	goto a
al:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = m.G27
	if bR != bS {
		goto g
	}
	bT = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	e = base.B2i32(bT != 0)
	goto a
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bV = m.G35
	if aI != bV {
		goto Y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V != bW {
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bX != bY {
		goto b
	}
	W = 1
	if V == W {
		e = W
		goto a
	}
	aJ = 16
	bZ = m.Env.Memcmp(m, c+aJ, b+aJ, V)
	a = m.M
	if bZ == 0 {
		e = W
		goto a
	}
	goto b
X:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = m.G36
	if aK == b3 {
		b4 = Fn11210(m, c, b)
		a = m.M
		e = b4
		goto a
	}
	b5 = m.G35
	if aK != b5 {
		goto g
	}
	b6 = Fn11211(m, c, b)
	a = m.M
	e = b6
	goto a
U:
	cb = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	G = cb
	goto V
G:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		h = a5
		goto f
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	h = a7
	goto f
H:
	ch = m.Env.PyObject_GetAttr(m, l, aR)
	a = m.M
	t = ch
	goto I
y:
	if 1073741823 < aa {
		g = I
		goto j
	}
	a0 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		g = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = I
	goto j
z:
	if Z != 0 {
		goto as
	}
	o = f
	p = 0
	q = H
	goto c
J:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[343])))
	cp = m.Env.PyNumber_And(m, f, co)
	a = m.M
	Z = cp
	goto z
K:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aV&2 == 0 {
		aZ = aY
		goto at
	}
	aZ = 1073741824 - aY
at:
	cm = m.Env.PyLong_FromLong(m, aZ&15)
	a = m.M
	Z = cm
	goto z
L:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	aa = aX
	I = f
	goto y
as:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = cq
	I = Z
	goto y
A:
	if ab <= 1073741823 {
		goto au
	}
	h = J
	goto f
M:
	a3 = m.Env.PyNumber_Long(m, g)
	a = m.M
	if a3 == 0 {
		ac = g
		ad = H
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	J = a3
	ab = ct
	goto A
N:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	J = g
	ab = a2
	goto A
au:
	a4 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		h = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = J
	goto f
}
func Fn11527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, ai, bt, y, aj, N, ak, O, al, P, bu, bv, Q, am, R int32
	var an, z, bw, bx, by, S, bz, bA, ao, T, U, ap, bB, aq, ar, V int32
	var p, q, bC, bD, bE, bF, as, W, X, j, bG, Y, k, bH, at, Z int32
	var au, aa, av, bI, l, c, d, bJ, aw, bK, ax, bL, bM, e, ay, az int32
	var aA, aB, bN, bO, bP, bQ, g, A, aC, bR, bS, s, t, aD, aE, ab int32
	var ac, aF, aG, n, h, B, C, ad, u, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, bT, bU, bV, r, aR, aS, aT, aU, v, bW, o, i, bX int32
	var aV, bY, bZ, b0, b1, b2, ae, aW, af, aX, b3, aY, ag, aZ, b4, b5 int32
	var ah, b6, D, a0, E, a1, a2, b7, a3, b8, a4, F, a5, a6, a7, a8 int32
	var b9, a9, ca, ba, cb, cc, bb, G, bc, bd, be, bf, bg, bh, bi, f int32
	var H, bj, bk, I, bl, bm, w, J, cd, ce, cf, K, bn, bo, L, bp int32
	var bq, br, x int32
	var cg int64
	_, _ = by, cf
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	cg = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	if l3 == 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto w
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto x
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 84394
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21920
	bw = m.G12
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+104287, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	br = m.G1
	Fn11364(m, br+84221, 128, br+2380)
	a = m.M
	x = 0
f:
	m.G0 = b + 80
	return x
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 84394
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21920
	cd = m.G12
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, J+104287, b+32)
	a = m.M
	goto d
I:
	w = p + 2
	goto b
J:
	w = p + 3
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(j)+92))
	Y = bG
K:
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	if k == 0 {
		goto L
	}
	bH = m.G5
	if k != bH {
		goto M
	}
L:
	at = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if at != 0 {
		Y = at
		goto K
	}
	Z = 0
	l = Z
	c = Z
	d = Z
N:
	bJ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[346])))
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ax == 0 {
		goto O
	}
	bL = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, X, aw)
	a = m.M
	e = bL
P:
	if e == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if aA == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto y
	}
	bN = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, W)
	a = m.M
	g = bN
z:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < A {
		goto A
	}
	aC = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = m.G21
	if bR == bS {
		goto R
	}
	n = g
	h = 0
	B = -2147483648
	C = b + 60
k:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	u = Fn11362(m, n, C, B, ad)
	a = m.M
	if h == ad {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if u == 0 {
		goto c
	}
	if c == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l == 0 {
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
	if d == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bT = m.G5
	bU = m.G9
	bV = m.G10
	if u == bT {
		goto S
	}
	r = bU
T:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 1
U:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		f = r
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = r
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		x = f
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		x = f
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		x = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = f
	goto f
C:
	ao = (2 - l2) & 3
	if ao == 0 {
		V = l2
		goto V
	}
	T = l2
	U = b + 72 + l2<<2
	ap = ao
W:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if bB == 0 {
		w = T
		goto b
	}
	aq = T + 1
	ar = ap + -1
	if ar != 0 {
		T = aq
		U = U + 4
		ap = ar
		goto W
	}
	V = aq
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = V
	q = b + 72 + V<<2
X:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if bC == 0 {
		w = p
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bD != 0 {
		goto Y
	}
	w = p + 1
	goto b
F:
	S = 0
	bz = m.G1
	bA = Fn11492(m, l3, aj, b+56, S, b+72, l2, y, bz+84394, S)
	a = m.M
	if bA < S {
		goto d
	}
	goto C
w:
	if l2 != 2 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bu = m.G1
	bv = Fn11492(m, l3, aj, b+56, P, b+72, l2, y, bu+84394, P)
	a = m.M
	if bv < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
G:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto x
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bE == 0 {
		goto I
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bF == 0 {
		goto J
	}
	as = p + 4
	if as != 2 {
		p = as
		q = q + 16
		goto X
	}
	goto g
M:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ae:
	bI = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	c = aa
	d = bI
	goto N
O:
	bM = m.Env.PyObject_GetAttr(m, X, aw)
	a = m.M
	e = bM
	goto P
c:
	v = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bW = m.G34
	if v == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	if o != i {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	E = v
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	b7 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < a3 {
		goto ah
	}
	b8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b8))) = a3 + 1
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	F = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = l
	if F == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	b9 = m.G10
	if d == 0 {
		f = b9
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = m.G10
	if 1073741823 < a9 {
		f = ca
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	cb = m.G10
	if ba != 0 {
		f = cb
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cc = m.G10
	f = cc
	goto a
y:
	if az == 0 {
		goto ai
	}
	bO = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if bO != 0 {
		bP = Fn11518(m, e, W)
		a = m.M
		g = bP
		goto z
	}
ai:
	bQ = Fn11519(m, e, W)
	a = m.M
	g = bQ
	goto z
Q:
	if 1073741823 < A {
		goto c
	}
	aU = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
R:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD + 1
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aE + 1
ak:
	ab = 1
	ac = b + 56
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		n = s
		h = t
		B = ab
		C = ac
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		n = s
		h = t
		B = ab
		C = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = s
	h = t
	B = ab
	C = ac
	goto k
S:
	r = bV
	goto T
h:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = l
	if G == 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	if c == 0 {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bi = m.G1
	Fn11364(m, bi+84221, 130, bi+2380)
	a = m.M
	f = 0
	goto a
af:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if aV&67108864 == 0 {
		goto al
	}
	bY = Fn11501(m, o, i)
	a = m.M
	ah = bY
D:
	if ah == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	D = b6
E:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = a0
	if D == a0 {
		goto q
	}
	E = D
	goto ag
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+84))
	if -1 < b0 {
		goto i
	}
	if -1 < aV {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if b1&1073741824 == 0 {
		goto i
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if b2&64 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ae == 0 {
		goto am
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aW < 1 {
		goto h
	}
	af = ae + 16
	aX = aW
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b3 == i {
		D = v
		goto E
	}
	aY = aX + -1
	if aY == 0 {
		goto h
	}
	af = af + 4
	aX = aY
	goto an
i:
	b5 = m.Env.PyErr_GivenExceptionMatches(m, o, i)
	a = m.M
	ah = b5
	goto D
am:
	ag = o
ao:
	if ag == 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if aZ != i {
		ag = aZ
		goto ao
	}
	D = v
	goto E
ap:
	b4 = m.G18
	ah = base.B2i32(i == b4)
	goto D
}
