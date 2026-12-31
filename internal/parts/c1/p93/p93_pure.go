//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p92"
	"unsafe"
)

func Fn3519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, c9, b, da, aq, ar, aU, db, dc, v, ac, dd, de, df, ad, aV int32
	var J, aW, dg, as, dh, K, aX, ae, di, dj, dk, aY, aZ, a0, dl, dm int32
	var dn, a1, j, a2, do, at, dp, L, a3, a4, dq, dr, ds, a5, z, dt int32
	var du, au, av, a6, a7, a8, a9, N, ba, A, bb, k, bc, bd, be, bf int32
	var bg, bh, bi, dv, dw, dx, dy, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var dz, aw, dA, O, bs, bt, dB, dC, dD, bu, n, dE, dF, ax, ay, bv int32
	var bw, bx, by, bz, B, P, bA, c, bB, bC, bD, bE, w, bF, dG, az int32
	var dH, Q, bG, bH, bI, dI, dJ, dK, aA, dL, aB, R, bJ, bK, dM, aC int32
	var dN, S, bL, bM, bN, dO, dP, dQ, aD, dR, aE, T, bO, bP, dS, aF int32
	var dT, U, bQ, bR, dU, dV, dW, bS, o, dX, dY, aG, aH, bT, bU, bV int32
	var bW, C, V, bX, bY, h, bZ, b0, b1, b2, b3, dZ, d0, b4, b5, b6 int32
	var b7, aI, af, d1, b8, d2, aJ, ag, ah, ai, b9, d, aj, W, x, p int32
	var d3, d4, ca, d5, aK, cb, aL, cc, cd, aM, aN, ce, cf, d6, d7, d8 int32
	var cg, ch, ci, u, cj, ck, cl, d9, aO, ea, X, cm, cn, eb, ec, ed int32
	var co, i, cp, ee, aP, ef, Y, cq, cr, eg, eh, ei, cs, D, ej, ek int32
	var aQ, aR, ct, cu, cv, cw, Z, cx, E, cy, l, cz, cA, cB, cC, cD int32
	var cE, el, em, en, eo, cF, aS, cG, cH, cI, cJ, cK, ep, cL, eq, cM int32
	var er, cN, es, et, y, cO, cP, cQ, ak, cR, cS, cT, cU, al, am, aa int32
	var an, ao, cV, cW, cX, F, G, H, I, cY, cZ, c0, e, f, g, c1 int32
	var q, r, s, c2, c3, c4, c5, t, ap, c6, c7, c8, ab int32
	var eu int64
	_, _ = df, dk
	aT = 0
	c9 = m.G0
	b = c9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	da = m.G1
	eu = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	if l3 == aT {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 48866
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 107070
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, ae+106450, b)
	a = m.M
b:
	c8 = m.G1
	Fn3396(m, c8+48843, 145, c8+2957)
	a = m.M
	ab = 0
g:
	m.G0 = b + 80
	return ab
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		ab = t
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		ab = t
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		ab = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = t
	goto g
d:
	if s == 0 {
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c2 {
		goto k
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c3
	if c3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	if q == 0 {
		t = r
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		t = r
		goto c
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		t = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = r
	goto c
a:
	c1 = m.G1
	Fn3396(m, c1+48843, g, c1+2957)
	a = m.M
	q = e
	r = 0
	s = f
	goto d
y:
	c0 = 0
	e = c0
	f = c0
	g = 146
	goto a
l:
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	at = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, do, at, dp)
	a = m.M
	if L == 0 {
		goto aj
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		z = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a3 + 1
	z = L
z:
	dt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	du = m.G32
	if dt == du {
		goto ak
	}
	N = j
	ba = b + 68
	A = 0
	bb = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	k = Fn3393(m, N, ba, bb)
	a = m.M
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
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
B:
	bi = 0
	if k != 0 {
		goto am
	}
	e = 0
	f = bi
	g = 146
	goto a
an:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ao
	}
	dl = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, a0, dm)
	a = m.M
	if dn == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a1 = Fn3399(m, as)
	a = m.M
	if a1 == 0 {
		goto y
	}
	j = a1
	goto l
ap:
	if v == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
n:
	aW = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	as = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3])))
	dh = *(*int32)(unsafe.Add(a, uint32(as)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dg, as, dh)
	a = m.M
	if K == 0 {
		goto an
	}
	aX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aX {
		j = K
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aX + 1
	j = K
	goto l
w:
	if l2 != 1 {
		goto ai
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	J = ad
	goto n
x:
	db = m.G1
	dc = Fn3498(m, l3, l1+l2<<2, b+64, b+60, l2, aq, db+48866)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dc < 0 {
		goto ap
	}
	if l2 != 0 {
		J = v
		goto n
	}
	if v != 0 {
		J = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 48866
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 107070
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, ac+106450, b+32)
	a = m.M
	goto b
ah:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto x
h:
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cY {
		e = F
		f = H
		g = I
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cZ
	if cZ != 0 {
		e = F
		f = H
		g = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = F
	f = H
	g = I
	goto a
C:
	cX = 0
	F = cX
	G = j
	H = cX
	I = 146
	goto h
aj:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto as
	}
	dq = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, a4, dr)
	a = m.M
	if ds == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a5 = Fn3399(m, at)
	a = m.M
	if a5 == 0 {
		goto C
	}
	z = a5
	goto z
ak:
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a6 + 1
at:
	a7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a7 + 1
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	N = au
	ba = b + 64
	A = av
	bb = 3
	goto al
am:
	dv = m.G26
	if k == dv {
		goto E
	}
	dw = m.G14
	if k == dw {
		goto E
	}
	dx = m.G5
	if k != dx {
		goto av
	}
E:
	dy = m.G26
	bl = base.B2i32(k == dy)
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if bl == 0 {
		goto ax
	}
	bo = m.G26
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		t = bo
		goto c
	}
	bq = m.G26
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	t = bq
	goto c
o:
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto G
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	if am != 0 {
		F = al
		G = am
		H = an
		I = ao
		goto h
	}
	e = al
	f = an
	g = ao
	goto a
H:
	al = cR
	am = 0
	aa = cS
	an = cT
	ao = cU
	goto o
av:
	bj = 0
	bk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bj <= bk {
		bl = bk
		goto aw
	}
	cR = bj
	cS = k
	cT = 0
	cU = 146
	goto H
ax:
	br = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	dA = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aw, dA)
	a = m.M
	if O == 0 {
		goto ay
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		n = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bs + 1
	n = O
I:
	dE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dF = m.G32
	if dE == dF {
		goto az
	}
	bz = b + 68
	B = 0
	P = n
	bA = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	c = Fn3393(m, P, bz, bA)
	a = m.M
	if B == 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	w = 0
	if c != 0 {
		goto aB
	}
	e = w
	f = 0
	g = 148
	goto a
K:
	e = 0
	f = bi
	g = 148
	goto a
ay:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aC
	}
	dB = m.G20
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bt, dC)
	a = m.M
	if dD == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bu = Fn3399(m, aw)
	a = m.M
	if bu == 0 {
		goto K
	}
	n = bu
	goto I
az:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bv + 1
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bw + 1
aE:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bz = b + 64
	B = ay
	P = ax
	bA = 2
	goto aA
aB:
	bF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	az = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dG, az, dH)
	a = m.M
	if Q == 0 {
		goto aF
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bG < 1073741824 {
		goto aG
	}
	if c != Q {
		goto q
	}
f:
	bP = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[6])))
	dT = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aF, dT)
	a = m.M
	if U == 0 {
		goto aH
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		o = U
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ + 1
	o = U
M:
	dX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dY = m.G32
	if dX == dY {
		goto aI
	}
	C = 0
	V = o
	bX = b + 68
	bY = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	h = Fn3393(m, V, bX, bY)
	a = m.M
	if C == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
N:
	if h != 0 {
		goto aK
	}
	e = 0
	f = c
	g = 150
	goto a
i:
	F = u
	G = d
	H = c
	I = ak
	goto h
s:
	ak = 151
	goto i
e:
	cO = m.G14
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		q = y
		r = cO
		s = c
		goto d
	}
	cQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP + 1
	q = y
	r = cQ
	s = c
	goto d
q:
	bK = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[7])))
	dN = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aC, dN)
	a = m.M
	if S == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if bL < 1073741824 {
		goto aM
	}
	if c == S {
		goto f
	}
	y = 0
	goto e
O:
	if 1073741823 < aB {
		goto P
	}
	bJ = aB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	if c == R {
		goto f
	}
	goto q
aF:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Q
	}
	dI = m.G20
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bI, dJ)
	a = m.M
	if dK != 0 {
		goto aN
	}
	e = w
	f = c
	g = 149
	goto a
aG:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	aB = bH
	R = Q
	goto O
Q:
	aA = Fn3399(m, az)
	a = m.M
	if aA != 0 {
		goto aO
	}
	e = w
	f = c
	g = 149
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aO:
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = dL
	R = aA
	goto O
P:
	if c == R {
		goto f
	}
	goto q
R:
	if 1073741823 < aE {
		goto S
	}
	bO = aE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	if c == T {
		goto f
	}
	y = 0
	goto e
aL:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto T
	}
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bN, dP)
	a = m.M
	if dQ != 0 {
		goto aP
	}
	e = w
	f = c
	g = 149
	goto a
aM:
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	aE = bM
	T = S
	goto R
T:
	aD = Fn3399(m, aC)
	a = m.M
	if aD != 0 {
		goto aQ
	}
	e = w
	f = c
	g = 149
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aQ:
	dR = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = dR
	T = aD
	goto R
S:
	if c == T {
		goto f
	}
	y = 0
	goto e
aH:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto U
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bR, dV)
	a = m.M
	if dW != 0 {
		goto aR
	}
	e = w
	f = c
	g = 150
	goto a
U:
	bS = Fn3399(m, aF)
	a = m.M
	if bS != 0 {
		o = bS
		goto M
	}
	e = w
	f = c
	g = 150
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aI:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bT {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bT + 1
aS:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bU + 1
aT:
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	C = aH
	V = aG
	bX = b + 64
	bY = 2
	goto aJ
aK:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dZ = m.G11
	if b3 == dZ {
		goto aU
	}
	d0 = m.G13
	if b3 != d0 {
		goto aV
	}
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b4 <= 1073741823 {
		goto aW
	}
	d = h
	aj = 0
	W = 0
t:
	x = aj
	p = 0
aX:
	if W != 0 {
		goto aY
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d3 != d4 {
		goto aZ
	}
	if ca <= x {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d5+x<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cb < 1073741824 {
		cd = cb
		aM = aK
		goto W
	}
	aN = aK
X:
	ci = x + 1
	u = aN
a0:
	if p == 0 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto u
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	cl = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[1])))
	aO = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[3])))
	ea = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aO, ea)
	a = m.M
	if X == 0 {
		goto a1
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		i = X
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cm + 1
	i = X
Y:
	cp = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	aP = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[2])))
	ef = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aP, ef)
	a = m.M
	if Y == 0 {
		goto a2
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		D = Y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq + 1
	D = Y
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ek = m.G32
	if ej == ek {
		goto a3
	}
	Z = i
	cx = -2147483646
	E = 0
	cy = b + 68
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	l = Fn3393(m, Z, cy, cx)
	a = m.M
	if E == 0 {
		goto v
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cz {
		goto v
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cA
	if cA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto ab
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	if l == 0 {
		goto s
	}
	el = m.G26
	if l == el {
		goto ac
	}
	em = m.G14
	if l == em {
		goto ac
	}
	en = m.G5
	if l != en {
		goto a5
	}
ac:
	eo = m.G26
	cI = base.B2i32(l == eo)
a6:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cJ {
		goto ad
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cK
	if cK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	if cI == 0 {
		x = ci
		p = u
		goto aX
	}
	ep = m.G26
	cL = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < cL {
		goto a7
	}
	eq = m.G26
	*(*int32)(unsafe.Add(a, uint32(eq))) = cL + 1
a7:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	er = m.G26
	if cM <= 1073741823 {
		goto a8
	}
	q = u
	r = er
	s = c
	goto d
ae:
	if 1073741823 < aJ {
		d = ag
		aj = ah
		W = ai
		goto t
	}
	b9 = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		d = ag
		aj = ah
		W = ai
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = ag
	aj = ah
	W = ai
	goto t
aV:
	b7 = 150
	aI = 0
	af = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if af == aI {
		cR = aI
		cS = h
		cT = c
		cU = b7
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	if b8 == 0 {
		al = aI
		am = af
		aa = h
		an = c
		ao = b7
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = d2
	ag = af
	ah = -1
	ai = b8
	goto ae
aW:
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	b6 = 0
	aJ = b5
	ag = h
	ah = b6
	ai = b6
	goto ae
j:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		y = p
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		y = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = p
	goto e
aY:
	ce = m.T0[W].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ce != 0 {
		ci = x
		u = ce
		goto a0
	}
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto j
	}
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = Fn3420(m, cf, d7)
	a = m.M
	if d8 != 0 {
		goto a9
	}
	F = p
	G = d
	H = c
	I = 150
	goto h
W:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cd + 1
	aN = aM
	goto X
aZ:
	if ca <= x {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cc {
		aN = aL
		goto X
	}
	cd = cc
	aM = aL
	goto W
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
a1:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto ba
	}
	eb = m.G20
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, cn, ec)
	a = m.M
	if ed == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	co = Fn3399(m, aO)
	a = m.M
	if co == 0 {
		goto s
	}
	i = co
	goto Y
af:
	aS = 151
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		ak = aS
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		ak = aS
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ak = aS
	goto i
a2:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bb
	}
	eg = m.G20
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, cr, eh)
	a = m.M
	if ei == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cs = Fn3399(m, aP)
	a = m.M
	if cs == 0 {
		goto af
	}
	D = cs
	goto Z
a3:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ct {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ct + 1
bc:
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cu {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cu + 1
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	Z = aQ
	cx = 3
	E = aR
	cy = b + 64
	goto a4
a5:
	cF = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cF {
		cI = cF
		goto a6
	}
	al = u
	am = d
	aa = l
	an = c
	ao = 151
	goto o
a8:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	es = m.G26
	if cN != 0 {
		q = u
		r = es
		s = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	et = m.G26
	q = u
	r = et
	s = c
	goto d
}
func Fn4017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+762976, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+106450, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+13554, 1824, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+106450, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[10])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[11])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+13583, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+13554, 2195, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+762976, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+106450, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+7742, 2223, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+106450, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[10])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[12])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+7771, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+7742, 2599, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+762976, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+106450, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+7806, 2627, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+106450, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[10])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[13])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+7835, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+7806, 3003, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+762976, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 62910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+106450, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+62881, 3031, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 62910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+106450, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[10])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[14])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+62910, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+62881, 3402, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+762976, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 20820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+106450, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+20791, 3430, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 20820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+106450, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[10])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[15])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+20820, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+20791, 3801, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+762976, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 79199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+106450, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+79170, 3829, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 79199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+106450, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[10])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[16])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+79199, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+79170, 4200, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+762976, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57460
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+106450, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+57431, 4228, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 57460
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+106450, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[10])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[17])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+57460, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+57431, 4604, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bo, b, bp, e, s, t, P, u, Q, v, bq, br, bs, w, R int32
	var bt, bu, S, bv, bw, bx, by, T, bz, bA, bB, bC, U, bD, bE, bF int32
	var bG, V, bH, bI, bJ, bK, W, bL, bM, bN, bO, x, X, bP, bQ, Y int32
	var bR, bS, bT, bU, Z, bV, bW, bX, bY, aa, bZ, b0, b1, b2, ab, b3 int32
	var b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, cc, cd, ce, ae, cf, cg int32
	var ch, ci, af, cj, ck, cl, cm, ag, cn, co, cp, cq, ah, cr, cs, ct int32
	var y, ai, cu, cv, aj, cw, cx, cy, cz, ak, cA, cB, cC, cD, al, cE int32
	var cF, am, i, an, j, ao, cG, ap, cH, aq, k, ar, cI, as, cJ, at int32
	var l, cK, z, cL, A, au, B, av, cM, C, aw, cN, cO, ax, cP, cQ int32
	var cR, cS, ay, cT, cU, cV, cW, az, cX, cY, cZ, c0, aA, c1, c2, c3 int32
	var c4, aB, c5, c6, c7, c8, D, aC, c9, da, aD, db, dc, dd, de, aE int32
	var df, dg, dh, di, aF, dj, dk, dl, dm, aG, dn, do, dp, dq, aH, dr int32
	var ds, dt, du, aI, dv, dw, dx, dy, aJ, dz, dA, dB, dC, aK, dD, dE int32
	var dF, dG, aL, dH, dI, dJ, dK, aM, dL, dM, dN, E, aN, dO, dP, aO int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, dX, aQ, dY, dZ, aR, n, aS, F int32
	var aT, d0, aU, d1, aV, G, aW, d2, aX, d3, aY, o, d4, d5, d6, f int32
	var g, h, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, aZ, H, eu, a0, ev, ew, c int32
	var I, a1, J, ex, d, a2, ey, ez, a3, a4, a5, a6, a7, a8, a9, K int32
	var ba, bb, bc, bd, be, L, p, bf, bg, bh, bi, q, eA, eB, eC, N int32
	var r, bj, bk, bl, bm, bn int32
	_, _ = d6, eC
	O = 0
	bo = m.G0
	b = bo - 288
	m.G0 = b
	base.MemoryFill(m, b+176, O, int32(104))
	bp = m.G1
	base.MemoryCopy(m, b+64, bp+762976, int32(108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+106450, b)
	a = m.M
c:
	N = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+176+N)))
	if r == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bl = N + 4
	if bl != 104 {
		N = bl
		goto o
	}
	bm = m.G1
	Fn3811(m, bm+74071, 4632, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 74100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+106450, b+32)
	a = m.M
	goto c
b:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	el = *(*int32)(unsafe.Add(a, uint32(b)+212))
	em = *(*int32)(unsafe.Add(a, uint32(b)+208))
	en = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	er = *(*int32)(unsafe.Add(a, uint32(b)+188))
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	et = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if a0 == 0 {
		goto q
	}
	ev = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, H, aZ)
	a = m.M
	c = ev
r:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		J = I
		goto s
	}
	a1 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	J = a1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[10])))
	if d == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
u:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[18])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if a3 == 0 {
		goto a
	}
	be = a3
v:
	L = 0
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+176+L)))
	if p == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bh = L + 4
	if bh != 104 {
		L = bh
		goto w
	}
	bn = be
	goto p
f:
	if l2 != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	cM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cM != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
z:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cN != 0 {
		goto B
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto C
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
C:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cQ
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR != 0 {
		goto D
	}
	cS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ay {
		goto E
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = ay + 1
E:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
D:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cV != 0 {
		goto F
	}
	cW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < az {
		goto G
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = az + 1
G:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cY
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cZ != 0 {
		goto H
	}
	c0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aA {
		goto I
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aA + 1
I:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c3 != 0 {
		goto J
	}
	c4 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aB {
		goto K
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB + 1
K:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 != 0 {
		goto L
	}
	c8 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c9 != 0 {
		goto N
	}
	da = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aD {
		goto O
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aD + 1
O:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dc
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto P
	}
	de = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aE {
		goto Q
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aE + 1
Q:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
P:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dh != 0 {
		goto R
	}
	di = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aF {
		goto S
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aF + 1
S:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dl != 0 {
		goto T
	}
	dm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aG {
		goto U
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG + 1
U:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = do
T:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dp != 0 {
		goto V
	}
	dq = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aH {
		goto W
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH + 1
W:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ds
V:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt != 0 {
		goto X
	}
	du = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aI {
		goto Y
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aI + 1
Y:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
X:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dx != 0 {
		goto Z
	}
	dy = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aJ {
		goto aa
	}
	dz = m.G14
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ + 1
aa:
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dA
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dB != 0 {
		goto ab
	}
	dC = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aK {
		goto ac
	}
	dD = m.G14
	*(*int32)(unsafe.Add(a, uint32(dD))) = aK + 1
ac:
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dF != 0 {
		goto ad
	}
	dG = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aL {
		goto ae
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL + 1
ae:
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		goto af
	}
	dK = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aM {
		goto ag
	}
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM + 1
ag:
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dM
af:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dN != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = E
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO != 0 {
		goto aj
	}
	dP = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < aO {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aO + 1
ak:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dS != 0 {
		goto al
	}
	dT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aP {
		goto am
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = aP + 1
am:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dV
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dW != 0 {
		goto an
	}
	dX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aQ {
		goto ao
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ + 1
ao:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aR != 0 {
		F = aR
		goto ap
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	F = n
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aT != 0 {
		G = aT
		goto ar
	}
	d0 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aU {
		goto as
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	G = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aW != 0 {
		f = aW
		g = G
		h = F
		goto b
	}
	d2 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < aX {
		goto at
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aY
	f = aY
	g = G
	h = F
	goto b
g:
	v = 0
	bq = m.G1
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+74100, v)
	a = m.M
	if br < v {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs != 0 {
		goto au
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
au:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt != 0 {
		goto aw
	}
	bu = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < S {
		goto ax
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = S + 1
ax:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bx != 0 {
		goto ay
	}
	by = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < T {
		goto az
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = T + 1
az:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bB != 0 {
		goto aA
	}
	bC = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < U {
		goto aB
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = U + 1
aB:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bF != 0 {
		goto aC
	}
	bG = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < V {
		goto aD
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = V + 1
aD:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bI
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bJ != 0 {
		goto aE
	}
	bK = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < W {
		goto aF
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = W + 1
aF:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bN != 0 {
		goto aG
	}
	bO = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bP != 0 {
		goto aI
	}
	bQ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Y {
		goto aJ
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = Y + 1
aJ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bS
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bT != 0 {
		goto aK
	}
	bU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Z {
		goto aL
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z + 1
aL:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bX != 0 {
		goto aM
	}
	bY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aa {
		goto aN
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aa + 1
aN:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 0 {
		goto aO
	}
	b2 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ab {
		goto aP
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab + 1
aP:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b4
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b5 != 0 {
		goto aQ
	}
	b6 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ac {
		goto aR
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ac + 1
aR:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b9 != 0 {
		goto aS
	}
	ca = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ad {
		goto aT
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = ad + 1
aT:
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cc
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cd != 0 {
		goto aU
	}
	ce = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ae {
		goto aV
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae + 1
aV:
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cg
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ch != 0 {
		goto aW
	}
	ci = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < af {
		goto aX
	}
	cj = m.G14
	*(*int32)(unsafe.Add(a, uint32(cj))) = af + 1
aX:
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cl != 0 {
		goto aY
	}
	cm = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ag {
		goto aZ
	}
	cn = m.G14
	*(*int32)(unsafe.Add(a, uint32(cn))) = ag + 1
aZ:
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		goto a0
	}
	cq = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah {
		goto a1
	}
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah + 1
a1:
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto a2
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto a4
	}
	cv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aj {
		goto a5
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj + 1
a5:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		goto a6
	}
	cz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ak {
		goto a7
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak + 1
a7:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cC != 0 {
		goto a8
	}
	cD = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < al {
		goto a9
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = al + 1
a9:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
a8:
	am = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if am != 0 {
		j = am
		goto ba
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	j = i
ba:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ao != 0 {
		k = ao
		goto bc
	}
	cG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ap {
		goto bd
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = ap + 1
bd:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	k = aq
bc:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ar != 0 {
		l = ar
		goto be
	}
	cI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < as {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = as + 1
bf:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	l = at
be:
	if 1 < uint32(l2) {
		f = l
		g = k
		h = j
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cK == 0 {
		bi = l2
		goto i
	}
	z = l2 + 1
	if z == 2 {
		f = l
		g = k
		h = j
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+176+z<<2)))
	if cL == 0 {
		bi = z
		goto i
	}
	f = l
	g = k
	h = j
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto h
q:
	ew = m.Env.PyObject_GetAttr(m, H, aZ)
	a = m.M
	c = ew
	goto r
a:
	bd = m.G1
	Fn3811(m, bd+74071, 5003, bd+1634)
	a = m.M
	be = 0
	goto v
t:
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		bb = K
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba
bi:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, a1, C, D, O, a2, a3, o, w, a4, a5, a6, x, P int32
	var E, Q, a7, F, a8, r, R, y, a9, ba, bb, S, T, U, bc, bd int32
	var be, V, W, h, bf, X, bg, Y, bh, bi, j, z, Z, bj, bk, G int32
	var H, aa, ab, ac, ad, s, q, ae, af, k, ag, ah, ai, aj, bl, ak int32
	var bm, al, bn, bo, c, am, an, bp, ao, bq, ap, br, bs, aq, ar, bt int32
	var as, l, at, au, bu, av, bv, aw, bw, bx, d, ax, ay, by, az, bz int32
	var aA, bA, bB, aB, aC, bC, aD, n, aE, aF, bD, aG, bE, aH, bF, bG int32
	var e, aI, aJ, bH, aK, bI, aL, bJ, bK, aM, aN, bL, aO, A, aP, aQ int32
	var aR, aS, I, J, bM, bN, bO, f, g, aT, aU, t, u, aV, aW, K int32
	var L, i, aX, p, B, aY, aZ, v int32
	var bP int64
	_, _ = a6, bb
	N = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a1 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == N {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 47527
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107070
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+106450, b)
	a = m.M
c:
	W = m.G1
	Fn5524(m, W+47506, 9, W+2186)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = p
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		v = p
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = p
	goto d
a:
	aX = m.G1
	Fn5524(m, aX+47506, i, aX+2186)
	a = m.M
	p = 0
	goto e
f:
	bf = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[22])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if Y == 0 {
		goto B
	}
	bh = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	j = bh
C:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto D
	}
	if 1073741823 < z {
		goto n
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = m.G32
	if bj == bk {
		goto E
	}
	s = j
	q = 0
	ae = b + 60
	af = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	k = Fn5544(m, s, ae, af)
	a = m.M
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if k != 0 {
		goto G
	}
	i = 15
	goto a
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto p
	}
	bc = m.G20
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, U, bd)
	a = m.M
	if be != 0 {
		goto I
	}
	i = 15
	goto a
J:
	if o == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
h:
	Q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if r == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		h = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	h = r
	goto f
l:
	if l2 != 1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	E = x
	goto h
m:
	a2 = m.G1
	a3 = Fn5564(m, l3, l1+l2<<2, b+56, b+52, l2, C, a2+47527)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < 0 {
		goto J
	}
	if l2 != 0 {
		E = o
		goto h
	}
	if o != 0 {
		E = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 47527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107070
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+106450, b+32)
	a = m.M
	goto c
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
p:
	V = Fn5565(m, F)
	a = m.M
	if V != 0 {
		h = V
		goto f
	}
	i = 15
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
B:
	bi = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	j = bi
	goto C
i:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	i = L
	goto a
j:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		i = u
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		i = u
		goto a
	}
	K = t
	L = u
	goto i
b:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		i = g
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU == 0 {
		K = f
		L = g
		goto i
	}
	i = g
	goto a
k:
	bM = m.G1
	bN = m.G24
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+53042)
	a = m.M
	f = I
	g = J
	goto b
D:
	if z <= 1073741823 {
		goto M
	}
	i = 15
	goto a
E:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	s = G
	q = H
	ae = b + 56
	af = 2
	goto F
G:
	bl = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[23])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if al == 0 {
		goto P
	}
	bn = m.T0[al].(func(*base.Module, int32, int32) int32)(m, k, ak)
	a = m.M
	c = bn
Q:
	if c != 0 {
		goto R
	}
	t = k
	u = 16
	goto j
P:
	bo = m.Env.PyObject_GetAttr(m, k, ak)
	a = m.M
	c = bo
	goto Q
R:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[24])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	if ap == 0 {
		goto S
	}
	br = m.G1
	bs = m.Env.Py_EnterRecursiveCall(m, br+14230)
	a = m.M
	if bs == 0 {
		goto T
	}
	f = c
	g = 16
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bu = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[23])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aw == 0 {
		goto U
	}
	bw = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l, av)
	a = m.M
	d = bw
V:
	if d != 0 {
		goto W
	}
	t = l
	u = 17
	goto j
S:
	as = m.Env.PyObject_Call(m, c, ao, int32(0))
	a = m.M
	if as != 0 {
		l = as
		goto s
	}
	f = c
	g = 16
	goto b
T:
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		l = aq
		goto s
	}
	ar = 16
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		f = c
		g = ar
		goto b
	}
	I = c
	J = ar
	goto k
U:
	bx = m.Env.PyObject_GetAttr(m, l, av)
	a = m.M
	d = bx
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	by = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[25])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	if aA == 0 {
		goto X
	}
	bA = m.G1
	bB = m.Env.Py_EnterRecursiveCall(m, bA+14230)
	a = m.M
	if bB == 0 {
		goto Y
	}
	f = d
	g = 17
	goto b
v:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[23])))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aH == 0 {
		goto Z
	}
	bF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, n, aG)
	a = m.M
	e = bF
aa:
	if e != 0 {
		goto ab
	}
	t = n
	u = 18
	goto j
X:
	aD = m.Env.PyObject_Call(m, d, az, int32(0))
	a = m.M
	if aD != 0 {
		n = aD
		goto v
	}
	f = d
	g = 17
	goto b
Y:
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, az, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		n = aB
		goto v
	}
	aC = 17
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		I = d
		J = aC
		goto k
	}
	f = d
	g = aC
	goto b
Z:
	bG = m.Env.PyObject_GetAttr(m, n, aG)
	a = m.M
	e = bG
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bH = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[26])))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bI)+64))
	if aL == 0 {
		goto ac
	}
	bJ = m.G1
	bK = m.Env.Py_EnterRecursiveCall(m, bJ+14230)
	a = m.M
	if bK == 0 {
		goto ad
	}
	f = e
	g = 18
	goto b
y:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		p = A
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		p = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto e
ac:
	aO = m.Env.PyObject_Call(m, e, aK, int32(0))
	a = m.M
	if aO != 0 {
		A = aO
		goto y
	}
	f = e
	g = 18
	goto b
ad:
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, e, aK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		A = aM
		goto y
	}
	aN = 18
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		I = e
		J = aN
		goto k
	}
	f = e
	g = aN
	goto b
M:
	aR = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	aS = 15
	if aR != 0 {
		i = aS
		goto a
	}
	K = h
	L = aS
	goto i
}
func Fn6868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, c, bG, a4, a5, bH, a6, bI, bJ, eh, ei, Q, ej, ar, bK int32
	var as, bL, A, a7, bM, bN, ek, el, l, bO, bP, bQ, at, em, en, eo int32
	var bR, bS, au, bT, bU, bV, bW, ep, eq, bX, bY, bZ, av, er, b0, b1 int32
	var a8, es, a9, aw, ax, ay, b2, az, e, R, b3, g, n, et, eu, b4 int32
	var ev, ba, b5, bb, b6, b7, bc, bd, b8, b9, ew, ex, ey, be, ca, cb int32
	var cc, ez, bf, eA, S, cd, ce, eB, eC, eD, cf, t, eE, cg, eF, ch int32
	var eG, eH, u, ci, cj, eI, eJ, T, U, ck, cl, bg, bh, cm, cn, y int32
	var B, aA, aB, co, V, cp, cq, cr, cs, ct, bi, cu, cv, cw, h, W int32
	var cx, cy, o, eK, bj, C, eL, cz, bk, cA, bl, cB, eM, aC, i, j int32
	var eN, cC, eO, cD, eP, eQ, k, X, eR, eS, bm, bn, cE, cF, cG, cH int32
	var Y, O, cI, cJ, Z, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aD, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, z, c1, aa, c2, ab, c3, p, d, c4 int32
	var eT, bo, eU, ac, c5, c6, eV, eW, eX, c7, v, eY, c8, eZ, c9, e0 int32
	var e1, f, da, db, e2, e3, e4, e5, dc, e6, dd, bp, de, bq, br, df int32
	var dg, bs, dh, e7, ad, di, bt, bu, dj, e8, dk, bv, P, e9, fa, fb int32
	var aE, bw, dl, bx, dm, fc, dn, by, do, fd, dp, ae, bz, fe, aF, dq int32
	var dr, ff, fg, aG, ds, dt, du, dv, dw, dx, aH, aI, dy, dz, dA, dB int32
	var aJ, dC, dD, dE, dF, dG, dH, dI, bA, bB, bC, bD, bE, dJ, aK, dK int32
	var dL, dM, dN, dO, dP, aL, aM, aN, aO, aP, aQ, aR, dQ, dR, af, ag int32
	var ah, ai, aj, ak, aS, aT, aU, aV, aW, aX, dS, dT, D, al, am, an int32
	var ao, dU, dV, aY, aZ, a0, a1, dW, dX, E, F, G, dY, dZ, d0, d1 int32
	var d2, d3, d4, q, r, s, w, d5, bF, H, I, J, K, d6, d7, x int32
	var L, N, a2, d8, d9, a3, ea, eb, ec, ed, ee, ef, ap, aq int32
	_, _ = eo, fg
	eg = m.G0
	b = eg - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto ao
	}
	ap = b
	aq = 0
g:
	m.G0 = ap + 48
	return aq
ao:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	if l3 == bG {
		goto M
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 <= -1 {
		goto b
	}
	if a4 == 0 {
		goto M
	}
	if l2 != 2 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bH + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bI + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	bJ = 0
	eh = m.G1
	ei = Fn6687(m, l3, l1+l2<<2, b+36, c, b+24, bJ, a4, eh+39880, 1)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ei < bJ {
		goto ar
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = Q
	a7 = ej
as:
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= bM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bM + 1
at:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bN
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	l = m.Env.PyObject_VectorcallMethod(m, el, b+36, int32(-2147483647), bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if l != 0 {
		goto au
	}
	bQ = m.G1
	Fn6255(m, bQ+39755, 2144, bQ+2714)
	a = m.M
	x = b
	L = c
	N = 0
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if a2 == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d8 {
		goto o
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d9
	if d9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if a3 == 0 {
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ea {
		goto p
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eb
	if eb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
p:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= ec {
		ap = x
		aq = N
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	if ed != 0 {
		ap = x
		aq = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ap = x
	aq = N
	goto g
q:
	ef = m.G1
	Fn6255(m, ef+39755, 2143, ef+2714)
	a = m.M
	ap = b
	aq = 0
	goto g
av:
	ee = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ee
	if ee != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto q
au:
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ep = m.G11
	if bW == ep {
		goto aw
	}
	eq = m.G13
	if bW != eq {
		goto ax
	}
aw:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if bX <= 1073741823 {
		goto ay
	}
	az = 0
	e = l
	R = 0
r:
	b3 = b + 40
	g = 0
	n = az
i:
	if R != 0 {
		goto az
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eu = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if et != eu {
		goto aA
	}
	if b4 <= n {
		goto j
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ev+n<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if b5 < 1073741824 {
		b7 = b5
		bc = ba
		goto P
	}
	bd = ba
Q:
	h = bd
	W = n + 1
aB:
	if g == 0 {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bj = eK
aC:
	C = *(*int32)(unsafe.Add(a, uint32(bj)))
	if C == 0 {
		goto aD
	}
	eL = m.G5
	if C != eL {
		goto aE
	}
aD:
	cz = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cz != 0 {
		bj = cz
		goto aC
	}
	bk = 0
	aC = bk
	i = bk
	j = bk
aF:
	eN = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[28])))
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cD == 0 {
		goto aG
	}
	eP = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, h, cC)
	a = m.M
	k = eP
aH:
	if k == 0 {
		goto c
	}
	X = m.Env.PyDict_Copy(m, c)
	a = m.M
	if X == 0 {
		goto aI
	}
	eR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eS = m.G32
	if eR == eS {
		goto aJ
	}
	Y = k
	O = 0
	cI = -2147483647
	cJ = b3
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	Z = m.Env.PyObject_VectorcallDict(m, Y, cJ, cI, X)
	a = m.M
	if O == 0 {
		goto t
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		goto t
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cL
	if cL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	cO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cO {
		goto S
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP
	if cP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	if Z == 0 {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto T
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	cS = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aC
	if aD == 0 {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	if i == 0 {
		goto v
	}
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto v
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if j != 0 {
		goto aL
	}
	H = h
	I = b
	J = c
	K = Z
k:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		x = I
		L = J
		N = K
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		x = I
		L = J
		N = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = I
	L = J
	N = K
	goto h
b:
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if au == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV < 1073741824 {
		goto av
	}
	goto q
ar:
	if Q == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 39880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 29262
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, at+106450, b)
	a = m.M
	goto b
M:
	if l2 != 2 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bK + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bL + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	A = ar
	a7 = as
	goto as
a:
	d5 = m.G1
	Fn6255(m, d5+39755, w, d5+2714)
	a = m.M
	bF = 0
	if q == bF {
		x = r
		L = s
		N = bF
		goto h
	}
	H = q
	I = r
	J = s
	K = bF
	goto k
U:
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	q = d0
	r = d1
	s = d2
	w = d4
	goto a
l:
	if E != 0 {
		goto aO
	}
	q = F
	r = b
	s = c
	w = G
	goto a
V:
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dW {
		E = aY
		F = a0
		G = a1
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dX
	if dX != 0 {
		E = aY
		F = a0
		G = a1
		goto l
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	E = aY
	F = a0
	G = a1
	goto l
m:
	if D == 0 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dU {
		goto x
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dV
	if dV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if am == 0 {
		E = al
		F = an
		G = ao
		goto l
	}
	aY = al
	aZ = am
	a0 = an
	a1 = ao
	goto V
W:
	dS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dS {
		D = aS
		al = aT
		am = aU
		an = aV
		ao = aX
		goto m
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dT
	if dT != 0 {
		D = aS
		al = aT
		am = aU
		an = aV
		ao = aX
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	D = aS
	al = aT
	am = aU
	an = aV
	ao = aX
	goto m
n:
	if aj == 0 {
		D = af
		al = ag
		am = ah
		an = ai
		ao = ak
		goto m
	}
	aS = af
	aT = ag
	aU = ah
	aV = ai
	aW = aj
	aX = ak
	goto W
X:
	dQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dQ {
		af = aL
		ag = aM
		ah = aN
		ai = aO
		aj = aQ
		ak = aR
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dR
	if dR != 0 {
		af = aL
		ag = aM
		ah = aN
		ai = aO
		aj = aQ
		ak = aR
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	af = aL
	ag = aM
	ah = aN
	ai = aO
	aj = aQ
	ak = aR
	goto n
Y:
	if 1073741823 < a9 {
		az = aw
		e = ax
		R = ay
		goto r
	}
	b2 = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		az = aw
		e = ax
		R = ay
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	az = aw
	e = ax
	R = ay
	goto r
ax:
	av = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if av != 0 {
		goto aP
	}
	b1 = 0
aQ:
	a8 = 0
	aL = a8
	aM = a8
	aN = a8
	aO = 0
	aP = l
	aQ = b1
	aR = 2144
	goto X
ay:
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	bZ = 0
	a9 = bY
	aw = bZ
	ax = l
	ay = bZ
	goto Y
aR:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = es
	aw = -1
	ax = av
	ay = b0
	goto Y
aP:
	er = *(*int32)(unsafe.Add(a, uint32(av)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(er)+112))
	if b0 != 0 {
		goto aR
	}
	b1 = av
	goto aQ
Z:
	dJ = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aC
	if aK == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dO {
		goto A
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dP
	if dP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if bD == 0 {
		af = bA
		ag = bB
		ah = bC
		ai = h
		aj = e
		ak = bE
		goto n
	}
	aL = bA
	aM = bB
	aN = bC
	aO = h
	aP = bD
	aQ = e
	aR = bE
	goto X
aa:
	bA = dI
	bB = p
	bC = z
	bD = d
	bE = 2147
	goto Z
aS:
	dI = 0
	goto aa
j:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	cc = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[29])))
	bf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[30])))
	eA = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ez, bf, eA)
	a = m.M
	if S == 0 {
		goto aT
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		t = S
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cd + 1
	t = S
ac:
	eE = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[31])))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if ch == 0 {
		goto aU
	}
	eG = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, t, cg)
	a = m.M
	u = eG
aV:
	if u != 0 {
		goto aW
	}
	aY = 0
	aZ = t
	a0 = g
	a1 = 2149
	goto V
az:
	b8 = m.T0[R].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b8 != 0 {
		h = b8
		W = n
		goto aB
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto j
	}
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = Fn6292(m, b9, ex)
	a = m.M
	if ey != 0 {
		goto aX
	}
	be = 0
	aS = be
	aT = be
	aU = be
	aV = g
	aW = e
	aX = 2144
	goto W
P:
	*(*int32)(unsafe.Add(a, uint32(bc))) = b7 + 1
	bd = bc
	goto Q
aA:
	if b4 <= n {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b6 {
		bd = bb
		goto Q
	}
	b7 = b6
	bc = bb
	goto P
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aT:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto ad
	}
	eB = m.G20
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, ce, eC)
	a = m.M
	if eD != 0 {
		goto aY
	}
	q = g
	r = b
	s = c
	w = 2149
	goto a
ad:
	cf = Fn6258(m, bf)
	a = m.M
	if cf != 0 {
		t = cf
		goto ac
	}
	q = g
	r = b
	s = c
	w = 2149
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aU:
	eH = m.Env.PyObject_GetAttr(m, t, cg)
	a = m.M
	u = eH
	goto aV
aW:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	eI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eJ = m.G32
	if eI == eJ {
		goto aZ
	}
	y = 0
	B = u
	aA = -2147483646
	aB = b3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	co = 0
	V = Fn6235(m, B, aB, aA, co)
	a = m.M
	if y == co {
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	ct = 2149
	if V == 0 {
		q = g
		r = b
		s = c
		w = ct
		goto a
	}
	bi = 0
	Fn6291(m, V, bi, bi, bi)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		q = g
		r = b
		s = c
		w = ct
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	cw = 2149
	if cv == 0 {
		d0 = g
		d1 = b
		d2 = c
		d3 = V
		d4 = cw
		goto U
	}
	q = g
	r = b
	s = c
	w = cw
	goto a
aZ:
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ck + 1
a0:
	cl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cl {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cl + 1
a1:
	bg = 3
	bh = b + 36
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		y = U
		B = T
		aA = bg
		aB = bh
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cn
	if cn != 0 {
		y = U
		B = T
		aA = bg
		aB = bh
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = U
	B = T
	aA = bg
	aB = bh
	goto B
aE:
	cA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cA + 1
a2:
	bl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cB + 1
a3:
	eM = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	aC = C
	i = bl
	j = eM
	goto aF
aG:
	eQ = m.Env.PyObject_GetAttr(m, h, cC)
	a = m.M
	k = eQ
	goto aH
c:
	z = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	if z != 0 {
		goto a4
	}
	c1 = 0
	p = c1
	d = c1
D:
	c4 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[29])))
	bo = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[30])))
	eU = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eT, bo, eU)
	a = m.M
	if ac == 0 {
		goto a5
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c5 {
		v = ac
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c5 + 1
	v = ac
ag:
	eY = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[31])))
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if c9 == 0 {
		goto a6
	}
	e0 = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, v, c8)
	a = m.M
	f = e0
a7:
	if f == 0 {
		dI = v
		goto aa
	}
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < da {
		goto ah
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = db
	if db != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	if d == f {
		aF = 1
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+84))
	if -1 < e3 {
		goto F
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if e4&64 == 0 {
		goto F
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(e5)+84))
	if -1 < dc {
		goto ai
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if e6&64 == 0 {
		goto ai
	}
	dd = 1
	if d == f {
		ad = dd
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bp == 0 {
		goto a8
	}
	de = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if 1 <= de {
		goto a9
	}
	di = 0
ba:
	aF = di
E:
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	if z == 0 {
		goto ak
	}
	ff = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ff == p {
		goto ak
	}
	fg = m.Env.PyException_SetTraceback(m, z, p)
	a = m.M
ak:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = z
	if aG == 0 {
		goto G
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ds {
		goto G
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dt
	if dt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if d == 0 {
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if p == 0 {
		goto I
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	if aF != 0 {
		goto bb
	}
	aH = 0
	bA = aH
	bB = aH
	bC = aH
	bD = aH
	bE = 2146
	goto Z
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cZ {
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c0
	if c0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
aJ:
	bm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cE + 1
bc:
	cF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cF + 1
bd:
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		goto al
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	Y = bm
	O = bn
	cI = 2
	cJ = b + 36
	goto aK
aL:
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(cX <= 1073741823) {
		H = h
		I = b
		J = c
		K = Z
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		H = h
		I = b
		J = c
		K = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	H = h
	I = b
	J = c
	K = Z
	goto k
a4:
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c2 + 1
be:
	ab = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ab == 0 {
		p = 0
		d = aa
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		p = ab
		d = aa
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c3 + 1
	p = ab
	d = aa
	goto D
am:
	goto aS
a5:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bf
	}
	eV = m.G20
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, c6, eW)
	a = m.M
	if eX == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	c7 = Fn6258(m, bo)
	a = m.M
	if c7 == 0 {
		goto am
	}
	v = c7
	goto ag
a6:
	e1 = m.Env.PyObject_GetAttr(m, v, c8)
	a = m.M
	f = e1
	goto a7
F:
	fe = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	aF = fe
	goto E
ai:
	if dc&67108864 == 0 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= bt {
		goto bg
	}
	bz = 0
an:
	aF = bz
	goto E
d:
	di = ad
	goto ba
a8:
	bs = d
bh:
	if bs == 0 {
		goto bi
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dh != f {
		bs = dh
		goto bh
	}
	ad = dd
	goto d
a9:
	bq = bp + 16
	br = de + -1
bj:
	df = *(*int32)(unsafe.Add(a, uint32(bq)))
	dg = base.B2i32(df == f)
	if df == f {
		ad = dg
		goto d
	}
	if br != 0 {
		bq = bq + 4
		br = br + -1
		goto bj
	}
	ad = dg
	goto d
bi:
	e7 = m.G23
	ad = base.B2i32(f == e7)
	goto d
bg:
	bu = f + 16
	dj = bt
bk:
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if d == e8 {
		goto bl
	}
	dk = dj + -1
	if dk != 0 {
		bu = bu + 4
		dj = dk
		goto bk
	}
	bv = 0
bm:
	P = *(*int32)(unsafe.Add(a, uint32(f+16+bv<<2)))
	e9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+84))
	if -1 < fa {
		goto e
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if fb&64 == 0 {
		goto e
	}
	aE = 1
	if d == P {
		ae = aE
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bw == 0 {
		goto bn
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if dl < 1 {
		goto e
	}
	bx = bw + 16
	dm = dl
bo:
	fc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fc == P {
		ae = aE
		goto f
	}
	dn = dm + -1
	if dn == 0 {
		goto e
	}
	bx = bx + 4
	dm = dn
	goto bo
bl:
	bz = 1
	goto an
f:
	bz = ae
	goto an
bp:
	ae = 0
	goto f
e:
	dp = bv + 1
	if dp != bt {
		bv = dp
		goto bm
	}
	goto bp
bn:
	by = d
bq:
	if by == 0 {
		goto br
	}
	do = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if do != P {
		by = do
		goto bq
	}
	ae = aE
	goto f
br:
	fd = m.G23
	if P == fd {
		ae = aE
		goto f
	}
	goto e
bb:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+88))
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = dy
	if aI == dy {
		goto J
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dz {
		goto J
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dA
	if dA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	dB = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aC
	if aJ == 0 {
		goto K
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dC {
		goto K
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dD
	if dD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	if i == 0 {
		goto L
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dE {
		goto L
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dF
	if dF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if j == 0 {
		g = h
		n = W
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		g = h
		n = W
		goto i
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		g = h
		n = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = h
	n = W
	goto i
aO:
	dY = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(dY <= 1073741823) {
		q = F
		r = b
		s = c
		w = G
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dZ
	if dZ != 0 {
		q = F
		r = b
		s = c
		w = G
		goto a
	}
	d0 = F
	d1 = b
	d2 = c
	d3 = E
	d4 = G
	goto U
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+818544, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106450, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+13410, 3916, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106450, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 4301
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+13410, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[32])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+13583, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[33])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[33])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[34])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[35])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 4290
	goto b
bi:
	j = 4290
	goto t
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bp, b, bq, f, v, w, P, x, Q, y, br, bs, bt, z, R int32
	var bu, bv, S, bw, bx, by, bz, T, bA, bB, bC, bD, U, bE, bF, bG int32
	var bH, V, bI, bJ, bK, bL, W, bM, bN, bO, bP, A, X, bQ, bR, Y int32
	var bS, bT, bU, bV, Z, bW, bX, bY, bZ, aa, b0, b1, b2, b3, ab, b4 int32
	var b5, b6, b7, ac, b8, b9, ca, cb, ad, cc, cd, ce, cf, ae, cg, ch int32
	var ci, cj, af, ck, cl, cm, cn, ag, co, cp, cq, cr, ah, cs, ct, cu int32
	var B, ai, cv, cw, aj, cx, cy, cz, cA, ak, cB, cC, cD, cE, al, cF int32
	var cG, am, l, an, n, ao, cH, ap, cI, aq, o, ar, cJ, as, cK, at int32
	var p, cL, C, cM, D, au, E, av, cN, F, aw, cO, cP, ax, cQ, cR int32
	var cS, cT, ay, cU, cV, cW, cX, az, cY, cZ, c0, c1, aA, c2, c3, c4 int32
	var c5, aB, c6, c7, c8, c9, G, aC, da, db, aD, dc, dd, de, df, aE int32
	var dg, dh, di, dj, aF, dk, dl, dm, dn, aG, do, dp, dq, dr, aH, ds int32
	var dt, du, dv, aI, dw, dx, dy, dz, aJ, dA, dB, dC, dD, aK, dE, dF int32
	var dG, dH, aL, dI, dJ, dK, dL, aM, dM, dN, dO, H, aN, dP, dQ, aO int32
	var dR, dS, dT, dU, aP, dV, dW, dX, dY, aQ, dZ, d0, aR, q, aS, I int32
	var aT, d1, aU, d2, aV, J, aW, d3, aX, d4, aY, r, d5, d6, d7, g int32
	var h, i, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, d, aZ, c, eu, K, a0, ev, ew int32
	var a1, ex, ey, e, a2, ez, eA, a3, a4, a5, a6, a7, a8, a9, j, ba int32
	var bb, bc, bd, k, be, bf, L, s, bg, bh, bi, bj, t, eB, eC, eD int32
	var N, u, bk, bl, bm, bn, bo int32
	_, _ = d7, eD
	O = 0
	bp = m.G0
	b = bp - 288
	m.G0 = b
	base.MemoryFill(m, b+64, O, int32(104))
	bq = m.G1
	base.MemoryCopy(m, b+176, bq+818544, int32(108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, r+106450, b)
	a = m.M
c:
	N = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	if u == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bm = N + 4
	if bm != 104 {
		N = bm
		goto p
	}
	bn = m.G1
	Fn6255(m, bn+7712, 4319, bn+2714)
	a = m.M
	bo = 0
q:
	m.G0 = b + 288
	return bo
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, t+106450, b+32)
	a = m.M
	goto c
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	en = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
r:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto s
	}
	j = 4709
t:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
b:
	be = m.G1
	Fn6255(m, be+7712, k, be+2714)
	a = m.M
	bf = 0
u:
	L = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	if s == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bi = L + 4
	if bi != 104 {
		L = bi
		goto v
	}
	bo = bf
	goto q
f:
	if l2 != 2 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN != 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO != 0 {
		goto A
	}
	cP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ax {
		goto B
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ax + 1
B:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
A:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS != 0 {
		goto C
	}
	cT = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ay {
		goto D
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = ay + 1
D:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cW != 0 {
		goto E
	}
	cX = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < az {
		goto F
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = az + 1
F:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 != 0 {
		goto G
	}
	c1 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aA {
		goto H
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA + 1
H:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 != 0 {
		goto I
	}
	c5 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aB {
		goto J
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB + 1
J:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		goto K
	}
	c9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[32])))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
K:
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if da != 0 {
		goto M
	}
	db = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aD {
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aD + 1
N:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de != 0 {
		goto O
	}
	df = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aE {
		goto P
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE + 1
P:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
O:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di != 0 {
		goto Q
	}
	dj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aF {
		goto R
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aF + 1
R:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dm != 0 {
		goto S
	}
	dn = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aG {
		goto T
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aG + 1
T:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		goto U
	}
	dr = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < aH {
		goto V
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = aH + 1
V:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if du != 0 {
		goto W
	}
	dv = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aI {
		goto X
	}
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(dw))) = aI + 1
X:
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
W:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dy != 0 {
		goto Y
	}
	dz = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aJ {
		goto Z
	}
	dA = m.G14
	*(*int32)(unsafe.Add(a, uint32(dA))) = aJ + 1
Z:
	dB = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dC != 0 {
		goto aa
	}
	dD = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aK {
		goto ab
	}
	dE = m.G14
	*(*int32)(unsafe.Add(a, uint32(dE))) = aK + 1
ab:
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dG != 0 {
		goto ac
	}
	dH = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aL {
		goto ad
	}
	dI = m.G14
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL + 1
ad:
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dJ
ac:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		goto ae
	}
	dL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aM {
		goto af
	}
	dM = m.G26
	*(*int32)(unsafe.Add(a, uint32(dM))) = aM + 1
af:
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dO != 0 {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dP != 0 {
		goto ai
	}
	dQ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < aO {
		goto aj
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO + 1
aj:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		goto ak
	}
	dU = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aP {
		goto al
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = aP + 1
al:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dX != 0 {
		goto am
	}
	dY = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < aQ {
		goto an
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ + 1
an:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR != 0 {
		I = aR
		goto ao
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	I = q
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aT != 0 {
		J = aT
		goto aq
	}
	d1 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < aU {
		goto ar
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	J = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aW != 0 {
		g = I
		h = J
		i = aW
		goto a
	}
	d3 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aX {
		goto as
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = aX + 1
as:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	g = I
	h = J
	i = aY
	goto a
g:
	y = 0
	br = m.G1
	bs = Fn6687(m, l3, l1+l2<<2, b+176, y, b+64, l2, v, br+7771, y)
	a = m.M
	if bs < y {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto at
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
at:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		goto av
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto aw
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
aw:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
av:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		goto ax
	}
	bz = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < T {
		goto ay
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = T + 1
ay:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		goto az
	}
	bD = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < U {
		goto aA
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = U + 1
aA:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
az:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		goto aB
	}
	bH = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < V {
		goto aC
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = V + 1
aC:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bK != 0 {
		goto aD
	}
	bL = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < W {
		goto aE
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = W + 1
aE:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		goto aF
	}
	bP = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ != 0 {
		goto aH
	}
	bR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Y {
		goto aI
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = Y + 1
aI:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != 0 {
		goto aJ
	}
	bV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Z {
		goto aK
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = Z + 1
aK:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		goto aL
	}
	bZ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aa {
		goto aM
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aa + 1
aM:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 != 0 {
		goto aN
	}
	b3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ab {
		goto aO
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab + 1
aO:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 != 0 {
		goto aP
	}
	b7 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ac {
		goto aQ
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac + 1
aQ:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ca != 0 {
		goto aR
	}
	cb = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ad {
		goto aS
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = ad + 1
aS:
	cd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce != 0 {
		goto aT
	}
	cf = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ae {
		goto aU
	}
	cg = m.G14
	*(*int32)(unsafe.Add(a, uint32(cg))) = ae + 1
aU:
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		goto aV
	}
	cj = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < af {
		goto aW
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = af + 1
aW:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aV:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cm != 0 {
		goto aX
	}
	cn = m.G14
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ag {
		goto aY
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = ag + 1
aY:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cq != 0 {
		goto aZ
	}
	cr = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ah {
		goto a0
	}
	cs = m.G26
	*(*int32)(unsafe.Add(a, uint32(cs))) = ah + 1
a0:
	ct = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cu != 0 {
		goto a1
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cv != 0 {
		goto a3
	}
	cw = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aj {
		goto a4
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aj + 1
a4:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
a3:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cz != 0 {
		goto a5
	}
	cA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak {
		goto a6
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = ak + 1
a6:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cD != 0 {
		goto a7
	}
	cE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < al {
		goto a8
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = al + 1
a8:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
a7:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am != 0 {
		n = am
		goto a9
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	n = l
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao != 0 {
		o = ao
		goto bb
	}
	cH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ap {
		goto bc
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap + 1
bc:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aq
	o = aq
bb:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar != 0 {
		p = ar
		goto bd
	}
	cJ = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < as {
		goto be
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = as + 1
be:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	p = at
bd:
	if 1 < uint32(l2) {
		g = n
		h = o
		i = p
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cL == 0 {
		bj = l2
		goto i
	}
	C = l2 + 1
	if C == 2 {
		g = n
		h = o
		i = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if cM == 0 {
		bj = C
		goto i
	}
	g = n
	h = o
	i = p
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto h
s:
	eu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[36])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[36])))
	a1 = ew
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	ey = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[34])))
	if e == 0 {
		goto bi
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
bj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[35])))
	a3 = m.Env.PyObject_VectorcallMethod(m, eA, b+176, int32(-2147483647), e)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a3 != 0 {
		bf = a3
		goto u
	}
	k = 4698
	goto b
bi:
	j = 4698
	goto t
}
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, cU, b, cV, ap, aq, aT, ar, cW, cX, E, ab, cY, cZ, c0, ac int32
	var aU, l, c1, c2, c3, c4, ad, c5, c6, c7, aV, aW, aX, aY, aZ, a0 int32
	var c8, as, a1, c9, da, at, a2, a3, ae, db, dc, x, dd, de, d, au int32
	var e, F, a4, df, av, a5, dg, dh, a6, a7, di, dj, a8, a9, af, dk int32
	var ba, bb, ag, bc, w, aw, bd, ah, ai, c, aj, j, C, k, dl, dm int32
	var be, dn, ax, bf, ay, bg, bh, az, aA, bi, bj, do, dp, dq, bk, bl int32
	var aB, bm, bn, dr, ds, bo, bp, dt, bq, br, du, dv, dw, bs, dx, bt int32
	var bu, dy, dz, bv, bw, dA, bx, dB, by, dC, bz, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, bA, dM, dN, g, bB, bC, bD, bE, bF, bG, dO, bH int32
	var dP, aC, dQ, L, bI, bJ, dR, dS, dT, bK, n, N, bL, y, dU, bM int32
	var dV, dW, aD, bN, dX, dY, dZ, d0, aE, bO, ak, bP, bQ, bR, bS, bT int32
	var bU, bV, A, aF, bW, bX, d1, aG, bY, d2, aH, aI, G, z, bZ, b0 int32
	var f, b1, b2, b3, b4, d3, d4, H, aJ, b5, b6, b7, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, b8, b9, ed, I, aK, ca, cb, cc, ee, aL, ef, O int32
	var cd, ce, cf, eg, eh, ei, aM, ej, P, aN, cg, ch, al, ci, ek, el int32
	var cj, em, en, J, aO, ck, cl, cm, eo, ep, eq, er, es, et, eu, ev int32
	var cn, co, ew, K, Q, cp, cq, cr, am, cs, ex, ey, R, aP, aQ, aR int32
	var D, o, p, q, h, r, s, i, t, u, v, an, ct, cu, cv, cw int32
	var cx, cy, cz, S, T, U, V, W, X, Y, Z, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, B, ao, cO, cP, aa int32
	var ez, eA, eB, cQ, cR, eC, eD, cS, cT int64
	var eE, eF float64
	_, _, _ = c0, c7, dL
	aS = 0
	cU = m.G0
	b = cU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	cV = m.G1
	ez = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == aS {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto c
	}
	if ap == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 43300
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 107070
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, ad+106450, b+16)
	a = m.M
c:
	aZ = m.G1
	Fn8855(m, aZ+43290, 297, aZ+1770)
	a = m.M
	aa = 0
i:
	m.G0 = b + 96
	return aa
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao == 0 {
		aa = B
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cO {
		aa = B
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cP
	if cP != 0 {
		aa = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aa = B
	goto i
D:
	if W == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto m
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if Z == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	if Y == 0 {
		goto o
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cG {
		goto o
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cH
	if cH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	if S == 0 {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		goto p
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if X == 0 {
		B = U
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		B = U
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		B = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	B = U
	goto d
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		goto s
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	if cw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cx {
		goto t
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	cz = m.G1
	Fn8855(m, cz+43290, r, cz+1770)
	a = m.M
	S = o
	T = p
	U = 0
	V = q
	W = s
	X = t
	Y = u
	Z = v
	goto D
u:
	D = 0
	o = D
	p = D
	q = D
	h = aQ
	r = aR
	s = D
	i = D
	t = D
	u = D
	v = D
	goto a
E:
	if a0 != 0 {
		goto ad
	}
	c8 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[38])))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a1 {
		B = as
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a1 + 1
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[38])))
	B = da
	goto d
ae:
	aX = 0
	aY = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if aX <= aY {
		a0 = aY
		goto E
	}
	aQ = aX
	aR = 298
	goto u
af:
	if E == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c1 = m.G26
	if l == c1 {
		goto F
	}
	c2 = m.G14
	if l == c2 {
		goto F
	}
	c3 = m.G5
	if l != c3 {
		goto ae
	}
F:
	c4 = m.G26
	a0 = base.B2i32(l == c4)
	goto E
B:
	if l2 != 1 {
		goto ac
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	l = ac
	goto v
C:
	ar = 0
	cW = m.G1
	cX = Fn9016(m, l3, l1+l2<<2, b+80, ar, b+88, l2, ap, cW+43300, ar)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cX < ar {
		goto af
	}
	if l2 != 0 {
		l = E
		goto v
	}
	if E != 0 {
		l = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 43300
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 107070
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, ab+106450, b+48)
	a = m.M
	goto c
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	goto C
ad:
	at = 300
	a2 = 0
	a3 = m.Env.PyObject_Size(m, l)
	a = m.M
	if a3 == -1 {
		aQ = a2
		aR = at
		goto u
	}
	ae = m.Env.PyLong_FromSsize_t(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if ae == 0 {
		aQ = a2
		aR = at
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dc = m.G27
	if db == dc {
		d = ae
		goto ai
	}
	x = 0
	dd = Fn9075(m, b+92)
	a = m.M
	if dd < x {
		o = x
		p = x
		q = x
		h = x
		r = at
		s = x
		i = x
		t = x
		u = x
		v = x
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = de
ai:
	au = 0
	e = m.Env.PyList_New(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e == 0 {
		F = 0
		o = F
		p = F
		q = F
		h = F
		r = 301
		s = d
		i = au
		t = F
		u = F
		v = F
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
aj:
	df = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[39])))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		a6 = av
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[39])))
	a6 = dh
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	di = m.G11
	if a7 == di {
		goto al
	}
	dj = m.G13
	if a7 != dj {
		goto am
	}
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		a9 = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a8 + 1
	a9 = 0
an:
	bc = a9
	w = l
	aw = 0
ao:
	bd = 0
	ah = bd
	ai = bc
	c = d
	aj = bd
w:
	j = ah
	C = ai
	k = aj
G:
	if aw != 0 {
		goto ap
	}
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dm = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if dl != dm {
		goto aq
	}
	if be <= C {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(dn+C<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bf < 1073741824 {
		bh = bf
		az = ax
		goto H
	}
	aA = ax
I:
	G = C + 1
	z = aA
ar:
	if j == 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
as:
	if k == 0 {
		goto y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d3 = m.G27
	d4 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[40])))
	if b4 != d3 {
		goto at
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ&1 == 0 {
		goto au
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		aK = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b5 + 1
	aK = H
J:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto K
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	cc = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[41])))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[42])))
	ef = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aL, ef)
	a = m.M
	if O == 0 {
		goto av
	}
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if cd < 1073741824 {
		goto aw
	}
	if z == O {
		goto z
	}
L:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cr <= am {
		goto M
	}
	if am <= cr>>1 {
		goto M
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am + 1
	ex = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ex+am<<2))) = f
	j = z
	C = G
	k = f
	goto G
am:
	af = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if af != 0 {
		goto ay
	}
	bb = 0
az:
	ag = 0
	o = ag
	p = ag
	q = e
	h = bb
	r = 303
	s = d
	i = au
	t = ag
	u = ag
	v = d
	goto a
ay:
	dk = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	if ba != 0 {
		bc = -1
		w = af
		aw = ba
		goto ao
	}
	bb = af
	goto az
e:
	aP = 0
	o = z
	p = aP
	q = e
	h = w
	r = R
	s = d
	i = aP
	t = aP
	u = f
	v = c
	goto a
N:
	R = 308
	goto e
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dO&1 != 0 {
		goto aB
	}
	bH = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aC, dQ)
	a = m.M
	if L == 0 {
		goto aC
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		n = L
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	n = L
O:
	N = 310
	bL = 0
	y = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if y != 0 {
		goto aD
	}
	o = j
	p = g
	q = e
	h = n
	r = N
	s = d
	i = 0
	t = bL
	u = k
	v = c
	goto a
P:
	bG = 0
	o = j
	p = bG
	q = e
	h = bD
	r = bE
	s = d
	i = bF
	t = bG
	u = k
	v = c
	goto a
j:
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto Q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bm {
		goto R
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bn
	if bn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dr = m.G5
	if c == dr {
		goto aE
	}
	ds = m.G5
	if d == ds {
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bo) {
		goto aF
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bp) {
		goto S
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = dt * (1 - bp&3)
	if bq != 0 {
		goto aG
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	g = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aA
	}
	bB = 0
	bC = 309
aH:
	bD = bB
	bE = bC
	bF = 0
	goto P
ap:
	bi = m.T0[aw].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bi != 0 {
		G = C
		z = bi
		goto ar
	}
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto j
	}
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = Fn8879(m, bj, dp)
	a = m.M
	if dq != 0 {
		goto aI
	}
	bD = w
	bE = 303
	bF = 0
	goto P
H:
	*(*int32)(unsafe.Add(a, uint32(az))) = bh + 1
	aA = az
	goto I
aq:
	if be <= C {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w+16+C<<2)))
	bg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bg {
		aA = ay
		goto I
	}
	bh = bg
	az = ay
	goto H
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aE:
	dM = m.G5
	dN = m.Env.PyNumber_Subtract(m, dM, d)
	a = m.M
	g = dN
	goto b
A:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dz)+48))
	if bv == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if bw == 0 {
		goto k
	}
	dA = m.G39
	bx = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if dA != bx {
		g = bx
		goto b
	}
	dB = m.G39
	by = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < by {
		goto k
	}
	dC = m.G39
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = bz
	if bz != 0 {
		goto k
	}
	dD = m.G39
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 45
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+106850, b)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = bA
	bC = 309
	goto aH
S:
	dx = m.G27
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+48))
	if bt == 0 {
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu == 0 {
		goto A
	}
	dy = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = dy
	goto b
aF:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dw&1 == 0 {
		goto S
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
	g = c
	goto b
aG:
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dv = m.Env.PyLong_FromSsize_t(m, du*(1-bo&3)-bq)
	a = m.M
	g = dv
	goto b
T:
	aI = 0
	o = j
	p = g
	q = e
	h = aI
	r = 310
	s = d
	i = aI
	t = aI
	u = k
	v = c
	goto a
f:
	aF = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if aF != 0 {
		goto aJ
	}
	bW = 0
	o = j
	p = g
	q = e
	h = bW
	r = 311
	s = d
	i = bW
	t = A
	u = k
	v = c
	goto a
aB:
	bT = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		A = bT
		goto f
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU + 1
	A = bV
	goto f
aC:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aK
	}
	dR = m.G20
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bJ, dS)
	a = m.M
	if dT == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bK = Fn8853(m, aC)
	a = m.M
	if bK == 0 {
		goto T
	}
	n = bK
	goto O
aD:
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dU)+64))
	if bM == 0 {
		goto aL
	}
	dV = m.G1
	dW = m.Env.Py_EnterRecursiveCall(m, dV+14230)
	a = m.M
	if dW != 0 {
		o = j
		p = g
		q = e
		h = n
		r = N
		s = d
		i = y
		t = bL
		u = k
		v = c
		goto a
	}
	aD = 0
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, n, y, aD)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bN != 0 {
		ak = bN
		goto U
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX != 0 {
		o = j
		p = g
		q = e
		h = n
		r = N
		s = d
		i = y
		t = aD
		u = k
		v = c
		goto a
	}
	dY = m.G1
	dZ = m.G24
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetString(m, d0, dY+53042)
	a = m.M
	o = j
	p = g
	q = e
	h = n
	r = N
	s = d
	i = y
	t = aD
	u = k
	v = c
	goto a
U:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if bR <= 1073741823 {
		goto aM
	}
	A = ak
	goto f
aL:
	aE = 0
	bO = m.Env.PyObject_Call(m, n, y, aE)
	a = m.M
	if bO == aE {
		o = j
		p = g
		q = e
		h = n
		r = N
		s = d
		i = y
		t = aE
		u = k
		v = c
		goto a
	}
	ak = bO
	goto U
aM:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		A = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	A = ak
	goto f
aJ:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		aG = aF
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bX + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aG = d1
aN:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = g
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		aH = aG
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bY + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aH = d2
aO:
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	S = j
	T = g
	U = aH
	V = e
	W = d
	X = A
	Y = k
	Z = c
	goto D
g:
	if I != 0 {
		aK = I
		goto J
	}
	R = 303
	goto e
aP:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b6 != 0 {
		goto aQ
	}
	b9 = b8
aR:
	ed = m.Env.PyLong_FromLong(m, b9+1)
	a = m.M
	I = ed
	goto g
at:
	ea = m.G25
	if b4 != ea {
		goto aS
	}
	eE = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eb = m.Env.PyFloat_FromDouble(m, base.F64_add(eE, float64(1)))
	a = m.M
	I = eb
	goto g
au:
	b6 = aJ & 2
	b7 = int32(uint32(aJ) >> 3)
	if b7 == 1 {
		goto aP
	}
	if b7 != 2 {
		goto aT
	}
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	cQ = eA<<30 | eB
	if b6 != 0 {
		goto aU
	}
	cR = cQ
aV:
	d5 = m.Env.PyLong_FromLongLong(m, cR+1)
	a = m.M
	I = d5
	goto g
aT:
	d6 = m.G27
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+48))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, f, H)
	a = m.M
	I = d9
	goto g
aU:
	cR = 0 - cQ
	goto aV
aS:
	ec = m.Env.PyNumber_Add(m, f, H)
	a = m.M
	I = ec
	goto g
aQ:
	b9 = 0 - b8
	goto aR
W:
	R = 304
	goto e
z:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ch <= al {
		goto X
	}
	if al <= ch>>1 {
		goto X
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al + 1
	ek = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ek+al<<2))) = c
aX:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = m.G27
	en = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[40])))
	if cj != em {
		goto aY
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO&1 == 0 {
		goto aZ
	}
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ck {
		Q = J
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ck + 1
	Q = J
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		ah = z
		ai = G
		c = Q
		aj = f
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		ah = z
		ai = G
		c = Q
		aj = f
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = z
	ai = G
	c = Q
	aj = f
	goto w
Z:
	if 1073741823 < aN {
		goto aa
	}
	cg = aN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	if z != P {
		goto L
	}
	goto z
av:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a0
	}
	eg = m.G20
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, cf, eh)
	a = m.M
	if ei == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	aM = Fn8853(m, aL)
	a = m.M
	if aM == 0 {
		goto W
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aM
	aN = ej
	goto Z
aw:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	P = O
	aN = ce
	goto Z
aa:
	if z != P {
		goto L
	}
	goto z
X:
	el = m.Env.PyList_Append(m, e, c)
	a = m.M
	if el != -1 {
		goto aX
	}
	R = 305
	goto e
h:
	if K != 0 {
		Q = K
		goto Y
	}
	R = 306
	goto e
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cl != 0 {
		goto a2
	}
	co = cn
a3:
	ew = m.Env.PyLong_FromLong(m, co+1)
	a = m.M
	K = ew
	goto h
aY:
	et = m.G25
	if cj != et {
		goto a4
	}
	eF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eu = m.Env.PyFloat_FromDouble(m, base.F64_add(eF, float64(1)))
	a = m.M
	K = eu
	goto h
aZ:
	cl = aO & 2
	cm = int32(uint32(aO) >> 3)
	if cm == 1 {
		goto a1
	}
	if cm != 2 {
		goto a5
	}
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	eD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cS = eC<<30 | eD
	if cl != 0 {
		goto a6
	}
	cT = cS
a7:
	eo = m.Env.PyLong_FromLongLong(m, cT+1)
	a = m.M
	K = eo
	goto h
a5:
	ep = m.G27
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+48))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	K = es
	goto h
a6:
	cT = 0 - cS
	goto a7
a4:
	ev = m.Env.PyNumber_InPlaceAdd(m, c, J)
	a = m.M
	K = ev
	goto h
a2:
	co = 0 - cn
	goto a3
M:
	ey = m.Env.PyList_Append(m, e, f)
	a = m.M
	if ey != -1 {
		j = z
		C = G
		k = f
		goto G
	}
	goto N
	goto N
}
func Fn11075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ee, b, bE, ef, a6, eg, ae, bF, bG, eh, ei, ej, bH, p, ek, bI int32
	var el, bJ, em, en, q, af, bK, bL, eo, ep, a7, a8, bM, bN, bO, bP int32
	var ag, L, bQ, bR, eq, bS, i, bT, bU, bV, bW, bX, bY, bZ, er, a9 int32
	var es, ah, b0, b1, et, eu, ev, b2, r, ew, ex, ba, bb, b3, b4, b5 int32
	var b6, b7, ai, N, b8, bc, j, b9, ca, cb, cc, cd, ey, ez, ce, cf int32
	var cg, aC, bd, eA, ch, ci, cj, ck, cl, cm, eB, be, aD, aE, aF, cn int32
	var aG, c, aj, co, cp, o, k, s, eC, eD, cq, eE, bf, cr, bg, cs int32
	var ct, bh, bi, cu, cv, eF, eG, eH, bj, cw, cx, cy, eI, cz, aH, f int32
	var cA, cB, cC, eJ, bk, eK, ak, cD, cE, eL, eM, eN, cF, t, eO, eP int32
	var bl, bm, cG, cH, cI, cJ, cK, al, O, cL, cM, e, cN, cO, cP, cQ int32
	var aI, am, eQ, eR, eS, eT, cR, cS, cT, E, cU, cV, eU, bn, eV, an int32
	var cW, cX, eW, eX, eY, cY, u, eZ, e0, bo, bp, cZ, c0, c1, c2, c3 int32
	var ao, P, c4, c5, y, c6, c7, c8, c9, ap, bq, d, da, e1, e2, db int32
	var dc, dd, de, df, aJ, dg, e3, dh, e4, br, aK, aL, aM, di, g, aN int32
	var aq, l, v, e5, e6, dj, e7, bs, dk, bt, dl, dm, bu, bv, dn, do int32
	var e8, e9, fa, dp, dq, dr, w, aO, ds, dt, du, dv, dw, dx, fb, fc int32
	var fd, fe, h, dy, ff, dz, fg, dA, fh, fi, x, dB, dC, fj, fk, dD int32
	var fl, fm, fn, n, dE, dF, fo, fp, dG, aP, dH, fq, dI, fr, fs, ft int32
	var dJ, aQ, dK, dL, dM, dN, dO, dP, dQ, bw, bx, by, bz, bA, bB, bC int32
	var bD, aR, aS, aT, aU, aV, aW, aX, aY, dR, dS, Q, R, S, T, U int32
	var V, W, ar, as, dT, X, Y, Z, aa, ab, ac, ad, dU, dV, at, au int32
	var av, aw, ax, ay, aZ, a0, a1, a2, a3, a4, a5, dW, dX, F, G, H int32
	var I, J, K, dY, dZ, d0, d1, d2, d3, d4, z, A, B, C, D, d5 int32
	var d6, d7, az, aA, aB, d8, d9, ea, eb, ec, ed int32
	ee = m.G0
	b = ee - 16
	m.G0 = b
	bE = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[44])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[45])))
	eg = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, ef, a6, eg)
	a = m.M
	if ae == 0 {
		goto ai
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bF {
		p = ae
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bF + 1
	p = ae
z:
	ek = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[46])))
	el = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bJ == 0 {
		goto aj
	}
	em = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, p, bI)
	a = m.M
	q = em
ak:
	if q != 0 {
		goto al
	}
	af = 0
	aZ = p
	a0 = af
	a1 = 1157
	a2 = af
	a3 = af
	a4 = af
	a5 = af
am:
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dW {
		F = a0
		G = a1
		H = a2
		I = a3
		J = a4
		K = a5
		goto h
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dX
	if dX != 0 {
		F = a0
		G = a1
		H = a2
		I = a3
		J = a4
		K = a5
		goto h
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	F = a0
	G = a1
	H = a2
	I = a3
	J = a4
	K = a5
h:
	if J == 0 {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dY {
		goto i
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dZ
	if dZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	if K == 0 {
		z = b
		A = F
		B = G
		C = H
		D = I
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		z = b
		A = F
		B = G
		C = H
		D = I
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		z = b
		A = F
		B = G
		C = H
		D = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = b
	A = F
	B = G
	C = H
	D = I
a:
	d5 = m.G1
	Fn10735(m, d5+20568, B, d5+3421)
	a = m.M
	d6 = z
	d7 = 0
	az = A
	aA = C
	aB = D
an:
	if aA == 0 {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		goto j
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d9
	if d9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	if az == 0 {
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ea {
		goto k
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eb
	if eb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	if aB == 0 {
		goto l
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ec {
		goto l
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ed
	if ed != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	m.G0 = d6 + 16
	return d7
A:
	d4 = 0
	z = b
	A = d4
	B = d2
	C = d3
	D = d4
	goto a
B:
	d2 = 1157
	d3 = 0
	goto A
ai:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto ao
	}
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bG, ei)
	a = m.M
	if ej == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	bH = Fn10742(m, a6)
	a = m.M
	if bH == 0 {
		goto B
	}
	p = bH
	goto z
aj:
	en = m.Env.PyObject_GetAttr(m, p, bI)
	a = m.M
	q = en
	goto ak
C:
	z = b
	A = bX
	B = 1158
	C = i
	D = 0
	goto a
al:
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	eo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ep = m.G32
	if eo == ep {
		goto ap
	}
	ag = q
	L = 0
	bQ = b + 12
	bR = -2147483647
aq:
	eq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	bS = 0
	i = Fn10727(m, ag, bQ, bR, bS)
	a = m.M
	if L == bS {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	bX = 0
	if i != 0 {
		goto ar
	}
	bY = 0
	z = b
	A = bX
	B = 1157
	C = bY
	D = bY
	goto a
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bM + 1
as:
	bN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bN + 1
at:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto F
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	ag = a7
	L = a8
	bQ = b + 8
	bR = 2
	goto aq
ar:
	bZ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[44])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	es = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, er, a9, es)
	a = m.M
	if ah == 0 {
		goto au
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		r = ah
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b0 + 1
	r = ah
G:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ex = m.G32
	if ew == ex {
		goto av
	}
	b7 = b + 12
	ai = r
	N = 0
	b8 = -2147483648
aw:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	j = Fn10727(m, ai, b7, b8, bc)
	a = m.M
	if N == bc {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cb {
		goto H
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cc
	if cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	if j != 0 {
		goto ax
	}
	d2 = 1158
	d3 = i
	goto A
au:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto ay
	}
	et = m.G20
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, b1, eu)
	a = m.M
	if ev == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	b2 = Fn10742(m, a9)
	a = m.M
	if b2 == 0 {
		goto C
	}
	r = b2
	goto G
av:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b3 + 1
az:
	b4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b4 + 1
aA:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	b7 = b + 8
	ai = ba
	N = bb
	b8 = 1
	goto aw
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ey = m.G11
	if cd == ey {
		goto aB
	}
	ez = m.G13
	if cd != ez {
		goto aC
	}
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if ce <= 1073741823 {
		goto aD
	}
	aG = 0
	c = j
	aj = 0
o:
	co = b + 12
	cp = 0
	o = cp
	k = cp
	s = aG
p:
	if aj != 0 {
		goto aE
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = m.G11
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eC != eD {
		goto aF
	}
	if cq <= s {
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(eE+s<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cr < 1073741824 {
		ct = cr
		bh = bf
		goto J
	}
	bi = bf
K:
	aH = s + 1
	f = bi
aG:
	if o == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	cC = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[44])))
	bk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[48])))
	eK = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, bk, eK)
	a = m.M
	if ak == 0 {
		goto aH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		t = ak
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cD + 1
	t = ak
L:
	eO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eP = m.G32
	if eO == eP {
		goto aI
	}
	cK = -2147483647
	al = t
	O = 0
	cL = co
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	cM = 0
	e = Fn10727(m, al, cL, cK, cM)
	a = m.M
	if O == cM {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto M
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	aI = 0
	am = 1159
	if e == aI {
		ar = am
		as = aI
		goto f
	}
	eQ = m.G26
	if e == eQ {
		goto N
	}
	eR = m.G14
	if e == eR {
		goto N
	}
	eS = m.G5
	if e != eS {
		goto aK
	}
N:
	eT = m.G26
	cT = base.B2i32(e == eT)
aL:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if cT != 0 {
		goto aM
	}
	if 1073741823 < E {
		goto O
	}
	cU = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	cV = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[44])))
	bn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[49])))
	eV = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, eU, bn, eV)
	a = m.M
	if an == 0 {
		goto aN
	}
	cW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cW {
		u = an
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cW + 1
	u = an
P:
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e0 = m.G32
	if eZ == e0 {
		goto aO
	}
	c3 = -2147483647
	ao = u
	P = 0
	c4 = co
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	c5 = 0
	y = Fn10727(m, ao, c4, c3, c5)
	a = m.M
	if P == c5 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto Q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	if y != 0 {
		goto aQ
	}
	ar = am
	as = 0
f:
	dT = 0
	X = dT
	Y = f
	Z = ar
	aa = k
	ab = dT
	ac = as
	ad = c
t:
	dU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dU {
		at = X
		au = Y
		av = Z
		aw = aa
		ax = ab
		ay = ac
		goto u
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dV
	if dV != 0 {
		at = X
		au = Y
		av = Z
		aw = aa
		ax = ab
		ay = ac
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	at = X
	au = Y
	av = Z
	aw = aa
	ax = ab
	ay = ac
u:
	if at == 0 {
		F = au
		G = av
		H = i
		I = aw
		J = ax
		K = ay
		goto h
	}
	aZ = at
	a0 = au
	a1 = av
	a2 = i
	a3 = aw
	a4 = ax
	a5 = ay
	goto am
R:
	ar = 1159
	as = 0
	goto f
c:
	if W == 0 {
		at = Q
		au = R
		av = S
		aw = T
		ax = U
		ay = V
		goto u
	}
	X = Q
	Y = R
	Z = S
	aa = T
	ab = U
	ac = V
	ad = W
	goto t
S:
	dR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dR {
		Q = aS
		R = aT
		S = aU
		T = aV
		U = aW
		V = aX
		W = aY
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dS
	if dS != 0 {
		Q = aS
		R = aT
		S = aU
		T = aV
		U = aW
		V = aX
		W = aY
		goto c
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	Q = aS
	R = aT
	S = aU
	T = aV
	U = aW
	V = aX
	W = aY
	goto c
T:
	if 1073741823 < be {
		aG = aD
		c = aE
		aj = aF
		goto o
	}
	cn = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		aG = aD
		c = aE
		aj = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = aD
	c = aE
	aj = aF
	goto o
aC:
	aC = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aC != 0 {
		goto aR
	}
	bd = 0
	cj = bd
	ck = bd
	cl = bd
aS:
	cm = 0
	aR = j
	aS = cj
	aT = cm
	aU = 1158
	aV = cm
	aW = ck
	aX = 0
	aY = cl
	goto S
aD:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	cg = 0
	be = cf
	aD = cg
	aE = j
	aF = cg
	goto T
aT:
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	be = eB
	aD = -1
	aE = aC
	aF = ch
	goto T
aR:
	eA = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	if ch != 0 {
		goto aT
	}
	ci = 0
	cj = ci
	ck = ci
	cl = aC
	goto aS
v:
	aR = by
	aS = bz
	aT = f
	aU = bA
	aV = bB
	aW = bC
	aX = bD
	aY = c
	goto S
aU:
	by = h
	bz = bw
	bA = 1160
	bB = w
	bC = g
	bD = bx
	goto v
e:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	eI = m.G9
	cz = Fn10727(m, eI, b+12, -2147483647, cy)
	a = m.M
	if cz != 0 {
		d6 = b
		d7 = cz
		az = o
		aA = i
		aB = k
		goto an
	}
	z = b
	A = o
	B = 1161
	C = i
	D = k
	goto a
aE:
	cu = m.T0[aj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cu != 0 {
		aH = s
		f = cu
		goto aG
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto e
	}
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = Fn10758(m, cv, eG)
	a = m.M
	if eH != 0 {
		goto aV
	}
	bj = 0
	X = bj
	Y = o
	Z = 1158
	aa = k
	ab = bj
	ac = bj
	ad = c
	goto t
J:
	*(*int32)(unsafe.Add(a, uint32(bh))) = ct + 1
	bi = bh
	goto K
aF:
	if cq <= s {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cs {
		bi = bg
		goto K
	}
	ct = cs
	bh = bg
	goto J
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aH:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto aW
	}
	eL = m.G20
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cE, eM)
	a = m.M
	if eN == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cF = Fn10742(m, bk)
	a = m.M
	if cF == 0 {
		goto R
	}
	t = cF
	goto L
aI:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cG + 1
aX:
	cH = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cH + 1
aY:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cI {
		goto V
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	cK = 2
	al = bl
	O = bm
	cL = b + 8
	goto aJ
aK:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cR <= cS {
		cT = cS
		goto aL
	}
	X = cR
	Y = f
	Z = am
	aa = k
	ab = e
	ac = 0
	ad = c
	goto t
b:
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e1 = m.G11
	if da == e1 {
		goto aZ
	}
	e2 = m.G13
	if da != e2 {
		goto a0
	}
aZ:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if db <= 1073741823 {
		goto a1
	}
	g = d
	aN = 0
	aq = 0
w:
	l = k
	v = aN
x:
	if aq != 0 {
		goto a2
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e6 = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e5 != e6 {
		goto a3
	}
	if dj <= v {
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(e7+v<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dk < 1073741824 {
		dm = dk
		bu = bs
		goto W
	}
	bv = bs
X:
	w = bv
	aO = v + 1
a4:
	if l == 0 {
		goto y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ds {
		goto y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	if dt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+52))
	dw = *(*int32)(unsafe.Add(a, uint32(du)+56))
	if dw == 0 {
		goto Y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx == 0 {
		goto Y
	}
	fb = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, i, w)
	a = m.M
	h = fb
Z:
	if h != 0 {
		goto a5
	}
	dy = 0
	Q = dy
	R = f
	S = 1160
	T = w
	U = g
	V = dy
	W = c
	goto c
aa:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = bq
	goto b
aM:
	if 1073741823 < E {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	if E == 1073741823 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E == 0 {
		bq = e
		goto aa
	}
	d = e
	goto b
aN:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto a6
	}
	eW = m.G20
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cX, eX)
	a = m.M
	if eY == 0 {
		ar = am
		as = aI
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cY = Fn10742(m, bn)
	a = m.M
	if cY == 0 {
		ar = am
		as = aI
		goto f
	}
	u = cY
	goto P
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cZ + 1
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c0 + 1
a8:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto ab
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	c3 = 2
	ao = bo
	P = bp
	c4 = b + 8
	goto aP
aQ:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	if ap == 1073741823 {
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		d = y
		goto b
	}
	bq = y
	goto aa
ac:
	if 1073741823 < br {
		g = aK
		aN = aL
		aq = aM
		goto w
	}
	di = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		g = aK
		aN = aL
		aq = aM
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = aK
	aN = aL
	aq = aM
	goto w
a0:
	de = 0
	df = 1159
	aJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aJ != 0 {
		goto a9
	}
	dg = 0
	by = d
	bz = dg
	bA = df
	bB = k
	bC = dg
	bD = de
	goto v
a1:
	dc = db + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	dd = 0
	br = dc
	aK = d
	aL = dd
	aM = dd
	goto ac
a9:
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(e3)+112))
	if dh == 0 {
		by = d
		bz = 0
		bA = df
		bB = k
		bC = aJ
		bD = de
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	br = e4
	aK = aJ
	aL = -1
	aM = dh
	goto ac
g:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dq {
		o = f
		k = l
		s = aH
		goto p
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dr
	if dr != 0 {
		o = f
		k = l
		s = aH
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
	k = l
	s = aH
	goto p
a2:
	dn = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dn != 0 {
		w = dn
		aO = v
		goto a4
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto g
	}
	e8 = m.G15
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = Fn10758(m, do, e9)
	a = m.M
	if fa != 0 {
		goto ba
	}
	dp = 0
	Q = dp
	R = f
	S = 1159
	T = l
	U = g
	V = dp
	W = c
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(bu))) = dm + 1
	bv = bu
	goto X
a3:
	if dj <= v {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g+16+v<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dl {
		bv = bt
		goto X
	}
	dm = dl
	bu = bt
	goto W
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
Y:
	if dv == 0 {
		goto bb
	}
	fc = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if fc != 0 {
		fd = Fn11048(m, i, w)
		a = m.M
		h = fd
		goto Z
	}
bb:
	fe = Fn11049(m, i, w)
	a = m.M
	h = fe
	goto Z
a5:
	ff = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[50])))
	fg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if dA == 0 {
		goto bc
	}
	fh = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, f, dz)
	a = m.M
	x = fh
bd:
	dB = 0
	if x != 0 {
		goto be
	}
	bw = 0
	bx = dB
ad:
	goto aU
bc:
	fi = m.Env.PyObject_GetAttr(m, f, dz)
	a = m.M
	x = fi
	goto bd
be:
	dC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fj = m.G9
	fk = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[51])))
	if dC == fj {
		goto bf
	}
	fl = m.G10
	if dC != fl {
		goto bg
	}
bf:
	fm = Fn11005(m, x, dD)
	a = m.M
	n = fm
bh:
	if n == 0 {
		bw = x
		bx = dB
		goto ad
	}
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	fo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fp = m.G11
	if fo != fp {
		goto bi
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dG <= aP {
		goto af
	}
	if aP <= dG>>1 {
		goto af
	}
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dH + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aP + 1
	fq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(fq+aP<<2))) = n
d:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto ag
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dP {
		l = w
		v = aO
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dQ
	if dQ != 0 {
		l = w
		v = aO
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	l = w
	v = aO
	goto x
bg:
	fn = m.Env.PyObject_GetItem(m, x, dD)
	a = m.M
	n = fn
	goto bh
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dL {
		goto d
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dM
	if dM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto d
ah:
	bw = dK
	bx = n
	goto ad
bi:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	dJ = 0
	aQ = m.Env.PyObject_VectorcallMethod(m, ft, b+8, int32(-2147483646), dJ)
	a = m.M
	if aQ != 0 {
		goto bk
	}
	dK = dJ
	goto ah
af:
	dI = 0
	fr = m.Env.PyList_Append(m, h, n)
	a = m.M
	if fr < dI {
		dK = dI
		goto ah
	}
	goto d
	goto d
}
