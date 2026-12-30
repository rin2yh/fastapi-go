//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p78"
	"unsafe"
)

func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, B, b, C, l, n, p, D, E, d, g, F, G, H, h, q int32
	var c, I, r, J, s, K, i, L, N, O, t, u, P, e, j, v int32
	var w, x, f, y, z, A, k int32
	var Q int64
	_, _ = H, O
	o = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	C = m.G1
	Q = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 98896
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, i+98279, b)
	a = m.M
a:
	A = m.G1
	Fn941(m, A+84554, 144, A+825)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	j = m.Env.PyObject_Repr(m, e)
	a = m.M
	if j == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = j
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = f
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	P = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = P
	goto g
l:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if s == 0 {
		goto k
	}
	K = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = K
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto b
f:
	D = m.G1
	E = Fn1073(m, l3, l1+l2<<2, b+64, b+76, l2, l, D+85637)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn917(m, e)
	a = m.M
	x = m.G1
	Fn941(m, x+84554, 145, x+825)
	a = m.M
	f = 0
	goto d
}
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, cY, b, cZ, ai, aj, aG, ak, c0, c1, p, R, c2, c3, c4, S int32
	var aH, c, aI, aJ, c5, c6, T, aK, aL, U, c7, c8, c9, aM, aN, aO int32
	var aP, aQ, aR, da, db, V, aS, aT, aU, aV, aW, dc, aX, dd, aY, de int32
	var df, z, dg, dh, W, aZ, a0, a1, a2, a3, a4, a5, di, al, dj, D int32
	var a6, a7, dk, dl, dm, a8, g, dn, a9, do, ba, dp, dq, h, bb, bc int32
	var dr, ds, am, an, bd, be, bf, bg, bh, E, A, bi, ao, q, bj, bk int32
	var bl, bm, dt, bn, du, bo, dv, dw, bp, bq, br, bs, dx, ap, dy, F int32
	var bt, bu, dz, dA, dB, bv, i, dC, bw, dD, bx, dE, dF, j, by, bz int32
	var bA, dG, dH, aq, ar, bB, bC, bD, bE, bF, G, B, bG, as, r, bH int32
	var bI, bJ, bK, dI, bL, dJ, bM, dK, dL, bN, bO, bP, bQ, dM, at, dN int32
	var H, bR, bS, dO, dP, dQ, bT, k, dR, bU, dS, bV, dT, dU, e, bW int32
	var bX, dV, bY, dW, bZ, dX, dY, f, b0, dZ, b1, d0, b2, d1, d2, l int32
	var d3, d4, X, I, b3, b4, b5, b6, d5, b7, au, d6, b8, J, s, K int32
	var b9, ca, cb, Y, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var av, d7, d8, n, d9, co, ea, cp, eb, ec, o, Z, cq, ed, ee, aw int32
	var ax, cr, cs, ct, cu, ay, L, cv, cw, aa, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, ab, ac, cG, cH, cI, cJ, cK, cL, az, aA, ad, aB, aC int32
	var cM, cN, t, u, v, w, cO, cP, N, O, P, ae, af, ag, cQ, cR int32
	var x, y, cS, cT, aD, aE, d, cU, C, ah, cV, cW, cX, Q int32
	var ef int64
	_, _ = c4, c9
	aF = 0
	cY = m.G0
	b = cY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	cZ = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	if l3 == aF {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 36624
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 98896
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, U+98279, b)
	a = m.M
b:
	cX = m.G1
	Fn1958(m, cX+36590, 641, cX+1003)
	a = m.M
	Q = 0
c:
	m.G0 = b + 80
	return Q
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		Q = C
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		Q = C
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		Q = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = C
	goto c
a:
	cU = m.G1
	Fn1958(m, cU+36590, d, cU+1003)
	a = m.M
	C = 0
	goto e
X:
	aO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
Y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	V = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483647), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if V != 0 {
		goto Z
	}
	d = 649
	goto a
aa:
	if p == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
f:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ab:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, c6, b+64, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if T != 0 {
		goto X
	}
	d = 648
	goto a
l:
	if l2 != 1 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	c = S
	goto f
m:
	ak = 0
	c0 = m.G1
	c1 = Fn2256(m, l3, l1+l2<<2, b+64, ak, b+60, l2, ai, c0+36624, ak)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c1 < ak {
		goto aa
	}
	if l2 != 0 {
		c = p
		goto f
	}
	if p != 0 {
		c = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 36624
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 98896
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, R+98279, b+32)
	a = m.M
	goto b
V:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto m
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ae:
	dc = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[5])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if aY == 0 {
		goto af
	}
	de = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	z = de
ag:
	if z != 0 {
		goto ah
	}
	cI = 650
	cJ = c
	cK = 0
ai:
	cL = 0
	az = cL
	aA = cI
	ad = cJ
	aB = cK
	aC = cL
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cM {
		goto r
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cN
	if cN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	if aB == 0 {
		N = az
		O = aA
		P = aC
		goto g
	}
	t = az
	u = aA
	v = aB
	w = aC
d:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		N = t
		O = u
		P = w
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		N = t
		O = u
		P = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	N = t
	O = u
	P = w
g:
	if P == 0 {
		x = N
		y = O
		goto h
	}
	ae = N
	af = O
	ag = P
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		x = ae
		y = af
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		x = ae
		y = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	x = ae
	y = af
h:
	if x == 0 {
		d = y
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		d = y
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		d = y
		goto a
	}
	aD = x
	aE = y
s:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = aE
	goto a
af:
	df = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	z = df
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, dh, b+64, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if W == 0 {
		d = 650
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	a5 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7])))
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	dj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, di, al, dj)
	a = m.M
	if D == 0 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		g = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
	g = D
w:
	dn = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[9])))
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if ba == 0 {
		goto am
	}
	dp = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, g, a9)
	a = m.M
	h = dp
an:
	if h != 0 {
		goto ao
	}
	cI = 652
	cJ = g
	cK = 0
	goto ai
al:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto x
	}
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, a7, dl)
	a = m.M
	if dm != 0 {
		goto ap
	}
	d = 652
	goto a
x:
	a8 = Fn1978(m, al)
	a = m.M
	if a8 != 0 {
		g = a8
		goto w
	}
	d = 652
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
am:
	dq = m.Env.PyObject_GetAttr(m, g, a9)
	a = m.M
	h = dq
	goto an
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = m.G43
	if dr == ds {
		goto aq
	}
	bh = b + 68
	E = h
	A = 0
	bi = -2147483648
ar:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	q = Fn1968(m, E, bh, bi, ao)
	a = m.M
	if A == ao {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if q != 0 {
		goto as
	}
	d = 652
	goto a
aq:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
at:
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
au:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	bh = b + 64
	E = am
	A = an
	bi = 1
	goto ar
as:
	dt = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[10])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bo == 0 {
		goto av
	}
	dv = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, q)
	a = m.M
	bp = dv
aw:
	if 0 <= bp {
		goto ax
	}
	ab = q
	ac = 652
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cG {
		d = ac
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cH
	if cH == 0 {
		aD = ab
		aE = ac
		goto s
	}
	d = ac
	goto a
av:
	dw = m.Env.PyObject_SetAttr(m, c, bn, q)
	a = m.M
	bp = dw
	goto aw
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	bs = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[7])))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[11])))
	dy = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dx, ap, dy)
	a = m.M
	if F == 0 {
		goto az
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		i = F
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bt + 1
	i = F
C:
	dC = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[12])))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bx == 0 {
		goto aA
	}
	dE = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, i, bw)
	a = m.M
	j = dE
aB:
	if j != 0 {
		goto aC
	}
	by = 0
	t = by
	u = 653
	v = i
	w = by
	goto d
az:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto D
	}
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bu, dA)
	a = m.M
	if dB != 0 {
		goto aD
	}
	d = 653
	goto a
D:
	bv = Fn1978(m, ap)
	a = m.M
	if bv != 0 {
		i = bv
		goto C
	}
	d = 653
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aA:
	dF = m.Env.PyObject_GetAttr(m, i, bw)
	a = m.M
	j = dF
	goto aB
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dH = m.G43
	if dG == dH {
		goto aE
	}
	bF = b + 68
	G = j
	B = 0
	bG = -2147483648
aF:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	r = Fn1968(m, G, bF, bG, as)
	a = m.M
	if B == as {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto F
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if r != 0 {
		goto aG
	}
	d = 653
	goto a
aE:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bB {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB + 1
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bC {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC + 1
aI:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto G
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bF = b + 64
	G = aq
	B = ar
	bG = 1
	goto aF
aG:
	dI = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[13])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dJ)+76))
	if bM == 0 {
		goto aJ
	}
	dK = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, c, bL, r)
	a = m.M
	bN = dK
aK:
	if 0 <= bN {
		goto aL
	}
	ab = r
	ac = 653
	goto ay
aJ:
	dL = m.Env.PyObject_SetAttr(m, c, bL, r)
	a = m.M
	bN = dL
	goto aK
aL:
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bO {
		goto H
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bP
	if bP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bQ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[7])))
	at = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[8])))
	dN = *(*int32)(unsafe.Add(a, uint32(at)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dM, at, dN)
	a = m.M
	if H == 0 {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		k = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bR + 1
	k = H
I:
	dR = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[14])))
	dS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bV == 0 {
		goto aN
	}
	dT = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, k, bU)
	a = m.M
	e = dT
aO:
	if e != 0 {
		goto aP
	}
	ae = 0
	af = 654
	ag = k
	goto ak
aM:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto J
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bS, dP)
	a = m.M
	if dQ != 0 {
		goto aQ
	}
	d = 654
	goto a
J:
	bT = Fn1978(m, at)
	a = m.M
	if bT != 0 {
		k = bT
		goto I
	}
	d = 654
	goto a
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aN:
	dU = m.Env.PyObject_GetAttr(m, k, bU)
	a = m.M
	e = dU
	goto aO
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dV = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[15])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bZ == 0 {
		goto aR
	}
	dX = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	f = dX
aS:
	b0 = 0
	if f != 0 {
		goto aT
	}
	t = b0
	u = 655
	v = e
	w = 0
	goto d
aR:
	dY = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	f = dY
	goto aS
aT:
	dZ = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[16])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if b2 == 0 {
		goto aU
	}
	d1 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	l = d1
aV:
	if l != 0 {
		goto aW
	}
	t = b0
	u = 656
	v = e
	w = f
	goto d
aU:
	d2 = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	l = d2
	goto aV
aW:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d4 = m.G43
	if d3 != d4 {
		goto aX
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b4 + 1
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	d5 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[17])))
	if b7 == 0 {
		goto a0
	}
	J = X
	s = b7
	K = I
	b9 = b + 64
	ca = 1
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cb + 1
a2:
	Y = m.Env.PyObject_Vectorcall(m, J, b9, ca, s)
	a = m.M
	if K == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto O
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cj
	if cj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	if Y != 0 {
		goto a3
	}
	d = 654
	goto a
a4:
	t = l
	u = 654
	v = e
	w = f
	goto d
a5:
	if 1073741823 < Z {
		d = av
		goto a
	}
	cE = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	cF = 659
	if cE != 0 {
		d = cF
		goto a
	}
	aD = n
	aE = cF
	goto s
a0:
	az = l
	aA = 654
	ad = I
	aB = X
	aC = f
	goto aj
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	d6 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[17])))
	if b8 == au {
		goto a4
	}
	J = e
	s = b8
	K = au
	b9 = b + 68
	ca = -2147483648
	goto a1
a3:
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	av = 659
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[18])))
	n = Fn1962(m, d8)
	a = m.M
	if n == 0 {
		d = av
		goto a
	}
	d9 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[19])))
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cp == 0 {
		goto a6
	}
	eb = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	o = eb
a7:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto a5
	}
	if 1073741823 < Z {
		goto R
	}
	cq = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ed = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ee = m.G43
	if ed == ee {
		goto a8
	}
	ay = 0
	L = o
	cv = b + 68
	cw = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aa = Fn1968(m, L, cv, cw, 0)
	a = m.M
	Fn1910(m, ay)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto S
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	if aa == 0 {
		d = av
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	cB = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < cC {
		C = cB
		goto e
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = cC + 1
	C = cD
	goto e
a6:
	ec = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	o = ec
	goto a7
a8:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cr {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cr + 1
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cs {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cs + 1
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto U
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	ay = ax
	L = aw
	cv = b + 64
	cw = 2
	goto a9
}
func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, b, aP, cU, W, aQ, ay, aR, az, aS, cV, cW, aA, aT, aB, aU int32
	var X, cX, cY, cZ, c0, c1, aV, aC, aD, aW, c2, aX, aY, aE, H, I int32
	var c3, c4, c5, c6, aZ, h, a0, c, a1, i, a2, c7, a3, c8, a4, c9 int32
	var da, y, a5, db, dc, a6, a7, a8, dd, Y, de, Z, df, dg, p, a9 int32
	var dh, ba, di, bb, dj, dk, O, bc, bd, dl, dm, z, be, dn, do, bf int32
	var bg, bh, dp, aa, dq, ab, dr, ds, q, bi, dt, bj, du, bk, dv, dw int32
	var P, bl, bm, dx, dy, A, bn, dz, dA, bo, bp, bq, dB, br, dC, bs int32
	var dD, dE, r, bt, dF, bu, dG, bv, dH, dI, Q, bw, bx, dJ, by, dK int32
	var aF, aG, v, dL, j, l, bz, aH, dM, dN, bA, bB, dO, dP, bC, aI int32
	var dQ, bD, bE, dR, dS, dT, dU, dV, dW, dX, dY, bF, bG, dZ, s, bH int32
	var bI, B, bJ, ac, bK, d0, d1, d2, bL, d3, bM, d4, d5, ad, bN, bO int32
	var bP, aJ, aK, bQ, d6, d7, bR, d8, bS, d9, ea, J, eb, bT, bU, bV int32
	var ec, bW, ed, bX, ee, ef, t, eg, eh, bY, ei, bZ, ej, ek, ae, el int32
	var b0, b1, aL, k, n, b2, em, en, b3, eo, ep, b4, eq, er, b5, aM int32
	var es, b6, b7, et, eu, ev, ew, ex, ey, ez, eA, b8, b9, eB, u, eC int32
	var ca, cb, w, eD, cc, eE, cd, eF, eG, o, eH, ce, af, cf, eI, eJ int32
	var eK, cg, ch, eL, ci, eM, cj, eN, eO, ag, eP, ck, cl, aN, K, L int32
	var N, cm, cn, R, S, T, co, cp, cq, ah, ai, aj, ak, al, am, an int32
	var ao, cr, cs, ct, cu, cv, cw, cx, d, e, f, g, cy, eQ, ap, aq int32
	var aO, ar, as, cz, C, D, E, F, cA, cB, cC, cD, G, x, cE, cF int32
	var at, cG, cH, au, cI, cJ, U, av, eR, eS, eT, aw, cK, cL, ax, cM int32
	var cN, cO, V int32
	var eU, eV, eW, cP, cQ, eX, eY, cR, cS int64
	var eZ, e0 float64
	_, _ = cZ, eT
	cT = m.G0
	b = cT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	eU = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eU
	if l3 == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto v
	}
	aQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto w
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 49341
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 24710
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, X+98279, b)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
n:
	cO = m.G1
	Fn2786(m, cO+49322, 34, cO+1396)
	a = m.M
	V = 0
i:
	m.G0 = b + 80
	return V
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cL
	if cL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 49341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 24710
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, av+98279, b+32)
	a = m.M
	goto g
N:
	U = H + 2
	goto c
O:
	U = H + 3
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 + 1
P:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = 0
	i = m.Env.PyList_New(m, a1)
	a = m.M
	if i != 0 {
		goto Q
	}
	a2 = m.G1
	Fn2786(m, a2+49322, 35, a2+1396)
	a = m.M
	G = h
	x = a1
k:
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto o
	}
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cG {
		goto o
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cH
	if cH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		V = x
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cI {
		V = x
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cJ
	if cJ != 0 {
		V = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	V = x
	goto i
y:
	aV = (2 - l2) & 3
	if aV == 0 {
		aE = l2
		goto R
	}
	aC = l2
	aD = b + 72 + l2<<2
	aW = aV
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c2 == 0 {
		U = aC
		goto c
	}
	aX = aC + 1
	aY = aW + -1
	if aY != 0 {
		aC = aX
		aD = aD + 4
		aW = aY
		goto S
	}
	aE = aX
R:
	if uint32(l2+1) < 3 {
		goto j
	}
	H = aE
	I = b + 72 + aE<<2
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if c3 == 0 {
		U = H
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if c4 != 0 {
		goto U
	}
	U = H + 1
	goto c
K:
	c0 = m.G1
	c1 = Fn2826(m, l3, aQ, b+56, b+72, l2, W, c0+49341)
	a = m.M
	if c1 < 0 {
		goto g
	}
	goto y
v:
	if l2 != 2 {
		goto M
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aT {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aT + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aU {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aU + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	goto j
w:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aS {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aS + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	cV = m.G1
	cW = Fn2826(m, l3, aQ, b+56, b+72, l2, W, cV+49341)
	a = m.M
	if cW < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto y
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aR {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aR + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto w
U:
	c5 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if c5 == 0 {
		goto N
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if c6 == 0 {
		goto O
	}
	aZ = H + 4
	if aZ != 2 {
		H = aZ
		I = I + 16
		goto T
	}
	goto j
Q:
	c7 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[22])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a4 == 0 {
		goto Z
	}
	c9 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	y = c9
aa:
	if y != 0 {
		goto ab
	}
	a5 = 0
	d = h
	e = a5
	f = a5
	g = 36
a:
	cy = m.G1
	Fn2786(m, cy+49322, g, cy+1396)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = d
	aq = e
	aO = eQ
	ar = f
	as = 0
ac:
	if 1073741823 < aO {
		C = ap
		D = aq
		E = ar
		F = as
		goto p
	}
	cz = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	if cz != 0 {
		C = ap
		D = aq
		E = ar
		F = as
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	C = ap
	D = aq
	E = ar
	F = as
p:
	if D == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	if E == 0 {
		G = C
		x = F
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		G = C
		x = F
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		G = C
		x = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = C
	x = F
	goto k
Z:
	da = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	y = da
	goto aa
ab:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[23])))
	a6 = m.Env.PyObject_HasAttrWithError(m, y, dc)
	a = m.M
	if a6 != -1 {
		goto ad
	}
	ah = 0
	ai = y
	aj = 36
r:
	ak = h
	al = 0
	am = ah
	an = ai
	ao = aj
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cr {
		d = ak
		e = al
		f = am
		g = ao
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cs
	if cs != 0 {
		d = ak
		e = al
		f = am
		g = ao
		goto a
	}
	ct = ak
	cu = al
	cv = am
	cw = an
	cx = ao
af:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	d = ct
	e = cu
	f = cv
	g = cx
	goto a
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	dd = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[22])))
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a6 == 0 {
		goto ag
	}
	if Z == 0 {
		goto ah
	}
	df = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	p = df
ai:
	if p != 0 {
		goto aj
	}
	a9 = 0
	d = h
	e = a9
	f = a9
	g = 38
	goto a
s:
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if co <= 1073741823 {
		goto ak
	}
	d = h
	e = R
	f = 0
	g = T
	goto a
d:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if cm <= 1073741823 {
		goto al
	}
	C = K
	D = L
	E = N
	F = i
	goto p
t:
	d7 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[24])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bS == 0 {
		goto am
	}
	d9 = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	J = d9
an:
	eb = m.G5
	if J != 0 {
		goto ao
	}
	d = h
	e = eb
	f = 0
	g = 57
	goto a
b:
	dL = m.G5
	if v == dL {
		goto t
	}
	j = h
	l = v
ap:
	bz = m.G5
	if j == bz {
		B = bz
		goto l
	}
	aH = 0
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[25])))
	bA = Fn2836(m, j, dN)
	a = m.M
	if aH <= bA {
		goto aq
	}
	d = j
	e = l
	f = aH
	g = 51
	goto a
u:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	v = aF
	goto b
ag:
	if Z == 0 {
		goto ar
	}
	dl = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	z = dl
as:
	if z != 0 {
		goto at
	}
	be = 0
	d = h
	e = be
	f = be
	g = 39
	goto a
ah:
	dg = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	p = dg
	goto ai
aj:
	dh = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[23])))
	di = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bb == 0 {
		goto au
	}
	dj = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, p, ba)
	a = m.M
	O = dj
av:
	if O != 0 {
		goto aw
	}
	ah = 0
	ai = p
	aj = 38
	goto r
au:
	dk = m.Env.PyObject_GetAttr(m, p, ba)
	a = m.M
	O = dk
	goto av
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		v = O
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		v = O
		goto b
	}
	aF = O
	aG = p
	goto u
ar:
	dm = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	z = dm
	goto as
at:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[26])))
	bf = m.Env.PyObject_HasAttrWithError(m, z, do)
	a = m.M
	if bf == -1 {
		R = 0
		S = z
		T = 39
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	dp = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[22])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bf == 0 {
		goto ax
	}
	if ab == 0 {
		goto ay
	}
	dr = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	q = dr
az:
	if q != 0 {
		goto aA
	}
	bi = 0
	d = h
	e = bi
	f = bi
	g = 41
	goto a
ax:
	if ab == 0 {
		goto aB
	}
	dx = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	A = dx
aC:
	if A != 0 {
		goto aD
	}
	bn = 0
	d = h
	e = bn
	f = bn
	g = 42
	goto a
ay:
	ds = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	q = ds
	goto az
aA:
	dt = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[26])))
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bk == 0 {
		goto aE
	}
	dv = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, bj)
	a = m.M
	P = dv
aF:
	if P != 0 {
		goto aG
	}
	R = 0
	S = q
	T = 41
	goto s
aE:
	dw = m.Env.PyObject_GetAttr(m, q, bj)
	a = m.M
	P = dw
	goto aF
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		v = P
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm == 0 {
		aF = P
		aG = q
		goto u
	}
	v = P
	goto b
aB:
	dy = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	A = dy
	goto aC
aD:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[27])))
	bo = m.Env.PyObject_HasAttrWithError(m, A, dA)
	a = m.M
	if bo == -1 {
		ah = 0
		ai = A
		aj = 42
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if bo == 0 {
		goto aH
	}
	dB = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[22])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bs == 0 {
		goto aI
	}
	dD = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	r = dD
aJ:
	if r != 0 {
		goto aK
	}
	bt = 0
	d = h
	e = bt
	f = bt
	g = 44
	goto a
aH:
	dJ = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < by {
		goto t
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = by + 1
	goto t
aI:
	dE = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	r = dE
	goto aJ
aK:
	dF = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[27])))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bv == 0 {
		goto aL
	}
	dH = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, r, bu)
	a = m.M
	Q = dH
aM:
	if Q != 0 {
		goto aN
	}
	ah = 0
	ai = r
	aj = 44
	goto r
aL:
	dI = m.Env.PyObject_GetAttr(m, r, bu)
	a = m.M
	Q = dI
	goto aM
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		v = Q
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx == 0 {
		aF = Q
		aG = r
		goto u
	}
	v = Q
	goto b
C:
	bQ = 0
	d6 = m.Env.PyList_Reverse(m, i)
	a = m.M
	if d6 != -1 {
		K = aJ
		L = aK
		N = bQ
		goto d
	}
	d = aJ
	e = aK
	f = bQ
	g = 56
	goto a
aO:
	aJ = B
	aK = bP
	goto C
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bJ <= ac {
		goto D
	}
	if ac <= bJ>>1 {
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bK + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d0+ac<<2))) = l
aQ:
	d2 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[28])))
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bM == 0 {
		goto aR
	}
	d4 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, l, bL)
	a = m.M
	ad = d4
aS:
	if ad != 0 {
		goto aT
	}
	d = B
	e = l
	f = 0
	g = 55
	goto a
aq:
	if bA != 0 {
		aJ = j
		aK = l
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = m.G36
	dP = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[29])))
	if bB != dO {
		goto aU
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aI&1 == 0 {
		goto aV
	}
	dQ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = dQ
e:
	if s != 0 {
		goto aW
	}
	d = j
	e = l
	f = aH
	g = 53
	goto a
aX:
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bD != 0 {
		goto aY
	}
	bG = bF
aZ:
	dZ = m.Env.PyLong_FromLong(m, bG+-1)
	a = m.M
	s = dZ
	goto e
aU:
	dW = m.G35
	if bB != dW {
		goto a0
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	dX = m.Env.PyFloat_FromDouble(m, base.F64_add(eZ, float64(-1)))
	a = m.M
	s = dX
	goto e
aV:
	bD = aI & 2
	bE = int32(uint32(aI) >> 3)
	if bE == 1 {
		goto aX
	}
	if bE != 2 {
		goto a1
	}
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	cP = eV<<30 | eW
	if bD != 0 {
		goto a2
	}
	cQ = cP
a3:
	dR = m.Env.PyLong_FromLongLong(m, cQ+-1)
	a = m.M
	s = dR
	goto e
a1:
	dS = m.G36
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+48))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	dV = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, j, bC)
	a = m.M
	s = dV
	goto e
a2:
	cQ = 0 - cP
	goto a3
a0:
	dY = m.Env.PyNumber_InPlaceSubtract(m, j, bC)
	a = m.M
	s = dY
	goto e
aY:
	bG = 0 - bF
	goto aZ
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		B = s
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		B = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	B = s
	goto l
D:
	d1 = m.Env.PyList_Append(m, i, l)
	a = m.M
	if d1 != -1 {
		goto aQ
	}
	d = B
	e = l
	f = 0
	g = 54
	goto a
aR:
	d5 = m.Env.PyObject_GetAttr(m, l, bL)
	a = m.M
	ad = d5
	goto aS
aT:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto E
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bP = m.G5
	if ad != bP {
		j = B
		l = ad
		goto ap
	}
	goto aO
am:
	ea = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	J = ea
	goto an
ao:
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	bV = m.G5
	if J == bV {
		K = h
		L = bV
		N = 0
		goto d
	}
	ec = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[24])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bX == 0 {
		goto a4
	}
	ee = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	t = ee
a5:
	eg = m.G5
	if t != 0 {
		goto a6
	}
	d = h
	e = eg
	f = 0
	g = 58
	goto a
a4:
	ef = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	t = ef
	goto a5
a6:
	eh = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[30])))
	ei = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bZ == 0 {
		goto a7
	}
	ej = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, t, bY)
	a = m.M
	ae = ej
a8:
	el = m.G5
	if ae != 0 {
		goto a9
	}
	R = el
	S = t
	T = 58
	goto s
a7:
	ek = m.Env.PyObject_GetAttr(m, t, bY)
	a = m.M
	ae = ek
	goto a8
a9:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	aL = m.G5
	if ae == aL {
		K = h
		L = aL
		N = aL
		goto d
	}
	k = h
	n = ae
ba:
	b2 = m.G5
	if k == b2 {
		w = b2
		goto m
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[25])))
	b3 = Fn2836(m, k, en)
	a = m.M
	eo = m.G5
	if 0 <= b3 {
		goto bb
	}
	d = k
	e = eo
	f = n
	g = 61
	goto a
bc:
	K = w
	L = aN
	N = aN
	goto d
m:
	eD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[31])))
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if cd == 0 {
		goto bd
	}
	eF = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, n, cc)
	a = m.M
	o = eF
be:
	eH = m.G5
	if o != 0 {
		goto bf
	}
	d = w
	e = eH
	f = n
	g = 64
	goto a
bb:
	ep = m.G5
	if b3 != 0 {
		K = k
		L = ep
		N = n
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eq = m.G36
	er = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[29])))
	if b4 != eq {
		goto bg
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aM&1 == 0 {
		goto bh
	}
	es = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	u = es
f:
	eC = m.G5
	if u != 0 {
		goto bi
	}
	d = k
	e = eC
	f = n
	g = 63
	goto a
bj:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b6 != 0 {
		goto bk
	}
	b9 = b8
bl:
	eB = m.Env.PyLong_FromLong(m, b9+-1)
	a = m.M
	u = eB
	goto f
bg:
	ey = m.G35
	if b4 != ey {
		goto bm
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	ez = m.Env.PyFloat_FromDouble(m, base.F64_add(e0, float64(-1)))
	a = m.M
	u = ez
	goto f
bh:
	b6 = aM & 2
	b7 = int32(uint32(aM) >> 3)
	if b7 == 1 {
		goto bj
	}
	if b7 != 2 {
		goto bn
	}
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	cR = eX<<30 | eY
	if b6 != 0 {
		goto bo
	}
	cS = cR
bp:
	et = m.Env.PyLong_FromLongLong(m, cS+-1)
	a = m.M
	u = et
	goto f
bn:
	eu = m.G36
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+48))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ex = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, k, b5)
	a = m.M
	u = ex
	goto f
bo:
	cS = 0 - cR
	goto bp
bm:
	eA = m.Env.PyNumber_InPlaceSubtract(m, k, b5)
	a = m.M
	u = eA
	goto f
bk:
	b9 = 0 - b8
	goto bl
bi:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		w = u
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		w = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	w = u
	goto m
bd:
	eG = m.Env.PyObject_GetAttr(m, n, cc)
	a = m.M
	o = eG
	goto be
bf:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ce <= af {
		goto H
	}
	if af <= ce>>1 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cf + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af + 1
	eI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(eI+af<<2))) = o
br:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto I
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	eL = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[32])))
	eM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cj == 0 {
		goto bs
	}
	eN = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, n, ci)
	a = m.M
	ag = eN
bt:
	eP = m.G5
	if ag != 0 {
		goto bu
	}
	d = w
	e = eP
	f = n
	g = 65
	goto a
H:
	eJ = m.Env.PyList_Append(m, i, o)
	a = m.M
	eK = m.G5
	if eJ != -1 {
		goto br
	}
	ak = w
	al = eK
	am = n
	an = o
	ao = 64
	goto ae
bs:
	eO = m.Env.PyObject_GetAttr(m, n, ci)
	a = m.M
	ag = eO
	goto bt
bu:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	aN = m.G5
	if ag != aN {
		k = w
		n = ag
		goto ba
	}
	goto bc
al:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	ap = K
	aq = L
	aO = cn
	ar = N
	as = i
	goto ac
ak:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	cq = 0
	if cp != 0 {
		d = h
		e = R
		f = cq
		g = T
		goto a
	}
	ct = h
	cu = R
	cv = cq
	cw = S
	cx = T
	goto af
}
func Fn3614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, cQ, b, c, cR, cS, ap, aL, cT, cU, cV, aM, aN, aO, aP, aQ int32
	var aR, aS, aq, aT, aU, aV, v, aW, ar, cW, cX, g, aX, aY, cY, cZ int32
	var c0, c1, aZ, a0, a1, a2, a3, a4, k, c2, a5, c3, a6, c4, c5, e int32
	var c6, c7, c8, c9, a7, a8, a9, ba, bb, bc, w, bd, as, da, db, h int32
	var be, bf, dc, dd, de, df, bg, bh, bi, bj, bk, at, dg, dh, y, bl int32
	var au, bm, bn, z, bo, av, di, dj, i, bp, bq, br, bs, bt, dk, dl int32
	var aw, bu, ax, bv, bw, bx, I, J, by, bz, dm, bA, ay, dn, bB, do int32
	var dp, d, dq, dr, G, bC, K, bD, ds, bE, dt, du, dv, az, L, bF int32
	var bG, bH, bI, dw, aA, x, dx, bJ, aB, bK, aC, bL, dy, N, O, P int32
	var dz, bM, aD, bN, bO, Q, bP, bQ, bR, aE, dA, dB, aF, bS, bT, dC int32
	var bU, bV, bW, R, bX, S, bY, bZ, dD, dE, T, b0, b1, dF, b2, aG int32
	var dG, b3, dH, dI, j, b4, dJ, dK, dL, U, b5, aH, b6, b7, b8, b9 int32
	var ca, dM, aI, dN, dO, V, dP, dQ, dR, W, cb, cc, cd, dS, dT, dU int32
	var X, ce, aJ, dV, dW, l, Y, dX, dY, dZ, d0, cf, cg, ch, ci, cj int32
	var Z, ck, H, d1, d2, n, d3, d4, d5, d6, cl, cm, d7, d8, d9, cn int32
	var co, cp, A, cq, ea, aa, eb, cr, ec, cs, ed, ee, B, ct, ef, eg int32
	var cu, ab, cv, cw, cx, cy, cz, eh, ei, ej, ek, ac, ad, ae, C, D int32
	var E, el, cA, cB, cC, af, ag, ah, ai, aj, ak, al, am, cD, cE, o int32
	var p, s, t, u, an, cF, cG, q, r, F, ao, cH, cI, cJ, cK, cL int32
	var cM, em, cN, aK, en, cO, cP int32
	f = 0
	cQ = m.G0
	b = cQ - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cR {
	case 0:
		goto W
	case 1:
		goto X
	default:
		cO = b
		cP = f
	}
Y:
	m.G0 = cO + 48
	return cP
r:
	en = *(*int32)(unsafe.Add(a, uint32(aK)+36))
	cO = aK
	cP = en
	goto Y
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3481(m, l0)
	a = m.M
	aK = b
	goto r
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto h
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
h:
	if q == 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto i
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cL {
		goto j
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if em == 0 {
		goto g
	}
	cN = m.G1
	Fn3609(m)
	a = m.M
	Fn3470(m, cN+14739, F, cN+1529)
	a = m.M
	goto g
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if an == 0 {
		q = s
		r = t
		F = u
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cF {
		q = s
		r = t
		F = u
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		q = s
		r = t
		F = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	q = s
	r = t
	F = u
	goto b
a:
	s = 0
	t = o
	u = p
	goto c
s:
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cD {
		s = aj
		t = ak
		u = al
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cE
	if cE != 0 {
		s = aj
		t = ak
		u = al
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	s = aj
	t = ak
	u = al
	goto c
k:
	if ai == 0 {
		s = af
		t = ag
		u = ah
		goto c
	}
	aj = af
	ak = ag
	al = ah
	am = ai
	goto s
t:
	af = cB
	ag = 0
	ah = 181
	ai = cC
	goto k
u:
	aj = 0
	ak = cA
	al = 184
	am = d
	goto s
v:
	R = 0
	Fn3447(m, R)
	a = m.M
	Fn3447(m, R)
	a = m.M
	Fn3447(m, R)
	a = m.M
	bX = m.G1
	Fn3470(m, bX+14692, 186, bX+1529)
	a = m.M
	Fn3605(m, l1, b+32, b+24, b+28)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bY + 1
Z:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[33])))
	T = m.Env.PyObject_VectorcallMethod(m, dE, b+40, int32(-2147483647), bZ)
	a = m.M
	Fn3447(m, S)
	a = m.M
	if T != 0 {
		goto aa
	}
	ad = R
	ae = 188
l:
	C = ad
	D = 0
	E = ae
d:
	Fn3608(m, l1, bU, bV, bW)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)+32))
	af = C
	ag = D
	ah = E
	ai = el
	goto k
w:
	aq = aP
	aT = aQ
	aU = aR
	aV = aS
x:
	switch aq {
	case 0:
		goto ab
	default:
	}
	Fn3447(m, aT)
	a = m.M
	Fn3447(m, aU)
	a = m.M
	Fn3447(m, aV)
	a = m.M
	aq = 0
	goto x
ac:
	aP = 1
	aQ = aN
	aR = aM
	aS = aO
	goto w
ad:
	aP = 0
	aQ = f
	aR = f
	aS = f
	goto w
X:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 != 0 {
		goto ac
	}
	bU = aN
	bV = aM
	bW = aO
	goto v
W:
	cS = m.G5
	if l2 == cS {
		goto ad
	}
	ap = 0
	aL = 172
	if l2 == ap {
		o = ap
		p = aL
		goto a
	}
	cT = m.G1
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+64609)
	a = m.M
	o = ap
	p = aL
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bR + 1
af:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	aF = m.Env.PyObject_VectorcallMethod(m, dB, b+40, int32(-2147483647), aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto y
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aF != 0 {
		goto ag
	}
	o = aE
	p = 201
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aK = b
	goto r
ab:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
ai:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	g = m.Env.PyObject_VectorcallMethod(m, cX, b+40, int32(-2147483647), ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if g == 0 {
		q = ar
		r = 0
		F = 180
		goto b
	}
	cY = m.G31
	if g == cY {
		goto A
	}
	cZ = m.G30
	if g == cZ {
		goto A
	}
	c0 = m.G5
	if g != c0 {
		goto aj
	}
A:
	c1 = m.G31
	a1 = base.B2i32(g == c1)
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 == a4 {
		goto ae
	}
	c2 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[36])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if a6 == 0 {
		goto al
	}
	c4 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, k, a5)
	a = m.M
	e = c4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e != 0 {
		goto an
	}
	o = 0
	p = 181
	goto a
al:
	c5 = m.Env.PyObject_GetAttr(m, k, a5)
	a = m.M
	e = c5
	goto am
ao:
	af = aZ
	ag = 0
	ah = 180
	ai = g
	goto k
aj:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if a0 < aZ {
		goto ao
	}
	a1 = a0
	goto ak
an:
	c6 = m.G31
	if e == c6 {
		goto C
	}
	c7 = m.G30
	if e == c7 {
		goto C
	}
	c8 = m.G5
	if e != c8 {
		goto ap
	}
C:
	c9 = m.G31
	a9 = base.B2i32(e == c9)
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	if a9 == bc {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd + 1
ar:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	h = m.Env.PyObject_VectorcallMethod(m, db, b+40, int32(-2147483647), as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if h != 0 {
		goto as
	}
	q = as
	r = 0
	F = 181
	goto b
ap:
	a7 = 0
	a8 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a8 < a7 {
		cB = a7
		cC = e
		goto t
	}
	a9 = a8
	goto aq
E:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo + 1
at:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	i = m.Env.PyObject_VectorcallMethod(m, dj, b+40, int32(-2147483647), av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	br = 183
	if i == 0 {
		o = av
		p = br
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + 1
au:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	aw = m.Env.PyObject_VectorcallMethod(m, dl, b+40, int32(-2147483647), bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if bu < 1073741824 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
n:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	if aw == I {
		o = I
		p = br
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	if J == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	dm = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[39])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bB == 0 {
		goto aw
	}
	do = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, ay, bA)
	a = m.M
	d = do
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d != 0 {
		goto ay
	}
	o = I
	p = 184
	goto a
as:
	dc = m.G31
	if h == dc {
		goto H
	}
	dd = m.G30
	if h == dd {
		goto H
	}
	de = m.G5
	if h != de {
		goto az
	}
H:
	df = m.G31
	bi = base.B2i32(h == df)
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	if bi == at {
		goto E
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[40])))
	y = Fn3464(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	bl = 182
	if y == 0 {
		o = at
		p = bl
		goto a
	}
	au = 0
	Fn3502(m, y, au, au)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	o = au
	p = bl
	goto a
az:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bh < bg {
		cB = bg
		cC = h
		goto t
	}
	bi = bh
	goto aA
av:
	ax = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bw = ax
aC:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto n
aB:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv
	goto aC
aw:
	dp = m.Env.PyObject_GetAttr(m, ay, bA)
	a = m.M
	d = dp
	goto ax
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dr = m.G20
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dq != dr {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bC <= K {
		goto K
	}
	if K <= bC>>1 {
		goto K
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bD + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	ds = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ds+K<<2))) = G
f:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aA = dw
aF:
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	if x == 0 {
		goto aG
	}
	dx = m.G5
	if x != dx {
		goto aH
	}
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bJ != 0 {
		aA = bJ
		goto aF
	}
	aB = 0
	N = aB
	O = aB
	P = aB
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bM = Fn3604(m, l0, dz, b+36)
	a = m.M
	if bM == 1 {
		goto ah
	}
	if bM != 0 {
		bU = N
		bV = O
		bW = P
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aq = 1
	aT = N
	aU = O
	aV = P
	goto x
aD:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	az = 0
	L = m.Env.PyObject_VectorcallMethod(m, dv, b+40, int32(-2147483646), az)
	a = m.M
	if L == az {
		cA = az
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
K:
	bE = 0
	dt = m.Env.PyList_Append(m, d, G)
	a = m.M
	if bE <= dt {
		goto f
	}
	cA = bE
	goto u
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bK + 1
aJ:
	aC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL + 1
aK:
	dy = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	N = aC
	O = x
	P = dy
	goto aI
ag:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	Fn3447(m, dC)
	a = m.M
	goto g
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	Fn3606(m, l1, b+20, b+16, b+12)
	a = m.M
	dF = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[39])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if b3 == 0 {
		goto aL
	}
	dH = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aG, b2)
	a = m.M
	j = dH
aM:
	if j == 0 {
		goto O
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b4 + 1
aN:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	U = m.Env.PyObject_VectorcallMethod(m, dL, b+40, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto p
	}
	aH = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		b7 = aH
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6
aO:
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if U == 0 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn3447(m, dM)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3447(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3447(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
aP:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ce + 1
aQ:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[35])))
	l = m.Env.PyObject_VectorcallMethod(m, dW, b+40, int32(-2147483647), aJ)
	a = m.M
	Fn3447(m, X)
	a = m.M
	Y = 196
	if l != 0 {
		goto aR
	}
	C = 0
	D = aJ
	E = Y
	goto d
aL:
	dI = m.Env.PyObject_GetAttr(m, aG, b2)
	a = m.M
	j = dI
	goto aM
e:
	eh = m.Env.PyThreadState_Get(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3497(m, eh, ei, ej, ek)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = ac
	ae = 200
	goto l
Q:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if cn != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cq {
		aa = A
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cq + 1
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = ea
aS:
	eb = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[39])))
	ec = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if cs == 0 {
		goto aT
	}
	ed = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, aa, cr)
	a = m.M
	B = ed
aU:
	ct = 199
	if B == 0 {
		C = H
		D = A
		E = ct
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	cu = 0
	ab = m.Env.PyObject_VectorcallMethod(m, eg, b+40, int32(-2147483646), cu)
	a = m.M
	Fn3447(m, A)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	cx = 0
	if ab == cx {
		C = cu
		D = cx
		E = ct
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
aV:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3608(m, l1, d7, d8, d9)
	a = m.M
	ad = V
	ae = 191
	goto l
O:
	V = 0
	Fn3447(m, V)
	a = m.M
	Fn3447(m, V)
	a = m.M
	dP = m.G25
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = Fn3607(m, l1, dQ)
	a = m.M
	if dR == V {
		goto aV
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cb
	if W == cb {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3608(m, l1, dS, dT, dU)
	a = m.M
	goto aP
aR:
	dX = m.G31
	if l == dX {
		goto T
	}
	dY = m.G30
	if l == dY {
		goto T
	}
	dZ = m.G5
	if l != dZ {
		goto aW
	}
T:
	d0 = m.G31
	ch = base.B2i32(l == d0)
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if ch != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck + 1
aY:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[44])))
	n = m.Env.PyObject_VectorcallMethod(m, d2, b+40, int32(-2147483647), H)
	a = m.M
	Fn3447(m, Z)
	a = m.M
	if n == H {
		ad = H
		ae = Y
		goto l
	}
	d3 = m.G31
	if n == d3 {
		goto V
	}
	d4 = m.G30
	if n == d4 {
		goto V
	}
	d5 = m.G5
	if n != d5 {
		goto aZ
	}
V:
	d6 = m.G31
	cn = base.B2i32(n == d6)
	goto Q
aW:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cg < cf {
		C = l
		D = cf
		E = Y
		goto d
	}
	ch = cg
	goto aX
aZ:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cl <= cm {
		cn = cm
		goto Q
	}
	C = n
	D = cl
	E = Y
	goto d
aT:
	ee = m.Env.PyObject_GetAttr(m, aa, cr)
	a = m.M
	B = ee
	goto aU
}
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aX, c7, ac, aY, as, aZ, at, a0, c8, c9, au, a1, av, a2 int32
	var ad, da, db, dc, dd, de, a3, aw, ax, a4, df, a5, a6, ay, F, G int32
	var dg, dh, di, dj, a7, az, d, a8, a9, dk, dl, H, dm, aA, y, dn int32
	var ba, aB, bb, aC, bc, do, I, o, p, bd, be, dp, dq, f, bf, bg int32
	var dr, ds, bh, bi, bj, aD, ae, aE, bk, z, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, e, dt, bu, du, bv, dv, bw, af, ag, dw, A, q, dx int32
	var bx, dy, dz, dA, dB, dC, aF, by, bz, aG, dD, bA, aH, bB, dE, dF int32
	var aI, dG, aJ, bC, dH, B, r, dI, bD, dJ, dK, dL, dM, dN, aK, bE int32
	var bF, aL, dO, bG, aM, bH, dP, dQ, aN, dR, dS, dT, dU, g, bI, aO int32
	var bJ, dV, dW, c, bK, aP, bL, bM, bN, bO, bP, dX, dY, dZ, d0, bQ int32
	var bR, bS, bT, aQ, d1, d2, h, bU, bV, bW, bX, d3, d4, d5, d6, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, d7, O, b7, d8, d9, ea, aR, b8 int32
	var C, eb, b9, aS, ah, ec, ed, ee, ca, s, cb, ef, eg, cc, eh, ei int32
	var cd, ce, cf, cg, ch, P, ci, cj, ck, cl, cm, ej, ek, J, cn, co int32
	var cp, aT, aU, cq, cr, Q, R, aV, D, aW, ai, el, em, en, cs, K int32
	var eo, ep, S, ct, cu, cv, eq, er, T, cw, cx, U, es, cy, cz, t int32
	var u, cA, aj, cB, cC, cD, cE, cF, cG, cH, i, j, k, l, n, ak int32
	var cI, cJ, v, V, W, E, w, X, al, cK, cL, am, cM, cN, cO, cP int32
	var cQ, cR, cS, L, Y, N, x, cT, cU, cV, cW, an, cX, cY, ao, cZ int32
	var c0, Z, ap, et, eu, ev, aq, c1, c2, ar, c3, c4, c5, aa, ab int32
	var ew int64
	_, _ = dc, ev
	c6 = m.G0
	b = c6 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aX = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	ew = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	if l3 == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto f
	}
	if ac == 0 {
		goto D
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto E
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 7527
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 24710
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ad+98279, b)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	c5 = m.G1
	Fn3792(m, c5+7481, 267, c5+969)
	a = m.M
	aa = 0
	ab = b
h:
	m.G0 = ab + 112
	return aa
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 7527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 24710
	et = m.G10
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, ap+98279, b+32)
	a = m.M
	goto f
ac:
	Z = F + 2
	goto d
ad:
	Z = F + 3
	goto d
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
ae:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&1 != 0 {
		e = d
		goto j
	}
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aA = dm
af:
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	if y == 0 {
		goto ag
	}
	dn = m.G5
	if y != dn {
		goto ah
	}
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if ba != 0 {
		aA = ba
		goto af
	}
	aB = 0
	I = aB
	o = aB
	p = aB
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
aj:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	f = m.Env.PyObject_VectorcallMethod(m, dq, b+80, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if f == 0 {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ds = m.G36
	if dr != ds {
		goto ak
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto al
	}
	z = f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	if o == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if I == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if p == 0 {
		e = z
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		e = z
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		e = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = z
j:
	dt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[48])))
	du = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bv == 0 {
		goto am
	}
	dv = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, az, bu)
	a = m.M
	g = dv
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	bI = 275
	if g != 0 {
		goto ao
	}
	aO = 0
	i = aO
	j = e
	k = aO
	l = aO
	n = bI
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak == 0 {
		v = i
		V = j
		W = k
		E = b
		w = l
		X = n
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cI {
		v = i
		V = j
		W = k
		E = b
		w = l
		X = n
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cJ
	if cJ != 0 {
		v = i
		V = j
		W = k
		E = b
		w = l
		X = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	v = i
	V = j
	W = k
	E = b
	w = l
	X = n
l:
	al = *(*int32)(unsafe.Add(a, uint32(E)+104))
	if al == 0 {
		goto t
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto t
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if am == 0 {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto v
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto w
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	cS = m.G1
	Fn3792(m, cS+7481, X, cS+969)
	a = m.M
	L = 0
	Y = V
	N = W
	x = E
H:
	cT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cT {
		goto I
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU
	if cU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	if N == 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cV {
		goto x
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cW
	if cW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if an == 0 {
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	ao = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if ao == 0 {
		aa = L
		ab = x
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cZ {
		aa = L
		ab = x
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0
	if c0 != 0 {
		aa = L
		ab = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aa = L
	ab = x
	goto h
J:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ay = l2
		goto ap
	}
	aw = l2
	ax = b + 64 + l2<<2
	a4 = a3
aq:
	df = *(*int32)(unsafe.Add(a, uint32(ax)))
	if df == 0 {
		Z = aw
		goto d
	}
	a5 = aw + 1
	a6 = a4 + -1
	if a6 != 0 {
		aw = a5
		ax = ax + 4
		a4 = a6
		goto aq
	}
	ay = a5
ap:
	if uint32(l2+1) < 3 {
		goto i
	}
	F = ay
	G = b + 64 + ay<<2
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if dg == 0 {
		Z = F
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if dh != 0 {
		goto as
	}
	Z = F + 1
	goto d
Z:
	dd = m.G1
	de = Fn3958(m, l3, aY, b+80, b+64, l2, ac, dd+7527)
	a = m.M
	if de < 0 {
		goto f
	}
	goto J
D:
	if l2 != 2 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	goto i
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	c8 = m.G1
	c9 = Fn3958(m, l3, aY, b+80, b+64, l2, ac, c8+7527)
	a = m.M
	if c9 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto J
aa:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aZ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	goto E
as:
	di = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if di == 0 {
		goto ac
	}
	dj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if dj == 0 {
		goto ad
	}
	a7 = F + 4
	if a7 != 2 {
		F = a7
		G = G + 16
		goto ar
	}
	goto i
b:
	cA = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = I
	if aj == 0 {
		goto z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC
	if cC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if o == 0 {
		goto A
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto A
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	cF = 0
	if p == cF {
		goto B
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	i = cF
	j = d
	k = 0
	l = t
	n = u
	goto c
a:
	aV = m.G1
	Fn3792(m, aV+7481, 271, aV+969)
	a = m.M
	Fn3793(m, H, b+104, b+108, b+100)
	a = m.M
	D = 274
	aW = 0
	ai = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ai == aW {
		t = aW
		u = D
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[49])))
	em = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	en = m.G17
	if em == en {
		K = ai
		goto ax
	}
	cs = Fn3996(m, ai, el)
	a = m.M
	if cs == 0 {
		t = aW
		u = D
		goto b
	}
	K = cs
ax:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[50])))
	S = m.Env.PyUnicode_Concat(m, ep, K)
	a = m.M
	if S != 0 {
		goto ay
	}
	t = K
	u = D
	goto b
am:
	dU = m.Env.PyObject_GetAttr(m, az, bu)
	a = m.M
	g = dU
	goto an
k:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(H)+88))
	dw = m.G4
	if ag == af {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	q = *(*int32)(unsafe.Add(a, uint32(dw)))
	if A == q {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	if bx&67108864 == 0 {
		goto az
	}
	dy = Fn3811(m, A, q)
	a = m.M
	aI = dy
K:
	if aI != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(H)+88))
	aJ = dG
aA:
	if aJ == 0 {
		goto m
	}
	bC = aJ
aB:
	dH = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dH)))
	if B == r {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dI)+84))
	if bD&67108864 == 0 {
		goto aC
	}
	dJ = Fn3811(m, B, r)
	a = m.M
	aN = dJ
L:
	if aN != 0 {
		goto a
	}
m:
	dR = m.G25
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = Fn3791(m, H, dS)
	a = m.M
	if dT != 0 {
		goto a
	}
	t = af
	u = 271
	goto b
aD:
	if 1073741823 < aD {
		goto k
	}
	bw = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto k
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 1
aE:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bc {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bc + 1
aF:
	do = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	I = y
	o = aC
	p = do
	goto ai
M:
	if 1073741823 < aE {
		z = ae
		goto q
	}
	bk = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		z = ae
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = ae
	goto q
ak:
	bj = m.Env.PyNumber_Long(m, f)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == 0 {
		goto aD
	}
	ae = bj
	aE = aD
	goto M
al:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	ae = f
	aE = bi
	goto M
az:
	dz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+84))
	if -1 < dA {
		goto n
	}
	if -1 < bx {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if dB&1073741824 == 0 {
		goto n
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if dC&64 == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if aF == 0 {
		goto aG
	}
	by = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if by < 1 {
		bC = ag
		goto aB
	}
	bz = by
	aG = aF + 16
aH:
	dD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dD == q {
		goto a
	}
	bA = bz + -1
	if bA == 0 {
		aJ = ag
		goto aA
	}
	bz = bA
	aG = aG + 4
	goto aH
n:
	dF = m.Env.PyErr_GivenExceptionMatches(m, A, q)
	a = m.M
	aI = dF
	goto K
aG:
	aH = A
aI:
	if aH == 0 {
		goto aJ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	if bB == q {
		goto a
	}
	aH = bB
	goto aI
aJ:
	dE = m.G14
	aI = base.B2i32(q == dE)
	goto K
aC:
	dK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+84))
	if -1 < dL {
		goto o
	}
	if -1 < bD {
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if dM&1073741824 == 0 {
		goto o
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if dN&64 == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aK == 0 {
		goto aK
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if bE < 1 {
		goto m
	}
	bF = bE
	aL = aK + 16
aL:
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dO == r {
		goto a
	}
	bG = bF + -1
	if bG == 0 {
		goto m
	}
	bF = bG
	aL = aL + 4
	goto aL
o:
	dQ = m.Env.PyErr_GivenExceptionMatches(m, B, r)
	a = m.M
	aN = dQ
	goto L
aK:
	aM = B
aM:
	if aM == 0 {
		goto aN
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if bH == r {
		goto a
	}
	aM = bH
	goto aM
aN:
	dP = m.G14
	aN = base.B2i32(r == dP)
	goto L
ao:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = m.Env.PyObject_VectorcallMethod(m, dW, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if bK < 1073741824 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
C:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if c != 0 {
		goto aQ
	}
	bP = 0
	i = bP
	j = e
	k = bP
	l = bO
	n = bI
	goto c
aP:
	aP = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bM = aP
aS:
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto C
aR:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL
	goto aS
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dX = m.G31
	if c == dX {
		goto N
	}
	dY = m.G30
	if c == dY {
		goto N
	}
	dZ = m.G5
	if c != dZ {
		goto aT
	}
N:
	d0 = m.G31
	bS = base.B2i32(c == d0)
aU:
	if bS == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
aW:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	h = m.Env.PyObject_VectorcallMethod(m, d2, b+80, int32(-2147483647), aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = 276
	if h == bW {
		Q = aQ
		R = bX
		goto e
	}
	d3 = m.G31
	if h == d3 {
		goto P
	}
	d4 = m.G30
	if h == d4 {
		goto P
	}
	d5 = m.G5
	if h != d5 {
		goto aX
	}
P:
	d6 = m.G31
	b0 = base.B2i32(h == d6)
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	if b0 == b3 {
		goto aZ
	}
aV:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		L = b4
		Y = e
		N = c
		x = b
		goto H
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 + 1
	L = b6
	Y = e
	N = c
	x = b
	goto H
e:
	i = Q
	j = e
	k = c
	l = 0
	n = R
	goto c
aT:
	bQ = 0
	bR = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bQ <= bR {
		bS = bR
		goto aU
	}
	Q = bQ
	R = 276
	goto e
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d7 = m.G1
	O = m.Env.PyObject_Repr(m, d)
	a = m.M
	if O != 0 {
		goto a0
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	b8 = b7
a1:
	v = 0
	V = e
	W = c
	E = b
	w = b8
	X = 278
	goto l
aX:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bZ < bY {
		Q = bY
		R = bX
		goto e
	}
	b0 = bZ
	goto aY
R:
	eb = m.G1
	b9 = 279
	aS = 0
	ah = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ah != 0 {
		goto a2
	}
	i = 0
	j = e
	k = c
	l = aS
	n = b9
	goto c
a0:
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[49])))
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ea = m.G17
	if d9 == ea {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
		C = O
		goto R
	}
	aR = Fn3996(m, O, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	if aR != 0 {
		C = aR
		goto R
	}
	b8 = 0
	goto a1
a2:
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[49])))
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ee = m.G17
	if ed == ee {
		s = ah
		goto S
	}
	ca = Fn3996(m, ah, ec)
	a = m.M
	if ca != 0 {
		s = ca
		goto S
	}
	i = 0
	j = e
	k = c
	l = aS
	n = b9
	goto c
S:
	cb = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	cc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	eh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ce = 25
	cf = 31
	cg = 2
	ch = 7
	P = Fn3997(m, b+80, 4, eh+ei+38, cd<<(uint(ce)%32)>>(uint(cf)%32)+int32(uint32(cd)>>(uint(cg)%32))&ch|(cc<<(uint(ce)%32)>>(uint(cf)%32)+int32(uint32(cc)>>(uint(cg)%32))&ch))
	a = m.M
	if P == 0 {
		i = s
		j = e
		k = c
		l = aS
		n = 278
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	J = Fn3797(m, ek, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	cp = 277
	aT = 0
	if J == aT {
		Q = aT
		R = cp
		goto e
	}
	aU = 0
	Fn3842(m, J, aU, aU, aU)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	Q = aT
	R = cp
	goto e
ay:
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	eq = m.G25
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	T = Fn3797(m, er, b+84, -2147483647)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	if T == 0 {
		t = cv
		u = D
		goto b
	}
	U = 0
	es = m.G5
	Fn3842(m, T, U, U, es)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		t = U
		u = D
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		t = U
		u = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	t = U
	u = D
	goto b
}
func Fn4010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dn, b, ax, do, V, a9, ay, ba, az, bb, aA, bc, aB, bd, dp, dq int32
	var aC, be, aD, bf, aE, bg, aF, bh, W, dr, ds, dt, du, dv, bi, bj int32
	var aG, bk, aH, dw, bl, bm, aI, z, A, dx, dy, dz, dA, bn, bo, dB int32
	var u, c, r, bp, bq, dC, dD, p, br, bs, bt, bu, dE, dF, dG, dH int32
	var aJ, bv, bw, bx, by, bz, bA, bB, l, dI, aK, v, dJ, bC, aL, bD int32
	var aM, bE, dK, f, s, g, bF, dL, dM, t, bG, bH, bI, dN, dO, bJ int32
	var I, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, X, J, dP, d int32
	var dQ, w, dR, n, dS, dT, dU, K, aN, aO, bV, bW, aP, aQ, bX, aR int32
	var dV, aS, bY, dW, bZ, aT, b0, aU, aV, b1, b2, aW, b3, dX, j, Y int32
	var dY, dZ, d0, d1, Z, b4, x, b5, b6, b7, d2, b8, d3, b9, aa, ca int32
	var cb, cc, cd, d4, ce, d5, cf, d6, d7, d8, e, d9, y, ea, o, eb int32
	var ec, ed, L, aX, aY, cg, ch, aZ, a0, ci, a1, ee, a2, cj, ef, ck int32
	var a3, cl, a4, a5, cm, cn, a6, co, eg, k, ab, eh, ei, cp, cq, cr int32
	var B, ac, ad, ej, ek, ae, cs, ct, cu, cv, af, N, ag, ah, ai, cw int32
	var cx, el, em, en, cy, h, cz, cA, eo, ep, aj, cB, cC, cD, cE, cF int32
	var cG, eq, cH, cI, cJ, er, ak, cK, cL, es, et, eu, ev, ew, ex, a7 int32
	var O, P, Q, R, S, a8, C, D, cM, al, cN, cO, cP, cQ, cR, cS int32
	var E, q, F, am, cT, cU, cV, cW, an, cX, cY, cZ, c0, c1, c2, G int32
	var H, c3, c4, i, ao, c5, c6, ap, c7, c8, aq, c9, da, ar, db, dc int32
	var T, as, ey, ez, eA, at, dd, de, au, df, dg, av, dh, di, aw, dj int32
	var dk, dl, U int32
	var dm, eB, eC int64
	_, _, _ = dt, ek, eA
	dn = m.G0
	b = dn - 160
	m.G0 = b
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	ax = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	eB = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eC
	if l3 == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto g
	}
	if V == 0 {
		goto H
	}
	a9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 4174
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 24710
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, W+98279, b)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if au == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dh {
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = di
	if di != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	dl = m.G1
	Fn3792(m, dl+4128, 397, dl+969)
	a = m.M
	U = 0
i:
	m.G0 = b + 160
	return U
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if at == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 4174
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 24710
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, as+98279, b+32)
	a = m.M
	goto g
af:
	T = A + 2
	goto d
ag:
	T = A + 3
	goto d
j:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
ah:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483647), bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bt
	bu = 400
	if p != 0 {
		goto ai
	}
	E = 0
	q = bt
	F = bu
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if an == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	cZ = m.G1
	Fn3792(m, cZ+4128, F, cZ+969)
	a = m.M
	G = 0
	H = E
M:
	if H == 0 {
		i = G
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		i = G
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		i = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = G
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		U = i
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		U = i
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dc
	if dc != 0 {
		U = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	U = i
	goto i
N:
	bi = 0
	bj = (bi - l2) & 3
	if bj == bi {
		aI = l2
		goto aj
	}
	aG = b + 96 + l2<<2
	bk = bj
	aH = l2
ak:
	dw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dw == 0 {
		T = aH
		goto d
	}
	bl = aH + 1
	bm = bk + -1
	if bm != 0 {
		aG = aG + 4
		bk = bm
		aH = bl
		goto ak
	}
	aI = bl
aj:
	if uint32(l2+-1) < 3 {
		goto j
	}
	z = b + 96 + aI<<2
	A = aI
al:
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if dx == 0 {
		T = A
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dy != 0 {
		goto am
	}
	T = A + 1
	goto d
ac:
	du = m.G1
	dv = Fn3958(m, l3, a9, b+64, b+96, l2, V, du+4174)
	a = m.M
	if dv < 0 {
		goto g
	}
	goto N
H:
	if l2 != 4 {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = be + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bf + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bh {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bh + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	goto j
I:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	dp = m.G1
	dq = Fn3958(m, l3, a9, b+64, b+96, l2, V, dp+4174)
	a = m.M
	if dq < 0 {
		goto g
	}
	if 3 < uint32(l2) {
		goto j
	}
	goto N
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto I
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bb + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	goto J
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ba {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ba + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto K
am:
	dz = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dz == 0 {
		goto af
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dA == 0 {
		goto ag
	}
	bn = 4
	bo = A + bn
	if bo != bn {
		z = z + 16
		A = bo
		goto al
	}
	goto j
f:
	c0 = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < c1 {
		G = c0
		H = t
		goto M
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1 + 1
	G = c2
	H = t
	goto M
ai:
	dE = m.G31
	if p == dE {
		goto O
	}
	dF = m.G30
	if p == dF {
		goto O
	}
	dG = m.G5
	if p != dG {
		goto av
	}
O:
	dH = m.G31
	bw = base.B2i32(p == dH)
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	if bw == 0 {
		goto ax
	}
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		i = bz
		goto c
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	i = bB
	goto c
av:
	aJ = 0
	bv = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bv < aJ {
		E = aJ
		q = aJ
		F = bu
		goto e
	}
	bw = bv
	goto aw
ax:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aK = dI
ay:
	v = *(*int32)(unsafe.Add(a, uint32(aK)))
	if v == 0 {
		goto az
	}
	dJ = m.G5
	if v != dJ {
		goto aA
	}
az:
	bC = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bC != 0 {
		aK = bC
		goto ay
	}
	aL = 0
	f = aL
	s = aL
	g = aL
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	t = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if t == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bJ = 0
	I = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483646), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if I != 0 {
		goto aF
	}
	C = bJ
	D = 411
S:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = s
	if al == 0 {
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto u
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto v
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if g == 0 {
		E = t
		q = C
		F = D
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		E = t
		q = C
		F = D
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		E = t
		q = C
		F = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = t
	q = C
	F = D
	goto e
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bD + 1
aG:
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bE + 1
aH:
	dK = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	f = aM
	s = v
	g = dK
	goto aB
aD:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	J = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if J == X {
		d = X
		goto aI
	}
	dP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = dP
aI:
	dQ = m.G77
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = m.G76
	if d == w {
		x = J
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(dR)))
	if d == n {
		x = J
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+84))
	if -1 < dT {
		goto T
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dU&64 == 0 {
		goto T
	}
	if w == 0 {
		goto aJ
	}
	K = 1
	if d == w {
		j = K
		goto a
	}
	if d == n {
		j = K
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aN != 0 {
		goto aK
	}
	aO = d
aL:
	if aO == 0 {
		goto aM
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if bV != w {
		aO = bV
		goto aL
	}
	j = K
a:
	Y = j
x:
	Z = J
	b4 = Y
aN:
	if b4 == 0 {
		goto aO
	}
	x = Z
w:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = b5
	if x == b5 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	d2 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < b8 {
		goto aP
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = b8 + 1
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = s
	if aa == 0 {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	d4 = m.G5
	if g == 0 {
		i = d4
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	d5 = m.G5
	if 1073741823 < ce {
		i = d5
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	d6 = m.G5
	if cf != 0 {
		i = d6
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d7 = m.G5
	i = d7
	goto c
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bO
	if f == bO {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if g == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
aO:
	if Z != 0 {
		goto aQ
	}
	e = 0
aR:
	d9 = m.G64
	y = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = m.G65
	if e == y {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(ea)))
	if e == o {
		goto D
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+84))
	if -1 < ec {
		goto V
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ed&64 == 0 {
		goto V
	}
	if y == 0 {
		goto aS
	}
	L = 1
	if e == y {
		k = L
		goto b
	}
	if e == o {
		k = L
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aX != 0 {
		goto aT
	}
	aY = e
aU:
	if aY == 0 {
		goto aV
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cg != y {
		aY = cg
		goto aU
	}
	k = L
b:
	ab = k
E:
	cp = ab
aW:
	if cp == 0 {
		goto aX
	}
D:
	cq = m.G1
	Fn3792(m, cq+4128, 403, cq+969)
	a = m.M
	Fn3793(m, l, b+156, b+152, b+148)
	a = m.M
	cr = m.Env.PyThreadState_Get(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ad == 0 {
		goto W
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if ej == B {
		goto W
	}
	ek = m.Env.PyException_SetTraceback(m, ad, B)
	a = m.M
W:
	ae = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	*(*int32)(unsafe.Add(a, uint32(cr)+88)) = ad
	if ae == 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	if ac == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
G:
	af = 407
	N = 0
	ag = b + 148
	ah = b + 152
	ai = b + 156
	if B == N {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cw {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cx
	if cx != 0 {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	O = N
	P = ag
	Q = af
	R = ah
	S = ai
k:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	*(*int32)(unsafe.Add(a, uint32(S))) = a8
	*(*int32)(unsafe.Add(a, uint32(P))) = a8
	C = O
	D = Q
	goto S
T:
	dY = m.Env.PyErr_GivenExceptionMatches(m, d, w)
	a = m.M
	if dY == 0 {
		goto aY
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+88))
	x = dZ
	goto w
aJ:
	bZ = 1
	if d == n {
		j = bZ
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aT == 0 {
		goto aZ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if 1 <= b0 {
		goto a0
	}
	Y = 0
	goto x
aM:
	dV = m.G14
	if w == dV {
		j = K
		goto a
	}
	aS = d
a1:
	if aS == 0 {
		goto a2
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if bY != n {
		aS = bY
		goto a1
	}
	j = K
	goto a
aK:
	bW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if !(1 <= bW) {
		Y = 0
		goto x
	}
	aP = aN + 16
	aQ = bW + -1
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = base.B2i32(bX == w) | base.B2i32(bX == n)
	if aR != 0 {
		j = aR
		goto a
	}
	if aQ != 0 {
		aP = aP + 4
		aQ = aQ + -1
		goto a3
	}
	j = aR
	goto a
a2:
	dW = m.G14
	Y = base.B2i32(n == dW)
	goto x
aZ:
	aW = d
a4:
	if aW == 0 {
		goto a5
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if b3 != n {
		aW = b3
		goto a4
	}
	j = bZ
	goto a
a0:
	aU = aT + 16
	aV = b0 + -1
a6:
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b2 = base.B2i32(b1 == n)
	if b1 == n {
		j = b2
		goto a
	}
	if aV != 0 {
		aU = aU + 4
		aV = aV + -1
		goto a6
	}
	j = b2
	goto a
a5:
	dX = m.G14
	j = base.B2i32(n == dX)
	goto a
aY:
	d0 = m.Env.PyErr_GivenExceptionMatches(m, d, n)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+88))
	Z = d1
	b4 = d0
	goto aN
aQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e = d8
	goto aR
aX:
	el = m.G71
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = Fn3791(m, l, em)
	a = m.M
	if en != 0 {
		goto a7
	}
	C = 0
	D = 403
	goto S
V:
	eh = m.Env.PyErr_GivenExceptionMatches(m, e, y)
	a = m.M
	if eh != 0 {
		goto D
	}
	ei = m.Env.PyErr_GivenExceptionMatches(m, e, o)
	a = m.M
	cp = ei
	goto aW
aS:
	ck = 1
	if e == o {
		k = ck
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a3 == 0 {
		goto a8
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 <= cl {
		goto a9
	}
	ab = 0
	goto E
aV:
	ee = m.G14
	if y == ee {
		k = L
		goto b
	}
	a2 = e
ba:
	if a2 == 0 {
		goto bb
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cj != o {
		a2 = cj
		goto ba
	}
	k = L
	goto b
aT:
	ch = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if !(1 <= ch) {
		ab = 0
		goto E
	}
	aZ = aX + 16
	a0 = ch + -1
bc:
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = base.B2i32(ci == y) | base.B2i32(ci == o)
	if a1 != 0 {
		k = a1
		goto b
	}
	if a0 != 0 {
		aZ = aZ + 4
		a0 = a0 + -1
		goto bc
	}
	k = a1
	goto b
bb:
	ef = m.G14
	ab = base.B2i32(o == ef)
	goto E
a8:
	a6 = e
bd:
	if a6 == 0 {
		goto be
	}
	co = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if co != o {
		a6 = co
		goto bd
	}
	k = ck
	goto b
a9:
	a4 = a3 + 16
	a5 = cl + -1
bf:
	cm = *(*int32)(unsafe.Add(a, uint32(a4)))
	cn = base.B2i32(cm == o)
	if cm == o {
		k = cn
		goto b
	}
	if a5 != 0 {
		a4 = a4 + 4
		a5 = a5 + -1
		goto bf
	}
	k = cn
	goto b
be:
	eg = m.G14
	k = base.B2i32(o == eg)
	goto b
a7:
	cy = m.G1
	Fn3792(m, cy+4128, 403, cy+969)
	a = m.M
	Fn3793(m, l, b+148, b+152, b+156)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cz + 1
bg:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cA + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if aj == 0 {
		goto bi
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3770(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ
	er = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3770(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cJ
	Fn3794(m, l, f, s, g)
	a = m.M
	goto f
bi:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn3987(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn3793(m, ak, b+144, b+140, b+136)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	es = *(*int32)(unsafe.Add(a, uint32(b)+132))
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3794(m, ak, es, et, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3838(m, ak, ev, ew, ex)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	O = h
	P = b + 124
	Q = 409
	R = b + 128
	S = b + 132
	goto k
}
func Fn4013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dn, b, ax, do, V, a9, ay, ba, az, bb, aA, bc, aB, bd, dp, dq int32
	var aC, be, aD, bf, aE, bg, aF, bh, W, dr, ds, dt, du, dv, bi, bj int32
	var aG, bk, aH, dw, bl, bm, aI, z, A, dx, dy, dz, dA, bn, bo, dB int32
	var u, c, r, bp, bq, dC, dD, p, br, bs, bt, bu, dE, dF, dG, dH int32
	var aJ, bv, bw, bx, by, bz, bA, bB, l, dI, aK, v, dJ, bC, aL, bD int32
	var aM, bE, dK, f, s, g, bF, dL, dM, t, bG, bH, bI, dN, dO, bJ int32
	var I, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, X, J, dP, d int32
	var dQ, w, dR, n, dS, dT, dU, K, aN, aO, bV, bW, aP, aQ, bX, aR int32
	var dV, aS, bY, dW, bZ, aT, b0, aU, aV, b1, b2, aW, b3, dX, j, Y int32
	var dY, dZ, d0, d1, Z, b4, x, b5, b6, b7, d2, b8, d3, b9, aa, ca int32
	var cb, cc, cd, d4, ce, d5, cf, d6, d7, d8, e, d9, y, ea, o, eb int32
	var ec, ed, L, aX, aY, cg, ch, aZ, a0, ci, a1, ee, a2, cj, ef, ck int32
	var a3, cl, a4, a5, cm, cn, a6, co, eg, k, ab, eh, ei, cp, cq, cr int32
	var B, ac, ad, ej, ek, ae, cs, ct, cu, cv, af, N, ag, ah, ai, cw int32
	var cx, el, em, en, cy, h, cz, cA, eo, ep, aj, cB, cC, cD, cE, cF int32
	var cG, eq, cH, cI, cJ, er, ak, cK, cL, es, et, eu, ev, ew, ex, a7 int32
	var O, P, Q, R, S, a8, C, D, cM, al, cN, cO, cP, cQ, cR, cS int32
	var E, q, F, am, cT, cU, cV, cW, an, cX, cY, cZ, c0, c1, c2, G int32
	var H, c3, c4, i, ao, c5, c6, ap, c7, c8, aq, c9, da, ar, db, dc int32
	var T, as, ey, ez, eA, at, dd, de, au, df, dg, av, dh, di, aw, dj int32
	var dk, dl, U int32
	var dm, eB, eC int64
	_, _, _ = dt, ek, eA
	dn = m.G0
	b = dn - 160
	m.G0 = b
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	ax = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	eB = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eC
	if l3 == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto g
	}
	if V == 0 {
		goto H
	}
	a9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 38585
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 24710
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, W+98279, b)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if au == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dh {
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = di
	if di != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	dl = m.G1
	Fn3792(m, dl+38539, 434, dl+969)
	a = m.M
	U = 0
i:
	m.G0 = b + 160
	return U
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if at == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 38585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 24710
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, as+98279, b+32)
	a = m.M
	goto g
af:
	T = A + 2
	goto d
ag:
	T = A + 3
	goto d
j:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
ah:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483647), bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bt
	bu = 438
	if p != 0 {
		goto ai
	}
	E = 0
	q = bt
	F = bu
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if an == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	cZ = m.G1
	Fn3792(m, cZ+38539, F, cZ+969)
	a = m.M
	G = 0
	H = E
M:
	if H == 0 {
		i = G
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		i = G
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		i = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = G
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		U = i
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		U = i
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dc
	if dc != 0 {
		U = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	U = i
	goto i
N:
	bi = 0
	bj = (bi - l2) & 3
	if bj == bi {
		aI = l2
		goto aj
	}
	aG = b + 96 + l2<<2
	bk = bj
	aH = l2
ak:
	dw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dw == 0 {
		T = aH
		goto d
	}
	bl = aH + 1
	bm = bk + -1
	if bm != 0 {
		aG = aG + 4
		bk = bm
		aH = bl
		goto ak
	}
	aI = bl
aj:
	if uint32(l2+-1) < 3 {
		goto j
	}
	z = b + 96 + aI<<2
	A = aI
al:
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if dx == 0 {
		T = A
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dy != 0 {
		goto am
	}
	T = A + 1
	goto d
ac:
	du = m.G1
	dv = Fn3958(m, l3, a9, b+64, b+96, l2, V, du+38585)
	a = m.M
	if dv < 0 {
		goto g
	}
	goto N
H:
	if l2 != 4 {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = be + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bf + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bh {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bh + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	goto j
I:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	dp = m.G1
	dq = Fn3958(m, l3, a9, b+64, b+96, l2, V, dp+38585)
	a = m.M
	if dq < 0 {
		goto g
	}
	if 3 < uint32(l2) {
		goto j
	}
	goto N
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto I
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bb + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	goto J
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ba {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ba + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto K
am:
	dz = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dz == 0 {
		goto af
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dA == 0 {
		goto ag
	}
	bn = 4
	bo = A + bn
	if bo != bn {
		z = z + 16
		A = bo
		goto al
	}
	goto j
f:
	c0 = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < c1 {
		G = c0
		H = t
		goto M
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1 + 1
	G = c2
	H = t
	goto M
ai:
	dE = m.G31
	if p == dE {
		goto O
	}
	dF = m.G30
	if p == dF {
		goto O
	}
	dG = m.G5
	if p != dG {
		goto av
	}
O:
	dH = m.G31
	bw = base.B2i32(p == dH)
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	if bw == 0 {
		goto ax
	}
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		i = bz
		goto c
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	i = bB
	goto c
av:
	aJ = 0
	bv = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bv < aJ {
		E = aJ
		q = aJ
		F = bu
		goto e
	}
	bw = bv
	goto aw
ax:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aK = dI
ay:
	v = *(*int32)(unsafe.Add(a, uint32(aK)))
	if v == 0 {
		goto az
	}
	dJ = m.G5
	if v != dJ {
		goto aA
	}
az:
	bC = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bC != 0 {
		aK = bC
		goto ay
	}
	aL = 0
	f = aL
	s = aL
	g = aL
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	t = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if t == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bJ = 0
	I = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483646), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if I != 0 {
		goto aF
	}
	C = bJ
	D = 449
S:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = s
	if al == 0 {
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto u
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto v
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if g == 0 {
		E = t
		q = C
		F = D
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		E = t
		q = C
		F = D
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		E = t
		q = C
		F = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = t
	q = C
	F = D
	goto e
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bD + 1
aG:
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bE + 1
aH:
	dK = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	f = aM
	s = v
	g = dK
	goto aB
aD:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	J = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if J == X {
		d = X
		goto aI
	}
	dP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = dP
aI:
	dQ = m.G77
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = m.G76
	if d == w {
		x = J
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(dR)))
	if d == n {
		x = J
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+84))
	if -1 < dT {
		goto T
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dU&64 == 0 {
		goto T
	}
	if w == 0 {
		goto aJ
	}
	K = 1
	if d == w {
		j = K
		goto a
	}
	if d == n {
		j = K
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aN != 0 {
		goto aK
	}
	aO = d
aL:
	if aO == 0 {
		goto aM
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if bV != w {
		aO = bV
		goto aL
	}
	j = K
a:
	Y = j
x:
	Z = J
	b4 = Y
aN:
	if b4 == 0 {
		goto aO
	}
	x = Z
w:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = b5
	if x == b5 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	d2 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < b8 {
		goto aP
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = b8 + 1
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = s
	if aa == 0 {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	d4 = m.G5
	if g == 0 {
		i = d4
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	d5 = m.G5
	if 1073741823 < ce {
		i = d5
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	d6 = m.G5
	if cf != 0 {
		i = d6
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d7 = m.G5
	i = d7
	goto c
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bO
	if f == bO {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if g == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
aO:
	if Z != 0 {
		goto aQ
	}
	e = 0
aR:
	d9 = m.G64
	y = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = m.G65
	if e == y {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(ea)))
	if e == o {
		goto D
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+84))
	if -1 < ec {
		goto V
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ed&64 == 0 {
		goto V
	}
	if y == 0 {
		goto aS
	}
	L = 1
	if e == y {
		k = L
		goto b
	}
	if e == o {
		k = L
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aX != 0 {
		goto aT
	}
	aY = e
aU:
	if aY == 0 {
		goto aV
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cg != y {
		aY = cg
		goto aU
	}
	k = L
b:
	ab = k
E:
	cp = ab
aW:
	if cp == 0 {
		goto aX
	}
D:
	cq = m.G1
	Fn3792(m, cq+38539, 441, cq+969)
	a = m.M
	Fn3793(m, l, b+156, b+152, b+148)
	a = m.M
	cr = m.Env.PyThreadState_Get(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ad == 0 {
		goto W
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if ej == B {
		goto W
	}
	ek = m.Env.PyException_SetTraceback(m, ad, B)
	a = m.M
W:
	ae = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	*(*int32)(unsafe.Add(a, uint32(cr)+88)) = ad
	if ae == 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	if ac == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
G:
	af = 445
	N = 0
	ag = b + 148
	ah = b + 152
	ai = b + 156
	if B == N {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cw {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cx
	if cx != 0 {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	O = N
	P = ag
	Q = af
	R = ah
	S = ai
k:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	*(*int32)(unsafe.Add(a, uint32(S))) = a8
	*(*int32)(unsafe.Add(a, uint32(P))) = a8
	C = O
	D = Q
	goto S
T:
	dY = m.Env.PyErr_GivenExceptionMatches(m, d, w)
	a = m.M
	if dY == 0 {
		goto aY
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+88))
	x = dZ
	goto w
aJ:
	bZ = 1
	if d == n {
		j = bZ
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aT == 0 {
		goto aZ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if 1 <= b0 {
		goto a0
	}
	Y = 0
	goto x
aM:
	dV = m.G14
	if w == dV {
		j = K
		goto a
	}
	aS = d
a1:
	if aS == 0 {
		goto a2
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if bY != n {
		aS = bY
		goto a1
	}
	j = K
	goto a
aK:
	bW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if !(1 <= bW) {
		Y = 0
		goto x
	}
	aP = aN + 16
	aQ = bW + -1
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = base.B2i32(bX == w) | base.B2i32(bX == n)
	if aR != 0 {
		j = aR
		goto a
	}
	if aQ != 0 {
		aP = aP + 4
		aQ = aQ + -1
		goto a3
	}
	j = aR
	goto a
a2:
	dW = m.G14
	Y = base.B2i32(n == dW)
	goto x
aZ:
	aW = d
a4:
	if aW == 0 {
		goto a5
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if b3 != n {
		aW = b3
		goto a4
	}
	j = bZ
	goto a
a0:
	aU = aT + 16
	aV = b0 + -1
a6:
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b2 = base.B2i32(b1 == n)
	if b1 == n {
		j = b2
		goto a
	}
	if aV != 0 {
		aU = aU + 4
		aV = aV + -1
		goto a6
	}
	j = b2
	goto a
a5:
	dX = m.G14
	j = base.B2i32(n == dX)
	goto a
aY:
	d0 = m.Env.PyErr_GivenExceptionMatches(m, d, n)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+88))
	Z = d1
	b4 = d0
	goto aN
aQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e = d8
	goto aR
aX:
	el = m.G71
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = Fn3791(m, l, em)
	a = m.M
	if en != 0 {
		goto a7
	}
	C = 0
	D = 441
	goto S
V:
	eh = m.Env.PyErr_GivenExceptionMatches(m, e, y)
	a = m.M
	if eh != 0 {
		goto D
	}
	ei = m.Env.PyErr_GivenExceptionMatches(m, e, o)
	a = m.M
	cp = ei
	goto aW
aS:
	ck = 1
	if e == o {
		k = ck
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a3 == 0 {
		goto a8
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 <= cl {
		goto a9
	}
	ab = 0
	goto E
aV:
	ee = m.G14
	if y == ee {
		k = L
		goto b
	}
	a2 = e
ba:
	if a2 == 0 {
		goto bb
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cj != o {
		a2 = cj
		goto ba
	}
	k = L
	goto b
aT:
	ch = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if !(1 <= ch) {
		ab = 0
		goto E
	}
	aZ = aX + 16
	a0 = ch + -1
bc:
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = base.B2i32(ci == y) | base.B2i32(ci == o)
	if a1 != 0 {
		k = a1
		goto b
	}
	if a0 != 0 {
		aZ = aZ + 4
		a0 = a0 + -1
		goto bc
	}
	k = a1
	goto b
bb:
	ef = m.G14
	ab = base.B2i32(o == ef)
	goto E
a8:
	a6 = e
bd:
	if a6 == 0 {
		goto be
	}
	co = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if co != o {
		a6 = co
		goto bd
	}
	k = ck
	goto b
a9:
	a4 = a3 + 16
	a5 = cl + -1
bf:
	cm = *(*int32)(unsafe.Add(a, uint32(a4)))
	cn = base.B2i32(cm == o)
	if cm == o {
		k = cn
		goto b
	}
	if a5 != 0 {
		a4 = a4 + 4
		a5 = a5 + -1
		goto bf
	}
	k = cn
	goto b
be:
	eg = m.G14
	k = base.B2i32(o == eg)
	goto b
a7:
	cy = m.G1
	Fn3792(m, cy+38539, 441, cy+969)
	a = m.M
	Fn3793(m, l, b+148, b+152, b+156)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cz + 1
bg:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cA + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if aj == 0 {
		goto bi
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3770(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ
	er = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3770(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cJ
	Fn3794(m, l, f, s, g)
	a = m.M
	goto f
bi:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn3987(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn3793(m, ak, b+144, b+140, b+136)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	es = *(*int32)(unsafe.Add(a, uint32(b)+132))
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3794(m, ak, es, et, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3838(m, ak, ev, ew, ex)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	O = h
	P = b + 124
	Q = 447
	R = b + 128
	S = b + 132
	goto k
}
func Fn4484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, cK, b, aF, z, aG, ag, aH, ah, aI, ai, aJ, aj, cL, cM, ak int32
	var aK, al, aL, am, aM, A, cN, cO, cP, an, cQ, cR, aN, aO, ao, ap int32
	var cS, aq, ar, r, s, cT, cU, cV, cW, aP, cX, w, c, d, aQ, aR int32
	var cY, cZ, c0, aS, c1, aT, as, c2, aU, aV, c3, c4, c5, c6, aW, c7 int32
	var aX, c8, c9, e, da, aY, at, db, dc, B, aZ, a0, a1, a2, a3, dd int32
	var de, C, D, a4, a5, a6, a7, df, dg, E, dh, F, di, dj, j, a8 int32
	var a9, dk, dl, dm, ba, G, bb, au, bc, bd, be, bf, bg, dn, do, k int32
	var bh, bi, dp, dq, av, H, bj, aw, bk, bl, bm, bn, bo, dr, bp, ds int32
	var bq, dt, du, n, dv, br, dw, bs, dx, dy, dz, dA, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, dB, bC, dC, bD, ax, dD, bE, bF, dE, dF, dG int32
	var dH, bG, dI, bH, dJ, dK, ay, dL, bI, dM, bJ, az, bK, bL, bM, dN int32
	var bN, dO, bO, dP, dQ, aA, f, bP, dR, I, aB, dS, dT, J, bQ, bR int32
	var bS, bT, dU, dV, bU, K, bV, bW, bX, bY, o, dW, bZ, dX, b0, dY int32
	var dZ, p, b1, b2, b3, b4, d0, b5, d1, b6, d2, d3, l, b7, b8, b9 int32
	var d4, d5, ca, L, cb, aC, cc, cd, ce, cf, cg, ch, aD, d6, d7, N int32
	var ci, cj, ck, cl, cm, cn, co, cp, O, P, Q, R, cq, cr, S, T int32
	var U, t, u, g, h, i, cs, V, W, v, ct, cu, X, Y, cv, cw int32
	var q, Z, cx, cy, aa, cz, cA, ab, cB, cC, x, ac, d8, d9, ea, ad int32
	var cD, cE, ae, cF, cG, af, cH, cI, cJ, y int32
	var eb, ec int64
	var ed, ee, ef float64
	_, _ = cP, ea
	aE = 0
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aF = m.G1
	eb = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ec
	if l3 == aE {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto w
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 6309
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24710
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, A+98279, b)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	cJ = m.G1
	Fn4344(m, cJ+6265, 74, cJ+1095)
	a = m.M
	y = 0
g:
	m.G0 = b + 96
	return y
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cE
	if cE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 6309
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 24710
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ac+98279, b+32)
	a = m.M
	goto e
W:
	x = s + 2
	goto d
X:
	x = s + 3
	goto d
Y:
	x = l2 + ap
	goto d
h:
	cX = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[68])))
	if d == aQ {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G36
	if aR != cY {
		goto Z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = cZ & 1
A:
	if as != 0 {
		goto z
	}
	c2 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[69])))
	if d == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = m.G36
	if aV != c3 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4&-6 != 8 {
		goto ab
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = base.B2i32(c5 == 1)
C:
	if ax != 0 {
		goto B
	}
ab:
	dD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[70])))
	if d == bE {
		goto D
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = m.G36
	if bF != dE {
		goto ac
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dF&-6 != 8 {
		goto ad
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = base.B2i32(dG == 2)
E:
	if az != 0 {
		goto D
	}
ad:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		o = bK
		goto o
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	o = bM
o:
	dW = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[71])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b0 == 0 {
		goto ae
	}
	dY = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	p = dY
af:
	if p != 0 {
		goto ag
	}
	b8 = 100
ah:
	g = o
	h = 0
	i = b8
a:
	cs = m.G1
	Fn4344(m, cs+6265, i, cs+1095)
	a = m.M
	V = 0
	W = g
	v = h
F:
	if v == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if W == 0 {
		q = V
		goto q
	}
	X = V
	Y = W
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		q = X
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		q = X
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	q = X
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		y = q
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		y = q
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cC
	if cC != 0 {
		y = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	y = q
	goto g
G:
	aN = 3
	aO = l2 & aN
	if aO == aN {
		ar = l2
		goto aj
	}
	ao = b + 80 + l2<<2
	ap = 0
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cS == 0 {
		goto Y
	}
	aq = ap + 1
	if aO^aq != 3 {
		ao = ao + 4
		ap = aq
		goto ak
	}
	ar = l2 + aq
aj:
	if uint32(l2) < 3 {
		goto h
	}
	r = b + 80 + ar<<2
	s = ar
al:
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if cT == 0 {
		x = s
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cU != 0 {
		goto am
	}
	x = s + 1
	goto d
T:
	an = 0
	cQ = m.G1
	cR = Fn4471(m, l3, aG, b+64, an, b+80, l2, z, cQ+6309, an)
	a = m.M
	if cR < an {
		goto e
	}
	goto G
w:
	if l2 != 3 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto h
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = 0
	cL = m.G1
	cM = Fn4471(m, l3, aG, b+64, aj, b+80, l2, z, cL+6309, aj)
	a = m.M
	if cM < aj {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto G
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto x
U:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	goto y
am:
	cV = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cV == 0 {
		goto W
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cW == 0 {
		goto X
	}
	aP = s + 4
	if aP != 3 {
		r = r + 16
		s = aP
		goto al
	}
	goto h
b:
	g = 0
	h = t
	i = u
	goto a
i:
	g = U
	h = S
	i = T
	goto a
H:
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		S = O
		T = Q
		U = R
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		S = O
		T = Q
		U = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	S = O
	T = Q
	U = R
	goto i
I:
	bP = m.G5
	if f == bP {
		o = bP
		goto o
	}
	dR = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != dR {
		goto at
	}
	if 1073741823 < I {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
au:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	J = m.Env.PyObject_VectorcallMethod(m, dT, b+64, int32(-2147483647), aB)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if J != 0 {
		goto av
	}
	g = f
	h = aB
	i = 96
	goto a
D:
	dN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[73])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bO == 0 {
		goto aw
	}
	dP = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	aA = dP
ax:
	if aA != 0 {
		f = aA
		goto I
	}
	t = 0
	u = 91
	goto b
ac:
	dL = m.G35
	if bF != dL {
		goto ay
	}
	ef = *(*float64)(unsafe.Add(a, uint32(d)+8))
	az = base.F64_eq(ef, float64(2))
	goto E
B:
	dH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[74])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bH == 0 {
		goto az
	}
	dJ = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	ay = dJ
aA:
	if ay != 0 {
		f = ay
		goto I
	}
	t = 0
	u = 89
	goto b
aa:
	dB = m.G35
	if aV != dB {
		goto aB
	}
	ee = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ax = base.F64_eq(ee, float64(1))
	goto C
z:
	c6 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[75])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aX == 0 {
		goto aC
	}
	c8 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	e = c8
aD:
	if e != 0 {
		goto aE
	}
	t = 0
	u = 76
	goto b
Z:
	c0 = m.G35
	if aR == c0 {
		ed = *(*float64)(unsafe.Add(a, uint32(d)+8))
		as = base.F64_eq(ed, float64(0))
		goto A
	}
	aS = 0
	c1 = m.Env.PyObject_RichCompare(m, d, aQ, int32(2))
	a = m.M
	aT = Fn4482(m, c1)
	a = m.M
	if aS <= aT {
		as = aT
		goto A
	}
	t = aS
	u = 75
	goto b
aC:
	c9 = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	e = c9
	goto aD
aE:
	da = m.G5
	if e == da {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
aF:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, dc, b+64, int32(-2147483647), at)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto K
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if B != 0 {
		goto aG
	}
	g = at
	h = e
	i = 78
	goto a
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = 0
	D = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), C)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if D != 0 {
		goto aI
	}
	g = C
	h = e
	i = 79
	goto a
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto j
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	df = m.G5
	dg = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[78])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if w != df {
		goto aJ
	}
	if F == 0 {
		goto aK
	}
	di = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	j = di
aL:
	a8 = 81
	if j == 0 {
		g = C
		h = e
		i = a8
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a9 + 1
aM:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ba = 0
	G = m.Env.PyObject_VectorcallMethod(m, dm, b+64, int32(-2147483646), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto t
	}
	au = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		bd = au
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc
aN:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if G == 0 {
		g = ba
		h = e
		i = a8
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg == 0 {
		bx = G
		goto N
	}
k:
	by = 0
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		V = bz
		W = by
		v = e
		goto F
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	V = bB
	W = by
	v = e
	goto F
N:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto k
aJ:
	if F == 0 {
		goto aO
	}
	dn = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	k = dn
aP:
	bh = 83
	if k == 0 {
		g = C
		h = e
		i = bh
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bi + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	av = 0
	H = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483646), av)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto u
	}
	aw = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		bl = aw
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk
aR:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if H == 0 {
		g = av
		h = e
		i = bh
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	dr = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[78])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bq == 0 {
		goto aS
	}
	dt = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	n = dt
aT:
	if n != 0 {
		goto aU
	}
	g = av
	h = e
	i = 86
	goto a
aK:
	dj = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	j = dj
	goto aL
aO:
	do = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	k = do
	goto aP
aS:
	du = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	n = du
	goto aT
aU:
	dv = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[81])))
	dw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bs == 0 {
		goto aV
	}
	dx = m.G30
	dy = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, n, br, dx)
	a = m.M
	bt = dy
aW:
	bu = 0
	if bu <= bt {
		goto aX
	}
	O = e
	P = n
	Q = 86
	R = bu
	goto H
aV:
	dz = m.G30
	dA = m.Env.PyObject_SetAttr(m, n, br, dz)
	a = m.M
	bt = dA
	goto aW
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	bx = n
	goto N
aB:
	bC = 0
	dC = m.Env.PyObject_RichCompare(m, d, aU, int32(2))
	a = m.M
	bD = Fn4482(m, dC)
	a = m.M
	if bC <= bD {
		ax = bD
		goto C
	}
	t = bC
	u = 88
	goto b
az:
	dK = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	ay = dK
	goto aA
ay:
	bI = 0
	dM = m.Env.PyObject_RichCompare(m, d, bE, int32(2))
	a = m.M
	bJ = Fn4482(m, dM)
	a = m.M
	if bI <= bJ {
		az = bJ
		goto E
	}
	t = bI
	u = 90
	goto b
aw:
	dQ = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	aA = dQ
	goto ax
c:
	o = f
	goto o
at:
	if 1073741823 < I {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bU = 0
	K = m.Env.PyObject_VectorcallMethod(m, dV, b+64, int32(-2147483646), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	if K != 0 {
		goto aZ
	}
	g = f
	h = bU
	i = 98
	goto a
av:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
aZ:
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bY
	if bY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
ae:
	dZ = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	p = dZ
	goto af
l:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
a0:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483647), aD)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if N != 0 {
		goto a1
	}
	g = o
	h = aD
	i = 102
	goto a
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b9 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ca = 0
	L = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483646), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto v
	}
	aC = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		cd = aC
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto v
	}
	cd = cc
a4:
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if L == 0 {
		S = ca
		T = b7
		U = o
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto l
ag:
	b1 = 0
	b2 = m.Env.PySequence_Contains(m, p, d)
	a = m.M
	if !(b1 <= b2) {
		O = b1
		P = p
		Q = 100
		R = o
		goto H
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	if b2 != 1 {
		goto l
	}
	d0 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[71])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b6 == 0 {
		goto a5
	}
	d2 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	l = d2
a6:
	b7 = 101
	if l != 0 {
		goto a2
	}
	b8 = b7
	goto ah
a5:
	d3 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	l = d3
	goto a6
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		cp = cm
		goto a7
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	cp = co
a7:
	X = cp
	Y = o
	goto ai
}
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c1, b, c, c2, c3, aX, aB, c4, c5, c6, c7, aY, aC, c8, aZ int32
	var c9, da, ac, u, a0, aD, db, dc, aE, a1, a2, aF, a3, dd, aG, de int32
	var D, a4, a5, df, dg, dh, a6, d, aH, f, a7, di, dj, dk, dl, a8 int32
	var dm, dn, do, dp, aI, aJ, dq, dr, ds, dt, du, dv, a9, ba, dw, dx int32
	var ad, aK, bb, bc, bd, be, E, bf, bg, bh, dy, dz, dA, dB, dC, ae int32
	var bi, bj, aL, bk, bl, bm, bn, aM, x, bo, dD, h, bp, af, dE, dF int32
	var y, bq, br, bs, bt, dG, bu, aN, dH, bv, dI, dJ, v, dK, dL, dM int32
	var F, bw, bx, by, bz, z, bA, bB, dN, bC, aO, bD, bE, dO, dP, dQ int32
	var dR, bF, dS, dT, i, bG, dU, bH, dV, dW, dX, dY, dZ, bI, bJ, bK int32
	var d0, d1, d2, d3, d4, d5, d6, bL, bM, ag, bN, ah, d7, d8, ai, bO int32
	var bP, G, d9, ea, j, eb, bQ, ec, bR, ed, ee, e, bS, bT, aj, bU int32
	var aP, bV, ef, eg, H, eh, ei, aQ, aR, bW, bX, bY, bZ, I, aS, b0 int32
	var b1, J, b2, b3, b4, b5, aT, b6, b7, b8, aU, b9, ca, ej, ek, el int32
	var em, en, eo, ep, eq, er, cb, cc, cd, ce, cf, cg, ch, K, w, L int32
	var ci, es, et, ak, cj, ck, cl, cm, al, am, an, cn, co, cp, N, O int32
	var P, ao, cq, cr, A, B, C, eu, ev, ew, Q, R, S, T, U, cs int32
	var ct, ap, cu, cv, cw, cx, V, cy, cz, W, cA, cB, aq, cC, cD, ar int32
	var cE, cF, aV, cG, ex, cH, as, at, au, cI, cJ, av, aw, ax, cK, X int32
	var Y, Z, aa, k, l, n, o, p, ay, cL, cM, q, r, ab, s, t int32
	var az, cN, cO, cP, cQ, aA, cR, cS, cT, cU, cV, cW, cX, cY, ey, cZ int32
	var ez, c0 int32
	var eA, eB, aW int64
	_ = et
	g = 0
	c1 = m.G0
	b = c1 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
		c0 = g
	}
ab:
	m.G0 = b + 64
	return c0
h:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c0 = ez
	goto ab
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5467(m, l0)
	a = m.M
	goto h
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aA == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ey == 0 {
		goto i
	}
	cZ = m.G1
	Fn5612(m)
	a = m.M
	Fn5456(m, cZ+7406, ab, cZ+939)
	a = m.M
	goto i
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		q = k
		r = l
		ab = n
		s = o
		t = p
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cL {
		q = k
		r = l
		ab = n
		s = o
		t = p
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cM
	if cM != 0 {
		q = k
		r = l
		ab = n
		s = o
		t = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	q = k
	r = l
	ab = n
	s = o
	t = p
	goto b
d:
	k = 0
	l = X
	n = Y
	o = Z
	p = aa
	goto c
f:
	cK = 0
	X = cK
	Y = aw
	Z = ax
	aa = cK
	goto d
x:
	av = 0
	q = av
	r = av
	ab = cJ
	s = av
	t = av
	goto b
y:
	aw = 203
	ax = 0
	goto f
g:
	cI = 0
	k = as
	l = cI
	n = at
	o = au
	p = cI
	goto c
z:
	if W == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq == 0 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cC {
		goto q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cD
	if cD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ar == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cG {
		cH = aV
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cG + 1
	ex = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cH = ex
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	goto i
A:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs
	if ap == 0 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cu {
		goto s
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cv
	if cv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if Q == 0 {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	V = 0
	if U == V {
		X = V
		Y = R
		Z = S
		aa = T
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		X = V
		Y = R
		Z = S
		aa = T
		goto d
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		X = V
		Y = R
		Z = S
		aa = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	X = V
	Y = R
	Z = S
	aa = T
	goto d
a:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = ev
	R = A
	S = B
	T = C
	U = ew
	cs = eu
	goto A
B:
	A = cq
	B = cr
	C = 0
	goto a
e:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = ao
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	cq = P
	cr = ao
	goto B
C:
	A = cp
	B = 0
	C = ah
	goto a
D:
	ci = m.Env.PyThreadState_Get(m)
	a = m.M
	if L == 0 {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if es == w {
		goto E
	}
	et = m.Env.PyException_SetTraceback(m, L, w)
	a = m.M
E:
	ak = *(*int32)(unsafe.Add(a, uint32(ci)+88))
	*(*int32)(unsafe.Add(a, uint32(ci)+88)) = L
	if ak == 0 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cj {
		goto u
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if K == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	al = 216
	am = b + 56
	an = b + 48
	if w == 0 {
		N = am
		O = an
		P = al
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		N = am
		O = an
		P = al
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		N = am
		O = an
		P = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	N = am
	O = an
	P = al
	goto e
aa:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aW
	cd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aW
	cf = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cf
	if l2 != 0 {
		K = ce
		w = cc
		L = cb
		goto D
	}
	ch = 0
	Q = cd
	R = 215
	S = ch
	T = ch
	U = cf
	cs = cg
	goto A
F:
	i = 0
	Fn5428(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	Fn5428(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	Fn5428(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bG == i {
		bH = i
		goto ad
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = dU
ad:
	dV = m.G65
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.G64
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = Fn5492(m, bH, dY, dW)
	a = m.M
	if dZ == 0 {
		goto ae
	}
	bI = m.G1
	Fn5456(m, bI+7302, 210, bI+939)
	a = m.M
	bJ = b + 56
	bK = b + 48
	Fn5593(m, l1, bJ, b+52, bK)
	a = m.M
	d0 = m.Env.PyThreadState_Get(m)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5484(m, d0, d1, d2, d3)
	a = m.M
	N = bK
	O = bJ
	P = 212
	goto e
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	if l2 != 0 {
		W = bF
		goto z
	}
	goto F
Y:
	c3 = m.G5
	if l2 == c3 {
		goto af
	}
	aX = 198
	aB = 0
	if l2 == aB {
		aw = aX
		ax = aB
		goto f
	}
	c4 = m.G1
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+64609)
	a = m.M
	aw = aX
	ax = aB
	goto f
af:
	c7 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[84])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if aZ == 0 {
		goto ag
	}
	c9 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, aC, aY)
	a = m.M
	ac = c9
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac != 0 {
		goto ai
	}
	cJ = 201
	goto x
ag:
	da = m.Env.PyObject_GetAttr(m, aC, aY)
	a = m.M
	ac = da
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ac
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
aj:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	aE = m.Env.PyObject_VectorcallMethod(m, dc, b, int32(-2147483647), aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if aE == 0 {
		aw = 202
		ax = aD
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aE
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	a3 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[86])))
	aG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[87])))
	de = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aG, de)
	a = m.M
	if D == aF {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		d = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
	d = D
H:
	aH = 205
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto al
	}
	as = d
	at = aH
	au = 0
	goto g
ak:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto am
	}
	df = m.G11
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, a5, dg)
	a = m.M
	if dh == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	a6 = Fn5459(m, aG)
	a = m.M
	if a6 == 0 {
		goto y
	}
	d = a6
	goto H
al:
	a7 = 0
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[88])))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dl = m.Env.PyDict_SetItem(m, f, dj, dk)
	a = m.M
	if !(a7 <= dl) {
		k = d
		l = f
		n = aH
		o = a7
		p = 0
		goto c
	}
	a8 = 0
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[89])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = m.Env.PyDict_SetItem(m, f, dn, do)
	a = m.M
	if !(a8 <= dp) {
		k = d
		l = f
		n = aH
		o = 0
		p = a8
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	dr = m.G28
	if aJ == dr {
		goto I
	}
	if dq&536870912 != 0 {
		goto I
	}
	ds = m.G28
	dt = m.Env.PyType_IsSubtype(m, aJ, ds)
	a = m.M
	if dt == 0 {
		goto an
	}
I:
	du = Fn5609(m, f, aI)
	a = m.M
	a9 = du
ao:
	ba = 0
	if ba <= a9 {
		goto ap
	}
	as = d
	at = 206
	au = ba
	goto g
an:
	dv = Fn5610(m, f, aI)
	a = m.M
	a9 = dv
	goto ao
ap:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G43
	if dw == dx {
		goto aq
	}
	E = d
	bf = 0
	bg = b | 4
	bh = -2147483640
ar:
	eA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(eA, int64(32))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	eB = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eB
	dA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dB
	dC = Fn5445(m, E, bg, bh, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dC
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM != 0 {
		goto as
	}
	cJ = 203
	goto x
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bb + 1
at:
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
au:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	E = aK
	bf = ad
	bg = b
	bh = 9
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		h = aM
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h = dD
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bp + 1
aw:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	y = m.Env.PyObject_VectorcallMethod(m, dF, b, int32(-2147483647), af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	bt = 207
	if y == bs {
		as = x
		at = bt
		au = af
		goto g
	}
	dG = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[91])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bv == 0 {
		goto ax
	}
	dI = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, aN, bu)
	a = m.M
	v = dI
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	if v != 0 {
		goto az
	}
	as = x
	at = 208
	au = af
	goto g
ax:
	dJ = m.Env.PyObject_GetAttr(m, aN, bu)
	a = m.M
	v = dJ
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	dK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	F = m.Env.PyObject_VectorcallMethod(m, dM, b, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	Fn5428(m, x)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	if F == z {
		k = z
		l = z
		n = bt
		o = z
		p = z
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	Fn5583(m, l1, b+44, b+40, b+36)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bC = Fn5611(m, l0, dN, b+60)
	a = m.M
	if bC == 1 {
		goto aA
	}
	if bC != 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = dO
	goto z
aA:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dR
	Fn5477(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
ae:
	d4 = m.G71
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = Fn5584(m, l1, d5)
	a = m.M
	if d6 == 0 {
		bL = 0
		A = 210
		B = bL
		C = bL
		goto a
	}
	bM = m.G1
	Fn5456(m, bM+7302, 210, bM+939)
	a = m.M
	Fn5593(m, l1, b+48, b+52, b+56)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bN {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bN + 1
aB:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[93])))
	ai = m.Env.PyObject_VectorcallMethod(m, d8, b, int32(-2147483647), ah)
	a = m.M
	Fn5428(m, ag)
	a = m.M
	if ai == 0 {
		cp = 214
		goto C
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
R:
	G = 215
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[94])))
	j = Fn5443(m, ea)
	a = m.M
	if j == 0 {
		cp = G
		goto C
	}
	eb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[95])))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bR == 0 {
		goto aC
	}
	ed = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, bQ)
	a = m.M
	e = ed
aD:
	if e == 0 {
		A = G
		B = j
		C = ah
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bU {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bU + 1
aE:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	bV = -2147483647
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[96])))
	H = m.Env.PyObject_VectorcallMethod(m, eg, b, bV, aP)
	a = m.M
	Fn5428(m, aj)
	a = m.M
	if H != 0 {
		goto aF
	}
	A = G
	B = aP
	C = e
	goto a
aC:
	ee = m.Env.PyObject_GetAttr(m, j, bQ)
	a = m.M
	e = ee
	goto aD
aF:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G43
	if eh == ei {
		goto aG
	}
	I = e
	aS = 0
	b0 = b + 4
	b1 = bV
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	J = Fn5445(m, I, b0, b1, 0)
	a = m.M
	Fn5428(m, aS)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	aT = 0
	if J == aT {
		cq = G
		cr = aT
		goto B
	}
	b6 = Fn5611(m, l0, J, b+60)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto V
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if b6 == 1 {
		goto aI
	}
	if b6 != 0 {
		A = G
		B = aT
		C = 0
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+52))
	el = *(*int32)(unsafe.Add(a, uint32(b)+48))
	K = el
	w = ej
	L = ek
	goto D
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bW + 1
aJ:
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bX + 1
aK:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto X
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	I = aQ
	aS = aR
	b0 = b
	b1 = 2
	goto aH
aI:
	em = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = er
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
}
func Fn5993(m *base.Module, l0 int32) int32 {
	a := m.M
	var ci, d, cj, ax, ck, cl, cm, ay, az, N, W, aA, aB, aC, aD, aE int32
	var aF, X, cn, co, cp, cq, Y, aG, Z, aH, cr, aI, aa, cs, aJ, ct int32
	var aK, aL, aM, aN, aO, aP, aQ, ab, h, C, aR, aS, ac, cu, cv, v int32
	var O, k, cw, cx, aT, aU, cy, aV, aW, ad, D, cz, cA, ae, P, af int32
	var ag, Q, R, ah, S, ai, aj, cB, cC, aX, aY, T, cD, U, aZ, a0 int32
	var cE, a1, a2, cF, l, a3, cG, a4, cH, a5, cI, a6, cJ, a7, cK, a8 int32
	var cL, a9, ba, bb, ak, al, bc, cM, cN, cO, bd, cP, am, an, cQ, be int32
	var bf, i, cR, bg, n, cS, bh, cT, bi, cU, bj, cV, bk, cW, bl, cX int32
	var bm, cY, bn, E, bo, bp, bq, br, cZ, c0, bs, c1, c2, c3, c4, ao int32
	var c5, c6, c7, c8, ap, c9, da, bt, db, dc, j, aq, dd, de, w, df int32
	var dg, dh, di, dj, dk, e, x, bu, dl, dm, dn, bv, bw, y, bx, do int32
	var dp, dq, by, bz, z, bA, dr, ds, dt, bB, bC, A, bD, du, dv, dw int32
	var bE, bF, F, dx, dy, dz, dA, o, dB, bG, dC, dD, dE, bH, bI, G int32
	var dF, dG, dH, dI, p, dJ, bJ, dK, dL, dM, bK, bL, H, dN, dO, dP int32
	var dQ, q, dR, bM, dS, dT, dU, bN, bO, I, dV, dW, dX, dY, r, dZ int32
	var bP, d0, d1, d2, bQ, bR, J, d3, d4, d5, d6, s, d7, bS, d8, d9 int32
	var ea, bT, bU, K, eb, ec, ed, ee, t, ef, bV, eg, eh, ei, bW, bX int32
	var L, ej, ek, el, em, u, en, bY, eo, ep, eq, bZ, b0, B, b1, er int32
	var es, et, b2, b3, f, g, b4, b5, b6, ar, as, b7, b8, eu, ev, ew int32
	var at, au, b9, ca, cb, cc, b, c, ex, cd, ey, ez, av, ce, V, eA int32
	var cf, cg, eB, eC, eD, eE, eF, eG, ch, aw int32
	var eH float64
	_, _, _, _, _, _, _, _ = cr, dB, dJ, dR, dZ, d7, ef, en
	ci = m.G0
	d = ci - 256
	m.G0 = d
	cj = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[97])))
	if ax == 0 {
		goto x
	}
	if ax != l0 {
		goto y
	}
	aw = 0
f:
	m.G0 = d + 256
	return aw
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ay {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay + 1
z:
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[97]))) = l0
	N = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[98]))) = N
	W = 0
	if N != 0 {
		goto A
	}
	b = W
	c = 1
a:
	ex = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[97])))
	if cd == 0 {
		goto B
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[98])))
	if b^1|base.B2i32(ez == 0) != 0 {
		V = cd
		goto C
	}
	av = m.G1
	Fn5999(m, av+15975, c, av+864)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[97])))
	if ce == 0 {
		goto c
	}
	V = ce
C:
	eA = m.G1
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[97]))) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
c:
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[97])))
	if eG != 0 {
		goto D
	}
	ch = -1
E:
	aw = ch
	goto f
y:
	ck = m.G1
	cl = m.G6
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+93462)
	a = m.M
	aw = -1
	goto f
A:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
F:
	aB = m.G1
	aC = m.Env.PyImport_AddModuleRef(m, aB+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[99]))) = aC
	if aC == 0 {
		b = W
		c = 1
		goto a
	}
	aD = m.G1
	aE = m.Env.PyImport_AddModuleRef(m, aD+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[100]))) = aE
	if aE == 0 {
		b = W
		c = 1
		goto a
	}
	aF = 0
	X = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	co = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	cp = m.Env.PyObject_SetAttrString(m, cn, X+83040, co)
	a = m.M
	if !(aF <= cp) {
		b = aF
		c = 1
		goto a
	}
	cq = m.G7
	Y = *(*int32)(unsafe.Add(a, uint32(cq)))
	if Y&-65536 == 51314688 {
		goto G
	}
	aG = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(Y) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(Y)>>(uint(aG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z + 15980
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z + 50801
	aH = d + 48
	cr = m.Env.PyOS_snprintf(m, aH, int32(200), Z+74492, d+aG)
	a = m.M
	aI = 1
	aa = 0
	cs = m.Env.PyErr_WarnEx(m, aa, aH, aI)
	a = m.M
	if cs < aa {
		b = aa
		c = aI
		goto a
	}
G:
	aJ = 0
	ct = m.G1
	aK = m.Env.PyTuple_New(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[101]))) = aK
	if aK == 0 {
		b = aJ
		c = 1
		goto a
	}
	aL = 0
	aM = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, aM+98896, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[102]))) = aN
	if aN == 0 {
		b = aL
		c = 1
		goto a
	}
	aO = 0
	aP = m.G1
	aQ = m.Env.PyUnicode_FromStringAndSize(m, aP+98896, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103]))) = aQ
	if aQ == 0 {
		b = aO
		c = 1
		goto a
	}
	ab = 0
	h = m.Env.PyBytes_FromStringAndSize(m, ab, int32(1392))
	a = m.M
	if h == ab {
		b = ab
		c = 1
		goto a
	}
	C = h + 16
	aR = 0
	aS = aR
	ac = aR
H:
	cu = m.G1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+419872+ac))))
	v = aS
	O = cv | 65280
	k = ac + 1
I:
	if O&1 == 0 {
		goto J
	}
	cw = m.G1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+419872+k))))
	*(*uint8)(unsafe.Add(a, uint32(C+v))) = uint8(cx)
	aT = 1
	Q = v + aT
	R = k + aT
K:
	if 1392 <= uint32(Q) {
		goto L
	}
	if O&512 == 0 {
		aS = Q
		ac = R
		goto H
	}
	v = Q
	O = int32(uint32(O) >> 1)
	k = R
	goto I
L:
	if R != 765 {
		goto M
	}
	ah = 0
	S = ah
	ai = ah
	aj = ah
N:
	cB = m.G1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+419664+S))))
	aX = cC & 31
	aY = 0
	T = m.Env.PyUnicode_DecodeUTF8(m, C+aj, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = T
	if T == aY {
		U = T
		goto g
	}
	if uint32(ai) < 2 {
		U = T
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	U = cD
g:
	if U != 0 {
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	b = 0
	c = 1
	goto a
J:
	aU = k + 2
	cy = m.G1
	aV = cy + 419872 + k
	aW = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	ad = aW & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	if aW <= -1 {
		goto P
	}
	ae = aU
	P = D
	af = ad
i:
	ag = P + 3
	if ag == 0 {
		goto Q
	}
	base.MemoryCopy(m, C+v, C+(v-(af+P))+-3, ag)
Q:
	Q = ag + v
	R = ae
	goto K
P:
	if !(base.I32_extend8_s(D) < 0) {
		ae = aU
		P = D & 31
		af = D<<2&384 + ad
		goto i
	}
	cz = m.G1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+419872+k+2))))
	ae = k + 3
	P = cA
	af = D<<7&16256 + ad
	goto i
j:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = cb
	c = cc
	goto a
M:
	eu = m.G1
	ev = m.G6
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	m.Env.PyErr_SetString(m, ew, eu+73750)
	a = m.M
	at = 1
	au = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		b = au
		c = at
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		b = au
		c = at
		goto a
	}
	cb = au
	cc = at
	goto j
R:
	cF = m.G1
	l = C + a1
	a3 = m.Env.PyBytes_FromStringAndSize(m, l, int32(113))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[104]))) = a3
	if a3 == 0 {
		goto d
	}
	cG = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, l+113, int32(214))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[105]))) = a4
	if a4 == 0 {
		goto d
	}
	cH = m.G1
	a5 = m.Env.PyBytes_FromStringAndSize(m, l+327, int32(86))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[106]))) = a5
	if a5 == 0 {
		goto d
	}
	cI = m.G1
	a6 = m.Env.PyBytes_FromStringAndSize(m, l+413, int32(94))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[107]))) = a6
	if a6 == 0 {
		goto d
	}
	cJ = m.G1
	a7 = m.Env.PyBytes_FromStringAndSize(m, l+507, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[108]))) = a7
	if a7 == 0 {
		goto d
	}
	cK = m.G1
	a8 = m.Env.PyBytes_FromStringAndSize(m, l+723, int32(177))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[109]))) = a8
	if a8 == 0 {
		goto d
	}
	cL = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, l+900, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[110]))) = a9
	if a9 == 0 {
		goto d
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
	ak = 112
S:
	al = 1
	bc = 0
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM+820372+ak)))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		b = bc
		c = al
		goto a
	}
	bd = ak + 4
	if bd != 348 {
		ak = bd
		goto S
	}
	cP = m.G1
	am = cP + 820720
	an = -152
T:
	cQ = m.G1
	eH = *(*float64)(unsafe.Add(a, uint32(cQ+420640+an+152)))
	be = m.Env.PyFloat_FromDouble(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = be
	if be == 0 {
		b = bc
		c = al
		goto a
	}
	bf = an + 8
	if bf != 0 {
		am = am + 4
		an = bf
		goto T
	}
	i = 0
	cR = m.G1
	bg = m.Env.PyLong_FromLong(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[111]))) = bg
	if bg == i {
		b = i
		c = al
		goto a
	}
	n = 1
	cS = m.G1
	bh = m.Env.PyLong_FromLong(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[112]))) = bh
	if bh == 0 {
		b = i
		c = n
		goto a
	}
	cT = m.G1
	bi = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[113]))) = bi
	if bi == 0 {
		b = i
		c = n
		goto a
	}
	cU = m.G1
	bj = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[114]))) = bj
	if bj == 0 {
		b = i
		c = n
		goto a
	}
	cV = m.G1
	bk = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[115]))) = bk
	if bk == 0 {
		b = i
		c = n
		goto a
	}
	cW = m.G1
	bl = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[116]))) = bl
	if bl == 0 {
		b = i
		c = n
		goto a
	}
	cX = m.G1
	bm = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[117]))) = bm
	if bm == 0 {
		b = i
		c = n
		goto a
	}
	cY = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	bn = 1
	E = m.Env.PyTuple_Pack(m, bn, d)
	a = m.M
	if E == 0 {
		goto U
	}
	bo = m.G1
	bp = Fn5994(m, 0, bo+707920, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[118]))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bq {
		bs = bp
		goto V
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = br
	if br != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[118])))
	bs = c0
V:
	if bs != 0 {
		goto l
	}
U:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto l
	}
	b = bn
	c = 1
	goto a
O:
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(cE+820372+S+112))) = U
	a1 = aj + aX
	a2 = ai + 1
	if a2 != 52 {
		S = S + 4
		ai = a2
		aj = a1
		goto N
	}
	goto R
d:
	ar = 1
	as = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		b = as
		c = ar
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 == 0 {
		cb = as
		cc = ar
		goto j
	}
	b = as
	c = ar
	goto a
l:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 != 0 {
		goto e
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[119])))
	if c4 == 0 {
		goto X
	}
	ao = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[120])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[121])))
	c8 = m.Env.PyObject_SetAttr(m, c5, c6, c7)
	a = m.M
	if c8 < 0 {
		goto e
	}
X:
	ap = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ap == 0 {
		goto e
	}
	c9 = m.G1
	da = m.Env.PyDict_GetItemString(m, ap, c9+15980)
	a = m.M
	if da != 0 {
		goto Y
	}
	bt = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[97])))
	dc = m.Env.PyDict_SetItemString(m, ap, bt+15980, db)
	a = m.M
	if dc < 0 {
		goto e
	}
Y:
	j = m.G1
	aq = m.G9
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123]))) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124]))) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125]))) = j + 820680
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126]))) = j + 820628
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127]))) = j + 820600
	dd = Fn5995(m)
	a = m.M
	if dd < 0 {
		goto e
	}
	de = Fn5996(m)
	a = m.M
	if de < 0 {
		goto e
	}
	w = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dk
	e = 1
	x = Fn5997(m, d+48)
	a = m.M
	if x != 0 {
		goto Z
	}
	b = e
	c = 24
	goto a
e:
	b6 = 1
	b = b6
	c = b6
	goto a
Z:
	bu = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[98])))
	dm = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[134])))
	dn = m.Env.PyDict_SetItem(m, dl, dm, x)
	a = m.M
	if 0 <= dn {
		goto aa
	}
	f = x
	g = 24
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		b = e
		c = g
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		b = e
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = e
	c = g
	goto a
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = m.Env.PyFloat_FromDouble(m, float64(0.3333333333333333))
	a = m.M
	if y == 0 {
		b = e
		c = 29
		goto a
	}
	bx = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[98])))
	dp = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[135])))
	dq = m.Env.PyDict_SetItem(m, do, dp, y)
	a = m.M
	if !(0 <= dq) {
		f = y
		g = 29
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = m.Env.PyFloat_FromDouble(m, float64(0.16666666666666666))
	a = m.M
	if z == 0 {
		b = e
		c = 30
		goto a
	}
	bA = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[98])))
	ds = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[136])))
	dt = m.Env.PyDict_SetItem(m, dr, ds, z)
	a = m.M
	if !(0 <= dt) {
		f = z
		g = 30
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = m.Env.PyFloat_FromDouble(m, float64(0.6666666666666666))
	a = m.M
	if A == 0 {
		b = e
		c = 31
		goto a
	}
	bD = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[98])))
	dv = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[137])))
	dw = m.Env.PyDict_SetItem(m, du, dv, A)
	a = m.M
	if !(0 <= dw) {
		f = A
		g = 31
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	F = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	dz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	dA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[139])))
	o = Fn5998(m, F+707808, dx, dy, dz, dA)
	a = m.M
	if o == 0 {
		b = e
		c = 40
		goto a
	}
	dB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	bG = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[98])))
	dD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[128])))
	dE = m.Env.PyDict_SetItem(m, dC, dD, o)
	a = m.M
	if !(0 <= dE) {
		f = o
		g = 40
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	G = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	dG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	dH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
	dI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	p = Fn5998(m, G+707824, dF, dG, dH, dI)
	a = m.M
	if p == 0 {
		b = e
		c = 46
		goto a
	}
	dJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	bJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[98])))
	dL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[129])))
	dM = m.Env.PyDict_SetItem(m, dK, dL, p)
	a = m.M
	if !(0 <= dM) {
		f = p
		g = 46
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	H = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130])))
	dO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	dP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[141])))
	q = Fn5998(m, H+707840, dN, dO, dP, dQ)
	a = m.M
	if q == 0 {
		b = e
		c = 75
		goto a
	}
	dR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	bM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[98])))
	dT = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[130])))
	dU = m.Env.PyDict_SetItem(m, dS, dT, q)
	a = m.M
	if !(0 <= dU) {
		f = q
		g = 75
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	I = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[138])))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[142])))
	r = Fn5998(m, I+707856, dV, dW, dX, dY)
	a = m.M
	if r == 0 {
		b = e
		c = 99
		goto a
	}
	dZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	bP = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[98])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[131])))
	d2 = m.Env.PyDict_SetItem(m, d0, d1, r)
	a = m.M
	if !(0 <= d2) {
		f = r
		g = 99
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	J = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[143])))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[138])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[144])))
	s = Fn5998(m, J+707872, d3, d4, d5, d6)
	a = m.M
	if s == 0 {
		b = e
		c = 109
		goto a
	}
	d7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bS = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[98])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[143])))
	ea = m.Env.PyDict_SetItem(m, d8, d9, s)
	a = m.M
	if !(0 <= ea) {
		f = s
		g = 109
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto u
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	K = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145])))
	t = Fn5998(m, K+707888, eb, ec, ed, ee)
	a = m.M
	if t == 0 {
		b = e
		c = 125
		goto a
	}
	ef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	bV = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[98])))
	eh = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[132])))
	ei = m.Env.PyDict_SetItem(m, eg, eh, t)
	a = m.M
	if !(0 <= ei) {
		f = t
		g = 125
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	L = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[133])))
	ek = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[138])))
	el = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	u = Fn5998(m, L+707904, ej, ek, el, em)
	a = m.M
	if u == 0 {
		b = e
		c = 145
		goto a
	}
	en = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	bY = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[98])))
	ep = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[133])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, u)
	a = m.M
	if !(0 <= eq) {
		f = u
		g = 145
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		goto e
	}
	b1 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[98])))
	es = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[147])))
	et = m.Env.PyDict_SetItem(m, er, es, B)
	a = m.M
	if !(0 <= et) {
		f = B
		g = 1
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b2 {
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b3
	if b3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
B:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto c
	}
	eC = m.G1
	eD = m.G3
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+15975)
	a = m.M
	goto c
D:
	ch = 0
	goto E
}
func Fn6344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, b, au, cM, L, av, ac, aw, ad, ax, cN, ay, cO, ae, az, af int32
	var aA, N, cP, cQ, cR, cS, aB, cT, aC, ag, ah, aD, cU, aE, aF, ai int32
	var u, v, cV, cW, cX, cY, aG, cZ, n, aj, c0, aH, c1, aI, c2, c3 int32
	var j, c4, aJ, aK, o, c5, aL, aM, aN, c, c6, aO, aP, p, aQ, aR int32
	var aS, O, c7, aT, q, c8, P, ak, aU, aV, aW, aX, w, D, aY, aZ int32
	var a0, E, a1, a2, a3, a4, a5, a6, a7, a8, a9, Q, c9, al, r, da int32
	var ba, am, bb, an, bc, db, s, d, e, bd, dc, ao, dd, F, be, bf int32
	var de, df, dg, bg, dh, di, ap, bh, bi, dj, dk, x, bj, bk, R, aq int32
	var dl, dm, dn, bl, bm, do, dp, f, bn, bo, bp, bq, dq, dr, G, br int32
	var ar, bs, bt, bu, bv, bw, bx, ds, by, dt, bz, du, dv, g, bA, bB int32
	var bC, dw, dx, H, bD, as, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, dy, bR, dz, bS, dA, dB, dC, bT, dD, dE, dF, dG, y int32
	var bU, bV, bW, bX, I, bY, z, A, k, B, dH, bZ, dI, dJ, dK, b0 int32
	var dL, dM, dN, dO, h, b1, b2, b3, b4, dP, dQ, dR, dS, dT, at, b5 int32
	var b6, dU, S, t, b7, T, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, U, cl, cm, cn, co, cp, cq, cr, i, V, cs, ct, l int32
	var W, cu, cv, cw, cx, cy, cz, cA, cB, C, X, cC, cD, Y, cE, cF int32
	var J, Z, dV, dW, dX, aa, cG, cH, ab, cI, cJ, cK, K int32
	var dY int64
	_, _ = cR, dX
	cL = m.G0
	b = cL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	dY = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dY
	if l3 == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto D
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto E
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 24710
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, N+98279, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	cK = m.G1
	Fn6214(m, cK+11541, 75, cK+2050)
	a = m.M
	K = 0
g:
	m.G0 = b + 96
	return K
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		goto f
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cH
	if cH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24710
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, Z+98279, b+32)
	a = m.M
	goto e
ae:
	J = u + 2
	goto c
af:
	J = u + 3
	goto c
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	c0 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[150])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aI == aj {
		goto ag
	}
	c2 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, n, aH)
	a = m.M
	j = c2
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto ai
	}
	l = 0
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	cy = m.G1
	Fn6214(m, cy+11541, 76, cy+2050)
	a = m.M
	C = 0
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto m
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		K = C
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		K = C
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		K = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	K = C
	goto g
G:
	aC = (2 - l2) & 3
	if aC == 0 {
		ai = l2
		goto aj
	}
	ag = l2
	ah = b + 64 + l2<<2
	aD = aC
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cU == 0 {
		J = ag
		goto c
	}
	aE = ag + 1
	aF = aD + -1
	if aF != 0 {
		ag = aE
		ah = ah + 4
		aD = aF
		goto ak
	}
	ai = aE
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = ai
	v = b + 64 + ai<<2
al:
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if cV == 0 {
		J = u
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cW != 0 {
		goto am
	}
	J = u + 1
	goto c
ab:
	cS = m.G1
	aB = 0
	cT = Fn6335(m, l3, av, b+72, b+64, l2, L, cS+11685, aB)
	a = m.M
	if cT < aB {
		goto e
	}
	goto G
D:
	if l2 != 2 {
		goto ad
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto h
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	cN = m.G1
	ay = 0
	cO = Fn6335(m, l3, av, b+72, b+64, l2, L, cN+11685, ay)
	a = m.M
	if cO < ay {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
ac:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto E
am:
	cX = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cX == 0 {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cY == 0 {
		goto af
	}
	aG = u + 4
	if aG != 2 {
		u = aG
		v = v + 16
		goto al
	}
	goto h
ag:
	c3 = m.Env.PyObject_GetAttr(m, n, aH)
	a = m.M
	j = c3
	goto ah
b:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		C = cz
		goto F
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	C = cB
	goto F
ai:
	c4 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[151])))
	o = m.Env.X_PyType_Lookup(m, aJ, aK)
	a = m.M
	if o == 0 {
		goto ar
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c5)+136))
	if aL != 0 {
		goto as
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		c = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM + 1
	c = o
H:
	c6 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[152])))
	p = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if p == 0 {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+136))
	if aR != 0 {
		goto au
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	aT = aQ
	q = p
aw:
	c8 = m.G43
	if aT == c8 {
		goto ax
	}
	w = 0
	D = q
	aY = b + 76
	aZ = -2147483648
ay:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	E = Fn6204(m, D, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if w == a0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	if E == a5 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	al = c9
az:
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	if r == 0 {
		goto aA
	}
	da = m.G5
	if r != da {
		goto aB
	}
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if ba != 0 {
		al = ba
		goto az
	}
	am = 0
	s = am
	d = am
	e = am
aC:
	bd = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[153])))
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[154])))
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dc, ao, dd)
	a = m.M
	if F == 0 {
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		x = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = be + 1
	x = F
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bj = b + 76
	bk = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[155])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[156])))
	if aq != dl {
		goto aE
	}
	bl = 24
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(R+bl)))
	if bm == 0 {
		goto M
	}
	do = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, bj, -2147483646, 0)
	a = m.M
	f = do
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	bp = 77
	if f == 0 {
		I = bp
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	G = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br < 1073741824 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
p:
	if G == 0 {
		I = bp
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	ds = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[158])))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bz == bx {
		goto aJ
	}
	du = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	g = du
aK:
	bA = 78
	if g == 0 {
		I = bA
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
aL:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	H = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD < 1073741824 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
q:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	if H == bH {
		I = bA
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	if e == bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	dy = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[160])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dz)+64))
	if bS != 0 {
		goto aN
	}
	dA = m.Env.PyObject_Call(m, c, bR, int32(0))
	a = m.M
	y = dA
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if y == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto b
	}
	cr = y
aO:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto b
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		l = i
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		l = i
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	if ct != 0 {
		l = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	l = i
	goto i
d:
	bY = m.G1
	Fn6214(m, bY+11541, I, bY+2050)
	a = m.M
	Fn6345(m, Q, b+92, b+88, b+84)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	B = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if B == 0 {
		t = k
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	if bZ != 0 {
		goto aP
	}
	dI = m.Env.PyObject_Call(m, c, B, int32(0))
	a = m.M
	h = dI
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if h == 0 {
		t = k
		goto v
	}
	dP = m.G31
	if h == dP {
		goto V
	}
	dQ = m.G30
	if h == dQ {
		goto V
	}
	dR = m.G5
	if h != dR {
		goto aQ
	}
V:
	dS = m.G31
	at = base.B2i32(h == dS)
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if at < 0 {
		t = k
		goto v
	}
	if at != 0 {
		goto aS
	}
	dU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, dU, z, A, k)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	t = S
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	if T == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if d == 0 {
		i = t
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		i = t
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = t
	goto a
u:
	i = 0
	goto a
X:
	I = 77
	goto d
ar:
	dj = m.G4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetObject(m, dk, aK)
	a = m.M
	goto u
as:
	aN = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, o, j, aJ)
	a = m.M
	if aN == 0 {
		goto u
	}
	c = aN
	goto H
o:
	ap = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		i = ap
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		i = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = ap
	goto a
at:
	dh = m.G4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetObject(m, di, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto o
au:
	O = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, p, j, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	if O == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = c7
	q = O
	goto aw
ax:
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + 1
aT:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto Y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	w = ak
	D = P
	aY = b + 72
	aZ = 1
	goto ay
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
aV:
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
aW:
	db = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	d = db
	e = an
	goto aC
aD:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aX
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bf, df)
	a = m.M
	if dg == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bg = Fn6217(m, ao)
	a = m.M
	if bg != 0 {
		x = bg
		goto L
	}
	goto X
M:
	dp = m.Env.PyObject_VectorcallDict(m, R, bj, int32(-2147483646), int32(0))
	a = m.M
	f = dp
	goto aG
aE:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if dm&8 == 0 {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	bl = dn
	goto aF
aI:
	ar = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bt = ar
aZ:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto p
aY:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
	goto aZ
aJ:
	dv = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	g = dv
	goto aK
aM:
	as = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bF = as
a1:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto q
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE
	goto a1
aN:
	dB = m.G1
	dC = m.Env.Py_EnterRecursiveCall(m, dB+15237)
	a = m.M
	if dC != 0 {
		goto Z
	}
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, c, bR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bT != 0 {
		y = bT
		goto Q
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD != 0 {
		goto Z
	}
	dE = m.G1
	dF = m.G12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+46857)
	a = m.M
Z:
	y = 0
	goto Q
aS:
	if z == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	U = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = s
	if U == 0 {
		goto B
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		goto B
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	if cm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if d == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto b
	}
	cr = d
	goto aO
aP:
	dJ = m.G1
	dK = m.Env.Py_EnterRecursiveCall(m, dJ+15237)
	a = m.M
	if dK != 0 {
		goto aa
	}
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b0 != 0 {
		h = b0
		goto S
	}
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL != 0 {
		goto aa
	}
	dM = m.G1
	dN = m.G12
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	m.Env.PyErr_SetString(m, dO, dM+46857)
	a = m.M
aa:
	h = 0
	goto S
aQ:
	dT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	at = dT
	goto aR
}
func Fn6347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, b, au, cM, L, av, ac, aw, ad, ax, cN, ay, cO, ae, az, af int32
	var aA, N, cP, cQ, cR, cS, aB, cT, aC, ag, ah, aD, cU, aE, aF, ai int32
	var u, v, cV, cW, cX, cY, aG, cZ, n, aj, c0, aH, c1, aI, c2, c3 int32
	var j, c4, aJ, aK, o, c5, aL, aM, aN, c, c6, aO, aP, p, aQ, aR int32
	var aS, O, c7, aT, q, c8, P, ak, aU, aV, aW, aX, w, D, aY, aZ int32
	var a0, E, a1, a2, a3, a4, a5, a6, a7, a8, a9, Q, c9, al, r, da int32
	var ba, am, bb, an, bc, db, s, d, e, bd, dc, ao, dd, F, be, bf int32
	var de, df, dg, bg, dh, di, ap, bh, bi, dj, dk, x, bj, bk, R, aq int32
	var dl, dm, dn, bl, bm, do, dp, f, bn, bo, bp, bq, dq, dr, G, br int32
	var ar, bs, bt, bu, bv, bw, bx, ds, by, dt, bz, du, dv, g, bA, bB int32
	var bC, dw, dx, H, bD, as, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, dy, bR, dz, bS, dA, dB, dC, bT, dD, dE, dF, dG, y int32
	var bU, bV, bW, bX, I, bY, z, A, k, B, dH, bZ, dI, dJ, dK, b0 int32
	var dL, dM, dN, dO, h, b1, b2, b3, b4, dP, dQ, dR, dS, dT, at, b5 int32
	var b6, dU, S, t, b7, T, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, U, cl, cm, cn, co, cp, cq, cr, i, V, cs, ct, l int32
	var W, cu, cv, cw, cx, cy, cz, cA, cB, C, X, cC, cD, Y, cE, cF int32
	var J, Z, dV, dW, dX, aa, cG, cH, ab, cI, cJ, cK, K int32
	var dY int64
	_, _ = cR, dX
	cL = m.G0
	b = cL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	dY = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dY
	if l3 == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto D
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto E
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 40939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 24710
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, N+98279, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	cK = m.G1
	Fn6214(m, cK+40789, 80, cK+2050)
	a = m.M
	K = 0
g:
	m.G0 = b + 96
	return K
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		goto f
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cH
	if cH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 40939
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24710
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, Z+98279, b+32)
	a = m.M
	goto e
ae:
	J = u + 2
	goto c
af:
	J = u + 3
	goto c
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	c0 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[150])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aI == aj {
		goto ag
	}
	c2 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, n, aH)
	a = m.M
	j = c2
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto ai
	}
	l = 0
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	cy = m.G1
	Fn6214(m, cy+40789, 81, cy+2050)
	a = m.M
	C = 0
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto m
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		K = C
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		K = C
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		K = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	K = C
	goto g
G:
	aC = (2 - l2) & 3
	if aC == 0 {
		ai = l2
		goto aj
	}
	ag = l2
	ah = b + 64 + l2<<2
	aD = aC
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cU == 0 {
		J = ag
		goto c
	}
	aE = ag + 1
	aF = aD + -1
	if aF != 0 {
		ag = aE
		ah = ah + 4
		aD = aF
		goto ak
	}
	ai = aE
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = ai
	v = b + 64 + ai<<2
al:
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if cV == 0 {
		J = u
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cW != 0 {
		goto am
	}
	J = u + 1
	goto c
ab:
	cS = m.G1
	aB = 0
	cT = Fn6335(m, l3, av, b+72, b+64, l2, L, cS+40939, aB)
	a = m.M
	if cT < aB {
		goto e
	}
	goto G
D:
	if l2 != 2 {
		goto ad
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto h
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	cN = m.G1
	ay = 0
	cO = Fn6335(m, l3, av, b+72, b+64, l2, L, cN+40939, ay)
	a = m.M
	if cO < ay {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
ac:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto E
am:
	cX = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cX == 0 {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cY == 0 {
		goto af
	}
	aG = u + 4
	if aG != 2 {
		u = aG
		v = v + 16
		goto al
	}
	goto h
ag:
	c3 = m.Env.PyObject_GetAttr(m, n, aH)
	a = m.M
	j = c3
	goto ah
b:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		C = cz
		goto F
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	C = cB
	goto F
ai:
	c4 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[151])))
	o = m.Env.X_PyType_Lookup(m, aJ, aK)
	a = m.M
	if o == 0 {
		goto ar
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c5)+136))
	if aL != 0 {
		goto as
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		c = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM + 1
	c = o
H:
	c6 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[152])))
	p = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if p == 0 {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+136))
	if aR != 0 {
		goto au
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	aT = aQ
	q = p
aw:
	c8 = m.G43
	if aT == c8 {
		goto ax
	}
	w = 0
	D = q
	aY = b + 76
	aZ = -2147483648
ay:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	E = Fn6204(m, D, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if w == a0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	if E == a5 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	al = c9
az:
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	if r == 0 {
		goto aA
	}
	da = m.G5
	if r != da {
		goto aB
	}
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if ba != 0 {
		al = ba
		goto az
	}
	am = 0
	s = am
	d = am
	e = am
aC:
	bd = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[153])))
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[154])))
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dc, ao, dd)
	a = m.M
	if F == 0 {
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		x = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = be + 1
	x = F
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bj = b + 76
	bk = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[155])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[156])))
	if aq != dl {
		goto aE
	}
	bl = 24
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(R+bl)))
	if bm == 0 {
		goto M
	}
	do = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, bj, -2147483646, 0)
	a = m.M
	f = do
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	bp = 82
	if f == 0 {
		I = bp
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	G = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br < 1073741824 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
p:
	if G == 0 {
		I = bp
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	ds = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[158])))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bz == bx {
		goto aJ
	}
	du = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	g = du
aK:
	bA = 83
	if g == 0 {
		I = bA
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
aL:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	H = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD < 1073741824 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
q:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	if H == bH {
		I = bA
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	if e == bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	dy = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[160])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dz)+64))
	if bS != 0 {
		goto aN
	}
	dA = m.Env.PyObject_Call(m, c, bR, int32(0))
	a = m.M
	y = dA
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if y == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto b
	}
	cr = y
aO:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto b
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		l = i
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		l = i
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	if ct != 0 {
		l = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	l = i
	goto i
d:
	bY = m.G1
	Fn6214(m, bY+40789, I, bY+2050)
	a = m.M
	Fn6345(m, Q, b+92, b+88, b+84)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	B = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if B == 0 {
		t = k
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	if bZ != 0 {
		goto aP
	}
	dI = m.Env.PyObject_Call(m, c, B, int32(0))
	a = m.M
	h = dI
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if h == 0 {
		t = k
		goto v
	}
	dP = m.G31
	if h == dP {
		goto V
	}
	dQ = m.G30
	if h == dQ {
		goto V
	}
	dR = m.G5
	if h != dR {
		goto aQ
	}
V:
	dS = m.G31
	at = base.B2i32(h == dS)
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if at < 0 {
		t = k
		goto v
	}
	if at != 0 {
		goto aS
	}
	dU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, dU, z, A, k)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	t = S
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	if T == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if d == 0 {
		i = t
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		i = t
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = t
	goto a
u:
	i = 0
	goto a
X:
	I = 82
	goto d
ar:
	dj = m.G4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetObject(m, dk, aK)
	a = m.M
	goto u
as:
	aN = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, o, j, aJ)
	a = m.M
	if aN == 0 {
		goto u
	}
	c = aN
	goto H
o:
	ap = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		i = ap
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		i = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = ap
	goto a
at:
	dh = m.G4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetObject(m, di, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto o
au:
	O = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, p, j, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	if O == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = c7
	q = O
	goto aw
ax:
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + 1
aT:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto Y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	w = ak
	D = P
	aY = b + 72
	aZ = 1
	goto ay
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
aV:
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
aW:
	db = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	d = db
	e = an
	goto aC
aD:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aX
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bf, df)
	a = m.M
	if dg == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bg = Fn6217(m, ao)
	a = m.M
	if bg != 0 {
		x = bg
		goto L
	}
	goto X
M:
	dp = m.Env.PyObject_VectorcallDict(m, R, bj, int32(-2147483646), int32(0))
	a = m.M
	f = dp
	goto aG
aE:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if dm&8 == 0 {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	bl = dn
	goto aF
aI:
	ar = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bt = ar
aZ:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto p
aY:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
	goto aZ
aJ:
	dv = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	g = dv
	goto aK
aM:
	as = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bF = as
a1:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto q
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE
	goto a1
aN:
	dB = m.G1
	dC = m.Env.Py_EnterRecursiveCall(m, dB+15237)
	a = m.M
	if dC != 0 {
		goto Z
	}
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, c, bR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bT != 0 {
		y = bT
		goto Q
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD != 0 {
		goto Z
	}
	dE = m.G1
	dF = m.G12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+46857)
	a = m.M
Z:
	y = 0
	goto Q
aS:
	if z == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	U = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = s
	if U == 0 {
		goto B
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		goto B
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	if cm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if d == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto b
	}
	cr = d
	goto aO
aP:
	dJ = m.G1
	dK = m.Env.Py_EnterRecursiveCall(m, dJ+15237)
	a = m.M
	if dK != 0 {
		goto aa
	}
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b0 != 0 {
		h = b0
		goto S
	}
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL != 0 {
		goto aa
	}
	dM = m.G1
	dN = m.G12
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	m.Env.PyErr_SetString(m, dO, dM+46857)
	a = m.M
aa:
	h = 0
	goto S
aQ:
	dT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	at = dT
	goto aR
}
func Fn6348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, b, au, cM, L, av, ac, aw, ad, ax, cN, ay, cO, ae, az, af int32
	var aA, N, cP, cQ, cR, cS, aB, cT, aC, ag, ah, aD, cU, aE, aF, ai int32
	var u, v, cV, cW, cX, cY, aG, cZ, n, aj, c0, aH, c1, aI, c2, c3 int32
	var j, c4, aJ, aK, o, c5, aL, aM, aN, c, c6, aO, aP, p, aQ, aR int32
	var aS, O, c7, aT, q, c8, P, ak, aU, aV, aW, aX, w, D, aY, aZ int32
	var a0, E, a1, a2, a3, a4, a5, a6, a7, a8, a9, Q, c9, al, r, da int32
	var ba, am, bb, an, bc, db, s, d, e, bd, dc, ao, dd, F, be, bf int32
	var de, df, dg, bg, dh, di, ap, bh, bi, dj, dk, x, bj, bk, R, aq int32
	var dl, dm, dn, bl, bm, do, dp, f, bn, bo, bp, bq, dq, dr, G, br int32
	var ar, bs, bt, bu, bv, bw, bx, ds, by, dt, bz, du, dv, g, bA, bB int32
	var bC, dw, dx, H, bD, as, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, dy, bR, dz, bS, dA, dB, dC, bT, dD, dE, dF, dG, y int32
	var bU, bV, bW, bX, I, bY, z, A, k, B, dH, bZ, dI, dJ, dK, b0 int32
	var dL, dM, dN, dO, h, b1, b2, b3, b4, dP, dQ, dR, dS, dT, at, b5 int32
	var b6, dU, S, t, b7, T, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, U, cl, cm, cn, co, cp, cq, cr, i, V, cs, ct, l int32
	var W, cu, cv, cw, cx, cy, cz, cA, cB, C, X, cC, cD, Y, cE, cF int32
	var J, Z, dV, dW, dX, aa, cG, cH, ab, cI, cJ, cK, K int32
	var dY int64
	_, _ = cR, dX
	cL = m.G0
	b = cL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	dY = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dY
	if l3 == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto D
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto E
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 73694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 24710
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, N+98279, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	cK = m.G1
	Fn6214(m, cK+73544, 85, cK+2050)
	a = m.M
	K = 0
g:
	m.G0 = b + 96
	return K
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		goto f
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cH
	if cH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 73694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24710
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, Z+98279, b+32)
	a = m.M
	goto e
ae:
	J = u + 2
	goto c
af:
	J = u + 3
	goto c
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	c0 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[150])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aI == aj {
		goto ag
	}
	c2 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, n, aH)
	a = m.M
	j = c2
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto ai
	}
	l = 0
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	cy = m.G1
	Fn6214(m, cy+73544, 86, cy+2050)
	a = m.M
	C = 0
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto m
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		K = C
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		K = C
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		K = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	K = C
	goto g
G:
	aC = (2 - l2) & 3
	if aC == 0 {
		ai = l2
		goto aj
	}
	ag = l2
	ah = b + 64 + l2<<2
	aD = aC
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cU == 0 {
		J = ag
		goto c
	}
	aE = ag + 1
	aF = aD + -1
	if aF != 0 {
		ag = aE
		ah = ah + 4
		aD = aF
		goto ak
	}
	ai = aE
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = ai
	v = b + 64 + ai<<2
al:
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if cV == 0 {
		J = u
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cW != 0 {
		goto am
	}
	J = u + 1
	goto c
ab:
	cS = m.G1
	aB = 0
	cT = Fn6335(m, l3, av, b+72, b+64, l2, L, cS+73694, aB)
	a = m.M
	if cT < aB {
		goto e
	}
	goto G
D:
	if l2 != 2 {
		goto ad
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto h
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	cN = m.G1
	ay = 0
	cO = Fn6335(m, l3, av, b+72, b+64, l2, L, cN+73694, ay)
	a = m.M
	if cO < ay {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
ac:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto E
am:
	cX = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cX == 0 {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cY == 0 {
		goto af
	}
	aG = u + 4
	if aG != 2 {
		u = aG
		v = v + 16
		goto al
	}
	goto h
ag:
	c3 = m.Env.PyObject_GetAttr(m, n, aH)
	a = m.M
	j = c3
	goto ah
b:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		C = cz
		goto F
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	C = cB
	goto F
ai:
	c4 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[151])))
	o = m.Env.X_PyType_Lookup(m, aJ, aK)
	a = m.M
	if o == 0 {
		goto ar
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c5)+136))
	if aL != 0 {
		goto as
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		c = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM + 1
	c = o
H:
	c6 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[152])))
	p = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if p == 0 {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+136))
	if aR != 0 {
		goto au
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	aT = aQ
	q = p
aw:
	c8 = m.G43
	if aT == c8 {
		goto ax
	}
	w = 0
	D = q
	aY = b + 76
	aZ = -2147483648
ay:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	E = Fn6204(m, D, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if w == a0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	if E == a5 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	al = c9
az:
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	if r == 0 {
		goto aA
	}
	da = m.G5
	if r != da {
		goto aB
	}
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if ba != 0 {
		al = ba
		goto az
	}
	am = 0
	s = am
	d = am
	e = am
aC:
	bd = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[153])))
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[154])))
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dc, ao, dd)
	a = m.M
	if F == 0 {
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		x = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = be + 1
	x = F
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bj = b + 76
	bk = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[155])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[156])))
	if aq != dl {
		goto aE
	}
	bl = 24
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(R+bl)))
	if bm == 0 {
		goto M
	}
	do = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, bj, -2147483646, 0)
	a = m.M
	f = do
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	bp = 87
	if f == 0 {
		I = bp
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	G = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br < 1073741824 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
p:
	if G == 0 {
		I = bp
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	ds = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[158])))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bz == bx {
		goto aJ
	}
	du = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	g = du
aK:
	bA = 88
	if g == 0 {
		I = bA
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
aL:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	H = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD < 1073741824 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
q:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	if H == bH {
		I = bA
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	if e == bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	dy = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[160])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dz)+64))
	if bS != 0 {
		goto aN
	}
	dA = m.Env.PyObject_Call(m, c, bR, int32(0))
	a = m.M
	y = dA
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if y == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto b
	}
	cr = y
aO:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto b
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		l = i
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		l = i
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	if ct != 0 {
		l = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	l = i
	goto i
d:
	bY = m.G1
	Fn6214(m, bY+73544, I, bY+2050)
	a = m.M
	Fn6345(m, Q, b+92, b+88, b+84)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	B = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if B == 0 {
		t = k
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	if bZ != 0 {
		goto aP
	}
	dI = m.Env.PyObject_Call(m, c, B, int32(0))
	a = m.M
	h = dI
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if h == 0 {
		t = k
		goto v
	}
	dP = m.G31
	if h == dP {
		goto V
	}
	dQ = m.G30
	if h == dQ {
		goto V
	}
	dR = m.G5
	if h != dR {
		goto aQ
	}
V:
	dS = m.G31
	at = base.B2i32(h == dS)
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if at < 0 {
		t = k
		goto v
	}
	if at != 0 {
		goto aS
	}
	dU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, dU, z, A, k)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	t = S
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	if T == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if d == 0 {
		i = t
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		i = t
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = t
	goto a
u:
	i = 0
	goto a
X:
	I = 87
	goto d
ar:
	dj = m.G4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetObject(m, dk, aK)
	a = m.M
	goto u
as:
	aN = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, o, j, aJ)
	a = m.M
	if aN == 0 {
		goto u
	}
	c = aN
	goto H
o:
	ap = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		i = ap
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		i = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = ap
	goto a
at:
	dh = m.G4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetObject(m, di, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto o
au:
	O = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, p, j, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	if O == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = c7
	q = O
	goto aw
ax:
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + 1
aT:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto Y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	w = ak
	D = P
	aY = b + 72
	aZ = 1
	goto ay
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
aV:
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
aW:
	db = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	d = db
	e = an
	goto aC
aD:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aX
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bf, df)
	a = m.M
	if dg == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bg = Fn6217(m, ao)
	a = m.M
	if bg != 0 {
		x = bg
		goto L
	}
	goto X
M:
	dp = m.Env.PyObject_VectorcallDict(m, R, bj, int32(-2147483646), int32(0))
	a = m.M
	f = dp
	goto aG
aE:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if dm&8 == 0 {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	bl = dn
	goto aF
aI:
	ar = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bt = ar
aZ:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto p
aY:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
	goto aZ
aJ:
	dv = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	g = dv
	goto aK
aM:
	as = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bF = as
a1:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto q
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE
	goto a1
aN:
	dB = m.G1
	dC = m.Env.Py_EnterRecursiveCall(m, dB+15237)
	a = m.M
	if dC != 0 {
		goto Z
	}
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, c, bR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bT != 0 {
		y = bT
		goto Q
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD != 0 {
		goto Z
	}
	dE = m.G1
	dF = m.G12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+46857)
	a = m.M
Z:
	y = 0
	goto Q
aS:
	if z == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	U = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = s
	if U == 0 {
		goto B
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		goto B
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	if cm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if d == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto b
	}
	cr = d
	goto aO
aP:
	dJ = m.G1
	dK = m.Env.Py_EnterRecursiveCall(m, dJ+15237)
	a = m.M
	if dK != 0 {
		goto aa
	}
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b0 != 0 {
		h = b0
		goto S
	}
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL != 0 {
		goto aa
	}
	dM = m.G1
	dN = m.G12
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	m.Env.PyErr_SetString(m, dO, dM+46857)
	a = m.M
aa:
	h = 0
	goto S
aQ:
	dT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	at = dT
	goto aR
}
func Fn9948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, dl, b, c, aV, W, aW, at, aX, au, aY, av, aZ, dm, dn, aw int32
	var a0, ax, a1, ay, a2, X, do, dp, dq, dr, ds, a3, a4, az, aA, dt int32
	var aB, aC, B, C, du, dv, dw, dx, a5, a6, dy, dz, a7, d, a8, a9 int32
	var ba, aD, dA, bb, bc, h, i, dB, aE, bd, dC, e, aF, be, dD, j int32
	var bf, bg, bh, bi, dE, dF, bj, dG, bk, dH, dI, f, bl, dJ, dK, bm int32
	var dL, bn, dM, dN, dO, bo, dP, dQ, dR, dS, dT, dU, dV, bp, bq, l int32
	var br, bs, bt, Y, bu, dW, dX, dY, bv, dZ, aG, d0, H, bw, bx, d1 int32
	var d2, d3, by, g, d4, bz, d5, bA, d6, d7, n, Z, aa, d8, bB, d9 int32
	var bC, ea, eb, bD, ec, ed, ee, ef, aH, bE, I, bF, bG, eg, eh, aI int32
	var aJ, bH, bI, bJ, bK, bL, D, J, bM, o, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, ab, bV, ei, ej, bW, bX, ek, el, bY, em, aK, en, K, bZ int32
	var b0, eo, ep, eq, b1, p, er, b2, es, b3, et, eu, q, b4, b5, ev int32
	var ew, aL, aM, b6, b7, b8, b9, ca, L, E, cb, F, cc, cd, ce, cf int32
	var cg, ex, ch, ci, cj, ck, cl, ac, cm, cn, co, ad, cp, cq, cr, ey int32
	var cs, ct, ez, eA, eB, cu, cv, cw, cx, aN, aO, aP, aQ, aR, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aS, aT, aU int32
	var N, O, G, P, Q, r, s, R, cN, cO, cP, cQ, cR, cS, ae, af int32
	var ag, ah, ai, cT, cU, aj, ak, t, al, cV, cW, cX, u, v, w, x int32
	var y, cY, cZ, c0, c1, c2, c3, k, z, A, am, c4, c5, an, c6, c7 int32
	var ao, c8, c9, da, db, S, ap, eC, eD, eE, aq, dc, dd, ar, de, df int32
	var as, dg, dh, di, dj, dk, T, U int32
	var eF, eG int64
	_, _ = dq, eE
	V = 0
	dl = m.G0
	b = dl - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == V {
		T = b
		U = V
		goto c
	}
	aV = m.G1
	eF = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	if l3 == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto A
	}
	aW = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 35920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 24710
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, X+98279, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ar == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as == 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto j
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
j:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= di {
		goto D
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	dk = m.G1
	Fn9771(m, dk+35898, 559, dk+2156)
	a = m.M
	T = b
	U = V
c:
	m.G0 = T + 112
	return U
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 35920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 24710
	eC = m.G10
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, ap+98279, b+32)
	a = m.M
	goto d
am:
	S = C + 2
	goto a
an:
	S = C + 3
	goto a
ao:
	S = l2 + aA
	goto a
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = 0
	d = m.Env.PyList_New(m, a7)
	a = m.M
	if d != 0 {
		goto ap
	}
	a8 = m.G1
	Fn9771(m, a8+35898, 579, a8+2156)
	a = m.M
	k = b
	z = a7
	A = c
g:
	am = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if am == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if an == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto l
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if ao == 0 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= da {
		T = k
		U = z
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		T = k
		U = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	T = k
	U = z
	goto c
E:
	a3 = 3
	a4 = l2 & a3
	if a4 == a3 {
		aC = l2
		goto aq
	}
	az = b + 88 + l2<<2
	aA = 0
ar:
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	if dt == 0 {
		goto ao
	}
	aB = aA + 1
	if a4^aB != 3 {
		az = az + 4
		aA = aB
		goto ar
	}
	aC = l2 + aB
aq:
	if uint32(l2) < 3 {
		goto f
	}
	B = b + 88 + aC<<2
	C = aC
as:
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if du == 0 {
		S = C
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dv != 0 {
		goto at
	}
	S = C + 1
	goto a
aj:
	dr = m.G1
	ds = Fn9873(m, l3, aW, b+64, c, b+88, l2, W, dr+35920, 1)
	a = m.M
	if ds < 0 {
		goto d
	}
	goto E
A:
	if l2 != 3 {
		goto al
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	goto f
B:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	dm = m.G1
	dn = Fn9873(m, l3, aW, b+64, c, b+88, l2, W, dm+35920, 1)
	a = m.M
	if dn < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto E
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	goto B
ak:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	goto C
at:
	dw = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dw == 0 {
		goto am
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dx == 0 {
		goto an
	}
	a5 = C + 4
	if a5 != 3 {
		B = B + 16
		C = a5
		goto as
	}
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a9 = m.Env.PyDict_Size(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
aA:
	aD = 0
	dA = m.Env.PyDict_Size(m, c)
	a = m.M
	if a9 != dA {
		cs = aD
		ct = aD
		goto F
	}
	bb = b + 68
	bc = 0
	h = bc
	i = bc
aB:
	dB = m.Env.PyDict_Next(m, c, b+104, b+64, b+108)
	a = m.M
	if dB == 0 {
		goto aC
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		e = aE
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
	dC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = dC
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		j = aF
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = dD
aE:
	if h == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	dE = m.G5
	if j != dE {
		goto aF
	}
	dF = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[165])))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bk == 0 {
		goto aG
	}
	dH = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	f = dH
aH:
	bl = 582
	dJ = m.G5
	if f != 0 {
		goto aI
	}
	cL = dJ
	cM = 0
aJ:
	aS = cL
	aT = 0
	aU = cM
G:
	N = e
	O = aS
	G = c
	P = 0
	Q = 0
	r = aT
	s = aU
	R = bl
p:
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if s == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto r
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if Q == 0 {
		aj = N
		ak = O
		t = P
		al = R
		goto s
	}
	ae = N
	af = O
	ag = P
	ah = Q
	ai = R
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		aj = ae
		ak = af
		t = ag
		al = ai
		goto s
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		aj = ae
		ak = af
		t = ag
		al = ai
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aj = ae
	ak = af
	t = ag
	al = ai
s:
	if t == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	cX = m.G1
	Fn9771(m, cX+35898, al, cX+2156)
	a = m.M
	u = aj
	v = ak
	w = b
	x = 0
	y = c
u:
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto I
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if u == 0 {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if v == 0 {
		k = w
		z = x
		A = y
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		k = w
		z = x
		A = y
		goto g
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		k = w
		z = x
		A = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = w
	z = x
	A = y
	goto g
J:
	aS = cK
	aT = f
	aU = 0
	goto G
K:
	N = e
	O = cF
	G = c
	P = 0
	Q = cG
	r = cH
	s = cI
	R = cJ
	goto p
L:
	cE = 0
	N = cy
	O = cz
	G = cA
	P = cE
	Q = cE
	r = cB
	s = cC
	R = cD
	goto p
w:
	cy = aN
	cz = aO
	cA = c
	cB = aP
	cC = aQ
	cD = aR
	goto L
M:
	aN = cu
	aO = cv
	aP = 0
	aQ = cw
	aR = cx
	goto w
F:
	ez = m.G1
	eA = m.G6
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	m.Env.PyErr_SetString(m, eB, ez+42035)
	a = m.M
	cu = cs
	cv = ct
	cw = aD
	cx = 580
	goto M
aL:
	cs = e
	ct = j
	goto F
b:
	ey = m.Env.PyDict_Size(m, c)
	a = m.M
	if a9 == ey {
		h = e
		i = j
		goto aB
	}
	goto aL
N:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto b
O:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto b
	}
	cr = l
	goto N
P:
	cu = e
	cv = j
	cw = 0
	cx = 584
	goto M
h:
	N = e
	O = j
	G = c
	P = n
	Q = g
	r = ad
	s = 0
	R = Z
	goto p
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto b
	}
	cr = o
	goto N
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	ek = m.G5
	if a6 == ek {
		goto S
	}
	el = m.Env.PyList_Insert(m, d, int32(0), a6)
	a = m.M
	if el != -1 {
		goto S
	}
	ac = 586
x:
	cm = m.G1
	Fn9771(m, cm+35898, ac, cm+2156)
	a = m.M
	u = h
	v = i
	w = b
	x = 0
	y = c
	goto u
aF:
	bv = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[166])))
	aG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[167])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aG, d0)
	a = m.M
	if H == 0 {
		goto aM
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		g = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
	g = H
T:
	d4 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[165])))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bA == 0 {
		goto aN
	}
	d6 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, e, bz)
	a = m.M
	n = d6
aO:
	Z = 584
	aa = 0
	if n != 0 {
		goto aP
	}
	cF = j
	cG = g
	cH = aa
	cI = 0
	cJ = Z
	goto K
aG:
	dI = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	f = dI
	goto aH
aI:
	dK = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[168])))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dL)+64))
	if bn == 0 {
		goto aQ
	}
	dM = m.G1
	dN = m.G5
	dO = m.Env.Py_EnterRecursiveCall(m, dM+15237)
	a = m.M
	if dO != 0 {
		cK = dN
		goto J
	}
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, f, bm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bo != 0 {
		l = bo
		goto U
	}
	dP = m.G5
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		cK = dP
		goto J
	}
	dR = m.G1
	dS = m.G12
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+46857)
	a = m.M
	dU = m.G5
	aS = dU
	aT = f
	aU = 0
	goto G
U:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto V
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt <= Y {
		goto W
	}
	if Y <= bt>>1 {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bu + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y + 1
	dW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dW+Y<<2))) = l
	goto O
aQ:
	dV = m.G5
	bp = 0
	bq = m.Env.PyObject_Call(m, f, bm, bp)
	a = m.M
	if bq != 0 {
		l = bq
		goto U
	}
	cF = dV
	cG = bp
	cH = f
	cI = 0
	cJ = bl
	goto K
W:
	dX = m.Env.PyList_Append(m, d, l)
	a = m.M
	dY = m.G5
	if dX != -1 {
		goto O
	}
	cL = dY
	cM = l
	goto aJ
aM:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aS
	}
	d1 = m.G11
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bx, d2)
	a = m.M
	if d3 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	by = Fn9774(m, aG)
	a = m.M
	if by == 0 {
		goto P
	}
	g = by
	goto T
aN:
	d7 = m.Env.PyObject_GetAttr(m, e, bz)
	a = m.M
	n = d7
	goto aO
aP:
	d8 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[168])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+64))
	if bC == 0 {
		goto aT
	}
	ea = m.G1
	eb = m.Env.Py_EnterRecursiveCall(m, ea+15237)
	a = m.M
	if eb != 0 {
		ad = aa
		goto h
	}
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, n, bB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		I = bD
		goto X
	}
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		ad = aa
		goto h
	}
	ed = m.G1
	ee = m.G12
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+46857)
	a = m.M
	ad = aa
	goto h
X:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto Y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eh = m.G43
	if eg == eh {
		goto aU
	}
	bL = -2147483646
	D = 0
	J = g
	bM = bb
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	o = Fn9763(m, J, bM, bL)
	a = m.M
	if D == 0 {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		goto Z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bR {
		goto aa
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bS
	if bS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	bT = 0
	if o != 0 {
		goto aW
	}
	aN = e
	aO = j
	aP = bT
	aQ = 0
	aR = Z
	goto w
aT:
	aH = 0
	bE = m.Env.PyObject_Call(m, n, bB, aH)
	a = m.M
	if bE == aH {
		ad = aH
		goto h
	}
	I = bE
	goto X
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH + 1
aX:
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto ab
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	bL = 3
	D = aJ
	J = aI
	bM = b + 64
	goto aV
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU <= ab {
		goto ac
	}
	if ab <= bU>>1 {
		goto ac
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bV + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab + 1
	ei = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ei+ab<<2))) = o
	goto Q
ac:
	ej = m.Env.PyList_Append(m, d, o)
	a = m.M
	if ej != -1 {
		goto Q
	}
	aN = e
	aO = j
	aP = bT
	aQ = o
	aR = Z
	goto w
S:
	bY = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[166])))
	aK = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[169])))
	en = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, em, aK, en)
	a = m.M
	if K == 0 {
		goto a0
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		p = K
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ + 1
	p = K
ad:
	er = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[170])))
	es = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b3 == 0 {
		goto a1
	}
	et = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	q = et
a2:
	if q != 0 {
		goto a3
	}
	ae = h
	af = i
	ag = 0
	ah = p
	ai = 587
	goto aK
a0:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto ae
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b0, ep)
	a = m.M
	if eq != 0 {
		goto a4
	}
	ac = 587
	goto x
ae:
	b1 = Fn9774(m, aK)
	a = m.M
	if b1 != 0 {
		p = b1
		goto ad
	}
	ac = 587
	goto x
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
a1:
	eu = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	q = eu
	goto a2
a3:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto af
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	ev = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ew = m.G43
	if ev == ew {
		goto a5
	}
	ca = -2147483647
	L = q
	E = 0
	cb = bb
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = Fn9763(m, L, cb, ca)
	a = m.M
	if E == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto ag
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	if F != 0 {
		goto a7
	}
	ac = 587
	goto x
a5:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b6 + 1
a8:
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b7 + 1
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto ah
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	ca = 2
	L = aL
	E = aM
	cb = b + 64
	goto a6
a7:
	cg = 0
	ex = m.Env.PyObject_SetItem(m, dz, dy, F)
	a = m.M
	if !(cg <= ex) {
		cy = h
		cz = i
		cA = F
		cB = 0
		cC = cg
		cD = 587
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		u = h
		v = i
		w = b
		x = cj
		y = c
		goto u
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	u = h
	v = i
	w = b
	x = cl
	y = c
	goto u
}
func Fn9959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, ay, dJ, az, aA, be, aB, bf, aC, bg, aD, bh, aE, dK, dL int32
	var bi, dM, bj, dN, bk, aF, bl, dO, X, bm, aG, bn, dP, bo, dQ, bp int32
	var aH, dR, Y, dS, dT, dU, Z, bq, br, B, aa, bs, bt, ab, bu, bv int32
	var bw, ac, bx, aI, aJ, aK, aL, by, dV, bz, dW, bA, aM, dX, ad, bB int32
	var aN, dY, bC, dZ, bD, ae, C, t, D, bE, d0, d1, bF, u, E, d2 int32
	var bG, bH, bI, d3, d4, d5, af, bJ, bK, ag, bL, bM, ah, bN, bO, bP int32
	var bQ, d6, d7, c, bR, bS, bT, d8, d9, ea, eb, bU, bV, I, bW, g int32
	var bX, ec, ed, bY, bZ, b0, b1, ai, aj, ak, ee, b2, aO, al, e, b3 int32
	var z, h, i, ef, eg, b4, eh, aP, b5, aQ, b6, aR, b7, aS, b8, b9 int32
	var ei, ej, ek, ca, cb, cc, cd, ce, cf, cg, d, ch, ci, el, em, cj int32
	var ck, am, cl, en, cm, aT, cn, co, J, eo, ep, eq, er, aU, cp, cq int32
	var es, et, eu, an, cr, aV, cs, ct, cu, aW, K, L, cv, cw, f, cx int32
	var cy, ev, aX, A, N, cz, ew, ex, cA, cB, cC, cD, cE, j, v, cF int32
	var cG, cH, cI, cJ, ey, aY, ez, O, cK, cL, eA, eB, eC, cM, k, eD int32
	var eE, aZ, a0, cN, cO, cP, cQ, cR, P, F, cS, a1, cT, cU, cV, cW int32
	var a2, l, cX, eF, a3, eG, a4, cY, cZ, ao, a5, c0, c1, a6, a7, c2 int32
	var c3, c4, c5, eH, c6, c7, eI, eJ, eK, c8, c9, da, ap, db, aq, ar int32
	var as, at, a8, a9, Q, ba, bb, bc, dc, dd, R, S, T, U, V, de int32
	var df, n, o, p, q, r, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, w, s, ds, dt, bd, du, G, H, dv, dw, x, y, dx, dy int32
	var au, dz, dA, av, dB, dC, aw, dD, dE, ax, dF, dG, W int32
	var dH, eL, eM int64
	_, _, _, _, _, _ = dU, d2, d5, er, eu, eK
	dI = m.G0
	b = dI - 160
	m.G0 = b
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dH
	ay = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	eL = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eM
	if l3 == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto k
	}
	if az == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 20861
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto al
	}
	bG = E + 5792
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	if l2 < 1 {
		goto an
	}
	bH = 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	if l2 < 1 {
		goto ap
	}
	bI = E + 24710
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, E+98279, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ag == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah == 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bO
	if bO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	bP = m.G1
	Fn9771(m, bP+20839, 689, bP+2156)
	a = m.M
	W = 0
e:
	m.G0 = b + 160
	return W
b:
	if y == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dx {
		goto o
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dy
	if dy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if au == 0 {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dz {
		goto p
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dA
	if dA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if av == 0 {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aw == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ax == 0 {
		W = x
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		W = x
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		W = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	W = x
	goto e
f:
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		x = G
		y = H
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	if dw != 0 {
		x = G
		y = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	x = G
	y = H
	goto b
I:
	G = du
	H = c
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(bd))) = dt + 1
	du = bd
	goto I
a:
	ds = m.G1
	Fn9771(m, ds+20839, w, ds+2156)
	a = m.M
	if u != 0 {
		G = bE
		H = s
		goto f
	}
	x = bE
	y = s
	goto b
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	c = m.Env.PyObject_VectorcallMethod(m, d7, b+112, int32(-2147483645), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if c != 0 {
		goto at
	}
	w = 703
	s = 0
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bE = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[175])))
	bF = b + 116
	u = Fn9763(m, d1, bF, -2147483648)
	a = m.M
	if u != 0 {
		goto ar
	}
	w = 702
	s = 0
	goto a
D:
	B = 0
	switch l2 + -1 {
	case 0:
		aI = B
		aJ = B
		aK = B
		goto L
	case 1:
		bv = B
		bw = B
		goto M
	case 2:
		bt = B
		goto N
	case 3:
		goto au
	default:
		goto ak
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Z == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
E:
	aE = 0
	dK = m.G1
	dL = Fn9873(m, l3, l1+l2<<2, b+112, aE, b+144, l2, az, dK+20861, aE)
	a = m.M
	if dL < aE {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bi != 0 {
		aF = bi
		goto av
	}
	dM = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bj {
		goto aw
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bj + 1
aw:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	aF = bk
av:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bl != 0 {
		aG = bl
		goto ax
	}
	dO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[176])))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	aG = X
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bn != 0 {
		aH = bn
		goto az
	}
	dP = m.G31
	bo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bo {
		goto aA
	}
	dQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bo + 1
aA:
	bp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	aH = bp
az:
	if l2 != 0 {
		ae = aG
		C = aF
		t = aH
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dR != 0 {
		ae = aG
		C = aF
		t = aH
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 20861
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y + 98896
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, Y+98279, b+80)
	a = m.M
	goto k
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	goto E
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	goto F
H:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bf + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aB
	goto G
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = be + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	goto H
L:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < by {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = by + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	if aJ != 0 {
		aM = aJ
		goto aG
	}
	dV = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bz {
		goto aH
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bz + 1
aH:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bA
	aM = bA
aG:
	if aI != 0 {
		aN = aI
		goto aI
	}
	dX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[176])))
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	aN = ad
aI:
	if aK != 0 {
		ae = aN
		C = aM
		t = aK
		goto g
	}
	dY = m.G31
	bC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bC {
		goto aK
	}
	dZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bC + 1
aK:
	bD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	ae = aN
	C = aM
	t = bD
	goto g
M:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	aI = bw
	aJ = ac
	aK = bv
	goto L
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	bv = bt
	bw = ab
	goto M
au:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	bt = aa
	goto N
al:
	bG = E + 6863
	goto am
an:
	bH = 1
	goto ao
ap:
	bI = E + 98896
	goto aq
at:
	if c != u {
		goto aO
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= bT {
		du = C
		goto I
	}
	dt = bT
	bd = C
	goto J
aO:
	d8 = m.G31
	if t == d8 {
		goto O
	}
	d9 = m.G30
	if t == d9 {
		goto O
	}
	ea = m.G5
	if t != ea {
		goto aP
	}
O:
	eb = m.G31
	bV = base.B2i32(t == eb)
aQ:
	if bV == 0 {
		goto aR
	}
	I = 707
	bW = 0
	g = m.Env.PyList_New(m, bW)
	a = m.M
	if g == bW {
		w = I
		s = c
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G20
	if bX == ec {
		goto aS
	}
	ed = m.G21
	if bX != ed {
		goto aT
	}
aS:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		aO = bY
		al = bY
		e = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
	b0 = 0
	aO = b0
	al = b0
	e = c
P:
	b3 = 0
	z = aO
	h = b3
	i = b3
aU:
	if al != 0 {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ef != eg {
		goto aW
	}
	if b4 <= z {
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(eh+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b5 < 1073741824 {
		aR = aP
		b7 = b5
		goto Q
	}
	aS = aP
R:
	d = aS
	ch = z + 1
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = m.G21
	if ci == el {
		goto aY
	}
	em = m.G20
	if ci != em {
		goto aZ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cj != 2 {
		J = cj
		goto S
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cl {
		cm = ck
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cl + 1
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = en
a0:
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cn <= 1073741823 {
		ct = cn
		cu = am
		aW = aT
		goto T
	}
	K = am
	L = aT
U:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		j = K
		v = L
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw == 0 {
		cC = d
		cD = K
		cE = L
		goto V
	}
	j = K
	v = L
i:
	if h == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	cJ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[166])))
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[177])))
	ez = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aY, ez)
	a = m.M
	if O == 0 {
		goto a1
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		k = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cK + 1
	k = O
W:
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G43
	if eD == eE {
		goto a2
	}
	cR = -2147483647
	P = k
	F = 0
	cS = bF
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = Fn9763(m, P, cS, cR)
	a = m.M
	if F == 0 {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	a2 = 0
	if a1 != 0 {
		goto a4
	}
	a6 = 0
	a7 = a2
Y:
	c2 = 0
	a8 = a6
	a9 = c2
	Q = j
	ba = a7
	bb = c2
	bc = v
Z:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		goto aa
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dd
	if dd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	R = a8
	S = a9
	T = bc
	U = ba
	V = bb
a5:
	if T == 0 {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	n = R
	o = S
	p = e
	q = U
	r = V
c:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if p == 0 {
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < di {
		goto v
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	if dj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if n == 0 {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if q == 0 {
		w = I
		s = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		w = I
		s = c
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		w = I
		s = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = I
	s = c
	goto a
aP:
	bU = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aQ
	}
	w = 706
	s = c
	goto a
z:
	if h == 0 {
		R = aq
		S = ar
		T = i
		U = as
		V = at
		goto a5
	}
	a8 = aq
	a9 = ar
	Q = h
	ba = as
	bb = at
	bc = i
	goto Z
j:
	db = 0
	aq = d
	ar = ap
	as = db
	at = db
	goto z
ac:
	da = 0
	aq = da
	ar = c8
	as = da
	at = c9
	goto z
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	eH = Fn9908(m)
	a = m.M
	if eH != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	c6 = m.G1
	if A != 0 {
		goto a7
	}
	c7 = 24710
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6 + c7
	eI = m.G25
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, c6+49421, b+64)
	a = m.M
a6:
	c8 = A
	c9 = 0
	goto ac
af:
	c1 = 0
	a6 = c1
	a7 = c1
	goto Y
aR:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0 < 1073741824 {
		dt = c0
		bd = c
		goto J
	}
	G = c
	H = c
	goto f
aT:
	b1 = 0
	ai = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ai == 0 {
		aj = 0
		n = b1
		o = aj
		p = aj
		q = aj
		r = aj
		goto c
	}
	ak = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ee)+112))
	if b2 == ak {
		n = b1
		o = ak
		p = ai
		q = ak
		r = ak
		goto c
	}
	aO = -1
	al = b2
	e = ai
	goto P
h:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if h == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if u != 0 {
		G = g
		H = c
		goto f
	}
	x = g
	y = c
	goto b
aV:
	b8 = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b8 != 0 {
		d = b8
		ch = z
		goto aX
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto h
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = Fn9795(m, b9, ej)
	a = m.M
	if ek != 0 {
		goto a9
	}
	ca = 0
	c8 = ca
	c9 = ca
	goto ac
Q:
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
	aS = aR
	goto R
aW:
	if b4 <= z {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+16+z<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		aS = aQ
		goto R
	}
	aR = aQ
	b7 = b6
	goto Q
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
V:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	j = cD
	v = cE
	goto i
aZ:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto ba
	}
	ap = 0
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ct + 1
	K = cu
	L = aW
	goto U
bb:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cr + 1
bc:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741824 <= cs {
		K = an
		L = aV
		goto U
	}
	ct = cs
	cu = an
	aW = aV
	goto T
S:
	if J < 3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eo = m.G1
	ep = m.G25
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, eo+98363, b+32)
	a = m.M
	ap = 0
	goto j
aY:
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if co == 2 {
		goto bb
	}
	J = co
	goto S
bd:
	aU = 0
	if J < aU {
		ap = aU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	cp = m.G1
	if J == 1 {
		goto be
	}
	cq = 24710
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp + cq
	es = m.G25
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, cp+49421, b+48)
	a = m.M
	ap = aU
	goto j
be:
	cq = 98896
	goto bf
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ev)+112))
	A = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if A == 0 {
		c3 = 0
		goto ad
	}
	N = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if N == 0 {
		c3 = 1
		goto ad
	}
	cz = 0
	ew = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ex = Fn9907(m, ew, 2)
	a = m.M
	if !(cz <= ex) {
		aq = cz
		ar = A
		as = f
		at = N
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		j = A
		v = N
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		j = A
		v = N
		goto i
	}
	cC = f
	cD = A
	cE = N
	goto V
a1:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bg
	}
	eA = m.G11
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, cL, eB)
	a = m.M
	if eC == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cM = Fn9774(m, aY)
	a = m.M
	if cM == 0 {
		goto af
	}
	k = cM
	goto W
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cN {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cN + 1
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	cR = 2
	P = aZ
	F = a0
	cS = b + 112
	goto a3
a4:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		a6 = a1
		a7 = a2
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cX + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	eF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eF <= a3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a3 + 1
	eG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eG+a3<<2))) = l
	ao = 0
C:
	a5 = 0
	if ao == a5 {
		z = ch
		h = j
		i = v
		goto aU
	}
	a8 = a5
	a9 = l
	Q = j
	ba = a2
	bb = a5
	bc = v
	goto Z
bk:
	a4 = m.Env.PyList_Append(m, g, l)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		ao = a4
		goto C
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	if cZ != 0 {
		ao = a4
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ao = a4
	goto C
a7:
	c7 = 98896
	goto a8
}
