//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p101"
	"unsafe"
)

func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bG, b, bH, T, U, af, bI, ag, bJ, n, I, bK, bL, bM, J int32
	var ah, c, bN, ai, bO, aj, bP, K, bQ, bR, bS, ak, al, bT, f, bU int32
	var bV, bW, bX, am, an, ao, ap, bY, aq, bZ, ar, b0, b1, V, as, b2 int32
	var W, b3, D, at, au, b4, b5, b6, av, g, b7, b8, b9, ca, aw, ax int32
	var ay, az, aA, cb, X, cc, E, aB, aC, cd, ce, cf, aD, cg, aE, ch int32
	var aF, ci, cj, Y, j, ck, aG, cl, aH, cm, cn, e, aI, L, aJ, aK int32
	var co, aL, cp, aM, cq, cr, h, Z, cs, aN, ct, aO, cu, cv, k, aa int32
	var aP, cw, aQ, cx, aR, cy, cz, l, cA, aS, cB, aT, cC, cD, o, cE int32
	var cF, ab, ac, aU, aV, aW, aX, aY, x, i, aZ, cG, p, a0, q, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, cH, bf, cI int32
	var bg, cJ, cK, bh, bi, bj, cL, bk, cM, bl, cN, cO, ad, bm, bn, r int32
	var y, z, A, B, C, bo, bp, N, O, P, Q, R, bq, br, s, t int32
	var u, v, bs, bt, bu, bv, bw, bx, F, G, by, bz, bA, bB, d, bC int32
	var w, S, bD, bE, bF, H int32
	var cP int64
	_, _ = bM, bS
	ae = 0
	bG = m.G0
	b = bG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bH = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == ae {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 42655
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 122704
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+122245, b)
	a = m.M
b:
	bF = m.G1
	Fn646(m, bF+42614, 291, bF+3939)
	a = m.M
	H = 0
c:
	m.G0 = b + 96
	return H
o:
	if f != 0 {
		goto K
	}
	d = 293
a:
	bC = m.G1
	Fn646(m, bC+42614, d, bC+3939)
	a = m.M
	w = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		H = w
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		H = w
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		H = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = w
	goto c
L:
	bT = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	f = bT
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
f:
	bN = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aj == 0 {
		goto L
	}
	bP = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	f = bP
	goto o
m:
	if l2 != 1 {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	c = J
	goto f
n:
	bI = m.G1
	ag = 0
	bJ = Fn692(m, l3, l1+l2<<2, b+64, b+60, l2, T, bI+42655, ag)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bJ < ag {
		goto M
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
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 42655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 122704
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, I+122245, b+32)
	a = m.M
	goto b
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto n
K:
	bU = m.G22
	if f == bU {
		goto p
	}
	bV = m.G21
	if f == bV {
		goto p
	}
	bW = m.G5
	if f != bW {
		goto P
	}
p:
	bX = m.G22
	an = base.B2i32(f == bX)
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if an == 0 {
		goto R
	}
	bY = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ar == 0 {
		goto S
	}
	b0 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	V = b0
T:
	if V != 0 {
		w = V
		goto e
	}
	d = 294
	goto a
r:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	d = bB
	goto a
g:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		d = G
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		d = G
		goto a
	}
	bA = F
	bB = G
	goto r
P:
	am = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= am {
		an = am
		goto Q
	}
	F = f
	G = 293
	goto g
R:
	as = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	W = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b2, W, b3)
	a = m.M
	if D == 0 {
		goto U
	}
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < at {
		g = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = at + 1
	g = D
s:
	b7 = m.G22
	if g == b7 {
		goto t
	}
	b8 = m.G21
	if g == b8 {
		goto t
	}
	b9 = m.G5
	if g != b9 {
		goto V
	}
t:
	ca = m.G22
	ax = base.B2i32(g == ca)
W:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if ax == 0 {
		goto X
	}
	aA = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cb, X, cc)
	a = m.M
	if E == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		j = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aB + 1
	j = E
v:
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[5])))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aH == 0 {
		goto Z
	}
	cm = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, aG)
	a = m.M
	e = cm
aa:
	aI = 297
	if e != 0 {
		goto ab
	}
	L = 0
	r = j
	y = L
	z = L
	A = L
	B = aI
	C = L
d:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if z == 0 {
		s = y
		t = A
		u = B
		v = C
		goto h
	}
	N = y
	O = z
	P = A
	Q = B
	R = C
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bq {
		s = N
		t = P
		u = Q
		v = R
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = br
	if br != 0 {
		s = N
		t = P
		u = Q
		v = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	s = N
	t = P
	u = Q
	v = R
h:
	if t == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if s == 0 {
		d = u
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		d = u
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		d = u
		goto a
	}
	bA = s
	bB = u
	goto r
S:
	b1 = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	V = b1
	goto T
U:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto x
	}
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, au, b5)
	a = m.M
	if b6 != 0 {
		goto ad
	}
	d = 296
	goto a
x:
	av = Fn648(m, W)
	a = m.M
	if av != 0 {
		g = av
		goto s
	}
	d = 296
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto W
	}
	F = g
	G = 296
	goto g
X:
	cg = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[4])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aF == 0 {
		goto ae
	}
	ci = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	Y = ci
af:
	if Y != 0 {
		w = Y
		goto e
	}
	d = 304
	goto a
Y:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto y
	}
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aC, ce)
	a = m.M
	if cf != 0 {
		goto ag
	}
	d = 297
	goto a
y:
	aD = Fn648(m, X)
	a = m.M
	if aD != 0 {
		j = aD
		goto v
	}
	d = 297
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ae:
	cj = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	Y = cj
	goto af
Z:
	cn = m.Env.PyObject_GetAttr(m, j, aG)
	a = m.M
	e = cn
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	co = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[6])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aM == 0 {
		goto ah
	}
	cq = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	h = cq
ai:
	if h != 0 {
		goto aj
	}
	Z = 0
	N = Z
	O = e
	P = Z
	Q = 298
	R = Z
	goto ac
ah:
	cr = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	h = cr
	goto ai
aj:
	cs = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[7])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aO == 0 {
		goto ak
	}
	cu = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cu
al:
	aa = 0
	if k != 0 {
		goto am
	}
	aP = 0
	r = h
	y = aa
	z = e
	A = aP
	B = 299
	C = aP
	goto d
ak:
	cv = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cv
	goto al
am:
	cw = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[8])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aR == 0 {
		goto an
	}
	cy = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	l = cy
ao:
	if l != 0 {
		goto ap
	}
	r = h
	y = aa
	z = e
	A = k
	B = 300
	C = 0
	goto d
an:
	cz = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	l = cz
	goto ao
ap:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[9])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aT == 0 {
		goto aq
	}
	cC = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	o = cC
ar:
	if o != 0 {
		goto as
	}
	r = h
	y = aa
	z = e
	A = k
	B = 301
	C = l
	goto d
aq:
	cD = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	o = cD
	goto ar
as:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G27
	if cE == cF {
		goto at
	}
	aY = b + 64 | 4
	x = e
	i = 0
	aZ = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cG = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[10])))
	if p == 0 {
		goto av
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a0 + 1
aw:
	q = m.Env.PyObject_Vectorcall(m, x, aY, aZ, p)
	a = m.M
	if i == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if q != 0 {
		goto ax
	}
	d = 297
	goto a
at:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
ay:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + 1
az:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	aY = b + 64
	x = ab
	i = ac
	aZ = 2
	goto au
av:
	if i == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	r = h
	y = o
	z = x
	A = k
	B = aI
	C = l
	goto d
ax:
	cH = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if bg == 0 {
		goto aA
	}
	cJ = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, q)
	a = m.M
	bh = cJ
aB:
	if 0 <= bh {
		goto aC
	}
	F = q
	G = 297
	goto g
aA:
	cK = m.Env.PyObject_SetAttr(m, c, bf, q)
	a = m.M
	bh = cK
	goto aB
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	cL = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bl == 0 {
		goto aD
	}
	cN = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	ad = cN
aE:
	if ad != 0 {
		w = ad
		goto e
	}
	d = 303
	goto a
aD:
	cO = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	ad = cO
	goto aE
}
func Fn715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bZ, b, an, b0, U, b1, v, ao, b2, ap, aq, b3, b4, b5, V, b6 int32
	var w, W, ar, b7, b8, as, b9, X, ca, x, at, au, cb, cc, cd, av int32
	var j, aw, ce, Y, cf, y, ax, ay, cg, ch, ci, az, k, aA, aB, aC int32
	var aD, aE, aF, cj, aG, ck, Z, cl, z, aH, aI, cm, cn, co, aJ, cp int32
	var aa, cq, A, aK, aL, cr, cs, ct, aM, f, aN, cu, ab, cv, B, aO int32
	var aP, cw, cx, cy, aQ, o, cz, cA, ac, ad, aR, aS, aT, aU, C, aV int32
	var p, aW, cB, cC, e, aX, aY, aZ, a0, a1, a2, a3, cD, ae, cE, D int32
	var a4, a5, cF, cG, cH, a6, g, cI, cJ, O, E, a7, a8, a9, ba, cK int32
	var cL, bb, cM, af, cN, bc, F, l, G, bd, be, bf, P, bg, bh, bi int32
	var bj, bk, bl, bm, bn, h, bo, cO, ag, cP, H, bp, bq, cQ, cR, cS int32
	var br, i, bs, cT, ah, cU, I, bt, bu, cV, cW, cX, bv, q, cY, cZ int32
	var ai, aj, bw, bx, by, bz, J, bA, r, bB, c0, c1, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, Q, ak, al, am, bK, bL, R, S, T, bM, bN, bO int32
	var K, s, t, u, bP, bQ, bR, bS, bT, bU, bV, c, d, bW, L, N int32
	var bX, bY, n int32
	bZ = m.G0
	b = bZ - 16
	m.G0 = b
	an = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b0, U, b1)
	a = m.M
	if v == 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao < 1073741824 {
		goto R
	}
	b2 = m.G5
	if v == b2 {
		goto d
	}
	h = 0
c:
	bo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[12])))
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ag, cP)
	a = m.M
	if H == 0 {
		goto S
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		i = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	i = H
j:
	bs = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[2])))
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3])))
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ah, cU)
	a = m.M
	if I == 0 {
		goto T
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		q = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bt + 1
	q = I
k:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cZ = m.G27
	if cY == cZ {
		goto U
	}
	J = i
	bA = b + 8
	r = 0
	bB = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	bC = Fn639(m, J, bA, bB)
	a = m.M
	if r == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if bC != 0 {
		L = h
		N = bC
		goto W
	}
	c = h
	d = 474
a:
	bW = m.G1
	Fn646(m, bW+43745, d, bW+3939)
	a = m.M
	L = c
	N = 0
W:
	if L == 0 {
		n = N
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		n = N
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		n = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = N
b:
	m.G0 = b + 16
	return n
n:
	c = 0
	d = 464
	goto a
o:
	c = 0
	d = 465
	goto a
p:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	c = bU
	d = bV
	goto a
f:
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if s == 0 {
		c = t
		d = u
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		c = t
		d = u
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		c = t
		d = u
		goto a
	}
	bT = s
	bU = t
	bV = u
	goto p
r:
	bO = 0
	K = j
	s = bO
	t = bO
	u = 465
	goto f
s:
	c = 0
	d = 466
	goto a
g:
	c = 0
	d = 468
	goto a
t:
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		c = S
		d = T
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		c = S
		d = T
		goto a
	}
	bT = R
	bU = S
	bV = T
	goto p
u:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if ak == 0 {
		c = al
		d = am
		goto a
	}
	R = ak
	S = al
	T = am
	goto t
w:
	bJ = 0
	Q = f
	ak = bJ
	al = bJ
	am = 469
	goto u
X:
	R = g
	S = e
	T = 471
	goto t
Y:
	Q = E
	ak = O
	al = e
	am = 471
	goto u
d:
	as = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[11])))
	ca = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b9, X, ca)
	a = m.M
	if x == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		j = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
	j = x
x:
	aw = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14])))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ce, Y, cf)
	a = m.M
	if y == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		k = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	k = y
y:
	aA = 0
	aB = m.Env.PySequence_Contains(m, k, j)
	a = m.M
	if aA <= aB {
		goto ab
	}
	K = j
	s = k
	t = aA
	u = 465
	goto f
z:
	if 1073741823 < W {
		goto A
	}
	ar = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b7 = m.G5
	if w == b7 {
		goto d
	}
	h = 0
	goto c
Q:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ac
	}
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aq, b4)
	a = m.M
	if b5 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	V = Fn648(m, U)
	a = m.M
	if V == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	w = V
	W = b6
	goto z
R:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	w = v
	W = ap
	goto z
A:
	b8 = m.G5
	if w == b8 {
		goto d
	}
	h = 0
	goto c
Z:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	cb = m.G13
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, au, cc)
	a = m.M
	if cd == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn648(m, X)
	a = m.M
	if av == 0 {
		goto o
	}
	j = av
	goto x
aa:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ae
	}
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, ay, ch)
	a = m.M
	if ci == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	az = Fn648(m, Y)
	a = m.M
	if az == 0 {
		goto r
	}
	k = az
	goto y
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cj = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	if aB != 0 {
		goto af
	}
	ck = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[15])))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aG, Z, cl)
	a = m.M
	if z == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		n = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aH + 1
	n = z
	goto b
af:
	cp = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[16])))
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, cq)
	a = m.M
	if A == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		f = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	f = A
D:
	aN = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[2])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[11])))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ab, cv)
	a = m.M
	if B == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		o = B
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	o = B
E:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G27
	if cz == cA {
		goto aj
	}
	C = f
	aV = b + 8
	p = 0
	aW = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cC
	e = Fn639(m, C, aV, aW)
	a = m.M
	if p == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if e == 0 {
		goto g
	}
	a3 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[18])))
	cE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ae, cE)
	a = m.M
	if D == 0 {
		goto al
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		g = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
	g = D
H:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = m.G27
	if cI != cJ {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 + 1
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a8 + 1
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cK = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	cL = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[19])))
	if bb == 0 {
		goto Y
	}
	F = E
	l = bb
	G = O
	bd = b + 4
	be = 2
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bf + 1
aq:
	P = m.Env.PyObject_Vectorcall(m, G, bd, be, l)
	a = m.M
	if F == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if P != 0 {
		goto ar
	}
	c = e
	d = 471
	goto a
ag:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	cm = m.G13
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aI, cn)
	a = m.M
	if co == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn648(m, Z)
	a = m.M
	if aJ == 0 {
		goto s
	}
	n = aJ
	goto b
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto at
	}
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aL, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aM = Fn648(m, aa)
	a = m.M
	if aM == 0 {
		goto g
	}
	f = aM
	goto D
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto au
	}
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aP, cx)
	a = m.M
	if cy == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aQ = Fn648(m, ab)
	a = m.M
	if aQ == 0 {
		goto w
	}
	o = aQ
	goto E
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
av:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto L
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	C = ac
	aV = b + 4
	p = ad
	aW = 3
	goto ak
al:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto M
	}
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, a5, cG)
	a = m.M
	if cH != 0 {
		goto ax
	}
	c = e
	d = 471
	goto a
M:
	a6 = Fn648(m, ae)
	a = m.M
	if a6 != 0 {
		g = a6
		goto H
	}
	c = e
	d = 471
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
am:
	cM = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	cN = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[19])))
	if bc == af {
		goto X
	}
	F = af
	l = bc
	G = g
	bd = b + 8
	be = -2147483647
	goto ap
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		h = e
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = e
	goto c
S:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto N
	}
	cQ = m.G13
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bq, cR)
	a = m.M
	if cS != 0 {
		goto ay
	}
	c = h
	d = 474
	goto a
N:
	br = Fn648(m, ag)
	a = m.M
	if br != 0 {
		i = br
		goto j
	}
	c = h
	d = 474
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
O:
	K = i
	s = 0
	t = h
	u = 474
	goto f
T:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto az
	}
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, bu, cW)
	a = m.M
	if cX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bv = Fn648(m, ah)
	a = m.M
	if bv == 0 {
		goto O
	}
	q = bv
	goto k
U:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx + 1
aB:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = ai
	bA = b + 4
	r = aj
	bB = 3
	goto V
}
func Fn849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b1, b, an, b2, U, b3, v, ao, b4, ap, aq, b5, b6, b7, V, b8 int32
	var w, W, ar, b9, ca, as, cb, X, cc, x, at, au, cd, ce, cf, av int32
	var j, aw, cg, Y, ch, y, ax, ay, ci, cj, ck, az, k, aA, aB, aC int32
	var aD, aE, aF, cl, aG, cm, Z, cn, z, aH, aI, co, cp, cq, aJ, cr int32
	var aa, cs, A, aK, aL, ct, cu, cv, aM, f, aN, cw, ab, cx, B, aO int32
	var aP, cy, cz, cA, aQ, o, cB, cC, ac, ad, aR, aS, aT, aU, C, aV int32
	var p, aW, cD, cE, aX, e, aY, aZ, a0, a1, a2, a3, a4, cF, ae, cG int32
	var D, a5, a6, cH, cI, cJ, a7, g, cK, cL, O, E, a8, a9, ba, bb int32
	var cM, cN, bc, cO, af, cP, bd, F, l, G, be, bf, bg, P, bh, bi int32
	var bj, bk, bl, bm, bn, bo, h, bp, cQ, ag, cR, H, bq, br, cS, cT int32
	var cU, bs, i, bt, cV, ah, cW, I, bu, bv, cX, cY, cZ, bw, q, c0 int32
	var c1, ai, aj, bx, by, bz, bA, J, bB, r, bC, c2, c3, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, Q, ak, al, am, bM, bN, R, S, T, bO int32
	var bP, bQ, K, s, t, u, bR, bS, bT, bU, bV, bW, bX, c, d, bY int32
	var L, N, bZ, b0, n int32
	b1 = m.G0
	b = b1 - 16
	m.G0 = b
	an = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b2, U, b3)
	a = m.M
	if v == 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao < 1073741824 {
		goto R
	}
	b4 = m.G5
	if v == b4 {
		goto d
	}
	h = 0
c:
	bp = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[20])))
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[23])))
	cR = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ag, cR)
	a = m.M
	if H == 0 {
		goto S
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		i = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bq + 1
	i = H
j:
	bt = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[20])))
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[21])))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ah, cW)
	a = m.M
	if I == 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		q = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
	q = I
k:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G27
	if c0 == c1 {
		goto U
	}
	J = i
	bB = b + 8
	r = 0
	bC = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	bD = 0
	bE = Fn742(m, J, bB, bC, bD)
	a = m.M
	if r == bD {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if bE != 0 {
		L = h
		N = bE
		goto W
	}
	c = h
	d = 1038
a:
	bY = m.G1
	Fn750(m, bY+43525, d, bY+3987)
	a = m.M
	L = c
	N = 0
W:
	if L == 0 {
		n = N
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		n = N
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		n = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = N
b:
	m.G0 = b + 16
	return n
n:
	c = 0
	d = 1028
	goto a
o:
	c = 0
	d = 1029
	goto a
p:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	c = bW
	d = bX
	goto a
f:
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if s == 0 {
		c = t
		d = u
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		c = t
		d = u
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		c = t
		d = u
		goto a
	}
	bV = s
	bW = t
	bX = u
	goto p
r:
	bQ = 0
	K = j
	s = bQ
	t = bQ
	u = 1029
	goto f
s:
	c = 0
	d = 1030
	goto a
g:
	c = 0
	d = 1032
	goto a
t:
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		c = S
		d = T
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		c = S
		d = T
		goto a
	}
	bV = R
	bW = S
	bX = T
	goto p
u:
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		goto v
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if ak == 0 {
		c = al
		d = am
		goto a
	}
	R = ak
	S = al
	T = am
	goto t
w:
	bL = 0
	Q = f
	ak = bL
	al = bL
	am = 1033
	goto u
X:
	R = g
	S = e
	T = 1035
	goto t
Y:
	Q = E
	ak = O
	al = e
	am = 1035
	goto u
d:
	as = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20])))
	X = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[22])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cb, X, cc)
	a = m.M
	if x == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		j = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
	j = x
x:
	aw = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[20])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[25])))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cg, Y, ch)
	a = m.M
	if y == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		k = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	k = y
y:
	aA = 0
	aB = m.Env.PySequence_Contains(m, k, j)
	a = m.M
	if aA <= aB {
		goto ab
	}
	K = j
	s = k
	t = aA
	u = 1029
	goto f
z:
	if 1073741823 < W {
		goto A
	}
	ar = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b9 = m.G5
	if w == b9 {
		goto d
	}
	h = 0
	goto c
Q:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ac
	}
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aq, b6)
	a = m.M
	if b7 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	V = Fn752(m, U)
	a = m.M
	if V == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	w = V
	W = b8
	goto z
R:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	w = v
	W = ap
	goto z
A:
	ca = m.G5
	if w == ca {
		goto d
	}
	h = 0
	goto c
Z:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, au, ce)
	a = m.M
	if cf == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn752(m, X)
	a = m.M
	if av == 0 {
		goto o
	}
	j = av
	goto x
aa:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ae
	}
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, ay, cj)
	a = m.M
	if ck == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	az = Fn752(m, Y)
	a = m.M
	if az == 0 {
		goto r
	}
	k = az
	goto y
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cl = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[20])))
	if aB != 0 {
		goto af
	}
	cm = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[26])))
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aG, Z, cn)
	a = m.M
	if z == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		n = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aH + 1
	n = z
	goto b
af:
	cr = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[27])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, cs)
	a = m.M
	if A == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		f = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	f = A
D:
	aN = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[20])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[22])))
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ab, cx)
	a = m.M
	if B == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		o = B
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	o = B
E:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = m.G27
	if cB == cC {
		goto aj
	}
	C = f
	aV = b + 8
	p = 0
	aW = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	aX = 0
	e = Fn742(m, C, aV, aW, aX)
	a = m.M
	if p == aX {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if e == 0 {
		goto g
	}
	a4 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[20])))
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[29])))
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ae, cG)
	a = m.M
	if D == 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		g = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	g = D
H:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = m.G27
	if cK != cL {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a9 + 1
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cM = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	cN = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[30])))
	if bc == 0 {
		goto Y
	}
	F = E
	l = bc
	G = O
	be = b + 4
	bf = 2
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bg + 1
aq:
	P = m.Env.PyObject_Vectorcall(m, G, be, bf, l)
	a = m.M
	if F == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if P != 0 {
		goto ar
	}
	c = e
	d = 1035
	goto a
ag:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aI, cp)
	a = m.M
	if cq == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn752(m, Z)
	a = m.M
	if aJ == 0 {
		goto s
	}
	n = aJ
	goto b
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto at
	}
	ct = m.G13
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aL, cu)
	a = m.M
	if cv == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aM = Fn752(m, aa)
	a = m.M
	if aM == 0 {
		goto g
	}
	f = aM
	goto D
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto au
	}
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aP, cz)
	a = m.M
	if cA == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aQ = Fn752(m, ab)
	a = m.M
	if aQ == 0 {
		goto w
	}
	o = aQ
	goto E
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
av:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto L
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	C = ac
	aV = b + 4
	p = ad
	aW = 3
	goto ak
al:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto M
	}
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, a6, cI)
	a = m.M
	if cJ != 0 {
		goto ax
	}
	c = e
	d = 1035
	goto a
M:
	a7 = Fn752(m, ae)
	a = m.M
	if a7 != 0 {
		g = a7
		goto H
	}
	c = e
	d = 1035
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
am:
	cO = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	cP = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30])))
	if bd == af {
		goto X
	}
	F = af
	l = bd
	G = g
	be = b + 8
	bf = -2147483647
	goto ap
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		h = e
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	if bo != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = e
	goto c
S:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto N
	}
	cS = m.G13
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, br, cT)
	a = m.M
	if cU != 0 {
		goto ay
	}
	c = h
	d = 1038
	goto a
N:
	bs = Fn752(m, ag)
	a = m.M
	if bs != 0 {
		i = bs
		goto j
	}
	c = h
	d = 1038
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
O:
	K = i
	s = 0
	t = h
	u = 1038
	goto f
T:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto az
	}
	cX = m.G13
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bv, cY)
	a = m.M
	if cZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bw = Fn752(m, ah)
	a = m.M
	if bw == 0 {
		goto O
	}
	q = bw
	goto k
U:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx + 1
aA:
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = by + 1
aB:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = ai
	bB = b + 4
	r = aj
	bC = 3
	goto V
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bF, b, bG, P, Q, ad, bH, bI, o, E, bJ, bK, bL, F, ae int32
	var c, bM, af, ag, ah, G, bN, bO, bP, ai, aj, ak, bQ, R, bR, u int32
	var al, am, bS, bT, bU, an, l, ao, H, ap, bV, bW, p, bX, S, q int32
	var bY, aq, T, ar, U, as, bZ, n, f, g, at, I, au, b0, av, aw int32
	var v, b1, b2, ax, ay, az, aA, V, aB, r, aC, b3, w, b4, b5, b6 int32
	var b7, b8, h, aD, aE, b9, ca, W, cb, cc, cd, x, aF, aG, aH, aI int32
	var ce, cf, X, aJ, i, aK, aL, cg, ch, ci, cj, aM, aN, aO, aP, aQ int32
	var ck, cl, aR, aS, aT, aU, aV, aW, aX, aY, aZ, s, a0, J, a1, a2 int32
	var a3, a4, a5, a6, y, z, A, a7, cm, a8, cn, co, cp, cq, cr, K int32
	var a9, ba, bb, bc, cs, Y, ct, B, bd, be, cu, cv, cw, bf, j, cx int32
	var bg, cy, bh, cz, cA, k, L, bi, cB, cC, Z, aa, bj, bk, bl, bm int32
	var C, bn, t, bo, cD, cE, bp, N, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, ab, bz, d, bA, e, O, bB, bC, bD, D int32
	var cF, bE int64
	_, _, _, _ = bL, bP, b1, cf
	ac = 0
	bF = m.G0
	b = bF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bG = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == ac {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 122704
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+122245, b)
	a = m.M
c:
	bD = m.G1
	Fn874(m, bD+591, 42, bD+1234)
	a = m.M
	D = 0
e:
	m.G0 = b + 64
	return D
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		D = e
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		D = e
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		D = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = e
	goto e
I:
	ak = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[32])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[33])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if u == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		l = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	l = u
q:
	ao = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao == -1 {
		goto K
	}
	if 1073741823 < H {
		goto r
	}
	ap = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if bW&16 != 0 {
		goto d
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = bX
L:
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		goto M
	}
	bY = m.G5
	if q != bY {
		goto N
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aq != 0 {
		S = aq
		goto L
	}
	T = 0
	n = T
	f = T
	g = T
O:
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[34])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[35])))
	if au < 1 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if b0 != 16 {
		goto s
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[35]))) = aw
	v = *(*int32)(unsafe.Add(a, uint32(av+905156+aw<<2)+1304))
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(v))) = bE
	b1 = m.Env.PyObject_Init(m, v, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	r = v
P:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
Q:
	b3 = m.G2
	w = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	h = Fn961(m, b4, b3+361, b5, r, b6, b7, b8)
	a = m.M
	if h == 0 {
		x = r
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(ca)
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	if b9 == W {
		goto R
	}
	cb = m.G1
	cc = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.Env.PyErr_SetString(m, cd, cb+54409)
	a = m.M
	y = h
	z = 53
	A = W
f:
	Fn852(m, y)
	a = m.M
	Fn852(m, A)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if a7 != 0 {
		goto S
	}
	a8 = 0
T:
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.G39
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn909(m, a8, cq, co)
	a = m.M
	if cr == 0 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = a9
	if K == a9 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	Fn962(m, p, f, n, g)
	a = m.M
d:
	bc = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[32])))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	ct = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cs, Y, ct)
	a = m.M
	if B == 0 {
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		j = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd + 1
	j = B
u:
	cx = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[42])))
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if bh == 0 {
		goto W
	}
	cz = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, j, bg)
	a = m.M
	k = cz
X:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto Y
	}
	if 1073741823 < L {
		goto v
	}
	bi = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cC = m.G27
	if cB == cC {
		goto Z
	}
	C = k
	bn = b + 60
	t = 0
	bo = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	bp = 0
	N = Fn864(m, C, bn, bo, bp)
	a = m.M
	if t == bp {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if N != 0 {
		goto ab
	}
	d = 58
a:
	bA = m.G1
	Fn874(m, bA+591, d, bA+1234)
	a = m.M
	e = 0
	goto b
ac:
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
j:
	bM = m.G5
	if c != bM {
		goto I
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto b
o:
	if l2 != 1 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	c = F
	goto j
p:
	bH = m.G1
	bI = Fn959(m, l3, l1+l2<<2, b+56, b+52, l2, P, bH+634)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bI < 0 {
		goto ac
	}
	if l2 != 0 {
		c = o
		goto j
	}
	if o != 0 {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 122704
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, E+122245, b+32)
	a = m.M
	goto c
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto p
J:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto x
	}
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, am, bT)
	a = m.M
	if bU != 0 {
		goto af
	}
	d = 51
	goto a
x:
	an = Fn877(m, R)
	a = m.M
	if an != 0 {
		l = an
		goto q
	}
	d = 51
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	Fn962(m, p, f, n, g)
	a = m.M
	d = z
	goto a
R:
	ce = m.G5
	cf = Fn892(m, h, ce, b+56)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(X)
	aJ = 53
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == X {
		y = h
		z = aJ
		A = X
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cg = m.G22
	if i == cg {
		goto z
	}
	ch = m.G21
	if i == ch {
		goto z
	}
	ci = m.G5
	if i != ci {
		goto ag
	}
z:
	cj = m.G22
	aO = base.B2i32(i == cj)
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aO == 0 {
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G40
	if ck != cl {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		s = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	s = c
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	if J == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = s
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		e = s
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		e = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = s
	goto b
g:
	aF = 53
	aG = m.G1
	Fn874(m, aG+31968, aF, aG+1234)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	y = 0
	z = aF
	A = 0
	goto f
K:
	V = 51
	if 1073741823 < H {
		d = V
		goto a
	}
	aB = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = V
	goto a
N:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ak:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
al:
	bZ = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	n = q
	f = U
	g = bZ
	goto O
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+152))
	ax = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if ax != 0 {
		r = ax
		goto P
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		x = ay
		goto g
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	x = aA
	goto g
ag:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aM <= aN {
		aO = aN
		goto ah
	}
	y = aM
	z = aJ
	A = i
	goto f
ai:
	if f == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if g == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
aj:
	aS = m.Env.PyFrozenSet_New(m, c)
	a = m.M
	if aS != 0 {
		s = aS
		goto B
	}
	aT = 0
	y = aT
	z = 54
	A = aT
	goto f
S:
	cm = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = cm
	goto T
V:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto D
	}
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, be, cv)
	a = m.M
	if cw != 0 {
		goto am
	}
	d = 58
	goto a
D:
	bf = Fn877(m, Y)
	a = m.M
	if bf != 0 {
		j = bf
		goto u
	}
	d = 58
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
W:
	cA = m.Env.PyObject_GetAttr(m, j, bg)
	a = m.M
	k = cA
	goto X
Y:
	ab = 58
	if 1073741823 < L {
		d = ab
		goto a
	}
	bz = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = ab
	goto a
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
an:
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	C = Z
	bn = b + 56
	t = aa
	bo = 2
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		e = bw
		goto b
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	e = by
	goto b
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bF, b, bG, P, Q, ad, bH, bI, o, E, bJ, bK, bL, F, ae int32
	var c, bM, af, ag, ah, G, bN, bO, bP, ai, aj, ak, bQ, R, bR, u int32
	var al, am, bS, bT, bU, an, l, ao, H, ap, p, bV, S, q, bW, aq int32
	var T, ar, U, as, bX, n, f, g, at, I, au, bY, av, aw, v, bZ int32
	var b0, ax, ay, az, aA, V, aB, r, aC, b1, w, b2, b3, b4, b5, b6 int32
	var h, aD, aE, b7, b8, W, b9, ca, cb, x, aF, aG, aH, aI, cc, cd int32
	var X, aJ, i, aK, aL, ce, cf, cg, ch, aM, aN, aO, aP, aQ, ci, cj int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, s, a0, J, a1, a2, a3, a4 int32
	var a5, a6, y, z, A, a7, ck, a8, cl, cm, cn, co, cp, K, a9, ba int32
	var bb, bc, cq, Y, cr, B, bd, be, cs, ct, cu, bf, j, cv, bg, cw int32
	var bh, cx, cy, k, L, bi, cz, cA, Z, aa, bj, bk, bl, bm, bn, C int32
	var t, bo, cB, cC, bp, N, bq, br, bs, bt, bu, bv, bw, bx, by, ab int32
	var bz, d, bA, e, O, bB, bC, bD, D int32
	var cD, bE int64
	_, _, _, _ = bL, bP, bZ, cd
	ac = 0
	bF = m.G0
	b = bF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bG = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == ac {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 122704
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+122245, b)
	a = m.M
c:
	bD = m.G1
	Fn874(m, bD+664, 62, bD+1234)
	a = m.M
	D = 0
e:
	m.G0 = b + 64
	return D
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		D = e
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		D = e
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		D = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = e
	goto e
I:
	ak = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[32])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[33])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if u == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		l = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	l = u
q:
	ao = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao == -1 {
		goto K
	}
	if 1073741823 < H {
		goto r
	}
	ap = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto d
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = bV
L:
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		goto M
	}
	bW = m.G5
	if q != bW {
		goto N
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aq != 0 {
		S = aq
		goto L
	}
	T = 0
	n = T
	f = T
	g = T
O:
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[45])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[46])))
	if au < 1 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bY != 16 {
		goto s
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46]))) = aw
	v = *(*int32)(unsafe.Add(a, uint32(av+905156+aw<<2)+1340))
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(v))) = bE
	bZ = m.Env.PyObject_Init(m, v, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	r = v
P:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
Q:
	b1 = m.G2
	w = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	h = Fn961(m, b2, b1+362, b3, r, b4, b5, b6)
	a = m.M
	if h == 0 {
		x = r
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(b8)
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	if b7 == W {
		goto R
	}
	b9 = m.G1
	ca = m.G17
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+54409)
	a = m.M
	y = h
	z = 73
	A = W
f:
	Fn852(m, y)
	a = m.M
	Fn852(m, A)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if a7 != 0 {
		goto S
	}
	a8 = 0
T:
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.G39
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = Fn909(m, a8, co, cm)
	a = m.M
	if cp == 0 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = a9
	if K == a9 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	Fn962(m, p, f, n, g)
	a = m.M
d:
	bc = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[32])))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if B == 0 {
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		j = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd + 1
	j = B
u:
	cv = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[42])))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bh == 0 {
		goto W
	}
	cx = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, j, bg)
	a = m.M
	k = cx
X:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto Y
	}
	if 1073741823 < L {
		goto v
	}
	bi = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = m.G27
	if cz == cA {
		goto Z
	}
	bn = b + 60
	C = k
	t = 0
	bo = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC
	bp = 0
	N = Fn864(m, C, bn, bo, bp)
	a = m.M
	if t == bp {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if N != 0 {
		goto ab
	}
	d = 78
a:
	bA = m.G1
	Fn874(m, bA+664, d, bA+1234)
	a = m.M
	e = 0
	goto b
ac:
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
j:
	bM = m.G5
	if c != bM {
		goto I
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto b
o:
	if l2 != 1 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	c = F
	goto j
p:
	bH = m.G1
	bI = Fn959(m, l3, l1+l2<<2, b+56, b+52, l2, P, bH+707)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bI < 0 {
		goto ac
	}
	if l2 != 0 {
		c = o
		goto j
	}
	if o != 0 {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 122704
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, E+122245, b+32)
	a = m.M
	goto c
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto p
J:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto x
	}
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, am, bT)
	a = m.M
	if bU != 0 {
		goto af
	}
	d = 71
	goto a
x:
	an = Fn877(m, R)
	a = m.M
	if an != 0 {
		l = an
		goto q
	}
	d = 71
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	Fn962(m, p, f, n, g)
	a = m.M
	d = z
	goto a
R:
	cc = m.G5
	cd = Fn892(m, h, cc, b+56)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(X)
	aJ = 73
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == X {
		y = h
		z = aJ
		A = X
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	ce = m.G22
	if i == ce {
		goto z
	}
	cf = m.G21
	if i == cf {
		goto z
	}
	cg = m.G5
	if i != cg {
		goto ag
	}
z:
	ch = m.G22
	aO = base.B2i32(i == ch)
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aO == 0 {
		goto ai
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G29
	if ci != cj {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		s = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	s = c
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	if J == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = s
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		e = s
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		e = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = s
	goto b
g:
	aF = 73
	aG = m.G1
	Fn874(m, aG+32049, aF, aG+1234)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	y = 0
	z = aF
	A = 0
	goto f
K:
	V = 71
	if 1073741823 < H {
		d = V
		goto a
	}
	aB = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = V
	goto a
N:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ak:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
al:
	bX = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	n = q
	f = U
	g = bX
	goto O
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+152))
	ax = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if ax != 0 {
		r = ax
		goto P
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		x = ay
		goto g
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	x = aA
	goto g
ag:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aM <= aN {
		aO = aN
		goto ah
	}
	y = aM
	z = aJ
	A = i
	goto f
ai:
	if f == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if g == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
aj:
	aS = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if aS != 0 {
		s = aS
		goto B
	}
	aT = 0
	y = aT
	z = 74
	A = aT
	goto f
S:
	ck = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = ck
	goto T
V:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto D
	}
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, be, ct)
	a = m.M
	if cu != 0 {
		goto am
	}
	d = 78
	goto a
D:
	bf = Fn877(m, Y)
	a = m.M
	if bf != 0 {
		j = bf
		goto u
	}
	d = 78
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
W:
	cy = m.Env.PyObject_GetAttr(m, j, bg)
	a = m.M
	k = cy
	goto X
Y:
	ab = 78
	if 1073741823 < L {
		d = ab
		goto a
	}
	bz = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = ab
	goto a
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
an:
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bn = b + 56
	C = Z
	t = aa
	bo = 2
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		e = bw
		goto b
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	e = by
	goto b
}
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, d, bz, Y, g, l, q, Z, r, aa, s, ab, t, ac, u int32
	var ad, v, ae, w, af, x, ag, y, ah, bA, bB, z, ai, A, B, C int32
	var aj, ak, D, E, al, bC, am, an, bD, bE, F, ao, G, ap, bF, aq int32
	var bG, bH, bI, bJ, ar, bK, bL, bM, H, as, bN, bO, at, bP, bQ, bR int32
	var bS, au, bT, bU, bV, bW, av, bX, bY, bZ, b0, aw, b1, b2, b3, b4 int32
	var ax, b5, b6, b7, b8, ay, b9, ca, az, I, aA, J, cb, aB, aC, K int32
	var e, f, cc, cd, ce, cf, aD, c, L, aE, aF, N, aG, aH, aI, O int32
	var aJ, aK, aL, aM, P, aN, aO, aP, aQ, aR, Q, aS, aT, aU, aV, aW int32
	var aX, R, aY, aZ, a0, a1, a2, a3, a4, S, a5, a6, a7, a8, a9, ba int32
	var bb, bc, T, bd, U, be, cg, bf, ch, ci, V, bg, cj, bh, ck, cl int32
	var cm, bi, cn, co, cp, bj, cq, cr, cs, bk, ct, cu, cv, bl, cw, cx int32
	var cy, bm, cz, cA, h, cB, bn, bo, cC, cD, cE, cF, bp, cG, W, n int32
	var bq, br, cH, bs, i, o, cI, cJ, cK, j, X, p, bt, bu, bv, bw int32
	var bx int32
	var k, cL, cM, cN, cO, cP int64
	_, _, _ = cB, cE, cK
	by = m.G0
	b = by - 160
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	d = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	cL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto f
	}
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < g {
		j = g
		goto b
	}
	if l == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 49575
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	bn = h + 6388
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 2 {
		goto B
	}
	bo = 9
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, h+122245, b)
	a = m.M
	j = 0
b:
	X = j
D:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+X)))
	if p == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	bv = X + 4
	if bv != 40 {
		X = bv
		goto D
	}
	bw = m.G1
	Fn1351(m, bw+49548, 278, bw+4081)
	a = m.M
	bx = 0
E:
	m.G0 = b + 160
	return bx
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 49575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, o+122245, b+32)
	a = m.M
	j = g
	goto b
F:
	i = e + 2
	goto a
G:
	i = e + 3
	goto a
c:
	cF = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < bp {
		goto H
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = bp + 1
H:
	W = 0
I:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+W)))
	if n == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	cH = m.G5
	bs = W + 4
	if bs != 40 {
		W = bs
		goto I
	}
	bx = cH
	goto E
f:
	c = 1
	switch l2 + -2 {
	case 0:
		a6 = c
		a7 = c
		a8 = c
		a9 = c
		ba = c
		bb = c
		bc = c
		goto p
	case 1:
		aZ = c
		a0 = c
		a1 = c
		a2 = c
		a3 = c
		a4 = c
		goto q
	case 2:
		aT = c
		aU = c
		aV = c
		aW = c
		aX = c
		goto r
	case 3:
		aO = c
		aP = c
		aQ = c
		aR = c
		goto s
	case 4:
		aK = c
		aL = c
		aM = c
		goto t
	case 5:
		aH = c
		aI = c
		goto u
	case 6:
		aF = c
		goto v
	case 7:
		goto J
	default:
		goto y
	}
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+87)))
	if bB&4 == 0 {
		goto K
	}
	z = l2 << 2
	ai = l1 + z
	A = b + 64 + z
	B = 0
L:
	C = B << 2
	aj = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	if ak == 0 {
		goto M
	}
	D = A + 4
	E = b + 112 + z
	al = ak
N:
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if bC == aj {
		goto O
	}
	am = 4
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if an != 0 {
		D = D + am
		E = E + am
		al = an
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bD = m.G1
	bE = Fn1454(m, aj, b+64, A, b+156, bD+49575)
	a = m.M
	switch bE + 1 {
	case 0:
		j = g
		goto b
	default:
	case 2:
		goto P
	}
w:
	aq = B + 1
	if aq != l {
		B = aq
		goto L
	}
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bI != 0 {
		goto R
	}
	bJ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ar {
		goto S
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ar + 1
S:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
R:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bM != 0 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
T:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bN != 0 {
		goto V
	}
	bO = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < at {
		goto W
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = at + 1
W:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
V:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bR != 0 {
		goto X
	}
	bS = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < au {
		goto Y
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = au + 1
Y:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
X:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bV != 0 {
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
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ != 0 {
		goto ab
	}
	b0 = m.G22
	aw = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aw {
		goto ac
	}
	b1 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b1))) = aw + 1
ac:
	b2 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b3 != 0 {
		goto ad
	}
	b4 = m.G22
	ax = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ax {
		goto ae
	}
	b5 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b5))) = ax + 1
ae:
	b6 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b7 != 0 {
		goto af
	}
	b8 = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ay {
		goto ag
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ay + 1
ag:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
af:
	if 1 < l2 {
		goto c
	}
	az = (2 - l2) & 3
	if az == 0 {
		K = l2
		goto ah
	}
	I = l2
	aA = az
	J = b + 112 + l2<<2
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if cb == 0 {
		i = I
		goto a
	}
	aB = I + 1
	aC = aA + -1
	if aC != 0 {
		I = aB
		aA = aC
		J = J + 4
		goto ai
	}
	K = aB
ah:
	if uint32(l2+1) < 3 {
		goto c
	}
	e = K
	f = b + 112 + K<<2
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc == 0 {
		i = e
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cd != 0 {
		goto ak
	}
	i = e + 1
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	goto g
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	goto h
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	goto i
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	goto j
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	goto k
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	goto l
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	goto n
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	goto o
K:
	bG = m.G1
	bH = Fn1456(m, l3, b+64, b+112, l2, l, bG+49575, 1)
	a = m.M
	if bH < 0 {
		j = g
		goto b
	}
	goto Q
P:
	G = *(*int32)(unsafe.Add(a, uint32(ai+C)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
au:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+bF<<2))) = G
	goto w
O:
	F = *(*int32)(unsafe.Add(a, uint32(ai+C)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
av:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto w
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ce == 0 {
		goto F
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cf == 0 {
		goto G
	}
	aD = e + 4
	if aD != 2 {
		e = aD
		f = f + 16
		goto aj
	}
	goto c
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bd + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	if a9 == 0 {
		goto ay
	}
	cg = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < bf {
		goto az
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = bf + 1
az:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
ay:
	if bb == 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
aA:
	if ba == 0 {
		goto aC
	}
	cj = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < bh {
		goto aD
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = bh + 1
aD:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aC:
	if a6 == 0 {
		goto aE
	}
	cm = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < bi {
		goto aF
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = bi + 1
aF:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
aE:
	if a7 == 0 {
		goto aG
	}
	cp = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < bj {
		goto aH
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = bj + 1
aH:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cr
aG:
	if a8 == 0 {
		goto aI
	}
	cs = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < bk {
		goto aJ
	}
	ct = m.G22
	*(*int32)(unsafe.Add(a, uint32(ct))) = bk + 1
aJ:
	cu = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
aI:
	if bc == 0 {
		goto aK
	}
	cv = m.G22
	bl = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < bl {
		goto aL
	}
	cw = m.G22
	*(*int32)(unsafe.Add(a, uint32(cw))) = bl + 1
aL:
	cx = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cx
aK:
	cy = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < bm {
		goto aM
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = bm + 1
aM:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	goto c
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a5 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	a6 = aZ
	a7 = a2
	a8 = a0
	a9 = 0
	ba = a1
	bb = a3
	bc = a4
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	aZ = aW
	a0 = aT
	a1 = aX
	a2 = aV
	a3 = 0
	a4 = aU
	goto q
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	aT = aP
	aU = aO
	aV = aQ
	aW = aR
	aX = 0
	goto r
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	aO = aK
	aP = aL
	aQ = aM
	aR = 0
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	aK = aH
	aL = aI
	aM = 0
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	aH = aF
	aI = 0
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	aF = 0
	goto v
z:
	bn = h + 6849
	goto A
B:
	bo = 2
	goto C
}
func Fn2673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b6, b, b7, as, at, aO, au, b8, b9, o, X, ca, cb, cc, Y int32
	var aP, d, cd, aQ, ce, aR, cf, Z, cg, ch, ci, aS, aT, cj, f, ck int32
	var cl, cm, cn, aU, aV, aW, aX, aY, co, aZ, cp, a0, cq, cr, k, cs int32
	var a1, ct, a2, cu, cv, aa, w, x, l, cw, a3, cx, a4, cy, cz, p int32
	var av, a5, a6, a7, a8, ab, ac, a9, cA, cB, v, cC, cD, c, y, z int32
	var ba, bb, bc, cE, bd, cF, be, cG, cH, g, A, B, cI, bf, cJ, bg int32
	var cK, cL, h, cM, bh, cN, bi, cO, cP, e, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, ad, bj, bk, aw, cY, ae, bl, bm, bn, bo, i, cZ, c0, C int32
	var D, bp, bq, ax, ay, br, bs, af, n, q, ag, ah, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, c1, bE, c2, bF, c3, c4, ai, aj, ak int32
	var az, aA, aB, aC, aD, bG, al, am, an, ao, bH, bI, bJ, bK, bL, bM int32
	var E, F, G, H, I, J, K, aE, ap, aF, aG, aH, aI, aJ, aK, bN int32
	var bO, L, N, O, P, Q, R, S, bP, bQ, T, r, s, aq, t, u int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, aL, U, V, b0, b1, aM, b2 int32
	var j, ar, b3, b4, b5, W int32
	var c5 int64
	_, _ = cc, ci
	aN = 0
	b6 = m.G0
	b = b6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	b7 = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c5
	if l3 == aN {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto a
	}
	if as == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 104061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 122704
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Z+122245, b)
	a = m.M
a:
	b5 = m.G1
	Fn2452(m, b5+103851, 337, b5+2445)
	a = m.M
	W = 0
e:
	m.G0 = b + 80
	return W
u:
	if f != 0 {
		goto M
	}
	aM = 338
v:
	b2 = m.G1
	Fn2452(m, b2+103851, aM, b2+2445)
	a = m.M
	j = 0
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		W = j
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b3 {
		W = j
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b4
	if b4 != 0 {
		W = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	W = j
	goto e
N:
	cj = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	f = cj
	goto u
O:
	if o == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
h:
	cd = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[57])))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aR == 0 {
		goto N
	}
	cf = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	f = cf
	goto u
s:
	if l2 != 1 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	d = Y
	goto h
t:
	au = 0
	b8 = m.G1
	b9 = Fn2566(m, l3, l1+l2<<2, b+64, au, b+60, l2, as, b8+104061, au)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b9 < au {
		goto O
	}
	if l2 != 0 {
		d = o
		goto h
	}
	if o != 0 {
		d = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 104061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 122704
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, X+122245, b+32)
	a = m.M
	goto a
K:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aO {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aO + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto t
M:
	ck = m.G22
	if f == ck {
		goto w
	}
	cl = m.G21
	if f == cl {
		goto w
	}
	cm = m.G5
	if f != cm {
		goto R
	}
w:
	cn = m.G22
	aW = base.B2i32(f == cn)
S:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if aW != 0 {
		goto T
	}
	co = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[60])))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if a0 == 0 {
		goto U
	}
	cq = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	k = cq
V:
	if k != 0 {
		goto W
	}
	aM = 339
	goto v
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		j = U
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b1
	if b1 != 0 {
		j = U
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	j = U
	goto b
f:
	if r == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	bZ = m.G1
	Fn2452(m, bZ+103851, aq, bZ+2445)
	a = m.M
	aL = 0
	if T == aL {
		j = aL
		goto b
	}
	U = aL
	V = T
	goto i
n:
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		T = N
		r = O
		s = P
		aq = Q
		t = R
		u = S
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		T = N
		r = O
		s = P
		aq = Q
		t = R
		u = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	T = N
	r = O
	s = P
	aq = Q
	t = R
	u = S
	goto f
y:
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bN {
		goto z
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	if aE == 0 {
		T = aF
		r = aG
		s = aH
		aq = aI
		t = aJ
		u = aK
		goto f
	}
	L = aE
	N = aF
	O = aG
	P = aH
	Q = aI
	R = aJ
	S = aK
	goto n
c:
	aE = E
	ap = F
	aF = G
	aG = H
	aH = I
	aI = J
	aJ = 0
	aK = K
	goto y
A:
	bM = 0
	E = bH
	F = bI
	G = bJ
	H = bM
	I = bK
	J = bL
	K = bM
	goto c
g:
	bH = al
	bI = am
	bJ = an
	bK = 0
	bL = ao
	goto A
R:
	aU = 0
	aV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aU <= aV {
		aW = aV
		goto S
	}
	al = 0
	am = f
	an = aU
	ao = 338
	goto g
o:
	bG = 0
	E = az
	F = aA
	G = aB
	H = aC
	I = bG
	J = aD
	K = bG
	goto c
T:
	a9 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[59])))
	v = Fn2442(m, cB, b+64)
	a = m.M
	if v != 0 {
		goto X
	}
	aM = 341
	goto v
U:
	cr = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	k = cr
	goto V
W:
	cs = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[61])))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a2 == 0 {
		goto Y
	}
	cu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	aa = cu
Z:
	w = 339
	x = 0
	if aa != 0 {
		goto aa
	}
	al = 0
	am = k
	an = x
	ao = w
	goto g
Y:
	cv = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	aa = cv
	goto Z
aa:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		al = aa
		am = k
		an = x
		ao = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	cw = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[62])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a4 == 0 {
		goto ab
	}
	cy = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, d, a3)
	a = m.M
	p = cy
ac:
	if p != 0 {
		goto ad
	}
	az = 0
	aA = k
	aB = x
	aC = l
	aD = w
	goto o
ab:
	cz = m.Env.PyObject_GetAttr(m, d, a3)
	a = m.M
	p = cz
	goto ac
ad:
	av = m.Env.PyNumber_Add(m, l, p)
	a = m.M
	if av == 0 {
		az = p
		aA = k
		aB = x
		aC = l
		aD = w
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	ab = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ab == 0 {
		ac = 0
		aE = ac
		ap = k
		aF = x
		aG = ac
		aH = ac
		aI = w
		aJ = av
		aK = ac
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = k
	j = ab
	goto b
X:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[58])))
	c = Fn2443(m, v, cD)
	a = m.M
	if c == 0 {
		y = 0
		L = v
		N = y
		O = y
		P = y
		Q = 341
		R = y
		S = y
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	if z == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	cE = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[60])))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if be == 0 {
		goto af
	}
	cG = m.T0[be].(func(*base.Module, int32, int32) int32)(m, d, bd)
	a = m.M
	g = cG
ag:
	A = 342
	B = 0
	if g != 0 {
		goto ah
	}
	al = B
	am = c
	an = c
	ao = A
	goto g
af:
	cH = m.Env.PyObject_GetAttr(m, d, bd)
	a = m.M
	g = cH
	goto ag
ah:
	cI = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[61])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bg == 0 {
		goto ai
	}
	cK = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	h = cK
aj:
	if h != 0 {
		goto ak
	}
	az = B
	aA = c
	aB = c
	aC = g
	aD = A
	goto o
ai:
	cL = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	h = cL
	goto aj
ak:
	cM = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[57])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bi == 0 {
		goto al
	}
	cO = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	e = cO
am:
	if e != 0 {
		goto an
	}
	E = B
	F = c
	G = c
	H = g
	I = 0
	J = A
	K = h
	goto c
al:
	cP = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	e = cP
	goto am
an:
	cQ = m.G5
	if e == cQ {
		cR = m.G1
		cS = m.G10
		cT = *(*int32)(unsafe.Add(a, uint32(cS)))
		m.Env.PyErr_SetString(m, cT, cR+61584)
		a = m.M
		cU = m.G5
		E = B
		F = c
		G = c
		H = g
		I = cU
		J = A
		K = h
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G9
	if cV != cW {
		goto ao
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX != 1 {
		goto ap
	}
	i = e
d:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = m.G27
	if cZ == c0 {
		goto aq
	}
	af = b + 68
	n = 0
	q = c
	ag = -2147483646
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ah = m.Env.PyObject_VectorcallDict(m, q, af, ag, i)
	a = m.M
	if n == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if ah != 0 {
		goto ar
	}
	bD = m.G1
	Fn2452(m, bD+103851, 342, bD+2445)
	a = m.M
	U = 0
	V = c
	goto i
I:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = bo
	goto d
as:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		i = ae
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		i = ae
		goto d
	}
	bo = ae
	goto I
J:
	E = bl
	F = c
	G = c
	H = g
	I = e
	J = A
	K = h
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	cY = m.G9
	ae = Fn2479(m, cY, b+68, -2147483647, aw)
	a = m.M
	if ae != 0 {
		goto as
	}
	bl = aw
	goto J
ap:
	ad = m.Env.PyDict_Copy(m, e)
	a = m.M
	if ad == 0 {
		bl = B
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		i = ad
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk == 0 {
		bo = ad
		goto I
	}
	i = ad
	goto d
aq:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bp + 1
at:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq + 1
au:
	ax = 3
	ay = b + 64
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		af = ay
		n = D
		q = C
		ag = ax
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		af = ay
		n = D
		q = C
		ag = ax
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = ay
	n = D
	q = C
	ag = ax
	goto q
ar:
	c1 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[62])))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bF == 0 {
		goto av
	}
	c3 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, d, bE)
	a = m.M
	ai = c3
aw:
	if ai != 0 {
		goto ax
	}
	aj = 0
	L = ah
	N = c
	O = aj
	P = aj
	Q = 342
	R = aj
	S = aj
	goto n
av:
	c4 = m.Env.PyObject_GetAttr(m, d, bE)
	a = m.M
	ai = c4
	goto aw
ax:
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak == 0 {
		bH = ah
		bI = ai
		bJ = c
		bK = 0
		bL = 342
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = ah
	U = ak
	V = c
	goto i
}
func Fn3535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, f, g, l, d, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	g = 16
	l = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn3568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, ae, bH, z, af, R, ag, S, ah, bI, bJ, T, ai, U, aj int32
	var A, bK, bL, bM, bN, bO, ak, V, W, al, bP, am, an, X, l, n int32
	var bQ, bR, bS, bT, ao, bU, ap, f, c, bV, aq, bW, bX, d, ar, bY int32
	var bZ, b0, b1, as, at, au, av, B, aw, b2, Y, b3, p, ax, ay, b4 int32
	var b5, b6, az, o, b7, b8, C, aA, aB, aC, aD, aE, aF, aG, b9, Z int32
	var ca, q, aH, aI, cb, cc, cd, aJ, g, aK, ce, aa, cf, r, aL, aM int32
	var cg, ch, ci, aN, h, s, aO, aP, aQ, aR, cj, ck, D, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, cl, cm, E, a0, a1, a2, a3, a4, a5, a6, cn int32
	var co, t, a7, a8, cp, cq, F, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, G, H, I, u, bp, bq, J, K, L int32
	var br, bs, i, j, bt, bu, ab, ac, e, bv, ad, bw, v, w, bx, by int32
	var k, N, bz, bA, x, O, cr, cs, ct, P, bB, bC, Q, bD, bE, bF int32
	var y int32
	var cu int64
	_, _ = bM, ct
	bG = m.G0
	b = bG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	cu = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto m
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto n
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 12039
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27185
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, A+122245, b)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	bF = m.G1
	Fn3370(m, bF+12023, 1067, bF+3301)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 12039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27185
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+122245, b+32)
	a = m.M
	goto d
Q:
	x = l + 2
	goto b
R:
	x = l + 3
	goto b
g:
	bU = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[65])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aq == 0 {
		goto S
	}
	bW = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bW
T:
	ar = 1068
	if d == 0 {
		e = ar
		goto a
	}
	bY = m.G22
	if d == bY {
		goto o
	}
	bZ = m.G21
	if d == bZ {
		goto o
	}
	b0 = m.G5
	if d != b0 {
		goto U
	}
o:
	b1 = m.G22
	at = base.B2i32(d == b1)
V:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		goto W
	}
	if 1073741823 < B {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
X:
	aw = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[66])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[67])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if p == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		o = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
	o = p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if C != 0 {
		goto Z
	}
	e = 1069
a:
	bv = m.G1
	Fn3370(m, bv+12023, e, bv+3301)
	a = m.M
	ad = 0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == ad {
		k = ad
		goto j
	}
	v = ad
	w = bw
t:
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		k = v
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		k = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = v
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		y = k
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		y = k
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		y = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = k
	goto f
u:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto aa
	}
	V = l2
	W = b + 56 + l2<<2
	al = ak
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if bP == 0 {
		x = V
		goto b
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto ab
	}
	X = am
aa:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 56 + X<<2
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bQ == 0 {
		x = l
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bR != 0 {
		goto ad
	}
	x = l + 1
	goto b
N:
	bN = m.G1
	bO = Fn3462(m, l3, af, b+64, b+56, l2, z, bN+12039)
	a = m.M
	if bO < 0 {
		goto d
	}
	goto u
m:
	if l2 != 2 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto g
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bI = m.G1
	bJ = Fn3462(m, l3, af, b+64, b+56, l2, z, bI+12039)
	a = m.M
	if bJ < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
O:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bS == 0 {
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bT == 0 {
		goto R
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto ac
	}
	goto g
S:
	bX = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bX
	goto T
k:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = ac
	goto a
h:
	if i == 0 {
		e = j
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		e = j
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		e = j
		goto a
	}
	ab = i
	ac = j
	goto k
v:
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		i = J
		j = K
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		i = J
		j = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = J
	j = K
	goto h
l:
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if I == 0 {
		i = G
		j = H
		goto h
	}
	J = G
	K = H
	L = I
	goto v
x:
	bo = 0
	G = bo
	H = 1069
	I = bo
	u = c
	goto l
y:
	J = 0
	K = 1071
	L = c
	goto v
z:
	G = 0
	H = 1071
	I = c
	u = g
	goto l
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl <= 1073741823 {
		goto aj
	}
	e = 1074
	goto a
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		e = ar
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	bk = 1068
	if bj == 0 {
		ab = d
		ac = bk
		goto k
	}
	e = bk
	goto a
U:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		goto ak
	}
	at = as
	goto V
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if E != 0 {
		goto am
	}
	e = 1073
	goto a
B:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto c
W:
	if 1073741823 < B {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
an:
	aG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[66])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[70])))
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b9, Z, ca)
	a = m.M
	if q == 0 {
		goto ao
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		g = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + 1
	g = q
C:
	aK = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[66])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aa, cf)
	a = m.M
	if r == 0 {
		goto ap
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		h = r
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	h = r
D:
	s = Fn3481(m, g, h, 0)
	a = m.M
	if s != 0 {
		goto aq
	}
	G = h
	H = 1071
	I = c
	u = g
	goto l
Y:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ar
	}
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ay, b5)
	a = m.M
	if b6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	az = Fn3383(m, Y)
	a = m.M
	if az == 0 {
		goto x
	}
	o = az
	goto q
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF == 0 {
		aY = C
		goto B
	}
	goto c
ao:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	cb = m.G13
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aI, cc)
	a = m.M
	if cd == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn3383(m, Z)
	a = m.M
	if aJ == 0 {
		goto y
	}
	g = aJ
	goto C
ap:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto at
	}
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aM, ch)
	a = m.M
	if ci == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aN = Fn3383(m, aa)
	a = m.M
	if aN == 0 {
		goto z
	}
	h = aN
	goto D
aq:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if D == 0 {
		e = 1071
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto c
	}
	aY = D
	goto B
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a5 + 1
av:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	t = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483647), a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if t == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483645), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if F == 0 {
		e = 1074
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		v = bf
		w = c
		goto t
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	v = bh
	w = c
	goto t
aj:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1074
	if bm != 0 {
		e = bn
		goto a
	}
	ab = c
	ac = bn
	goto k
}
func Fn3579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, o, bI, K, L, ab, N, ac, bJ, bK, ad, bL, ae, bM, af int32
	var O, ag, bN, p, ah, P, ai, bO, q, aj, Q, ak, bP, al, bQ, am int32
	var R, bR, S, bS, bT, an, ao, ap, T, aq, U, ar, bU, as, bV, bW int32
	var bX, r, at, bY, s, au, bZ, av, b0, b1, b2, b3, b4, V, W, X int32
	var Y, Z, aw, ax, ay, t, c, e, f, u, v, b5, az, b6, aA, b7 int32
	var w, b8, b9, ca, cb, aB, aC, aD, cc, aE, cd, aF, ce, cf, g, cg int32
	var aG, ch, aH, ci, cj, aI, aJ, aK, ck, aL, cl, aM, cm, cn, h, co int32
	var aN, cp, aO, cq, cr, aP, aQ, aR, i, cs, aS, ct, aT, cu, cv, aU int32
	var aV, aW, cw, aX, cx, aY, cy, cz, aZ, cA, a0, cB, a1, cC, cD, a2 int32
	var a3, a4, a5, cE, a6, cF, cG, a7, cH, a8, cI, a9, cJ, cK, ba, bb int32
	var bc, bd, j, k, be, bf, d, bg, l, x, bh, bi, y, bj, bk, z int32
	var bl, bm, A, bn, bo, B, bp, bq, C, br, bs, bt, D, cL, cM, cN int32
	var E, bu, bv, F, bw, bx, G, by, bz, H, bA, bB, I, bC, bD, J int32
	var bE, bF, bG, n int32
	var aa, cO, cP, cQ int64
	_, _ = ca, cN
	bH = m.G0
	b = bH - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	o = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	cO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cQ
	if l3 == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27185
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, w+122245, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bG = m.G1
	Fn3370(m, bG+89448, 1272, bG+3301)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27185
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, D+122245, b+32)
	a = m.M
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		n = l
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		n = l
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = l
	goto c
a:
	bg = m.G1
	Fn3370(m, bg+89448, d, bg+3301)
	a = m.M
	l = 0
	goto j
v:
	if 0 <= aB {
		goto E
	}
	j = 1311
	k = f
p:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = j
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		d = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = j
	goto a
F:
	cb = m.Env.PyObject_SetAttr(m, c, az, f)
	a = m.M
	aB = cb
	goto v
q:
	b5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[80])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aA == 0 {
		goto F
	}
	b7 = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, f)
	a = m.M
	aB = b7
	goto v
w:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		t = V
		c = W
		e = X
		f = aw
		u = Y
		v = Z
		goto q
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	t = V
	c = W
	e = X
	f = ay
	u = Y
	v = Z
	goto q
r:
	if l2 != 2 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bU = m.G22
	as = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < as {
		goto I
	}
	bV = m.G22
	*(*int32)(unsafe.Add(a, uint32(bV))) = as + 1
I:
	bW = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[78])))
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	bY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[79])))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	bZ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < av {
		goto L
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = av + 1
L:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = m.G22
	V = r
	W = b2
	X = b3
	Y = s
	Z = b4
	goto w
s:
	bJ = m.G1
	bK = Fn3462(m, l3, l1+l2<<2, b+64, b+96, l2, K, bJ+92332)
	a = m.M
	if bK < 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad != 0 {
		O = ad
		goto M
	}
	bL = m.G22
	ae = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ae {
		goto N
	}
	bM = m.G22
	*(*int32)(unsafe.Add(a, uint32(bM))) = ae + 1
N:
	af = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	O = af
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag != 0 {
		P = ag
		goto O
	}
	bN = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[78])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	P = p
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 0 {
		Q = ai
		goto Q
	}
	bO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[79])))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	Q = q
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak != 0 {
		R = ak
		goto S
	}
	bP = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < al {
		goto T
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al + 1
T:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	R = am
S:
	if 1 < uint32(l2) {
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bR == 0 {
		bt = l2
		goto u
	}
	S = l2 + 1
	if S == 2 {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bS == 0 {
		bt = S
		goto u
	}
x:
	bT = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == bT {
		V = P
		W = ao
		X = an
		Y = Q
		Z = O
		goto w
	}
	ap = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if ap != 0 {
		t = P
		c = ao
		e = an
		f = ap
		u = Q
		v = O
		goto q
	}
	d = 1311
	goto a
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto s
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto t
E:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[81])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto W
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	g = ce
X:
	if g != 0 {
		goto Y
	}
	d = 1312
	goto a
W:
	cf = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	g = cf
	goto X
Y:
	cg = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[82])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if aH == 0 {
		goto Z
	}
	ci = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, g)
	a = m.M
	aI = ci
aa:
	if 0 <= aI {
		goto ab
	}
	j = 1312
	k = g
	goto p
Z:
	cj = m.Env.PyObject_SetAttr(m, c, aG, g)
	a = m.M
	aI = cj
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	ck = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[83])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aM == 0 {
		goto ac
	}
	cm = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, e, aL)
	a = m.M
	h = cm
ad:
	if h != 0 {
		goto ae
	}
	d = 1313
	goto a
ac:
	cn = m.Env.PyObject_GetAttr(m, e, aL)
	a = m.M
	h = cn
	goto ad
ae:
	co = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[84])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if aO == 0 {
		goto af
	}
	cq = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, h)
	a = m.M
	aP = cq
ag:
	if 0 <= aP {
		goto ah
	}
	j = 1313
	k = h
	goto p
af:
	cr = m.Env.PyObject_SetAttr(m, c, aN, h)
	a = m.M
	aP = cr
	goto ag
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		d = 1314
		goto a
	}
	cs = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[85])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if aT == 0 {
		goto ai
	}
	cu = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, i)
	a = m.M
	aU = cu
aj:
	if 0 <= aU {
		goto ak
	}
	j = 1314
	k = i
	goto p
ai:
	cv = m.Env.PyObject_SetAttr(m, c, aS, i)
	a = m.M
	aU = cv
	goto aj
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cw = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[86])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aY == 0 {
		goto al
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, t)
	a = m.M
	aZ = cy
am:
	if 0 <= aZ {
		goto an
	}
	d = 1315
	goto a
al:
	cz = m.Env.PyObject_SetAttr(m, c, aX, t)
	a = m.M
	aZ = cz
	goto am
an:
	cA = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[87])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if a1 == 0 {
		goto ao
	}
	cC = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, u)
	a = m.M
	a2 = cC
ap:
	if 0 <= a2 {
		goto aq
	}
	d = 1316
	goto a
ao:
	cD = m.Env.PyObject_SetAttr(m, c, a0, u)
	a = m.M
	a2 = cD
	goto ap
aq:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[88])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[89])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if a6 == 0 {
		goto ar
	}
	cF = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, a4)
	a = m.M
	a7 = cF
as:
	if 0 <= a7 {
		goto at
	}
	d = 1317
	goto a
ar:
	cG = m.Env.PyObject_SetAttr(m, c, a5, a4)
	a = m.M
	a7 = cG
	goto as
at:
	cH = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[90])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if a9 == 0 {
		goto au
	}
	cJ = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, v)
	a = m.M
	ba = cJ
av:
	if 0 <= ba {
		goto aw
	}
	d = 1318
	goto a
au:
	cK = m.Env.PyObject_SetAttr(m, c, a8, v)
	a = m.M
	ba = cK
	goto av
aw:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		l = bb
		goto j
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	l = bd
	goto j
}
func Fn3589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bM, b, bN, Q, R, af, bO, bP, l, K, bQ, bR, bS, L, ag int32
	var e, ah, bT, S, bU, A, ai, N, bV, bW, bX, aj, ak, al, bY, bZ int32
	var b0, am, h, an, ao, b1, b2, ap, B, aq, ar, b3, b4, T, U, as int32
	var at, au, av, aw, C, p, ax, b5, b6, c, ay, az, aA, aB, aC, aD int32
	var aE, b7, b8, aF, b9, V, aG, aH, W, ca, cb, cc, cd, aI, aJ, aK int32
	var aL, ce, cf, cg, X, aM, Y, aN, D, aO, aP, f, aQ, aR, ch, aS int32
	var E, aT, ci, cj, aU, aV, aW, aX, aY, aZ, ck, a0, cl, cm, cn, a1 int32
	var d, a2, co, Z, cp, F, a3, a4, cq, cr, cs, a5, i, ct, a6, cu int32
	var a7, cv, cw, n, a8, a9, ba, bb, bc, bd, cx, aa, cy, be, cz, cA int32
	var cB, cC, q, G, cD, cE, H, bf, bg, ab, bh, bi, cF, bj, cG, bk int32
	var cH, cI, g, bl, bm, cJ, cK, O, bn, ac, bo, bp, bq, br, bs, bt int32
	var bu, bv, j, bw, r, s, t, bx, by, u, v, I, w, bz, bA, bB int32
	var bC, bD, bE, bF, x, o, bG, ad, y, z, bH, bI, k, P, bJ, bK int32
	var bL, J int32
	var cL int64
	_, _, _, _, _ = bS, bX, cd, cg, cn
	ae = 0
	bM = m.G0
	b = bM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	bN = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	if l3 == ae {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 62786
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 122704
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, N+122245, b+48)
	a = m.M
b:
	bL = m.G1
	Fn3370(m, bL+62768, 1369, bL+3301)
	a = m.M
	J = 0
g:
	m.G0 = b + 128
	return J
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		J = k
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		J = k
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		J = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	J = k
	goto g
h:
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		k = y
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		k = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = y
	goto d
c:
	bG = m.G1
	Fn3370(m, bG+62768, x, bG+3301)
	a = m.M
	ad = 0
	if o == ad {
		k = ad
		goto d
	}
	y = ad
	z = o
	goto h
q:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	x = bD
	o = bF
	goto c
j:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if v != 0 {
		goto M
	}
	x = u
	o = w
	goto c
i:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		x = r
		o = t
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by == 0 {
		bD = r
		bE = s
		bF = t
		goto q
	}
	x = r
	o = t
	goto c
e:
	a2 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66])))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[95])))
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, co, Z, cp)
	a = m.M
	if F == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		i = F
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	i = F
s:
	ct = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[96])))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a7 == 0 {
		goto O
	}
	cv = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i, a6)
	a = m.M
	n = cv
P:
	if n != 0 {
		goto Q
	}
	r = 1371
	s = i
	t = d
	goto i
f:
	a1 = m.G1
	Fn3370(m, a1+62768, 1370, a1+3301)
	a = m.M
	k = 0
	goto d
k:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
R:
	ao = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	ap = 0
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+112, int32(-2147483646), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if B != 0 {
		goto S
	}
	u = 1370
	v = 0
	I = h
	w = ap
	goto j
T:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto U
	}
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, al, bZ)
	a = m.M
	if b0 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	am = Fn3383(m, S)
	a = m.M
	if am == 0 {
		goto f
	}
	h = am
	goto k
V:
	if l == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
l:
	ah = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
	S = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[92])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bT, S, bU)
	a = m.M
	if A == 0 {
		goto T
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		h = A
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
	h = A
	goto k
o:
	if l2 != 1 {
		goto L
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	e = L
	goto l
p:
	bO = m.G1
	bP = Fn3462(m, l3, l1+l2<<2, b+112, b+108, l2, Q, bO+62786)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP < 0 {
		goto V
	}
	if l2 != 0 {
		e = l
		goto l
	}
	if l != 0 {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 62786
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 122704
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+122245, b+80)
	a = m.M
	goto b
K:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto p
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = m.G27
	if b3 == b4 {
		goto Y
	}
	aw = b + 116
	C = h
	p = 0
	ax = -2147483646
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	c = Fn3379(m, C, aw, ax)
	a = m.M
	if p == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if c == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G29
	if aE == b7 {
		goto aa
	}
	b8 = m.G28
	if aE != b8 {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF != 1 {
		W = aF
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if aG <= 1073741823 {
		Y = V
		aN = aG
		goto x
	}
	D = V
y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		d = D
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP == 0 {
		aW = c
		aX = D
		goto z
	}
	d = D
	goto e
Y:
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aw = b + 112
	C = T
	p = U
	ax = 3
	goto Z
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ck = Fn3511(m)
	a = m.M
	if ck != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + 27185
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, a0+52540, b+32)
	a = m.M
	goto f
z:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	d = aX
	goto e
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ch)+112))
	E = m.T0[aS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		goto ae
	}
	aT = 0
	ci = m.T0[aS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cj = Fn3516(m, ci, 1)
	a = m.M
	if aT <= cj {
		goto ag
	}
	u = 1370
	v = f
	I = E
	w = aT
	goto j
D:
	r = 1370
	s = c
	t = 0
	goto i
ab:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto af
	}
	goto D
x:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
	D = Y
	goto y
ah:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= aM {
		D = X
		goto y
	}
	Y = X
	aN = aM
	goto x
w:
	if W < 2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	ca = m.G1
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, ca+122329, b)
	a = m.M
	goto D
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH == 1 {
		goto ah
	}
	W = aH
	goto w
ai:
	aI = 0
	aJ = 1370
	if W < aI {
		r = aJ
		s = c
		t = aI
		goto i
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 27185
	ce = m.G17
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aL+52540, b+16)
	a = m.M
	r = aJ
	s = c
	t = aK
	goto i
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		d = E
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		d = E
		goto e
	}
	aW = f
	aX = E
	goto z
a:
	bw = m.G1
	Fn3370(m, bw+62768, j, bw+3301)
	a = m.M
	y = 0
	z = d
	goto h
N:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto E
	}
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a4, cr)
	a = m.M
	if cs != 0 {
		goto aj
	}
	j = 1371
	goto a
E:
	a5 = Fn3383(m, Z)
	a = m.M
	if a5 != 0 {
		i = a5
		goto s
	}
	j = 1371
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
O:
	cw = m.Env.PyObject_GetAttr(m, i, a6)
	a = m.M
	n = cw
	goto P
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	ba = 0
	bb = Fn3590(m, d, n)
	a = m.M
	if !(ba <= bb) {
		u = 1371
		v = ba
		I = n
		w = d
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if bb == 0 {
		goto ak
	}
	cx = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[97])))
	cy = m.G5
	if aa == cy {
		goto al
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(be)+84))
	cA = m.G26
	if be == cA {
		goto H
	}
	if cz&268435456 == 0 {
		goto H
	}
al:
	cB = m.Env.PyNumber_Remainder(m, aa, d)
	a = m.M
	q = cB
am:
	G = 1372
	if q == 0 {
		j = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	cD = m.G17
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	H = Fn3379(m, cE, b+116, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if H == 0 {
		j = G
		goto a
	}
	ab = 0
	Fn3418(m, H, ab, ab, ab)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		j = G
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		j = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = G
	goto a
ak:
	cF = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[98])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bk == 0 {
		goto an
	}
	cH = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	g = cH
ao:
	bl = 1373
	if g == 0 {
		j = bl
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	O = m.Env.PyObject_VectorcallMethod(m, cK, b+112, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto n
	}
	ac = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		bp = ac
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo
aq:
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if O == 0 {
		j = bl
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		y = bt
		z = d
		goto h
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	y = bv
	z = d
	goto h
H:
	cC = m.Env.PyUnicode_Format(m, aa, d)
	a = m.M
	q = cC
	goto am
an:
	cI = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	g = cI
	goto ao
M:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(bB <= 1073741823) {
		x = u
		o = w
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		x = u
		o = w
		goto c
	}
	bD = u
	bE = v
	bF = w
	goto q
}
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bQ, b, bR, ad, ae, at, bS, bT, p, L, bU, bV, bW, N, au int32
	var c, av, aw, bX, bY, h, ax, ay, az, aA, O, bZ, b0, b1, aB, aC int32
	var aD, aE, aF, b2, b3, b4, b5, b6, aG, b7, b8, f, aH, aI, aJ, aK int32
	var aL, b9, ca, af, aM, aN, ag, ah, cb, ai, d, aO, P, cc, aj, q int32
	var cd, aP, ak, aQ, al, aR, ce, u, v, w, cf, aS, cg, aT, ch, ci int32
	var g, z, aU, aV, aW, aX, cj, ck, cl, cm, e, aY, aZ, a0, cn, co int32
	var a1, Q, a2, cp, cq, cr, a3, R, a4, a5, a6, cs, S, a7, ct, cu int32
	var cv, cw, a8, am, cx, a9, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, T, r, cJ, cK, an, ba, bb, cL, cM, i, cN, cO, ao, ap, bc int32
	var bd, be, bf, A, aq, bg, bh, B, bi, bj, C, cP, bk, bl, U, D int32
	var E, F, bm, V, W, X, Y, Z, bn, bo, j, k, l, n, aa, bp int32
	var bq, G, o, x, y, ab, br, bs, bt, bu, bv, ar, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, H, I, J, bJ, bK, s, t int32
	var bL, bM, ac, bN, bO, bP, K int32
	var cQ int64
	_, _, _ = bW, b1, b6
	as = 0
	bQ = m.G0
	b = bQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	bR = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	if l3 == as {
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
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 11317
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O + 122704
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, O+122245, b+16)
	a = m.M
a:
	bP = m.G1
	Fn3370(m, bP+11299, 1750, bP+3301)
	a = m.M
	K = 0
d:
	m.G0 = b + 96
	return K
e:
	if t == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		K = s
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bN {
		K = s
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		K = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = s
	goto d
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		s = H
		t = J
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		s = H
		t = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = H
	t = J
	goto e
b:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	if v == by {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if u == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	bF = 0
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		H = bG
		I = d
		J = bF
		goto h
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	H = bI
	I = d
	J = bF
	goto h
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	bv = m.G1
	Fn3370(m, bv+11299, G, bv+3301)
	a = m.M
	ar = 0
	if x == ar {
		s = ar
		t = y
		goto e
	}
	H = ar
	I = x
	J = y
	goto h
I:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aE == 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		goto K
	}
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = m.G1
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, b3+64768, b)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = 1751
	aI = aG
L:
	aJ = 0
	V = aH
	W = h
	X = aJ
	Y = aI
	Z = aJ
M:
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		j = V
		k = X
		l = Y
		n = Z
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bo
	if bo != 0 {
		j = V
		k = X
		l = Y
		n = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	j = V
	k = X
	l = Y
	n = Z
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		G = j
		o = k
		x = l
		y = n
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bp {
		G = j
		o = k
		x = l
		y = n
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq
	if bq != 0 {
		G = j
		o = k
		x = l
		y = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	G = j
	o = k
	x = l
	y = n
	goto c
N:
	if p == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
O:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bY, b+88, int32(-2147483647), aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	if h != 0 {
		goto I
	}
	aA = 0
	G = 1751
	o = az
	x = aA
	y = aA
	goto c
r:
	if l2 != 1 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	c = N
	goto n
s:
	bS = m.G1
	bT = Fn3462(m, l3, l1+l2<<2, b+88, b+72, l2, ad, bS+11317)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT < 0 {
		goto N
	}
	if l2 != 0 {
		c = p
		goto n
	}
	if p != 0 {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 11317
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 122704
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, L+122245, b+48)
	a = m.M
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = at + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto s
R:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ca = m.G24
	if b9 != ca {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		aN = af
		goto T
	}
	aM = af + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = aM
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ai = aN
	d = f
U:
	if 1073741823 < ai {
		goto w
	}
	aO = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aj = cc
V:
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	if q == 0 {
		goto W
	}
	cd = m.G5
	if q != cd {
		goto X
	}
W:
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aP != 0 {
		aj = aP
		goto V
	}
	ak = 0
	u = ak
	v = ak
	w = ak
Y:
	cf = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[85])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aT == 0 {
		goto Z
	}
	ch = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	g = ch
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	z = 0
	if g == z {
		S = z
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto x
	}
	cj = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	e = cj
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	if e != 0 {
		goto ab
	}
	S = g
o:
	Fn3355(m, S)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	ct = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn3355(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	cu = m.G39
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn3369(m, P, cv)
	a = m.M
	if cw != 0 {
		goto ac
	}
	D = 1753
	E = 0
	F = z
p:
	Fn3372(m, P, v, u, w)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bm == 0 {
		j = D
		k = E
		l = d
		n = F
		goto f
	}
	V = D
	W = bm
	X = E
	Y = d
	Z = F
	goto M
K:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[100])))
	f = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	if f != 0 {
		goto R
	}
	aH = 1751
	aI = 0
	goto L
S:
	ag = m.Env.PyNumber_Long(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	if ag == 0 {
		ah = 0
		j = 1751
		k = ah
		l = ah
		n = ah
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = cb
	d = ag
	goto U
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
ad:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ae:
	ce = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	v = al
	w = ce
	goto Y
Z:
	ci = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	g = ci
	goto aa
x:
	if aV == 0 {
		goto af
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if ck != 0 {
		cl = Fn3507(m, g, d)
		a = m.M
		e = cl
		goto y
	}
af:
	cm = Fn3508(m, g, d)
	a = m.M
	e = cm
	goto y
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G28
	if cn != co {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 <= Q {
		goto A
	}
	if Q <= a1>>1 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cp+Q<<2))) = e
	goto b
A:
	a6 = 0
	cs = m.Env.PyList_Append(m, c, e)
	a = m.M
	if a6 <= cs {
		goto b
	}
	S = a6
	goto o
ag:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	a3 = 0
	R = m.Env.PyObject_VectorcallMethod(m, cr, b+88, int32(-2147483646), a3)
	a = m.M
	if R == a3 {
		S = a0
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
ac:
	a8 = m.G1
	Fn3370(m, a8+11299, 1753, a8+3301)
	a = m.M
	Fn3371(m, P, b+80, b+84, b+76)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G26
	if am != cx {
		goto ai
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		r = d
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
	r = d
B:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[102])))
	an = m.Env.PyUnicode_Concat(m, cK, r)
	a = m.M
	if an != 0 {
		goto aj
	}
	D = 1755
	E = r
	F = z
	goto p
ai:
	cy = m.G24
	if am != cy {
		goto ak
	}
	cz = m.G24
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = cB
C:
	if T != 0 {
		r = T
		goto B
	}
	D = 1755
	E = 0
	F = z
	goto p
ak:
	cC = m.G25
	if am == cC {
		cD = m.G25
		cE = *(*int32)(unsafe.Add(a, uint32(cD)+44))
		cF = m.T0[cE].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		T = cF
		goto C
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[103])))
	cI = m.Env.PyObject_Format(m, d, cH)
	a = m.M
	T = cI
	goto C
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[104])))
	i = Fn3367(m, cM)
	a = m.M
	if i == 0 {
		goto al
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cO = m.G27
	if cN == cO {
		goto am
	}
	A = i
	aq = 0
	bg = -2147483647
	bh = b + 92
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	B = Fn3379(m, A, bh, bg)
	a = m.M
	Fn3355(m, aq)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if B != 0 {
		goto ao
	}
al:
	U = 0
q:
	D = 1756
	E = U
	F = an
	goto p
ao:
	C = 0
	cP = m.G5
	Fn3418(m, B, C, C, cP)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		U = C
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		U = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = C
	goto q
am:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc + 1
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd + 1
aq:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	A = ao
	aq = ap
	bg = 2
	bh = b + 88
	goto an
}
func Fn4528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, ai, bs, D, aj, N, ak, O, al, bt, bu, P, am, Q, an int32
	var E, bv, bw, bx, by, bz, ao, R, S, ap, bA, aq, ar, T, o, p int32
	var bB, bC, bD, bE, as, h, U, at, bF, bG, au, bH, bI, bJ, e, bK int32
	var av, bL, aw, bM, bN, d, V, ax, r, bO, ay, bP, bQ, bR, W, bS int32
	var bT, az, bU, bV, aA, bW, F, X, aB, aC, aD, aE, s, bX, aF, Y int32
	var Z, aa, bY, bZ, ab, aG, b0, ac, b1, b2, aH, b3, b4, b5, b6, b7 int32
	var b8, b9, aI, ca, cb, aJ, cc, ad, cd, ce, cf, cg, ch, aK, ci, cj int32
	var ck, cl, cm, cn, aL, co, cp, cq, cr, aM, cs, ct, aN, ae, cu, cv int32
	var q, aO, c, aP, aQ, cw, cx, cy, cz, aR, aS, aT, j, aU, cA, cB int32
	var aV, aW, aX, cC, aY, cD, aZ, cE, cF, k, t, a0, a1, a2, a3, a4 int32
	var a5, a6, cG, a7, cH, a8, cI, cJ, G, af, l, cK, a9, ba, bb, bc int32
	var cL, cM, u, bd, be, ag, ah, v, w, x, bf, f, g, bg, bh, n int32
	var i, H, bi, bj, I, bk, bl, y, J, cN, cO, cP, K, bm, bn, L int32
	var bo, bp, bq, z, A int32
	var cQ int64
	var cR, cS, B, C float64
	_, _ = bx, cP
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	cQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto r
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 70115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27185
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, E+122245, b)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bq = m.G1
	Fn4444(m, bq+70047, 309, bq+2932)
	a = m.M
	z = 0
	A = b
i:
	m.G0 = A + 80
	return z
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 70115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27185
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, J+122245, b+32)
	a = m.M
	goto g
D:
	y = o + 2
	goto e
E:
	y = o + 3
	goto e
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	at = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bF = m.G9
	bG = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[107])))
	if at == bF {
		goto F
	}
	bH = m.G33
	if at != bH {
		goto G
	}
F:
	bI = Fn4498(m, U, au)
	a = m.M
	e = bI
H:
	if e == 0 {
		goto I
	}
	bK = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[107])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aw == 0 {
		goto J
	}
	bM = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	d = bM
K:
	V = 316
	ax = 0
	if d == ax {
		be = V
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = m.G25
	if r != bO {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = m.G25
	if ay != bP {
		goto M
	}
	cR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bQ = m.G22
	if base.F64_ne(cS, cR) != 0 {
		goto a
	}
	c = bQ
b:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	cw = m.G22
	if c == cw {
		goto v
	}
	cx = m.G21
	if c == cx {
		goto v
	}
	cy = m.G5
	if c != cy {
		goto N
	}
v:
	cz = m.G22
	aT = base.B2i32(c == cz)
O:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT != 0 {
		goto P
	}
	if 1073741823 < j {
		goto w
	}
	aU = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+87)))
	if cB&2 != 0 {
		goto Q
	}
	aV = m.G21
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		f = aV
		g = b
		goto c
	}
	aX = m.G21
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	f = aX
	g = b
c:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		n = f
		i = g
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		n = f
		i = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = f
	i = g
l:
	H = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if H == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if I == 0 {
		z = n
		A = i
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		z = n
		A = i
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		z = n
		A = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = n
	A = i
	goto i
x:
	ao = (2 - l2) & 3
	if ao == 0 {
		T = l2
		goto R
	}
	R = l2
	S = b + 72 + l2<<2
	ap = ao
S:
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if bA == 0 {
		y = R
		goto e
	}
	aq = R + 1
	ar = ap + -1
	if ar != 0 {
		R = aq
		S = S + 4
		ap = ar
		goto S
	}
	T = aq
R:
	if uint32(l2+1) < 3 {
		goto j
	}
	o = T
	p = b + 72 + T<<2
T:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if bB == 0 {
		y = o
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bC != 0 {
		goto U
	}
	y = o + 1
	goto e
A:
	by = m.G1
	bz = Fn4485(m, l3, aj, b+56, b+72, l2, D, by+70115)
	a = m.M
	if bz < 0 {
		goto g
	}
	goto x
r:
	if l2 != 2 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto j
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	bt = m.G1
	bu = Fn4485(m, l3, aj, b+56, b+72, l2, D, bt+70115)
	a = m.M
	if bu < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto x
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto s
U:
	bD = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bD == 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bE == 0 {
		goto E
	}
	as = o + 4
	if as != 2 {
		o = as
		p = p + 16
		goto T
	}
	goto j
G:
	bJ = m.Env.PyObject_GetItem(m, U, au)
	a = m.M
	e = bJ
	goto H
f:
	Fn4428(m, w)
	a = m.M
	Fn4428(m, v)
	a = m.M
	bf = m.G1
	Fn4444(m, bf+70047, x, bf+2932)
	a = m.M
	f = ax
	g = b
	goto c
n:
	v = 0
	w = ag
	x = ah
	goto f
t:
	ag = 0
	ah = be
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		c = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
	c = q
	goto b
p:
	cv = m.G21
	q = cv
	goto o
q:
	cu = m.G22
	if ae == 0 {
		q = cu
		goto o
	}
	goto p
d:
	aN = m.Env.PyObject_RichCompare(m, e, d, int32(2))
	a = m.M
	if aN != 0 {
		c = aN
		goto b
	}
	ag = d
	ah = V
	goto n
Z:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = cs - ct
	goto q
I:
	aM = m.G1
	Fn4444(m, aM+70047, 315, aM+2932)
	a = m.M
	n = 0
	i = b
	goto l
J:
	bN = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	d = bN
	goto K
aa:
	cm = m.G31
	if r != cm {
		goto d
	}
	cn = m.G22
	if e == d {
		c = cn
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G31
	if aL != co {
		goto ab
	}
	cp = Fn4530(m, e, d)
	a = m.M
	c = cp
	goto b
ac:
	ck = m.G31
	if aJ != ck {
		goto d
	}
	cl = Fn4529(m, e, d)
	a = m.M
	c = cl
	goto b
a:
	cj = m.G21
	c = cj
	goto b
L:
	bU = m.G24
	if r != bU {
		goto ad
	}
	bV = m.G22
	if e == d {
		c = bV
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G24
	if aA != bW {
		goto ae
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != X {
		goto af
	}
	s = int32(uint32(F) >> 3)
ag:
	bX = m.G22
	if s == 0 {
		q = bX
		goto o
	}
	if s == 1 {
		goto Z
	}
	aF = s<<2 + 8
	Y = e + aF
	Z = s
	aa = d + aF
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bY - bZ
	if uint32(Z) < 2 {
		ae = ab
		goto q
	}
	aG = -4
	if ab == 0 {
		Y = Y + aG
		Z = Z + -1
		aa = aa + aG
		goto ah
	}
	ae = ab
	goto q
M:
	bR = m.G24
	if ay != bR {
		goto d
	}
	B = *(*float64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(W) {
		goto ai
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = m.G22
	if base.F64_ne(B, base.F64_convert_i32_s(bS*(1-W&3))) != 0 {
		goto a
	}
	c = bT
	goto b
ai:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(B)<<1) {
		goto a
	}
	az = W & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aj
	}
	if 1 < uint32(az) {
		goto a
	}
	if base.F64_lt(B, float64(1.073741824e+09)) == 0 {
		goto d
	}
	goto a
aj:
	if az == 0 {
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
ad:
	b3 = m.G26
	if r != b3 {
		goto ak
	}
	b4 = m.G22
	if e == d {
		c = b4
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b6 = m.G26
	if b5 != b6 {
		goto d
	}
	b7 = m.G21
	b8 = m.G22
	b9 = m.Env.PyUnicode_Equal(m, e, d)
	a = m.M
	if b9 != 0 {
		goto al
	}
	aI = b7
am:
	c = aI
	goto b
ae:
	b0 = m.G25
	if aA != b0 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ac) {
		goto an
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = m.G22
	if base.F64_ne(C, base.F64_convert_i32_s(b1*(1-ac&3))) != 0 {
		goto a
	}
	c = b2
	goto b
af:
	aB = 3
	aC = F & aB
	if aC != X&aB {
		goto p
	}
	aD = 3
	aE = int32(uint32(F) >> (uint(aD) % 32))
	if base.B2i32(aE-int32(uint32(X)>>(uint(aD)%32)) != 0)&base.B2i32(aC != 1) != 0 {
		goto p
	}
	s = aE
	goto ag
an:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(C)<<1) {
		goto a
	}
	aH = ac & 3
	if base.F64_ge(C, float64(0)) == 0 {
		goto ao
	}
	if 1 < uint32(aH) {
		goto a
	}
	if base.F64_lt(C, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto d
ao:
	if aH == 0 {
		goto a
	}
	if base.F64_gt(C, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
ak:
	ca = m.G30
	if r != ca {
		goto aa
	}
	cb = m.G22
	if e == d {
		c = cb
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G30
	if aJ != cc {
		goto ac
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ce != cf {
		goto a
	}
	cg = m.G22
	if ad == 1 {
		c = cg
		goto b
	}
	ch = m.G22
	aK = 16
	ci = m.Env.Memcmp(m, e+aK, d+aK, ad)
	a = m.M
	if ci == 0 {
		c = ch
		goto b
	}
	goto a
al:
	aI = b8
	goto am
ab:
	cq = m.G30
	if aL != cq {
		goto d
	}
	cr = Fn4531(m, e, d)
	a = m.M
	c = cr
	goto b
N:
	aR = 0
	aS = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aS < aR {
		v = c
		w = aR
		x = V
		goto f
	}
	aT = aS
	goto O
Q:
	cC = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[107])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aZ == 0 {
		goto ap
	}
	cE = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, h, aY)
	a = m.M
	k = cE
aq:
	t = 318
	if k == 0 {
		be = t
		goto t
	}
	a0 = 0
	a1 = m.Env.PySequence_Contains(m, e, k)
	a = m.M
	if a1 < a0 {
		v = k
		w = a0
		x = t
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if a1 != 1 {
		goto ar
	}
	a4 = m.G22
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		f = a4
		g = b
		goto c
	}
	a6 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	f = a6
	g = b
	goto c
P:
	if !(j <= 1073741823) {
		f = c
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		g = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	g = b
	goto c
ap:
	cF = m.Env.PyObject_GetAttr(m, h, aY)
	a = m.M
	k = cF
	goto aq
ar:
	cG = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[107])))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if a8 == 0 {
		goto as
	}
	cI = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, h, a7)
	a = m.M
	G = cI
at:
	af = 0
	if G == af {
		ag = af
		ah = t
		goto n
	}
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l == 0 {
		v = G
		w = af
		x = t
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(cK))) = G
	a9 = 0
	ba = m.Env.PySequence_Contains(m, e, l)
	a = m.M
	if a9 <= ba {
		goto au
	}
	v = a9
	w = l
	x = t
	goto f
as:
	cJ = m.Env.PyObject_GetAttr(m, h, a7)
	a = m.M
	G = cJ
	goto at
au:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	cL = m.G21
	cM = m.G22
	if ba == 1 {
		goto av
	}
	u = cL
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		f = u
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
	f = u
	g = b
	goto c
av:
	u = cM
	goto aw
}
func Fn5622(m *base.Module) int32 {
	a := m.M
	var ay, b, J, c, q, az, aA, aB, aC, aD, K, k, aE, L, aF, aG int32
	var aH, aI, N, r, aJ, aK, aL, aM, aN, O, s, aO, aP, aQ, aR, aS int32
	var P, t, aT, aU, aV, aW, aX, Q, u, aY, aZ, a0, a1, a2, R, l int32
	var a3, S, a4, a5, a6, a7, T, v, a8, a9, ba, bb, bc, U, w, bd int32
	var be, bf, bg, bh, V, x, bi, bj, bk, bl, bm, W, y, bn, bo, bp int32
	var bq, br, X, n, bs, Y, bt, bu, bv, bw, Z, z, bx, by, bz, bA int32
	var bB, aa, A, bC, bD, bE, bF, bG, ab, B, bH, bI, bJ, bK, bL, ac int32
	var o, bM, bN, bO, bP, bQ, bR, ad, f, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, ae, p, b0, b1, b2, b3, b4, b5, af, C, b6, b7, b8, b9, ca int32
	var ag, D, cb, cc, cd, ce, cf, ah, E, cg, ch, ci, cj, ai, F, ck int32
	var cl, cm, cn, aj, d, co, cp, cq, cr, cs, ct, cu, cv, cw, ak, g int32
	var cx, cy, cz, cA, cB, cC, cD, cE, al, i, cF, cG, cH, cI, cJ, cK int32
	var cL, am, h, cM, cN, cO, an, cP, cQ, cR, cS, ao, j, cT, ap, cU int32
	var cV, cW, cX, aq, e, cY, cZ, c0, c1, ar, c2, c3, c4, c5, as, at int32
	var au, H, av, I, aw, ax, G int32
	var c6, c7, c8 int64
	ay = m.G0
	b = ay - 144
	m.G0 = b
	J = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		G = J
		goto b
	}
	q = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112])))
	K = Fn5642(m, b+108, b+112, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	N = Fn5642(m, b+104, b+112, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118]))) = N
	if N == 0 {
		goto a
	}
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121])))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[122])))
	O = Fn5642(m, b+100, b+112, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	P = Fn5642(m, b+96, b+112, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	Q = Fn5642(m, b+92, b+112, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127]))) = Q
	if Q == 0 {
		goto a
	}
	u = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	R = Fn5642(m, b+88, b+112, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[130]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	T = Fn5642(m, b+84, b+112, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133]))) = T
	if T == 0 {
		goto a
	}
	v = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	U = Fn5642(m, b+80, b+112, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	V = Fn5642(m, b+76, b+112, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139]))) = V
	if V == 0 {
		goto a
	}
	x = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[110])))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	W = Fn5642(m, b+72, b+112, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[141]))) = W
	if W == 0 {
		goto a
	}
	y = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	X = Fn5642(m, b+68, b+112, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	Z = Fn5642(m, b+64, b+112, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110])))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	aa = Fn5642(m, b+60, b+112, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	ab = Fn5642(m, b+56, b+112, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[151]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[110])))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[121])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	ac = Fn5642(m, b+52, b+112, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[153]))) = ac
	if ac == 0 {
		goto a
	}
	o = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	ad = Fn5642(m, b+48, b+112, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	ae = Fn5642(m, b+44, b+112, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = ae
	if ae == 0 {
		goto a
	}
	p = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[168])))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	af = Fn5642(m, b+40, b+112, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172])))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	ag = Fn5642(m, b+36, b+112, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174]))) = ag
	if ag == 0 {
		goto a
	}
	D = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[176])))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[177])))
	ah = Fn5642(m, b+32, b+112, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[178]))) = ah
	if ah == 0 {
		goto a
	}
	E = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	c6 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(c6, int64(32))
	ch = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	ci = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	cj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[182])))
	ai = Fn5642(m, b+28, b+112, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[183]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	c7 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(c7, int64(32))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[185])))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[186])))
	aj = Fn5642(m, b+24, b+112, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[187]))) = aj
	if aj == 0 {
		goto a
	}
	d = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	ak = Fn5642(m, b+20, b+112, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	al = Fn5642(m, b+16, b+112, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = al
	if al == 0 {
		goto a
	}
	i = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	am = Fn5642(m, b+12, b+112, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201]))) = am
	if am == 0 {
		goto a
	}
	h = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	ao = Fn5642(m, b+8, b+112, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208]))) = ao
	if ao == 0 {
		goto a
	}
	j = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cT
	c8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = c8
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	aq = Fn5642(m, b+4, b+112, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	as = Fn5642(m, b, b+112, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219]))) = as
	if as == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		G = 0
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	H = 0
	if au == H {
		ax = H
		goto c
	}
	G = H
b:
	m.G0 = b + 144
	return G
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = ax
	goto b
a:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		G = J
		goto b
	}
	I = -1
	aw = av + I
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		G = I
		goto b
	}
	ax = I
	goto c
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bC, c, bD, P, Q, ak, R, bE, bF, o, G, bG, bH, bI, H int32
	var al, b, am, bJ, S, bK, u, an, I, bL, bM, bN, ao, ap, aq, ar int32
	var bO, bP, bQ, T, bR, U, v, as, at, bS, V, bT, w, au, av, aw int32
	var bU, bV, bW, W, bX, X, x, ax, ay, bY, az, bZ, aA, b0, b1, d int32
	var aB, b2, Y, b3, y, aC, aD, b4, b5, b6, aE, l, aF, J, aG, aH int32
	var i, b7, Z, p, b8, aI, aa, aJ, ab, aK, b9, n, e, f, ca, cb int32
	var cc, cd, aL, aM, ac, aN, aO, aP, ce, ad, cf, z, aQ, aR, cg, ch int32
	var ci, aS, q, aT, aU, aV, cj, K, ae, ck, cl, aW, aX, aY, A, aZ int32
	var L, a0, a1, a2, a3, a4, a5, af, a6, a7, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, N, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, cv, ag int32
	var cw, B, bi, bj, cx, cy, cz, bk, j, cA, cB, ah, ai, bl, bm, bn int32
	var bo, t, C, bp, bq, br, bs, bt, bu, bv, g, h, bw, r, s, D int32
	var E, bx, by, k, O, bz, bA, bB, F int32
	var cC int64
	_, _ = bI, bN
	aj = 0
	bC = m.G0
	c = bC - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aj
	bD = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cC
	if l3 == aj {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 957
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I + 122704
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+122245, c)
	a = m.M
b:
	bB = m.G1
	Fn6592(m, bB+931, 334, bB+1845)
	a = m.M
	F = 0
g:
	m.G0 = c + 64
	return F
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if O == 0 {
		F = k
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		F = k
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		F = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = k
	goto g
i:
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		k = D
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		k = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = D
	goto c
d:
	if s == 0 {
		k = r
		goto c
	}
	D = r
	E = s
	goto i
a:
	bw = m.G1
	Fn6592(m, bw+931, h, bw+1845)
	a = m.M
	r = 0
	s = g
	goto d
h:
	g = 0
	h = 339
	goto a
j:
	bY = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[221])))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aA == 0 {
		goto R
	}
	b0 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, az)
	a = m.M
	d = b0
S:
	if d != 0 {
		goto T
	}
	g = 0
	h = 341
	goto a
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		k = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 1
	k = b
	goto c
k:
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[222])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[223])))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bS, V, bT)
	a = m.M
	if w == 0 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au < 1073741824 {
		goto V
	}
	if b == w {
		goto e
	}
	goto j
v:
	if 1073741823 < U {
		goto w
	}
	as = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	if b != v {
		goto k
	}
	goto e
W:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto X
	}
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, ar, bP)
	a = m.M
	if bQ == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	T = Fn6594(m, S)
	a = m.M
	if T == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bR
	v = T
	goto v
Y:
	aq = an + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	U = aq
	v = u
	goto v
Z:
	if o == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	am = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[222])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[224])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, S, bK)
	a = m.M
	if u == 0 {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if an < 1073741824 {
		goto Y
	}
	if b != u {
		goto k
	}
	goto e
t:
	if l2 != 1 {
		goto Q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	b = H
	goto l
u:
	R = 0
	bE = m.G1
	bF = Fn6643(m, l3, l1+l2<<2, c+56, R, c+52, l2, P, bE+957, R)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bF < R {
		goto Z
	}
	if l2 != 0 {
		b = o
		goto l
	}
	if o != 0 {
		b = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 957
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 122704
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+122245, c+32)
	a = m.M
	goto b
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	goto u
w:
	if b == v {
		goto e
	}
	goto k
x:
	if 1073741823 < X {
		goto y
	}
	ax = X + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	if b != x {
		goto j
	}
	goto e
U:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aw, bV)
	a = m.M
	if bW == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	W = Fn6594(m, V)
	a = m.M
	if W == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bX
	x = W
	goto x
V:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	X = av
	x = w
	goto x
y:
	if b != x {
		goto j
	}
	goto e
R:
	b1 = m.Env.PyObject_GetAttr(m, b, az)
	a = m.M
	d = b1
	goto S
T:
	aB = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[222])))
	Y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[225])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if y == 0 {
		goto ad
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		l = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aC + 1
	l = y
z:
	aF = m.Env.PySequence_Contains(m, l, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF < 0 {
		goto ae
	}
	if 1073741823 < J {
		goto A
	}
	aG = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if aF != 1 {
		goto af
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		D = b
		E = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	D = b
	E = d
	goto i
ad:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto B
	}
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aD, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	g = d
	h = 342
	goto a
B:
	aE = Fn6594(m, Y)
	a = m.M
	if aE != 0 {
		l = aE
		goto z
	}
	g = d
	h = 342
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
f:
	bh = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[222])))
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[226])))
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ag, cw)
	a = m.M
	if B == 0 {
		goto ah
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		j = B
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bi + 1
	j = B
C:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cB = m.G27
	if cA == cB {
		goto ai
	}
	t = 0
	C = j
	bp = -2147483647
	bq = c + 60
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	br = Fn6585(m, C, bq, bp)
	a = m.M
	if t == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if br != 0 {
		r = br
		s = d
		goto d
	}
	g = d
	h = 352
	goto a
E:
	if e == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if f == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto f
F:
	Fn6571(m, a6)
	a = m.M
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = Fn6657(m, i, cn)
	a = m.M
	if co != 0 {
		goto G
	}
	cp = m.G17
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn6657(m, i, cq)
	a = m.M
	if cr != 0 {
		goto G
	}
	cs = m.G6
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = Fn6657(m, i, ct)
	a = m.M
	if cu == 0 {
		goto ak
	}
G:
	N = *(*int32)(unsafe.Add(a, uint32(i)+88))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = a8
	if N == a8 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	Fn6658(m, i, e, n, f)
	a = m.M
	goto f
q:
	a6 = af
	a7 = 345
	goto F
H:
	if aO != 0 {
		goto E
	}
	aP = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[222])))
	ad = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[227])))
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ad, cf)
	a = m.M
	if z == 0 {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		q = z
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	q = z
I:
	aT = m.Env.PySequence_Contains(m, q, d)
	a = m.M
	if aT < 0 {
		af = q
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if aT != 1 {
		goto E
	}
	cj = m.G29
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != cj {
		goto am
	}
	if 1073741823 < K {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
an:
	A = b
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n
	if L == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f != 0 {
		goto ap
	}
	r = A
	s = d
	goto d
ae:
	ac = 342
	if 1073741823 < J {
		g = d
		h = ac
		goto a
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		g = d
		h = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = d
	h = ac
	goto a
af:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Z = b7
aq:
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	if p == 0 {
		goto ar
	}
	b8 = m.G5
	if p != b8 {
		goto as
	}
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aI != 0 {
		Z = aI
		goto aq
	}
	aa = 0
	n = aa
	e = aa
	f = aa
at:
	ca = m.G22
	if b == ca {
		goto K
	}
	cb = m.G21
	if b == cb {
		goto K
	}
	cc = m.G5
	if b != cc {
		goto au
	}
K:
	cd = m.G22
	aO = base.B2i32(b == cd)
	goto H
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
av:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
aw:
	b9 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	n = p
	e = ab
	f = b9
	goto at
au:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aL <= aM {
		aO = aM
		goto H
	}
	af = aL
	goto q
L:
	af = 0
	goto q
al:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ax
	}
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aR, ch)
	a = m.M
	if ci == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aS = Fn6594(m, ad)
	a = m.M
	if aS == 0 {
		goto L
	}
	q = aS
	goto I
am:
	if 1073741823 < K {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
ay:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aW = m.Env.PyObject_VectorcallMethod(m, cl, c+56, int32(-2147483647), ae)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		goto M
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	if aW != 0 {
		A = aW
		goto ao
	}
	a6 = ae
	a7 = 347
	goto F
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(a4 <= 1073741823) {
		r = A
		s = d
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		r = A
		s = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = A
	s = d
	goto d
ak:
	Fn6658(m, i, e, n, f)
	a = m.M
	g = d
	h = a7
	goto a
ah:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto N
	}
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, bj, cy)
	a = m.M
	if cz != 0 {
		goto az
	}
	g = d
	h = 352
	goto a
N:
	bk = Fn6594(m, ag)
	a = m.M
	if bk != 0 {
		j = bk
		goto C
	}
	g = d
	h = 352
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	t = ai
	C = ah
	bp = 2
	bq = c + 56
	goto aj
}
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, ar, bM, F, as, W, at, X, au, bN, bO, Y, av, Z, aw int32
	var G, bP, bQ, bR, bS, bT, ax, aa, ab, ay, bU, az, aA, ac, q, r int32
	var bV, bW, bX, bY, aB, aC, c, ad, aD, x, bZ, ae, h, b0, aE, af int32
	var aF, ag, aG, b1, ah, s, t, ai, aH, aI, i, b2, b3, d, aJ, f int32
	var b4, b5, g, b6, b7, aj, ak, aK, aL, aM, aN, aO, y, al, aP, u int32
	var aQ, aR, b8, b9, ca, aS, aT, cb, cc, H, am, aU, aV, aW, aX, aY int32
	var an, aZ, z, cd, ce, v, a0, a1, a2, a3, a4, I, a5, a6, a7, a8 int32
	var a9, J, ba, bb, bc, bd, be, bf, j, k, l, bg, ao, bh, bi, K int32
	var cf, cg, ch, bj, ap, ci, bk, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, L, n, A, cu, cv, B, bl, bm, bn, cw, cx, C, bo, bp int32
	var w, bq, br, o, e, N, bs, bt, O, bu, bv, P, bw, bx, by, bz int32
	var bA, aq, bB, Q, R, bC, bD, p, S, bE, bF, D, T, cy, cz, cA int32
	var U, bG, bH, V, bI, bJ, bK, E int32
	var cB int64
	_, _ = bR, cA
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ar = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	cB = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto q
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto r
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 37260
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27185
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, G+122245, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bK = m.G1
	Fn6726(m, bK+37229, 267, bK+1482)
	a = m.M
	E = 0
f:
	m.G0 = b + 96
	return E
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bH
	if bH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 37260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27185
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, T+122245, b+32)
	a = m.M
	goto d
H:
	D = q + 2
	goto c
I:
	D = q + 3
	goto c
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	aD = b + 76
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+92))
	ae = bZ
J:
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	if h == 0 {
		goto K
	}
	b0 = m.G5
	if h != b0 {
		goto L
	}
K:
	aE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aE != 0 {
		ae = aE
		goto J
	}
	af = 0
	ah = af
	s = af
	t = af
M:
	ai = 0
	aH = Fn6851(m, c, aC)
	a = m.M
	if ai <= aH {
		goto N
	}
	aI = 0
	j = 269
	k = aI
	l = aI
a:
	bg = 0
	ao = j
	bh = k
	bi = l
O:
	Fn6709(m, bg)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	Fn6709(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	Fn6709(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = Fn6826(m, x, cg)
	a = m.M
	if ch == K {
		o = ao
		e = ai
		goto b
	}
	bj = m.G1
	Fn6726(m, bj+37229, ao, bj+1482)
	a = m.M
	Fn6824(m, x, b+92, b+88, b+84)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G26
	if ap != ci {
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		n = c
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
	n = c
s:
	A = 273
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[231])))
	B = m.Env.PyUnicode_Concat(m, cv, n)
	a = m.M
	if B != 0 {
		goto Q
	}
	o = A
	e = n
b:
	Fn6828(m, x, t, ah, s)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	bA = m.G1
	Fn6726(m, bA+37229, o, bA+1482)
	a = m.M
	aq = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bB == aq {
		p = aq
		goto m
	}
	Q = bB
	R = aq
R:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		p = R
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		p = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	p = R
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		E = p
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		E = p
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		E = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = p
	goto f
t:
	ax = (2 - l2) & 3
	if ax == 0 {
		ac = l2
		goto S
	}
	aa = l2
	ab = b + 64 + l2<<2
	ay = ax
T:
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bU == 0 {
		D = aa
		goto c
	}
	az = aa + 1
	aA = ay + -1
	if aA != 0 {
		aa = az
		ab = ab + 4
		ay = aA
		goto T
	}
	ac = az
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ac
	r = b + 64 + ac<<2
U:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if bV == 0 {
		D = q
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bW != 0 {
		goto V
	}
	D = q + 1
	goto c
E:
	bS = m.G1
	bT = Fn6817(m, l3, as, b+72, b+64, l2, F, bS+37260)
	a = m.M
	if bT < 0 {
		goto d
	}
	goto t
q:
	if l2 != 2 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bN = m.G1
	bO = Fn6817(m, l3, as, b+72, b+64, l2, F, bN+37260)
	a = m.M
	if bO < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto r
V:
	bX = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bX == 0 {
		goto H
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bY == 0 {
		goto I
	}
	aB = q + 4
	if aB != 2 {
		q = aB
		r = r + 16
		goto U
	}
	goto g
L:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aF + 1
aa:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
ab:
	b1 = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	ah = h
	s = b1
	t = ag
	goto M
N:
	if aH != 0 {
		goto ac
	}
	i = 270
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[232])))
	d = Fn6722(m, b3)
	a = m.M
	if d != 0 {
		goto ad
	}
	aJ = 0
	j = i
	k = aJ
	l = aJ
	goto a
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ah
	if J == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	Q = c
	R = c
	goto R
ad:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		j = i
		k = 0
		l = d
		goto a
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[233])))
	g = Fn6722(m, b5)
	a = m.M
	if g == 0 {
		j = i
		k = f
		l = d
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G27
	if b6 == b7 {
		goto af
	}
	aO = aD
	y = g
	al = 0
	aP = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	u = Fn6723(m, y, aO, aP)
	a = m.M
	Fn6709(m, al)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if u == 0 {
		j = i
		k = f
		l = d
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[234])))
	ca = m.Env.PyDict_SetItem(m, f, b9, u)
	a = m.M
	if ca < 0 {
		bg = u
		ao = i
		bh = f
		bi = d
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G27
	if cb == cc {
		goto ah
	}
	aY = -2147483646
	an = 0
	aZ = aD
	z = d
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	v = Fn6723(m, z, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	Fn6709(m, an)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if v != 0 {
		goto aj
	}
	j = i
	k = a2
	l = 0
	goto a
af:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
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
	aO = b + 72
	y = aj
	al = ak
	aP = 2
	goto ag
ah:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
am:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aY = 3
	an = am
	aZ = b + 72
	z = H
	goto ai
aj:
	I = 0
	Fn6759(m, v, I, I, I)
	a = m.M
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
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	j = i
	k = I
	l = a7
	goto a
P:
	cj = m.G24
	if ap != cj {
		goto ao
	}
	ck = m.G24
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = cm
B:
	if L == 0 {
		o = 273
		e = ai
		goto b
	}
	n = L
	goto s
ao:
	cn = m.G25
	if ap == cn {
		co = m.G25
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = cq
		goto B
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[236])))
	ct = m.Env.PyObject_Format(m, c, cs)
	a = m.M
	L = ct
	goto B
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	C = Fn6723(m, cx, b+76, -2147483647)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if C == 0 {
		o = A
		e = bn
		goto b
	}
	w = 0
	Fn6759(m, C, w, w, w)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		o = A
		e = w
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		o = A
		e = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = A
	e = w
	goto b
}
func Fn7745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bg, b, bh, g, c, l, ak, bi, bj, n, al, o, p, q, am int32
	var an, r, s, ao, bk, ap, aq, bl, bm, t, ar, u, as, bn, at, bo int32
	var bp, bq, v, au, br, w, av, bs, x, aw, bt, y, ax, bu, z, ay int32
	var bv, A, az, bw, B, aA, bx, C, aB, by, D, aC, bz, E, aD, bA int32
	var F, aE, bB, G, aF, bC, H, aG, bD, I, aH, bE, J, aI, bF, K int32
	var aJ, bG, L, aK, bH, N, aL, bI, O, aM, bJ, P, aN, bK, Q, aO int32
	var bL, R, aP, bM, S, aQ, bN, T, aR, bO, U, aS, bP, V, aT, bQ int32
	var W, aU, bR, X, aV, bS, Y, aW, bT, Z, aX, bU, aa, aY, bV, ab int32
	var aZ, bW, ac, a0, a1, a2, ad, ae, bX, a3, a4, af, d, e, bY, bZ int32
	var b0, b1, a5, b2, a6, b3, b4, b5, b6, b7, ag, b8, b9, ca, cb, h int32
	var cc, cd, ce, cf, a7, cg, ah, i, a8, a9, ch, ba, f, j, ci, cj int32
	var ck, ai, k, bb, bc, bd, be, bf int32
	_, _, _, _ = b7, cb, ce, ck
	aj = 0
	bg = m.G0
	b = bg - 384
	m.G0 = b
	base.MemoryFill(m, b+240, aj, int32(140))
	bh = m.G1
	base.MemoryCopy(m, b+96, bh+843424, int32(144))
	if l3 == aj {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto g
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 122704
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, h+122245, b+16)
	a = m.M
a:
	ai = 0
k:
	k = *(*int32)(unsafe.Add(a, uint32(b+240+ai)))
	if k == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	bd = ai + 4
	if bd != 140 {
		ai = bd
		goto k
	}
	be = m.G1
	Fn7562(m, be+69279, 1122, be+2283)
	a = m.M
	bf = 0
l:
	m.G0 = b + 384
	return bf
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j + 122704
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, j+122245, b+64)
	a = m.M
	goto a
m:
	f = d + 2
	goto b
n:
	f = d + 3
	goto b
o:
	cf = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < a7 {
		goto p
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = a7 + 1
p:
	ah = 0
q:
	i = *(*int32)(unsafe.Add(a, uint32(b+240+ah)))
	if i == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ch = m.G5
	ba = ah + 4
	if ba != 140 {
		ah = ba
		goto q
	}
	bf = ch
	goto l
f:
	if l2 != 1 {
		goto j
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 69320
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, ag+107563, b)
	a = m.M
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+87)))
	if bj&4 == 0 {
		goto r
	}
	n = l2 << 2
	al = l1 + n
	o = b + 96 + n
	p = 0
s:
	q = p << 2
	am = *(*int32)(unsafe.Add(a, uint32(l3+16+q)))
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if an == 0 {
		goto t
	}
	r = b + 240 + n
	s = o + 4
	ao = an
u:
	bk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bk == am {
		goto v
	}
	ap = 4
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if aq != 0 {
		r = r + ap
		s = s + ap
		ao = aq
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	bl = m.G1
	bm = Fn7689(m, am, b+96, o, b+380, bl+69320)
	a = m.M
	switch bm + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto w
	}
h:
	at = p + 1
	if at != g {
		p = at
		goto s
	}
x:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bq != 0 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = v
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if br != 0 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = w
A:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bs != 0 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = x
C:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bt != 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = y
E:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bu != 0 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = z
G:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bv != 0 {
		goto I
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = A
I:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bw != 0 {
		goto K
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = B
K:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bx != 0 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = C
M:
	by = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if by != 0 {
		goto O
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = D
O:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bz != 0 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bA != 0 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
S:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bB != 0 {
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
U:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bC != 0 {
		goto W
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
W:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bD != 0 {
		goto Y
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bE != 0 {
		goto aa
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bF != 0 {
		goto ac
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bG != 0 {
		goto ae
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bH != 0 {
		goto ag
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bI != 0 {
		goto ai
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if bJ != 0 {
		goto ak
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = P
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bK != 0 {
		goto am
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Q
am:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bL != 0 {
		goto ao
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bM != 0 {
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = S
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bN != 0 {
		goto as
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = T
as:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bO != 0 {
		goto au
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = U
au:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if bP != 0 {
		goto aw
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = V
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bQ != 0 {
		goto ay
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = W
ay:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if bR != 0 {
		goto aA
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = X
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bS != 0 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = Y
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if bT != 0 {
		goto aE
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = Z
aE:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bU != 0 {
		goto aG
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aY + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aa
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if bV != 0 {
		goto aI
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ab
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bW != 0 {
		goto aK
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+136))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ac
aK:
	if 0 < l2 {
		goto c
	}
	a1 = (1 - l2) & 3
	if a1 == 0 {
		af = l2
		goto aM
	}
	a2 = a1
	ad = l2
	ae = b + 240 + l2<<2
aN:
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX == 0 {
		f = ad
		goto b
	}
	a3 = ad + 1
	a4 = a2 + -1
	if a4 != 0 {
		a2 = a4
		ad = a3
		ae = ae + 4
		goto aN
	}
	af = a3
aM:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = af
	e = b + 240 + af<<2
aO:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if bY == 0 {
		f = d
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bZ != 0 {
		goto aP
	}
	f = d + 1
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l
	goto g
r:
	bo = m.G1
	bp = Fn7691(m, l3, b+96, b+240, l2, g, bo+69320, 1)
	a = m.M
	if bp < 0 {
		goto a
	}
	goto x
w:
	u = *(*int32)(unsafe.Add(a, uint32(al+q)))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
aR:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b+240+bn<<2))) = u
	goto h
v:
	t = *(*int32)(unsafe.Add(a, uint32(al+q)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	goto h
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if b2 != 0 {
		goto o
	}
	a6 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, a6+107563, b+48)
	a = m.M
	goto a
aP:
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b0 == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if b1 == 0 {
		goto n
	}
	a5 = d + 4
	if a5 != 1 {
		d = a5
		e = e + 16
		goto aO
	}
	goto c
	goto c
}
func Fn8313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ak, bL, G, al, T, am, U, an, bM, bN, V, ao, W, ap int32
	var H, bO, bP, bQ, bR, bS, aq, X, Y, ar, bT, as, at, Z, r, s int32
	var bU, bV, bW, bX, au, x, aa, c, av, bY, bZ, aw, ax, I, b0, ay int32
	var az, aA, aB, f, ab, e, g, b1, b2, aC, b3, ac, aD, ad, aE, ae int32
	var aF, af, aG, aH, b4, b5, b6, aI, aJ, aK, b7, ag, b8, y, aL, aM int32
	var b9, ca, cb, aN, k, cc, cd, ah, ai, aO, aP, aQ, aR, z, aS, t int32
	var aT, i, aU, aV, aW, aX, aY, aZ, ce, a0, a1, J, cf, cg, ch, a2 int32
	var a3, a4, a5, d, l, a6, a7, a8, ci, aj, cj, ck, a9, ba, bb, cl int32
	var cm, bc, cn, co, cp, u, bd, cq, cr, K, be, bf, bg, bh, bi, bj int32
	var cs, ct, bk, L, bl, cu, bm, cv, cw, cx, bn, N, bo, bp, n, o int32
	var j, h, p, bq, br, bs, bt, bu, bv, A, B, C, bw, v, w, D int32
	var bx, by, bz, bA, q, O, bB, bC, P, bD, bE, E, Q, cy, cz, cA int32
	var R, bF, bG, S, bH, bI, bJ, F int32
	var cB int64
	_, _ = bQ, cA
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cB = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto r
	}
	al = l1 + l2<<2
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
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 56310
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27185
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, H+122245, b)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bJ = m.G1
	Fn8000(m, bJ+56270, 2617, bJ+3548)
	a = m.M
	F = 0
h:
	m.G0 = b + 80
	return F
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 56310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27185
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+122245, b+32)
	a = m.M
	goto f
L:
	E = r + 2
	goto c
M:
	E = r + 3
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = 0
	c = m.Env.PyList_New(m, aa)
	a = m.M
	if c == aa {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bY = m.G28
	if av == bY {
		goto O
	}
	bZ = m.G29
	if av != bZ {
		goto P
	}
O:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		ax = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
	ax = 0
Q:
	aB = 0
	f = x
	ab = ax
R:
	e = 0
	g = aB
a:
	if ab != 0 {
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = m.G28
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1 != b2 {
		goto T
	}
	if aC <= g {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b3+g<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aD < 1073741824 {
		ae = ac
		aF = aD
		goto t
	}
	af = ac
u:
	d = af
	l = g + 1
U:
	if e == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a8 = 2620
	ci = m.Env.PyObject_Size(m, d)
	a = m.M
	switch ci + 1 {
	case 0:
		n = c
		o = d
		j = f
		h = 0
		p = a8
		goto b
	default:
	case 2:
		goto V
	}
W:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G28
	if cs != ct {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= L {
		goto v
	}
	if L <= bk>>1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L + 1
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cu+L<<2))) = d
	e = d
	g = l
	goto a
w:
	aq = (2 - l2) & 3
	if aq == 0 {
		Z = l2
		goto Z
	}
	X = l2
	Y = b + 72 + l2<<2
	ar = aq
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bT == 0 {
		E = X
		goto c
	}
	as = X + 1
	at = ar + -1
	if at != 0 {
		X = as
		Y = Y + 4
		ar = at
		goto aa
	}
	Z = as
Z:
	if uint32(l2+1) < 3 {
		goto i
	}
	r = Z
	s = b + 72 + Z<<2
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if bU == 0 {
		E = r
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bV != 0 {
		goto ac
	}
	E = r + 1
	goto c
I:
	bR = m.G1
	bS = Fn8137(m, l3, al, b+56, b+72, l2, G, bR+56310)
	a = m.M
	if bS < 0 {
		goto f
	}
	goto w
r:
	if l2 != 2 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto i
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	bM = m.G1
	bN = Fn8137(m, l3, al, b+56, b+72, l2, G, bM+56310)
	a = m.M
	if bN < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto s
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bW == 0 {
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bX == 0 {
		goto M
	}
	au = r + 4
	if au != 2 {
		r = au
		s = s + 16
		goto ab
	}
	goto i
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		F = q
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		F = q
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		F = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = q
	goto h
n:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto x
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if v == 0 {
		q = w
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		q = w
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		q = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	goto d
e:
	bw = m.G1
	Fn8000(m, bw+56270, C, bw+3548)
	a = m.M
	v = A
	w = 0
	D = B
	goto n
y:
	A = bu
	B = c
	C = bv
	goto e
b:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	A = o
	B = n
	C = p
	goto e
N:
	aA = m.G1
	Fn8000(m, aA+56270, 2618, aA+3548)
	a = m.M
	q = aa
	goto d
P:
	I = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if I == 0 {
		bu = 0
		bv = 2619
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if ay != 0 {
		aB = -1
		f = I
		ab = ay
		goto R
	}
	az = 0
	n = c
	o = az
	j = I
	h = az
	p = 2619
	goto b
p:
	bu = e
	bv = 2624
	goto y
A:
	n = a2
	o = e
	j = a3
	h = a4
	p = a5
	goto b
j:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aK = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[240])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[241])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ag, b8)
	a = m.M
	if y == 0 {
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		k = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	k = y
C:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = m.G27
	if cc == cd {
		goto ai
	}
	z = k
	aS = -2147483647
	t = 0
	aT = b + 60
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	i = Fn7993(m, z, aT, aS)
	a = m.M
	if t == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if i == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	ce = m.Env.PyObject_Size(m, i)
	a = m.M
	switch ce + 1 {
	case 0:
		A = e
		B = i
		C = 2625
		goto e
	default:
	case 2:
		goto ak
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J != 0 {
		goto al
	}
	A = e
	B = i
	C = 2627
	goto e
S:
	aG = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aG != 0 {
		d = aG
		l = g
		goto U
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto j
	}
	b4 = m.G18
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn8024(m, aH, b5)
	a = m.M
	if b6 != 0 {
		goto am
	}
	a2 = c
	a3 = f
	a4 = 0
	a5 = 2619
	goto A
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
	af = ae
	goto u
T:
	if aC <= g {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+16+g<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		af = ad
		goto u
	}
	ae = ad
	aF = aE
	goto t
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ah:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto an
	}
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aM, ca)
	a = m.M
	if cb == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aN = Fn8003(m, ag)
	a = m.M
	if aN == 0 {
		goto p
	}
	k = aN
	goto C
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	z = ah
	aS = 2
	t = ai
	aT = b + 56
	goto aj
ak:
	a0 = 0
	a1 = Fn8131(m, i, a0, a0)
	a = m.M
	if a1 != 0 {
		v = e
		w = a1
		D = i
		goto n
	}
	A = e
	B = i
	C = 2626
	goto e
al:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[242])))
	ch = m.Env.PyDict_SetItem(m, J, cg, i)
	a = m.M
	if !(ch <= -1) {
		v = e
		w = J
		D = i
		goto n
	}
	a2 = i
	a3 = J
	a4 = 0
	a5 = 2627
	goto A
V:
	aj = 0
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[242])))
	a9 = m.Env.PySequence_Contains(m, d, ck)
	a = m.M
	if a9 < aj {
		n = c
		o = d
		j = f
		h = aj
		p = a8
		goto b
	}
	if a9 != 1 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = m.G9
	cm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[242])))
	if bb == cl {
		goto ar
	}
	cn = m.G33
	if bb != cn {
		goto as
	}
ar:
	co = Fn8158(m, d, bc)
	a = m.M
	u = co
at:
	bd = 2621
	if u != 0 {
		goto au
	}
	n = c
	o = d
	j = f
	h = c
	p = bd
	goto b
as:
	cp = m.Env.PyObject_GetItem(m, d, bc)
	a = m.M
	u = cp
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cr, b+56, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if K == 0 {
		n = c
		o = d
		j = f
		h = aj
		p = bd
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		e = d
		g = l
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		e = d
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = d
	g = l
	goto a
X:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bn = 0
	N = m.Env.PyObject_VectorcallMethod(m, cx, b+56, int32(-2147483646), bn)
	a = m.M
	if N != 0 {
		goto av
	}
	n = c
	o = d
	j = f
	h = bn
	p = 2623
	goto b
v:
	bm = 0
	cv = m.Env.PyList_Append(m, c, d)
	a = m.M
	if bm <= cv {
		e = d
		g = l
		goto a
	}
	n = c
	o = d
	j = f
	h = bm
	p = 2623
	goto b
av:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		e = d
		g = l
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		e = d
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = d
	g = l
	goto a
}
func Fn9062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, aj, bN, G, ak, R, al, S, am, bO, bP, T, an, U, ao int32
	var H, bQ, bR, bS, bT, bU, ap, V, W, aq, bV, ar, as, X, t, u int32
	var bW, bX, bY, bZ, at, b0, au, k, g, b1, av, b2, b3, i, aw, ax int32
	var I, ay, az, aA, aB, aC, b4, Y, b5, w, aD, aE, b6, b7, b8, aF int32
	var aG, aH, h, b9, aI, ca, aJ, cb, cc, c, aK, aL, aM, J, cd, ce int32
	var d, aN, aO, aP, aQ, aR, Z, cf, cg, l, aS, ch, ci, j, aT, aU int32
	var aV, aW, aX, aY, aa, aZ, a0, cj, ck, e, a1, a2, ab, a3, ac, cl int32
	var cm, n, a4, cn, co, x, a5, a6, a7, a8, a9, ba, cp, cq, ad, ae int32
	var bb, bc, bd, be, bf, v, bg, y, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, af, ag, K, z, ah, bq, br, ai, A, B, C, D, bs, bt, o int32
	var p, q, r, bu, bv, bw, bx, by, bz, bA, bB, f, bC, s, L, bD int32
	var bE, N, bF, bG, E, O, cr, cs, ct, P, bH, bI, Q, bJ, bK, bL int32
	var F int32
	var cu int64
	_, _ = bS, ct
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	cu = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto o
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto p
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27185
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, H+122245, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bL = m.G1
	Fn8890(m, bL+98754, 1888, bL+2197)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27185
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+122245, b+32)
	a = m.M
	goto c
N:
	E = t + 2
	goto b
O:
	E = t + 3
	goto b
f:
	b0 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[247])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if av == 0 {
		goto P
	}
	b2 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, au)
	a = m.M
	i = b2
Q:
	aw = 1889
	if i == 0 {
		f = aw
		goto a
	}
	ax = m.Env.PyObject_IsInstance(m, k, i)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax == -1 {
		goto R
	}
	if 1073741823 < I {
		goto q
	}
	ay = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ax != 0 {
		goto S
	}
	az = m.G21
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		s = az
		goto h
	}
	aB = m.G21
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	s = aB
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		F = s
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		F = s
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		F = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = s
	goto e
r:
	ap = (2 - l2) & 3
	if ap == 0 {
		X = l2
		goto T
	}
	V = l2
	W = b + 56 + l2<<2
	aq = ap
U:
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if bV == 0 {
		E = V
		goto b
	}
	ar = V + 1
	as = aq + -1
	if as != 0 {
		V = ar
		W = W + 4
		aq = as
		goto U
	}
	X = ar
T:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = X
	u = b + 56 + X<<2
V:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if bW == 0 {
		E = t
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bX != 0 {
		goto W
	}
	E = t + 1
	goto b
K:
	bT = m.G1
	bU = Fn8994(m, l3, ak, b+64, b+56, l2, G, bT+99132)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bO = m.G1
	bP = Fn8994(m, l3, ak, b+64, b+56, l2, G, bO+99132)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto p
W:
	bY = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bY == 0 {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bZ == 0 {
		goto O
	}
	at = t + 4
	if at != 2 {
		t = at
		u = u + 16
		goto V
	}
	goto f
P:
	b3 = m.Env.PyObject_GetAttr(m, g, au)
	a = m.M
	i = b3
	goto Q
a:
	bC = m.G1
	Fn8890(m, bC+98754, f, bC+2197)
	a = m.M
	s = 0
	goto h
s:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	f = bB
	goto a
j:
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[248])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aJ == 0 {
		goto ab
	}
	cb = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, h, aI)
	a = m.M
	c = cb
ac:
	if c != 0 {
		goto ad
	}
	af = h
	ag = 1893
t:
	K = af
	z = 0
	ah = ag
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	ai = 0
	if c == ai {
		o = z
		p = z
		q = ai
		r = ah
		goto k
	}
	A = z
	B = z
	C = ai
	D = ah
v:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		o = A
		p = B
		q = C
		r = D
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		o = A
		p = B
		q = C
		r = D
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = A
	p = B
	q = C
	r = D
k:
	if o == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if p == 0 {
		f = r
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		f = r
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		f = r
		goto a
	}
	bA = p
	bB = r
	goto s
R:
	if 1073741823 < I {
		f = aw
		goto a
	}
	aG = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 1889
	if aG != 0 {
		f = aH
		goto a
	}
	bA = i
	bB = aH
	goto s
S:
	aC = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[249])))
	Y = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[250])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Y, b5)
	a = m.M
	if w == 0 {
		goto af
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		h = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
	h = w
	goto j
af:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto w
	}
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aE, b7)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	f = 1893
	goto a
w:
	aF = Fn8893(m, Y)
	a = m.M
	if aF != 0 {
		h = aF
		goto j
	}
	f = 1893
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	cc = m.Env.PyObject_GetAttr(m, h, aI)
	a = m.M
	c = cc
	goto ac
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
ah:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483647), J)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aP = 1894
	if d == 0 {
		aQ = 0
		A = aQ
		B = J
		C = aQ
		D = aP
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Z = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	l = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[254])))
	if l == 0 {
		aa = d
		goto aj
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aS + 1
ak:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[255])))
	j = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), l)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if j != 0 {
		goto al
	}
	aa = 0
aj:
	A = aa
	B = J
	C = aa
	D = aP
	goto v
al:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ + 1
am:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	e = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	ab = 1895
	if e == 0 {
		af = j
		ag = ab
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	n = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[254])))
	if n == 0 {
		K = j
		z = e
		ah = ab
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
ao:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[255])))
	x = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483646), n)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if x == 0 {
		af = j
		ag = ab
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G27
	if cp == cq {
		goto ap
	}
	bf = b + 68
	v = 0
	bg = -2147483646
	y = c
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bh = Fn8876(m, y, bf, bg)
	a = m.M
	if v == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if bh != 0 {
		s = bh
		goto h
	}
	f = 1893
	goto a
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb + 1
ar:
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc + 1
as:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bf = b + 64
	v = ae
	bg = 3
	y = ad
	goto aq
}
func Fn10258(m *base.Module) int32 {
	a := m.M
	var ak, b, D, c, u, al, am, an, ao, ap, E, v, aq, ar, as, at int32
	var au, F, w, av, aw, ax, ay, az, G, k, aA, aB, aC, aD, aE, aF int32
	var aG, aH, H, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, I, i, aV, aW, aX, aY, aZ, J, a0, a1, a2, a3, K, l, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, L, q, bc, bd, be, bf, bg, bh, bi int32
	var N, r, bj, bk, bl, bm, bn, bo, O, s, bp, bq, br, bs, bt, bu int32
	var P, x, bv, bw, bx, by, bz, Q, n, bA, bB, bC, bD, bE, bF, bG int32
	var R, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, S, j, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var T, o, b9, ca, cb, U, cc, cd, ce, cf, V, e, cg, ch, ci, cj int32
	var ck, W, cl, cm, cn, co, cp, X, cq, cr, cs, ct, Y, y, cu, cv int32
	var cw, cx, cy, Z, t, cz, cA, cB, cC, cD, cE, aa, g, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ab, z, cS, cT, cU, cV int32
	var cW, ac, h, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ad int32
	var p, c9, da, db, dc, dd, de, df, dg, ae, af, ag, B, ah, C, ai int32
	var aj, A int32
	var dh, di, dj, dk int64
	ak = m.G0
	b = ak - 160
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = D
		goto b
	}
	u = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[258])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[259])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260])))
	E = Fn10280(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[261]))) = E
	if E == 0 {
		goto a
	}
	v = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[258])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[259])))
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[264])))
	F = Fn10280(m, b+88, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[265]))) = F
	if F == 0 {
		goto a
	}
	w = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[258])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[259])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[268])))
	G = Fn10280(m, b+84, b+96, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[269]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	dh = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dh
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[258])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[276])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277])))
	H = Fn10280(m, b+80, b+96, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	di = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = di
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288])))
	I = Fn10280(m, b+76, b+96, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	K = Fn10280(m, b+72, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298]))) = K
	if K == 0 {
		goto a
	}
	l = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258])))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300])))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[301])))
	L = Fn10280(m, b+68, b+96, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302]))) = L
	if L == 0 {
		goto a
	}
	q = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[306])))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[307])))
	N = Fn10280(m, b+64, b+96, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[308]))) = N
	if N == 0 {
		goto a
	}
	r = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[258])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[276])))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[310])))
	O = Fn10280(m, b+60, b+96, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[311]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[258])))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[314])))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[315])))
	P = Fn10280(m, b+56, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[316]))) = P
	if P == 0 {
		goto a
	}
	x = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[258])))
	by = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[318])))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[319])))
	Q = Fn10280(m, b+52, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[320]))) = Q
	if Q == 0 {
		goto a
	}
	n = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	dj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dj
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[258])))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[276])))
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[325])))
	R = Fn10280(m, b+48, b+96, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[326]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	S = Fn10280(m, b+44, b+96, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[345])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[346])))
	T = Fn10280(m, b+40, b+96, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[347]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[349])))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[350])))
	V = Fn10280(m, b+36, b+96, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[351]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	dk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dk
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[360])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[361])))
	Y = Fn10280(m, b+32, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[362]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[258])))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[318])))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[364])))
	Z = Fn10280(m, b+28, b+96, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[365]))) = Z
	if Z == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[258])))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[276])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[368])))
	aa = Fn10280(m, b+24, b+96, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[369]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[375])))
	ab = Fn10280(m, b+20, b+96, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258])))
	cV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[318])))
	cW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[378])))
	ac = Fn10280(m, b+16, b+96, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[379]))) = ac
	if ac == 0 {
		goto a
	}
	h = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[384])))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[385])))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	ad = Fn10280(m, b+12, b+96, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[387]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[258])))
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[391])))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[392])))
	ae = Fn10280(m, b+8, b+96, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[393]))) = ae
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
	B = 0
	if ag == B {
		aj = B
		goto c
	}
	A = B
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
		A = D
		goto b
	}
	C = -1
	ai = ah + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		A = C
		goto b
	}
	aj = C
	goto c
}
func Fn10577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bR, b, bS, X, Y, au, bT, bU, q, B, bV, bW, bX, C, av int32
	var g, aw, ax, bY, bZ, v, ay, az, D, E, b0, b1, b2, aA, aB, F int32
	var y, b3, aC, aD, aE, aF, G, b4, aG, aH, b5, Z, aI, aa, b6, H int32
	var i, aJ, I, r, J, aK, aL, b7, K, aM, L, N, O, b8, aN, b9 int32
	var aO, ca, aP, cb, ab, ac, ad, ae, aQ, cc, aR, aS, cd, aT, h, aU int32
	var af, aV, aW, ag, aX, aY, aZ, a0, ce, s, cf, cg, ch, f, a1, a2 int32
	var a3, ci, a4, cj, a5, ck, cl, k, P, a6, cm, a7, cn, a8, co, cp int32
	var c, a9, ba, ah, cq, bb, bc, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, Q, cC, R, ai, bd, d, be, cD, aj, cE, z, bf, bg, cF int32
	var cG, cH, bh, t, bi, bj, e, bk, bl, ak, cI, bm, bn, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, S, cU, T, al, bo, j, am, cV int32
	var cW, cX, bp, bq, br, cY, U, cZ, c0, c1, an, ao, ap, V, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, aq, ar, as, l, n, o, p, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, w, bL, x, bM, bN, u, W, bO int32
	var bP, bQ, A int32
	var c2 int64
	_, _, _ = bX, b2, b5
	at = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bS = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == at {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto a
	}
	if X == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 122704
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, E+122245, b)
	a = m.M
a:
	bQ = m.G1
	Fn10462(m, bQ+95930, 70, bQ+1578)
	a = m.M
	A = 0
d:
	m.G0 = b + 96
	return A
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		A = u
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		A = u
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		A = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = u
	goto d
f:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		u = x
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		u = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	u = x
	goto e
b:
	bL = m.G1
	Fn10462(m, bL+95930, w, bL+1578)
	a = m.M
	x = 0
	goto f
p:
	w = 74
	goto b
c:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if l == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if n == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if o == 0 {
		w = p
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		w = p
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		w = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = p
	goto b
i:
	l = aq
	n = 0
	o = ar
	p = as
	goto c
s:
	aq = d
	ar = P
	as = 75
	goto i
J:
	bA = m.G1
	Fn10462(m, bA+95930, 71, bA+1578)
	a = m.M
	u = 0
	goto e
K:
	F = D
	y = b + 79
L:
	b3 = m.G1
	aC = 100
	aD = base.I32_div_s(F, aC)
	aE = F - aD*aC
	aF = aE >> 31
	G = aE ^ aF - aF
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3+691488+G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(y+-3))) = uint16(b4)
	aG = y + -2
	if 198 < uint32(F+99) {
		F = aD
		y = aG
		goto L
	}
	aH = y + -3
	b5 = base.B2i32(uint32(G) < 10)
	if uint32(G) < 10 {
		goto M
	}
	Z = aH
N:
	aI = b + 78 - Z
	if -1 < D {
		H = Z
		i = aI
		goto O
	}
	if uint32(G) < 10 {
		goto P
	}
	aa = y + -4
Q:
	b6 = 45
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b6)
	H = aa
	i = aI + 1
O:
	if i == 1 {
		goto R
	}
	aJ = 0
	if aJ < i {
		goto S
	}
	I = aJ
T:
	r = m.Env.PyUnicode_New(m, I, int32(127))
	a = m.M
	if r == 0 {
		goto p
	}
	J = I - i
	aK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aK&32 == 0 {
		goto U
	}
	if aK&64 != 0 {
		goto V
	}
	aL = 28
W:
	K = r + aL
X:
	if J < 1 {
		goto t
	}
	if J == 0 {
		goto t
	}
	base.MemoryFill(m, K, int32(32), J)
t:
	if i < 1 {
		h = r
		goto j
	}
	aM = i & 3
	if uint32(i) < 4 {
		ac = 0
		goto Y
	}
	L = 0
Z:
	N = K + J + L
	O = H + L
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(b8)
	aN = 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+aN))))
	*(*uint8)(unsafe.Add(a, uint32(N+aN))) = uint8(b9)
	aO = 2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O+aO))))
	*(*uint8)(unsafe.Add(a, uint32(N+aO))) = uint8(ca)
	aP = 3
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O+aP))))
	*(*uint8)(unsafe.Add(a, uint32(N+aP))) = uint8(cb)
	ab = L + 4
	if i&2147483644 != ab {
		L = ab
		goto Z
	}
	if aM == 0 {
		h = r
		goto j
	}
	ac = ab
Y:
	ad = K + (ac + I - i)
	ae = H + ac
	aQ = aM
aa:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cc)
	aR = 1
	aS = aQ + -1
	if aS != 0 {
		ad = ad + aR
		ae = ae + aR
		aQ = aS
		goto aa
	}
	h = r
j:
	if D != 1 {
		goto ab
	}
	aU = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[397])))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= aV {
		s = af
		goto u
	}
	aY = aU + 1001100
	aZ = aV
	a0 = af
ac:
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = ce
u:
	cf = m.G5
	if s != cf {
		f = s
		goto ad
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[398])))
	f = ch
ad:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a1 + 1
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	ci = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[399])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a5 == 0 {
		goto af
	}
	ck = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	k = ck
ag:
	P = 0
	if k != 0 {
		goto ah
	}
	a6 = 0
	l = a6
	n = a6
	o = P
	p = 74
	goto c
ai:
	if q == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
k:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
aj:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	v = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if v == 0 {
		goto J
	}
	D = m.Env.PyObject_Size(m, v)
	a = m.M
	if D != -1 {
		goto K
	}
	w = 72
	goto b
n:
	if l2 != 1 {
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	g = C
	goto k
o:
	bT = m.G1
	bU = Fn10563(m, l3, l1+l2<<2, b+64, b+60, l2, X, bT+96386)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bU < 0 {
		goto ai
	}
	if l2 != 0 {
		g = q
		goto k
	}
	if q != 0 {
		g = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122704
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+122245, b+32)
	a = m.M
	goto a
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto o
M:
	Z = aG
	goto N
P:
	aa = aH
	goto Q
R:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aT = m.Env.PyUnicode_FromOrdinal(m, cd)
	a = m.M
	if aT == 0 {
		goto p
	}
	h = aT
	goto j
S:
	I = i
	goto T
U:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	K = b7
	goto X
V:
	aL = 20
	goto W
ab:
	aW = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[396])))
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aX {
		s = ag
		goto u
	}
	aY = aW + 1001696
	aZ = aX
	a0 = ag
	goto ac
af:
	cl = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	k = cl
	goto ag
ah:
	cm = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[400])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a8 == 0 {
		goto am
	}
	co = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	c = co
an:
	if c != 0 {
		goto ao
	}
	aq = k
	ar = P
	as = 74
	goto i
am:
	cp = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	c = cp
	goto an
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G26
	if ah != cq {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb <= 1073741823 {
		goto aq
	}
	d = c
l:
	be = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[401])))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[402])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if z == 0 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		t = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	t = z
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = 75
	e = Fn10468(m, t, b+68, -2147483647, bi)
	a = m.M
	if e != 0 {
		goto as
	}
	l = d
	n = t
	o = 0
	p = bj
	goto c
z:
	if 1073741823 < ai {
		d = R
		goto l
	}
	bd = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		d = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = R
	goto l
ap:
	cr = m.G24
	if ah != cr {
		goto at
	}
	cs = m.G24
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = cu
A:
	if Q != 0 {
		goto au
	}
	l = 0
	n = c
	o = P
	p = 74
	goto c
aq:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	R = c
	ai = bc
	goto z
at:
	cv = m.G25
	if ah == cv {
		cw = m.G25
		cx = *(*int32)(unsafe.Add(a, uint32(cw)+44))
		cy = m.T0[cx].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		Q = cy
		goto A
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[403])))
	cB = m.Env.PyObject_Format(m, c, cA)
	a = m.M
	Q = cB
	goto A
au:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	R = Q
	ai = cC
	goto z
ar:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto av
	}
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, bg, cG)
	a = m.M
	if cH == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bh = Fn10465(m, aj)
	a = m.M
	if bh == 0 {
		goto s
	}
	t = bh
	goto y
as:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cI = m.G26
	if ak != cI {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm <= 1073741823 {
		goto ax
	}
	j = e
m:
	am = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	U = 7
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = 25
	ao = 31
	ap = 2
	V = Fn10578(m, b+64, U, cY+cZ+c0+c1+23, bq<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(bq)>>(uint(ap)%32))&U|(bp<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(bp)>>(uint(ap)%32))&U)|(br<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(br)>>(uint(ap)%32))&U))
	a = m.M
	if V != 0 {
		goto ay
	}
	l = d
	n = j
	o = 0
	p = 74
	goto c
C:
	if 1073741823 < al {
		j = T
		goto m
	}
	bo = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		j = T
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = T
	goto m
aw:
	cJ = m.G24
	if ak != cJ {
		goto az
	}
	cK = m.G24
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = cM
D:
	if S == 0 {
		aq = d
		ar = e
		as = bj
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	T = S
	al = cU
	goto C
ax:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	T = e
	al = bn
	goto C
az:
	cN = m.G25
	if ak == cN {
		cO = m.G25
		cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
		cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = cQ
		goto D
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[403])))
	cT = m.Env.PyObject_Format(m, e, cS)
	a = m.M
	S = cT
	goto D
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		x = V
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		x = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = V
	goto f
}
func Fn11331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b9, b, ay, az, Z, aa, aA, ab, aB, ac, aC, ad, ca, cb, aD int32
	var cc, aE, cd, aF, ae, aG, G, aH, af, ce, H, cf, cg, ch, I, aI int32
	var aJ, J, aK, aL, K, aM, ag, ah, ai, aN, ci, aO, cj, aP, aj, L int32
	var aQ, h, i, ck, aR, p, cl, aS, cm, v, cn, aT, aU, aV, co, cp int32
	var cq, N, aW, aX, O, aY, aZ, a0, cr, c, ak, a1, a2, q, a3, a4 int32
	var cs, ct, n, a5, a6, a7, a8, a9, ba, al, cu, bb, bc, bd, cv, am int32
	var cw, A, be, bf, cx, cy, cz, cA, cB, bg, bh, bi, an, bj, bk, k int32
	var cC, cD, ao, ap, bl, bm, bn, bo, bp, o, r, bq, cE, s, br, d int32
	var bs, bt, bu, bv, bw, bx, cF, cG, by, cH, bz, cI, cJ, l, cK, j int32
	var bA, bB, cL, bC, bD, bE, bF, bG, cM, cN, bH, cO, bI, bJ, bK, bL int32
	var bM, aq, ar, as, at, bN, au, av, bO, aw, ax, bP, bQ, bR, bS, bT int32
	var bU, bV, w, x, y, z, P, Q, R, S, bW, bX, e, f, g, bY int32
	var T, U, V, B, C, D, bZ, b0, t, u, b1, b2, W, b3, b4, X int32
	var b5, b6, Y, b7, b8, E int32
	var cP, cQ int64
	_, _, _ = ch, cn, cq
	F = 0
	b9 = m.G0
	b = b9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ay = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == F {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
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
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 84287
	cn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aT = v + 6388
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 1 {
		goto P
	}
	aU = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if l2 < 1 {
		goto R
	}
	aV = v + 27185
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, v+122245, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	a0 = m.G1
	Fn11121(m, a0+84260, 682, a0+2982)
	a = m.M
	E = 0
d:
	m.G0 = b + 96
	return E
s:
	ak = 684
	if c != 0 {
		goto T
	}
	a1 = 0
	e = a1
	f = a1
	g = ak
a:
	bY = m.G1
	Fn11121(m, bY+84260, g, bY+2982)
	a = m.M
	T = e
	U = f
	V = 0
t:
	if U == 0 {
		t = T
		u = V
		goto i
	}
	B = T
	C = U
	D = V
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		t = B
		u = D
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		t = B
		u = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = B
	u = D
i:
	if t == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		E = u
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		E = u
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	E = u
	goto d
U:
	cr = m.Env.PyObject_GetAttr(m, p, aR)
	a = m.M
	c = cr
	goto s
e:
	ck = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[409])))
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aS == 0 {
		goto U
	}
	cm = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, p, aR)
	a = m.M
	c = cm
	goto s
o:
	switch l2 + -1 {
	case 0:
		ag = 0
		ah = F
		goto v
	case 1:
		aL = F
		goto w
	case 2:
		goto V
	default:
		goto M
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
p:
	ad = 0
	ca = m.G1
	cb = Fn11252(m, l3, l1+l2<<2, b+80, ad, b+64, l2, Z, ca+84287, ad)
	a = m.M
	if cb < ad {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD != 0 {
		ae = aD
		goto W
	}
	cc = m.G22
	aE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aE {
		goto X
	}
	cd = m.G22
	*(*int32)(unsafe.Add(a, uint32(cd))) = aE + 1
X:
	aF = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	ae = aF
W:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		af = aG
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aH {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aH + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	af = G
Y:
	if l2 != 0 {
		h = ae
		i = af
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ce != 0 {
		h = ae
		i = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 84287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 122704
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, H+122245, b+32)
	a = m.M
	goto f
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	goto p
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	goto q
L:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto r
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	if ag != 0 {
		aj = ag
		goto ae
	}
	ci = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aO {
		goto af
	}
	cj = m.G22
	*(*int32)(unsafe.Add(a, uint32(cj))) = aO + 1
af:
	aP = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aj = aP
ae:
	if ah != 0 {
		h = aj
		i = ah
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	h = aj
	i = L
	goto e
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	ag = K
	ah = aL
	goto v
V:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aL = J
	goto w
N:
	aT = v + 6849
	goto O
P:
	aU = 1
	goto Q
R:
	aV = v + 122704
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
aj:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q == 0 {
		goto ak
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	n = m.Env.PyObject_VectorcallMethod(m, ct, b+80, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	al = 0
	if n != 0 {
		goto an
	}
	e = al
	f = 0
	g = ak
	goto a
A:
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		e = P
		f = Q
		g = S
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	if bX != 0 {
		e = P
		f = Q
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = P
	f = Q
	g = S
	goto a
b:
	if y == 0 {
		e = w
		f = x
		g = z
		goto a
	}
	P = w
	Q = x
	R = y
	S = z
	goto A
B:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	w = bR
	x = bT
	y = bU
	z = bV
	goto b
C:
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bP
	bQ = 0
	if bP != 0 {
		w = bQ
		x = av
		y = aw
		z = ax
		goto b
	}
	bR = bQ
	bS = au
	bT = av
	bU = aw
	bV = ax
	goto B
D:
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bN <= 1073741823 {
		au = aq
		av = ar
		bO = bN
		aw = as
		ax = at
		goto C
	}
	w = 0
	x = ar
	y = as
	z = at
	goto b
m:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = m.G27
	if cC == cD {
		goto ao
	}
	bp = b + 80 | 4
	o = 0
	r = k
	bq = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	cE = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[411])))
	if s == 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
ar:
	d = m.Env.PyObject_Vectorcall(m, r, bp, bq, s)
	a = m.M
	if o == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	cF = m.G5
	if d != 0 {
		goto as
	}
	e = 0
	f = cF
	g = 687
	goto a
ak:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		e = bh
		f = bh
		g = ak
		goto a
	}
	an = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an == 0 {
		goto at
	}
	bj = 0
	au = c
	av = bj
	bO = an
	aw = bj
	ax = 684
	goto C
an:
	cu = m.G5
	if n == cu {
		goto au
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc <= 1073741823 {
		goto av
	}
	T = bb
	U = n
	V = n
	goto t
au:
	bd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[412])))
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[413])))
	cw = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cv, am, cw)
	a = m.M
	if A == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		k = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = be + 1
	k = A
	goto m
av:
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
	T = bb
	U = n
	V = n
	goto t
aw:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto G
	}
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.G5
	cA = m.Env.PyErr_GivenExceptionMatches(m, bf, cy)
	a = m.M
	if cA != 0 {
		goto ax
	}
	e = al
	f = cz
	g = 687
	goto a
G:
	cB = m.G5
	bg = Fn11124(m, am)
	a = m.M
	if bg != 0 {
		k = bg
		goto m
	}
	e = al
	f = cB
	g = 687
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
at:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bk = 0
	aq = c
	ar = bk
	as = bk
	at = 684
	goto D
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bl + 1
ay:
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bm + 1
az:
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
	bp = b + 80
	o = ap
	r = ao
	bq = 2
	goto ap
aq:
	bL = m.G5
	bM = 687
	if o != 0 {
		aq = o
		ar = bL
		as = r
		at = bM
		goto D
	}
	P = 0
	Q = bL
	R = r
	S = bM
	goto A
as:
	cG = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[409])))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bz == 0 {
		goto aA
	}
	cI = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, p, by)
	a = m.M
	l = cI
aB:
	cK = m.G5
	if l != 0 {
		goto aC
	}
	e = d
	f = cK
	g = 688
	goto a
aA:
	cJ = m.Env.PyObject_GetAttr(m, p, by)
	a = m.M
	l = cJ
	goto aB
aC:
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bA + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	cL = m.Env.PyObject_SetItem(m, l, j, d)
	a = m.M
	if cL < 0 {
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = m.G5
	if bG <= 1073741823 {
		goto aF
	}
	B = d
	C = cM
	D = d
	goto u
I:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	cO = m.G5
	if bH <= 1073741823 {
		goto aG
	}
	w = d
	x = cO
	y = j
	z = 688
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(d))) = bG + 1
	cN = m.G5
	B = d
	C = cN
	D = d
	goto u
aG:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	bJ = 688
	bK = m.G5
	if bI != 0 {
		w = d
		x = bK
		y = j
		z = bJ
		goto b
	}
	bR = d
	bS = l
	bT = bK
	bU = j
	bV = bJ
	goto B
}
