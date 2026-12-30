//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p104"
	"unsafe"
)

func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 19286
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 102944
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+102398, b+16)
	a = m.M
a:
	bF = m.G1
	Fn359(m, bF+19259, 444, bF+2146)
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
	Fn359(m, bw+19259, G, bw+2146)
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
	bJ = Fn490(m, l3, l1+l2<<2, b+80, ab, b+76, l2, Z, bI+19286, ab)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 19286
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 102944
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, I+102398, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 16104
	bV = m.G4
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, av+102649, b)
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
	b4 = Fn502(m, j, aJ, b+108, b+100, b+104, aK)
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
	bY = m.G9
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
	b1 = m.G29
	if aD == b1 {
		goto y
	}
	b2 = m.G12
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
	cj = m.G28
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
	ck = Fn345(m, C, bd, bc, be)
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
	b9 = m.G17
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
	O = Fn362(m, ai)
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
	cf = m.G17
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, a5, cg)
	a = m.M
	if ch == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a6 = Fn362(m, ak)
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
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cv = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 55135
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 102944
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, B+102398, b+16)
	a = m.M
a:
	br = m.G1
	Fn1902(m, br+55117, 661, br+1577)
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
	Fn1902(m, bx+55117, bu, bx+1577)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[8])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 16104
	b6 = m.G4
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aG+102649, b)
	a = m.M
R:
	ag = 0
	ah = 666
	goto j
S:
	bS = m.G23
	if e == bS {
		goto w
	}
	bT = m.G24
	if e == bT {
		goto w
	}
	bU = m.G5
	if e != bU {
		goto T
	}
w:
	bV = m.G23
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[10])))
	V = 0
	bY = m.G44
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	Fn1938(m, bZ, bX, V, V)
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
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[11])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[12])))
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
	bH = Fn2040(m, l3, l1+l2<<2, b+72, T, b+68, l2, R, bG+55135, T)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 55135
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 102944
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, z+102398, b+48)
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
	b2 = m.G17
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
	X = Fn1905(m, W)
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
	cf = Fn2065(m, f, aR, b+88, b+84, b+92, aS)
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
	cm = m.G28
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
	cn = Fn1895(m, t, a6, a5, ae)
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
	co = m.G23
	if h == co {
		goto E
	}
	cp = m.G24
	if h == cp {
		goto E
	}
	cq = m.G5
	if h != cq {
		goto af
	}
E:
	cr = m.G23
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
	b9 = m.G9
	ca = m.G1
	if aH == b9 {
		goto ai
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[13])))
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
	cc = m.G29
	if aO == cc {
		goto H
	}
	cd = m.G12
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
	af = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[14])))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bl {
		bm = af
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bl + 1
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[14])))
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
func Fn2396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, af, bq, D, ag, R, ah, S, ai, br, bs, T, aj, U, ak int32
	var E, bt, bu, bv, bw, bx, al, V, W, am, by, an, ao, X, p, q int32
	var bz, bA, bB, bC, ap, aq, F, bD, l, ar, bE, as, at, u, bF, bG int32
	var au, av, aw, ax, ay, i, az, bH, bI, r, Y, Z, aA, bJ, bK, c int32
	var v, aB, aC, aD, bL, aE, bM, aF, bN, bO, g, bP, bQ, w, x, aG int32
	var aH, aa, ab, aI, aJ, d, e, G, H, bR, n, aK, I, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, bS, aT, bT, aU, bU, bV, aV, f, ac, aW, bW int32
	var bX, bY, aX, bZ, b0, b1, y, b2, b3, b4, b5, s, z, aY, J, aZ int32
	var a0, A, o, a1, a2, a3, a4, a5, ad, a6, t, K, a7, a8, a9, ae int32
	var h, ba, bb, bc, bd, j, k, be, bf, L, bg, bh, N, bi, bj, B int32
	var O, b6, b7, b8, P, bk, bl, Q, bm, bn, bo, C int32
	var b9 int64
	_, _, _ = bv, bF, b8
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	b9 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto r
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto s
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 27170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21592
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, E+102398, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	bo = m.G1
	Fn2173(m, bo+27147, 620, bo+1168)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 27170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 21592
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, O+102398, b+32)
	a = m.M
	goto c
H:
	B = p + 2
	goto a
I:
	B = p + 3
	goto a
f:
	aq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[17])))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[18])))
	if ar < 1 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bE != 12 {
		goto t
	}
	as = m.G1
	at = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[18]))) = at
	u = *(*int32)(unsafe.Add(a, uint32(as+879140+at<<2)+2344))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	bF = m.Env.PyObject_Init(m, u, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	i = u
J:
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[20])))
	r = Fn2164(m, bI, b+64, 1)
	a = m.M
	if r != 0 {
		goto K
	}
	Y = 623
	Z = i
u:
	aA = m.G1
	Fn2173(m, aA+27147, Y, aA+1168)
	a = m.M
	j = 0
	k = Z
b:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		C = j
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		C = j
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		C = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = j
	goto e
w:
	al = (2 - l2) & 3
	if al == 0 {
		X = l2
		goto L
	}
	V = l2
	W = b + 56 + l2<<2
	am = al
M:
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if by == 0 {
		B = V
		goto a
	}
	an = V + 1
	ao = am + -1
	if ao != 0 {
		V = an
		W = W + 4
		am = ao
		goto M
	}
	X = an
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = X
	q = b + 56 + X<<2
N:
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if bz == 0 {
		B = p
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bA != 0 {
		goto O
	}
	B = p + 1
	goto a
E:
	bw = m.G1
	bx = Fn2300(m, l3, ag, b+64, b+56, l2, D, bw+27170)
	a = m.M
	if bx < 0 {
		goto c
	}
	goto w
r:
	if l2 != 2 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	br = m.G1
	bs = Fn2300(m, l3, ag, b+64, b+56, l2, D, br+27170)
	a = m.M
	if bs < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto s
O:
	bB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bB == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bC == 0 {
		goto I
	}
	ap = p + 4
	if ap != 2 {
		p = ap
		q = q + 16
		goto N
	}
	goto f
K:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
	c = Fn2165(m, r, bK)
	a = m.M
	if c != 0 {
		goto T
	}
	t = r
	K = 623
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	a9 = m.G1
	Fn2173(m, a9+27147, K, a9+1168)
	a = m.M
	ae = 0
	if c == ae {
		j = ae
		k = i
		goto b
	}
	h = ae
k:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if h != 0 {
		goto U
	}
	j = 0
	k = i
	goto b
t:
	bG = *(*int32)(unsafe.Add(a, uint32(F)+152))
	au = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if au != 0 {
		i = au
		goto J
	}
	av = 620
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		Y = av
		Z = aw
		goto u
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	Y = av
	Z = ay
	goto u
T:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
V:
	bL = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[21])))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aF == 0 {
		goto W
	}
	bN = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l, aE)
	a = m.M
	g = bN
X:
	if g != 0 {
		goto Y
	}
	A = 628
	o = c
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if g == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a5 = m.G1
	Fn2173(m, a5+27147, A, a5+1168)
	a = m.M
Z:
	h = 0
	goto k
W:
	bO = m.Env.PyObject_GetAttr(m, l, aE)
	a = m.M
	g = bO
	goto X
n:
	a6 = m.G1
	Fn2173(m, a6+27147, ad, a6+1168)
	a = m.M
	goto Z
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G28
	if bP == bQ {
		goto aa
	}
	d = 0
	e = c
	G = b + 64 | 4
	H = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bR = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[22])))
	if n == 0 {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
ac:
	I = m.Env.PyObject_Vectorcall(m, e, G, H, n)
	a = m.M
	if d == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if I != 0 {
		goto ad
	}
	ad = 625
	goto n
aa:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
af:
	aa = 2
	ab = b + 64
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		d = x
		e = w
		G = ab
		H = aa
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		d = x
		e = w
		G = ab
		H = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	e = w
	G = ab
	H = aa
	goto o
ab:
	J = 625
	if d == 0 {
		A = J
		o = e
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		A = J
		o = e
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		A = J
		o = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = J
	o = e
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	bS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[23])))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aU == 0 {
		goto ag
	}
	bU = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l, aT, I)
	a = m.M
	aV = bU
ah:
	if 0 <= aV {
		goto ai
	}
	ad = 630
	goto n
ag:
	bV = m.Env.PyObject_SetAttr(m, l, aT, I)
	a = m.M
	aV = bV
	goto ah
ai:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		ad = 632
		goto n
	}
	ac = 632
	aW = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[24])))
	bX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[25])))
	bY = m.Env.PyDict_SetItem(m, f, bW, bX)
	a = m.M
	if bY < 0 {
		t = f
		K = ac
		goto j
	}
	aX = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[27])))
	b1 = m.Env.PyDict_SetItem(m, f, bZ, b0)
	a = m.M
	if b1 < 0 {
		t = f
		K = ac
		goto j
	}
	y = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	s = Fn2168(m, y+707992, b2, i, b3, b4, b5)
	a = m.M
	if s == 0 {
		t = f
		K = ac
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = f
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	if z == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		h = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aY + 1
	h = s
	goto k
U:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		j = h
		k = i
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		j = h
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = h
	k = i
	goto b
}
func Fn2878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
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
	bx = Fn2834(m, l3, l1+l2<<2, b+96, l, b+32, l, q, bw+69347, l)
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
	cf = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[39])))
	S = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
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
	cl = m.G28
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
	cm = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	i = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[42])))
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
	Fn2729(m, a1+69321, 964, a1+2572)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 69347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, n+102398, b)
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
	Fn2729(m, bp+69321, 1011, bp+2572)
	a = m.M
	bq = 0
	goto T
O:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto au
	}
	ch = m.G17
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, a4, ci)
	a = m.M
	if cj == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a5 = Fn2745(m, S)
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
func Fn2933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, f, bU, j, C, D, ag, E, bV, bW, ah, bX, ai, bY, aj int32
	var F, ak, bZ, al, b0, am, G, an, b1, ao, b2, ap, H, aq, b3, ar int32
	var b4, as, I, at, b5, au, b6, av, J, aw, b7, ax, b8, ay, K, az int32
	var b9, aA, ca, aB, L, aC, cb, aD, cc, aE, N, aF, cd, aG, ce, aH int32
	var O, aI, cf, aJ, cg, aK, P, aL, ch, aM, ci, aN, Q, cj, k, ck int32
	var cl, cm, l, aO, aP, cn, aQ, co, aR, R, aS, cp, aT, cq, aU, S int32
	var aV, cr, aW, cs, aX, T, aY, ct, aZ, cu, a0, U, a1, cv, a2, cw int32
	var a3, V, a4, cx, a5, cy, a6, W, a7, cz, a8, cA, a9, X, ba, cB int32
	var bb, cC, bc, Y, bd, cD, be, cE, bf, Z, bg, cF, bh, cG, bi, aa int32
	var bj, cH, bk, cI, bl, n, o, p, q, r, s, t, u, v, w, x int32
	var bm, cJ, cK, ab, cL, i, bn, y, cM, cN, cO, z, ac, A, bo, bp int32
	var bq, br, bs, cP, cQ, cR, bt, d, cS, cT, ad, ae, bu, bv, bw, bx int32
	var c, e, by, bz, bA, cU, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, af, B, bP, bQ, bR, bS int32
	var h, cV, cW, cX, cY, cZ, c0 int64
	_, _ = cm, cO
	bT = m.G0
	b = bT - 176
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	f = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	cV = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	if l3 == 0 {
		goto i
	}
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < j {
		z = j
		goto c
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 68743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 102944
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, y+102398, b)
	a = m.M
	z = 0
c:
	ac = z
q:
	A = *(*int32)(unsafe.Add(a, uint32(b+64+ac)))
	if A == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	bq = ac + 4
	if bq != 48 {
		ac = bq
		goto q
	}
	br = m.G1
	Fn2729(m, br+68717, 3540, br+2572)
	a = m.M
	bS = 0
r:
	m.G0 = b + 176
	return bS
k:
	af = 0
s:
	B = *(*int32)(unsafe.Add(a, uint32(b+64+af)))
	if B == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	bR = af + 4
	if bR != 48 {
		af = bR
		goto s
	}
	bS = bO
	goto r
a:
	bN = m.G1
	Fn2729(m, bN+68717, 3587, bN+2572)
	a = m.M
	bO = 0
	goto k
f:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = m.G28
	if cS == cT {
		goto t
	}
	c = 0
	e = d
	by = b + 112 | 4
	bz = -2147483648
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	bA = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	g = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[51])))
	if g == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
w:
	bC = m.Env.PyObject_Vectorcall(m, e, by, bz, g)
	a = m.M
	if c == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if bC == 0 {
		goto a
	}
	bO = bC
	goto k
x:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto y
	}
	cP = m.G17
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bs, cQ)
	a = m.M
	if cR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	bt = Fn2745(m, ab)
	a = m.M
	if bt == 0 {
		goto a
	}
	d = bt
	goto f
b:
	bm = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cK = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[39])))
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[40])))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ab, cL)
	a = m.M
	if i == 0 {
		goto x
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		d = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
	d = i
	goto f
i:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aO < 1073741824 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
A:
	cn = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aQ {
		goto B
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aQ + 1
B:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	R = aR
C:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS != 0 {
		S = aS
		goto D
	}
	cp = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aT {
		goto E
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aT + 1
E:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	S = aU
D:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aV != 0 {
		T = aV
		goto F
	}
	cr = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aW {
		goto G
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aW + 1
G:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	T = aX
F:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aY != 0 {
		U = aY
		goto H
	}
	ct = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aZ {
		goto I
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aZ + 1
I:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	U = a0
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a1 != 0 {
		V = a1
		goto J
	}
	cv = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < a2 {
		goto K
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = a2 + 1
K:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	V = a3
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 != 0 {
		W = a4
		goto L
	}
	cx = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < a5 {
		goto M
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = a5 + 1
M:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	W = a6
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 != 0 {
		X = a7
		goto N
	}
	cz = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < a8 {
		goto O
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = a8 + 1
O:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	X = a9
N:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		Y = ba
		goto P
	}
	cB = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < bb {
		goto Q
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = bb + 1
Q:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	Y = bc
P:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd != 0 {
		Z = bd
		goto R
	}
	cD = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < be {
		goto S
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = be + 1
S:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	Z = bf
R:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg != 0 {
		aa = bg
		goto T
	}
	cF = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < bh {
		goto U
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = bh + 1
U:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	aa = bi
T:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bj != 0 {
		n = T
		o = S
		p = U
		q = V
		r = W
		s = R
		t = X
		u = Y
		v = Z
		w = aa
		x = bj
		goto b
	}
	cH = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < bk {
		goto V
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = bk + 1
V:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	n = T
	o = S
	p = U
	q = V
	r = W
	s = R
	t = X
	u = Y
	v = Z
	w = aa
	x = bl
	goto b
j:
	E = 0
	bV = m.G1
	bW = Fn2834(m, l3, l1+l2<<2, b+112, E, b+64, l2, C, bV+68743, E)
	a = m.M
	if bW < E {
		z = j
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah != 0 {
		F = ah
		goto W
	}
	bX = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ai {
		goto X
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ai + 1
X:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	F = aj
W:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		G = ak
		goto Y
	}
	bZ = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < al {
		goto Z
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = al + 1
Z:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	G = am
Y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		H = an
		goto aa
	}
	b1 = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ao {
		goto ab
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = ao + 1
ab:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	H = ap
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq != 0 {
		I = aq
		goto ac
	}
	b3 = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ar {
		goto ad
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar + 1
ad:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	I = as
ac:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at != 0 {
		J = at
		goto ae
	}
	b5 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < au {
		goto af
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = au + 1
af:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	J = av
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw != 0 {
		K = aw
		goto ag
	}
	b7 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ax {
		goto ah
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ax + 1
ah:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	K = ay
ag:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az != 0 {
		L = az
		goto ai
	}
	b9 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aA {
		goto aj
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aA + 1
aj:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	L = aB
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 0 {
		N = aC
		goto ak
	}
	cb = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aD {
		goto al
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aD + 1
al:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	N = aE
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF != 0 {
		O = aF
		goto am
	}
	cd = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aG {
		goto an
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aG + 1
an:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	O = aH
am:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI != 0 {
		P = aI
		goto ao
	}
	cf = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aJ {
		goto ap
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aJ + 1
ap:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	P = aK
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		Q = aL
		goto aq
	}
	ch = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aM {
		goto ar
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aM + 1
ar:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	Q = aN
aq:
	if l2 != 0 {
		n = H
		o = G
		p = I
		q = J
		r = K
		s = F
		t = L
		u = N
		v = O
		w = P
		x = Q
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cj != 0 {
		n = H
		o = G
		p = I
		q = J
		r = K
		s = F
		t = L
		u = N
		v = O
		w = P
		x = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 68743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, k+102398, b+32)
	a = m.M
	z = j
	goto c
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP != 0 {
		R = aP
		goto C
	}
	goto A
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bu {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bu + 1
at:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bv {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bv + 1
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	c = ae
	e = ad
	by = b + 112
	bz = 1
	goto u
v:
	if c == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cr = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 49241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 102944
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, E+102398, b)
	a = m.M
c:
	ag = m.G1
	Fn4278(m, ag+49203, 320, ag+752)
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
	Fn4278(m, bj+49203, f, bj+752)
	a = m.M
	n = e
	o = 0
	goto e
k:
	if ah != 0 {
		goto K
	}
	bC = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[58])))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		p = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[58])))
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
	bv = m.G23
	if c == bv {
		goto l
	}
	bw = m.G24
	if c == bw {
		goto l
	}
	bx = m.G5
	if c != bx {
		goto L
	}
l:
	by = m.G23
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
	br = Fn4357(m, l3, l1+l2<<2, b+64, b+60, l2, P, bq+49241)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 49241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, C+102398, b+32)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[59])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[60])))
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
	t = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[61])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[62])))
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
	b7 = m.G23
	if j == b7 {
		goto v
	}
	b8 = m.G24
	if j == b8 {
		goto v
	}
	b9 = m.G5
	if j != b9 {
		goto X
	}
v:
	ca = m.G23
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
	U = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[53])))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		d = U
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[53])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[54])))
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
	bX = m.G23
	if i == bX {
		goto y
	}
	bY = m.G24
	if i == bY {
		goto y
	}
	bZ = m.G5
	if i != bZ {
		goto ac
	}
y:
	b0 = m.G23
	aH = base.B2i32(i == b0)
	goto o
Q:
	bJ = m.Env.PyObject_GetAttr(m, F, aj)
	a = m.M
	q = bJ
	goto R
S:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[63])))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bN = m.G11
	if bM == bN {
		s = G
		goto z
	}
	an = Fn4367(m, G, bL)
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
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[64])))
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
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	x = Fn4270(m, bR, b+68, -2147483647)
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
	Fn4314(m, x, S, S)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[55])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[56])))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if a4 == 0 {
		goto ag
	}
	W = 338
	ch = m.G1
	ci = m.Env.Py_EnterRecursiveCall(m, ch+10679)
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
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+42561)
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
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[57])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[57])))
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
func Fn4631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bp, b, bq, S, T, ad, br, ae, bs, o, K, bt, bu, bv, L int32
	var af, f, ag, bw, U, bx, A, ah, N, by, bz, bA, ai, aj, ak, bB int32
	var bC, bD, al, am, i, bE, an, bF, ao, bG, bH, g, ap, aq, bI, ar int32
	var bJ, as, bK, bL, t, bM, bN, V, W, at, au, av, aw, ax, B, u int32
	var ay, az, c, aA, aB, aC, aD, aE, aF, bO, bP, bQ, bR, aG, aH, aI int32
	var p, aJ, bS, aK, bT, aL, bU, bV, j, aM, bW, X, bX, C, aN, aO int32
	var bY, bZ, b0, aP, k, b1, aQ, b2, aR, b3, b4, q, aS, aT, aU, d int32
	var aV, aW, aX, aY, b5, b6, b7, b8, aZ, a0, r, a1, b9, a2, ca, a3 int32
	var cb, cc, h, a4, cd, Y, ce, D, a5, a6, cf, cg, ch, a7, l, ci int32
	var a8, cj, a9, ck, cl, s, ba, bb, v, bc, bd, be, bf, E, Z, aa int32
	var ab, O, F, P, Q, bg, bh, G, H, I, bi, bj, w, x, y, z int32
	var bk, bl, n, bm, e, R, bn, bo, J int32
	var cm int64
	_, _ = bv, bA
	ac = 0
	bp = m.G0
	b = bp - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bq = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	if l3 == ac {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 43630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 102944
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, N+102398, b)
	a = m.M
c:
	am = m.G1
	Fn4423(m, am+43623, 660, am+2220)
	a = m.M
	J = 0
d:
	m.G0 = b + 64
	return J
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		J = e
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		J = e
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bo
	if bo != 0 {
		J = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	J = e
	goto d
b:
	bm = m.G1
	Fn4423(m, bm+43623, n, bm+2220)
	a = m.M
	e = 0
	goto a
f:
	bE = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[68])))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ao == 0 {
		goto L
	}
	bG = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	g = bG
M:
	if g != 0 {
		goto N
	}
	G = i
	H = 0
	I = 661
o:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		w = H
		x = I
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		w = H
		x = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = H
	x = I
e:
	if w == 0 {
		n = x
		goto b
	}
	y = w
	z = x
g:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		n = z
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		n = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = z
	goto b
O:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto p
	}
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ak, bC)
	a = m.M
	if bD != 0 {
		goto P
	}
	n = 661
	goto b
Q:
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
h:
	ag = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	U = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[67])))
	bx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bw, U, bx)
	a = m.M
	if A == 0 {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		i = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
	i = A
	goto f
m:
	if l2 != 1 {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	f = L
	goto h
n:
	br = m.G1
	ae = 0
	bs = Fn4566(m, l3, l1+l2<<2, b+56, b+52, l2, S, br+43630, ae)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs < ae {
		goto Q
	}
	if l2 != 0 {
		f = o
		goto h
	}
	if o != 0 {
		f = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 43630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 102944
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, K+102398, b+32)
	a = m.M
	goto c
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto n
p:
	al = Fn4447(m, U)
	a = m.M
	if al != 0 {
		i = al
		goto f
	}
	n = 661
	goto b
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
L:
	bH = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	g = bH
	goto M
N:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bI = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[69])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if as == 0 {
		goto T
	}
	bK = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	t = bK
U:
	if t != 0 {
		goto V
	}
	y = g
	z = 661
	goto g
T:
	bL = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	t = bL
	goto U
V:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G28
	if bM == bN {
		goto W
	}
	ax = b + 60
	B = g
	u = 0
	ay = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	az = 0
	c = Fn4448(m, B, ax, ay, az)
	a = m.M
	if u == az {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if c != 0 {
		goto Y
	}
	n = 661
	goto b
W:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
aa:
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
	ax = b + 56
	B = V
	u = W
	ay = 2
	goto X
Y:
	bO = m.G23
	if c == bO {
		goto u
	}
	bP = m.G24
	if c == bP {
		goto u
	}
	bQ = m.G5
	if c != bQ {
		goto ab
	}
u:
	bR = m.G23
	aI = base.B2i32(c == bR)
ac:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI != 0 {
		goto ad
	}
	if 1073741823 < p {
		goto v
	}
	aJ = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[70])))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aL == 0 {
		goto ae
	}
	bU = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, f, aK)
	a = m.M
	j = bU
af:
	if j != 0 {
		goto ag
	}
	n = 662
	goto b
j:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if O == 0 {
		w = P
		x = Q
		goto e
	}
	G = O
	H = P
	I = Q
	goto o
k:
	O = 0
	F = Z
	P = aa
	Q = ab
	goto j
ab:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aG <= aH {
		aI = aH
		goto ac
	}
	Z = c
	aa = aG
	ab = 661
	goto k
ag:
	aM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[66])))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[67])))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, bW, X, bX)
	a = m.M
	if C == 0 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		k = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
	k = C
x:
	b1 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[71])))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aR == 0 {
		goto ai
	}
	b3 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, k, aQ)
	a = m.M
	q = b3
aj:
	aS = 662
	if q == 0 {
		Z = j
		aa = k
		ab = aS
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	d = Fn4632(m, j, q)
	a = m.M
	if d != 0 {
		goto ak
	}
	O = q
	F = j
	P = 0
	Q = aS
	goto j
ad:
	if 1073741823 < p {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
ae:
	bV = m.Env.PyObject_GetAttr(m, f, aK)
	a = m.M
	j = bV
	goto af
z:
	Z = j
	aa = 0
	ab = 662
	goto k
ah:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto al
	}
	bY = m.G17
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aO, bZ)
	a = m.M
	if b0 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aP = Fn4447(m, X)
	a = m.M
	if aP == 0 {
		goto z
	}
	k = aP
	goto x
ai:
	b4 = m.Env.PyObject_GetAttr(m, k, aQ)
	a = m.M
	q = b4
	goto aj
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	b5 = m.G23
	if d == b5 {
		goto C
	}
	b6 = m.G24
	if d == b6 {
		goto C
	}
	b7 = m.G5
	if d != b7 {
		goto am
	}
C:
	b8 = m.G23
	a0 = base.B2i32(d == b8)
an:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 == 0 {
		goto ao
	}
	if 1073741823 < r {
		goto D
	}
	a1 = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	b9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[72])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if a3 == 0 {
		goto ap
	}
	cb = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, f, a2)
	a = m.M
	h = cb
aq:
	if h != 0 {
		goto ar
	}
	n = 663
	goto b
am:
	aZ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aZ {
		a0 = aZ
		goto an
	}
	w = d
	x = 662
	goto e
ar:
	a4 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[66])))
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[67])))
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cd, Y, ce)
	a = m.M
	if D == 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		l = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	l = D
E:
	ci = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[73])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a9 == 0 {
		goto at
	}
	ck = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l, a8)
	a = m.M
	s = ck
au:
	if s != 0 {
		goto av
	}
	G = l
	H = h
	I = 663
	goto o
ao:
	if r <= 1073741823 {
		goto aw
	}
	e = d
	goto a
ap:
	cc = m.Env.PyObject_GetAttr(m, f, a2)
	a = m.M
	h = cc
	goto aq
aw:
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	goto a
as:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto F
	}
	cf = m.G17
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, a6, cg)
	a = m.M
	if ch != 0 {
		goto ax
	}
	y = h
	z = 663
	goto g
F:
	a7 = Fn4447(m, Y)
	a = m.M
	if a7 != 0 {
		l = a7
		goto E
	}
	y = h
	z = 663
	goto g
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
at:
	cl = m.Env.PyObject_GetAttr(m, l, a8)
	a = m.M
	s = cl
	goto au
av:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	v = Fn4593(m, h, s)
	a = m.M
	if v == 0 {
		O = 0
		F = s
		P = h
		Q = 663
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	if E == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	if E != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	e = v
	goto a
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, c, bs, H, I, ae, J, af, K, ag, L, ah, N, ai, O int32
	var aj, P, ak, Q, al, bt, am, bu, bv, bw, R, an, ao, bx, i, ap int32
	var j, aq, by, ar, bz, as, k, bA, bB, at, bC, bD, bE, bF, au, bG int32
	var bH, av, bI, aw, bJ, ax, l, bK, S, bL, T, ay, U, az, V, aA int32
	var W, aB, X, aC, Y, aD, Z, aE, aa, aF, bM, bN, ab, aG, aH, bO int32
	var n, aI, ac, aJ, bP, aK, bQ, aL, ad, bR, bS, aM, bT, bU, bV, bW int32
	var aN, bX, bY, aO, bZ, aP, b0, aQ, d, b1, aR, aS, b2, b3, b4, e int32
	var f, g, b5, b6, o, p, aT, aU, q, aV, aW, r, aX, aY, s, aZ int32
	var a0, t, a1, a2, u, a3, a4, v, a5, a6, w, a7, a8, a9, x, b7 int32
	var b8, b9, y, ba, bb, z, bc, bd, A, be, bf, B, bg, bh, C, bi int32
	var bj, D, bk, bl, E, bm, bn, F, bo, bp, bq, h int32
	var G, ca, cb, cc, cd int64
	_, _, _ = b1, b4, b9
	br = m.G0
	b = br - 144
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	c = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	ca = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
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
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 58335
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 21592
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto K
	}
	aR = d + 4913
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 2 {
		goto M
	}
	aS = 8
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, d+102398, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bq = m.G1
	Fn4423(m, bq+58328, 1075, bq+2220)
	a = m.M
	h = 0
c:
	m.G0 = b + 144
	return h
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 58335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, x+102398, b+32)
	a = m.M
	goto d
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	o = Fn4666(m, b5, b6, e, g, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		h = o
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		h = o
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = o
	goto c
s:
	switch l2 + -2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto O
	default:
		goto J
	}
t:
	bt = m.G1
	am = 0
	bu = Fn4566(m, l3, l1+l2<<2, b+64, b+112, l2, H, bt+58335, am)
	a = m.M
	if bu < am {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bv != 0 {
		goto P
	}
	bw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[79])))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
P:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao != 0 {
		j = ao
		goto R
	}
	bx = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[79])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	j = i
R:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq != 0 {
		k = aq
		goto T
	}
	by = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ar {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ar + 1
U:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	k = as
T:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bA != 0 {
		goto V
	}
	bB = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < at {
		goto W
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = at + 1
W:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
V:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE != 0 {
		goto X
	}
	bF = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < au {
		goto Y
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = au + 1
Y:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
X:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av != 0 {
		l = av
		goto Z
	}
	bI = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aw {
		goto aa
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw + 1
aa:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	l = ax
Z:
	if 1 < uint32(l2) {
		e = j
		f = l
		g = k
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bK == 0 {
		a9 = l2
		goto B
	}
	S = l2 + 1
	if S == 2 {
		e = j
		f = l
		g = k
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+112+S<<2)))
	if bL == 0 {
		a9 = S
		goto B
	}
	e = j
	f = l
	g = k
	goto a
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	goto v
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	goto w
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	goto x
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	goto y
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	goto z
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	goto A
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bM != 0 {
		goto al
	}
	bN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[79])))
	aG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
al:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH != 0 {
		ac = aH
		goto an
	}
	bO = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[79])))
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	ac = n
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aJ != 0 {
		ad = aJ
		goto ap
	}
	bP = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aK {
		goto aq
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aK + 1
aq:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	ad = aL
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+132))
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
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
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
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
at:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aO != 0 {
		e = ac
		f = aO
		g = ad
		goto a
	}
	bZ = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aP {
		goto av
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aP + 1
av:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	e = ac
	f = aQ
	g = ad
	goto a
D:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto C
E:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aC + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto D
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto E
G:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto F
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto G
O:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto H
K:
	aR = d + 5666
	goto L
M:
	aS = 2
	goto N
}
func Fn4686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b1, b, b2, ad, ae, az, b3, aA, b4, o, C, b5, b6, b7, D int32
	var aB, k, af, aC, b8, ag, b9, v, aD, E, ca, cb, cc, aE, aF, aG int32
	var cd, ce, cf, aH, ah, aI, aJ, aK, c, cg, aL, ch, ci, cj, aM, ck int32
	var cl, aN, cm, aO, aP, aQ, aR, p, aS, aT, cn, co, ai, aj, aU, aV int32
	var cp, F, G, ak, al, w, aW, aX, aY, aZ, a0, d, a1, a2, H, g int32
	var h, i, cq, l, a3, a4, a5, u, a6, a7, am, e, I, a8, cr, cs int32
	var a9, ba, bb, bc, an, ct, bd, cu, ao, J, K, be, L, x, j, q int32
	var n, cv, cw, bf, cx, ap, bg, aq, bh, ar, bi, N, as, bj, cy, cz int32
	var cA, bk, bl, y, bm, bn, bo, bp, cB, cC, f, bq, br, cD, cE, cF int32
	var cG, bs, bt, bu, bv, bw, bx, by, bz, at, bA, bB, bC, bD, bE, bF int32
	var bG, bH, z, A, O, P, Q, R, bI, bJ, S, T, U, V, W, bK int32
	var bL, bM, bN, bO, bP, X, bQ, bR, bS, au, av, aw, ax, Y, Z, aa int32
	var ab, bT, bU, r, s, t, bV, bW, bX, bY, ac, bZ, b0, B int32
	var cH int64
	_, _, _ = b7, cc, cj
	ay = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	b2 = m.G1
	cH = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	if l3 == ay {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 11214
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E + 102944
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, E+102398, b+16)
	a = m.M
a:
	aK = m.G1
	Fn4423(m, aK+11207, 1375, aK+2220)
	a = m.M
	B = 0
c:
	m.G0 = b + 96
	return B
d:
	if t == 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		B = s
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		B = s
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		B = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = s
	goto c
t:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		r = Y
		s = Z
		t = aa
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		r = Y
		s = Z
		t = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = Y
	s = Z
	t = aa
	goto d
u:
	if ax == 0 {
		r = au
		s = av
		t = aw
		goto d
	}
	Y = au
	Z = av
	aa = aw
	ab = ax
	goto t
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	bS = m.G1
	Fn4423(m, bS+11207, bN, bS+2220)
	a = m.M
	au = bM
	av = 0
	aw = bO
	ax = bP
	goto u
w:
	cg = m.G5
	if c != cg {
		goto O
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL + 16104
	ch = m.G4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, aL+102649, b)
	a = m.M
P:
	aW = 0
	aX = 1376
Q:
	aY = 0
	S = aW
	T = aY
	U = aY
	V = aX
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	bM = T
	bN = V
	bO = U
	bP = S
	goto v
R:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto x
	}
	cd = m.G17
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aG, ce)
	a = m.M
	if cf != 0 {
		goto S
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = aH
T:
	aJ = 0
	bM = aI
	bN = 1376
	bO = aJ
	bP = aJ
	goto v
U:
	if o == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	aC = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[66])))
	ag = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[81])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ag, b9)
	a = m.M
	if v == af {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	c = v
	goto w
r:
	if l2 != 1 {
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	k = D
	goto l
s:
	b3 = m.G1
	aA = 0
	b4 = Fn4566(m, l3, l1+l2<<2, b+72, b+68, l2, ad, b3+11214, aA)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b4 < aA {
		goto U
	}
	if l2 != 0 {
		k = o
		goto l
	}
	if o != 0 {
		k = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 11214
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 102944
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, C+102398, b+48)
	a = m.M
	goto a
M:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto s
x:
	ah = Fn4447(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	if ah != 0 {
		c = ah
		goto w
	}
	aI = 0
	goto T
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	g = H
	h = H
	i = H
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cq = Fn4668(m, d, aZ, b+92, b+84, b+88, a0)
	a = m.M
	switch cq + 1 {
	case 0:
		O = g
		P = h
		Q = i
		R = 1376
		goto A
	case 1:
		goto Y
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == a5 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	am = 0
	e = Fn4626(m, u, am, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	I = 1377
	if e == am {
		z = h
		A = I
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G12
	if a8 == cr {
		goto Z
	}
	cs = m.G29
	if a8 != cs {
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		L = a9
		x = a9
		goto p
	}
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	bc = 0
	ao = bb
	J = bc
	K = bc
ab:
	if 1073741823 < ao {
		L = J
		x = K
		goto p
	}
	be = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		L = J
		x = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = J
	x = K
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = h
	q = L
ac:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x != 0 {
		goto ad
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = m.G12
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cv != cw {
		goto ae
	}
	if bf <= q {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(cx+q<<2)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bg < 1073741824 {
		ar = ap
		bi = bg
		goto B
	}
	N = ap
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	y = N
	bm = q + 1
af:
	if j == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	f = m.Env.PyObject_VectorcallMethod(m, cC, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	cD = m.G23
	if f == cD {
		goto F
	}
	cE = m.G24
	if f == cE {
		goto F
	}
	cF = m.G5
	if f != cF {
		goto ah
	}
F:
	cG = m.G23
	bt = base.B2i32(f == cG)
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	if bt == bw {
		j = y
		q = bm
		goto ac
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bx + 1
aj:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Y = y
	Z = l
	aa = u
	ab = l
	goto t
J:
	aZ = 0
	a0 = aR
	d = p
	goto y
O:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G9
	cl = m.G1
	if aM == ck {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[83])))
	cm = m.G33
	if aM != cm {
		goto al
	}
ak:
	aO = m.Env.PyDict_Size(m, c)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto am
	}
	ak = aO
	al = 1
	w = c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	if w != 0 {
		aZ = ak
		a0 = al
		d = w
		goto y
	}
	goto P
al:
	if aN == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aR = 0
	p = m.Env.PyObject_VectorcallMethod(m, aN, b+72, int32(-2147483647), aR)
	a = m.M
	if p != 0 {
		goto ao
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aW = aS
	aX = 1376
	goto Q
am:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + aQ
	ak = aO
	al = aQ
	w = c
	goto K
f:
	ak = F
	al = 0
	w = G
	goto K
an:
	cp = m.Env.PyObject_GetIter(m, c)
	a = m.M
	F = 0
	G = cp
	goto f
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cn = m.G29
	if aT == cn {
		goto J
	}
	co = m.G12
	if aT == co {
		goto J
	}
	ai = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aj = 0
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		F = aj
		G = ai
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		F = aj
		G = ai
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	F = aj
	G = ai
	goto f
A:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		S = O
		T = P
		U = Q
		V = R
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		S = O
		T = P
		U = Q
		V = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = O
	T = P
	U = Q
	V = R
	goto j
b:
	O = l
	P = z
	Q = u
	R = A
	goto A
E:
	z = y
	A = 1378
	goto b
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		bH = bE
		goto ap
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	bH = bG
ap:
	au = h
	av = bH
	aw = i
	ax = g
	goto u
aa:
	an = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	if an == 0 {
		z = h
		A = I
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	if bd == 0 {
		z = h
		A = I
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = cu
	J = -1
	K = bd
	goto ab
e:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		g = l
		h = j
		i = u
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		g = l
		h = j
		i = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
	h = j
	i = u
	goto m
ad:
	as = m.T0[x].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as != 0 {
		y = as
		bm = q
		goto af
	}
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto e
	}
	cy = m.G30
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = Fn4467(m, bj, cz)
	a = m.M
	if cA == 0 {
		z = j
		A = I
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bi + 1
	N = ar
	goto C
ae:
	if bf <= q {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n+q<<2+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bh {
		N = aq
		goto C
	}
	ar = aq
	bi = bh
	goto B
ah:
	bs = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bs < 0 {
		goto E
	}
	bt = bs
	goto ai
}
func Fn5392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aY, b, aZ, D, E, T, a0, a1, l, x, a2, a3, a4, y, U int32
	var i, a5, V, a6, W, a7, z, a8, a9, ba, X, Y, bb, n, Z, aa int32
	var bc, ab, ac, ad, bd, ae, be, af, bf, bg, f, ag, ah, ai, bh, bi int32
	var aj, c, ak, F, al, am, an, ao, ap, aq, ar, bj, bk, bl, bm, as int32
	var at, au, bn, G, av, bo, bp, d, bq, br, aw, ax, ay, H, az, I int32
	var aA, e, bs, bt, o, bu, bv, p, J, bw, aB, K, aC, aD, aE, aF int32
	var q, bx, aG, L, N, O, by, bz, P, aH, aI, aJ, aK, aL, aM, A int32
	var B, aN, bA, bB, r, bC, aO, aP, bD, bE, j, aQ, k, aR, aS, s int32
	var Q, R, t, u, aT, aU, h, g, C, aV, aW, aX, v, w int32
	var bF int64
	_, _ = a4, ba
	S = 0
	aY = m.G0
	b = aY - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	aZ = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == S {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 5842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 102944
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, z+102398, b)
	a = m.M
b:
	aX = m.G1
	Fn5247(m, aX+5814, 45, aX+1550)
	a = m.M
	v = 0
	w = b
e:
	m.G0 = w + 64
	return v
o:
	if n != 0 {
		goto A
	}
	A = 0
	B = 47
g:
	aN = m.G1
	Fn5247(m, aN+5814, B, aN+1550)
	a = m.M
	Q = 0
	R = A
B:
	if R == 0 {
		h = Q
		g = b
		goto c
	}
	t = Q
	u = R
p:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		h = t
		g = b
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		h = t
		g = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	g = b
c:
	C = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if C == 0 {
		v = h
		w = g
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		v = h
		w = g
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		v = h
		w = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = h
	w = g
	goto e
C:
	bb = m.Env.PyObject_GetAttr(m, i, V)
	a = m.M
	n = bb
	goto o
D:
	if l == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[85])))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto C
	}
	a7 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, i, V)
	a = m.M
	n = a7
	goto o
m:
	if l2 != 1 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	i = y
	goto h
n:
	a0 = m.G1
	a1 = Fn5387(m, l3, l1+l2<<2, b+56, b+52, l2, D, a0+5842)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 < 0 {
		goto D
	}
	if l2 != 0 {
		i = l
		goto h
	}
	if l != 0 {
		i = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 5842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 102944
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, x+102398, b+32)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto n
f:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	if s == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	Q = k
	R = c
	goto B
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		k = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
	k = j
	goto f
r:
	bE = m.G24
	j = bE
	goto d
s:
	bD = m.G23
	if aP < 1 {
		j = bD
		goto d
	}
	goto r
j:
	bC = m.G23
	if r == 0 {
		j = bC
		goto d
	}
	if p&2 != 0 {
		goto G
	}
	aO = r
H:
	aP = aO
	goto s
I:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	r = bA - bB
	goto j
A:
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
	bc = m.G5
	if n != bc {
		goto J
	}
	ab = m.G23
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		h = ab
		g = b
		goto c
	}
	ad = m.G23
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	h = ad
	g = b
	goto c
J:
	bd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[85])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if af == 0 {
		goto K
	}
	bf = m.T0[af].(func(*base.Module, int32, int32) int32)(m, i, ae)
	a = m.M
	f = bf
L:
	ag = 49
	if f != 0 {
		goto M
	}
	A = 0
	B = ag
	goto g
K:
	bg = m.Env.PyObject_GetAttr(m, i, ae)
	a = m.M
	f = bg
	goto L
M:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
N:
	ai = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aj = 0
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto k
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		am = F
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto k
	}
	am = al
O:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if c == 0 {
		A = aj
		B = ag
		goto g
	}
	ao = m.Env.PyObject_Size(m, c)
	a = m.M
	if ao == -1 {
		goto a
	}
	if ao < 6 {
		goto P
	}
	ap = m.G24
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq <= 1073741823 {
		goto Q
	}
	t = ap
	u = c
	goto p
a:
	A = c
	B = 50
	goto g
P:
	bj = m.G23
	if c == bj {
		goto u
	}
	bk = m.G24
	if c == bk {
		goto u
	}
	bl = m.G5
	if c != bl {
		goto R
	}
u:
	bm = m.G23
	at = base.B2i32(c == bm)
S:
	if at == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	d = c
l:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G25
	if bq != br {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		e = d
		goto V
	}
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	az = d
	I = ax
W:
	if 1073741823 < I {
		goto v
	}
	aA = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	e = az
V:
	bs = m.G5
	bt = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[88])))
	if e == bs {
		goto w
	}
	bu = m.G5
	if o == bu {
		goto w
	}
	bv = m.G23
	if e == o {
		k = bv
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p != J {
		goto X
	}
	q = int32(uint32(p) >> 3)
Y:
	bx = m.G23
	if q == 0 {
		j = bx
		goto d
	}
	if q == 1 {
		goto I
	}
	aG = q<<2 + 8
	L = e + aG
	N = q
	O = o + aG
Z:
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	P = by - bz
	if uint32(N) < 2 {
		r = P
		goto j
	}
	aH = -4
	if P == 0 {
		L = L + aH
		N = N + -1
		O = O + aH
		goto Z
	}
	r = P
	goto j
Q:
	ar = m.G24
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	t = ar
	u = c
	goto p
R:
	as = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if as < 0 {
		goto a
	}
	at = as
	goto S
T:
	bn = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[86])))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		d = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[86])))
	d = bp
	goto l
x:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto a
aa:
	if 1073741823 < H {
		goto a
	}
	aL = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto a
	}
	aM = d
	goto x
U:
	ay = m.Env.PyNumber_Long(m, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		goto aa
	}
	az = ay
	I = H
	goto W
w:
	aI = m.Env.PyObject_RichCompare(m, e, o, int32(1))
	a = m.M
	if aI != 0 {
		k = aI
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK == 0 {
		aM = e
		goto x
	}
	goto a
X:
	bw = m.G23
	aB = 3
	K = p & aB
	aC = J & aB
	if uint32(aC) < uint32(K) {
		j = bw
		goto d
	}
	if uint32(K) < uint32(aC) {
		goto r
	}
	aD = 3
	aE = int32(uint32(p) >> (uint(aD) % 32))
	aF = (aE - int32(uint32(J)>>(uint(aD)%32))) * (1 - K)
	if aF != 0 {
		aP = aF
		goto s
	}
	q = aE
	goto Y
G:
	aO = 0 - r
	goto H
}
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b5, b, b6, ab, ac, aB, ad, b7, b8, q, J, b9, ca, cb, K int32
	var aC, v, aD, j, L, cc, cd, ce, aE, aF, cf, aG, cg, aH, ch, ci int32
	var e, aI, aJ, cj, ck, aK, aL, aM, N, cl, aN, ae, af, aO, cm, O int32
	var ag, P, Q, aP, R, d, w, aQ, r, h, i, cn, co, aR, cp, ah int32
	var aS, ai, aT, aU, aj, ak, aV, aW, cq, cr, cs, al, aX, aY, aZ, a0 int32
	var a1, a2, a3, c, a4, ct, cu, a5, a6, S, a7, cv, a8, am, a9, ba int32
	var x, cw, cx, cy, cz, an, bb, bc, cA, cB, cC, T, bd, ao, be, bf int32
	var bg, ap, y, z, bh, bi, g, bj, bk, cD, aq, s, A, bl, cE, cF int32
	var bm, bn, bo, bp, bq, f, t, br, bs, bt, bu, bv, bw, cG, cH, u int32
	var bx, by, bz, ar, cI, as, cJ, at, bA, bB, U, au, bC, bD, bE, cK int32
	var bF, bG, cL, cM, cN, V, bH, bI, bJ, bK, W, X, Y, Z, B, av int32
	var aw, ax, ay, az, bL, bM, C, D, E, F, G, bN, bO, k, l, n int32
	var o, p, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var H, aa, b3, b4, I int32
	var cO int64
	_, _, _, _, _ = cb, ce, cz, cC, cN
	aA = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	b6 = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	if l3 == aA {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 11753
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 102944
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, L+102398, b+48)
	a = m.M
a:
	b1 = m.G1
	Fn5790(m, b1+11720, 552, b1+1713)
	a = m.M
	I = 0
c:
	m.G0 = b + 112
	return I
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		I = H
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		I = H
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		I = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = H
	goto c
b:
	b2 = m.G1
	Fn5790(m, b2+11720, 553, b2+1713)
	a = m.M
	H = aD
	goto v
P:
	cf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[90])))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aH == 0 {
		goto Q
	}
	ch = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, v, aG)
	a = m.M
	e = ch
R:
	if e != 0 {
		goto S
	}
	aI = 0
	ae = aI
	af = aI
w:
	aO = 0
	k = ae
	l = af
	n = 0
	o = aO
	p = aO
d:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if k == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
T:
	if q == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aD = 0
	j = m.Env.PyList_New(m, aD)
	a = m.M
	if j != 0 {
		goto P
	}
	goto b
t:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	v = K
	goto m
u:
	ad = 0
	b7 = m.G1
	b8 = Fn5908(m, l3, l1+l2<<2, b+104, ad, b+100, l2, ab, b7+11753, ad)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b8 < ad {
		goto T
	}
	if l2 != 0 {
		v = q
		goto m
	}
	if q != 0 {
		v = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 11753
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 102944
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+102398, b+80)
	a = m.M
	goto a
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto u
Q:
	ci = m.Env.PyObject_GetAttr(m, v, aG)
	a = m.M
	e = ci
	goto R
e:
	aQ = 0
	r = R
	h = aQ
	i = aQ
W:
	if w != 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != co {
		goto Y
	}
	if aR <= r {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cp+r<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aS < 1073741824 {
		aU = aS
		aj = ah
		goto y
	}
	ak = ah
z:
	a3 = r + 1
	c = ak
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G29
	if a4 == ct {
		goto aa
	}
	cu = m.G12
	if a4 != cu {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		x = a5
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = cv
ac:
	am = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a9 <= 1073741823 {
		bf = S
		bg = a9
		ap = am
		goto B
	}
	y = S
	z = am
C:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		f = y
		t = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bo = y
		bp = c
		bq = z
		goto D
	}
	f = y
	t = z
g:
	if h == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ad:
	bw = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	u = m.Env.PyObject_VectorcallMethod(m, cH, b+104, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bz = 0
	if u != 0 {
		goto ae
	}
	ar = 0
	B = f
	av = ar
	aw = bz
	ax = ar
	ay = ar
	az = t
F:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	C = av
	D = az
	E = aw
	F = ax
	G = ay
af:
	if D == 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = C
	l = d
	n = E
	o = F
	p = G
	goto d
H:
	if 1073741823 < ag {
		R = O
		d = P
		w = Q
		goto e
	}
	aP = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		R = O
		d = P
		w = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = O
	d = P
	w = Q
	goto e
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	O = -1
	ag = cm
	P = N
	Q = aN
	goto H
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G12
	if aJ == cj {
		goto ah
	}
	ck = m.G29
	if aJ != ck {
		goto ai
	}
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto aj
	}
	R = 0
	d = e
	w = 0
	goto e
ai:
	N = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if N != 0 {
		goto ak
	}
	ae = e
	af = 0
	goto w
aj:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	aM = 0
	O = aM
	ag = aL
	P = e
	Q = aM
	goto H
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+112))
	if aN != 0 {
		goto ag
	}
	ae = e
	af = N
	goto w
p:
	if h == 0 {
		C = W
		D = i
		E = X
		F = Y
		G = Z
		goto af
	}
	B = h
	av = W
	aw = X
	ax = Y
	ay = Z
	az = i
	goto F
I:
	W = 0
	X = bI
	Y = bJ
	Z = bK
	goto p
h:
	bH = 0
	W = c
	X = bH
	Y = bH
	Z = V
	goto p
al:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cK = Fn5917(m)
	a = m.M
	if cK != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	bF = m.G1
	if s != 0 {
		goto an
	}
	bG = 21592
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF + bG
	cL = m.G35
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bF+44210, b+32)
	a = m.M
am:
	bI = s
	bJ = 0
	bK = 0
	goto I
f:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if h == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	H = j
	goto v
X:
	aV = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aV != 0 {
		a3 = r
		c = aV
		goto Z
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto f
	}
	cq = m.G30
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = Fn5825(m, aW, cr)
	a = m.M
	if cs != 0 {
		goto ap
	}
	al = 0
	bI = al
	bJ = al
	bK = al
	goto I
y:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	ak = aj
	goto z
Y:
	if aR <= r {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aT {
		ak = ai
		goto z
	}
	aU = aT
	aj = ai
	goto y
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
L:
	goto al
D:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	f = bo
	t = bq
	goto g
ab:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto aq
	}
	V = 0
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + 1
	y = bf
	z = ap
	goto C
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bd + 1
as:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= be {
		y = T
		z = ao
		goto C
	}
	bf = T
	bg = be
	ap = ao
	goto B
A:
	if x < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cw = m.G1
	cx = m.G35
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, cw+102482, b)
	a = m.M
	V = 0
	goto h
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto ar
	}
	x = ba
	goto A
at:
	an = 0
	if x < an {
		V = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bb = m.G1
	if x == 1 {
		goto au
	}
	bc = 21592
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	cA = m.G35
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, bb+44210, b+16)
	a = m.M
	V = an
	goto h
au:
	bc = 102944
	goto av
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cD)+112))
	s = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if s == 0 {
		bC = 0
		goto L
	}
	A = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if A == 0 {
		bC = 1
		goto L
	}
	bl = 0
	cE = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cF = Fn5914(m, cE, 2)
	a = m.M
	if !(bl <= cF) {
		W = bl
		X = s
		Y = g
		Z = A
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		f = s
		t = A
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		f = s
		t = A
		goto g
	}
	bo = s
	bp = g
	bq = A
	goto D
ae:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cI <= as {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cJ+as<<2))) = u
	U = 0
s:
	au = 0
	if U == au {
		r = a3
		h = f
		i = t
		goto W
	}
	B = f
	av = u
	aw = bz
	ax = au
	ay = au
	az = t
	goto F
aw:
	at = m.Env.PyList_Append(m, j, u)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		U = at
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		U = at
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	U = at
	goto s
an:
	bG = 102944
	goto ao
}
func Fn6036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b5, b, b6, ab, ac, aB, ad, b7, b8, q, J, b9, ca, cb, K int32
	var aC, v, aD, j, L, cc, cd, ce, aE, aF, cf, aG, cg, aH, ch, ci int32
	var e, aI, aJ, cj, ck, aK, aL, aM, N, cl, aN, ae, af, aO, cm, O int32
	var ag, P, Q, aP, R, d, w, aQ, r, h, i, cn, co, aR, cp, ah int32
	var aS, ai, aT, aU, aj, ak, aV, aW, cq, cr, cs, al, aX, aY, aZ, a0 int32
	var a1, a2, a3, c, a4, ct, cu, a5, a6, S, a7, cv, a8, am, a9, ba int32
	var x, cw, cx, cy, cz, an, bb, bc, cA, cB, cC, T, bd, ao, be, ap int32
	var bf, bg, y, z, bh, bi, g, bj, bk, cD, aq, s, A, bl, cE, cF int32
	var bm, bn, bo, bp, bq, f, t, br, bs, bt, bu, bv, bw, cG, cH, u int32
	var bx, by, bz, ar, cI, as, cJ, at, bA, bB, U, au, bC, bD, bE, cK int32
	var bF, bG, cL, cM, cN, V, bH, bI, bJ, bK, W, X, Y, Z, av, aw int32
	var ax, ay, az, B, bL, bM, C, D, E, F, G, bN, bO, k, l, n int32
	var o, p, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var H, aa, b3, b4, I int32
	var cO int64
	_, _, _, _, _ = cb, ce, cz, cC, cN
	aA = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	b6 = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	if l3 == aA {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 18574
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 102944
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, L+102398, b+48)
	a = m.M
a:
	b1 = m.G1
	Fn5790(m, b1+18541, 555, b1+1713)
	a = m.M
	I = 0
c:
	m.G0 = b + 112
	return I
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		I = H
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		I = H
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		I = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = H
	goto c
b:
	b2 = m.G1
	Fn5790(m, b2+18541, 556, b2+1713)
	a = m.M
	H = aD
	goto v
P:
	cf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[90])))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aH == 0 {
		goto Q
	}
	ch = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, v, aG)
	a = m.M
	e = ch
R:
	if e != 0 {
		goto S
	}
	aI = 0
	ae = aI
	af = aI
w:
	aO = 0
	k = ae
	l = af
	n = 0
	o = aO
	p = aO
d:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if k == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
T:
	if q == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aD = 0
	j = m.Env.PyList_New(m, aD)
	a = m.M
	if j != 0 {
		goto P
	}
	goto b
t:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	v = K
	goto m
u:
	ad = 0
	b7 = m.G1
	b8 = Fn5908(m, l3, l1+l2<<2, b+104, ad, b+100, l2, ab, b7+18574, ad)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b8 < ad {
		goto T
	}
	if l2 != 0 {
		v = q
		goto m
	}
	if q != 0 {
		v = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 18574
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 102944
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+102398, b+80)
	a = m.M
	goto a
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto u
Q:
	ci = m.Env.PyObject_GetAttr(m, v, aG)
	a = m.M
	e = ci
	goto R
e:
	aQ = 0
	r = R
	h = aQ
	i = aQ
W:
	if w != 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != co {
		goto Y
	}
	if aR <= r {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cp+r<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aS < 1073741824 {
		aU = aS
		aj = ah
		goto y
	}
	ak = ah
z:
	a3 = r + 1
	c = ak
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G29
	if a4 == ct {
		goto aa
	}
	cu = m.G12
	if a4 != cu {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		x = a5
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = cv
ac:
	am = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a9 <= 1073741823 {
		ap = am
		bf = a9
		bg = S
		goto B
	}
	y = am
	z = S
C:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		f = y
		t = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bo = y
		bp = c
		bq = z
		goto D
	}
	f = y
	t = z
g:
	if i == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ad:
	bw = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	u = m.Env.PyObject_VectorcallMethod(m, cH, b+104, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bz = 0
	if u != 0 {
		goto ae
	}
	ar = 0
	av = f
	aw = ar
	ax = bz
	ay = ar
	az = ar
	B = t
F:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	C = aw
	D = av
	E = ax
	F = ay
	G = az
af:
	if D == 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = C
	l = d
	n = E
	o = F
	p = G
	goto d
H:
	if 1073741823 < ag {
		R = O
		d = P
		w = Q
		goto e
	}
	aP = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		R = O
		d = P
		w = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = O
	d = P
	w = Q
	goto e
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	O = -1
	ag = cm
	P = N
	Q = aN
	goto H
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G12
	if aJ == cj {
		goto ah
	}
	ck = m.G29
	if aJ != ck {
		goto ai
	}
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto aj
	}
	R = 0
	d = e
	w = 0
	goto e
ai:
	N = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if N != 0 {
		goto ak
	}
	ae = e
	af = 0
	goto w
aj:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	aM = 0
	O = aM
	ag = aL
	P = e
	Q = aM
	goto H
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+112))
	if aN != 0 {
		goto ag
	}
	ae = e
	af = N
	goto w
p:
	if i == 0 {
		C = W
		D = h
		E = X
		F = Y
		G = Z
		goto af
	}
	av = h
	aw = W
	ax = X
	ay = Y
	az = Z
	B = i
	goto F
I:
	W = 0
	X = bI
	Y = bJ
	Z = bK
	goto p
h:
	bH = 0
	W = c
	X = bH
	Y = bH
	Z = V
	goto p
al:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cK = Fn5917(m)
	a = m.M
	if cK != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	bF = m.G1
	if s != 0 {
		goto an
	}
	bG = 21592
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF + bG
	cL = m.G35
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bF+44210, b+32)
	a = m.M
am:
	bI = s
	bJ = 0
	bK = 0
	goto I
f:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if i == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	H = j
	goto v
X:
	aV = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aV != 0 {
		a3 = r
		c = aV
		goto Z
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto f
	}
	cq = m.G30
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = Fn5825(m, aW, cr)
	a = m.M
	if cs != 0 {
		goto ap
	}
	al = 0
	bI = al
	bJ = al
	bK = al
	goto I
y:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	ak = aj
	goto z
Y:
	if aR <= r {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aT {
		ak = ai
		goto z
	}
	aU = aT
	aj = ai
	goto y
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
L:
	goto al
D:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	f = bo
	t = bq
	goto g
ab:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto aq
	}
	V = 0
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
	y = ap
	z = bg
	goto C
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bd + 1
as:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= be {
		y = ao
		z = T
		goto C
	}
	ap = ao
	bf = be
	bg = T
	goto B
A:
	if x < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cw = m.G1
	cx = m.G35
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, cw+102482, b)
	a = m.M
	V = 0
	goto h
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto ar
	}
	x = ba
	goto A
at:
	an = 0
	if x < an {
		V = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bb = m.G1
	if x == 1 {
		goto au
	}
	bc = 21592
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	cA = m.G35
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, bb+44210, b+16)
	a = m.M
	V = an
	goto h
au:
	bc = 102944
	goto av
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cD)+112))
	s = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if s == 0 {
		bC = 0
		goto L
	}
	A = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if A == 0 {
		bC = 1
		goto L
	}
	bl = 0
	cE = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cF = Fn5914(m, cE, 2)
	a = m.M
	if !(bl <= cF) {
		W = bl
		X = s
		Y = g
		Z = A
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		f = A
		t = s
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		f = A
		t = s
		goto g
	}
	bo = A
	bp = g
	bq = s
	goto D
ae:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cI <= as {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cJ+as<<2))) = u
	U = 0
s:
	au = 0
	if U == au {
		r = a3
		h = f
		i = t
		goto W
	}
	av = f
	aw = u
	ax = bz
	ay = au
	az = au
	B = t
	goto F
aw:
	at = m.Env.PyList_Append(m, j, u)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		U = at
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		U = at
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	U = at
	goto s
an:
	bG = 102944
	goto ao
}
func Fn7184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bB, b, bC, P, Q, ag, bD, bE, n, C, bF, bG, bH, D, ah int32
	var c, bI, ai, bJ, aj, bK, E, bL, bM, bN, ak, al, bO, r, am, an int32
	var bP, ao, bQ, R, bR, w, ap, aq, bS, bT, bU, ar, g, bV, as, bW int32
	var at, bX, bY, e, au, av, bZ, aw, b0, ax, b1, b2, f, S, ay, b3 int32
	var T, b4, x, az, aA, b5, b6, b7, aB, h, b8, aC, b9, aD, ca, cb int32
	var i, aE, aF, aG, cc, U, cd, y, aH, aI, ce, cf, cg, aJ, j, ch int32
	var aK, ci, aL, cj, ck, d, aM, aN, aO, cl, cm, s, V, aP, aQ, aR int32
	var cn, co, cp, cq, cr, cs, ct, cu, aS, aT, cv, t, u, aU, aV, cw int32
	var cx, W, X, aW, aX, aY, aZ, a0, z, v, a1, l, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, Y, cy, bc, cz, bd, cA, cB, be, F, bf int32
	var cC, bg, cD, bh, cE, cF, Z, bi, aa, bj, G, H, I, J, ab, ac int32
	var ad, bk, bl, K, L, N, bm, bn, o, p, q, bo, bp, bq, br, ae int32
	var bs, bt, bu, k, bv, A, O, bw, bx, by, B int32
	var cG, cH, cI, bz, bA int64
	var cJ float64
	_, _ = bH, bN
	af = 0
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bC = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	if l3 == af {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 29896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 102944
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+102398, b)
	a = m.M
b:
	by = m.G1
	Fn7016(m, by+29856, 206, by+1873)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
o:
	if r != 0 {
		goto J
	}
	k = 208
a:
	bv = m.G1
	Fn7016(m, bv+29856, k, bv+1873)
	a = m.M
	A = 0
K:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		B = A
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		B = A
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		B = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = A
	goto d
L:
	bO = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	r = bO
	goto o
M:
	if n == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
g:
	bI = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[94])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aj == 0 {
		goto L
	}
	bK = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	r = bK
	goto o
m:
	if l2 != 1 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto g
n:
	bD = m.G1
	bE = Fn7148(m, l3, l1+l2<<2, b+64, b+60, l2, P, bD+29896)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bE < 0 {
		goto M
	}
	if l2 != 0 {
		c = n
		goto g
	}
	if n != 0 {
		c = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 29896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, C+102398, b+32)
	a = m.M
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto n
J:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bP = m.G5
	if r != bP {
		goto e
	}
	ao = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[95])))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[96])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if w == 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		g = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ap + 1
	g = w
q:
	bV = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[97])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if at == 0 {
		goto Q
	}
	bX = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	e = bX
R:
	if e == 0 {
		aa = g
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bZ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[98])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ax == 0 {
		goto S
	}
	b1 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	f = b1
T:
	if f != 0 {
		goto U
	}
	S = 0
	K = S
	L = S
	N = S
V:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		o = K
		p = L
		q = N
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		o = K
		p = L
		q = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = K
	p = L
	q = N
i:
	if o == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	ae = 209
	if p == 0 {
		k = ae
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		k = ae
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		k = ae
		goto a
	}
	bu = p
W:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	k = 209
	goto a
t:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if e == 0 {
		o = ab
		p = ac
		q = ad
		goto i
	}
	K = ab
	L = ac
	N = ad
	goto V
f:
	J = G
	ab = H
	ac = 0
	ad = I
	goto t
h:
	bj = 0
	G = aa
	H = bj
	I = bj
	goto f
v:
	G = f
	H = 0
	I = i
	goto f
X:
	if 1073741823 < F {
		k = Y
		goto a
	}
	bi = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		k = Y
		goto a
	}
	bu = l
	goto W
e:
	cC = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[94])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bh == 0 {
		goto Y
	}
	cE = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	Z = cE
Z:
	if Z != 0 {
		A = Z
		goto K
	}
	k = 210
	goto a
P:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto aa
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aq, bT)
	a = m.M
	if bU == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ar = Fn7019(m, R)
	a = m.M
	if ar == 0 {
		goto s
	}
	g = ar
	goto q
Q:
	bY = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	e = bY
	goto R
S:
	b2 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	f = b2
	goto T
U:
	ay = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[96])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b3, T, b4)
	a = m.M
	if x == 0 {
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		h = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
	h = x
w:
	b8 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[99])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aD == 0 {
		goto ac
	}
	ca = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	i = ca
ad:
	if i != 0 {
		goto ae
	}
	G = f
	H = h
	I = 0
	goto f
ab:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto af
	}
	b5 = m.G17
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aA, b6)
	a = m.M
	if b7 == 0 {
		aa = f
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aB = Fn7019(m, T)
	a = m.M
	if aB == 0 {
		aa = f
		goto h
	}
	h = aB
	goto w
ac:
	cb = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	i = cb
	goto ad
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aG = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[95])))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[96])))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cc, U, cd)
	a = m.M
	if y == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		j = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
	j = y
y:
	ch = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[100])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aL == 0 {
		goto ah
	}
	cj = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, j, aK)
	a = m.M
	d = cj
ai:
	if d == 0 {
		G = f
		H = j
		I = i
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = m.G25
	cm = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[101])))
	if aO != cl {
		goto aj
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V&1 == 0 {
		goto ak
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		u = s
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aP + 1
	u = s
A:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G28
	if cw == cx {
		goto al
	}
	a0 = b + 64 | 4
	z = e
	v = 0
	a1 = -2147483645
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	l = Fn7014(m, z, a0, a1)
	a = m.M
	if v == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	Y = 209
	if l == 0 {
		k = Y
		goto a
	}
	cy = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[94])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bd == 0 {
		goto an
	}
	cA = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, c, bc, l)
	a = m.M
	be = cA
ao:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if be < 0 {
		goto X
	}
	if 1073741823 < F {
		goto e
	}
	bf = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
ag:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ap
	}
	ce = m.G17
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aI, cf)
	a = m.M
	if cg == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aJ = Fn7019(m, U)
	a = m.M
	if aJ == 0 {
		goto v
	}
	j = aJ
	goto y
ah:
	ck = m.Env.PyObject_GetAttr(m, j, aK)
	a = m.M
	d = ck
	goto ai
c:
	if t != 0 {
		u = t
		goto A
	}
	J = f
	ab = 0
	ac = d
	ad = i
	goto t
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aQ != 0 {
		goto ar
	}
	aT = aS
as:
	cv = m.Env.PyLong_FromLong(m, aT+16)
	a = m.M
	t = cv
	goto c
aj:
	cs = m.G22
	if aO != cs {
		goto at
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ct = m.Env.PyFloat_FromDouble(m, base.F64_add(cJ, float64(16)))
	a = m.M
	t = ct
	goto c
ak:
	aQ = V & 2
	aR = int32(uint32(V) >> 3)
	if aR == 1 {
		goto aq
	}
	if aR != 2 {
		goto au
	}
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bz = cH<<30 | cI
	if aQ != 0 {
		goto av
	}
	bA = bz
aw:
	cn = m.Env.PyLong_FromLongLong(m, bA+16)
	a = m.M
	t = cn
	goto c
au:
	co = m.G25
	cp = *(*int32)(unsafe.Add(a, uint32(co)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, s, d)
	a = m.M
	t = cr
	goto c
av:
	bA = 0 - bz
	goto aw
at:
	cu = m.Env.PyNumber_Add(m, s, d)
	a = m.M
	t = cu
	goto c
ar:
	aT = 0 - aS
	goto as
al:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	a0 = b + 64
	z = W
	v = X
	a1 = 4
	goto am
an:
	cB = m.Env.PyObject_SetAttr(m, c, bc, l)
	a = m.M
	be = cB
	goto ao
Y:
	cF = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	Z = cF
	goto Z
}
func Fn7676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	cn = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	bv = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	aq = k + 4913
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 2 {
		goto E
	}
	ar = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, k+102398, b)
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
	Fn7453(m, bn+73375, 218, bn+996)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21592
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+102398, b+32)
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
	m.Env.PyErr_SetString(m, bB, bz+42410)
	a = m.M
	d = 219
a:
	a5 = m.G1
	Fn7453(m, a5+73375, d, a5+996)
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
	bs = Fn7638(m, l3, l1+l2<<2, b+64, R, b+96, l2, L, br+78734, R)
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
	aq = k + 5666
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
	y = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[105])))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[106])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[107])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[108])))
	if bK == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bL = m.G9
	bM = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[109])))
	if aH == bL {
		goto ad
	}
	bN = m.G33
	if aH != bN {
		goto ae
	}
ad:
	bO = Fn7650(m, x, aI)
	a = m.M
	f = bO
af:
	l = 220
	if f == 0 {
		d = l
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[110])))
	aJ = Fn7651(m, f, bR)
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
	bS = m.G44
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aL = 0
	Fn7503(m, bT, aL, aL)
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
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[111])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[112])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[113])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if aT == 0 {
		goto an
	}
	b4 = m.G24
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
	b6 = m.G24
	b7 = m.Env.PyObject_SetAttr(m, c, aS, b6)
	a = m.M
	aU = b7
	goto ao
ap:
	b8 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[114])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aW == 0 {
		goto aq
	}
	ca = m.G24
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
	cc = m.G24
	cd = m.Env.PyObject_SetAttr(m, c, aV, cc)
	a = m.M
	aX = cd
	goto ar
as:
	ce = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[115])))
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
func Fn8979(m *base.Module) int32 {
	a := m.M
	var ag, b, C, c, w, ah, ai, aj, ak, D, x, al, am, an, ao, E int32
	var s, ap, aq, ar, as, at, au, F, o, av, aw, ax, ay, az, aA, aB int32
	var G, y, aC, aD, aE, aF, aG, H, f, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, I, t, aS, aT, aU, aV, aW, aX, J, h, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, K, i, a8, a9, ba, bb, L, bc int32
	var bd, be, bf, N, j, bg, bh, bi, bj, O, bk, bl, bm, bn, P, u int32
	var bo, bp, bq, br, bs, bt, Q, p, bu, bv, bw, bx, by, bz, R, k int32
	var bA, bB, bC, bD, bE, bF, bG, bH, S, g, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, T, d, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, U, l, cd, ce, cf int32
	var cg, ch, ci, cj, ck, V, n, cl, cm, cn, co, cp, cq, cr, cs, W int32
	var q, ct, cu, cv, cw, cx, cy, cz, X, r, cA, cB, cC, cD, cE, cF int32
	var cG, Y, v, cH, cI, cJ, cK, cL, cM, Z, e, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, aa, ab, ac, A, ad, B, ae, af int32
	var z int32
	var c0, c1, c2 int64
	ag = m.G0
	b = ag - 160
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = C
		goto b
	}
	w = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	ah = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	D = Fn8997(m, b+92, b+96, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121]))) = D
	if D == 0 {
		goto a
	}
	x = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	al = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[118])))
	an = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[119])))
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123])))
	E = Fn8997(m, b+88, b+96, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128])))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	F = Fn8997(m, b+84, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	G = Fn8997(m, b+80, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137]))) = G
	if G == 0 {
		goto a
	}
	y = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	H = Fn8997(m, b+76, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	I = Fn8997(m, b+72, b+96, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = I
	if I == 0 {
		goto a
	}
	t = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155])))
	J = Fn8997(m, b+68, b+96, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[156]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	K = Fn8997(m, b+64, b+96, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	N = Fn8997(m, b+60, b+96, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	P = Fn8997(m, b+56, b+96, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = P
	if P == 0 {
		goto a
	}
	u = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[177])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	Q = Fn8997(m, b+52, b+96, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	c2 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[118])))
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	R = Fn8997(m, b+48, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	S = Fn8997(m, b+44, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191]))) = S
	if S == 0 {
		goto a
	}
	g = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	T = Fn8997(m, b+40, b+96, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = T
	if T == 0 {
		goto a
	}
	d = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	U = Fn8997(m, b+36, b+96, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211]))) = U
	if U == 0 {
		goto a
	}
	l = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	V = Fn8997(m, b+32, b+96, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216]))) = V
	if V == 0 {
		goto a
	}
	n = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[218])))
	cs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[219])))
	W = Fn8997(m, b+28, b+96, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[220]))) = W
	if W == 0 {
		goto a
	}
	q = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224])))
	X = Fn8997(m, b+24, b+96, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[227])))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[228])))
	Y = Fn8997(m, b+20, b+96, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[229]))) = Y
	if Y == 0 {
		goto a
	}
	v = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	Z = Fn8997(m, b+16, b+96, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233]))) = Z
	if Z == 0 {
		goto a
	}
	e = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	aa = Fn8997(m, b+12, b+96, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		z = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	A = 0
	if ac == A {
		af = A
		goto c
	}
	z = A
b:
	m.G0 = b + 160
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		z = C
		goto b
	}
	B = -1
	ae = ad + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		z = B
		goto b
	}
	af = B
	goto c
}
func Fn9230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bA, e, ai, bB, V, bC, x, aj, ak, bD, bE, bF, al, h, bG, am int32
	var bH, an, bI, bJ, d, ao, ap, aq, bK, y, bL, bM, W, bN, bO, bP int32
	var bQ, i, bR, bS, bT, bU, bV, X, ar, as, z, at, au, av, bW, bX int32
	var R, bY, bZ, A, aw, ax, ay, b0, Y, b1, B, az, aA, b2, b3, b4 int32
	var aB, aC, aD, aE, j, b5, b6, Z, aa, aF, aG, aH, aI, C, aJ, v int32
	var aK, aL, b, aM, aN, aO, aP, aQ, b7, b8, aR, b9, ca, cb, k, aS int32
	var cc, ab, cd, D, aT, aU, ce, cf, cg, aV, p, aW, S, ch, ci, aX int32
	var aY, q, aZ, a0, c, a1, a2, a3, a4, cj, ck, cl, cm, a5, a6, a7 int32
	var r, a8, a9, cn, co, ba, cp, cq, cr, l, bb, cs, ac, ct, E, bc int32
	var bd, cu, cv, cw, be, s, bf, T, cx, cy, bg, bh, t, bi, bj, n int32
	var bk, bl, bm, bn, F, bo, bp, o, bq, ad, ae, af, ag, w, G, H int32
	var I, J, br, bs, K, L, N, O, bt, bu, P, u, U, bv, bw, bx int32
	var ah, f, g, by, bz, Q int32
	bA = m.G0
	e = bA - 16
	m.G0 = e
	ai = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[241])))
	V = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[242])))
	bC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bB, V, bC)
	a = m.M
	if x == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		h = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
	h = x
k:
	bG = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[243])))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if an == 0 {
		goto O
	}
	bI = m.T0[an].(func(*base.Module, int32, int32) int32)(m, h, am)
	a = m.M
	d = bI
P:
	if d != 0 {
		goto Q
	}
	ao = 0
	ad = h
	ae = ao
	af = ao
	ag = 368
l:
	w = ad
	G = ae
	H = af
	I = ag
	J = 0
f:
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if J == 0 {
		P = G
		u = H
		U = I
		goto g
	}
	K = G
	L = H
	N = I
	O = J
n:
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		P = K
		u = L
		U = N
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		P = K
		u = L
		U = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = K
	u = L
	U = N
g:
	if u == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	bx = m.G1
	Fn9135(m, bx+65633, U, bx+2760)
	a = m.M
	ah = 0
	if P == ah {
		Q = ah
		goto c
	}
	f = ah
	g = P
a:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		Q = f
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		Q = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	Q = f
c:
	m.G0 = e + 16
	return Q
o:
	Q = 0
	goto c
b:
	bq = m.G1
	Fn9135(m, bq+65633, o, bq+2760)
	a = m.M
	goto o
N:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto p
	}
	bD = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ak, bE)
	a = m.M
	if bF != 0 {
		goto R
	}
	o = 368
	goto b
p:
	al = Fn9137(m, V)
	a = m.M
	if al != 0 {
		h = al
		goto k
	}
	o = 368
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
O:
	bJ = m.Env.PyObject_GetAttr(m, h, am)
	a = m.M
	d = bJ
	goto P
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bK = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[244])))
	bL = m.G5
	if y != bL {
		goto S
	}
	bM = m.G5
	if d != bM {
		goto d
	}
	z = 0
e:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if z == 0 {
		goto T
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bX
	R = 369
	bY = m.G60
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	A = Fn9127(m, bZ, e+12, -2147483647)
	a = m.M
	if A == av {
		o = R
		goto b
	}
	Fn9208(m, A, 0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		o = R
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		o = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = R
	goto b
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G28
	if b5 == b6 {
		goto U
	}
	C = j
	aJ = e + 12
	v = 0
	aK = -2147483648
V:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	b = Fn9127(m, C, aJ, aK)
	a = m.M
	if v == aL {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	if b != 0 {
		goto W
	}
	o = 371
	goto b
t:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = m.G1
	Fn9135(m, aE+65633, 368, aE+2760)
	a = m.M
	goto o
d:
	i = m.Env.PyObject_RichCompare(m, d, y, int32(3))
	a = m.M
	if i == 0 {
		goto t
	}
	bR = m.G23
	if i == bR {
		goto v
	}
	bS = m.G24
	if i == bS {
		goto v
	}
	bT = m.G5
	if i != bT {
		goto X
	}
v:
	bU = m.G23
	X = base.B2i32(i == bU)
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if X < 0 {
		goto t
	}
	z = X
	goto e
S:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G22
	if W == bN {
		goto d
	}
	bO = m.G25
	if W != bO {
		goto Z
	}
	if d != y {
		goto d
	}
	z = 0
	goto e
Z:
	bP = m.G11
	if W != bP {
		goto d
	}
	if d == y {
		z = 0
		goto e
	}
	bQ = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(bQ == 0)
	goto e
X:
	bV = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	X = bV
	goto Y
T:
	ay = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[241])))
	Y = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[246])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b0, Y, b1)
	a = m.M
	if B == 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		j = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
	j = B
	goto i
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aA, b3)
	a = m.M
	if b4 != 0 {
		goto ab
	}
	o = 371
	goto b
x:
	aB = Fn9137(m, Y)
	a = m.M
	if aB != 0 {
		j = aB
		goto i
	}
	o = 371
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF + 1
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	C = Z
	aJ = e + 8
	v = aa
	aK = 1
	goto V
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = m.G9
	b8 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[247])))
	if aQ == b7 {
		goto ae
	}
	b9 = m.G33
	if aQ != b9 {
		goto af
	}
ae:
	ca = Fn9125(m, b, aR)
	a = m.M
	k = ca
ag:
	if k != 0 {
		goto ah
	}
	bo = 373
ai:
	bp = m.G1
	Fn9135(m, bp+65633, bo, bp+2760)
	a = m.M
	f = 0
	g = b
	goto a
af:
	cb = m.Env.PyObject_GetItem(m, b, aR)
	a = m.M
	k = cb
	goto ag
ah:
	aS = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[241])))
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[248])))
	cd = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ab, cd)
	a = m.M
	if D == 0 {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		p = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aT + 1
	p = D
z:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[249])))
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[250])))
	ci = m.Env.PyObject_GetOptionalAttr(m, p, ch, e+8)
	a = m.M
	if ci != 0 {
		goto ak
	}
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		q = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
	q = S
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	c = Fn9231(m, k, q)
	a = m.M
	if c != 0 {
		goto al
	}
	K = b
	L = q
	N = 373
	O = k
	goto n
C:
	K = b
	L = 0
	N = 373
	O = k
	goto n
aj:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto am
	}
	ce = m.G17
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aU, cf)
	a = m.M
	if cg == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aV = Fn9137(m, ab)
	a = m.M
	if aV == 0 {
		goto C
	}
	p = aV
	goto z
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aY != 0 {
		q = aY
		goto A
	}
	w = p
	G = b
	H = 0
	I = 373
	J = k
	goto f
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	cj = m.G23
	if c == cj {
		goto F
	}
	ck = m.G24
	if c == ck {
		goto F
	}
	cl = m.G5
	if c != cl {
		goto an
	}
F:
	cm = m.G23
	a7 = base.B2i32(c == cm)
ao:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7 != 0 {
		goto ap
	}
	if 1073741823 < r {
		goto G
	}
	a8 = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = m.G9
	co = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[251])))
	if a9 == cn {
		goto aq
	}
	cp = m.G33
	if a9 != cp {
		goto ar
	}
aq:
	cq = Fn9125(m, b, ba)
	a = m.M
	l = cq
as:
	if l != 0 {
		goto at
	}
	bo = 374
	goto ai
an:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a5 <= a6 {
		a7 = a6
		goto ao
	}
	ad = c
	ae = b
	af = a5
	ag = 373
	goto l
ar:
	cr = m.Env.PyObject_GetItem(m, b, ba)
	a = m.M
	l = cr
	goto as
ap:
	if 1073741823 < r {
		f = c
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		f = c
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		f = c
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	g = b
	goto a
at:
	bb = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[241])))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[248])))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ac, ct)
	a = m.M
	if E == 0 {
		goto au
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		s = E
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	s = E
H:
	bf = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[249])))
	cx = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[252])))
	cy = m.Env.PyObject_GetOptionalAttr(m, s, cx, e+8)
	a = m.M
	if cy != 0 {
		goto av
	}
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		t = T
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bg + 1
	t = T
I:
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	n = Fn9231(m, l, t)
	a = m.M
	if n != 0 {
		goto aw
	}
	w = l
	G = b
	H = 0
	I = 374
	J = t
	goto f
K:
	ad = l
	ae = b
	af = 0
	ag = 374
	goto l
au:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto ax
	}
	cu = m.G17
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, bd, cv)
	a = m.M
	if cw == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	be = Fn9137(m, ac)
	a = m.M
	if be == 0 {
		goto K
	}
	s = be
	goto H
av:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bh != 0 {
		t = bh
		goto I
	}
	w = l
	G = b
	H = s
	I = 374
	J = 0
	goto f
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(F <= 1073741823) {
		f = n
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
	if F == 1073741823 {
		f = n
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		f = n
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = n
	g = b
	goto a
}
func Fn9442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, Z, bs, w, aa, H, ab, I, ac, bt, bu, J, ad, K, ae int32
	var x, bv, bw, bx, by, bz, af, L, N, ag, bA, ah, ai, O, i, j int32
	var bB, bC, bD, bE, aj, bF, ak, bG, al, am, bH, P, bI, o, an, ao int32
	var bJ, bK, bL, ap, bM, Q, bN, p, aq, ar, bO, bP, bQ, as, e, bR int32
	var bS, R, S, at, au, av, aw, k, q, ax, ay, y, az, aA, aB, aC int32
	var aD, aE, aF, bT, T, bU, r, aG, aH, bV, bW, bX, aI, d, bY, aJ int32
	var bZ, aK, b0, b1, f, z, aL, b2, b3, U, V, aM, aN, aO, aP, s int32
	var aQ, l, aR, b4, b5, A, aS, aT, aU, aV, aW, aX, aY, aZ, a0, W int32
	var a1, g, b6, b7, X, Y, a2, a3, a4, a5, n, t, a6, a7, B, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, c, bh, h, C, bi, bj, D, bk int32
	var bl, u, E, b8, b9, ca, F, bm, bn, G, bo, bp, bq, v int32
	var cb int64
	_, _ = bx, ca
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	cb = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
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
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto n
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 65284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21592
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, x+102398, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bq = m.G1
	Fn9284(m, bq+65275, 296, bq+2460)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 65284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21592
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, E+102398, b+32)
	a = m.M
	goto c
I:
	u = i + 2
	goto b
J:
	u = i + 3
	goto b
f:
	bF = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bG = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[255])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak != bF {
		goto K
	}
	bH = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[256])))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, al, P, bI)
	a = m.M
	if o == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		g = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	g = o
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G28
	if b6 == b7 {
		goto M
	}
	n = 0
	t = g
	a6 = b + 68
	a7 = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	B = Fn9278(m, t, a6, a7)
	a = m.M
	if n == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if B != 0 {
		goto O
	}
	c = 299
a:
	bh = m.G1
	Fn9284(m, bh+65275, c, bh+2460)
	a = m.M
	h = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = h
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		v = h
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		v = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = h
	goto e
q:
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto P
	}
	L = l2
	N = b + 56 + l2<<2
	ag = af
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if bA == 0 {
		u = L
		goto b
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto Q
	}
	O = ah
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = O
	j = b + 56 + O<<2
R:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if bB == 0 {
		u = i
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bC != 0 {
		goto S
	}
	u = i + 1
	goto b
F:
	by = m.G1
	bz = Fn9409(m, l3, aa, b+64, b+56, l2, w, by+65284)
	a = m.M
	if bz < 0 {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto f
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bt = m.G1
	bu = Fn9409(m, l3, aa, b+64, b+56, l2, w, bt+65284)
	a = m.M
	if bu < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto n
S:
	bD = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bD == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bE == 0 {
		goto J
	}
	aj = i + 4
	if aj != 2 {
		i = aj
		j = j + 16
		goto R
	}
	goto f
K:
	bM = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[257])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, al, Q, bN)
	a = m.M
	if p == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		e = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
	e = p
r:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G28
	if bR == bS {
		goto Y
	}
	k = 0
	q = e
	ax = b + 68
	ay = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	y = Fn9278(m, q, ax, ay)
	a = m.M
	if k == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if y != 0 {
		goto aa
	}
	c = 301
	goto a
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto t
	}
	bJ = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ao, bK)
	a = m.M
	if bL != 0 {
		goto ab
	}
	c = 299
	goto a
t:
	ap = Fn9297(m, P)
	a = m.M
	if ap != 0 {
		g = ap
		goto o
	}
	c = 299
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto u
	}
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, ar, bP)
	a = m.M
	if bQ != 0 {
		goto ac
	}
	c = 301
	goto a
u:
	as = Fn9297(m, Q)
	a = m.M
	if as != 0 {
		e = as
		goto r
	}
	c = 301
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Y:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	k = S
	q = R
	ax = b + 64
	ay = 2
	goto Z
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aF = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[255])))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[258])))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bT, T, bU)
	a = m.M
	if r == 0 {
		goto af
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		d = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aG + 1
	d = r
x:
	bY = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[259])))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aK == 0 {
		goto ag
	}
	b0 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	f = b0
ah:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto ai
	}
	if 1073741823 < z {
		goto y
	}
	aL = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = m.G28
	if b2 == b3 {
		goto aj
	}
	s = f
	aQ = b + 68
	l = 0
	aR = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	A = Fn9278(m, s, aQ, aR)
	a = m.M
	if l == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if A != 0 {
		goto al
	}
	c = 302
	goto a
af:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto A
	}
	bV = m.G17
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aH, bW)
	a = m.M
	if bX != 0 {
		goto am
	}
	c = 302
	goto a
A:
	aI = Fn9297(m, T)
	a = m.M
	if aI != 0 {
		d = aI
		goto x
	}
	c = 302
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ag:
	b1 = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	f = b1
	goto ah
ai:
	W = 302
	if 1073741823 < z {
		c = W
		goto a
	}
	a1 = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = W
	goto a
aj:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	s = U
	aQ = b + 64
	l = V
	aR = 3
	goto ak
al:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		h = aY
		goto g
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	h = a0
	goto g
M:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 1
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a3 + 1
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	n = Y
	t = X
	a6 = b + 64
	a7 = 2
	goto N
O:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		h = be
		goto g
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	h = bg
	goto g
}
func Fn9527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, bz, b, J, K, L, ah, N, ai, O, aj, P, ak, Q, al, bA int32
	var bB, am, bC, an, bD, ao, l, ap, bE, aq, bF, ar, n, bG, R, bH int32
	var S, bI, t, as, at, u, au, T, U, V, av, W, aw, X, ax, bJ int32
	var ay, bK, az, Y, bL, aA, bM, aB, o, bN, aC, aD, bO, bP, bQ, c int32
	var i, bR, bS, bT, g, bU, bV, bW, aE, aF, Z, aG, aH, bX, h, aI int32
	var bY, bZ, v, aJ, aK, aL, aM, aN, aO, aP, b0, aa, b1, p, aQ, aR int32
	var b2, b3, b4, aS, d, b5, aT, b6, aU, b7, b8, e, ab, aV, b9, ca int32
	var ac, ad, aW, aX, aY, aZ, j, a0, q, a1, cb, cc, w, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, ae, af, x, bb, f, bc, k, y, bd, be int32
	var z, bf, bg, A, bh, bi, B, bj, bk, C, bl, bm, ag, D, cd, ce int32
	var cf, E, bn, bo, F, bp, bq, G, br, bs, H, bt, bu, I, bv, bw int32
	var bx, r int32
	var by, cg, ch, ci int64
	_, _, _ = bN, bQ, cf
	s = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	J = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == s {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto f
	}
	if K == 0 {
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
		goto v
	case 4:
		goto w
	case 5:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 33750
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	bN = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto L
	}
	aC = o + 4913
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 3 {
		goto N
	}
	aD = 5
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, o+102398, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn9284(m, bx+33722, 1037, bx+2460)
	a = m.M
	r = 0
d:
	m.G0 = b + 128
	return r
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 33750
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21592
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, D+102398, b+32)
	a = m.M
	goto f
b:
	bR = m.G23
	bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c == bR {
		goto x
	}
	bU = m.G24
	if c == bU {
		goto x
	}
	bV = m.G5
	if c != bV {
		goto P
	}
x:
	bW = m.G23
	aF = base.B2i32(c == bW)
Q:
	if aF == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		aH = Z
		goto R
	}
	aG = Z + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	aH = aG
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bX = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[264])))
	if h == 0 {
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
T:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[265])))
	v = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483646), h)
	a = m.M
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
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if v != 0 {
		goto U
	}
	f = 1040
a:
	bc = m.G1
	Fn9284(m, bc+33722, f, bc+2460)
	a = m.M
	k = 0
A:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		r = k
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		r = k
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = k
	goto d
r:
	switch l2 + -3 {
	case 0:
		T = s
		U = 0
		goto B
	case 1:
		at = s
		goto C
	case 2:
		goto V
	default:
		goto K
	}
s:
	bA = m.G1
	bB = Fn9409(m, l3, l1+l2<<2, b+64, b+96, l2, K, bA+33750)
	a = m.M
	if bB < 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		l = am
		goto W
	}
	bC = m.G24
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < an {
		goto X
	}
	bD = m.G24
	*(*int32)(unsafe.Add(a, uint32(bD))) = an + 1
X:
	ao = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	l = ao
W:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap != 0 {
		n = ap
		goto Y
	}
	bE = m.G23
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G23
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	ar = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	n = ar
Y:
	if 2 < uint32(l2) {
		c = n
		i = l
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bG != 0 {
		goto aa
	}
	ag = l2
	goto k
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto v
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto w
aa:
	R = l2 + 1
	if R == 3 {
		c = n
		i = l
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bH == 0 {
		ag = R
		goto k
	}
	S = l2 + 2
	if S == 3 {
		c = n
		i = l
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bI == 0 {
		ag = S
		goto k
	}
	c = n
	i = l
	goto b
B:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if U != 0 {
		Y = U
		goto aj
	}
	bJ = m.G24
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ay {
		goto ak
	}
	bK = m.G24
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay + 1
ak:
	az = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	Y = az
aj:
	if T != 0 {
		c = T
		i = Y
		goto b
	}
	bL = m.G23
	aA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aA {
		goto al
	}
	bM = m.G23
	*(*int32)(unsafe.Add(a, uint32(bM))) = aA + 1
al:
	aB = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	c = aB
	i = Y
	goto b
C:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	T = at
	U = u
	goto B
V:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	at = t
	goto C
L:
	aC = o + 5666
	goto M
N:
	aD = 3
	goto O
P:
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto Q
	}
	f = 1039
	goto a
D:
	if 1073741823 < af {
		f = x
		goto a
	}
	bb = af + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb
	if bb != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	f = x
	goto a
e:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		k = a8
		goto A
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	k = ba
	goto A
p:
	b5 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[267])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aU == 0 {
		goto ao
	}
	b7 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	e = b7
ap:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto aq
	}
	ae = d
	af = ab
	x = 1041
	goto D
S:
	ae = g
	af = aH
	x = 1040
	goto D
U:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	aP = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[255])))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[266])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aa, b1)
	a = m.M
	if p == 0 {
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		d = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
	d = p
	goto p
ar:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto F
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aR, b3)
	a = m.M
	if b4 != 0 {
		goto as
	}
	f = 1041
	goto a
F:
	aS = Fn9297(m, aa)
	a = m.M
	if aS != 0 {
		d = aS
		goto p
	}
	f = 1041
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ao:
	b8 = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	e = b8
	goto ap
aq:
	if 1073741823 < ab {
		goto G
	}
	aV = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G28
	if b9 == ca {
		goto at
	}
	j = 0
	a0 = b + 68
	q = e
	a1 = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cb = m.G79
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	w = Fn9278(m, q, a0, a1)
	a = m.M
	if j == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if w != 0 {
		goto av
	}
	f = 1041
	goto a
at:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	j = ad
	a0 = b + 64
	q = ac
	a1 = 3
	goto au
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto e
}
func Fn10527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, ak, bF, W, X, al, Y, am, Z, bG, bH, an, bI, ao, bJ int32
	var ap, aa, bK, F, bL, bM, bN, G, aq, ar, H, as, ab, ac, at, bO int32
	var au, bP, av, f, bQ, aw, c, bR, ax, j, bS, ay, az, aA, bT, bU int32
	var bV, I, aB, aC, aD, k, aE, bW, bX, aF, A, aG, aH, aI, bY, bZ int32
	var g, aJ, aK, aL, aM, b0, b1, aN, b2, b3, b4, b5, aO, aP, b6, b7 int32
	var aQ, aR, aS, d, aT, ad, b8, aU, aV, B, b9, i, aW, aX, aY, ca int32
	var cb, l, ae, aZ, a0, a1, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, a2, a3, cp, n, e, a4, af, cq, a5, a6, C, cr, ag int32
	var a7, a8, a9, ba, J, cs, ct, cu, cv, cw, bb, bc, bd, be, cx, ah int32
	var bf, cy, cz, o, K, bg, bh, bi, p, q, r, s, bj, bk, t, u int32
	var bl, L, N, O, P, bm, bn, bo, bp, bq, br, v, w, x, Q, R int32
	var S, bs, bt, T, D, bu, ai, y, z, bv, bw, aj, bx, h, U, by int32
	var bz, V, bA, bB, E int32
	var cA, cB, cC, bC, bD int64
	var cD float64
	_, _, _, _, _ = bN, bS, bV, co, cw
	bE = m.G0
	b = bE - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ak = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	cA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	if l3 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto i
	}
	if W == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 16123
	bS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	ay = j + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 1 {
		goto L
	}
	az = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	if l2 < 1 {
		goto N
	}
	aA = j + 21592
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, j+102398, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	aD = m.G1
	Fn10340(m, aD+16110, 492, aD+2409)
	a = m.M
	E = 0
e:
	m.G0 = b + 112
	return E
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		E = h
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		E = h
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		E = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	E = h
	goto e
l:
	bx = m.G1
	Fn10340(m, bx+16110, aj, bx+2409)
	a = m.M
	h = aw
	goto b
P:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		goto Q
	}
	if 1073741823 < k {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 2
s:
	aE = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aF = 0
	A = m.Env.PyObject_VectorcallMethod(m, bX, b+96, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if A != 0 {
		goto R
	}
	L = 494
	N = aF
	O = c
	P = 0
S:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		v = L
		w = N
		x = P
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		v = L
		w = N
		x = P
		goto f
	}
	bo = L
	bp = N
	bq = O
	br = P
T:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	v = bo
	w = bp
	x = br
f:
	if x == 0 {
		T = v
		D = w
		goto m
	}
	Q = v
	R = w
	S = x
U:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		T = Q
		D = R
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		T = Q
		D = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = Q
	D = R
m:
	bu = m.G1
	Fn10340(m, bu+16110, T, bu+2409)
	a = m.M
	ai = 0
	if D == ai {
		h = ai
		goto b
	}
	y = ai
	z = D
n:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		h = y
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		h = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = y
	goto b
g:
	bQ = m.G1
	aw = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[270])))
	ax = m.Env.PySequence_Contains(m, c, bR)
	a = m.M
	if aw <= ax {
		goto P
	}
	aj = 493
	goto l
p:
	switch l2 + -1 {
	case 0:
		ab = 0
		goto u
	case 1:
		goto V
	default:
		goto I
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
q:
	Z = 0
	bG = m.G1
	bH = Fn10470(m, l3, l1+l2<<2, b+96, Z, b+88, l2, W, bG+16123, Z)
	a = m.M
	if bH < Z {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an != 0 {
		aa = an
		goto W
	}
	bI = m.G24
	ao = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ao {
		goto X
	}
	bJ = m.G24
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ao + 1
X:
	ap = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aa = ap
W:
	if l2 != 0 {
		f = aa
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bK != 0 {
		f = aa
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F + 16123
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F + 102944
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, F+102398, b+64)
	a = m.M
	goto i
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	goto q
H:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	goto r
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	if ab != 0 {
		f = ab
		goto g
	}
	bO = m.G24
	au = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < au {
		goto ab
	}
	bP = m.G24
	*(*int32)(unsafe.Add(a, uint32(bP))) = au + 1
ab:
	av = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	f = av
	goto g
V:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	ab = H
	goto u
J:
	ay = j + 5666
	goto K
L:
	az = 1
	goto M
N:
	aA = j + 102944
	goto O
a:
	bl = m.G1
	Fn10340(m, bl+16110, t, bl+2409)
	a = m.M
	y = 0
	z = u
	goto n
h:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		v = p
		w = q
		x = s
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		v = p
		w = q
		x = s
		goto f
	}
	bo = p
	bp = q
	bq = r
	br = s
	goto T
v:
	if bb == 0 {
		goto ad
	}
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		o = bc
		goto o
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	o = be
o:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		goto ae
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
af:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = c
	y = K
	z = g
	goto n
w:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if ad == 0 {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if b8 == 0 {
		goto x
	}
	aU = 499
	aV = m.G5
	B = m.Env.PySlice_New(m, aV, d, aV)
	a = m.M
	if B == 0 {
		t = aU
		u = d
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	i = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if i == 0 {
		t = aU
		u = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G25
	cb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[274])))
	if aY != ca {
		goto ag
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae&1 == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		e = l
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ + 1
	e = l
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	if af == 0 {
		goto A
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if cq == 0 {
		goto A
	}
	a5 = 499
	a6 = m.G5
	C = m.Env.PySlice_New(m, e, a6, a6)
	a = m.M
	if C == 0 {
		p = a5
		q = d
		r = e
		s = i
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	if ag == 0 {
		p = a5
		q = d
		r = e
		s = i
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	J = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if J != 0 {
		goto ai
	}
	L = 499
	N = d
	O = ag
	P = i
	goto S
Q:
	if 1073741823 < k {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
aj:
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aQ = m.Env.PyObject_VectorcallMethod(m, b7, b+96, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if aQ != 0 {
		d = aQ
		goto w
	}
	aj = 498
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	aI = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bZ, b+96, int32(-2147483645), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto F
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if g == 0 {
		aj = 494
		goto l
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[275])))
	aN = Fn10528(m, g, b1)
	a = m.M
	if !(0 <= aN) {
		t = 495
		u = g
		goto a
	}
	if aN == 0 {
		d = g
		goto w
	}
	b2 = m.G23
	if f == b2 {
		goto G
	}
	b3 = m.G24
	if f == b3 {
		goto G
	}
	b4 = m.G5
	if f != b4 {
		goto ak
	}
G:
	b5 = m.G23
	bb = base.B2i32(f == b5)
	goto v
ak:
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aO {
		bb = aO
		goto v
	}
	t = 496
	u = g
	goto a
c:
	if n != 0 {
		e = n
		goto z
	}
	Q = 499
	R = d
	S = i
	goto U
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 != 0 {
		goto am
	}
	a3 = a2
an:
	cp = m.Env.PyLong_FromLong(m, a3+1)
	a = m.M
	n = cp
	goto c
x:
	ck = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ck
	cl = m.G1
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, cl+60018, b+32)
	a = m.M
	t = 499
	u = d
	goto a
ag:
	ch = m.G22
	if aY != ch {
		goto ao
	}
	cD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ci = m.Env.PyFloat_FromDouble(m, base.F64_add(cD, float64(1)))
	a = m.M
	n = ci
	goto c
ah:
	a0 = ae & 2
	a1 = int32(uint32(ae) >> 3)
	if a1 == 1 {
		goto al
	}
	if a1 != 2 {
		goto ap
	}
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bC = cB<<30 | cC
	if a0 != 0 {
		goto aq
	}
	bD = bC
ar:
	cc = m.Env.PyLong_FromLongLong(m, bD+1)
	a = m.M
	n = cc
	goto c
ap:
	cd = m.G25
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	n = cg
	goto c
aq:
	bD = 0 - bC
	goto ar
ao:
	cj = m.Env.PyNumber_Add(m, d, l)
	a = m.M
	n = cj
	goto c
am:
	a3 = 0 - a2
	goto an
ai:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = i
	y = J
	z = d
	goto n
A:
	cs = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = m.G1
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+60018, b+48)
	a = m.M
	p = 499
	q = d
	r = e
	s = i
	goto h
ad:
	cx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[276])))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		o = ah
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[276])))
	o = cz
	goto o
ae:
	bh = 0
	bi = 496
	if o == bh {
		t = bi
		u = g
		goto a
	}
	p = bi
	q = g
	r = o
	s = bh
	goto h
}
func Fn10744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, d, bb, T, D, E, U, F, V, G, W, H, X, I, Y int32
	var J, Z, K, aa, bc, bd, be, bf, ab, bg, bh, bi, bj, ac, bk, bl int32
	var bm, bn, ad, bo, bp, bq, br, ae, bs, bt, bu, bv, af, bw, bx, by int32
	var bz, ag, bA, bB, ah, f, ai, L, bC, g, bD, bE, bF, h, aj, ak int32
	var N, al, O, am, P, an, Q, ao, R, ap, i, aq, ar, S, as, bG int32
	var at, bH, au, bI, bJ, bK, bL, av, bM, bN, bO, bP, aw, bQ, bR, bS int32
	var bT, ax, bU, bV, bW, bX, ay, bY, bZ, b0, b1, az, b2, b3, aA, j int32
	var aB, k, b4, b5, b6, b7, b8, b9, ca, l, n, aC, aD, o, aE, aF int32
	var p, aG, aH, q, aI, aJ, r, aK, aL, s, aM, aN, t, aO, aP, u int32
	var aQ, aR, c, cb, aS, aT, aU, cc, cd, ce, v, aV, aW, w, aX, aY int32
	var x, aZ, a0, y, a1, a2, z, a3, a4, A, a5, a6, B, a7, a8, a9 int32
	var e int32
	var C, cf, cg, ch, ci int64
	_, _, _ = bF, cb, ce
	ba = m.G0
	b = ba - 144
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	d = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	cf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
		goto y
	case 6:
		goto z
	case 7:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 78734
	cb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aS = c + 4913
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 1 {
		goto K
	}
	aT = 7
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	if l2 < 1 {
		goto M
	}
	aU = c + 21592
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, c+102398, b)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	a9 = m.G1
	Fn10645(m, a9+78349, 178, a9+2510)
	a = m.M
	e = 0
b:
	m.G0 = b + 144
	return e
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+136))
	l = Fn10746(m, b4, b5, b6, b7, b8, b9, ca, k)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		e = l
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		e = l
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = l
	goto b
s:
	switch l2 + -1 {
	case 0:
		ar = 0
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto O
	default:
		goto H
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if h == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
t:
	bc = m.G1
	bd = Fn10745(m, l3, l1+l2<<2, b+64, b+112, l2, D, bc+78734)
	a = m.M
	if bd < 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be != 0 {
		goto P
	}
	bf = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ab {
		goto Q
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ab + 1
Q:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
P:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bi != 0 {
		goto R
	}
	bj = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ac {
		goto S
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ac + 1
S:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
R:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm != 0 {
		goto T
	}
	bn = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ad {
		goto U
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad + 1
U:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
T:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bq != 0 {
		goto V
	}
	br = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ae {
		goto W
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ae + 1
W:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
V:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bu != 0 {
		goto X
	}
	bv = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < af {
		goto Y
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = af + 1
Y:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
X:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if by != 0 {
		goto Z
	}
	bz = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ag {
		goto aa
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ag + 1
aa:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ah != 0 {
		L = ah
		goto ab
	}
	f = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	L = f
ab:
	if l2 != 0 {
		k = L
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bC != 0 {
		k = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, g+102398, b+32)
	a = m.M
	goto d
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	goto t
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	goto u
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	goto v
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	goto w
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	goto x
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	goto y
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < as {
		at = ar
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = bG
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if at != 0 {
		goto al
	}
	bH = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < au {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = au + 1
am:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
al:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bK != 0 {
		goto an
	}
	bL = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < av {
		goto ao
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = av + 1
ao:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
an:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bO != 0 {
		goto ap
	}
	bP = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aw {
		goto aq
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aw + 1
aq:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS != 0 {
		goto ar
	}
	bT = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ax {
		goto as
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = ax + 1
as:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
ar:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW != 0 {
		goto at
	}
	bX = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ay {
		goto au
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ay + 1
au:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b0 != 0 {
		goto av
	}
	b1 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < az {
		goto aw
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = az + 1
aw:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
av:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA != 0 {
		k = aA
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	k = j
	goto c
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	ar = i
	goto A
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	goto B
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	goto C
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	goto D
F:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	goto E
O:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	goto F
I:
	aS = c + 5666
	goto J
K:
	aT = 1
	goto L
M:
	aU = c + 102944
	goto N
}
func Fn11196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, aj, by, A, ak, P, al, Q, am, R, bz, bA, S, an, T int32
	var ao, B, bB, bC, bD, U, bE, bF, ap, V, W, aq, bG, ar, as, X int32
	var p, q, bH, bI, bJ, bK, at, bL, Y, j, bM, Z, k, bN, au, aa int32
	var av, ab, aw, bO, l, c, d, ax, bP, ac, bQ, r, ay, az, bR, bS int32
	var bT, aA, f, bU, bV, s, t, aB, aC, ad, ae, aD, aE, n, g, C int32
	var D, aF, u, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, bW, aQ, bX int32
	var aR, bY, v, bZ, o, h, b0, aS, b1, b2, b3, b4, b5, af, aT, ag int32
	var aU, b6, aV, ah, aW, b7, b8, ai, b9, E, aX, F, aY, aZ, ca, a0 int32
	var cb, a1, G, a2, a3, a4, a5, cc, a6, cd, a7, ce, cf, a8, H, a9 int32
	var ba, bb, bc, bd, be, bf, cg, i, bg, I, bh, ch, ci, w, bi, bj int32
	var bk, bl, x, bm, bn, e, J, bo, bp, K, bq, br, y, L, cj, ck int32
	var cl, N, bs, bt, O, bu, bv, bw, z int32
	var cm int64
	_, _ = bD, cl
	bx = m.G0
	b = bx - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	cm = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	if l3 == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto w
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto x
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+102398, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bw = m.G1
	Fn10991(m, bw+82565, 359, bw+2375)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21592
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+102398, b+32)
	a = m.M
	goto c
K:
	y = p + 2
	goto b
L:
	y = p + 3
	goto b
f:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(j)+92))
	Z = bM
M:
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k == 0 {
		goto N
	}
	bN = m.G5
	if k != bN {
		goto O
	}
N:
	au = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if au != 0 {
		Z = au
		goto M
	}
	aa = 0
	l = aa
	c = aa
	d = aa
P:
	ax = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[284])))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[285])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bP, ac, bQ)
	a = m.M
	if r == 0 {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		f = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	f = r
y:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G28
	if bU == bV {
		goto R
	}
	n = f
	g = 0
	C = b + 60
	D = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aF = 0
	u = Fn10989(m, n, C, D, aF)
	a = m.M
	if g == aF {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if u == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bW = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[286])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aR == 0 {
		goto S
	}
	bY = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, Y, aQ)
	a = m.M
	i = bY
T:
	if i == 0 {
		goto U
	}
	bg = m.Env.PySequence_Contains(m, i, u)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg < 0 {
		goto V
	}
	if 1073741823 < I {
		goto A
	}
	bh = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	ch = m.G24
	ci = m.G23
	if bg == 1 {
		goto W
	}
	w = ch
X:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		x = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bi + 1
	x = w
B:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		e = x
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		e = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = x
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		z = e
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		z = e
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		z = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = e
	goto e
C:
	ap = (2 - l2) & 3
	if ap == 0 {
		X = l2
		goto Y
	}
	V = l2
	W = b + 72 + l2<<2
	aq = ap
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if bG == 0 {
		y = V
		goto b
	}
	ar = V + 1
	as = aq + -1
	if as != 0 {
		V = ar
		W = W + 4
		aq = as
		goto Z
	}
	X = ar
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = X
	q = b + 72 + X<<2
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if bH == 0 {
		y = p
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bI != 0 {
		goto ab
	}
	y = p + 1
	goto b
H:
	U = 0
	bE = m.G1
	bF = Fn11118(m, l3, ak, b+56, U, b+72, l2, A, bE+82777, U)
	a = m.M
	if bF < U {
		goto c
	}
	goto C
w:
	if l2 != 2 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto f
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = 0
	bz = m.G1
	bA = Fn11118(m, l3, ak, b+56, R, b+72, l2, A, bz+82777, R)
	a = m.M
	if bA < R {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto x
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bJ == 0 {
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bK == 0 {
		goto L
	}
	at = p + 4
	if at != 2 {
		p = at
		q = q + 16
		goto aa
	}
	goto f
O:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ah:
	bO = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	c = ab
	d = bO
	goto P
S:
	cg = m.Env.PyObject_GetAttr(m, Y, aQ)
	a = m.M
	i = cg
	goto T
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bZ = m.G15
	if v == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if o != h {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	F = v
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	ca = m.G24
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < a0 {
		goto ak
	}
	cb = m.G24
	*(*int32)(unsafe.Add(a, uint32(cb))) = a0 + 1
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	if G == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	cc = m.G24
	if d == 0 {
		e = cc
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = m.G24
	if 1073741823 < a6 {
		e = cd
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	ce = m.G24
	if a7 != 0 {
		e = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cf = m.G24
	e = cf
	goto a
Q:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto al
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, az, bS)
	a = m.M
	if bT == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aA = Fn10994(m, ac)
	a = m.M
	if aA == 0 {
		goto l
	}
	f = aA
	goto y
R:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
am:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aC + 1
an:
	ad = 2
	ae = b + 56
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		n = s
		g = t
		C = ae
		D = ad
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		n = s
		g = t
		C = ae
		D = ad
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = s
	g = t
	C = ae
	D = ad
	goto j
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = l
	if H == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if c == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bf = m.G1
	Fn10991(m, bf+82565, 361, bf+2375)
	a = m.M
	e = 0
	goto a
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if aS&67108864 == 0 {
		goto ao
	}
	b1 = Fn11127(m, o, h)
	a = m.M
	ai = b1
D:
	if ai == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	E = b9
E:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aX
	if E == aX {
		goto q
	}
	F = E
	goto aj
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto h
	}
	if -1 < aS {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if b4&1073741824 == 0 {
		goto h
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if b5&64 == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if af == 0 {
		goto ap
	}
	aT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if aT < 1 {
		goto g
	}
	ag = af + 16
	aU = aT
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b6 == h {
		E = v
		goto E
	}
	aV = aU + -1
	if aV == 0 {
		goto g
	}
	ag = ag + 4
	aU = aV
	goto aq
h:
	b8 = m.Env.PyErr_GivenExceptionMatches(m, o, h)
	a = m.M
	ai = b8
	goto D
ap:
	ah = o
ar:
	if ah == 0 {
		goto as
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if aW != h {
		ah = aW
		goto ar
	}
	E = v
	goto E
as:
	b7 = m.G20
	ai = base.B2i32(h == b7)
	goto D
F:
	x = 0
	goto B
U:
	bl = m.G1
	Fn10991(m, bl+82565, 364, bl+2375)
	a = m.M
	goto F
V:
	if 1073741823 < I {
		goto G
	}
	bj = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bk = m.G1
	Fn10991(m, bk+82565, 364, bk+2375)
	a = m.M
	goto F
W:
	w = ci
	goto X
}
func Fn11991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, af, bw, D, ag, O, ah, P, ai, bx, by, Q, aj, R, ak int32
	var E, bz, bA, bB, bC, bD, al, S, T, am, bE, an, ao, U, o, p int32
	var bF, bG, bH, bI, ap, r, bJ, V, bK, bL, bM, bN, s, aq, bO, W int32
	var bP, t, ar, as, bQ, bR, bS, at, e, bT, au, bU, av, bV, bW, j int32
	var aw, ax, bX, ay, bY, az, bZ, b0, l, c, aA, aB, aC, aD, X, b1 int32
	var aE, aF, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, F, Y, G int32
	var Z, aG, d, aH, cd, ce, cf, aI, n, aJ, aK, aL, cg, aa, ch, u int32
	var aM, aN, ci, cj, ck, aO, aP, aQ, aR, aS, f, cl, aT, cm, aU, cn int32
	var co, g, aV, aW, cp, cq, ab, ac, aX, aY, aZ, a0, q, v, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, ad, H, a9, ba, ae, bb, w, x, y, bc int32
	var bd, be, bf, bg, h, i, bh, z, A, bi, bj, bk, bl, k, I, bm int32
	var bn, J, bo, bp, B, K, cr, cs, ct, L, bq, br, N, bs, bt, bu int32
	var C int32
	var cu int64
	_, _ = bB, ct
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	cu = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto n
	}
	ag = l1 + l2<<2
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 67
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21592
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, E+102398, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bu = m.G1
	Fn11890(m, bu+37, 91, bu+2525)
	a = m.M
	C = 0
e:
	m.G0 = b + 96
	return C
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 67
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21592
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, K+102398, b+32)
	a = m.M
	goto c
J:
	B = o + 2
	goto b
K:
	B = o + 3
	goto b
f:
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[289])))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[290])))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[291])))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[292])))
	s = Fn11887(m, r+855312, bK, bL, bM, bN)
	a = m.M
	if s == 0 {
		goto L
	}
	aq = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[291])))
	W = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[293])))
	bP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, W, bP)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
p:
	bT = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[294])))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if av == 0 {
		goto N
	}
	bV = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	j = bV
O:
	if j == 0 {
		a8 = e
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bX = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[295])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if az == 0 {
		goto P
	}
	bZ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, V, ay)
	a = m.M
	l = bZ
Q:
	if l != 0 {
		goto R
	}
	w = j
	x = 0
	y = 100
s:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		h = x
		i = y
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		h = x
		i = y
		goto a
	}
	be = w
	bf = x
	bg = y
S:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bf
	i = bg
a:
	bh = m.G1
	Fn11890(m, bh+37, i, bh+2525)
	a = m.M
	z = h
	A = 0
T:
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if z == 0 {
		k = A
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		k = A
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		k = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = A
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		C = k
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		C = k
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		C = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = k
	goto e
u:
	al = (2 - l2) & 3
	if al == 0 {
		U = l2
		goto U
	}
	S = l2
	T = b + 56 + l2<<2
	am = al
V:
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if bE == 0 {
		B = S
		goto b
	}
	an = S + 1
	ao = am + -1
	if ao != 0 {
		S = an
		T = T + 4
		am = ao
		goto V
	}
	U = an
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = U
	p = b + 56 + U<<2
W:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if bF == 0 {
		B = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bG != 0 {
		goto X
	}
	B = o + 1
	goto b
G:
	bC = m.G1
	bD = Fn11975(m, l3, ag, b+64, b+56, l2, D, bC+67)
	a = m.M
	if bD < 0 {
		goto c
	}
	goto u
n:
	if l2 != 2 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bx = m.G1
	by = Fn11975(m, l3, ag, b+64, b+56, l2, D, bx+67)
	a = m.M
	if by < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto o
X:
	bH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bH == 0 {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bI == 0 {
		goto K
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto W
	}
	goto f
j:
	h = 0
	i = 100
	goto a
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	ae = 0
	bb = 100
	if ad == ae {
		h = ae
		i = bb
		goto a
	}
	w = ad
	x = ae
	y = bb
	goto s
q:
	ad = 0
	H = a8
	goto v
k:
	cl = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[296])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aU == 0 {
		goto ac
	}
	cn = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, f, aT)
	a = m.M
	g = cn
ad:
	if g != 0 {
		goto ae
	}
	w = f
	x = n
	y = 101
	goto s
L:
	aS = m.G1
	Fn11890(m, aS+37, 96, aS+2525)
	a = m.M
	k = 0
	goto g
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto af
	}
	bQ = m.G17
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, as, bR)
	a = m.M
	if bS == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	at = Fn11893(m, W)
	a = m.M
	if at == 0 {
		goto j
	}
	e = at
	goto p
N:
	bW = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	j = bW
	goto O
P:
	b0 = m.Env.PyObject_GetAttr(m, V, ay)
	a = m.M
	l = b0
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c = Fn11915(m, j, b+68, -2147483647)
	a = m.M
	if c == 0 {
		ad = j
		H = l
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G11
	if X != b1 {
		goto ag
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto ah
	}
	d = c
l:
	aH = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = Fn11983(m, b+84, cf+4, aI<<25>>31+int32(uint32(aI)>>2)&7)
	a = m.M
	if n == 0 {
		a8 = d
		goto q
	}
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
	aL = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[291])))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[293])))
	ch = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aa, ch)
	a = m.M
	if u == 0 {
		goto ai
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		f = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
	f = u
	goto k
aj:
	if 1073741823 < Y {
		goto j
	}
	aP = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	aQ = 100
	aR = 0
	if aP != 0 {
		h = aR
		i = aQ
		goto a
	}
	be = c
	bf = aR
	bg = aQ
	goto S
A:
	if 1073741823 < Z {
		d = G
		goto l
	}
	aG = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		d = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = G
	goto l
ag:
	b2 = m.G25
	if X != b2 {
		goto ak
	}
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = b5
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == 0 {
		goto aj
	}
	G = F
	Z = Y
	goto A
ah:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	G = c
	Z = aF
	goto A
ak:
	b6 = m.G22
	if X == b6 {
		b7 = m.G22
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
		b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		F = b9
		goto B
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[299])))
	cc = m.Env.PyObject_Format(m, c, cb)
	a = m.M
	F = cc
	goto B
ai:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto C
	}
	ci = m.G17
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aN, cj)
	a = m.M
	if ck != 0 {
		goto al
	}
	h = n
	i = 101
	goto a
C:
	aO = Fn11893(m, aa)
	a = m.M
	if aO != 0 {
		f = aO
		goto k
	}
	h = n
	i = 101
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ac:
	co = m.Env.PyObject_GetAttr(m, f, aT)
	a = m.M
	g = co
	goto ad
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G28
	if cp == cq {
		goto am
	}
	q = 0
	v = g
	a1 = b + 64 | 4
	a2 = -2147483645
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a3 = Fn11915(m, v, a1, a2)
	a = m.M
	if q == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if a3 != 0 {
		z = n
		A = a3
		goto T
	}
	h = n
	i = 101
	goto a
am:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY + 1
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	q = ac
	v = ab
	a1 = b + 64
	a2 = 4
	goto an
}
func Fn12201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, cp, b, aH, aI, j, cq, ap, aq, aJ, aK, aL, cr, cs, i, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, Y, aW, Z, ct, cu, cv, p int32
	var cw, aX, cx, aY, cy, cz, q, aZ, cA, ar, cB, r, a0, cC, cD, g int32
	var a1, a2, a3, a4, a5, a6, a7, cE, cF, a8, a9, ba, bb, aa, bc, cG int32
	var bd, cH, ab, as, ac, ad, be, ae, c, I, bf, s, e, f, cI, cJ int32
	var bg, cK, at, bh, au, bi, av, bj, aw, bk, bl, cL, cM, cN, bm, bn int32
	var bo, bp, bq, br, d, bs, cO, cP, bt, bu, af, bv, cQ, bw, ax, bx int32
	var by, J, cR, cS, cT, cU, bz, bA, cV, cW, cX, ag, bB, ay, bC, az int32
	var bD, bE, K, L, bF, bG, h, bH, bI, cY, aA, t, u, cZ, c0, bJ int32
	var bK, bL, bM, bN, v, w, bO, bP, bQ, bR, c1, bS, bT, bU, bV, bW int32
	var c2, bX, bY, c3, c4, c5, k, l, n, o, bZ, b0, aB, aC, aD, aE int32
	var aF, aG, ah, ai, aj, ak, al, b1, b2, b3, b4, b5, b6, b7, x, y int32
	var z, A, b8, N, O, P, Q, R, b9, ca, B, C, D, E, cb, cc int32
	var S, T, U, cd, F, V, G, H, ce, cf, cg, ch, am, ci, cj, ck int32
	var cl, an, c6, c7, c8, cm, cn, co, W, X int32
	var c9 int64
	_, _, _, _, _ = cv, cU, cX, c5, c8
	ao = 0
	cp = m.G0
	b = cp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	aH = 1
	if aH < l2 {
		goto I
	}
	aI = aH
J:
	j = m.Env.PyTuple_FromArray(m, l1+4, aI+-1)
	a = m.M
	if j == 0 {
		W = b
		X = ao
		goto d
	}
	cq = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	if l3 == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto a
	}
	if ap == 0 {
		goto p
	}
	if l2 == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
K:
	aK = 1
	if l2 < aK {
		goto M
	}
	aL = aK
N:
	cr = m.G1
	cs = Fn12170(m, l3, l1+l2<<2, b+112, b+108, aL, ap, cr+78734)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs < 0 {
		goto O
	}
	if 0 < l2 {
		p = i
		goto h
	}
	aM = (1 - l2) & 7
	if aM == 0 {
		aR = l2
		goto P
	}
	aN = l2
	aO = aM
Q:
	if i == 0 {
		goto q
	}
	aP = aN + 1
	aQ = aO + -1
	if aQ != 0 {
		aN = aP
		aO = aQ
		goto Q
	}
	aR = aP
P:
	if uint32(l2+6) < 7 {
		p = i
		goto h
	}
	aS = aR + -1
R:
	if i == 0 {
		goto q
	}
	aT = aS + 8
	if aT != 0 {
		aS = aT
		goto R
	}
	p = i
h:
	cw = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[301])))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aY == 0 {
		goto S
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, p, aX)
	a = m.M
	q = cy
T:
	if q != 0 {
		goto U
	}
	aZ = 0
	S = 147
	T = aZ
	U = aZ
e:
	cd = m.G1
	Fn12080(m, cd+75394, S, cd+1955)
	a = m.M
	F = b
	V = 0
	G = T
	H = U
r:
	if G == 0 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ce {
		goto i
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cf
	if cf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if H == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto j
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(F)+108))
	if am == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		W = F
		X = V
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		W = F
		X = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = F
	X = V
d:
	m.G0 = W + 128
	return X
I:
	aI = l2
	goto J
a:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	co = m.G1
	Fn12080(m, co+75394, 146, co+1955)
	a = m.M
	W = b
	X = ao
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 102944
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, an+102398, b+80)
	a = m.M
	goto a
p:
	if l2 < 1 {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	p = Y
	goto h
M:
	aL = l2
	goto N
O:
	if i == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 102944
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, Z+102398, b)
	a = m.M
	goto a
S:
	cz = m.Env.PyObject_GetAttr(m, p, aX)
	a = m.M
	q = cz
	goto T
U:
	cA = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	cB = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[302])))
	if r == ar {
		a5 = q
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
Y:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[303])))
	g = m.Env.PyObject_Vectorcall(m, cD, b+112|4, int32(-2147483646), r)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if g != 0 {
		goto Z
	}
	a5 = 0
X:
	a6 = 0
	aC = a5
	aD = ar
	aE = a6
	aF = a6
aa:
	aG = 0
	if aC == aG {
		x = aD
		y = aE
		z = aF
		A = aG
		goto c
	}
	ah = aC
	ai = aD
	aj = aE
	ak = aF
	al = aG
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b1 {
		x = ai
		y = aj
		z = ak
		A = al
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b2
	if b2 != 0 {
		x = ai
		y = aj
		z = ak
		A = al
		goto c
	}
	b3 = ah
	b4 = ai
	b5 = aj
	b6 = ak
	b7 = al
ac:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	x = b4
	y = b5
	z = b6
	A = b7
c:
	b8 = 147
	if x == 0 {
		B = b8
		C = y
		D = z
		E = A
		goto l
	}
	N = b8
	O = x
	P = y
	Q = z
	R = A
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		B = N
		C = P
		D = Q
		E = R
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		B = N
		C = P
		D = Q
		E = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = N
	C = P
	D = Q
	E = R
l:
	if E == 0 {
		S = B
		T = C
		U = D
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		S = B
		T = C
		U = D
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		S = B
		T = C
		U = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	S = B
	T = C
	U = D
	goto e
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = m.G12
	if a7 == cE {
		goto ad
	}
	cF = m.G29
	if a7 != cF {
		goto ae
	}
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a8 <= 1073741823 {
		goto af
	}
	ae = 0
	c = g
	I = 0
m:
	bf = 0
	s = ae
	e = bf
	f = bf
ag:
	if I != 0 {
		goto ah
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cI != cJ {
		goto ai
	}
	if bg <= s {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(cK+s<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	if bh < 1073741824 {
		av = at
		bj = bh
		goto w
	}
	aw = at
x:
	br = s + 1
	d = aw
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G29
	if bs == cO {
		goto ak
	}
	cP = m.G12
	if bs != cP {
		goto al
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt != 2 {
		J = bt
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bv {
		bw = bu
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bv + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bw = cQ
am:
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bx <= 1073741823 {
		az = ax
		bD = af
		bE = bx
		goto z
	}
	K = ax
	L = af
A:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		v = K
		w = L
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		bL = d
		bM = K
		bN = L
		goto B
	}
	v = K
	w = L
g:
	if f == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	c1 = m.Env.PyObject_SetAttr(m, p, w, v)
	a = m.M
	if c1 != -1 {
		s = br
		e = v
		f = w
		goto ag
	}
	N = 148
	O = c
	P = w
	Q = v
	R = 0
	goto v
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		x = l
		y = n
		z = o
		A = 0
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	aB = 0
	if b0 == aB {
		b3 = k
		b4 = l
		b5 = n
		b6 = o
		b7 = aB
		goto ac
	}
	x = l
	y = n
	z = o
	A = aB
	goto c
C:
	if 1073741823 < as {
		ae = ab
		c = ac
		I = ad
		goto m
	}
	be = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		ae = ab
		c = ac
		I = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ae = ab
	c = ac
	I = ad
	goto m
ae:
	bb = 0
	aa = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aa != 0 {
		goto an
	}
	bc = 0
	k = g
	l = bc
	n = bb
	o = bc
	goto b
af:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	ba = 0
	ab = ba
	as = a9
	ac = g
	ad = ba
	goto C
an:
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if bd == 0 {
		k = g
		l = aa
		n = bb
		o = 0
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = -1
	as = cH
	ac = aa
	ad = bd
	goto C
D:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	c2 = Fn12197(m)
	a = m.M
	if c2 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bX = m.G1
	if t != 0 {
		goto ap
	}
	bY = 21592
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX + bY
	c3 = m.G35
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bX+44210, b+64)
	a = m.M
ao:
	aC = t
	aD = c
	aE = f
	aF = e
	goto aa
ar:
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	ah = t
	ai = c
	aj = f
	ak = e
	al = h
	goto ab
f:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		F = b
		V = bo
		G = f
		H = e
		goto r
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	F = b
	V = bq
	G = f
	H = e
	goto r
ah:
	bk = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bk != 0 {
		br = s
		d = bk
		goto aj
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto f
	}
	cL = m.G30
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn12102(m, bl, cM)
	a = m.M
	if cN != 0 {
		goto as
	}
	N = 147
	O = c
	P = f
	Q = e
	R = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
	aw = av
	goto x
ai:
	if bg <= s {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bi {
		aw = au
		goto x
	}
	av = au
	bj = bi
	goto w
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	v = bM
	w = bN
	goto g
al:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h == 0 {
		k = d
		l = c
		n = f
		o = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	t = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto at
	}
	bU = 0
	goto D
z:
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
	K = az
	L = bD
	goto A
au:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bB {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB + 1
av:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= bC {
		K = ay
		L = ag
		goto A
	}
	az = ay
	bD = ag
	bE = bC
	goto z
y:
	if J < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cR = m.G1
	cS = m.G35
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+102482, b+32)
	a = m.M
	k = d
	l = c
	n = f
	o = e
	goto b
ak:
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by == 2 {
		goto au
	}
	J = by
	goto y
aw:
	if J < 0 {
		k = d
		l = c
		n = f
		o = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	bz = m.G1
	if J == 1 {
		goto ax
	}
	bA = 21592
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + bA
	cV = m.G35
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bz+44210, b+48)
	a = m.M
	k = d
	l = c
	n = f
	o = e
	goto b
ax:
	bA = 102944
	goto ay
at:
	u = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		bU = 1
		goto D
	}
	cZ = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c0 = Fn12194(m, cZ, 2)
	a = m.M
	if c0 < 0 {
		goto ar
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		v = u
		w = t
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		v = u
		w = t
		goto g
	}
	bL = h
	bM = u
	bN = t
	goto B
ap:
	bY = 102944
	goto aq
}
