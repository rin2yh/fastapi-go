//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p94"
	"unsafe"
)

func Fn1454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bR, b, bS, T, U, ak, bT, bU, n, J, bV, bW, bX, K, al int32
	var u, bY, am, V, bZ, an, b0, L, b1, b2, b3, ao, ap, b4, h, W int32
	var aq, b5, X, b6, v, ar, as, b7, b8, b9, at, o, au, av, aw, ax int32
	var ay, ca, az, cb, Y, cc, w, aA, x, aB, aC, aD, aE, aF, aG, cd int32
	var ce, cf, aH, cg, Z, ch, y, aI, aJ, ci, cj, ck, aK, i, cl, cm int32
	var aa, ab, aL, aM, aN, aO, aP, z, q, aQ, d, aR, aS, aT, aU, aV int32
	var cn, co, cp, cq, aW, aX, aY, p, aZ, cr, cs, ct, cu, ac, cv, a0 int32
	var a1, cw, ad, cx, k, r, e, a2, cy, ae, cz, A, a3, a4, cA, cB int32
	var cC, a5, f, a6, cD, af, cE, B, a7, a8, cF, cG, cH, a9, j, ba int32
	var bb, bc, bd, cI, cJ, cK, cL, l, be, bf, bg, bh, bi, bj, cM, ag int32
	var cN, C, bk, bl, cO, cP, cQ, bm, s, cR, cS, ah, ai, bn, bo, bp int32
	var bq, br, D, t, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, N int32
	var O, P, Q, E, R, F, G, H, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, c, bN, g, S, bO, bP, bQ, I int32
	var cT int64
	_, _ = bX, b3
	aj = 0
	bR = m.G0
	b = bR - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bS = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == aj {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 38919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 100125
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, L+99579, b)
	a = m.M
b:
	bQ = m.G1
	Fn1341(m, bQ+38900, 135, bQ+2240)
	a = m.M
	I = 0
d:
	m.G0 = b + 80
	return I
n:
	W = 142
	if h == 0 {
		c = W
		goto a
	}
	aq = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if v == 0 {
		goto S
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ar + 1
	o = v
o:
	au = m.Env.PySequence_Contains(m, o, h)
	a = m.M
	if au < 0 {
		x = o
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ca = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[2])))
	if au != 1 {
		goto T
	}
	cb = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[4])))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, az, Y, cc)
	a = m.M
	if w == 0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		e = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aA + 1
	e = w
s:
	a2 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	ae = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[5])))
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ae, cz)
	a = m.M
	if A == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		f = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a3 + 1
	f = A
t:
	a6 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6])))
	cE = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cD, af, cE)
	a = m.M
	if B == 0 {
		goto W
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		j = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
	j = B
u:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bc == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto v
	}
	cI = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, f, j)
	a = m.M
	l = cI
w:
	be = 143
	if l != 0 {
		goto X
	}
	E = f
	R = e
	F = 0
	G = j
	H = be
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	if E == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	if G == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	if F == 0 {
		c = H
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		c = H
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		c = H
		goto a
	}
	bL = F
	bM = H
Z:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	c = bM
a:
	bN = m.G1
	Fn1341(m, bN+38900, c, bN+2240)
	a = m.M
	g = 0
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		I = g
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		I = g
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		I = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = g
	goto d
aa:
	b4 = m.Env.PyObject_GetAttr(m, V, am)
	a = m.M
	h = b4
	goto n
ab:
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
h:
	bY = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if an == 0 {
		goto aa
	}
	b0 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, V, am)
	a = m.M
	h = b0
	goto n
l:
	if l2 != 1 {
		goto R
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	u = K
	goto h
m:
	bT = m.G1
	bU = Fn1439(m, l3, l1+l2<<2, b+64, b+60, l2, T, bT+38919)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bU < 0 {
		goto ab
	}
	if l2 != 0 {
		u = n
		goto h
	}
	if n != 0 {
		u = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 38919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 100125
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+99579, b+32)
	a = m.M
	goto b
Q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto m
e:
	E = N
	R = O
	F = P
	G = 0
	H = Q
	goto Y
T:
	cg = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[7])))
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, az, Z, ch)
	a = m.M
	if y == 0 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		i = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aI + 1
	i = y
y:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = m.G23
	if cl == cm {
		goto af
	}
	aP = b + 68
	z = i
	q = 0
	aQ = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	d = Fn1347(m, z, aP, aQ)
	a = m.M
	if q == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	aV = 144
	if d == 0 {
		c = aV
		goto a
	}
	cn = m.G9
	if d == cn {
		goto A
	}
	co = m.G10
	if d == co {
		goto A
	}
	cp = m.G5
	if d != cp {
		goto ah
	}
A:
	cq = m.G9
	aY = base.B2i32(d == cq)
ai:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if aY != 0 {
		goto aj
	}
	if 1073741823 < p {
		goto B
	}
	aZ = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[8])))
	ct = m.Env.PyObject_GetOptionalAttr(m, u, cs, b+64)
	a = m.M
	if ct != 0 {
		goto ak
	}
	cu = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ac {
		a1 = ac
		goto al
	}
	cv = m.G5
	a0 = ac + 1
	*(*int32)(unsafe.Add(a, uint32(cv))) = a0
	a1 = a0
al:
	cw = m.G5
	k = cw
	r = a1
am:
	if 1073741823 < r {
		g = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	if r == 1073741823 {
		g = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	if r != 0 {
		g = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = k
	goto c
U:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto C
	}
	cd = m.G18
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aG, ce)
	a = m.M
	if cf != 0 {
		goto an
	}
	c = 143
	goto a
p:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if x == 0 {
		c = W
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		c = W
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	aF = 142
	if aE == 0 {
		bL = x
		bM = aF
		goto Z
	}
	c = aF
	goto a
S:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ao
	}
	b7 = m.G18
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, as, b8)
	a = m.M
	if b9 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	at = Fn1353(m, X)
	a = m.M
	if at != 0 {
		o = at
		goto o
	}
ap:
	x = 0
	goto p
C:
	aH = Fn1353(m, Y)
	a = m.M
	if aH != 0 {
		e = aH
		goto s
	}
	c = 143
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ae:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto E
	}
	ci = m.G18
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aJ, cj)
	a = m.M
	if ck != 0 {
		goto aq
	}
	c = 144
	goto a
E:
	aK = Fn1353(m, Z)
	a = m.M
	if aK != 0 {
		i = aK
		goto y
	}
	c = 144
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aL + 1
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM + 1
as:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	aP = b + 64
	z = aa
	q = ab
	aQ = 2
	goto ag
ah:
	aW = 0
	aX = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aW <= aX {
		aY = aX
		goto ai
	}
	N = 0
	O = d
	P = aW
	Q = 144
	goto e
aj:
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	if p == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	g = d
	goto c
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		c = aV
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = ad
	r = cx
	goto am
G:
	bC = 0
	N = bC
	O = e
	P = bC
	Q = 143
	goto e
V:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto at
	}
	cA = m.G18
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, a4, cB)
	a = m.M
	if cC == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a5 = Fn1353(m, ae)
	a = m.M
	if a5 == 0 {
		goto G
	}
	f = a5
	goto t
H:
	N = f
	O = e
	P = 0
	Q = 143
	goto e
W:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto au
	}
	cF = m.G18
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, a8, cG)
	a = m.M
	if cH == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a9 = Fn1353(m, af)
	a = m.M
	if a9 == 0 {
		goto H
	}
	j = a9
	goto u
v:
	if bb == 0 {
		goto av
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if cJ != 0 {
		cK = Fn1358(m, f, j)
		a = m.M
		l = cK
		goto w
	}
av:
	cL = Fn1359(m, f, j)
	a = m.M
	l = cL
	goto w
X:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	bj = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[9])))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ag, cN)
	a = m.M
	if C == 0 {
		goto aw
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		s = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bk + 1
	s = C
K:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = m.G23
	if cR == cS {
		goto ax
	}
	br = b + 68
	D = e
	t = 0
	bs = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bt = Fn1347(m, D, br, bs)
	a = m.M
	if t == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if bt != 0 {
		g = bt
		goto c
	}
	c = 143
	goto a
O:
	N = 0
	O = e
	P = l
	Q = be
	goto e
aw:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto az
	}
	cO = m.G18
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, bl, cP)
	a = m.M
	if cQ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bm = Fn1353(m, ag)
	a = m.M
	if bm == 0 {
		goto O
	}
	s = bm
	goto K
ax:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bn + 1
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bo + 1
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	br = b + 64
	D = ah
	t = ai
	bs = 3
	goto ay
}
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bQ, b, bR, O, P, ad, bS, bT, o, J, bU, bV, bW, K, ae int32
	var f, af, bX, Q, bY, v, ag, L, bZ, b0, b1, ah, ai, aj, b2, b3 int32
	var b4, ak, al, k, b5, b6, R, S, am, an, ao, ap, q, aq, w, ar int32
	var g, as, at, au, av, T, b7, b8, b9, ca, aw, ax, ay, az, aA, aB int32
	var cb, U, cc, x, aC, aD, cd, ce, cf, aE, d, aF, cg, V, ch, y int32
	var aG, aH, ci, cj, ck, aI, l, cl, cm, W, X, aJ, aK, aL, aM, r int32
	var z, aN, aO, A, aP, aQ, aR, aS, cn, co, Y, Z, aT, aU, aV, aW int32
	var s, aX, B, aY, h, aZ, a0, a1, a2, a3, a4, cp, cq, cr, cs, a5 int32
	var a6, a7, a8, a9, ct, ba, cu, bb, cv, cw, n, bc, cx, aa, cy, C int32
	var bd, be, cz, cA, cB, bf, p, bg, bh, bi, bj, bk, cC, bl, cD, bm int32
	var cE, cF, e, bn, bo, bp, cG, cH, i, bq, ab, br, bs, bt, cI, cJ int32
	var cK, cL, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, D, E int32
	var F, bG, bH, G, H, t, u, bI, bJ, c, bK, bL, bM, bN, j, N int32
	var bO, bP, I int32
	var cM int64
	_, _ = bW, b1
	ac = 0
	bQ = m.G0
	b = bQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bR = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	if l3 == ac {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 32299
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 100125
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+99579, b)
	a = m.M
c:
	al = m.G1
	Fn1341(m, al+32280, 521, al+2240)
	a = m.M
	I = 0
d:
	m.G0 = b + 64
	return I
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		I = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		I = j
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		I = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	I = j
	goto d
p:
	bL = m.G9
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		j = bL
		goto b
	}
	bN = m.G9
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	j = bN
	goto b
a:
	bK = m.G1
	Fn1341(m, bK+32280, c, bK+2240)
	a = m.M
	j = 0
	goto b
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b6 = m.G23
	if b5 == b6 {
		goto P
	}
	q = 0
	aq = b + 60
	w = k
	ar = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	g = Fn1347(m, w, aq, ar)
	a = m.M
	if q == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	T = 522
	if g == 0 {
		c = T
		goto a
	}
	b7 = m.G9
	if g == b7 {
		goto r
	}
	b8 = m.G10
	if g == b8 {
		goto r
	}
	b9 = m.G5
	if g != b9 {
		goto R
	}
r:
	ca = m.G9
	ay = base.B2i32(g == ca)
S:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if ay != 0 {
		goto p
	}
	aB = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cb, U, cc)
	a = m.M
	if x == 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		d = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	d = x
t:
	aF = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[12])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cg, V, ch)
	a = m.M
	if y == 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		l = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aG + 1
	l = y
u:
	cl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cm = m.G23
	if cl == cm {
		goto V
	}
	r = 0
	z = l
	aN = b + 60
	aO = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	A = Fn1347(m, z, aN, aO)
	a = m.M
	if r == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A != 0 {
		goto X
	}
	t = 522
	u = d
i:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		c = t
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = t
	goto a
Y:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto w
	}
	b2 = m.G18
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aj, b3)
	a = m.M
	if b4 != 0 {
		goto Z
	}
	c = 522
	goto a
aa:
	if o == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
j:
	af = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[11])))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bX, Q, bY)
	a = m.M
	if v == 0 {
		goto Y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		k = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	k = v
	goto f
n:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	f = K
	goto j
o:
	bS = m.G1
	bT = Fn1439(m, l3, l1+l2<<2, b+56, b+52, l2, O, bS+32299)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT < 0 {
		goto aa
	}
	if l2 != 0 {
		f = o
		goto j
	}
	if o != 0 {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 32299
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 100125
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, J+99579, b+32)
	a = m.M
	goto c
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto o
w:
	ak = Fn1353(m, Q)
	a = m.M
	if ak != 0 {
		k = ak
		goto f
	}
	c = 522
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
P:
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
ad:
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	q = S
	aq = b + 56
	w = R
	ar = 2
	goto Q
e:
	if H == 0 {
		c = G
		goto a
	}
	t = G
	u = H
	goto i
k:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		G = D
		H = F
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		G = D
		H = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = D
	H = F
	goto e
y:
	D = 522
	E = bE
	F = bF
	goto k
R:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ax < aw {
		bE = g
		bF = aw
		goto y
	}
	ay = ax
	goto S
T:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto af
	}
	cd = m.G18
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aD, ce)
	a = m.M
	if cf == 0 {
		c = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aE = Fn1353(m, U)
	a = m.M
	if aE == 0 {
		c = T
		goto a
	}
	d = aE
	goto t
U:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	ci = m.G18
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aH, cj)
	a = m.M
	if ck != 0 {
		goto ag
	}
	t = 522
	u = d
	goto i
z:
	aI = Fn1353(m, V)
	a = m.M
	if aI != 0 {
		l = aI
		goto u
	}
	t = 522
	u = d
	goto i
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
V:
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	r = X
	z = W
	aN = b + 56
	aO = 2
	goto W
X:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G23
	if cn == co {
		goto aj
	}
	s = 0
	aX = b + 60
	B = d
	aY = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	h = Fn1347(m, B, aX, aY)
	a = m.M
	if s == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if h != 0 {
		goto al
	}
	c = 522
	goto a
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	s = Z
	aX = b + 56
	B = Y
	aY = 2
	goto ak
al:
	cp = m.G9
	if h == cp {
		goto E
	}
	cq = m.G10
	if h == cq {
		goto E
	}
	cr = m.G5
	if h != cr {
		goto ao
	}
E:
	cs = m.G9
	a7 = base.B2i32(h == cs)
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if a7 != 0 {
		goto p
	}
	ct = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[13])))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if bb == 0 {
		goto aq
	}
	cv = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, f, ba)
	a = m.M
	n = cv
ar:
	if n != 0 {
		goto as
	}
	c = 527
	goto a
ao:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a6 < a5 {
		bE = h
		bF = a5
		goto y
	}
	a7 = a6
	goto ap
aq:
	cw = m.Env.PyObject_GetAttr(m, f, ba)
	a = m.M
	n = cw
	goto ar
as:
	bc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[2])))
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[14])))
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cx, aa, cy)
	a = m.M
	if C == 0 {
		goto at
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		p = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bd + 1
	p = C
G:
	bg = Fn1458(m, n, p)
	a = m.M
	if 0 <= bg {
		goto au
	}
	D = 527
	E = n
	F = p
	goto k
H:
	D = 527
	E = n
	F = 0
	goto k
at:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto av
	}
	cz = m.G18
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, be, cA)
	a = m.M
	if cB == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bf = Fn1353(m, aa)
	a = m.M
	if bf == 0 {
		goto H
	}
	p = bf
	goto G
au:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if bg == 0 {
		goto K
	}
	cC = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[15])))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bm == 0 {
		goto aw
	}
	cE = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, f, bl)
	a = m.M
	e = cE
ax:
	bn = 527
	if e == 0 {
		c = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
ay:
	bp = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, cH, b+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto m
	}
	ab = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		bs = ab
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto m
	}
	bs = br
az:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if i == 0 {
		c = bn
		goto a
	}
	cI = m.G9
	if i == cI {
		goto L
	}
	cJ = m.G10
	if i == cJ {
		goto L
	}
	cK = m.G5
	if i != cK {
		goto aA
	}
L:
	cL = m.G9
	bv = base.B2i32(i == cL)
aB:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if bv == 0 {
		goto K
	}
	by = m.G9
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		j = by
		goto b
	}
	bA = m.G9
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	j = bA
	goto b
K:
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		j = bB
		goto b
	}
	bD = m.G10
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	j = bD
	goto b
aw:
	cF = m.Env.PyObject_GetAttr(m, f, bl)
	a = m.M
	e = cF
	goto ax
aA:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aB
	}
	G = 527
	H = i
	goto e
}
func Fn2532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b9, b, g, Q, R, am, S, ca, cb, an, cc, ao, cd, ap, T int32
	var aq, ce, ar, cf, as, U, at, cg, au, ch, av, V, aw, ci, ax, cj int32
	var ay, W, az, ck, aA, cl, aB, X, aC, cm, aD, cn, aE, Y, aF, co int32
	var aG, cp, aH, Z, aI, cq, aJ, cr, aK, aa, cs, k, ct, cu, cv, l int32
	var aL, aM, n, aN, aO, cw, aP, cx, aQ, ab, aR, cy, aS, cz, aT, ac int32
	var aU, cA, aV, cB, aW, ad, aX, cC, aY, cD, aZ, ae, a0, cE, a1, cF int32
	var a2, af, a3, cG, a4, cH, a5, ag, a6, cI, a7, cJ, a8, ah, a9, cK int32
	var ba, cL, bb, o, p, q, r, s, t, u, v, bc, cM, cN, ai, cO int32
	var h, bd, w, cP, cQ, cR, x, be, bf, y, bg, bh, z, bi, bj, A int32
	var bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, bu, bv int32
	var cS, cT, cU, bw, d, cV, cW, aj, ak, bx, by, bz, bA, c, e, bB int32
	var bC, bD, cX, f, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, i, F, bR, bS, G, bT, bU, H, bV, bW, I, bX, bY, J, bZ int32
	var b0, K, b1, b2, L, b3, b4, N, b5, b6, O, b7, b8, j int32
	var P, cY, cZ, c0, c1, c2 int64
	_, _ = cv, cR
	al = 0
	b9 = m.G0
	b = b9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	g = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	if l3 == al {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 69378
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 100125
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, w+99579, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	bu = m.G1
	Fn2362(m, bu+69352, 1932, bu+2486)
	a = m.M
	j = 0
c:
	m.G0 = b + 160
	return j
A:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		j = i
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		j = i
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = i
	goto c
a:
	bQ = m.G1
	Fn2362(m, bQ+69352, 1969, bQ+2486)
	a = m.M
	i = 0
	goto A
v:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G23
	if cV == cW {
		goto G
	}
	c = 0
	e = d
	bB = b + 112 | 4
	bC = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	bD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	f = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[24])))
	if f == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
J:
	bF = m.Env.PyObject_Vectorcall(m, e, bB, bC, f)
	a = m.M
	if c == 0 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bF == 0 {
		goto a
	}
	i = bF
	goto A
K:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto L
	}
	cS = m.G18
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bv, cT)
	a = m.M
	if cU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	bw = Fn2378(m, ai)
	a = m.M
	if bw == 0 {
		goto a
	}
	d = bw
	goto v
d:
	bc = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[26])))
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ai, cO)
	a = m.M
	if h == 0 {
		goto K
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		d = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
	d = h
	goto v
y:
	if l2 != 1 {
		goto F
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN < 1073741824 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
N:
	cw = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aP {
		goto O
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aP + 1
O:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	ab = aQ
P:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR != 0 {
		ac = aR
		goto Q
	}
	cy = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aS {
		goto R
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aS + 1
R:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	ac = aT
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aU != 0 {
		ad = aU
		goto S
	}
	cA = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aV {
		goto T
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aV + 1
T:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	ad = aW
S:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		ae = aX
		goto U
	}
	cC = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aY {
		goto V
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aY + 1
V:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	ae = aZ
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 != 0 {
		af = a0
		goto W
	}
	cE = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a1 {
		goto X
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a1 + 1
X:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	af = a2
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 != 0 {
		ag = a3
		goto Y
	}
	cG = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a4 {
		goto Z
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a4 + 1
Z:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	ag = a5
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 != 0 {
		ah = a6
		goto aa
	}
	cI = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < a7 {
		goto ab
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a7 + 1
ab:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	ah = a8
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a9 != 0 {
		o = ad
		p = ac
		q = ae
		r = af
		s = ab
		t = ag
		u = ah
		v = a9
		goto d
	}
	cK = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ba {
		goto ac
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba + 1
ac:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	o = ad
	p = ac
	q = ae
	r = af
	s = ab
	t = ag
	u = ah
	v = bb
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
z:
	S = 0
	ca = m.G1
	cb = Fn2467(m, l3, l1+l2<<2, b+112, S, b+64, l2, Q, ca+69378, S)
	a = m.M
	if cb < S {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an != 0 {
		T = an
		goto ad
	}
	cc = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ao {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	T = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		U = aq
		goto af
	}
	ce = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ar {
		goto ag
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	U = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 0 {
		V = at
		goto ah
	}
	cg = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < au {
		goto ai
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	V = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw != 0 {
		W = aw
		goto aj
	}
	ci = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ax {
		goto ak
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	W = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az != 0 {
		X = az
		goto al
	}
	ck = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aA {
		goto am
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	X = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		Y = aC
		goto an
	}
	cm = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aD {
		goto ao
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	Y = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF != 0 {
		Z = aF
		goto ap
	}
	co = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aG {
		goto aq
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aG + 1
aq:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	Z = aH
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI != 0 {
		aa = aI
		goto ar
	}
	cq = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aJ {
		goto as
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aJ + 1
as:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	aa = aK
ar:
	if l2 != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cs != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 69378
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, k+99579, b+32)
	a = m.M
	goto e
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto z
M:
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aO != 0 {
		ab = aO
		goto P
	}
	goto N
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
au:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
av:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	c = ak
	e = aj
	bB = b + 112
	bC = 1
	goto H
I:
	if c == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b9, b, g, Q, R, am, S, ca, cb, an, cc, ao, cd, ap, T int32
	var aq, ce, ar, cf, as, U, at, cg, au, ch, av, V, aw, ci, ax, cj int32
	var ay, W, az, ck, aA, cl, aB, X, aC, cm, aD, cn, aE, Y, aF, co int32
	var aG, cp, aH, Z, aI, cq, aJ, cr, aK, aa, cs, k, ct, cu, cv, l int32
	var aL, aM, n, aN, aO, cw, aP, cx, aQ, ab, aR, cy, aS, cz, aT, ac int32
	var aU, cA, aV, cB, aW, ad, aX, cC, aY, cD, aZ, ae, a0, cE, a1, cF int32
	var a2, af, a3, cG, a4, cH, a5, ag, a6, cI, a7, cJ, a8, ah, a9, cK int32
	var ba, cL, bb, o, p, q, r, s, t, u, v, bc, cM, cN, ai, cO int32
	var h, bd, w, cP, cQ, cR, x, be, bf, y, bg, bh, z, bi, bj, A int32
	var bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, bu, bv int32
	var cS, cT, cU, bw, d, cV, cW, aj, ak, bx, by, bz, bA, c, e, bB int32
	var bC, bD, cX, f, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, i, F, bR, bS, G, bT, bU, H, bV, bW, I, bX, bY, J, bZ int32
	var b0, K, b1, b2, L, b3, b4, N, b5, b6, O, b7, b8, j int32
	var P, cY, cZ, c0, c1, c2 int64
	_, _ = cv, cR
	al = 0
	b9 = m.G0
	b = b9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	g = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	if l3 == al {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 68455
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 100125
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, w+99579, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	bu = m.G1
	Fn2362(m, bu+68429, 3161, bu+2486)
	a = m.M
	j = 0
c:
	m.G0 = b + 160
	return j
A:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		j = i
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		j = i
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = i
	goto c
a:
	bQ = m.G1
	Fn2362(m, bQ+68429, 3198, bQ+2486)
	a = m.M
	i = 0
	goto A
v:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G23
	if cV == cW {
		goto G
	}
	c = 0
	e = d
	bB = b + 112 | 4
	bC = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	bD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	f = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[33])))
	if f == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
J:
	bF = m.Env.PyObject_Vectorcall(m, e, bB, bC, f)
	a = m.M
	if c == 0 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bF == 0 {
		goto a
	}
	i = bF
	goto A
K:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto L
	}
	cS = m.G18
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bv, cT)
	a = m.M
	if cU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	bw = Fn2378(m, ai)
	a = m.M
	if bw == 0 {
		goto a
	}
	d = bw
	goto v
d:
	bc = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[26])))
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ai, cO)
	a = m.M
	if h == 0 {
		goto K
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		d = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
	d = h
	goto v
y:
	if l2 != 1 {
		goto F
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN < 1073741824 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
N:
	cw = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aP {
		goto O
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aP + 1
O:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	ab = aQ
P:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR != 0 {
		ac = aR
		goto Q
	}
	cy = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aS {
		goto R
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aS + 1
R:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	ac = aT
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aU != 0 {
		ad = aU
		goto S
	}
	cA = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aV {
		goto T
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aV + 1
T:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	ad = aW
S:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		ae = aX
		goto U
	}
	cC = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aY {
		goto V
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aY + 1
V:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	ae = aZ
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 != 0 {
		af = a0
		goto W
	}
	cE = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a1 {
		goto X
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a1 + 1
X:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	af = a2
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 != 0 {
		ag = a3
		goto Y
	}
	cG = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a4 {
		goto Z
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a4 + 1
Z:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	ag = a5
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 != 0 {
		ah = a6
		goto aa
	}
	cI = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < a7 {
		goto ab
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a7 + 1
ab:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	ah = a8
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a9 != 0 {
		o = ad
		p = ac
		q = ae
		r = af
		s = ab
		t = ag
		u = ah
		v = a9
		goto d
	}
	cK = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ba {
		goto ac
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba + 1
ac:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	o = ad
	p = ac
	q = ae
	r = af
	s = ab
	t = ag
	u = ah
	v = bb
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
z:
	S = 0
	ca = m.G1
	cb = Fn2467(m, l3, l1+l2<<2, b+112, S, b+64, l2, Q, ca+68455, S)
	a = m.M
	if cb < S {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an != 0 {
		T = an
		goto ad
	}
	cc = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ao {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	T = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		U = aq
		goto af
	}
	ce = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ar {
		goto ag
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	U = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 0 {
		V = at
		goto ah
	}
	cg = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < au {
		goto ai
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	V = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw != 0 {
		W = aw
		goto aj
	}
	ci = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ax {
		goto ak
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	W = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az != 0 {
		X = az
		goto al
	}
	ck = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aA {
		goto am
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	X = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		Y = aC
		goto an
	}
	cm = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aD {
		goto ao
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	Y = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF != 0 {
		Z = aF
		goto ap
	}
	co = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aG {
		goto aq
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aG + 1
aq:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	Z = aH
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI != 0 {
		aa = aI
		goto ar
	}
	cq = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aJ {
		goto as
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aJ + 1
as:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	aa = aK
ar:
	if l2 != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cs != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 68455
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, k+99579, b+32)
	a = m.M
	goto e
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto z
M:
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aO != 0 {
		ab = aO
		goto P
	}
	goto N
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
au:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
av:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	c = ak
	e = aj
	bB = b + 112
	bC = 1
	goto H
I:
	if c == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b9, b, g, Q, R, am, S, ca, cb, an, cc, ao, cd, ap, T int32
	var aq, ce, ar, cf, as, U, at, cg, au, ch, av, V, aw, ci, ax, cj int32
	var ay, W, az, ck, aA, cl, aB, X, aC, cm, aD, cn, aE, Y, aF, co int32
	var aG, cp, aH, Z, aI, cq, aJ, cr, aK, aa, cs, k, ct, cu, cv, l int32
	var aL, aM, n, aN, aO, cw, aP, cx, aQ, ab, aR, cy, aS, cz, aT, ac int32
	var aU, cA, aV, cB, aW, ad, aX, cC, aY, cD, aZ, ae, a0, cE, a1, cF int32
	var a2, af, a3, cG, a4, cH, a5, ag, a6, cI, a7, cJ, a8, ah, a9, cK int32
	var ba, cL, bb, o, p, q, r, s, t, u, v, bc, cM, cN, ai, cO int32
	var h, bd, w, cP, cQ, cR, x, be, bf, y, bg, bh, z, bi, bj, A int32
	var bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, bu, bv int32
	var cS, cT, cU, bw, d, cV, cW, aj, ak, bx, by, bz, bA, c, e, bB int32
	var bC, bD, cX, f, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, i, F, bR, bS, G, bT, bU, H, bV, bW, I, bX, bY, J, bZ int32
	var b0, K, b1, b2, L, b3, b4, N, b5, b6, O, b7, b8, j int32
	var P, cY, cZ, c0, c1, c2 int64
	_, _ = cv, cR
	al = 0
	b9 = m.G0
	b = b9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	g = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	if l3 == al {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 67150
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 100125
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, w+99579, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	bu = m.G1
	Fn2362(m, bu+67124, 4201, bu+2486)
	a = m.M
	j = 0
c:
	m.G0 = b + 160
	return j
A:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		j = i
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		j = i
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = i
	goto c
a:
	bQ = m.G1
	Fn2362(m, bQ+67124, 4243, bQ+2486)
	a = m.M
	i = 0
	goto A
v:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G23
	if cV == cW {
		goto G
	}
	c = 0
	e = d
	bB = b + 112 | 4
	bC = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	bD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	f = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[40])))
	if f == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
J:
	bF = m.Env.PyObject_Vectorcall(m, e, bB, bC, f)
	a = m.M
	if c == 0 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bF == 0 {
		goto a
	}
	i = bF
	goto A
K:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto L
	}
	cS = m.G18
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bv, cT)
	a = m.M
	if cU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	bw = Fn2378(m, ai)
	a = m.M
	if bw == 0 {
		goto a
	}
	d = bw
	goto v
d:
	bc = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[26])))
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ai, cO)
	a = m.M
	if h == 0 {
		goto K
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		d = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
	d = h
	goto v
y:
	if l2 != 1 {
		goto F
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN < 1073741824 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
N:
	cw = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aP {
		goto O
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aP + 1
O:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	ab = aQ
P:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR != 0 {
		ac = aR
		goto Q
	}
	cy = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aS {
		goto R
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aS + 1
R:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	ac = aT
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aU != 0 {
		ad = aU
		goto S
	}
	cA = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aV {
		goto T
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aV + 1
T:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	ad = aW
S:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		ae = aX
		goto U
	}
	cC = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aY {
		goto V
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aY + 1
V:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	ae = aZ
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 != 0 {
		af = a0
		goto W
	}
	cE = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a1 {
		goto X
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a1 + 1
X:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	af = a2
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 != 0 {
		ag = a3
		goto Y
	}
	cG = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a4 {
		goto Z
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a4 + 1
Z:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	ag = a5
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 != 0 {
		ah = a6
		goto aa
	}
	cI = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < a7 {
		goto ab
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a7 + 1
ab:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	ah = a8
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a9 != 0 {
		o = ad
		p = ac
		q = ae
		r = af
		s = ab
		t = ag
		u = ah
		v = a9
		goto d
	}
	cK = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ba {
		goto ac
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba + 1
ac:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	o = ad
	p = ac
	q = ae
	r = af
	s = ab
	t = ag
	u = ah
	v = bb
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
z:
	S = 0
	ca = m.G1
	cb = Fn2467(m, l3, l1+l2<<2, b+112, S, b+64, l2, Q, ca+67150, S)
	a = m.M
	if cb < S {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an != 0 {
		T = an
		goto ad
	}
	cc = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ao {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	T = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		U = aq
		goto af
	}
	ce = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ar {
		goto ag
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	U = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 0 {
		V = at
		goto ah
	}
	cg = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < au {
		goto ai
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	V = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw != 0 {
		W = aw
		goto aj
	}
	ci = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ax {
		goto ak
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	W = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az != 0 {
		X = az
		goto al
	}
	ck = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aA {
		goto am
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	X = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		Y = aC
		goto an
	}
	cm = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aD {
		goto ao
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	Y = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF != 0 {
		Z = aF
		goto ap
	}
	co = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aG {
		goto aq
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aG + 1
aq:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	Z = aH
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI != 0 {
		aa = aI
		goto ar
	}
	cq = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aJ {
		goto as
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aJ + 1
as:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	aa = aK
ar:
	if l2 != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cs != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 67150
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, k+99579, b+32)
	a = m.M
	goto e
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto z
M:
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aO != 0 {
		ab = aO
		goto P
	}
	goto N
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
au:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
av:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	c = ak
	e = aj
	bB = b + 112
	bC = 1
	goto H
I:
	if c == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bJ, b, bK, S, T, ao, bL, bM, t, F, bN, bO, bP, G, ap int32
	var c, aq, bQ, ar, bR, as, bS, H, bT, bU, bV, at, au, bW, y, U int32
	var av, aw, ax, bX, bY, ay, bZ, az, b0, b1, u, aA, aB, aC, b2, aD int32
	var b3, aE, b4, b5, j, f, aF, aG, aH, b6, b7, b8, b9, ca, aI, cb int32
	var cc, aJ, aK, aL, I, g, aM, aN, aO, cd, ce, cf, cg, ch, aP, ci int32
	var V, aQ, W, aR, cj, aS, aT, ck, aU, cl, aV, cm, cn, v, aW, aX int32
	var aY, aZ, co, a0, a1, cp, k, h, J, a2, K, a3, X, a4, cq, cr int32
	var cs, ct, cu, cv, cw, Y, cx, cy, a5, a6, a7, cz, Z, cA, cB, aa int32
	var a8, cC, cD, ab, w, ac, a9, ba, d, bb, cE, bc, cF, bd, cG, cH int32
	var z, x, be, cI, bf, cJ, bg, cK, cL, e, ad, bh, bi, ae, cM, bj int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, L, bk, bl, cY, bm int32
	var cZ, bn, c0, c1, l, af, c2, N, c3, c4, c5, bo, n, bp, bq, c6 int32
	var c7, c8, i, br, ag, c9, ah, da, db, bs, bt, dc, dd, de, ai, aj int32
	var ak, al, bu, bv, am, bw, bx, by, bz, bA, bB, o, bC, A, B, O int32
	var P, Q, p, q, r, s, df, bD, C, D, bE, bF, R, bG, bH, bI int32
	var E int32
	var dg int64
	_, _, _ = bP, bV, ca
	an = 0
	bJ = m.G0
	b = bJ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	bK = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dg
	if l3 == an {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto d
	}
	if S == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 100125
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, H+99579, b+16)
	a = m.M
d:
	bI = m.G1
	Fn2794(m, bI+83922, 384, bI+779)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
n:
	U = 385
	av = 0
	if y == av {
		o = U
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bX = m.G5
	if y == bX {
		goto p
	}
	bY = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[42])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if az == 0 {
		goto G
	}
	b0 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	u = b0
H:
	if u == 0 {
		o = U
		goto a
	}
	aA = m.Env.PyObject_Size(m, u)
	a = m.M
	if aA == -1 {
		A = u
		B = U
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if aA < 98 {
		goto p
	}
	b2 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[42])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aE == 0 {
		goto I
	}
	b4 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	j = b4
J:
	f = 388
	if j == 0 {
		o = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	if aG == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 0 {
		goto L
	}
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = m.G1
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, b7+58385, b)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	O = j
	P = f
	Q = aI
i:
	p = 0
	q = O
	r = P
	s = Q
c:
	Fn2762(m, q)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn2762(m, df)
	a = m.M
	Fn2762(m, s)
	a = m.M
	bD = m.G1
	Fn2794(m, bD+83922, r, bD+779)
	a = m.M
	C = p
	D = av
M:
	if C == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		E = D
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		E = D
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		E = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = D
	goto f
N:
	bW = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	y = bW
	goto n
O:
	if t == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
k:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[42])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if as == aq {
		goto N
	}
	bS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	y = bS
	goto n
l:
	if l2 != 1 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c = G
	goto k
m:
	bL = m.G1
	bM = Fn2901(m, l3, l1+l2<<2, b+80, b+76, l2, S, bL+84038)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bM < 0 {
		goto O
	}
	if l2 != 0 {
		c = t
		goto k
	}
	if t != 0 {
		c = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 100125
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, F+99579, b+48)
	a = m.M
	goto d
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto m
e:
	O = A
	P = B
	Q = 0
	goto i
a:
	bC = 0
	O = bC
	P = o
	Q = bC
	goto i
g:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	cE = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[43])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bd == bb {
		goto R
	}
	cG = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	z = cG
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	x = 392
	be = 0
	if z != 0 {
		goto T
	}
	p = d
	q = 0
	r = x
	s = be
	goto c
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	cp = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[44])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J != 0 {
		goto U
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a2 < 1073741824 {
		X = k
		a4 = a2
		goto t
	}
	w = k
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a9 {
		d = w
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ba
	if ba != 0 {
		d = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = w
	goto g
p:
	ck = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[42])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aV == 0 {
		goto V
	}
	cm = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	v = cm
W:
	aW = 390
	if v == 0 {
		o = aW
		goto a
	}
	aX = m.Env.PyObject_Repr(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	if aX == 0 {
		A = v
		B = aW
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	co = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = co
	goto g
G:
	b1 = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	u = b1
	goto H
I:
	b5 = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	j = b5
	goto J
L:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[45])))
	aJ = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	if aJ == 0 {
		A = j
		B = f
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = m.Env.PyObject_Repr(m, I)
	a = m.M
	if g == 0 {
		o = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	cd = m.G5
	if g == cd {
		ce = m.G1
		cf = m.G15
		cg = *(*int32)(unsafe.Add(a, uint32(cf)))
		m.Env.PyErr_SetString(m, cg, ce+57993)
		a = m.M
		ch = m.G5
		O = ch
		P = f
		Q = aO
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 < aP {
		goto X
	}
	ci = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[46])))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aQ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto r
X:
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if W&32 == 0 {
		goto Z
	}
	if W&64 != 0 {
		goto aa
	}
	aR = 28
ab:
	aS = g + aR
ac:
	aT = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(W)>>2)&7, aS, aP+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	if aT != 0 {
		goto r
	}
	A = g
	B = f
	goto e
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aS = cj
	goto ac
aa:
	aR = 20
	goto ab
V:
	cn = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	v = cn
	goto W
ad:
	if J <= K^2147483647 {
		goto ae
	}
	cq = m.G1
	cr = m.G24
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.Env.PyErr_SetString(m, cs, cq+11009)
	a = m.M
	o = f
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + 1
	w = X
	goto h
U:
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if K != 0 {
		goto ad
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a3 {
		w = h
		goto h
	}
	X = h
	a4 = a3
	goto t
ae:
	if h == k {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if ct != 1 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cu != -1 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = m.G14
	if cv != cw {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Y&3 != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cy = m.G14
	if cx != cy {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a6 = 2
	a7 = 7
	if uint32(int32(uint32(Y)>>(uint(a6)%32))&a7) < uint32(int32(uint32(a5)>>(uint(a6)%32))&a7) {
		goto b
	}
	if Y&64 == 0 {
		goto af
	}
	if a5&64 == 0 {
		goto b
	}
af:
	cz = m.Env.PyUnicode_Resize(m, b+108, K+J)
	a = m.M
	if cz != 0 {
		o = f
		goto a
	}
	Z = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cB = m.Env.PyUnicode_CopyCharacters(m, cA, J, k, Z, K)
	a = m.M
	if cB < Z {
		A = Z
		B = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		w = aa
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = cC
ag:
	if ab == 0 {
		o = f
		goto a
	}
	w = ab
	goto h
b:
	cD = m.Env.PyUnicode_Concat(m, h, k)
	a = m.M
	ab = cD
	goto ag
R:
	cH = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	z = cH
	goto S
T:
	cI = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[47])))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bg == 0 {
		goto ah
	}
	cK = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, z, bf)
	a = m.M
	e = cK
ai:
	if e != 0 {
		goto aj
	}
	p = d
	q = 0
	r = x
	s = be
	goto c
ah:
	cL = m.Env.PyObject_GetAttr(m, z, bf)
	a = m.M
	e = cL
	goto ai
aj:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G14
	if ae != cM {
		goto ak
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bj + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
am:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[48])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bn == 0 {
		goto an
	}
	c0 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	l = c0
ao:
	af = 0
	if l != 0 {
		goto ap
	}
	p = d
	q = 0
	r = x
	s = af
	goto c
ak:
	cN = m.G12
	if ae != cN {
		goto aq
	}
	cO = m.G12
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
	cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	L = cQ
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		goto am
	}
	p = d
	q = e
	r = x
	s = 0
	goto c
aq:
	cR = m.G34
	if ae == cR {
		cS = m.G34
		cT = *(*int32)(unsafe.Add(a, uint32(cS)+44))
		cU = m.T0[cT].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		L = cU
		goto z
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[46])))
	cX = m.Env.PyObject_Format(m, e, cW)
	a = m.M
	L = cX
	goto z
an:
	c1 = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	l = c1
	goto ao
ap:
	c2 = m.G1
	N = m.Env.PyObject_Repr(m, l)
	a = m.M
	if N == 0 {
		p = d
		q = l
		r = x
		s = af
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[46])))
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c5 = m.G14
	if c4 == c5 {
		n = N
		goto ar
	}
	bo = Fn2941(m, N, c3)
	a = m.M
	if bo == 0 {
		p = d
		q = l
		r = x
		s = af
		goto c
	}
	n = bo
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	c6 = m.G5
	if d != c6 {
		i = d
		goto as
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[49])))
	i = c8
as:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
at:
	ag = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	da = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = da
	db = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = db
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	bt = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	de = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = 25
	aj = 31
	ak = 2
	al = 7
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = Fn2942(m, b+80, 6, dc+dd+de+21, bt<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(bt)>>(uint(ak)%32))&al|(bs<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(bs)>>(uint(ak)%32))&al)|(bu<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(bu)>>(uint(ak)%32))&al))
	a = m.M
	if bv == 0 {
		p = d
		q = i
		r = x
		s = n
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto C
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto D
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	C = d
	D = bv
	goto M
}
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bx, b, aj, y, ak, O, al, P, am, Q, an, by, bz, R, ao int32
	var S, ap, T, aq, z, bA, bB, bC, bD, bE, ar, as, U, V, bF, W int32
	var X, n, o, bG, bH, bI, bJ, at, bK, au, av, Y, d, bL, aw, ax int32
	var bM, bN, bO, bP, bQ, bR, ay, bS, bT, az, bU, bV, bW, A, i, bX int32
	var aA, B, aB, C, aC, aD, aE, aF, bY, bZ, b0, b1, aG, b2, b3, e int32
	var g, aH, b4, b5, b6, Z, b7, aI, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, q, h, aJ, ck, cl, cm, aK, r, aL, aM, cn, co int32
	var aa, ab, aN, aO, aP, aQ, aR, s, ac, aS, t, aT, aU, aV, aW, D int32
	var aX, aY, aZ, f, a0, cp, cq, cr, a1, a2, ad, cs, a3, ae, ct, u int32
	var cu, v, a4, a5, cv, cw, E, a6, a7, a8, a9, ba, bb, cx, bc, cy int32
	var cz, bd, cA, cB, cC, cD, cE, af, ag, j, p, k, be, bf, bg, bh int32
	var c, bi, ah, bj, F, G, bk, bl, l, H, bm, bn, I, bo, bp, w int32
	var J, cF, cG, cH, K, bq, br, L, bs, bt, N, bu, bv, bw, x int32
	var cI, cJ int64
	_, _, _, _, _, _, _, _ = bC, bO, bW, b0, b6, cr, cE, cH
	ai = 0
	bx = m.G0
	b = bx - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	aj = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	if l3 == ai {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto o
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z + 66007
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 20997
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, z+99579, b+96)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if L == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if N == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bw = m.G1
	Fn2794(m, bw+65960, 1999, bw+779)
	a = m.M
	x = 0
e:
	m.G0 = b + 208
	return x
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if K == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J + 66007
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J + 20997
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, J+99579, b+128)
	a = m.M
	goto c
J:
	w = o + 2
	goto b
K:
	w = o + 3
	goto b
L:
	w = l2 + V
	goto b
f:
	bK = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+192))
	av = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[55])))
	if bL == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if aw != 0 {
		goto M
	}
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 30439
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, ax+54049, b+80)
	a = m.M
	c = 2001
a:
	bi = m.G1
	Fn2794(m, bi+65960, c, bi+779)
	a = m.M
	ah = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bj == ah {
		l = ah
		goto j
	}
	F = ah
	G = bj
N:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		l = F
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		l = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = F
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if H == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if I == 0 {
		x = l
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		x = l
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		x = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = l
	goto e
s:
	ar = 3
	as = l2 & ar
	if as == ar {
		X = l2
		goto O
	}
	U = b + 184 + l2<<2
	V = 0
P:
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if bF == 0 {
		goto L
	}
	W = V + 1
	if as^W != 3 {
		U = U + 4
		V = W
		goto P
	}
	X = l2 + W
O:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 184 + X<<2
	o = X
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if bG == 0 {
		w = o
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bH != 0 {
		goto R
	}
	w = o + 1
	goto b
G:
	bD = m.G1
	bE = Fn2901(m, l3, ak, b+160, b+184, l2, y, bD+66007)
	a = m.M
	if bE < 0 {
		goto c
	}
	goto s
o:
	if l2 != 3 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = T
	goto f
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Q
	by = m.G1
	bz = Fn2901(m, l3, ak, b+160, b+184, l2, y, by+66007)
	a = m.M
	if bz < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = O
	goto q
R:
	bI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bI == 0 {
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bJ == 0 {
		goto K
	}
	at = o + 4
	if at != 3 {
		n = n + 16
		o = at
		goto Q
	}
	goto f
r:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bS != 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bT != 0 {
		goto Y
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 45640
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, az+54049, b)
	a = m.M
	c = 2003
	goto a
M:
	bP = m.G5
	if aw != bP {
		goto r
	}
	bQ = m.G37
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ay = 0
	Fn2831(m, bR, ay, ay)
	a = m.M
	c = 2001
	goto a
g:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if k == 0 {
		c = j
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		c = j
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = j
	goto a
l:
	j = af
	p = ag
	k = 0
	goto g
v:
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = m.G1
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, cB+58385, b+48)
	a = m.M
	af = 2006
	ag = f
	goto l
Z:
	if 1073741823 < B {
		c = A
		goto a
	}
	bd = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = A
	goto a
t:
	f = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if f != 0 {
		goto aa
	}
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + 30439
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, a0+54049, b+32)
	a = m.M
	c = 2006
	goto a
Y:
	A = 2003
	i = Fn2993(m, au, av)
	a = m.M
	if i == 0 {
		c = A
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = Fn2915(m, bX, i, 1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA == 0 {
		goto Z
	}
	if 1073741823 < B {
		goto w
	}
	aB = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	if C == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aE == 0 {
		aF = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF + 45636
		bY = m.G16
		bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
		b0 = m.Env.PyErr_Format(m, bZ, aF+54049, b+16)
		a = m.M
		c = 2004
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = Fn2963(m, b1, aE)
	a = m.M
	if !(0 <= aG) {
		c = 2004
		goto a
	}
	if aG == 0 {
		goto t
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[56])))
	e = Fn2776(m, b3)
	a = m.M
	if e == 0 {
		c = 2005
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if g == 0 {
		aH = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH + 45636
		b4 = m.G16
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
		b6 = m.Env.PyErr_Format(m, b5, aH+54049, b+64)
		a = m.M
		af = 2005
		ag = e
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G14
	if Z != b7 {
		goto ab
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		h = g
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	q = b8
n:
	if q != 0 {
		h = q
		goto x
	}
	af = 2005
	ag = e
	goto l
x:
	aJ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = Fn2942(m, b+160, 3, cm+38, aK<<25>>31+int32(uint32(aK)>>2)&7)
	a = m.M
	if r != 0 {
		goto ac
	}
	j = 2005
	p = e
	k = h
	goto g
ab:
	b9 = m.G12
	if Z == b9 {
		ca = m.G12
		cb = *(*int32)(unsafe.Add(a, uint32(ca)+44))
		cc = m.T0[cb].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		q = cc
		goto n
	}
	cd = m.G34
	if Z == cd {
		ce = m.G34
		cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
		cg = m.T0[cf].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		q = cg
		goto n
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[46])))
	cj = m.Env.PyObject_Format(m, g, ci)
	a = m.M
	q = cj
	goto n
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = m.G23
	if cn == co {
		goto ad
	}
	aR = b + 204
	s = e
	ac = 0
	aS = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	t = Fn2784(m, s, aR, aS, 0)
	a = m.M
	Fn2762(m, ac)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	D = 2005
	if t == 0 {
		c = D
		goto a
	}
	aX = 0
	Fn2831(m, t, aX, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		c = D
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = D
	goto a
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
af:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
ag:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aR = b + 200
	s = aa
	ac = ab
	aS = 2
	goto ae
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a1 + 1
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if ad == 0 {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if cs == 0 {
		goto v
	}
	a3 = 2006
	ae = 0
	ct = m.G5
	u = m.Env.PySlice_New(m, av, au, ct)
	a = m.M
	if u == ae {
		j = a3
		p = f
		k = ae
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	v = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, Y, u)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if v == 0 {
		j = a3
		p = f
		k = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	E = m.Env.PyObject_VectorcallMethod(m, cw, b+200, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if E == 0 {
		c = 2006
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	cx = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < bc {
		goto ai
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = bc + 1
ai:
	cz = m.G5
	F = cz
	G = Y
	goto N
}
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bs, b, ap, x, aq, Q, ar, R, as, S, at, bt, bu, T, au int32
	var U, av, V, aw, y, bv, bw, bx, by, bz, ax, ay, W, X, bA, Y int32
	var Z, j, k, bB, bC, bD, bE, az, bF, z, A, d, bG, bH, bI, aA int32
	var bJ, bK, aB, bL, bM, aC, aD, n, bN, bO, aE, aF, aG, bP, aa, bQ int32
	var o, aH, aI, bR, bS, bT, aJ, e, p, bU, aK, bV, bW, bX, ab, bY int32
	var bZ, aL, b0, b1, aM, b2, B, ac, aN, aO, aP, aQ, q, b3, aR, ad int32
	var ae, af, b4, b5, ag, aS, b6, ah, b7, b8, aT, b9, ca, cb, cc, cd int32
	var ce, cf, cg, aU, ch, ci, aV, cj, ck, cl, cm, cn, co, aW, cp, cq int32
	var cr, cs, ct, cu, aX, ai, cv, cw, l, aY, c, aZ, a0, cx, cy, cz int32
	var cA, a1, a2, a3, h, a4, cB, i, cC, a5, cD, C, aj, D, cE, cF int32
	var ak, a6, cG, E, a7, cH, cI, a8, cJ, a9, ba, bb, cK, cL, bc, cM int32
	var cN, r, bd, F, G, H, al, am, an, be, g, f, I, bf, bg, J int32
	var bh, bi, K, bj, bk, s, L, cO, cP, cQ, N, bl, bm, O, bn, bo int32
	var P, bp, bq, br, t, u int32
	var cR, cS int64
	var cT, cU, v, w float64
	_, _ = bx, cQ
	ao = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ap = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == ao {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto f
	}
	if x == 0 {
		goto u
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 44143
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 20997
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, y+99579, b)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	br = m.G1
	Fn3208(m, br+44136, 19, br+2168)
	a = m.M
	t = 0
	u = b
h:
	m.G0 = u + 96
	return t
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 44143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 20997
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, L+99579, b+32)
	a = m.M
	goto f
K:
	s = k + 2
	goto e
L:
	s = k + 3
	goto e
M:
	s = l2 + X
	goto e
i:
	bF = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[62])))
	if bG == 0 {
		goto x
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+87)))
	if bI&8 != 0 {
		goto x
	}
	aA = 0
	bJ = m.G37
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Fn3265(m, bK, aA)
	a = m.M
	G = 26
	H = aA
n:
	al = 0
	am = G
	an = H
y:
	Fn3195(m, al)
	a = m.M
	Fn3195(m, an)
	a = m.M
	be = m.G1
	Fn3208(m, be+44136, am, be+2168)
	a = m.M
	g = 0
	f = b
c:
	I = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if I == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if J == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if K == 0 {
		t = g
		u = f
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		t = g
		u = f
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		t = g
		u = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = g
	u = f
	goto h
z:
	ax = 3
	ay = l2 & ax
	if ay == ax {
		Z = l2
		goto N
	}
	W = b + 80 + l2<<2
	X = 0
O:
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if bA == 0 {
		goto M
	}
	Y = X + 1
	if ay^Y != 3 {
		W = W + 4
		X = Y
		goto O
	}
	Z = l2 + Y
N:
	if uint32(l2) < 3 {
		goto i
	}
	j = b + 80 + Z<<2
	k = Z
P:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if bB == 0 {
		s = k
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bC != 0 {
		goto Q
	}
	s = k + 1
	goto e
H:
	by = m.G1
	bz = Fn3264(m, l3, aq, b+64, b+80, l2, x, by+44143)
	a = m.M
	if bz < 0 {
		goto f
	}
	goto z
u:
	if l2 != 3 {
		goto J
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto i
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bt = m.G1
	bu = Fn3264(m, l3, aq, b+64, b+80, l2, x, bt+44143)
	a = m.M
	if bu < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto z
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto v
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto w
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bD == 0 {
		goto K
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bE == 0 {
		goto L
	}
	az = k + 4
	if az != 3 {
		j = j + 16
		k = az
		goto P
	}
	goto i
x:
	aB = 0
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[63])))
	aC = m.Env.PySequence_Contains(m, bM, d)
	a = m.M
	if !(aB <= aC) {
		G = 27
		H = aB
		goto n
	}
	if aC != 1 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		g = A
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
	g = A
	f = b
	goto c
X:
	n = 0
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[64])))
	aE = Fn3266(m, d, bO)
	a = m.M
	if !(n <= aE) {
		G = 30
		H = n
		goto n
	}
	if aE == 0 {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if aF <= 1073741823 {
		goto Z
	}
	g = z
	f = b
	goto c
Y:
	aG = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[65])))
	aa = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[66])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bP, aa, bQ)
	a = m.M
	if o == 0 {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		e = o
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	e = o
A:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = m.G34
	if p != bU {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G34
	if aK != bV {
		goto ac
	}
	cT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bW = m.G9
	if base.F64_ne(cU, cT) != 0 {
		goto b
	}
	c = bW
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cx = m.G9
	if c == cx {
		goto C
	}
	cy = m.G10
	if c == cy {
		goto C
	}
	cz = m.G5
	if c != cz {
		goto ad
	}
C:
	cA = m.G9
	a3 = base.B2i32(c == cA)
ae:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 != 0 {
		goto af
	}
	if 1073741823 < h {
		goto D
	}
	a4 = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	cB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[67])))
	cC = m.G5
	if i == cC {
		goto E
	}
	if i == d {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G13
	if a5 != cD {
		goto ag
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C < aj {
		goto ah
	}
	D = aj
ai:
	if D != 0 {
		goto aj
	}
	if C == 0 {
		goto j
	}
q:
	cN = m.G9
	r = cN
ak:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		g = r
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
	g = r
	f = b
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(z))) = aF + 1
	g = z
	f = b
	goto c
k:
	G = 32
	H = F
	goto n
aa:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto al
	}
	bR = m.G18
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aI, bS)
	a = m.M
	if bT == 0 {
		F = n
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aJ = Fn3222(m, aa)
	a = m.M
	if aJ == 0 {
		F = n
		goto k
	}
	e = aJ
	goto A
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
	c = l
	goto a
s:
	cw = m.G10
	l = cw
	goto r
t:
	cv = m.G9
	if ai == 0 {
		l = cv
		goto r
	}
	goto s
d:
	aX = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if aX != 0 {
		c = aX
		goto a
	}
	al = e
	am = 32
	an = n
	goto y
am:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = ct - cu
	goto t
an:
	ca = m.G14
	if p != ca {
		goto ao
	}
	cb = m.G9
	if d == e {
		c = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G14
	if cc != cd {
		goto d
	}
	ce = m.G10
	cf = m.G9
	cg = m.Env.PyUnicode_Equal(m, d, e)
	a = m.M
	if cg != 0 {
		goto ap
	}
	aU = ce
aq:
	c = aU
	goto a
b:
	b9 = m.G10
	c = b9
	goto a
ab:
	b0 = m.G12
	if p != b0 {
		goto an
	}
	b1 = m.G9
	if d == e {
		c = b1
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G12
	if aM != b2 {
		goto ar
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != ac {
		goto as
	}
	q = int32(uint32(B) >> 3)
at:
	b3 = m.G9
	if q == 0 {
		l = b3
		goto r
	}
	if q == 1 {
		goto am
	}
	aR = q<<2 + 8
	ad = d + aR
	ae = q
	af = e + aR
au:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = b4 - b5
	if uint32(ae) < 2 {
		ai = ag
		goto t
	}
	aS = -4
	if ag == 0 {
		ad = ad + aS
		ae = ae + -1
		af = af + aS
		goto au
	}
	ai = ag
	goto t
ac:
	bX = m.G12
	if aK != bX {
		goto d
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ab) {
		goto av
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bZ = m.G9
	if base.F64_ne(v, base.F64_convert_i32_s(bY*(1-ab&3))) != 0 {
		goto b
	}
	c = bZ
	goto a
av:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aL = ab & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto aw
	}
	if 1 < uint32(aL) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) == 0 {
		goto d
	}
	goto b
aw:
	if aL == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto b
ar:
	b6 = m.G34
	if aM != b6 {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ah) {
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = m.G9
	if base.F64_ne(w, base.F64_convert_i32_s(b7*(1-ah&3))) != 0 {
		goto b
	}
	c = b8
	goto a
as:
	aN = 3
	aO = B & aN
	if aO != ac&aN {
		goto s
	}
	aP = 3
	aQ = int32(uint32(B) >> (uint(aP) % 32))
	if base.B2i32(aQ-int32(uint32(ac)>>(uint(aP)%32)) != 0)&base.B2i32(aO != 1) != 0 {
		goto s
	}
	q = aQ
	goto at
ax:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto b
	}
	aT = ah & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto ay
	}
	if 1 < uint32(aT) {
		goto b
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto d
ay:
	if aT == 0 {
		goto b
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto b
ao:
	ch = m.G13
	if p != ch {
		goto az
	}
	ci = m.G9
	if d == e {
		c = ci
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G13
	if aV != cj {
		goto aA
	}
	ck = Fn3267(m, d, e)
	a = m.M
	c = ck
	goto a
ap:
	aU = cf
	goto aq
az:
	cn = m.G36
	if p != cn {
		goto d
	}
	co = m.G9
	if d == e {
		c = co
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = m.G36
	if aW != cp {
		goto aB
	}
	cq = Fn3269(m, d, e)
	a = m.M
	c = cq
	goto a
aA:
	cl = m.G36
	if aV != cl {
		goto d
	}
	cm = Fn3268(m, d, e)
	a = m.M
	c = cm
	goto a
aB:
	cr = m.G13
	if aW != cr {
		goto d
	}
	cs = Fn3270(m, d, e)
	a = m.M
	c = cs
	goto a
ad:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ae
	}
	al = a1
	am = 32
	an = c
	goto y
j:
	bb = 0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[68])))
	bc = Fn3273(m, d, cL)
	a = m.M
	if bc < bb {
		F = bb
		goto k
	}
	cM = m.G10
	if bc != 0 {
		r = cM
		goto ak
	}
	goto q
F:
	if ba == 0 {
		goto q
	}
	goto j
af:
	if 1073741823 < h {
		g = c
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		g = c
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		g = c
		f = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = c
	f = b
	goto c
E:
	a8 = 0
	cJ = m.Env.PyObject_RichCompare(m, i, d, int32(1))
	a = m.M
	a9 = Fn3272(m, cJ)
	a = m.M
	if a9 < a8 {
		F = a8
		goto k
	}
	ba = a9
	goto F
ag:
	cH = m.G36
	if a5 != cH {
		goto E
	}
	cI = Fn3271(m, i, d)
	a = m.M
	ba = cI
	goto F
aj:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ak = cE - cF
	if D < 2 {
		E = ak
		goto G
	}
	if ak != 0 {
		E = ak
		goto G
	}
	a6 = 16
	cG = m.Env.Memcmp(m, i+a6, d+a6, D)
	a = m.M
	E = cG
G:
	if E != 0 {
		goto aC
	}
	a7 = C - aj
aD:
	if 1 <= a7 {
		goto q
	}
	goto j
ah:
	D = C
	goto ai
aC:
	a7 = E
	goto aD
}
func Fn3629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bC, c, bD, N, O, W, bE, bF, t, D, bG, bH, bI, E, X int32
	var A, Y, F, Z, bJ, aa, ab, y, bK, G, bL, bM, bN, ac, ad, bO int32
	var ae, af, ag, ah, ai, aj, d, P, ak, al, am, B, bP, bQ, bR, bS int32
	var b, e, an, bT, Q, bU, bV, bW, ao, bX, bY, i, ap, aq, bZ, ar int32
	var b0, as, b1, b2, at, au, av, f, aw, b3, R, b4, b5, b6, ax, b7 int32
	var b8, j, ay, az, b9, aA, ca, aB, cb, cc, aC, aD, aE, g, aF, cd int32
	var S, ce, cf, cg, aG, ch, ci, k, aH, aI, cj, aJ, ck, aK, cl, cm int32
	var aL, aM, aN, h, aO, cn, T, co, cp, cq, aP, cr, cs, l, aQ, aR int32
	var ct, aS, cu, aT, cv, cw, aU, aV, aW, u, aX, cx, cy, cz, cA, aY int32
	var cB, cC, aZ, v, a0, a1, cD, a2, cE, a3, cF, cG, a4, a5, a6, w int32
	var a7, a8, H, cH, cI, a9, ba, n, bb, bc, cJ, bd, cK, be, cL, cM int32
	var bf, bg, bh, cN, bi, bj, cO, bk, cP, cQ, bl, bm, bn, o, p, bo int32
	var bp, q, r, bq, br, bs, bt, z, bu, cR, U, I, bv, J, K, bw int32
	var x, s, bx, by, L, bz, bA, C int32
	var cS, bB int64
	_, _, _ = bI, bK, bN
	V = 0
	bC = m.G0
	c = bC - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = V
	bD = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cS
	if l3 == V {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 37369
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + 100125
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, G+99579, c)
	a = m.M
a:
	aj = m.G1
	Fn3569(m, aj+37346, 12, aj+2468)
	a = m.M
	C = 0
f:
	m.G0 = c + 80
	return C
b:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if L == 0 {
		C = s
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		C = s
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		C = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = s
	goto f
g:
	bw = m.G1
	Fn3569(m, bw+37346, K, bw+2468)
	a = m.M
	x = J
	s = 0
	goto b
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = al + 1
H:
	am = m.Env.PySet_New(m, int32(0))
	a = m.M
	if am != 0 {
		goto I
	}
	J = d
	K = 13
	goto g
m:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+152))
	ae = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	af = 12
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		J = ag
		K = af
		goto g
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	J = ai
	K = af
	goto g
J:
	if t == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
h:
	Y = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[70])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[71])))
	if Z < 1 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bJ != 20 {
		goto m
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[71]))) = ab
	y = *(*int32)(unsafe.Add(a, uint32(aa+867892+ab<<2)+1020))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(y))) = bB
	bK = m.Env.PyObject_Init(m, y, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	d = y
	goto l
i:
	if l2 != 1 {
		goto F
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	A = E
	goto h
j:
	bE = m.G1
	bF = Fn3624(m, l3, l1+l2<<2, c+64, c+76, l2, N, bE+37369)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bF < 0 {
		goto J
	}
	if l2 != 0 {
		A = t
		goto h
	}
	if t != 0 {
		A = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 37369
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D + 100125
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, D+99579, c+32)
	a = m.M
	goto a
E:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	B = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72])))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	b = Fn3564(m, B+705328, bP, d, bQ, bR, bS)
	a = m.M
	if b == 0 {
		J = d
		K = 15
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
M:
	bT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[76])))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+87)))
	if bV&16 == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ao == 0 {
		goto n
	}
	bX = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	i = bX
N:
	if i != 0 {
		goto O
	}
	q = e
	r = 27
c:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		z = r
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		z = r
		goto d
	}
	bs = q
	bt = r
P:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	z = bt
d:
	bu = m.G1
	Fn3569(m, bu+37346, z, bu+2468)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	U = cR
	I = 0
Q:
	if 1073741823 < U {
		x = d
		s = I
		goto b
	}
	bv = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		x = d
		s = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	x = d
	s = I
	goto b
n:
	bY = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	i = bY
	goto N
O:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bZ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[76])))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if as == 0 {
		goto R
	}
	b1 = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, b, ar, i)
	a = m.M
	at = b1
S:
	if 0 <= at {
		goto T
	}
	o = i
	p = 27
e:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		z = p
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		z = p
		goto d
	}
	bs = o
	bt = p
	goto P
R:
	b2 = m.Env.PyObject_SetAttr(m, b, ar, i)
	a = m.M
	at = b2
	goto S
T:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
U:
	b3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[77])))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+87)))
	if b5&16 == 0 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ax == 0 {
		goto q
	}
	b7 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	j = b7
V:
	if j != 0 {
		goto W
	}
	o = f
	p = 28
	goto e
q:
	b8 = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	j = b8
	goto V
W:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	b9 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[77])))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aB == 0 {
		goto X
	}
	cb = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, b, aA, j)
	a = m.M
	aC = cb
Y:
	if 0 <= aC {
		goto Z
	}
	q = j
	r = 28
	goto c
X:
	cc = m.Env.PyObject_SetAttr(m, b, aA, j)
	a = m.M
	aC = cc
	goto Y
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
aa:
	cd = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[78])))
	ce = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+87)))
	if cf&16 == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aG == 0 {
		goto t
	}
	ch = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	k = ch
ab:
	if k != 0 {
		goto ac
	}
	q = g
	r = 29
	goto c
t:
	ci = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	k = ci
	goto ab
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cj = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[78])))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+76))
	if aK == 0 {
		goto ad
	}
	cl = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, b, aJ, k)
	a = m.M
	aL = cl
ae:
	if 0 <= aL {
		goto af
	}
	o = k
	p = 29
	goto e
ad:
	cm = m.Env.PyObject_SetAttr(m, b, aJ, k)
	a = m.M
	aL = cm
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
ag:
	cn = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[79])))
	co = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+87)))
	if cp&16 == 0 {
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aP == 0 {
		goto w
	}
	cr = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, T)
	a = m.M
	l = cr
ah:
	if l != 0 {
		goto ai
	}
	o = h
	p = 30
	goto e
w:
	cs = m.Env.PyObject_GetAttr(m, h, T)
	a = m.M
	l = cs
	goto ah
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	ct = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[79])))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if aT == 0 {
		goto aj
	}
	cv = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, b, aS, l)
	a = m.M
	aU = cv
ak:
	if 0 <= aU {
		goto al
	}
	q = l
	r = 30
	goto c
aj:
	cw = m.Env.PyObject_SetAttr(m, b, aS, l)
	a = m.M
	aU = cw
	goto ak
al:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
am:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[80])))
	cz = m.Env.PyObject_GetOptionalAttr(m, u, cy, c+64)
	a = m.M
	if cz != 0 {
		goto an
	}
	cA = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aY {
		goto ao
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aY + 1
ao:
	cC = m.G5
	v = cC
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	cD = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[80])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if a3 == 0 {
		goto aq
	}
	cF = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, b, a2, v)
	a = m.M
	a4 = cF
ar:
	if 0 <= a4 {
		goto as
	}
	o = v
	p = 31
	goto e
an:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aZ != 0 {
		v = aZ
		goto ap
	}
	q = u
	r = 31
	goto c
aq:
	cG = m.Env.PyObject_SetAttr(m, b, a2, v)
	a = m.M
	a4 = cG
	goto ar
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a7 + 1
at:
	a8 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[81])))
	cH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[82])))
	cI = m.Env.PyObject_GetOptionalAttr(m, w, cH, c+64)
	a = m.M
	if cI != 0 {
		goto au
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		n = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a9 + 1
	n = H
B:
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	cJ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[82])))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if be == 0 {
		goto av
	}
	cL = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, b, bd, n)
	a = m.M
	bf = cL
aw:
	if 0 <= bf {
		goto ax
	}
	q = n
	r = 32
	goto c
au:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ba != 0 {
		n = ba
		goto B
	}
	o = w
	p = 32
	goto e
av:
	cM = m.Env.PyObject_SetAttr(m, b, bd, n)
	a = m.M
	bf = cM
	goto aw
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cN = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[83])))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if bk == 0 {
		goto ay
	}
	cP = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, b, bi, bj)
	a = m.M
	bl = cP
az:
	if 0 <= bl {
		goto aA
	}
	z = 33
	goto d
ay:
	cQ = m.Env.PyObject_SetAttr(m, b, bi, bj)
	a = m.M
	bl = cQ
	goto az
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(bm <= 1073741823) {
		x = d
		s = b
		goto b
	}
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	U = bn
	I = b
	goto Q
}
func Fn3887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bG, b, bH, Q, R, ag, bI, bJ, q, B, bK, bL, bM, C, ah int32
	var i, ai, bN, S, bO, u, aj, D, bP, bQ, bR, ak, al, am, bS, bT int32
	var bU, an, j, bV, bW, ao, bX, bY, ap, d, aq, ar, bZ, as, at, au int32
	var av, l, b0, T, r, b1, aw, U, ax, V, ay, b2, E, g, h, az int32
	var b3, b4, v, w, aA, aB, W, X, aC, aD, n, F, s, G, Y, c int32
	var aE, aF, aG, aH, b5, x, b6, b7, Z, b8, b9, ca, cb, aI, aJ, aK int32
	var aL, aM, k, cc, cd, ce, cf, cg, aa, aN, aO, aP, aQ, aR, ch, ci int32
	var H, aS, aT, aU, aV, aW, aX, cj, ck, I, aY, aZ, a0, a1, a2, cl int32
	var a3, cm, a4, J, a5, a6, a7, a8, cn, a9, co, ba, cp, cq, y, z int32
	var cr, t, o, cs, bb, ct, cu, cv, cw, cx, ab, bc, ac, bd, cy, be int32
	var ad, bf, cz, cA, ae, cB, K, bg, L, bh, bi, cC, bj, cD, bk, N int32
	var bl, bm, bn, bo, cE, bp, cF, bq, cG, cH, br, O, bs, bt, bu, bv int32
	var bw, bx, by, e, f, bz, bA, bB, bC, p, P, bD, bE, bF, A int32
	var cI int64
	_, _ = bM, bR
	af = 0
	bG = m.G0
	b = bG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bH = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	if l3 == af {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 50071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 100125
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, D+99579, b)
	a = m.M
b:
	bF = m.G1
	Fn3764(m, bF+50061, 568, bF+1116)
	a = m.M
	A = 0
f:
	m.G0 = b + 64
	return A
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		A = p
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		A = p
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		A = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = p
	goto f
a:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if f == 0 {
		p = e
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		p = e
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = e
	goto c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cr = m.G54
	if z == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cr)))
	if t != o {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	L = z
P:
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	cC = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < bj {
		goto Q
	}
	cD = m.G10
	*(*int32)(unsafe.Add(a, uint32(cD))) = bj + 1
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = E
	if N == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	cE = m.G10
	if h == 0 {
		e = cE
		f = c
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	cF = m.G10
	if 1073741823 < bp {
		e = cF
		f = c
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	cG = m.G10
	if bq != 0 {
		e = cG
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cH = m.G10
	e = cH
	f = c
	goto a
e:
	cl = m.G9
	a3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < a3 {
		goto R
	}
	cm = m.G9
	*(*int32)(unsafe.Add(a, uint32(cm))) = a3 + 1
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = E
	if J == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	cn = m.G9
	if h == 0 {
		e = cn
		f = c
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	co = m.G9
	if 1073741823 < a9 {
		e = co
		f = c
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	cp = m.G9
	if ba != 0 {
		e = cp
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cq = m.G9
	e = cq
	f = c
	goto a
z:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto e
S:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
T:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	I = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if I != 0 {
		goto U
	}
	y = 585
	goto d
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
V:
	aR = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	H = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if H != 0 {
		goto W
	}
	y = 582
	goto d
C:
	if aP == 0 {
		goto S
	}
	goto h
i:
	aM = 580
	k = m.Env.PyObject_RichCompare(m, i, x, int32(2))
	a = m.M
	if k == 0 {
		y = aM
		goto d
	}
	cc = m.G9
	if k == cc {
		goto D
	}
	cd = m.G10
	if k == cd {
		goto D
	}
	ce = m.G5
	if k != ce {
		goto X
	}
D:
	cf = m.G9
	aa = base.B2i32(k == cf)
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if aa < 0 {
		y = aM
		goto d
	}
	aP = aa
	goto C
F:
	p = 0
	goto c
G:
	aL = m.G1
	Fn3764(m, aL+50061, 572, aL+1116)
	a = m.M
	goto F
p:
	bV = m.Env.PyObject_GetOptionalAttr(m, j, i, b+56)
	a = m.M
	if bV != 0 {
		goto Z
	}
	bW = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ao {
		goto aa
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = ao + 1
aa:
	bY = m.G5
	d = bY
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto H
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	bZ = m.G5
	if d != bZ {
		goto ac
	}
	as = 0
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		e = at
		f = as
		goto a
	}
	av = m.G10
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	e = av
	f = as
	goto a
ad:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto ae
	}
	bS = m.G18
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, am, bT)
	a = m.M
	if bU == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	an = Fn3770(m, S)
	a = m.M
	if an == 0 {
		goto G
	}
	j = an
	goto p
af:
	if q == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
q:
	ai = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[88])))
	S = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
	bO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bN, S, bO)
	a = m.M
	if u == 0 {
		goto ad
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		j = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	j = u
	goto p
w:
	if l2 != 1 {
		goto N
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	i = C
	goto q
x:
	bI = m.G1
	bJ = Fn3804(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bI+50071)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bJ < 0 {
		goto af
	}
	if l2 != 0 {
		i = q
		goto q
	}
	if q != 0 {
		i = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 50071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 100125
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, B+99579, b+32)
	a = m.M
	goto b
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto x
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto I
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	aK = m.G1
	Fn3764(m, aK+50061, 572, aK+1116)
	a = m.M
	goto F
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto ai
	}
	d = ap
	goto ab
ac:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	T = b0
aj:
	r = *(*int32)(unsafe.Add(a, uint32(T)))
	if r == 0 {
		goto ak
	}
	b1 = m.G5
	if r != b1 {
		goto al
	}
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aw != 0 {
		T = aw
		goto aj
	}
	U = 0
	E = U
	g = U
	h = U
am:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = m.G23
	if b3 != b4 {
		n = 0
		F = b + 60
		s = d
		G = -2147483648
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aA + 1
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
ap:
	W = 1
	X = b + 56
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		n = w
		F = X
		s = v
		G = W
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		n = w
		F = X
		s = v
		G = W
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = w
	F = X
	s = v
	G = W
r:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	c = Fn3757(m, s, F, G, Y)
	a = m.M
	if n == Y {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto J
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if c != 0 {
		goto aq
	}
	y = 579
	goto d
al:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ax + 1
ar:
	V = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
as:
	b2 = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	E = r
	g = V
	h = b2
	goto am
aq:
	b5 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[87])))
	b6 = m.G5
	if x != b6 {
		goto at
	}
	b7 = m.G5
	if i != b7 {
		goto i
	}
	goto h
at:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b8 = m.G34
	if Z == b8 {
		goto i
	}
	b9 = m.G12
	if Z != b9 {
		goto au
	}
	if i == x {
		goto h
	}
	goto i
au:
	ca = m.G14
	if Z != ca {
		goto i
	}
	if i == x {
		goto h
	}
	cb = m.Env.PyUnicode_Equal(m, i, x)
	a = m.M
	aP = base.B2i32(cb != 0)
	goto C
X:
	cg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aa = cg
	goto Y
W:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV == 0 {
		a2 = H
		goto z
	}
	goto e
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto e
	}
	a2 = I
	goto z
g:
	br = *(*int32)(unsafe.Add(a, uint32(l)+92))
	O = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = E
	if O == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	by = m.G1
	Fn3764(m, by+50061, y, by+1116)
	a = m.M
	e = 0
	f = c
	goto a
O:
	cs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cs)+84))
	if bb&67108864 == 0 {
		goto av
	}
	ct = Fn3805(m, t, o)
	a = m.M
	ae = ct
K:
	if ae == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)+88))
	K = cB
L:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = bg
	if K == bg {
		goto k
	}
	L = K
	goto P
av:
	cu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+84))
	if -1 < cv {
		goto j
	}
	if -1 < bb {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cw&1073741824 == 0 {
		goto j
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cx&64 == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if ab == 0 {
		goto aw
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bc < 1 {
		goto g
	}
	ac = ab + 16
	bd = bc
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cy == o {
		K = z
		goto L
	}
	be = bd + -1
	if be == 0 {
		goto g
	}
	ac = ac + 4
	bd = be
	goto ax
j:
	cA = m.Env.PyErr_GivenExceptionMatches(m, t, o)
	a = m.M
	ae = cA
	goto K
aw:
	ad = t
ay:
	if ad == 0 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if bf != o {
		ad = bf
		goto ay
	}
	K = z
	goto L
az:
	cz = m.G21
	ae = base.B2i32(o == cz)
	goto K
}
func Fn4306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bL, b, c, L, N, am, O, an, P, ao, Q, ap, R, aq, S int32
	var ar, T, as, U, at, V, au, bM, av, bN, bO, bP, aw, bQ, bR, bS int32
	var bT, ax, bU, bV, bW, bX, W, ay, az, bY, j, aA, k, aB, bZ, aC int32
	var b0, aD, l, aE, b1, aF, b2, aG, n, aH, b3, aI, b4, aJ, o, b5 int32
	var X, b6, Y, aK, Z, aL, aa, aM, ab, aN, ac, aO, ad, aP, ae, aQ int32
	var af, aR, ag, aS, b7, b8, aT, b9, ca, cb, cc, aU, cd, ce, cf, cg int32
	var ah, aV, aW, ch, p, aX, ai, aY, ci, aZ, cj, a0, aj, a1, ck, a2 int32
	var cl, a3, ak, a4, cm, a5, cn, a6, d, co, a7, a8, cp, cq, cr, e int32
	var f, g, h, cs, ct, cu, cv, q, r, a9, ba, s, bb, bc, t, bd int32
	var be, u, bf, bg, v, bh, bi, w, bj, bk, x, bl, bm, y, bn, bo int32
	var z, bp, bq, br, A, cw, cx, cy, B, bs, bt, C, bu, bv, D, bw int32
	var bx, E, by, bz, F, bA, bB, G, bC, bD, H, bE, bF, I, bG, bH int32
	var J, bI, bJ, bK, i int32
	var K, cz, cA, cB, cC, cD int64
	_, _, _ = co, cr, cy
	al = 0
	bL = m.G0
	b = bL - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	c = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == al {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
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
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 46369
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 20997
	co = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto O
	}
	a7 = d + 4790
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if l2 < 2 {
		goto Q
	}
	a8 = 9
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, d+99579, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if D == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bK = m.G1
	Fn4056(m, bK+46362, 1195, bK+2134)
	a = m.M
	i = 0
c:
	m.G0 = b + 160
	return i
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 46369
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 20997
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, A+99579, b+32)
	a = m.M
	goto d
a:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = Fn4307(m, cs, ct, cu, cv, e, g, f, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		i = q
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		i = q
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = q
	goto c
u:
	switch l2 + -2 {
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
		goto L
	case 7:
		goto S
	default:
		goto N
	}
v:
	bM = m.G1
	av = 0
	bN = Fn4199(m, l3, l1+l2<<2, b+64, b+112, l2, L, bM+46369, av)
	a = m.M
	if bN < av {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO != 0 {
		goto T
	}
	bP = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aw {
		goto U
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aw + 1
U:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
T:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bS != 0 {
		goto V
	}
	bT = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ax {
		goto W
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = ax + 1
W:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
V:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bW != 0 {
		goto X
	}
	bX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[95])))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
X:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if az != 0 {
		k = az
		goto Z
	}
	bY = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[95])))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	k = j
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB != 0 {
		l = aB
		goto ab
	}
	bZ = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aC {
		goto ac
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aC + 1
ac:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	l = aD
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aE != 0 {
		n = aE
		goto ad
	}
	b1 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aF {
		goto ae
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aF + 1
ae:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	n = aG
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aH != 0 {
		o = aH
		goto af
	}
	b3 = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aI {
		goto ag
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aI + 1
ag:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	o = aJ
af:
	if 1 < uint32(l2) {
		e = k
		f = n
		g = l
		h = o
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if b5 == 0 {
		br = l2
		goto E
	}
	X = l2 + 1
	if X == 2 {
		e = k
		f = n
		g = l
		h = o
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+112+X<<2)))
	if b6 == 0 {
		br = X
		goto E
	}
	e = k
	f = n
	g = l
	h = o
	goto a
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	goto x
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	goto y
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	goto z
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	goto A
C:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	goto B
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	goto C
M:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	goto D
F:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b7 != 0 {
		goto as
	}
	b8 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aT {
		goto at
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aT + 1
at:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
as:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cb != 0 {
		goto au
	}
	cc = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aU {
		goto av
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aU + 1
av:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
au:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cf != 0 {
		goto aw
	}
	cg = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[95])))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aW != 0 {
		ai = aW
		goto ay
	}
	ch = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[95])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aX + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	ai = p
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aY != 0 {
		aj = aY
		goto aA
	}
	ci = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aZ {
		goto aB
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aZ + 1
aB:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	aj = a0
aA:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a1 != 0 {
		ak = a1
		goto aC
	}
	ck = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a2 {
		goto aD
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = a2 + 1
aD:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	ak = a3
aC:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a4 != 0 {
		e = ai
		f = ak
		g = aj
		h = a4
		goto a
	}
	cm = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < a5 {
		goto aE
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = a5 + 1
aE:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	e = ai
	f = ak
	g = aj
	h = a6
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	goto F
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	goto G
I:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	goto H
J:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	goto I
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	goto J
L:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	goto K
S:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	goto L
O:
	a7 = d + 5543
	goto P
Q:
	a8 = 2
	goto R
}
func Fn4330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, af, bC, D, ag, Q, ah, R, ai, bD, aj, bE, S, ak, T int32
	var al, E, bF, bG, bH, bI, am, bJ, an, U, V, ao, bK, ap, aq, W int32
	var q, r, bL, bM, bN, bO, ar, as, bP, X, bQ, Y, bR, t, at, au int32
	var bS, bT, bU, av, i, bV, aw, bW, ax, bX, bY, g, F, ay, az, bZ int32
	var b0, d, aA, Z, aB, aC, aD, u, b1, b2, b3, b4, aE, aF, aG, aH int32
	var o, aI, aJ, b5, aa, b6, v, aK, aL, b7, b8, b9, aM, j, ca, aN int32
	var cb, aO, cc, cd, n, G, aP, ce, cf, ab, ac, aQ, aR, aS, aT, w int32
	var aU, s, aV, aW, e, aX, aY, aZ, a0, cg, ch, ci, cj, a1, a2, a3 int32
	var a4, p, a5, a6, ck, ad, cl, x, a7, a8, cm, cn, co, a9, k, cp int32
	var ba, cq, bb, cr, cs, h, H, bc, bd, ct, cu, l, be, ae, bf, bg int32
	var bh, cv, cw, cx, cy, bi, y, z, bj, bk, bl, bm, I, J, c, bn int32
	var bo, bp, bq, cz, cA, A, br, f, K, bs, bt, L, bu, bv, B, N int32
	var cB, cC, cD, O, bw, bx, P, by, bz, bA, C int32
	var cE int64
	_, _ = bH, cD
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cE = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto o
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto p
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 42596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 20997
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+99579, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bA = m.G1
	Fn4056(m, bA+42589, 1556, bA+2134)
	a = m.M
	C = 0
f:
	m.G0 = b + 80
	return C
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 42596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 20997
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, N+99579, b+32)
	a = m.M
	goto d
L:
	B = q + 2
	goto c
M:
	B = q + 3
	goto c
g:
	as = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bQ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[98])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[99])))
	bR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, Y, bR)
	a = m.M
	if t == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		i = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
	i = t
q:
	bV = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[100])))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ax == 0 {
		goto O
	}
	bX = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, i, aw)
	a = m.M
	g = bX
P:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < F {
		goto r
	}
	ay = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto j
	}
	Z = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		aC = Z
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB
S:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	u = 1557
	if d == 0 {
		c = u
		goto a
	}
	b1 = m.G9
	if d == b1 {
		goto s
	}
	b2 = m.G10
	if d == b2 {
		goto s
	}
	b3 = m.G5
	if d != b3 {
		goto T
	}
s:
	b4 = m.G9
	aH = base.B2i32(d == b4)
U:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH == 0 {
		goto V
	}
	if 1073741823 < o {
		goto t
	}
	aI = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aJ = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[98])))
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[99])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b5, aa, b6)
	a = m.M
	if v == 0 {
		goto W
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		j = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	j = v
u:
	ca = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[102])))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aO == 0 {
		goto X
	}
	cc = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, j, aN)
	a = m.M
	n = cc
Y:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		goto Z
	}
	if 1073741823 < G {
		goto v
	}
	aP = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ce = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cf = m.G23
	if ce == cf {
		goto aa
	}
	w = n
	aU = b + 68
	s = 0
	aV = -2147483646
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aW = 0
	e = Fn4081(m, w, aU, aV, aW)
	a = m.M
	if s == aW {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if e == 0 {
		c = u
		goto a
	}
	cg = m.G9
	if e == cg {
		goto x
	}
	ch = m.G10
	if e == ch {
		goto x
	}
	ci = m.G5
	if e != ci {
		goto ac
	}
x:
	cj = m.G9
	a4 = base.B2i32(e == cj)
ad:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		goto ae
	}
	if 1073741823 < p {
		goto y
	}
	a5 = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	a6 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[98])))
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[99])))
	cl = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ad, cl)
	a = m.M
	if x == 0 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		k = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a7 + 1
	k = x
z:
	cp = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[100])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if bb == 0 {
		goto ag
	}
	cr = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, k, ba)
	a = m.M
	h = cr
ah:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		goto ai
	}
	if 1073741823 < H {
		goto A
	}
	bc = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	l = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto l
	}
	ae = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		bg = ae
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf
ak:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if l != 0 {
		goto al
	}
	c = 1558
a:
	bn = m.G1
	Fn4056(m, bn+42589, c, bn+2134)
	a = m.M
	f = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		C = f
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		C = f
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		C = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = f
	goto f
B:
	an = (2 - l2) & 3
	if an == 0 {
		W = l2
		goto am
	}
	U = l2
	V = b + 56 + l2<<2
	ao = an
an:
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if bK == 0 {
		B = U
		goto c
	}
	ap = U + 1
	aq = ao + -1
	if aq != 0 {
		U = ap
		V = V + 4
		ao = aq
		goto an
	}
	W = ap
am:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = W
	r = b + 56 + W<<2
ao:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if bL == 0 {
		B = q
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bM != 0 {
		goto ap
	}
	B = q + 1
	goto c
I:
	bI = m.G1
	am = 0
	bJ = Fn4199(m, l3, ag, b+64, b+56, l2, D, bI+42596, am)
	a = m.M
	if bJ < am {
		goto d
	}
	goto B
o:
	if l2 != 2 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto g
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bD = m.G1
	aj = 0
	bE = Fn4199(m, l3, ag, b+64, b+56, l2, D, bD+42596, aj)
	a = m.M
	if bE < aj {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
J:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto p
ap:
	bN = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bN == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bO == 0 {
		goto M
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto ao
	}
	goto g
C:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cz = m.G9
	cA = m.G10
	if bo != 0 {
		goto au
	}
	A = cz
av:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = br + 1
	f = A
	goto b
N:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto E
	}
	bS = m.G18
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, au, bT)
	a = m.M
	if bU != 0 {
		goto aw
	}
	c = 1557
	goto a
E:
	av = Fn4080(m, Y)
	a = m.M
	if av != 0 {
		i = av
		goto q
	}
	c = 1557
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
O:
	bY = m.Env.PyObject_GetAttr(m, i, aw)
	a = m.M
	g = bY
	goto P
h:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = I
	goto a
ai:
	if H <= 1073741823 {
		goto ax
	}
	c = 1558
	goto a
n:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		c = y
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk == 0 {
		I = y
		J = z
		goto h
	}
	c = y
	goto a
Q:
	if F <= 1073741823 {
		goto ay
	}
	c = 1557
	goto a
T:
	aE = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aE {
		aH = aE
		goto U
	}
	y = 1557
	z = d
	goto n
ay:
	aF = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	aG = 1557
	if aF == 0 {
		I = aG
		J = i
		goto h
	}
	c = aG
	goto a
V:
	if 1073741823 < o {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto b
W:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto az
	}
	b7 = m.G18
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aL, b8)
	a = m.M
	if b9 == 0 {
		c = u
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aM = Fn4080(m, aa)
	a = m.M
	if aM != 0 {
		j = aM
		goto u
	}
	c = u
	goto a
X:
	cd = m.Env.PyObject_GetAttr(m, j, aN)
	a = m.M
	n = cd
	goto Y
Z:
	if 1073741823 < G {
		c = u
		goto a
	}
	a2 = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	a3 = 1557
	if a2 == 0 {
		I = a3
		J = j
		goto h
	}
	c = a3
	goto a
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	w = ab
	aU = b + 64
	s = ac
	aV = 3
	goto ab
ac:
	a1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a1 {
		a4 = a1
		goto ad
	}
	y = 1557
	z = e
	goto n
ae:
	if 1073741823 < p {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto b
af:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto G
	}
	cm = m.G18
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a8, cn)
	a = m.M
	if co != 0 {
		goto aC
	}
	c = 1558
	goto a
G:
	a9 = Fn4080(m, ad)
	a = m.M
	if a9 != 0 {
		k = a9
		goto z
	}
	c = 1558
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ag:
	cs = m.Env.PyObject_GetAttr(m, k, ba)
	a = m.M
	h = cs
	goto ah
al:
	cv = m.G9
	if l == cv {
		goto H
	}
	cw = m.G10
	if l == cw {
		goto H
	}
	cx = m.G5
	if l != cx {
		goto aD
	}
H:
	cy = m.G9
	bo = base.B2i32(l == cy)
	goto C
aD:
	bi = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bi {
		bo = bi
		goto C
	}
	y = 1558
	z = l
	goto n
ax:
	bl = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	bm = 1558
	if bl != 0 {
		c = bm
		goto a
	}
	I = bm
	J = k
	goto h
au:
	A = cA
	goto av
}
func Fn4338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bO, b, bP, V, W, at, bQ, au, bR, t, H, bS, bT, bU, I int32
	var av, n, bV, y, bW, bX, J, bY, bZ, b0, aw, ax, X, b1, b2, b3 int32
	var b4, ay, o, b5, b6, b7, b8, b9, Y, az, aA, aB, aC, Z, ca, cb int32
	var c, aD, cc, aE, cd, aF, ce, cf, d, K, v, aa, cg, aG, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, L, aH, aI, cs, ab, ct, z int32
	var aJ, aK, cu, cv, cw, aL, r, cx, ac, aM, N, cy, cz, cA, aN, k int32
	var aO, aP, cB, ad, ae, O, cC, cD, cE, aQ, s, aR, cF, cG, aS, cH int32
	var cI, af, aT, aU, aV, aW, A, aX, aY, aZ, a0, cJ, cK, cL, a1, B int32
	var P, a2, a3, a4, a5, a6, ag, ah, a7, a8, ai, a9, ba, bb, cM, p int32
	var l, Q, bc, R, bd, aj, be, cN, cO, cP, cQ, cR, cS, cT, ak, cU int32
	var cV, bf, bg, bh, cW, cX, bi, cY, al, bj, cZ, c0, am, q, an, bk int32
	var bl, ao, c1, c2, C, bm, c3, bn, c4, c5, S, bo, bp, bq, br, ap int32
	var bs, bt, bu, bv, bw, bx, c6, aq, by, c7, c8, g, e, h, i, bz int32
	var bA, D, E, F, bB, bC, bD, bE, bF, f, j, T, bG, bH, bI, ar int32
	var w, x, bJ, bK, u, U, bL, bM, bN, G int32
	var c9 int64
	_, _ = bU, b0
	as = 0
	bO = m.G0
	b = bO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bP = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	if l3 == as {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 81264
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 100125
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, J+99579, b)
	a = m.M
d:
	bN = m.G1
	Fn4056(m, bN+81176, 1653, bN+2134)
	a = m.M
	G = 0
e:
	m.G0 = b + 96
	return G
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		G = u
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		G = u
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		G = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	G = u
	goto e
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		u = w
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		u = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = w
	goto f
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	bI = m.G1
	Fn4056(m, bI+81176, j, bI+2134)
	a = m.M
	ar = 0
	if f == ar {
		u = ar
		goto f
	}
	w = ar
	x = f
	goto g
q:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	f = bE
	j = bF
	goto a
l:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		f = E
		j = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		f = E
		j = F
		goto a
	}
	bD = D
	bE = E
	bF = F
	goto q
b:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if g == 0 {
		f = h
		j = i
		goto a
	}
	D = g
	E = h
	F = i
	goto l
s:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	cM = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[106])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Q != 0 {
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if bc < 1073741824 {
		aj = p
		be = bc
		goto u
	}
	q = p
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ao = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c2
	C = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if C == 0 {
		goto P
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		bn = C
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bm + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bn = c3
Q:
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[110])))
	S = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483645), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto y
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	if S != 0 {
		goto R
	}
	bv = m.G1
	Fn4056(m, bv+81176, 1656, bv+2134)
	a = m.M
	w = bu
	x = c
	goto g
S:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[98])))
	ab = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[111])))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ab, ct)
	a = m.M
	if z == aH {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		r = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	r = z
z:
	cx = m.G1
	ac = 0
	aM = 1663
	N = m.Env.PyObject_Repr(m, r)
	a = m.M
	if N == ac {
		D = r
		E = ac
		F = aM
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[112])))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cA = m.G14
	if cz == cA {
		k = N
		goto U
	}
	aN = Fn4290(m, N, cy)
	a = m.M
	if aN == 0 {
		D = r
		E = ac
		F = aM
		goto l
	}
	k = aN
U:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	cB = m.G1
	ad = 1663
	ae = 0
	O = m.Env.PyObject_Repr(m, n)
	a = m.M
	if O != 0 {
		goto V
	}
	g = 0
	e = k
	h = ae
	i = ad
	goto b
i:
	Z = 0
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[113])))
	c = Fn4053(m, cb, Z, Z)
	a = m.M
	if c != 0 {
		goto W
	}
	f = Z
	j = 1655
	goto a
B:
	if aC == 0 {
		goto S
	}
	goto i
j:
	ay = 1654
	o = m.Env.PyObject_RichCompare(m, n, y, int32(2))
	a = m.M
	if o != 0 {
		goto X
	}
	f = 0
	j = ay
	goto a
Y:
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b1 = m.G34
	if X == b1 {
		goto j
	}
	b2 = m.G12
	if X != b2 {
		goto Z
	}
	if n == y {
		goto i
	}
	goto j
aa:
	if t == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bV = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[105])))
	bW = m.G5
	if y != bW {
		goto Y
	}
	bX = m.G5
	if n != bX {
		goto j
	}
	goto i
o:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	n = I
	goto m
p:
	bQ = m.G1
	au = 0
	bR = Fn4199(m, l3, l1+l2<<2, b+64, b+52, l2, V, bQ+81264, au)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < au {
		goto aa
	}
	if l2 != 0 {
		n = t
		goto m
	}
	if t != 0 {
		n = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 81264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 100125
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+99579, b+32)
	a = m.M
	goto d
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto p
Z:
	b3 = m.G14
	if X != b3 {
		goto j
	}
	if n == y {
		goto i
	}
	b4 = m.Env.PyUnicode_Equal(m, n, y)
	a = m.M
	aC = base.B2i32(b4 != 0)
	goto B
X:
	b5 = m.G9
	if o == b5 {
		goto C
	}
	b6 = m.G10
	if o == b6 {
		goto C
	}
	b7 = m.G5
	if o != b7 {
		goto ad
	}
C:
	b8 = m.G9
	Y = base.B2i32(o == b8)
ae:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto D
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	aB = 0
	if Y < aB {
		f = aB
		j = ay
		goto a
	}
	aC = Y
	goto B
ad:
	b9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	Y = b9
	goto ae
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
af:
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[114])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto ag
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	d = ce
ah:
	K = 0
	v = 1658
	if d != 0 {
		goto ai
	}
	g = K
	e = c
	h = c
	i = v
	goto b
ag:
	cf = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	d = cf
	goto ah
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G14
	if aa != cg {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	goto s
aj:
	ch = m.G12
	if aa != ch {
		goto al
	}
	ci = m.G12
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+44))
	ck = m.T0[cj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	L = ck
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if L != 0 {
		goto s
	}
	g = d
	e = c
	h = c
	i = v
	goto b
al:
	cl = m.G34
	if aa == cl {
		cm = m.G34
		cn = *(*int32)(unsafe.Add(a, uint32(cm)+44))
		co = m.T0[cn].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		L = co
		goto E
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[112])))
	cr = m.Env.PyObject_Format(m, d, cq)
	a = m.M
	L = cr
	goto E
F:
	f = 0
	j = 1663
	goto a
T:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto am
	}
	cu = m.G18
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aK, cv)
	a = m.M
	if cw == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aL = Fn4080(m, ab)
	a = m.M
	if aL == 0 {
		goto F
	}
	r = aL
	goto z
V:
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[112])))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cE = m.G14
	if cD == cE {
		s = O
		goto G
	}
	aQ = Fn4290(m, O, cC)
	a = m.M
	if aQ != 0 {
		s = aQ
		goto G
	}
	g = 0
	e = k
	h = ae
	i = ad
	goto b
G:
	aR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	af = 25
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aU = 31
	aV = 2
	aW = 7
	A = Fn4291(m, b+64, 4, cH+cI+af, aT<<(uint(af)%32)>>(uint(aU)%32)+int32(uint32(aT)>>(uint(aV)%32))&aW|(aS<<(uint(af)%32)>>(uint(aU)%32)+int32(uint32(aS)>>(uint(aV)%32))&aW))
	a = m.M
	if A == 0 {
		g = s
		e = k
		h = ae
		i = ad
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = m.G4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	a1 = 0
	B = Fn4081(m, cL, b+60, -2147483647, a1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P == a1 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	a6 = 1663
	ag = 0
	if B == ag {
		f = ag
		j = a6
		goto a
	}
	ah = 0
	Fn4110(m, B, ah, ah, ah)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		f = ag
		j = a6
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	ai = 0
	a9 = 1663
	if a8 == ai {
		bD = B
		bE = ai
		bF = a9
		goto q
	}
	f = ai
	j = a9
	goto a
an:
	if Q <= R^2147483647 {
		goto ao
	}
	cN = m.G1
	cO = m.G24
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+11009)
	a = m.M
	g = K
	e = c
	h = c
	i = v
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
	q = aj
	goto h
O:
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if R != 0 {
		goto an
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bd {
		q = l
		goto h
	}
	aj = l
	be = bd
	goto u
ao:
	if l == p {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if cQ != 1 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cR != -1 {
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cT = m.G14
	if cS != cT {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ak&3 != 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cV = m.G14
	if cU != cV {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bg = 2
	bh = 7
	if uint32(int32(uint32(ak)>>(uint(bg)%32))&bh) < uint32(int32(uint32(bf)>>(uint(bg)%32))&bh) {
		goto c
	}
	if ak&64 == 0 {
		goto ap
	}
	if bf&64 == 0 {
		goto c
	}
ap:
	cW = m.Env.PyUnicode_Resize(m, b+92, R+Q)
	a = m.M
	if cW == 0 {
		goto aq
	}
	g = K
	e = c
	h = c
	i = v
	goto b
K:
	if am != 0 {
		q = am
		goto h
	}
	g = K
	e = c
	h = c
	i = v
	goto b
c:
	c0 = m.Env.PyUnicode_Concat(m, l, p)
	a = m.M
	am = c0
	goto K
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = 0
	cY = m.Env.PyUnicode_CopyCharacters(m, cX, Q, p, bi, R)
	a = m.M
	if !(bi <= cY) {
		g = 0
		e = c
		h = c
		i = v
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		q = al
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = cZ
	goto K
P:
	g = q
	e = c
	h = c
	i = 1656
	goto b
R:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	c6 = m.G6
	aq = *(*int32)(unsafe.Add(a, uint32(c6)))
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	if !(by <= 1073741823) {
		w = aq
		x = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = by + 1
	c7 = m.G6
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	w = c8
	x = c
	goto g
}
func Fn6804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, e, w, i, x, y, z, A, B, j, C, D, E, F int32
	var G, d, k, l, n, H, I, J, f, o, p, q, g, r, h, K int32
	var L, N, s, t, O, P, b int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	switch i + -128 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if i != 8 {
		goto b
	}
	x = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = x
a:
	m.G0 = c + 16
	return b
c:
	q = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	if h != K {
		goto h
	}
	s = 24
i:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto d
	}
	O = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, -2147483646, 0)
	a = m.M
	b = O
	goto a
b:
	F = m.G1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[120]))))
	if G&1 == 0 {
		goto c
	}
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto j
	}
	b = 0
	goto a
e:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[118])))
	if B != 0 {
		goto c
	}
	j = 0
	C = Fn6807(m)
	a = m.M
	if C < j {
		b = j
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117])))
	if E == 0 {
		goto c
	}
	goto b
g:
	z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, 1, 0)
	a = m.M
	b = z
	goto a
f:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, 1)
	a = m.M
	b = y
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[120]))))
	if H&2 == 0 {
		goto l
	}
	I = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, 0)
	a = m.M
	f = I
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
	goto a
l:
	J = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	f = J
	goto m
d:
	P = m.Env.PyObject_VectorcallDict(m, g, r, int32(-2147483646), int32(0))
	a = m.M
	b = P
	goto a
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if L&8 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+28))
	s = N
	goto i
}
func Fn6821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, bU, b, ar, G, as, W, at, X, au, Y, av, bV, bW, Z, aw int32
	var aa, ax, ab, ay, H, bX, bY, bZ, b0, b1, az, aA, ac, ad, b2, ae int32
	var af, r, s, b3, b4, b5, b6, aB, b7, aC, c, y, b8, b9, ca, aD int32
	var aE, cb, I, cc, J, cd, ce, e, aF, aG, cf, cg, n, aH, ag, aI int32
	var aJ, aK, ch, aL, ci, aM, cj, ck, d, aN, ah, aO, aP, cl, ai, cm int32
	var z, aQ, aR, cn, co, cp, aS, h, cq, aT, cr, aU, cs, ct, t, aV int32
	var aW, cu, cv, u, aX, aY, aZ, a0, a1, a2, a3, K, a4, a5, a6, a7 int32
	var cw, cx, f, a8, a9, cy, cz, j, ba, aj, bb, bc, bd, cA, be, cB int32
	var bf, cC, cD, g, bg, bh, ak, cE, cF, v, bi, al, bj, bk, bl, L int32
	var am, bm, bn, bo, bp, bq, br, an, ao, bs, bt, bu, N, w, A, O int32
	var P, x, bv, bw, bx, by, bz, bA, B, C, D, bB, bC, o, p, bD int32
	var bE, i, bF, ap, bG, k, l, bH, bI, q, Q, bJ, bK, R, bL, bM int32
	var E, S, cG, cH, cI, T, bN, bO, U, bP, bQ, V, bR, bS, bT, F int32
	var cJ, cK int64
	_, _ = bZ, cI
	aq = 0
	bU = m.G0
	b = bU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ar = m.G1
	cJ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	if l3 == aq {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto r
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 3167
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 20997
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, H+99579, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	bT = m.G1
	Fn6649(m, bT+3127, 219, bT+1841)
	a = m.M
	F = 0
f:
	m.G0 = b + 96
	return F
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 3167
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 20997
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, S+99579, b+32)
	a = m.M
	goto d
M:
	E = s + 2
	goto b
N:
	E = s + 3
	goto b
O:
	E = l2 + ad
	goto b
g:
	b7 = m.G9
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == y {
		goto u
	}
	b8 = m.G10
	if y == b8 {
		goto u
	}
	b9 = m.G5
	if y != b9 {
		goto P
	}
u:
	ca = m.G9
	aE = base.B2i32(y == ca)
Q:
	cb = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[123])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aE == 0 {
		goto R
	}
	if J == 0 {
		goto S
	}
	cd = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = cd
T:
	aF = 221
	if e == 0 {
		i = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto j
	}
	ag = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		aJ = ag
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI
V:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if n == 0 {
		i = aF
		goto a
	}
	ch = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[123])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aM == 0 {
		goto W
	}
	cj = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	d = cj
X:
	aN = 221
	ah = 0
	if d != 0 {
		goto Y
	}
	an = 0
	ao = ah
v:
	bs = an
	bt = 0
	bu = ao
Z:
	N = 0
	w = bs
	A = n
	O = aN
	P = bt
	x = bu
w:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto x
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if w == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if P == 0 {
		o = N
		p = O
		goto m
	}
	B = N
	C = O
	D = P
y:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		o = B
		p = C
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		o = B
		p = C
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = B
	p = C
m:
	if o == 0 {
		i = p
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		i = p
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		i = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
a:
	bF = m.G1
	Fn6649(m, bF+3127, i, bF+1841)
	a = m.M
	ap = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bG == ap {
		q = ap
		goto n
	}
	k = bG
	l = ap
c:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		q = l
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		q = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = l
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		F = q
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		F = q
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		F = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	F = q
	goto f
z:
	az = 3
	aA = l2 & az
	if aA == az {
		af = l2
		goto aa
	}
	ac = b + 80 + l2<<2
	ad = 0
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b2 == 0 {
		goto O
	}
	ae = ad + 1
	if aA^ae != 3 {
		ac = ac + 4
		ad = ae
		goto ab
	}
	af = l2 + ae
aa:
	if uint32(l2) < 3 {
		goto g
	}
	r = b + 80 + af<<2
	s = af
ac:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 == 0 {
		E = s
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b4 != 0 {
		goto ad
	}
	E = s + 1
	goto b
J:
	b0 = m.G1
	b1 = Fn6781(m, l3, as, b+64, b+80, l2, G, b0+3167)
	a = m.M
	if b1 < 0 {
		goto d
	}
	goto z
r:
	if l2 != 3 {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	goto g
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	bV = m.G1
	bW = Fn6781(m, l3, as, b+64, b+80, l2, G, bV+3167)
	a = m.M
	if bW < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto z
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	goto s
K:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	goto t
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b5 == 0 {
		goto M
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b6 == 0 {
		goto N
	}
	aB = s + 4
	if aB != 3 {
		r = r + 16
		s = aB
		goto ac
	}
	goto g
P:
	aD = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto Q
	}
	i = 220
	goto a
A:
	bs = d
	bt = d
	bu = ah
	goto Z
B:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	k = c
	l = bq
	goto c
R:
	if J == 0 {
		goto ak
	}
	cw = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	f = cw
al:
	a8 = 222
	if f == 0 {
		i = a8
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a9 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, cz, b+64, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	aj = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		bc = aj
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb
an:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if j == 0 {
		i = a8
		goto a
	}
	cA = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[123])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if bf == 0 {
		goto ao
	}
	cC = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	g = cC
ap:
	bg = 222
	if g != 0 {
		goto aq
	}
	B = 0
	C = bg
	D = j
	goto y
S:
	ce = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	e = ce
	goto T
W:
	ck = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	d = ck
	goto X
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
ar:
	aP = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[125])))
	ai = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[126])))
	cm = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ai, cm)
	a = m.M
	if z == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		h = z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	h = z
C:
	cq = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[127])))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aU == 0 {
		goto at
	}
	cs = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	t = cs
au:
	if t != 0 {
		goto av
	}
	N = h
	w = d
	A = n
	O = aN
	P = d
	x = ah
	goto w
as:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aw
	}
	cn = m.G18
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aR, co)
	a = m.M
	if cp == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn6652(m, ai)
	a = m.M
	if aS == 0 {
		goto A
	}
	h = aS
	goto C
at:
	ct = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	t = ct
	goto au
av:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, cv, b+64, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	a3 = 0
	if u == 0 {
		an = a3
		ao = 0
		goto v
	}
	K = Fn6822(m, n, u)
	a = m.M
	if K == 0 {
		an = a3
		ao = u
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		k = c
		l = K
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 == 0 {
		bq = K
		br = u
		goto B
	}
	k = c
	l = K
	goto c
ak:
	cx = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	f = cx
	goto al
ao:
	cD = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	g = cD
	goto ap
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bh + 1
ax:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	v = m.Env.PyObject_VectorcallMethod(m, cF, b+64, int32(-2147483647), ak)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto q
	}
	al = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		bk = al
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj
ay:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if v == 0 {
		B = ak
		C = bg
		D = j
		goto y
	}
	L = Fn6822(m, j, v)
	a = m.M
	if L == 0 {
		am = 0
		N = am
		w = am
		A = v
		O = 222
		P = j
		x = am
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		k = c
		l = L
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		k = c
		l = L
		goto c
	}
	bq = L
	br = v
	goto B
}
func Fn7704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, ax, bw, L, ay, aa, az, ab, aA, bx, by, ac, aB, ad, aC int32
	var N, bz, bA, bB, bC, bD, aD, ae, af, aE, bE, aF, aG, ag, w, x int32
	var bF, bG, bH, bI, aH, bJ, y, h, O, i, j, ah, bK, aI, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, B, ai, d, bX, k, aj int32
	var ak, bY, aJ, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, C int32
	var D, e, al, cb, aK, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var P, Q, f, aL, cn, co, aM, am, cp, aN, aO, cq, cr, cs, ct, cu int32
	var cv, cw, cx, aP, aQ, cy, c, aR, R, aS, an, cz, aT, aU, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, S, cL, T, ao, aV, g, cM int32
	var l, ap, cN, aW, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var E, n, z, c0, c1, c2, c3, c4, c5, aX, c6, c7, c8, c9, da, aY int32
	var F, G, H, I, aZ, a0, a1, A, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, U, bc, bd, be, bf, bg, bh, bi, aq, ar, as, at, au, av int32
	var aw, db, dc, dd, de, o, p, q, r, s, t, u, bj, v, V, bk int32
	var bl, W, bm, bn, J, X, df, dg, dh, Y, bo, bp, Z, bq, br, bs int32
	var K int32
	var di, dj, dk, bt, bu int64
	var dl float64
	_, _, _ = bB, de, dh
	bv = m.G0
	b = bv - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ax = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	di = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = di
	if l3 == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto o
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N + 92405
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 20997
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, N+99579, b+16)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	bs = m.G1
	Fn7374(m, bs+92307, 647, bs+1651)
	a = m.M
	K = 0
f:
	m.G0 = b + 128
	return K
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 92405
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 20997
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, X+99579, b+48)
	a = m.M
	goto d
G:
	J = w + 2
	goto b
H:
	J = w + 3
	goto b
g:
	bJ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if h != 0 {
		goto I
	}
	O = 0
	ar = bJ + 498
	as = O
	at = O
	au = O
	av = O
	aw = 649
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	db = m.G1
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, db+54049, b)
	a = m.M
	o = as
	p = 0
	q = at
	r = au
	s = av
	t = aw
	u = 0
a:
	Fn7336(m, q)
	a = m.M
	Fn7336(m, o)
	a = m.M
	Fn7336(m, r)
	a = m.M
	Fn7336(m, p)
	a = m.M
	Fn7336(m, s)
	a = m.M
	Fn7336(m, u)
	a = m.M
	bj = m.G1
	Fn7374(m, bj+92307, t, bj+1651)
	a = m.M
	v = 0
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		K = v
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bm {
		K = v
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bn
	if bn != 0 {
		K = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	K = v
	goto f
r:
	aD = (2 - l2) & 3
	if aD == 0 {
		ag = l2
		goto J
	}
	ae = l2
	af = b + 72 + l2<<2
	aE = aD
K:
	bE = *(*int32)(unsafe.Add(a, uint32(af)))
	if bE == 0 {
		J = ae
		goto b
	}
	aF = ae + 1
	aG = aE + -1
	if aG != 0 {
		ae = aF
		af = af + 4
		aE = aG
		goto K
	}
	ag = aF
J:
	if uint32(l2+1) < 3 {
		goto g
	}
	w = ag
	x = b + 72 + ag<<2
L:
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if bF == 0 {
		J = w
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if bG != 0 {
		goto M
	}
	J = w + 1
	goto b
D:
	bC = m.G1
	bD = Fn7584(m, l3, ay, b+80, b+72, l2, L, bC+92405)
	a = m.M
	if bD < 0 {
		goto d
	}
	goto r
o:
	if l2 != 2 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto g
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	bx = m.G1
	by = Fn7584(m, l3, ay, b+80, b+72, l2, L, bx+92405)
	a = m.M
	if by < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
E:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto p
M:
	bH = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if bH == 0 {
		goto G
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if bI == 0 {
		goto H
	}
	aH = w + 4
	if aH != 2 {
		w = aH
		x = x + 16
		goto L
	}
	goto g
I:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = m.G14
	if ah != bK {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		d = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	B = bL
l:
	if B != 0 {
		d = B
		goto s
	}
	ai = 0
	bf = ai
	bg = ai
	bh = 649
	bi = ai
S:
	aq = 0
	o = aq
	p = bf
	q = aq
	r = aq
	s = bg
	t = bh
	u = bi
	goto a
s:
	bX = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if k != 0 {
		goto T
	}
	aj = 0
	ar = bX + 53411
	as = aj
	at = d
	au = aj
	av = aj
	aw = 650
	goto q
R:
	bM = m.G12
	if ah == bM {
		bN = m.G12
		bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
		bP = m.T0[bO].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		B = bP
		goto l
	}
	bQ = m.G34
	if ah == bQ {
		bR = m.G34
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		B = bT
		goto l
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[131])))
	bW = m.Env.PyObject_Format(m, h, bV)
	a = m.M
	B = bW
	goto l
T:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = m.G14
	if ak != bY {
		goto U
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		e = k
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	C = bZ
m:
	if C != 0 {
		e = C
		goto t
	}
	D = 0
	o = D
	p = D
	q = d
	r = D
	s = D
	t = 650
	u = D
	goto a
t:
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cb = m.G14
	if al != cb {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		f = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
	f = j
u:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = m.G12
	co = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[132])))
	if aL != cn {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if am&1 == 0 {
		goto X
	}
	cp = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = cp
c:
	aR = 651
	R = 0
	if c != 0 {
		goto Y
	}
	aS = 0
	o = e
	p = aS
	q = d
	r = f
	s = aS
	t = aR
	u = R
	goto a
U:
	b0 = m.G12
	if ak == b0 {
		b1 = m.G12
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		C = b3
		goto m
	}
	b4 = m.G34
	if ak == b4 {
		b5 = m.G34
		b6 = *(*int32)(unsafe.Add(a, uint32(b5)+44))
		b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		C = b7
		goto m
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[131])))
	ca = m.Env.PyObject_Format(m, k, b9)
	a = m.M
	C = ca
	goto m
V:
	cc = m.G12
	if al != cc {
		goto Z
	}
	cd = m.G12
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	P = cf
v:
	if P != 0 {
		f = P
		goto u
	}
	Q = 0
	o = e
	p = Q
	q = d
	r = Q
	s = Q
	t = 651
	u = Q
	goto a
Z:
	cg = m.G34
	if al == cg {
		ch = m.G34
		ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
		cj = m.T0[ci].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		P = cj
		goto v
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[131])))
	cm = m.Env.PyObject_Format(m, j, cl)
	a = m.M
	P = cm
	goto v
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aN != 0 {
		goto ab
	}
	aQ = aP
ac:
	cy = m.Env.PyLong_FromLong(m, aQ+-1)
	a = m.M
	c = cy
	goto c
W:
	cv = m.G34
	if aL != cv {
		goto ad
	}
	dl = *(*float64)(unsafe.Add(a, uint32(i)+8))
	cw = m.Env.PyFloat_FromDouble(m, base.F64_add(dl, float64(-1)))
	a = m.M
	c = cw
	goto c
X:
	aN = am & 2
	aO = int32(uint32(am) >> 3)
	if aO == 1 {
		goto aa
	}
	if aO != 2 {
		goto ae
	}
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	bt = dj<<30 | dk
	if aN != 0 {
		goto af
	}
	bu = bt
ag:
	cq = m.Env.PyLong_FromLongLong(m, bu+-1)
	a = m.M
	c = cq
	goto c
ae:
	cr = m.G12
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+48))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	cu = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, i, aM)
	a = m.M
	c = cu
	goto c
af:
	bu = 0 - bt
	goto ag
ad:
	cx = m.Env.PyNumber_Subtract(m, i, aM)
	a = m.M
	c = cx
	goto c
ab:
	aQ = 0 - aP
	goto ac
Y:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G14
	if an != cz {
		goto ah
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= 1073741823 {
		goto ai
	}
	g = c
n:
	cM = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if l != 0 {
		goto aj
	}
	ar = cM + 45493
	as = e
	at = d
	au = f
	av = g
	aw = 651
	goto q
w:
	if 1073741823 < ao {
		g = T
		goto n
	}
	aV = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		g = T
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = T
	goto n
ah:
	cA = m.G12
	if an != cA {
		goto ak
	}
	cB = m.G12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = cD
x:
	if S != 0 {
		goto al
	}
	o = e
	p = c
	q = d
	r = f
	s = 0
	t = aR
	u = R
	goto a
ai:
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	T = c
	ao = aU
	goto w
ak:
	cE = m.G34
	if an == cE {
		cF = m.G34
		cG = *(*int32)(unsafe.Add(a, uint32(cF)+44))
		cH = m.T0[cG].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		S = cH
		goto x
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[131])))
	cK = m.Env.PyObject_Format(m, c, cJ)
	a = m.M
	S = cK
	goto x
al:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	T = S
	ao = cL
	goto w
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cN = m.G14
	if ap != cN {
		goto am
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if aW <= 1073741823 {
		goto an
	}
	n = l
ao:
	z = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = 25
	G = 31
	H = 2
	I = 7
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	A = Fn7641(m, b+80, 11, c6+c7+c8+c9+da+47, aY<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(aY)>>(uint(H)%32))&I|(aX<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(aX)>>(uint(H)%32))&I)|(aZ<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(aZ)>>(uint(H)%32))&I)|(a0<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(a0)>>(uint(H)%32))&I)|(a1<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(a1)>>(uint(H)%32))&I))
	a = m.M
	if A != 0 {
		goto ap
	}
	o = e
	p = n
	q = d
	r = f
	s = g
	t = 648
	u = R
	goto a
h:
	if E != 0 {
		n = E
		goto ao
	}
	o = e
	p = 0
	q = d
	r = f
	s = g
	t = 651
	u = R
	goto a
am:
	cP = m.G12
	if ap != cP {
		goto aq
	}
	cQ = m.G12
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+44))
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	E = cS
	goto h
an:
	*(*int32)(unsafe.Add(a, uint32(l))) = aW + 1
	cO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	E = cO
	goto h
aq:
	cT = m.G34
	if ap == cT {
		cU = m.G34
		cV = *(*int32)(unsafe.Add(a, uint32(cU)+44))
		cW = m.T0[cV].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		E = cW
		goto h
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[131])))
	cZ = m.Env.PyObject_Format(m, l, cY)
	a = m.M
	E = cZ
	goto h
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	U = m.Env.PyUnicode_AsLatin1String(m, A)
	a = m.M
	if U == 0 {
		bc = 0
		bf = bc
		bg = bc
		bh = 654
		bi = A
		goto S
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		v = U
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		v = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = U
	goto j
}
func Fn8597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bA, b, f, bB, bC, ad, bD, bE, bF, L, ae, bG, d, bH, A int32
	var bI, bJ, N, bK, bL, bM, bN, g, bO, bP, bQ, bR, bS, O, af, ag int32
	var ah, bT, B, bU, bV, P, bW, bX, bY, bZ, h, b0, b1, b2, b3, b4 int32
	var Q, ai, aj, C, ak, al, am, b5, b6, I, b7, b8, D, an, ao, ap int32
	var J, aq, ar, as, at, au, b9, R, ca, E, av, aw, cb, cc, cd, ax int32
	var i, ce, ay, cf, az, cg, ch, j, aA, aB, ci, cj, S, T, aC, aD int32
	var aE, aF, t, aG, p, aH, ck, cl, aI, cm, u, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, cn, F, co, v, cp, U, cq, cr, cs, ct, aR, aS, k int32
	var cu, cv, cw, cx, cy, V, aT, aU, aV, l, aW, n, aX, aY, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, G, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var W, a7, a8, q, a9, X, e, ba, cI, cJ, cK, w, bb, bc, cL, cM int32
	var x, bd, be, cN, cO, cP, bf, bg, cQ, cR, H, bh, bi, bj, bk, bl int32
	var bm, Y, bn, bo, bp, Z, aa, ab, K, bq, br, r, o, s, bs, bt int32
	var y, z, bu, bv, c, cS, bw, bx, by, cT, cU, bz int32
	ac = 0
	bA = m.G0
	b = bA - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
		bz = ac
	}
S:
	m.G0 = b + 32
	return bz
m:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = cU
	goto S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8365(m, l0)
	a = m.M
	goto m
b:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		goto d
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = by + 1
	goto d
a:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto d
	}
	Fn8559(m, 0)
	a = m.M
	bw = m.G1
	Fn8351(m, bw+35584, c, bw+1011)
	a = m.M
	goto d
e:
	au = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[140])))
	R = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[141])))
	ca = *(*int32)(unsafe.Add(a, uint32(R)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, b9, R, ca)
	a = m.M
	if E == 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		i = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
	i = E
p:
	ce = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[142])))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if az == 0 {
		goto U
	}
	cg = m.T0[az].(func(*base.Module, int32, int32) int32)(m, i, ay)
	a = m.M
	j = cg
V:
	if j != 0 {
		goto W
	}
	r = 0
	o = i
	s = 180
c:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if r == 0 {
		c = s
		goto a
	}
	y = r
	z = s
n:
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		c = z
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
	goto a
f:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
g:
	J = 178
	if d == 0 {
		c = J
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		c = J
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = J
	goto a
r:
	if ah == 0 {
		goto f
	}
	bT = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[143])))
	bU = m.G5
	if B != bU {
		goto X
	}
	bV = m.G5
	if d != bV {
		goto h
	}
	C = 0
i:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if C == 0 {
		goto e
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	I = 179
	b7 = m.G6
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	D = Fn8355(m, b8, b+4, -2147483647)
	a = m.M
	if D == am {
		c = I
		goto a
	}
	an = 0
	Fn8388(m, D, an, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		c = I
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = I
	goto a
j:
	g = m.Env.PyObject_RichCompare(m, d, A, int32(3))
	a = m.M
	if g == 0 {
		goto g
	}
	bO = m.G9
	if g == bO {
		goto t
	}
	bP = m.G10
	if g == bP {
		goto t
	}
	bQ = m.G5
	if g != bQ {
		goto Y
	}
t:
	bR = m.G9
	O = base.B2i32(g == bR)
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if O < 0 {
		goto g
	}
	ah = O
	goto r
R:
	if l2 != 0 {
		goto b
	}
	c = 184
	goto a
Q:
	if l2 != 0 {
		goto b
	}
	c = 182
	goto a
P:
	bC = m.G5
	if l2 == bC {
		goto aa
	}
	ad = 177
	if l2 == 0 {
		c = ad
		goto a
	}
	bD = m.G1
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+54604)
	a = m.M
	c = ad
	goto a
aa:
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		d = L
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = bG
ab:
	bH = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[139])))
	bI = m.G5
	if A != bI {
		goto ac
	}
	bJ = m.G5
	if d != bJ {
		goto j
	}
	goto f
ac:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G34
	if N == bK {
		goto j
	}
	bL = m.G12
	if N != bL {
		goto ad
	}
	if d == A {
		goto f
	}
	goto j
ad:
	bM = m.G14
	if N != bM {
		goto j
	}
	if d == A {
		goto f
	}
	bN = m.Env.PyUnicode_Equal(m, d, A)
	a = m.M
	ah = base.B2i32(bN == 0)
	goto r
Y:
	bS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	O = bS
	goto Z
h:
	h = m.Env.PyObject_RichCompare(m, d, B, int32(3))
	a = m.M
	if h == 0 {
		goto g
	}
	b0 = m.G9
	if h == b0 {
		goto v
	}
	b1 = m.G10
	if h == b1 {
		goto v
	}
	b2 = m.G5
	if h != b2 {
		goto ae
	}
v:
	b3 = m.G9
	Q = base.B2i32(h == b3)
af:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto w
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if Q < 0 {
		goto g
	}
	C = Q
	goto i
X:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G34
	if P == bW {
		goto h
	}
	bX = m.G12
	if P != bX {
		goto ag
	}
	if d != B {
		goto h
	}
	C = 0
	goto i
ag:
	bY = m.G14
	if P != bY {
		goto h
	}
	if d == B {
		C = 0
		goto i
	}
	bZ = m.Env.PyUnicode_Equal(m, d, B)
	a = m.M
	C = base.B2i32(bZ == 0)
	goto i
ae:
	b4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Q = b4
	goto af
T:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto x
	}
	cb = m.G18
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aw, cc)
	a = m.M
	if cd != 0 {
		goto ah
	}
	c = 180
	goto a
x:
	ax = Fn8354(m, R)
	a = m.M
	if ax != 0 {
		i = ax
		goto p
	}
	c = 180
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	ch = m.Env.PyObject_GetAttr(m, i, ay)
	a = m.M
	j = ch
	goto V
W:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cj = m.G23
	if ci == cj {
		goto ai
	}
	t = j
	aG = b | 4
	p = 0
	aH = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	aI = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	u = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[146])))
	if u == 0 {
		goto ak
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
al:
	aK = m.Env.PyObject_Vectorcall(m, t, aG, aH, u)
	a = m.M
	if p == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if aK != 0 {
		goto am
	}
	c = 180
	goto a
ai:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
an:
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aD + 1
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	t = S
	aG = b
	p = T
	aH = 2
	goto aj
C:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if aa == 0 {
		y = Z
		z = ab
		goto n
	}
	r = Z
	o = aa
	s = ab
	goto c
ap:
	Fn8376(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
E:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto b
aq:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a9 + 1
ar:
	X = 184
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto as
	}
	r = 0
	o = q
	s = X
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aW + 1
at:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto au
	}
	y = l
	z = 182
	goto n
F:
	if aV == 0 {
		goto aq
	}
	goto k
l:
	aS = 181
	k = m.Env.PyObject_RichCompare(m, v, F, int32(2))
	a = m.M
	if k == 0 {
		c = aS
		goto a
	}
	cu = m.G9
	if k == cu {
		goto G
	}
	cv = m.G10
	if k == cv {
		goto G
	}
	cw = m.G5
	if k != cw {
		goto av
	}
G:
	cx = m.G9
	V = base.B2i32(k == cx)
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if V < 0 {
		c = aS
		goto a
	}
	aV = V
	goto F
ak:
	aR = 180
	if p == 0 {
		y = t
		z = aR
		goto n
	}
	Z = t
	aa = 0
	ab = aR
	K = p
	goto C
am:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aK
	cn = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[139])))
	co = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F != co {
		goto ax
	}
	cp = m.G5
	if v != cp {
		goto l
	}
	goto k
ax:
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = m.G34
	if U == cq {
		goto l
	}
	cr = m.G12
	if U != cr {
		goto ay
	}
	if v == F {
		goto k
	}
	goto l
ay:
	cs = m.G14
	if U != cs {
		goto l
	}
	if v == F {
		goto k
	}
	ct = m.Env.PyUnicode_Equal(m, v, F)
	a = m.M
	aV = base.B2i32(ct != 0)
	goto F
av:
	cy = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	V = cy
	goto aw
au:
	aX = 182
	aY = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[147])))
	cA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[148])))
	cB = m.Env.PyDict_SetItem(m, n, cz, cA)
	a = m.M
	if cB < 0 {
		r = l
		o = n
		s = aX
		goto c
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[139])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cF = m.Env.PyDict_SetItem(m, n, cD, cE)
	a = m.M
	if cF < 0 {
		r = l
		o = n
		s = aX
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	G = m.Env.PyObject_VectorcallMethod(m, cH, b, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto J
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	a3 = 182
	if G == 0 {
		c = a3
		goto a
	}
	a4 = Fn8557(m, l0, G, b+28)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if a4 == 1 {
		goto az
	}
	if a4 != 0 {
		c = a3
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 == 0 {
		bp = W
		goto E
	}
	goto b
az:
	Fn8376(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
as:
	ba = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[147])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[148])))
	cK = m.Env.PyDict_SetItem(m, e, cI, cJ)
	a = m.M
	if cK < 0 {
		r = e
		o = q
		s = X
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bb + 1
aA:
	bc = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.Env.PyObject_VectorcallMethod(m, cM, b, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if x == 0 {
		r = e
		o = q
		s = X
		goto c
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[152])))
	cP = m.Env.PyDict_SetItem(m, e, cO, x)
	a = m.M
	if !(0 <= cP) {
		Z = e
		aa = q
		ab = 184
		K = x
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	H = m.Env.PyObject_VectorcallMethod(m, cR, b, int32(-2147483646), int32(0))
	a = m.M
	Fn8319(m, q)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto N
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bj = 184
	if H == 0 {
		c = bj
		goto a
	}
	bk = Fn8557(m, l0, H, b+28)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto O
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	if bk == 1 {
		goto ap
	}
	if bk != 0 {
		c = bj
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bo
	if bo != 0 {
		goto b
	}
	bp = Y
	goto E
}
func Fn9089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bz, b, bA, L, N, X, bB, bC, l, x, bD, bE, bF, y, Y int32
	var c, z, bG, Z, bH, aa, bI, A, bJ, bK, bL, ab, ac, bM, e, bN int32
	var bO, bP, bQ, ad, ae, af, ag, bR, ah, bS, ai, bT, bU, bV, bW, aj int32
	var bX, ak, bY, al, bZ, b0, f, am, an, b1, b2, B, ao, O, ap, aq int32
	var ar, as, at, b3, au, b4, av, b5, b6, g, aw, b7, b8, b9, ca, ax int32
	var p, ay, k, P, cb, az, aA, Q, aB, t, aC, R, aD, q, r, S int32
	var cc, aE, cd, aF, ce, cf, h, C, cg, ch, ci, cj, aG, aH, aI, aJ int32
	var ck, aK, cl, aL, cm, cn, i, co, cp, cq, cr, aM, aN, aO, aP, aQ int32
	var T, cs, ct, D, aR, aS, u, v, cu, U, cv, cw, aT, aU, aV, E int32
	var aW, aX, aY, aZ, a0, a1, s, F, G, cx, cy, H, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, cz, bd, cA, be, cB, cC, j, cD, cE int32
	var cF, cG, bf, n, o, bg, bh, bi, bj, bk, bl, bm, bn, bo, cH, cI int32
	var I, bp, bq, br, bs, d, bt, V, bu, cJ, bv, cK, cL, J, K, bw int32
	var bx, by, w int32
	var cM int64
	_, _, _ = bF, bL, cy
	W = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	bA = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	if l3 == W {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 100125
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, A+99579, b)
	a = m.M
b:
	by = m.G1
	Fn8917(m, by+51028, 525, by+2374)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
r:
	if e != 0 {
		goto M
	}
	d = 526
a:
	bt = m.G1
	Fn8917(m, bt+51028, d, bt+2374)
	a = m.M
	V = 0
	bu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu == V {
		w = V
		goto e
	}
	J = bu
	K = V
N:
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		w = K
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		w = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	w = K
	goto e
O:
	bM = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	e = bM
	goto r
P:
	if l == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	bG = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[154])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aa == z {
		goto O
	}
	bI = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	e = bI
	goto r
p:
	if l2 != 1 {
		goto L
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	c = y
	goto h
q:
	bB = m.G1
	bC = Fn9042(m, l3, l1+l2<<2, b+56, b+52, l2, L, bB+51614)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bC < 0 {
		goto P
	}
	if l2 != 0 {
		c = l
		goto h
	}
	if l != 0 {
		c = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 100125
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, x+99579, b+32)
	a = m.M
	goto b
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto q
c:
	cJ = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < bv {
		goto S
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = bv + 1
S:
	cL = m.G5
	J = c
	K = cL
	goto N
M:
	bN = m.G9
	if e == bN {
		goto s
	}
	bO = m.G10
	if e == bO {
		goto s
	}
	bP = m.G5
	if e != bP {
		goto T
	}
s:
	bQ = m.G9
	ae = base.B2i32(e == bQ)
U:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if ae != 0 {
		goto c
	}
	bR = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[154])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if ai == 0 {
		goto V
	}
	bT = m.G9
	bU = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, bT)
	a = m.M
	aj = bU
W:
	if 0 <= aj {
		goto X
	}
	d = 527
	goto a
u:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if bk == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
Y:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	I = m.Env.PyObject_VectorcallMethod(m, cI, b+56, int32(-2147483647), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if I != 0 {
		goto Z
	}
	d = 532
	goto a
x:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	d = bi
	goto a
f:
	if o == 0 {
		d = n
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		d = n
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		d = n
		goto a
	}
	bi = n
	bj = o
	goto x
T:
	ad = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto U
	}
	n = 526
	o = e
	goto f
V:
	bV = m.G9
	bW = m.Env.PyObject_SetAttr(m, c, ah, bV)
	a = m.M
	aj = bW
	goto W
X:
	bX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[155])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if al == 0 {
		goto aa
	}
	bZ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	f = bZ
ab:
	if f == 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
ac:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto i
	}
	O = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		aq = O
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap
ad:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if B == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	b3 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[158])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if av == 0 {
		goto ae
	}
	b5 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	g = b5
af:
	aw = 531
	if g == 0 {
		d = aw
		goto a
	}
	b7 = m.G9
	if g == b7 {
		goto A
	}
	b8 = m.G10
	if g == b8 {
		goto A
	}
	b9 = m.G5
	if g != b9 {
		goto ag
	}
A:
	ca = m.G9
	ba = base.B2i32(g == ca)
ah:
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
	if ba == 0 {
		goto c
	}
	cz = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[159])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if be == 0 {
		goto ai
	}
	cB = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	j = cB
aj:
	if j == 0 {
		d = aw
		goto a
	}
	cD = m.G9
	if j == cD {
		goto C
	}
	cE = m.G10
	if j == cE {
		goto C
	}
	cF = m.G5
	if j != cF {
		goto ak
	}
C:
	cG = m.G9
	bk = base.B2i32(j == cG)
	goto u
aa:
	b0 = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	f = b0
	goto ab
y:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(p)+92))
	k = *(*int32)(unsafe.Add(a, uint32(ay)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = P
	if k == P {
		goto al
	}
	cb = m.G5
	if k != cb {
		goto am
	}
al:
	if k == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aD = 0
	q = aD
	r = aD
	S = P
an:
	Fn8918(m, p, b+76, b+72, b+68)
	a = m.M
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[158])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto ao
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	h = ce
ap:
	C = 531
	if h != 0 {
		goto aq
	}
	u = C
	v = 0
g:
	Fn8919(m, p, r, S, q)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8892(m, cu)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	cv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8892(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	cw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn8892(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	n = u
	o = v
	goto f
ae:
	b6 = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	g = b6
	goto af
ag:
	ax = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ax {
		ba = ax
		goto ah
	}
	n = 531
	o = g
	goto f
am:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
ar:
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t != 0 {
		goto as
	}
	R = 0
D:
	q = R
	r = Q
	S = k
	goto an
as:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		R = t
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	R = t
	goto D
ao:
	cf = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	h = cf
	goto ap
d:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = S
	if E == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if r == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cx == s {
		goto E
	}
	cy = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
E:
	H = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = G
	if H == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if F == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	a6 = 529
	if s == 0 {
		d = a6
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		d = a6
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	a9 = 529
	if a8 != 0 {
		d = a9
		goto a
	}
	bi = a9
	bj = s
	goto x
at:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
aq:
	cg = m.G9
	if h == cg {
		goto F
	}
	ch = m.G10
	if h == ch {
		goto F
	}
	ci = m.G5
	if h != ci {
		goto au
	}
F:
	cj = m.G9
	aH = base.B2i32(h == cj)
av:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto G
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if aH == 0 {
		goto d
	}
	ck = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[159])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aL == 0 {
		goto aw
	}
	cm = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	i = cm
ax:
	if i != 0 {
		goto ay
	}
	u = C
	v = 0
	goto g
au:
	aG = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aG < 0 {
		u = C
		v = h
		goto g
	}
	aH = aG
	goto av
aw:
	cn = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	i = cn
	goto ax
ay:
	co = m.G9
	if i == co {
		goto H
	}
	cp = m.G10
	if i == cp {
		goto H
	}
	cq = m.G5
	if i != cq {
		goto az
	}
H:
	cr = m.G9
	aN = base.B2i32(i == cr)
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto I
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if aN == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
aB:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ct, b+56, int32(-2147483647), T)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto J
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if D != 0 {
		goto at
	}
	u = 532
	v = T
	goto g
az:
	aM = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aM < 0 {
		u = C
		v = i
		goto g
	}
	aN = aM
	goto aA
ai:
	cC = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	j = cC
	goto aj
ak:
	bf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bf {
		bk = bf
		goto u
	}
	n = 531
	o = j
	goto f
Z:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
}
func Fn11144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bP, c, bQ, W, X, au, bR, bS, o, J, bT, bU, bV, K, av int32
	var p, aw, L, ax, bW, ay, az, q, bX, N, bY, bZ, b0, aA, aB, Y int32
	var b1, aC, aD, aE, aF, aG, aH, b, b2, Z, aI, b3, b4, aJ, b5, aa int32
	var aK, b6, b7, aL, b8, ab, aM, b9, ca, aN, aO, cb, ac, cc, w, aP int32
	var cd, aQ, aR, ce, cf, cg, ad, ch, ae, x, aS, ci, cj, aT, ck, af int32
	var cl, y, aU, aV, cm, cn, co, aW, k, z, cp, cq, cr, ag, A, aX int32
	var O, ah, cs, ct, cu, aY, aZ, cv, cw, g, a0, a1, a2, a3, P, B int32
	var cx, cy, cz, a4, a5, a6, ai, Q, aj, a7, n, a8, a9, cA, cB, cC int32
	var ba, bb, bc, cD, ak, cE, C, bd, be, cF, cG, cH, bf, al, bg, D int32
	var cI, cJ, cK, cL, bh, am, E, cM, cN, cO, cP, bi, bj, cQ, cR, bk int32
	var bl, R, cS, bm, bn, h, an, i, l, cT, cU, bo, cV, ao, bp, ap int32
	var bq, aq, br, ar, bs, bt, cW, cX, cY, bu, bv, F, cZ, c0, c1, c2 int32
	var G, bw, S, r, bx, by, c3, T, bz, bA, s, t, u, bB, bC, as int32
	var bD, bE, bF, d, e, f, bG, v, j, H, bH, bI, bJ, bK, bL, bM int32
	var U, bN, bO, I int32
	var c4, V int64
	_, _, _ = bV, bX, b0
	at = 0
	bP = m.G0
	c = bP - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = at
	bQ = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = c4
	if l3 == at {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 30400
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N + 100125
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, N+99579, c)
	a = m.M
b:
	aH = m.G1
	Fn10885(m, aH+30392, 721, aH+2805)
	a = m.M
	I = 0
d:
	m.G0 = c + 80
	return I
g:
	if v == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if U == 0 {
		I = j
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		I = j
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		I = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = j
	goto d
a:
	bG = m.G1
	Fn10885(m, bG+30392, e, bG+2805)
	a = m.M
	v = d
	j = 0
	H = f
	goto g
r:
	b2 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[161])))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		aJ = Z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[161])))
	aJ = b4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	b5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[162])))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		aL = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[162])))
	aL = b7
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	b8 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[163])))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		aN = ab
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[163])))
	aN = ca
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[164])))
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[165])))
	cc = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ac, cc)
	a = m.M
	if w == 0 {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if aP < 1073741824 {
		goto O
	}
	cd = m.G5
	if w == cd {
		goto j
	}
c:
	bc = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[164])))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[165])))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ak, cE)
	a = m.M
	if C == 0 {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		al = C
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bd + 1
	al = C
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bg = 0
	D = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[166])))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[167])))
	cK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[164])))
	cL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[168])))
	bh = Fn10895(m, D+823296, bg, cI, b, cJ, cK, cL)
	a = m.M
	if bh != 0 {
		goto Q
	}
	d = bg
	e = 731
	f = b
	goto a
t:
	Y = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aC = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, L, Y)
	a = m.M
	if aC != 0 {
		b = aC
		goto r
	}
	aD = 721
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		d = Y
		e = aD
		f = aE
		goto a
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	d = Y
	e = aD
	f = aG
	goto a
R:
	if o == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
k:
	aw = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[169])))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[170])))
	if ax < 1 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if bW != 32 {
		goto t
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[170]))) = az
	q = *(*int32)(unsafe.Add(a, uint32(ay+931188+az<<2)+uint32(_consts[171])))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(q))) = V
	bX = m.Env.PyObject_Init(m, q, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	b = q
	goto r
o:
	if l2 != 1 {
		goto J
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	p = K
	goto k
p:
	bR = m.G1
	bS = Fn11038(m, l3, l1+l2<<2, c+64, c+60, l2, W, bR+30400)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bS < 0 {
		goto R
	}
	if l2 != 0 {
		p = o
		goto k
	}
	if o != 0 {
		p = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J + 30400
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J + 100125
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+99579, c+32)
	a = m.M
	goto b
I:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	goto p
u:
	d = 0
	e = 727
	f = b
	goto a
v:
	d = 0
	e = 728
	f = b
	goto a
w:
	d = 0
	e = 729
	f = b
	goto a
U:
	if 1073741823 < ai {
		d = B
		e = P
		f = b
		goto a
	}
	bF = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		d = B
		e = P
		f = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = B
	e = P
	f = b
	goto a
V:
	as = 728
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		d = z
		e = as
		f = b
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		d = z
		e = as
		f = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = z
	e = as
	f = b
	goto a
e:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		d = s
		e = u
		f = b
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		d = s
		e = u
		f = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = s
	e = u
	f = b
	goto a
j:
	aT = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[164])))
	af = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[172])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ck, af, cl)
	a = m.M
	if y == 0 {
		goto W
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		k = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	k = y
x:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cq
	cr = m.G49
	ag = c + 68
	A = Fn10894(m, cr, ag, -2147483647)
	a = m.M
	if A == z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	aX = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[174])))
	ah = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[175])))
	if ah != cs {
		goto X
	}
	aY = 24
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(O+aY)))
	if aZ == 0 {
		goto y
	}
	cv = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, O, ag, -2147483646, 0)
	a = m.M
	g = cv
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	P = 728
	B = 0
	if g == B {
		d = B
		e = P
		f = b
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cy = m.G31
	if cx != cy {
		goto B
	}
	cz = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, g)
	a = m.M
	if cz == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4 <= 1073741823 {
		goto aa
	}
	n = g
l:
	a8 = 0
	a9 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[164])))
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[165])))
	cC = m.Env.PyDict_SetItem(m, cA, cB, n)
	a = m.M
	if a8 <= cC {
		goto ab
	}
	s = a8
	t = n
	u = 728
	goto e
C:
	if 1073741823 < ae {
		goto D
	}
	aS = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ci = m.G5
	if x == ci {
		goto j
	}
	goto c
N:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ac
	}
	ce = m.G18
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aR, cf)
	a = m.M
	if cg == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ad = Fn10904(m, ac)
	a = m.M
	if ad == 0 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = ch
	x = ad
	goto C
O:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	ae = aQ
	x = w
	goto C
D:
	cj = m.G5
	if x != cj {
		goto c
	}
	goto j
W:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ad
	}
	cm = m.G18
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aV, cn)
	a = m.M
	if co == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aW = Fn10904(m, af)
	a = m.M
	if aW == 0 {
		goto v
	}
	k = aW
	goto x
y:
	cw = m.Env.PyObject_VectorcallDict(m, O, ag, int32(-2147483646), int32(0))
	a = m.M
	g = cw
	goto Z
X:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+85)))
	if ct&8 == 0 {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	aY = cu
	goto Y
E:
	if 1073741823 < aj {
		n = Q
		goto l
	}
	a7 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		n = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = Q
	goto l
B:
	a6 = m.Env.PySequence_List(m, g)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 == 0 {
		goto U
	}
	Q = a6
	aj = ai
	goto E
aa:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	Q = g
	aj = a5
	goto E
ab:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
P:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto ae
	}
	cF = m.G18
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, be, cG)
	a = m.M
	if cH == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	bf = Fn10904(m, ak)
	a = m.M
	if bf == 0 {
		goto w
	}
	al = bf
	goto s
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	am = 0
	E = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[176])))
	cN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167])))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
	cP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[177])))
	bi = Fn10895(m, E+823312, am, cM, b, cN, cO, cP)
	a = m.M
	if bi == 0 {
		d = am
		e = 735
		f = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cQ = m.G31
	if bj == cQ {
		goto af
	}
	cR = m.G32
	if bj != cR {
		goto ag
	}
af:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		bl = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bk + 1
	bl = 0
ah:
	bn = bl
	h = p
	an = 0
ai:
	i = 0
	l = bn
m:
	if an != 0 {
		goto aj
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cU = m.G31
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cT != cU {
		goto ak
	}
	if bo <= l {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cV+l<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bp < 1073741824 {
		aq = ao
		br = bp
		goto F
	}
	ar = ao
G:
	S = l + 1
	r = ar
al:
	if i == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = Fn11145(m, c3, r)
	a = m.M
	if T != 0 {
		goto am
	}
	s = r
	t = h
	u = 743
	goto e
an:
	s = 0
	t = R
	u = 742
	goto e
ag:
	R = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if R == 0 {
		d = am
		e = 742
		f = b
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	if bm == 0 {
		goto an
	}
	bn = -1
	h = R
	an = bm
	goto ai
f:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	F = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[178])))
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	c2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[179])))
	G = Fn10895(m, F+823328, 0, cZ, b, c0, c1, c2)
	a = m.M
	if G != 0 {
		goto ao
	}
	d = i
	e = 745
	f = b
	goto a
aj:
	bs = m.T0[an].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if bs != 0 {
		S = l
		r = bs
		goto al
	}
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto f
	}
	cW = m.G27
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn10925(m, bt, cX)
	a = m.M
	if cY != 0 {
		goto ap
	}
	s = i
	t = h
	u = 742
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(aq))) = br + 1
	ar = aq
	goto G
ak:
	if bo <= l {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h+16+l<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bq {
		ar = ap
		goto G
	}
	aq = ap
	br = bq
	goto F
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		v = i
		j = G
		H = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bw + 1
	v = i
	j = G
	H = b
	goto g
am:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		i = r
		l = S
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		i = r
		l = S
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	i = r
	l = S
	goto m
}
func Fn11195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bJ, b, bK, Q, R, ae, bL, bM, l, v, bN, bO, bP, w, af int32
	var c, bQ, ag, bR, ah, bS, x, bT, bU, bV, ai, aj, bW, d, ak, bX int32
	var bY, bZ, b0, al, am, an, ao, b1, ap, b2, aq, b3, b4, e, ar, as int32
	var S, b5, b6, y, at, T, au, av, aw, ax, ay, n, b7, b8, b9, az int32
	var aA, aB, z, U, ca, cb, cc, aC, aD, cd, ce, f, aE, aF, aG, aH int32
	var aI, cf, cg, A, aJ, V, aK, aL, aM, aN, aO, ch, aP, ci, cj, aQ int32
	var p, q, r, B, aR, aS, aT, i, W, ck, aU, aV, X, aW, t, aX int32
	var Y, aY, j, k, Z, o, cl, cm, cn, aZ, a0, a1, C, aa, co, cp int32
	var cq, a2, a3, cr, cs, g, a4, a5, a6, a7, ct, cu, D, a8, ab, a9 int32
	var ba, bb, bc, bd, be, E, bf, bg, bh, bi, bj, bk, s, F, G, cv int32
	var cw, H, bl, bm, bn, bo, bp, bq, br, I, bs, bt, bu, bv, bw, bx int32
	var J, by, bz, K, bA, bB, L, N, bC, bD, h, bE, ac, bF, O, P int32
	var bG, bH, bI, u int32
	var cx int64
	_, _, _ = bP, bV, cw
	ad = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bK = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	if l3 == ad {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 100125
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, x+99579, b)
	a = m.M
b:
	bI = m.G1
	Fn10885(m, bI+51314, 1239, bI+2805)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
x:
	ak = 1241
	if d == 0 {
		aQ = ak
		goto y
	}
	bX = m.G9
	if d == bX {
		goto z
	}
	bY = m.G10
	if d == bY {
		goto z
	}
	bZ = m.G5
	if d != bZ {
		goto M
	}
z:
	b0 = m.G9
	am = base.B2i32(d == b0)
N:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto A
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if am == 0 {
		goto d
	}
	b1 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[182])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aq == 0 {
		goto O
	}
	b3 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	e = b3
P:
	ar = 1242
	if e == 0 {
		aQ = ar
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
Q:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	y = m.Env.PyObject_VectorcallMethod(m, b6, b+56, int32(-2147483647), S)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto e
	}
	T = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		av = T
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto e
	}
	av = au
R:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if y == 0 {
		p = S
		q = ar
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto S
	}
	b7 = m.G1
	b8 = m.G6
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+41105)
	a = m.M
	h = 1244
a:
	bE = m.G1
	Fn10885(m, bE+51314, h, bE+2805)
	a = m.M
	ac = 0
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bF == ac {
		u = ac
		goto c
	}
	O = ac
	P = bF
T:
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		u = O
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		u = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	u = O
	goto c
U:
	bW = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bW
	goto x
V:
	if l == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	bQ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[181])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ah == 0 {
		goto U
	}
	bS = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bS
	goto x
v:
	if l2 != 1 {
		goto L
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto g
w:
	bL = m.G1
	bM = Fn11038(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bL+51614)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < 0 {
		goto V
	}
	if l2 != 0 {
		c = l
		goto g
	}
	if l != 0 {
		c = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 100125
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, v+99579, b+32)
	a = m.M
	goto b
K:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto w
f:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	if p == B {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(r)+92))
	i = *(*int32)(unsafe.Add(a, uint32(aT)))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = W
	if i == W {
		goto Y
	}
	ck = m.G5
	if i != ck {
		goto Z
	}
Y:
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aY = 0
	j = aY
	k = aY
	Z = W
aa:
	Fn10886(m, r, b+76, b+72, b+68)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto ab
	}
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+41105)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(r)+92))
	I = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Z
	if I == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = 1244
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		h = L
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		h = L
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		h = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	h = L
	goto a
y:
	p = 0
	q = aQ
	goto f
M:
	al = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if al < 0 {
		p = d
		q = ak
		goto f
	}
	am = al
	goto N
O:
	b4 = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	e = b4
	goto P
S:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = b + 60
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[184])))
	U = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[175])))
	if U != ca {
		goto ad
	}
	aC = 24
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(z+aC)))
	if aD == 0 {
		goto C
	}
	cd = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aA, -2147483646, 0)
	a = m.M
	f = cd
af:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	aG = 1244
	if f == 0 {
		h = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
ag:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	A = m.Env.PyObject_VectorcallMethod(m, cg, b+56, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto o
	}
	V = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		aL = V
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK
ah:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if A == 0 {
		h = aG
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	ch = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aP {
		goto ai
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aP + 1
ai:
	cj = m.G5
	O = cj
	P = c
	goto T
C:
	ce = m.Env.PyObject_VectorcallDict(m, z, aA, int32(-2147483646), int32(0))
	a = m.M
	f = ce
	goto af
ad:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if cb&8 == 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aC = cc
	goto ae
Z:
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
aj:
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t != 0 {
		goto ak
	}
	Y = 0
F:
	j = Y
	k = X
	Z = i
	goto aa
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		Y = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aX + 1
	Y = t
	goto F
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a0 = b + 60
	a1 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[184])))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+4))
	co = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[175])))
	if aa != co {
		goto am
	}
	a2 = 24
an:
	a3 = *(*int32)(unsafe.Add(a, uint32(C+a2)))
	if a3 == 0 {
		goto G
	}
	cr = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, a0, -2147483646, 0)
	a = m.M
	g = cr
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if g == 0 {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
ap:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	D = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto p
	}
	ab = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		ba = ab
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9
aq:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if D == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(r)+92))
	E = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Z
	if E == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto J
	}
	cv = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cv == s {
		goto J
	}
	cw = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
J:
	H = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if H == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if s == 0 {
		h = q
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bp {
		h = q
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = q
	goto a
G:
	cs = m.Env.PyObject_VectorcallDict(m, C, a0, int32(-2147483646), int32(0))
	a = m.M
	g = cs
	goto ao
am:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if cp&8 == 0 {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	a2 = cq
	goto an
}
func Fn11253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, b, u, b6, ax, ac, ad, ay, ae, az, af, aA, ag, aB, ah, aC int32
	var ai, aD, b7, b8, aE, b9, v, aF, w, aG, x, aH, y, aI, ca, aJ int32
	var cb, aK, z, aL, cc, A, aM, B, cd, aj, ce, d, C, aN, aO, D int32
	var aP, aQ, aR, E, aS, aT, aU, aV, F, aW, ak, al, am, an, ao, aX int32
	var ap, aY, cf, G, aZ, aq, H, a0, ar, cg, a1, ch, a2, as, ci, I int32
	var a3, l, cj, a4, a5, ck, cl, cm, i, n, o, p, a6, cn, J, co int32
	var at, cp, q, a7, a8, cq, cr, cs, a9, e, ct, ba, cu, bb, cv, cw int32
	var g, K, bc, cx, cy, r, s, bd, be, au, av, bf, bg, f, c, L int32
	var N, cz, h, bh, O, bi, bj, bk, bl, bm, bn, bo, bp, cA, bq, cB int32
	var br, cC, cD, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, j int32
	var bE, k, P, bF, bG, Q, bH, bI, R, bJ, bK, S, bL, bM, T, bN int32
	var bO, U, bP, bQ, bR, V, cE, cF, cG, W, bS, bT, X, bU, bV, Y int32
	var bW, bX, Z, bY, bZ, aa, b0, b1, ab, b2, b3, b4, t int32
	var aw, cH, cI, cJ int64
	_, _, _ = cj, cm, cG
	b5 = m.G0
	b = b5 - 128
	m.G0 = b
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	u = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	cH = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto f
	}
	if ac == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	cj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto O
	}
	a4 = l + 4790
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 2 {
		goto Q
	}
	a5 = 6
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, l+99579, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bV
	if bV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX
	if bX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	b4 = m.G1
	Fn10885(m, b4+75720, 2242, b4+2805)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 20997
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, V+99579, b+32)
	a = m.M
	goto f
a:
	a6 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	co = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[164])))
	at = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[191])))
	cp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, co, at, cp)
	a = m.M
	if q == 0 {
		goto S
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		e = q
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
	e = q
B:
	ct = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[192])))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if bb == 0 {
		goto T
	}
	cv = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, e, ba)
	a = m.M
	g = cv
U:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto V
	}
	if 1073741823 < K {
		goto C
	}
	bc = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cy = m.G23
	if cx == cy {
		goto W
	}
	f = g
	c = 0
	L = b + 64 | 4
	N = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cz = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[193])))
	if h == 0 {
		goto X
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
Y:
	O = m.Env.PyObject_Vectorcall(m, f, L, N, h)
	a = m.M
	if c == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto D
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if O == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	cA = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[194])))
	cB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if br == 0 {
		goto Z
	}
	cC = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, J, bq, i)
	a = m.M
	bs = cC
aa:
	if 0 <= bs {
		goto ab
	}
	j = 2246
b:
	bE = m.G1
	Fn10885(m, bE+75720, j, bE+2805)
	a = m.M
	k = 0
G:
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U == 0 {
		t = k
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		t = k
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	t = k
	goto d
t:
	d = 0
	switch l2 + -2 {
	case 0:
		ak = d
		al = d
		am = d
		an = d
		goto H
	case 1:
		aT = d
		aU = d
		aV = d
		goto I
	case 2:
		aQ = d
		aR = d
		goto J
	case 3:
		aO = d
		goto K
	case 4:
		goto ac
	default:
		goto N
	}
u:
	b7 = m.G1
	b8 = Fn11038(m, l3, l1+l2<<2, b+64, b+96, l2, ac, b7+76841)
	a = m.M
	if b8 < 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		w = aE
		goto ad
	}
	b9 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[189])))
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	w = v
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG != 0 {
		y = aG
		goto af
	}
	x = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	y = x
af:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aI != 0 {
		z = aI
		goto ah
	}
	ca = m.G9
	aJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aJ {
		goto ai
	}
	cb = m.G9
	*(*int32)(unsafe.Add(a, uint32(cb))) = aJ + 1
ai:
	aK = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	z = aK
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL != 0 {
		B = aL
		goto aj
	}
	cc = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[190])))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	B = A
aj:
	if 1 < uint32(l2) {
		i = B
		n = y
		o = w
		p = z
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cd == 0 {
		bR = l2
		goto A
	}
	aj = l2 + 1
	if aj == 2 {
		i = B
		n = y
		o = w
		p = z
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+96+aj<<2)))
	if ce == 0 {
		bR = aj
		goto A
	}
	i = B
	n = y
	o = w
	p = z
	goto a
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	goto u
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	goto v
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	goto w
y:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	goto x
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	goto y
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	goto z
H:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aY + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	if am != 0 {
		aq = am
		goto at
	}
	cf = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[189])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	aq = G
at:
	if al != 0 {
		ar = al
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	ar = H
av:
	if an != 0 {
		as = an
		goto ax
	}
	cg = m.G9
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < a1 {
		goto ay
	}
	ch = m.G9
	*(*int32)(unsafe.Add(a, uint32(ch))) = a1 + 1
ay:
	a2 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	as = a2
ax:
	if ak != 0 {
		i = ak
		n = ar
		o = aq
		p = as
		goto a
	}
	ci = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[190])))
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a3 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	i = I
	n = ar
	o = aq
	p = as
	goto a
I:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aW + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	ak = aT
	al = aU
	am = F
	an = aV
	goto H
J:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	aT = aQ
	aU = E
	aV = aR
	goto I
K:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	aQ = aO
	aR = D
	goto J
ac:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	aO = C
	goto K
O:
	a4 = l + 5543
	goto P
Q:
	a5 = 2
	goto R
e:
	j = 2244
	goto b
S:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aE
	}
	cq = m.G18
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a8, cr)
	a = m.M
	if cs == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a9 = Fn10904(m, at)
	a = m.M
	if a9 == 0 {
		goto e
	}
	e = a9
	goto B
T:
	cw = m.Env.PyObject_GetAttr(m, e, ba)
	a = m.M
	g = cw
	goto U
L:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto e
V:
	bB = 2244
	if 1073741823 < K {
		j = bB
		goto b
	}
	bC = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		j = bB
		goto b
	}
	bD = e
	goto L
W:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bd + 1
aF:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be + 1
aG:
	au = 3
	av = b + 64
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		f = r
		c = s
		L = av
		N = au
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		f = r
		c = s
		L = av
		N = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = r
	c = s
	L = av
	N = au
	goto l
X:
	if c == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	by = 2244
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		j = by
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA == 0 {
		bD = f
		goto L
	}
	j = by
	goto b
Z:
	cD = m.Env.PyObject_SetAttr(m, J, bq, i)
	a = m.M
	bs = cD
	goto aa
ab:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		k = bt
		goto G
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	k = bv
	goto G
}
