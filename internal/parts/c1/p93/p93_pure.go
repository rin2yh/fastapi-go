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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 49227
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 107829
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, ae+107209, b)
	a = m.M
b:
	c8 = m.G1
	Fn3396(m, c8+49204, 145, c8+2957)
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
	Fn3396(m, c1+49204, g, c1+2957)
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
	dc = Fn3498(m, l3, l1+l2<<2, b+64, b+60, l2, aq, db+49227)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 49227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 107829
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, ac+107209, b+32)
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
	base.MemoryCopy(m, b+64, bp+765728, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107209, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107209, b+32)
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
	base.MemoryCopy(m, b+64, bp+765728, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107209, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107209, b+32)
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
	base.MemoryCopy(m, b+64, bp+765728, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107209, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107209, b+32)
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
	base.MemoryCopy(m, b+64, bp+765728, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 63590
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107209, b)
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
	Fn3811(m, bm+63561, 3031, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 63590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107209, b+32)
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
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+63590, v)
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
	Fn3811(m, bd+63561, 3402, bd+1634)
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
	base.MemoryCopy(m, b+64, bp+765728, int32(108))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 20840
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, o+107209, b)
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
	Fn3811(m, bm+20811, 3430, bm+1634)
	a = m.M
	bn = 0
p:
	m.G0 = b + 288
	return bn
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 20840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, q+107209, b+32)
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
	br = Fn3972(m, l3, l1+l2<<2, b+64, v, b+176, l2, s, bq+20840, v)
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
	Fn3811(m, bd+20811, 3801, bd+1634)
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
func Fn6797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, S, aN, t, T, D, U, E, V, F, aO, aP, G, W, H int32
	var X, u, aQ, aR, aS, I, aT, aU, Y, J, K, Z, aV, aa, ab, L int32
	var j, k, aW, aX, aY, aZ, ac, f, ad, g, ae, a0, N, a1, n, af int32
	var ag, a2, a3, a4, ah, i, o, a5, a6, c, ai, aj, ak, al, am, an int32
	var p, ao, ap, v, q, aq, ar, a7, a8, a9, ba, as, at, bb, bc, bd int32
	var be, bf, bg, bh, au, av, bi, aw, l, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, O, ax, ay, d, e, az, P, w, bx int32
	var aA, aB, x, Q, R, aC, h, y, aD, aE, z, aF, aG, r, A, by int32
	var bz, bA, B, aH, aI, C, aJ, aK, aL, s int32
	var bB int64
	_, _, _ = aS, bw, bA
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto j
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 17873
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 29282
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+107209, b+16)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aL = m.G1
	Fn6255(m, aL+17857, 983, aL+2714)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 17873
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29282
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, A+107209, b+48)
	a = m.M
	goto c
y:
	r = j + 2
	goto b
z:
	r = j + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[18])))
	N = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a0, N, a1)
	a = m.M
	if n == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		i = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	i = n
l:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		p = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a6, b+80, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if c != 0 {
		goto C
	}
	d = 0
	e = 986
a:
	az = m.G1
	Fn6255(m, az+17857, e, az+2714)
	a = m.M
	P = 0
	w = d
D:
	if w == 0 {
		h = P
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	x = P
	Q = w
	R = bx
E:
	if 1073741823 < R {
		h = x
		goto g
	}
	aC = R + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	if aC != 0 {
		h = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = x
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = h
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		s = h
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = h
	goto e
q:
	Y = (2 - l2) & 3
	if Y == 0 {
		L = l2
		goto F
	}
	J = l2
	K = b + 72 + l2<<2
	Z = Y
G:
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if aV == 0 {
		r = J
		goto b
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		J = aa
		K = K + 4
		Z = ab
		goto G
	}
	L = aa
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = L
	k = b + 72 + L<<2
H:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW == 0 {
		r = j
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aX != 0 {
		goto I
	}
	r = j + 1
	goto b
v:
	I = 0
	aT = m.G1
	aU = Fn6687(m, l3, T, b+80, I, b+72, l2, t, aT+17873, I)
	a = m.M
	if aU < I {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	aO = m.G1
	aP = Fn6687(m, l3, T, b+80, F, b+72, l2, t, aO+17873, F)
	a = m.M
	if aP < F {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto k
I:
	aY = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aZ == 0 {
		goto z
	}
	ac = j + 4
	if ac != 2 {
		j = ac
		k = k + 16
		goto H
	}
	goto f
N:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA <= 1073741823 {
		goto O
	}
	h = c
	goto g
C:
	a7 = m.G26
	if g == a7 {
		goto r
	}
	a8 = m.G14
	if g == a8 {
		goto r
	}
	a9 = m.G5
	if g != a9 {
		goto P
	}
r:
	ba = m.G26
	at = base.B2i32(g == ba)
Q:
	if at == 0 {
		goto N
	}
	bb = m.G5
	if c != bb {
		goto R
	}
	bc = m.G1
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+67885)
	a = m.M
	bf = m.G5
	d = bf
	e = 987
	goto a
m:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	v = 986
	q = 0
	if p == q {
		d = q
		e = v
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		d = q
		e = v
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		d = q
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = q
	e = v
	goto a
B:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto S
	}
	a2 = m.G20
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ag, a3)
	a = m.M
	if a4 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ah = Fn6258(m, N)
	a = m.M
	if ah != 0 {
		i = ah
		goto l
	}
T:
	p = 0
	goto m
P:
	as = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= as {
		at = as
		goto Q
	}
	d = c
	e = 987
	goto a
R:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G9
	if bg != bh {
		goto U
	}
	au = m.Env.PyDict_Copy(m, c)
	a = m.M
	if au != 0 {
		l = au
		goto t
	}
	d = c
	e = 987
	goto a
t:
	bj = m.G5
	if g != bj {
		goto V
	}
	bk = m.G1
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+67885)
	a = m.M
u:
	O = 987
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		d = c
		e = O
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		d = c
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = c
	e = O
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	bi = m.G9
	aw = Fn6235(m, bi, b+84, -2147483647, av)
	a = m.M
	if aw != 0 {
		l = aw
		goto t
	}
	d = c
	e = 987
	goto a
V:
	bn = m.Env.PyDict_Update(m, l, g)
	a = m.M
	if -1 < bn {
		P = l
		w = c
		goto D
	}
	bo = m.G4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_ExceptionMatches(m, bp)
	a = m.M
	if bq == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, bt+59481, b)
	a = m.M
	goto u
O:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	x = c
	Q = c
	R = aB
	goto E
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
	ei = Fn6687(m, l3, l1+l2<<2, b+36, c, b+24, bJ, a4, eh+39984, 1)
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[21])))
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
	Fn6255(m, bQ+39859, 2144, bQ+2714)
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
	Fn6255(m, ef+39859, 2143, ef+2714)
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
	cC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 39984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 29282
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, at+107209, b)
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
	Fn6255(m, d5+39859, w, d5+2714)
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
	ez = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[18])))
	bf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[23])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[24])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[18])))
	bo = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[23])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[24])))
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
func Fn6888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, ac, cv, E, aH, ad, aI, ae, cw, cx, af, cy, cz, cA, cB int32
	var F, cC, cD, cE, ag, cF, cG, cH, G, cI, cJ, cK, g, d, n, cL int32
	var aJ, h, cM, aK, cN, cO, aL, ah, cP, cQ, cR, aM, cS, aN, aO, aP int32
	var cT, ai, cU, w, aQ, aR, cV, cW, cX, aS, o, cY, aT, cZ, aU, c0 int32
	var c1, i, aV, aW, aX, c2, c3, k, aY, aj, aZ, a0, a1, c4, c5, c6 int32
	var c7, a2, a3, a4, a5, ak, c8, a6, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, H, q, dk, dl, dm, a7, a8, a9, I, al, dn, do, dp int32
	var ba, bb, dq, dr, e, bc, bd, am, be, ds, dt, du, r, bf, dv, dw int32
	var J, bg, bh, bi, bj, bk, bl, bm, bn, dx, bo, bp, an, bq, ao, br int32
	var K, dy, x, dz, dA, ap, dB, dC, dD, dE, bs, p, dF, dG, dH, dI int32
	var dJ, aq, bt, bu, bv, dK, dL, dM, bw, bx, by, y, bz, bA, dN, dO int32
	var L, bB, bC, bD, bE, dP, bF, dQ, dR, t, u, bG, bH, j, ar, dS int32
	var dT, v, as, f, bI, bJ, at, dU, bK, bL, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, N, d6, au, O, bM, l, av, d7, d8, d9, bN int32
	var ea, eb, bO, bP, bQ, bR, bS, z, bT, bU, bV, bW, bX, ec, ed, A int32
	var bY, bZ, P, aw, b0, b1, ax, ay, az, aA, aB, b2, b3, Q, R, S int32
	var b4, b5, B, C, aC, aD, b6, aE, b7, aF, b8, c, b9, ca, T, U int32
	var cb, cc, s, V, cd, ce, W, cf, cg, X, ch, ci, aG, cj, ee, ef int32
	var eg, eh, ei, Y, ck, cl, Z, cm, cn, aa, co, cp, ab, cq, cr, cs int32
	var D int32
	var ct, ej, ek int64
	_, _, _, _ = cB, cE, cK, ei
	cu = m.G0
	b = cu - 176
	m.G0 = b
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	ac = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cv
	ej = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ek
	if l3 == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto t
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 107829
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, F+107209, b+16)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cr
	if cr != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	cs = m.G1
	Fn6255(m, cs+84443, 2273, cs+2714)
	a = m.M
	D = 0
e:
	m.G0 = b + 176
	return D
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ck {
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl
	if cl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if g != 0 {
		goto Z
	}
	aG = b + 144 | 4
v:
	cj = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ef
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, cj+97321, b+48)
	a = m.M
	goto b
W:
	ag = 0
	cF = m.G1
	cG = Fn6687(m, l3, aH, b+144, ag, b+96, l2, E, cF+87686, ag)
	a = m.M
	if cG < ag {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cH != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G + 107829
	cI = m.G16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, G+107209, b+64)
	a = m.M
	goto b
t:
	if l2 != 1 {
		goto Y
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 87686
	cy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, af+97321, b)
	a = m.M
	goto b
X:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = 0
	cw = m.G1
	cx = Fn6687(m, l3, aH, b+144, ae, b+96, l2, E, cw+87686, ae)
	a = m.M
	if cx < ae {
		goto b
	}
	goto u
Z:
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d == 0 {
		aG = b + 144 | 8
		goto v
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		aG = b + 144 | 12
		goto v
	}
	cL = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[29])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if aK == 0 {
		goto ab
	}
	cN = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, h, aJ, d)
	a = m.M
	aL = cN
ac:
	ah = 0
	if ah <= aL {
		goto ad
	}
	c = 2280
a:
	b9 = m.G1
	Fn6255(m, b9+84443, c, b9+2714)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ca == 0 {
		s = ah
		goto k
	}
	T = ah
	U = ca
ae:
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		s = T
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		s = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	s = T
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X == 0 {
		D = s
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		D = s
		goto e
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		D = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	D = s
	goto e
ab:
	cO = m.Env.PyObject_SetAttr(m, h, aJ, d)
	a = m.M
	aL = cO
	goto ac
ad:
	cP = m.G5
	cQ = m.G14
	cR = m.G26
	aM = base.B2i32(n == cR) | (base.B2i32(n == cQ) | base.B2i32(n == cP))
	if aM != 1 {
		goto af
	}
	cS = m.G26
	aO = base.B2i32(n == cS)
ag:
	if aO == 0 {
		goto w
	}
	aP = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[18])))
	ai = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[30])))
	cU = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ai, cU)
	a = m.M
	if w == 0 {
		goto ah
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		o = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
	o = w
x:
	cY = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[31])))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if aU == 0 {
		goto ai
	}
	c0 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, o, aT)
	a = m.M
	i = c0
aj:
	if i != 0 {
		goto ak
	}
	Q = 2281
	R = 0
	S = o
al:
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		B = Q
		C = R
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		B = Q
		C = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = Q
	C = R
n:
	if C == 0 {
		c = B
		goto a
	}
	aC = B
	aD = C
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b6 {
		c = aC
		goto a
	}
	aE = aC
	b7 = b6
	aF = aD
an:
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = b8
	if b8 != 0 {
		c = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	c = aE
	goto a
af:
	aN = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto ag
	}
	c = 2281
	goto a
o:
	ar = 2284
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[32])))
	v = Fn6228(m, dT)
	a = m.M
	if v != 0 {
		goto ao
	}
	ax = ar
	ay = 0
y:
	az = ax
	aA = 0
	aB = ay
ap:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if aB == 0 {
		B = az
		C = aA
		goto n
	}
	Q = az
	R = aA
	S = aB
	goto al
f:
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		c = t
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = t
	goto a
w:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto aq
	}
	dk = m.G1
	dl = m.G6
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	m.Env.PyErr_SetString(m, dm, dk+53309)
	a = m.M
	c = 2286
	goto a
ah:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto A
	}
	cV = m.G20
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aR, cW)
	a = m.M
	if cX != 0 {
		goto ar
	}
	c = 2281
	goto a
A:
	aS = Fn6258(m, ai)
	a = m.M
	if aS != 0 {
		o = aS
		goto x
	}
	c = 2281
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ai:
	c1 = m.Env.PyObject_GetAttr(m, o, aT)
	a = m.M
	i = c1
	goto aj
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	k = m.Env.PyObject_VectorcallMethod(m, c3, b+112, int32(-2147483646), int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto p
	}
	aj = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		a0 = aj
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ
at:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if k == 0 {
		c = 2281
		goto a
	}
	c4 = m.G26
	if k == c4 {
		goto C
	}
	c5 = m.G14
	if k == c5 {
		goto C
	}
	c6 = m.G5
	if k != c6 {
		goto au
	}
C:
	c7 = m.G26
	a3 = base.B2i32(k == c7)
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if a3 != 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = m.G33
	if ak != c8 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		j = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
	j = g
	goto o
au:
	a2 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a2 {
		a3 = a2
		goto av
	}
	t = 2281
	u = k
	goto f
aw:
	c9 = m.G27
	if ak != c9 {
		goto ax
	}
	da = m.G27
	db = *(*int32)(unsafe.Add(a, uint32(da)+44))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	H = dc
E:
	if H != 0 {
		j = H
		goto o
	}
	c = 2283
	goto a
ax:
	dd = m.G25
	if ak == dd {
		de = m.G25
		df = *(*int32)(unsafe.Add(a, uint32(de)+44))
		dg = m.T0[df].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		H = dg
		goto E
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[34])))
	dj = m.Env.PyObject_Format(m, g, di)
	a = m.M
	H = dj
	goto E
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	a8 = b + 116
	a9 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[35])))
	al = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[36])))
	if al != dn {
		goto az
	}
	ba = 24
aA:
	bb = *(*int32)(unsafe.Add(a, uint32(I+ba)))
	if bb == 0 {
		goto F
	}
	dq = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, a8, -2147483646, 0)
	a = m.M
	e = dq
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	am = 2286
	if e == 0 {
		c = am
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = be + 1
aC:
	ds = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	dt = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	du = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[37])))
	if r == 0 {
		goto aD
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
aE:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[38])))
	J = m.Env.PyObject_VectorcallMethod(m, dw, b+112, int32(-2147483647), r)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if J == 0 {
		c = am
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if aM == 0 {
		goto aF
	}
	dx = m.G26
	bq = base.B2i32(n == dx)
aG:
	if bq == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		K = ao
		goto aH
	}
	br = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	K = br
aH:
	dy = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[39])))
	dz = m.G5
	if x != dz {
		goto aI
	}
	dA = m.G5
	if d != dA {
		goto g
	}
	y = K
q:
	if 1073741823 < y {
		goto r
	}
	bz = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bA + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	L = m.Env.PyObject_VectorcallMethod(m, dO, b+112, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if L != 0 {
		goto aK
	}
	c = 2293
	goto a
F:
	dr = m.Env.PyObject_VectorcallDict(m, I, a8, int32(-2147483646), int32(0))
	a = m.M
	e = dr
	goto aB
az:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(al)+85)))
	if do&8 == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)+28))
	ba = dp
	goto aA
aD:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		c = am
		goto a
	}
	an = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		aE = 2286
		b7 = an
		aF = e
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aC = 2286
	aD = e
	goto am
aF:
	bo = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bo {
		bq = bo
		goto aG
	}
	c = 2292
	goto a
c:
	dP = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bF {
		goto aL
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF + 1
aL:
	dR = m.G5
	T = dR
	U = h
	goto ae
M:
	if bv == 0 {
		goto aM
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	y = dK
	goto q
g:
	bs = 2292
	p = m.Env.PyObject_RichCompare(m, d, x, int32(2))
	a = m.M
	if p != 0 {
		goto aN
	}
	t = bs
	u = d
	goto f
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dB = m.G25
	if ap == dB {
		goto g
	}
	dC = m.G27
	if ap != dC {
		goto aO
	}
	if d == x {
		y = K
		goto q
	}
	goto g
aO:
	dD = m.G33
	if ap != dD {
		goto g
	}
	if d == x {
		y = K
		goto q
	}
	dE = m.Env.PyUnicode_Equal(m, d, x)
	a = m.M
	bv = base.B2i32(dE != 0)
	goto M
aN:
	dF = m.G26
	if p == dF {
		goto N
	}
	dG = m.G14
	if p == dG {
		goto N
	}
	dH = m.G5
	if p != dH {
		goto aP
	}
N:
	dI = m.G26
	aq = base.B2i32(p == dI)
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto O
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if 0 <= aq {
		bv = aq
		goto M
	}
	t = bs
	u = d
	goto f
aP:
	dJ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aq = dJ
	goto aQ
aM:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[41])))
	bw = Fn6751(m, d, dM)
	a = m.M
	if !(0 <= bw) {
		t = 2292
		u = d
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if bw == 0 {
		goto c
	}
	goto r
aK:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	f = Fn6235(m, v, b+116, -2147483647, as)
	a = m.M
	if f == as {
		ax = ar
		ay = v
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G33
	if at != dU {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if bK <= 1073741823 {
		goto aS
	}
	l = f
s:
	av = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	bN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	ea = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bP = 25
	bQ = 31
	bR = 2
	bS = 7
	z = Fn6750(m, b+144, 5, ea+eb+64, bO<<(uint(bP)%32)>>(uint(bQ)%32)+int32(uint32(bO)>>(uint(bR)%32))&bS|(bN<<(uint(bP)%32)>>(uint(bQ)%32)+int32(uint32(bN)>>(uint(bR)%32))&bS))
	a = m.M
	if z != 0 {
		goto aT
	}
	ax = 2283
	ay = l
	goto y
R:
	if 1073741823 < au {
		l = O
		goto s
	}
	bM = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		l = O
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = O
	goto s
aR:
	dV = m.G27
	if at != dV {
		goto aU
	}
	dW = m.G27
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+44))
	dY = m.T0[dX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	N = dY
S:
	if N != 0 {
		goto aV
	}
	az = ar
	aA = f
	aB = 0
	goto ap
aS:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	au = bL
	O = f
	goto R
aU:
	dZ = m.G25
	if at == dZ {
		d0 = m.G25
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)+44))
		d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		N = d2
		goto S
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[34])))
	d5 = m.Env.PyObject_Format(m, f, d4)
	a = m.M
	N = d5
	goto S
aV:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	au = d6
	O = N
	goto R
aT:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	ec = m.G6
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	A = Fn6235(m, ed, b+116, -2147483647, bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto V
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	P = 2282
	if A == 0 {
		c = P
		goto a
	}
	aw = 0
	Fn6291(m, A, aw, aw, aw)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		c = P
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	c = P
	goto a
}
func Fn7131(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, i, cL, aP, cM, cN, cO, aQ, aR, P, Q, aS, aT, aU, aV, aW int32
	var aX, ag, cP, cQ, cR, cS, ah, aY, ai, aZ, cT, a0, aj, cU, ak, cV int32
	var a1, al, a2, a3, am, a4, a5, an, R, ao, ap, a6, cW, a7, a8, S int32
	var cX, T, cY, a9, d, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, aq, dZ, d0, d1, d2, ar, d3, d4, ba, d5, d6, as int32
	var d7, U, bb, o, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, d8, at int32
	var I, B, d9, bm, au, bn, bo, C, bp, bq, br, bs, V, t, bt, ea int32
	var eb, D, bu, ec, ed, ee, bv, bw, bx, by, bz, ef, eg, g, E, j int32
	var bA, eh, ei, ej, bB, ek, el, em, en, eo, ep, bC, eq, er, bD, bE int32
	var bF, bG, es, et, u, eu, bH, ev, ew, ex, bI, bJ, bK, bL, F, bM int32
	var bN, ey, ez, eA, bO, bP, v, av, aw, l, p, n, bQ, bR, W, bS int32
	var bT, bU, c, b, eB, eC, eD, eE, eF, J, K, eG, X, bV, eH, Y int32
	var ax, L, ay, az, aA, eI, eJ, eK, eL, eM, bW, bX, aB, bY, eN, Z int32
	var bZ, q, aC, w, b0, k, b1, b2, aD, b3, b4, b5, b6, b7, b8, eO int32
	var eP, b9, ca, cb, G, f, H, aa, cc, cd, ce, cf, cg, ch, eQ, x int32
	var ab, ci, cj, eR, r, ck, eS, ac, aE, N, aF, aG, aH, eT, cl, cm int32
	var O, aI, eU, aJ, cn, co, cp, y, eV, eW, cq, aK, aL, eX, s, ad int32
	var aM, ae, cr, cs, aN, z, ct, cu, cv, cw, cx, eY, eZ, cy, e0, cz int32
	var cA, h, e1, e2, cB, A, e3, cC, cD, cE, cF, cG, e4, af, e5, cH int32
	var cI, e6, e7, cJ, aO int32
	var e8, e9, fa, fb, fc int64
	_, _, _, _ = cT, eu, eP, e3
	cK = m.G0
	i = cK - 240
	m.G0 = i
	cL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[45])))
	if aP == 0 {
		goto G
	}
	if aP != l0 {
		goto H
	}
	aO = 0
r:
	m.G0 = i + 240
	return aO
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ + 1
I:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[45]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[46]))) = P
	Q = 0
	if P == Q {
		v = Q
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 1
J:
	aT = m.G1
	aU = m.Env.PyImport_AddModuleRef(m, aT+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47]))) = aU
	if aU == 0 {
		v = Q
		goto e
	}
	aV = m.G1
	aW = m.Env.PyImport_AddModuleRef(m, aV+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[48]))) = aW
	if aW == 0 {
		v = Q
		goto e
	}
	aX = 0
	ag = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[47])))
	cR = m.Env.PyObject_SetAttrString(m, cP, ag+88977, cQ)
	a = m.M
	if cR < aX {
		v = aX
		goto e
	}
	cS = m.G7
	ah = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ah&-65536 == 51314688 {
		goto K
	}
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(i+aY))) = int32(uint32(ah) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+20))) = int32(uint32(ah)>>(uint(aY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i))) = 64424509443
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai + 66434
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai + 58431
	aZ = i + 32
	cT = m.Env.PyOS_snprintf(m, aZ, int32(200), ai+79963, i)
	a = m.M
	a0 = 1
	aj = 0
	cU = m.Env.PyErr_WarnEx(m, aj, aZ, a0)
	a = m.M
	if cU < aj {
		c = aj
		b = a0
		goto a
	}
K:
	ak = 0
	cV = m.G1
	a1 = m.Env.PyTuple_New(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[49]))) = a1
	if a1 == ak {
		v = ak
		goto e
	}
	al = 0
	a2 = m.G1
	a3 = m.Env.PyBytes_FromStringAndSize(m, a2+107829, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[50]))) = a3
	if a3 == al {
		v = al
		goto e
	}
	am = 0
	a4 = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, a4+107829, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[51]))) = a5
	if a5 == am {
		c = am
		b = 1
		goto a
	}
	an = 0
	R = an
	ao = an
	ap = an
L:
	a6 = m.G1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a6+421856+R))))
	a7 = cW & 31
	a8 = 0
	S = m.Env.PyUnicode_DecodeUTF8(m, a6+421936+ao, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = S
	if S == a8 {
		T = S
		goto s
	}
	if uint32(ap) < 2 {
		T = S
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, i+32)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(i)+32))
	T = cX
s:
	if T == 0 {
		goto M
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(cY+973988+R+24))) = T
	a9 = ap + 1
	if a9 != 20 {
		R = R + 4
		ao = ao + a7
		ap = a9
		goto L
	}
	d = 0
	e = 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[52])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = d
		b = e
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[53])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = d
		b = e
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[54])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = d
		b = e
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[55])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = d
		b = e
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[56])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = d
		b = e
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[57])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = d
		b = e
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[58])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = d
		b = e
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[59])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = d
		b = e
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[60])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = d
		b = e
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[61])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = d
		b = e
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[62])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = d
		b = e
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[63])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = d
		b = e
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[64])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = d
		b = e
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[65])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = d
		b = e
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[66])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = d
		b = e
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[67])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = d
		b = e
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[68])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = d
		b = e
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[69])))
	dQ = m.Env.PyObject_Hash(m, dP)
	a = m.M
	if dQ == -1 {
		c = d
		b = e
		goto a
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[70])))
	dT = m.Env.PyObject_Hash(m, dS)
	a = m.M
	if dT == -1 {
		c = d
		b = e
		goto a
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[71])))
	dW = m.Env.PyObject_Hash(m, dV)
	a = m.M
	if dW == -1 {
		c = d
		b = e
		goto a
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[72])))
	if dY == 0 {
		goto N
	}
	aq = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[45])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[61])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[58])))
	d2 = m.Env.PyObject_SetAttr(m, dZ, d0, d1)
	a = m.M
	if d2 < 0 {
		goto g
	}
N:
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		goto g
	}
	d3 = m.G1
	d4 = m.Env.PyDict_GetItemString(m, ar, d3+66434)
	a = m.M
	if d4 != 0 {
		goto O
	}
	ba = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[45])))
	d6 = m.Env.PyDict_SetItemString(m, ar, ba+66434, d5)
	a = m.M
	if d6 < 0 {
		goto g
	}
O:
	as = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[46])))
	U = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	bb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[66])))
	o = m.Env.PyImport_GetModule(m, bb)
	a = m.M
	if o == 0 {
		goto P
	}
	bc = m.Env.PyObject_HasAttrWithError(m, o, U)
	a = m.M
	if bc != 0 {
		goto Q
	}
	bd = 6
R:
	if bc == -1 {
		goto S
	}
	be = bd
T:
	switch be {
	default:
		t = o
	case 1, 2, 3, 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	}
X:
	bt = 1
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[54])))
	D = Fn7132(m, t, eb)
	a = m.M
	if D == 0 {
		av = bt
		aw = t
		goto j
	}
	bu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[46])))
	ed = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[55])))
	ee = m.Env.PyDict_SetItem(m, ec, ed, D)
	a = m.M
	if ee < 0 {
		l = bt
		p = t
		n = D
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto t
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto u
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bz = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[54])))
	eg = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[67])))
	g = Fn7133(m, ef, eg)
	a = m.M
	if g != 0 {
		goto Y
	}
	c = 1
	b = 4
a:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[45])))
	if eC == 0 {
		goto Z
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[46])))
	if c^1|base.B2i32(eE == 0) != 0 {
		goto c
	}
	eF = m.G1
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[73])))
	if K == 0 {
		goto h
	}
	eG = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[74])))
	if X < 1 {
		goto v
	}
	bV = X + -1
	eH = *(*int32)(unsafe.Add(a, uint32(K+bV<<3)+4))
	if eH < b {
		goto h
	}
	if X == 1 {
		goto v
	}
	Y = 0
	ax = bV
aa:
	L = int32(uint32(ax-Y)>>1) + Y
	ay = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+4))
	if b < ay {
		az = Y
		aA = L
		goto ab
	}
	if b <= ay {
		aB = L
		goto ac
	}
	az = L + 1
	aA = ax
ab:
	if az < aA {
		Y = az
		ax = aA
		goto aa
	}
	bW = L
	bX = ay
ad:
	aB = bW + base.B2i32(bX < b)
ac:
	if X <= aB {
		goto h
	}
	bY = K + aB<<3
	eN = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eN != b {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		h = Z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ + 1
	h = Z
b:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[46])))
	cB = 0
	A = m.Env.PyFrame_New(m, J, h, e2, cB)
	a = m.M
	if A == cB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = b
	e3 = m.Env.PyTraceBack_Here(m, A)
	a = m.M
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if A == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto c
	}
	cG = A
af:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c:
	e4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[45])))
	if af == 0 {
		goto d
	}
	e5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[45]))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[45])))
	if e7 != 0 {
		goto ag
	}
	cJ = -1
ah:
	aO = cJ
	goto r
H:
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+105774)
	a = m.M
	aO = -1
	goto r
g:
	bU = 1
	c = bU
	b = bU
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	W = 1
	if n == 0 {
		c = W
		b = l
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		c = W
		b = l
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		c = W
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = W
	b = l
	goto a
j:
	l = av
	p = aw
	n = 0
	goto f
e:
	c = v
	b = 1
	goto a
M:
	v = 0
	goto e
k:
	if V == 0 {
		goto g
	}
	t = V
	goto X
y:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	V = bs
	goto k
i:
	at = 0
	I = m.Env.PyFrozenDict_New(m, at)
	a = m.M
	if I == at {
		goto g
	}
	B = m.Env.PyList_New(m, int32(1))
	a = m.M
	if B == 0 {
		C = at
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(d9))) = U
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bm {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bm + 1
ai:
	au = m.Env.PyImport_ImportModuleLevelObject(m, bb, d7, I, B, int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		C = au
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		C = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = au
l:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		V = C
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		V = C
		goto k
	}
	br = I
	bs = C
	goto y
P:
	bl = 1
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 != 0 {
		c = bl
		b = bl
		goto a
	}
	goto i
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto i
V:
	bf = 1
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		c = bf
		b = bf
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	bi = 1
	if bh != 0 {
		c = bi
		b = bi
		goto a
	}
	br = o
	bs = 0
	goto y
Q:
	bd = 0
	goto R
S:
	be = 5
	goto T
Y:
	E = 4
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		av = E
		aw = g
		goto j
	}
	bA = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[68])))
	ei = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[55])))
	ej = m.Env.PyDict_SetItem(m, j, eh, ei)
	a = m.M
	if ej < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	bB = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[69])))
	el = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[71])))
	em = m.Env.PyDict_SetItem(m, j, ek, el)
	a = m.M
	if em < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G9
	ep = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[56])))
	if en != eo {
		goto aj
	}
	eq = m.Env.PyDict_SetItem(m, g, bC, j)
	a = m.M
	bD = eq
ak:
	if bD < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[54])))
	et = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[49])))
	u = Fn7134(m, es, et, g)
	a = m.M
	if u == 0 {
		av = E
		aw = g
		goto j
	}
	eu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	bH = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[46])))
	ew = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[54])))
	ex = m.Env.PyDict_SetItem(m, ev, ew, u)
	a = m.M
	if ex < 0 {
		l = E
		p = g
		n = u
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto B
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		goto g
	}
	bM = 0
	bN = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[46])))
	ez = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[64])))
	eA = m.Env.PyDict_SetItem(m, ey, ez, F)
	a = m.M
	if bM <= eA {
		goto al
	}
	l = 1
	p = F
	n = bM
	goto f
aj:
	er = m.Env.PyObject_SetItem(m, g, bC, j)
	a = m.M
	bD = er
	goto ak
al:
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(J)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = aC
	if q == aC {
		goto am
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b0 + 1
an:
	k = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if k == 0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
C:
	b2 = m.G1
	aD = m.Env.PyCode_NewEmpty(m, b2+2827, b2+66429, b)
	a = m.M
	if aD != 0 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto D
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	if k == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 == 0 {
		cG = k
		goto af
	}
	goto c
v:
	eM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = 0
	bX = eM
	goto ad
Z:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI != 0 {
		goto d
	}
	eJ = m.G1
	eK = m.G3
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.Env.PyErr_SetString(m, eL, eJ+66429)
	a = m.M
	goto d
m:
	aa = *(*int32)(unsafe.Add(a, uint32(J)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = q
	if aa == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	if H == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	eQ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[73])))
	if x != 0 {
		goto ap
	}
	ab = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ab == 0 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ab))) = f
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[73]))) = ab
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[74]))) = 274877906945
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
	h = f
	goto b
am:
	b9 = 0
	ca = m.G1
	cb = m.Env.PyCode_NewEmpty(m, ca+2827, ca+66429, b)
	a = m.M
	if cb == b9 {
		goto c
	}
	G = b9
	f = cb
	H = aC
	goto m
ao:
	eO = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eO == k {
		G = k
		f = aD
		H = w
		goto m
	}
	eP = m.Env.PyException_SetTraceback(m, q, k)
	a = m.M
	G = k
	f = aD
	H = w
	goto m
ap:
	eR = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[74])))
	if r < 1 {
		goto F
	}
	ck = r + -1
	eS = *(*int32)(unsafe.Add(a, uint32(x+ck<<3)+4))
	if eS < b {
		y = r
		goto q
	}
	if r == 1 {
		goto F
	}
	ac = 0
	aE = ck
aq:
	N = int32(uint32(aE-ac)>>1) + ac
	aF = *(*int32)(unsafe.Add(a, uint32(x+N<<3)+4))
	if b < aF {
		aG = ac
		aH = N
		goto ar
	}
	if b <= aF {
		O = N
		goto as
	}
	aG = N + 1
	aH = aE
ar:
	if aG < aH {
		ac = aG
		aE = aH
		goto aq
	}
	cl = N
	cm = aF
at:
	O = cl + base.B2i32(cm < b)
as:
	if r <= O {
		y = O
		goto q
	}
	aI = x + O<<3
	eU = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if eU != b {
		y = O
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = f
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cn + 1
au:
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < co {
		h = f
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cp
	if cp != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	h = f
	goto b
q:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[75])))
	if r != eW {
		s = r
		ad = x
		goto av
	}
	cq = r + 64
	aK = m.Env.PyMem_Realloc(m, x, cq<<3)
	a = m.M
	if aK == 0 {
		h = f
		goto b
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[75]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[73]))) = aK
	eX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[74])))
	s = eX
	ad = aK
av:
	if s <= y {
		cy = s
		goto aw
	}
	aM = (s - y) & 3
	if aM == 0 {
		aN = s
		goto ax
	}
	ae = s<<3 + ad + -8
	cr = aM
ay:
	e8 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ae+8))) = e8
	cs = cr + -1
	if cs != 0 {
		ae = ae + -8
		cr = cs
		goto ay
	}
	aN = s - aM
ax:
	if 4294967292 < uint32(y-s) {
		goto az
	}
	z = aN<<3 + ad + -32
	ct = aN
aA:
	cu = z + 24
	e9 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(z+32))) = e9
	cv = z + 16
	fa = *(*int64)(unsafe.Add(a, uint32(cv)))
	cw = z + 8
	fb = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = fb
	*(*int64)(unsafe.Add(a, uint32(cu))) = fa
	fc = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = fc
	cx = ct + -4
	if y < cx {
		z = z + -32
		ct = cx
		goto aA
	}
az:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[74])))
	cy = eZ
aw:
	e0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[74]))) = cy + 1
	cz = ad + y<<3
	*(*int32)(unsafe.Add(a, uint32(cz))) = f
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cA + 1
	h = f
	goto b
F:
	eT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cl = 0
	cm = eT
	goto at
ag:
	cJ = 0
	goto ah
}
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var de, b, bc, df, ak, bd, aJ, be, aK, bf, dg, dh, aL, bg, aM, bh int32
	var al, di, dj, dk, dl, dm, bi, aN, aO, bj, dn, bk, bl, aP, L, N int32
	var do, dp, dq, dr, bm, c, bn, O, bo, ds, dt, p, bp, du, am, dv int32
	var bq, dw, dx, aQ, dy, dz, dA, aR, br, W, dB, dC, an, aS, dD, bs int32
	var bt, ao, aT, aU, aV, d, X, bu, bv, bw, dE, aW, dF, Y, bx, by int32
	var dG, dH, dI, bz, dJ, dK, dL, dM, ap, q, dN, bA, dO, bB, dP, dQ int32
	var D, bC, bD, bE, bF, bG, bH, bI, dR, dS, bJ, bK, dT, dU, bL, dV int32
	var bM, dW, dX, s, dY, bN, bO, aq, dZ, d0, d1, bP, g, bQ, bR, d2 int32
	var ar, as, d3, d4, d5, bS, i, d6, bT, aX, d7, bU, d8, d9, t, ea int32
	var at, eb, ec, ed, bV, u, bW, bX, aY, ee, ef, eg, bY, bZ, eh, ei int32
	var ej, aZ, a0, a1, a2, b0, Z, b1, b2, b3, b4, b5, b6, ek, el, aa int32
	var b7, b8, au, b9, ca, cb, a3, a4, a5, cc, P, E, Q, R, S, T int32
	var cd, ce, ab, ac, ad, ae, af, cf, cg, U, em, en, ag, ah, ch, ci int32
	var a6, a7, cj, ck, v, F, av, aw, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, e, eo, cu, ep, cv, eq, er, f, cw, ax, es, et, j, cx, cy int32
	var V, eu, ev, cz, cA, cB, ew, ay, a8, cC, h, ex, cD, ey, ez, a9 int32
	var cE, eA, eB, eC, eD, ba, cF, az, cG, cH, cI, cJ, w, r, x, y int32
	var z, cK, cL, k, l, cM, aA, aB, aC, aD, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, A, n, B, o, G, cW, cX, cY, cZ, c0, bb, H, I int32
	var J, c1, c2, K, C, c3, c4, aE, c5, c6, aF, c7, c8, ai, aG, eE int32
	var eF, eG, aH, c9, da, aI, db, dc, dd, aj int32
	var eH int64
	_, _, _ = dk, dM, eG
	de = m.G0
	b = de - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bc = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	eH = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	if l3 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto e
	}
	if ak == 0 {
		goto u
	}
	bd = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto v
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 54404
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 29282
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, al+107209, b+16)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dc
	if dc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	dd = m.G1
	Fn8638(m, dd+54385, 349, dd+1614)
	a = m.M
	aj = 0
g:
	m.G0 = b + 128
	return aj
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c9 {
		goto f
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = da
	if da != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG + 54404
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG + 29282
	eE = m.G16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, aG+107209, b+48)
	a = m.M
	goto e
ag:
	ai = L + 2
	goto d
ah:
	ai = L + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
ai:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bo = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[79])))
	p = Fn8621(m, dt, b+96, 1)
	a = m.M
	if p != 0 {
		goto aj
	}
	bp = m.G1
	Fn8638(m, bp+54385, 352, bp+1614)
	a = m.M
	K = c
	C = 0
i:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		aj = C
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c7 {
		aj = C
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c8
	if c8 != 0 {
		aj = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aj = C
	goto g
x:
	bi = (2 - l2) & 3
	if bi == 0 {
		aP = l2
		goto ak
	}
	aN = l2
	aO = b + 80 + l2<<2
	bj = bi
al:
	dn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dn == 0 {
		ai = aN
		goto d
	}
	bk = aN + 1
	bl = bj + -1
	if bl != 0 {
		aN = bk
		aO = aO + 4
		bj = bl
		goto al
	}
	aP = bk
ak:
	if uint32(l2+1) < 3 {
		goto h
	}
	L = aP
	N = b + 80 + aP<<2
am:
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if do == 0 {
		ai = L
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dp != 0 {
		goto an
	}
	ai = L + 1
	goto d
ad:
	dl = m.G1
	dm = Fn8739(m, l3, bd, b+96, b+80, l2, ak, dl+54404)
	a = m.M
	if dm < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bh + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	goto h
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	dg = m.G1
	dh = Fn8739(m, l3, bd, b+96, b+80, l2, ak, dg+54404)
	a = m.M
	if dh < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto v
an:
	dq = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dq == 0 {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dr == 0 {
		goto ah
	}
	bm = L + 4
	if bm != 2 {
		L = bm
		N = N + 16
		goto am
	}
	goto h
aj:
	du = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[78])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bq == 0 {
		goto as
	}
	dw = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, p, am)
	a = m.M
	aQ = dw
at:
	if aQ != 0 {
		d = aQ
		goto au
	}
	dy = m.G4
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_ExceptionMatches(m, dz)
	a = m.M
	if dA == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aR = 0
	br = m.Env.PyModule_GetName(m, p)
	a = m.M
	if br == aR {
		goto z
	}
	W = m.Env.PyUnicode_FromString(m, br)
	a = m.M
	if W == 0 {
		goto z
	}
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[80])))
	an = m.Env.PyUnicode_Concat(m, W, dC)
	a = m.M
	if an == 0 {
		bs = W
		goto A
	}
	aS = m.Env.PyUnicode_Concat(m, an, am)
	a = m.M
	if aS != 0 {
		goto av
	}
	ao = aR
	aT = W
	aU = an
	aV = 0
B:
	Fn8609(m, aV)
	a = m.M
	Fn8609(m, aU)
	a = m.M
	Fn8609(m, aT)
	a = m.M
	if ao == 0 {
		goto y
	}
	d = ao
au:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	if X == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	bw = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[81])))
	aW = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[82])))
	dF = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aW, dF)
	a = m.M
	if Y == 0 {
		goto aw
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bx {
		q = Y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bx + 1
	q = Y
D:
	dN = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[83])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bB == 0 {
		goto ax
	}
	dP = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, q, bA)
	a = m.M
	D = dP
ay:
	if D != 0 {
		goto az
	}
	a3 = q
	a4 = 0
	a5 = 353
E:
	cc = 0
	P = cc
	E = a3
	Q = d
	R = a4
	S = cc
	T = a5
j:
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto F
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if R == 0 {
		A = c
		n = P
		B = Q
		o = S
		G = T
		goto c
	}
	ab = P
	ac = Q
	ad = R
	ae = S
	af = T
G:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		A = c
		n = ab
		B = ac
		o = ae
		G = af
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		A = c
		n = ab
		B = ac
		o = ae
		G = af
		goto c
	}
	cQ = c
	cR = ab
	cS = ac
	cT = ad
	cU = ae
	cV = af
aA:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	A = cQ
	n = cR
	B = cS
	o = cU
	G = cV
c:
	if o == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cW {
		goto o
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cX
	if cX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	c0 = m.G1
	Fn8638(m, c0+54385, G, c0+1614)
	a = m.M
	bb = 0
	if B == bb {
		K = A
		C = bb
		goto i
	}
	H = A
	I = bb
	J = B
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		K = H
		C = I
		goto i
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		K = H
		C = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = H
	C = I
	goto i
as:
	dx = m.Env.PyObject_GetAttr(m, p, am)
	a = m.M
	aQ = dx
	goto at
H:
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cN <= 1073741823 {
		goto aB
	}
	A = aA
	n = 0
	B = d
	o = aC
	G = aD
	goto c
a:
	cM = m.G1
	Fn8638(m, cM+54385, l, cM+1614)
	a = m.M
	H = k
	I = 0
	J = d
	goto k
b:
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	if x != 0 {
		aA = w
		aB = x
		aC = y
		aD = z
		goto H
	}
	A = w
	n = 0
	B = d
	o = y
	G = z
	goto c
J:
	eo = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[84])))
	ep = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cv == 0 {
		goto aC
	}
	eq = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, O, cu)
	a = m.M
	f = eq
aD:
	if f != 0 {
		goto aE
	}
	k = e
	l = 359
	goto a
q:
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	en = m.G32
	if em == en {
		goto aF
	}
	v = 0
	F = d
	av = b + 100
	aw = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	cl = Fn8624(m, F, av, aw)
	a = m.M
	if v == 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto K
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	if cl != 0 {
		goto aG
	}
	k = c
	l = 354
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	dJ = m.G1
	dK = m.G3
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, dJ+97357, b)
	a = m.M
	ap = 0
	P = ap
	E = p
	Q = ap
	R = ap
	S = ap
	T = 352
	goto j
A:
	bt = 0
	ao = aR
	aT = bs
	aU = bt
	aV = bt
	goto B
z:
	bs = 0
	goto A
av:
	dD = m.Env.PyImport_GetModule(m, aS)
	a = m.M
	ao = dD
	aT = W
	aU = an
	aV = aS
	goto B
aw:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto M
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, by, dH)
	a = m.M
	if dI != 0 {
		goto aH
	}
	k = c
	l = 353
	goto a
M:
	bz = Fn8634(m, aW)
	a = m.M
	if bz != 0 {
		q = bz
		goto D
	}
	k = c
	l = 353
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ax:
	dQ = m.Env.PyObject_GetAttr(m, q, bA)
	a = m.M
	D = dQ
	goto ay
az:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bE = m.Env.PyObject_IsInstance(m, c, D)
	a = m.M
	if bE == -1 {
		bF = 0
		w = c
		r = D
		x = bF
		y = bF
		z = 353
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if bE == 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
aJ:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = m.G27
	if dR != dS {
		goto aK
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		U = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
	U = c
	goto q
aI:
	dT = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch dT + 1 {
	case 0:
		k = c
		l = 355
		goto a
	case 1:
		goto aL
	default:
		e = c
		goto J
	}
aK:
	bK = m.Env.PyNumber_Long(m, c)
	a = m.M
	if bK != 0 {
		U = bK
		goto q
	}
	aA = c
	aB = d
	aC = 0
	aD = 354
	goto H
aL:
	dU = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[85])))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bM == 0 {
		goto aM
	}
	dW = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, O, bL)
	a = m.M
	s = dW
aN:
	if s != 0 {
		goto aO
	}
	k = c
	l = 358
	goto a
aM:
	dX = m.Env.PyObject_GetAttr(m, O, bL)
	a = m.M
	s = dX
	goto aN
aO:
	dY = m.G1
	bN = 358
	bO = 0
	aq = m.Env.PyObject_Str(m, s)
	a = m.M
	if aq == 0 {
		ab = 0
		ac = d
		ad = s
		ae = bO
		af = bN
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[86])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d1 = m.G33
	if d0 == d1 {
		g = aq
		goto P
	}
	bP = Fn8775(m, aq, dZ)
	a = m.M
	if bP != 0 {
		g = bP
		goto P
	}
	ab = 0
	ac = d
	ad = s
	ae = bO
	af = bN
	goto G
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	d2 = m.G1
	ar = 358
	as = m.Env.PyObject_Repr(m, c)
	a = m.M
	if as == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[86])))
	d4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	d5 = m.G33
	if d4 == d5 {
		i = as
		goto aP
	}
	bS = Fn8775(m, as, d3)
	a = m.M
	if bS == 0 {
		goto R
	}
	i = bS
aP:
	d6 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[85])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bU == 0 {
		goto aQ
	}
	d8 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aX, bT)
	a = m.M
	t = d8
aR:
	if t == 0 {
		a3 = g
		a4 = i
		a5 = ar
		goto E
	}
	ea = m.G1
	at = m.Env.PyObject_Str(m, t)
	a = m.M
	if at != 0 {
		goto aS
	}
	P = 0
	E = g
	Q = d
	R = i
	S = t
	T = ar
	goto j
R:
	a3 = g
	a4 = 0
	a5 = ar
	goto E
aQ:
	d9 = m.Env.PyObject_GetAttr(m, aX, bT)
	a = m.M
	t = d9
	goto aR
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[86])))
	ec = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ed = m.G33
	if ec == ed {
		u = at
		goto S
	}
	bV = Fn8775(m, at, eb)
	a = m.M
	if bV != 0 {
		u = bV
		goto S
	}
	P = 0
	E = g
	Q = d
	R = i
	S = t
	T = ar
	goto j
S:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	aY = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	eh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = 25
	a0 = 31
	a1 = 2
	a2 = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Z = Fn8776(m, b+96, 6, eh+ei+ej+44, bZ<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(bZ)>>(uint(a1)%32))&a2|(bY<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(bY)>>(uint(a1)%32))&a2)|(b0<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(b0)>>(uint(a1)%32))&a2))
	a = m.M
	if Z == 0 {
		P = u
		E = g
		Q = d
		R = i
		S = 0
		T = 357
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aa = Fn8624(m, el, b+92, -2147483647)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	au = 356
	if aa == 0 {
		k = c
		l = au
		goto a
	}
	b9 = 0
	Fn8670(m, aa, b9, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		k = c
		l = au
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		k = c
		l = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = c
	l = au
	goto a
aF:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ch {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch + 1
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci + 1
aU:
	a6 = 2
	a7 = b + 96
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		v = ah
		F = ag
		av = a7
		aw = a6
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		v = ah
		F = ag
		av = a7
		aw = a6
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = ah
	F = ag
	av = a7
	aw = a6
	goto r
aG:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	e = cl
	goto J
aC:
	er = m.Env.PyObject_GetAttr(m, O, cu)
	a = m.M
	f = er
	goto aD
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cw + 1
aV:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	j = m.Env.PyObject_VectorcallMethod(m, et, b+96, int32(-2147483647), ax)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	V = 359
	if j == 0 {
		w = e
		r = f
		x = 0
		y = ax
		z = V
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = m.G13
	if eu != ev {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if cz <= 1073741823 {
		goto aX
	}
	h = j
t:
	ex = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ex)+64))
	if cD == 0 {
		goto aY
	}
	ey = m.G1
	ez = m.Env.Py_EnterRecursiveCall(m, ey+14230)
	a = m.M
	if ez != 0 {
		w = e
		r = f
		x = h
		y = ax
		z = V
		goto b
	}
	a9 = 0
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, f, h, a9)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE != 0 {
		az = cE
		goto aa
	}
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA != 0 {
		w = e
		r = f
		x = h
		y = a9
		z = V
		goto b
	}
	eB = m.G1
	eC = m.G24
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	m.Env.PyErr_SetString(m, eD, eB+53462)
	a = m.M
	w = e
	r = f
	x = h
	y = a9
	z = V
	goto b
ab:
	if 1073741823 < a8 {
		h = ay
		goto t
	}
	cC = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		h = ay
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = ay
	goto t
aW:
	cB = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if cB != 0 {
		goto aZ
	}
	w = e
	r = f
	x = 0
	y = j
	z = V
	goto b
aX:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	ay = j
	a8 = cA
	goto ab
aZ:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = cB
	a8 = ew
	goto ab
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto ac
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		H = e
		I = az
		J = d
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		H = e
		I = az
		J = d
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = e
	I = az
	J = d
	goto k
aY:
	ba = 0
	cF = m.Env.PyObject_Call(m, f, h, ba)
	a = m.M
	if cF == ba {
		w = e
		r = f
		x = h
		y = ba
		z = V
		goto b
	}
	az = cF
	goto aa
aB:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cO
	cP = 0
	if cO != 0 {
		A = aA
		n = cP
		B = d
		o = aC
		G = aD
		goto c
	}
	cQ = aA
	cR = cP
	cS = d
	cT = aB
	cU = aC
	cV = aD
	goto aA
}
func Fn8824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, aA, cy, I, aB, ag, aC, ah, aD, cz, cA, ai, aE, aj, aF int32
	var J, cB, cC, cD, cE, cF, aG, ak, al, aH, cG, aI, aJ, am, q, r int32
	var cH, cI, cJ, cK, aK, o, e, an, aL, h, cL, ao, cM, y, aM, aN int32
	var cN, cO, cP, aO, n, aP, K, aQ, aR, L, aS, cQ, cR, cS, aT, cT int32
	var i, cU, cV, N, O, aU, aV, aW, aX, aY, aZ, z, s, a0, a1, a2 int32
	var a3, a4, a5, ap, cW, a6, P, a7, cX, cY, cZ, a8, c0, a9, ba, c1 int32
	var aq, c2, A, bb, bc, c3, c4, c5, bd, j, c6, c7, ar, as, be, bf int32
	var bg, bh, bi, bj, B, t, C, bk, bl, bm, bn, p, c8, c9, da, Q int32
	var R, bo, bp, bq, br, bs, bt, u, D, bu, bv, bw, bx, by, bz, bA int32
	var bB, db, dc, dd, bC, S, bD, de, df, dg, bE, dh, f, di, dj, bF int32
	var at, bG, dk, dl, dm, v, bH, dn, do, dp, dq, dr, ds, dt, bI, bJ int32
	var au, av, bK, bL, bM, du, dv, dw, dx, T, bN, U, bO, dy, dz, dA int32
	var bP, dB, k, dC, dD, bQ, aw, dE, dF, bR, dG, dH, dI, V, ax, bS int32
	var bT, bU, bV, bW, E, ay, bX, W, bY, bZ, b0, b1, b2, b3, dJ, dK int32
	var X, az, b4, b5, b6, b7, b8, F, w, b9, Y, ca, cb, cc, cd, ce int32
	var cf, cg, c, d, Z, ch, ci, x, l, aa, cj, ck, cl, cm, cn, g int32
	var ab, co, cp, ac, cq, cr, G, ad, dL, dM, dN, ae, cs, ct, af, cu int32
	var cv, cw, H int32
	var dO int64
	_, _, _, _, _, _, _ = cD, cS, cZ, dg, dp, dA, dN
	cx = m.G0
	b = cx - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	aA = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	dO = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	if l3 == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto s
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 75182
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 29282
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, J+107209, b+80)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	cw = m.G1
	Fn8638(m, cw+75143, 697, cw+1614)
	a = m.M
	H = 0
g:
	m.G0 = b + 176
	return H
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad + 75182
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad + 29282
	dL = m.G16
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ad+107209, b+112)
	a = m.M
	goto e
T:
	G = q + 2
	goto c
U:
	G = q + 3
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+148))
	e = *(*int32)(unsafe.Add(a, uint32(b)+144))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	aL = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[81])))
	ao = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[93])))
	cM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ao, cM)
	a = m.M
	if y == an {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		n = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aM + 1
	n = y
u:
	aP = m.Env.PyObject_IsInstance(m, o, n)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if aP == -1 {
		goto W
	}
	if 1073741823 < K {
		goto v
	}
	aQ = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if aP == 0 {
		goto X
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if L != 0 {
		goto Y
	}
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS + 38705
	cQ = m.G17
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, aS+68169, b+64)
	a = m.M
	c = 699
	d = aR
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		x = c
		l = d
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		x = c
		l = d
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		x = c
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	x = c
	l = d
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aa == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	cn = m.G1
	Fn8638(m, cn+75143, x, cn+1614)
	a = m.M
	g = 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ab == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ac == 0 {
		H = g
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		H = g
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	H = g
	goto g
w:
	aG = (2 - l2) & 3
	if aG == 0 {
		am = l2
		goto Z
	}
	ak = l2
	al = b + 144 + l2<<2
	aH = aG
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if cG == 0 {
		G = ak
		goto c
	}
	aI = ak + 1
	aJ = aH + -1
	if aJ != 0 {
		ak = aI
		al = al + 4
		aH = aJ
		goto aa
	}
	am = aI
Z:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = am
	r = b + 144 + am<<2
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if cH == 0 {
		G = q
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cI != 0 {
		goto ac
	}
	G = q + 1
	goto c
Q:
	cE = m.G1
	cF = Fn8739(m, l3, aB, b+152, b+144, l2, I, cE+75182)
	a = m.M
	if cF < 0 {
		goto e
	}
	goto w
s:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aj
	goto h
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ah
	cz = m.G1
	cA = Fn8739(m, l3, aB, b+152, b+144, l2, I, cz+75182)
	a = m.M
	if cA < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto w
R:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	goto t
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cJ == 0 {
		goto T
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cK == 0 {
		goto U
	}
	aK = q + 4
	if aK != 2 {
		q = aK
		r = r + 16
		goto ab
	}
	goto h
x:
	c = 698
	d = 0
	goto a
V:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ah
	}
	cN = m.G20
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aN, cO)
	a = m.M
	if cP == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aO = Fn8634(m, ao)
	a = m.M
	if aO == 0 {
		goto x
	}
	n = aO
	goto u
m:
	c = 701
	d = 0
	goto a
n:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = m.G32
	if dJ == dK {
		goto ai
	}
	b8 = b + 156
	F = f
	w = 0
	b9 = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	ca = Fn8624(m, F, b8, b9)
	a = m.M
	if w == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if ca != 0 {
		g = ca
		goto b
	}
	c = 703
	d = 0
	goto a
A:
	if bL == 0 {
		goto ak
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	du = m.G75
	if bM == du {
		goto B
	}
	dv = m.G75
	dw = m.Env.PyType_IsSubtype(m, bM, dv)
	a = m.M
	if dw != 0 {
		goto B
	}
ak:
	dx = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[94])))
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		g = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + 1
	g = T
	goto b
W:
	au = 698
	av = 0
	if 1073741823 < K {
		c = au
		d = av
		goto a
	}
	bK = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		c = au
		d = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = au
	d = av
	goto a
X:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if cW&1 == 0 {
		goto al
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a6
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if P != 0 {
		goto am
	}
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7 + 38705
	cX = m.G17
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, a7+68169, b+48)
	a = m.M
	c = 701
	d = a6
	goto a
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		i = L
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = cT
an:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = m.G32
	if cU == cV {
		goto ao
	}
	aY = -2147483646
	aZ = b + 156
	z = i
	s = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	a0 = Fn8624(m, z, aZ, aY)
	a = m.M
	if s == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if a0 != 0 {
		g = a0
		goto b
	}
	c = 699
	d = a3
	goto a
ao:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aq:
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aY = 3
	aZ = b + 152
	z = O
	s = N
	goto ap
al:
	db = m.G25
	if ap == db {
		goto as
	}
	dc = m.G25
	dd = m.Env.PyType_IsSubtype(m, ap, dc)
	a = m.M
	if dd == 0 {
		goto at
	}
as:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S != 0 {
		goto au
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + 38687
	de = m.G17
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, bD+68169, b)
	a = m.M
	c = 703
	d = bC
	goto a
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		a9 = P
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a8 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a9 = c0
av:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	ba = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[81])))
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[93])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aq, c2)
	a = m.M
	if A == 0 {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		j = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bb + 1
	j = A
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ax
	}
	bi = -2147483647
	bj = b + 156
	B = j
	t = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	C = Fn8624(m, B, bj, bi)
	a = m.M
	if t == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if C == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c9 = m.G32
	if c8 == c9 {
		goto az
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bs = -2147483646
	bt = b + 156
	u = da
	D = p
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	bu = Fn8624(m, D, bt, bs)
	a = m.M
	if u == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bB
	if bu != 0 {
		g = bu
		goto b
	}
	x = 701
	l = bB
	goto d
aw:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aB
	}
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bc, c4)
	a = m.M
	if c5 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bd = Fn8634(m, aq)
	a = m.M
	if bd == 0 {
		goto m
	}
	j = bd
	goto E
ax:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bf + 1
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bi = 2
	bj = b + 152
	B = ar
	t = as
	goto ay
az:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bp + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bs = 3
	bt = b + 152
	u = Q
	D = R
	goto aA
at:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v != 0 {
		goto aG
	}
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH + 5124
	dn = m.G17
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, bH+68169, b+16)
	a = m.M
	c = 704
	d = 0
	goto a
au:
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		f = S
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bE + 1
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f = dh
aH:
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dj = m.G25
	if di != dj {
		goto aI
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bF + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	goto n
aI:
	at = Fn8825(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	bG = 703
	if at == 0 {
		c = bG
		d = f
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dl = m.G25
	if dk == dl {
		goto n
	}
	dm = Fn8826(m, b+168)
	a = m.M
	if 0 <= dm {
		goto n
	}
	c = bG
	d = f
	goto a
aG:
	dq = m.G26
	if v == dq {
		goto K
	}
	dr = m.G14
	if v == dr {
		goto K
	}
	ds = m.G5
	if v != ds {
		goto aK
	}
K:
	dt = m.G26
	bL = base.B2i32(v == dt)
	goto A
aK:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if bI <= bJ {
		bL = bJ
		goto A
	}
	c = 704
	d = bI
	goto a
B:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U == 0 {
		bO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO + 38687
		dy = m.G17
		dz = *(*int32)(unsafe.Add(a, uint32(dy)))
		dA = m.Env.PyErr_Format(m, dz, bO+68169, b+32)
		a = m.M
		c = 705
		d = 0
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		k = U
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bP + 1
	dB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = dB
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dD = m.G25
	if dC != dD {
		goto aM
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
L:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G32
	if dH == dI {
		goto aO
	}
	bW = b + 156
	E = k
	ay = 0
	bX = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	bY = Fn8624(m, E, bW, bX)
	a = m.M
	Fn8609(m, ay)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if bY != 0 {
		g = bY
		goto b
	}
	c = 705
	d = b1
	goto a
aM:
	aw = Fn8825(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	if aw == 0 {
		x = 705
		l = 0
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dF = m.G25
	if dE == dF {
		goto L
	}
	bR = 0
	dG = Fn8826(m, b+172)
	a = m.M
	if bR <= dG {
		goto L
	}
	c = 705
	d = bR
	goto a
aO:
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bS + 1
aQ:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bW = b + 152
	E = V
	ay = ax
	bX = 3
	goto aP
ai:
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b4 + 1
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b5 + 1
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	b8 = b + 152
	F = az
	w = X
	b9 = 3
	goto aj
}
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ez = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 43593
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 107829
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, ad+107209, b+16)
	a = m.M
c:
	aZ = m.G1
	Fn8914(m, aZ+43583, 297, aZ+1770)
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
	Fn8914(m, cz+43583, r, cz+1770)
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
	as = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[96])))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a1 {
		B = as
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a1 + 1
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[96])))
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
	cX = Fn9075(m, l3, l1+l2<<2, b+80, ar, b+88, l2, ap, cW+43593, ar)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 43593
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 107829
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, ab+107209, b+48)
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
	dd = Fn9134(m, b+92)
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
	av = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[97])))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		a6 = av
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[97])))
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
	H = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[98])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[99])))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[100])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[99])))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[101])))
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
	dq = Fn8938(m, bj, dp)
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
	dL = m.Env.PyErr_Format(m, dK, dI+107609, b)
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
	bK = Fn8912(m, aC)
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
	m.Env.PyErr_SetString(m, d0, dY+53462)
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
	J = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[98])))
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
	aM = Fn8912(m, aL)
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
func Fn11134(m *base.Module, l0 int32, l1 int32) int32 {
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
	ef = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[102])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[103])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[104])))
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
	Fn10794(m, d5+20588, B, d5+3421)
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
	bH = Fn10801(m, a6)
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
	i = Fn10786(m, ag, bQ, bR, bS)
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
	er = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[102])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[105])))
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
	j = Fn10786(m, ai, b7, b8, bc)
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
	b2 = Fn10801(m, a9)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[102])))
	bk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[106])))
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
	e = Fn10786(m, al, cL, cK, cM)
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
	eU = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[102])))
	bn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[107])))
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
	y = Fn10786(m, ao, c4, c3, c5)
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
	cz = Fn10786(m, eI, b+12, -2147483647, cy)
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
	eH = Fn10817(m, cv, eG)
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
	cF = Fn10801(m, bk)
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
	cY = Fn10801(m, bn)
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
	fa = Fn10817(m, do, e9)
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
		fd = Fn11107(m, i, w)
		a = m.M
		h = fd
		goto Z
	}
bb:
	fe = Fn11108(m, i, w)
	a = m.M
	h = fe
	goto Z
a5:
	ff = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[108])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[109])))
	if dC == fj {
		goto bf
	}
	fl = m.G10
	if dC != fl {
		goto bg
	}
bf:
	fm = Fn11064(m, x, dD)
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
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[110])))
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
func Fn11629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cr, f, e, cs, ct, az, cu, cv, cw, cx, aA, ab, cy, aB, cz, cA int32
	var j, H, ac, aC, aD, aE, aF, cB, cC, cD, cE, h, I, aG, cF, cG int32
	var cH, cI, aH, aI, aJ, aK, aL, cJ, ad, t, cK, aM, ae, aN, af, aO int32
	var cL, u, v, w, cM, aP, ag, cN, aQ, cO, cP, r, aR, aS, aT, aU int32
	var aV, J, aW, aX, aY, aZ, a0, a1, a2, a3, x, a4, cQ, cR, cS, a5 int32
	var a6, a7, cT, cU, cV, cW, cX, a8, cY, cZ, c0, K, a9, ba, bb, c1 int32
	var bc, c2, c3, L, bd, be, d, z, c4, b, bf, c5, c6, ah, c7, bg int32
	var o, c8, c9, da, db, dc, N, bh, bi, dd, bj, de, O, ai, bk, bl int32
	var bm, bn, A, bo, bp, aj, ak, al, df, dg, bq, br, dh, am, di, bs int32
	var p, dj, dk, dl, dm, dn, P, bt, bu, do, dp, dq, dr, ds, bv, dt int32
	var an, du, dv, dw, bw, dx, dy, ao, dz, dA, bx, dB, dC, dD, by, dE int32
	var Q, dF, bz, dG, bA, dH, dI, dJ, R, dK, bB, dL, bC, dM, dN, q int32
	var dO, dP, dQ, dR, dS, S, bD, bE, ap, aq, s, dT, dU, bF, y, bG int32
	var dV, dW, dX, l, bH, bI, ar, bJ, dY, bK, T, bL, bM, dZ, d0, d1 int32
	var d2, bN, bO, bP, bQ, d3, bR, as, d4, bS, d5, d6, n, at, bT, bU int32
	var bV, bW, d7, d8, d9, ea, g, bX, bY, eb, ec, B, bZ, U, b0, ed int32
	var ee, ef, eg, V, b1, b2, b3, b4, W, X, b5, b6, eh, b7, au, ei int32
	var b8, ej, ek, k, C, av, b9, ca, cb, cc, el, em, en, eo, i, Y int32
	var cd, ce, cf, ep, eq, cg, ch, aw, ci, cj, ck, Z, cl, cm, cn, D int32
	var E, co, cp, c, ax, er, cq, ay, aa int32
	var es, et, F, G float64
	_ = cX
	cr = m.G0
	f = cr - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cs {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
		aa = 0
	}
h:
	m.G0 = f + 16
	return aa
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11519(m, l0)
	a = m.M
	aa = ay
	goto h
b:
	ax = 0
	er = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if er == ax {
		ay = ax
		goto i
	}
	cq = m.G1
	Fn11613(m)
	a = m.M
	Fn11509(m, cq+24160, c, cq+1690)
	a = m.M
	ay = ax
	goto i
j:
	cx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[111])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aB == 0 {
		goto V
	}
	cz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, ab, aA)
	a = m.M
	j = cz
W:
	H = 142
	if j == 0 {
		c = H
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF == 0 {
		goto v
	}
	cB = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, j, ac)
	a = m.M
	h = cB
w:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto X
	}
	if 1073741823 < I {
		goto x
	}
	aG = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	cF = m.G26
	if h == cF {
		goto y
	}
	cG = m.G14
	if h == cG {
		goto y
	}
	cH = m.G5
	if h != cH {
		goto Y
	}
y:
	cI = m.G26
	aJ = base.B2i32(h == cI)
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if aJ != 0 {
		goto aa
	}
f:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ad = cJ
ab:
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if t == 0 {
		goto ac
	}
	cK = m.G5
	if t != cK {
		goto ad
	}
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aM != 0 {
		ad = aM
		goto ab
	}
	ae = 0
	u = ae
	v = ae
	w = ae
ae:
	cM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[112])))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aQ == 0 {
		goto af
	}
	cO = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, ag, aP)
	a = m.M
	r = cO
ag:
	if r == 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if aS == 0 {
		goto ah
	}
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aT != 0 {
		goto ai
	}
	Fn11624(m)
	a = m.M
A:
	Fn11494(m, r)
	a = m.M
	a8 = 0
	Fn11494(m, a8)
	a = m.M
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn11616(m, l1, cZ)
	a = m.M
	if c0 == a8 {
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = a9
	if K == a9 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	c1 = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bc {
		goto ak
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bc + 1
ak:
	Fn11617(m, l1, w, u, v)
	a = m.M
	c3 = m.G5
	ay = c3
	goto i
U:
	if l2 != 0 {
		goto j
	}
	c = 154
	goto b
T:
	if l2 != 0 {
		goto j
	}
	c = 143
	goto b
S:
	ct = m.G5
	if l2 == ct {
		goto j
	}
	az = 133
	if l2 == 0 {
		c = az
		goto b
	}
	cu = m.G1
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.Env.PyErr_SetString(m, cw, cu+38944)
	a = m.M
	c = az
	goto b
V:
	cA = m.Env.PyObject_GetAttr(m, ab, aA)
	a = m.M
	j = cA
	goto W
v:
	if aD == 0 {
		goto al
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cC != 0 {
		cD = Fn11622(m, j, ac)
		a = m.M
		h = cD
		goto w
	}
al:
	cE = Fn11623(m, j, ac)
	a = m.M
	h = cE
	goto w
l:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		c = E
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		c = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = E
	goto b
X:
	if 1073741823 < I {
		c = H
		goto b
	}
	aI = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		c = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = H
	goto b
Y:
	aH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aH {
		aJ = aH
		goto Z
	}
	D = h
	E = 142
	goto l
aa:
	eh = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[111])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if b8 == 0 {
		goto am
	}
	ej = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, au, b7)
	a = m.M
	k = ej
an:
	C = 143
	if k == 0 {
		c = C
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+56))
	if cb == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc == 0 {
		goto B
	}
	el = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	i = el
C:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
		goto ao
	}
	if 1073741823 < Y {
		goto D
	}
	cd = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ce + 1
ap:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cf
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	cg = m.Env.PyObject_VectorcallMethod(m, eq, f+8, int32(-2147483647), cf)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto m
	}
	aw = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		cj = aw
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci
aq:
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if cg == 0 {
		c = C
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aa = cg
	goto h
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		c = X
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		c = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	c = X
	goto b
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
as:
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aO + 1
at:
	cL = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	v = cL
	w = af
	goto ae
af:
	cP = m.Env.PyObject_GetAttr(m, ag, aP)
	a = m.M
	r = cP
	goto ag
au:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a5
	if L == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G25
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z != c4 {
		goto av
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = m.G25
	if bf != c5 {
		goto aw
	}
	es = *(*float64)(unsafe.Add(a, uint32(d)+8))
	et = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ne(es, et) != 0 {
		goto a
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bJ {
		bK = ar
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ + 1
	dY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = dY
ax:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aa = bK
	goto h
ah:
	cT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	cU = m.G1
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, cU+38654, f)
	a = m.M
	goto A
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	if J == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cQ
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	a5 = m.Env.PyObject_VectorcallMethod(m, cS, f+8, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if a5 != 0 {
		goto au
	}
	c = 152
	goto b
aj:
	Fn11617(m, l1, w, u, v)
	a = m.M
	c = 149
	goto b
az:
	dZ = m.G26
	if l == dZ {
		goto G
	}
	d0 = m.G14
	if l == d0 {
		goto G
	}
	d1 = m.G5
	if l != d1 {
		goto aA
	}
G:
	d2 = m.G26
	bO = base.B2i32(l == d2)
aB:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bO == 0 {
		goto f
	}
	d3 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[111])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bS == 0 {
		goto aC
	}
	d5 = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, as, bR)
	a = m.M
	n = d5
aD:
	if n != 0 {
		goto aE
	}
	c = 157
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bG + 1
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dV
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	l = m.Env.PyObject_VectorcallMethod(m, dX, f+8, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if l != 0 {
		goto az
	}
	c = 156
	goto b
J:
	if bF != 0 {
		goto c
	}
	goto a
aG:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dT-dU != 0 {
		goto a
	}
	goto c
d:
	if 0 <= s {
		bF = s
		goto J
	}
	c = 153
	goto b
u:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	s = ap
	goto d
e:
	q = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if q != 0 {
		goto aH
	}
	c = 153
	goto b
av:
	dd = m.G27
	if z != dd {
		goto aI
	}
	if d == b {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	de = m.G27
	if bj != de {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != ai {
		goto aK
	}
	A = int32(uint32(O) >> 3)
aL:
	if A == 0 {
		goto c
	}
	if A == 1 {
		goto aG
	}
	bo = A << 2
	bp = 8
	aj = A
	ak = b + bo + bp
	al = d + bo + bp
aM:
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	bq = df - dg
	if uint32(aj) < 2 {
		goto aN
	}
	br = -4
	if bq == 0 {
		aj = aj + -1
		ak = ak + br
		al = al + br
		goto aM
	}
aN:
	if bq != 0 {
		goto a
	}
	goto c
aw:
	c6 = m.G27
	if bf != c6 {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(ah) {
		goto aO
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ne(F, base.F64_convert_i32_s(c7*(1-ah&3))) != 0 {
		goto a
	}
	goto c
aO:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto a
	}
	bg = ah & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aP
	}
	if 1 < uint32(bg) {
		goto a
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aQ:
	o = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if o != 0 {
		goto aR
	}
	c = 153
	goto b
aP:
	if bg == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aQ
aR:
	c8 = m.G26
	if o == c8 {
		goto K
	}
	c9 = m.G14
	if o == c9 {
		goto K
	}
	da = m.G5
	if o != da {
		goto aS
	}
K:
	db = m.G26
	N = base.B2i32(o == db)
aT:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		s = N
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi == 0 {
		ap = N
		aq = o
		goto u
	}
	s = N
	goto d
aS:
	dc = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	N = dc
	goto aT
aI:
	do = m.G33
	if z != do {
		goto aU
	}
	if d == b {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dq = m.G33
	if dp != dq {
		goto e
	}
	dr = m.Env.PyUnicode_Equal(m, d, b)
	a = m.M
	bF = base.B2i32(dr != 0)
	goto J
aJ:
	dh = m.G25
	if bj != dh {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(am) {
		goto aV
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(G, base.F64_convert_i32_s(di*(1-am&3))) != 0 {
		goto a
	}
	goto c
aK:
	bk = 3
	bl = O & bk
	if bl != ai&bk {
		goto a
	}
	bm = 3
	bn = int32(uint32(O) >> (uint(bm) % 32))
	if base.B2i32(bn-int32(uint32(ai)>>(uint(bm)%32)) != 0)&base.B2i32(bl != 1) != 0 {
		goto a
	}
	A = bn
	goto aL
aV:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(G)<<1) {
		goto a
	}
	bs = am & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aW
	}
	if 1 < uint32(bs) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto a
	}
aX:
	p = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if p != 0 {
		goto aY
	}
	c = 153
	goto b
aW:
	if bs == 0 {
		goto a
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aX
aY:
	dj = m.G26
	if p == dj {
		goto L
	}
	dk = m.G14
	if p == dk {
		goto L
	}
	dl = m.G5
	if p != dl {
		goto aZ
	}
L:
	dm = m.G26
	P = base.B2i32(p == dm)
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		s = P
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu == 0 {
		ap = P
		aq = p
		goto u
	}
	s = P
	goto d
aZ:
	dn = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	P = dn
	goto a0
aU:
	ds = m.G42
	if z != ds {
		goto a1
	}
	if d == b {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G42
	if bv != dt {
		goto a2
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	du = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an != du {
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dv != dw {
		goto a
	}
	if an == 1 {
		goto c
	}
	bw = 16
	dx = m.Env.Memcmp(m, d+bw, b+bw, an)
	a = m.M
	if dx != 0 {
		goto a
	}
	goto c
a1:
	dD = m.G38
	if z != dD {
		goto e
	}
	if d == b {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = m.G38
	if by != dE {
		goto a3
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != dF {
		goto a
	}
	if Q == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dG != dH {
		goto a
	}
	if Q == 1 {
		goto c
	}
	dI = m.Env.Memcmp(m, bz, bA, Q)
	a = m.M
	if dI == 0 {
		goto c
	}
	goto a
a2:
	dy = m.G38
	if bv != dy {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != dz {
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dA != dB {
		goto a
	}
	if ao == 1 {
		goto c
	}
	dC = m.Env.Memcmp(m, d+16, bx, ao)
	a = m.M
	if dC != 0 {
		goto a
	}
	goto c
a3:
	dJ = m.G42
	if by != dJ {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != dK {
		goto a
	}
	if R == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	bC = b + 16
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dL != dM {
		goto a
	}
	if R == 1 {
		goto c
	}
	dN = m.Env.Memcmp(m, bB, bC, R)
	a = m.M
	if dN != 0 {
		goto a
	}
	goto c
aH:
	dO = m.G26
	if q == dO {
		goto M
	}
	dP = m.G14
	if q == dP {
		goto M
	}
	dQ = m.G5
	if q != dQ {
		goto a4
	}
M:
	dR = m.G26
	S = base.B2i32(q == dR)
a5:
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		s = S
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		s = S
		goto d
	}
	ap = S
	aq = q
	goto u
a4:
	dS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	S = dS
	goto a5
N:
	goto ar
aA:
	bN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto aB
	}
	W = l
	X = 156
	goto N
aC:
	d6 = m.Env.PyObject_GetAttr(m, as, bR)
	a = m.M
	n = d6
	goto aD
aE:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	if bV == 0 {
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		goto O
	}
	d7 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, n, at)
	a = m.M
	g = d7
P:
	if g != 0 {
		goto a6
	}
	W = n
	X = 157
	goto N
O:
	if bU == 0 {
		goto a7
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if d8 != 0 {
		d9 = Fn11622(m, n, at)
		a = m.M
		g = d9
		goto P
	}
a7:
	ea = Fn11623(m, n, at)
	a = m.M
	g = ea
	goto P
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = m.G11
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eb != ec {
		goto a8
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bZ <= U {
		goto R
	}
	if U <= bZ>>1 {
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U + 1
	ed = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ed+U<<2))) = B
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
a8:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	V = m.Env.PyObject_VectorcallMethod(m, eg, f+8, int32(-2147483646), int32(0))
	a = m.M
	if V != 0 {
		goto ba
	}
	D = g
	E = 157
	goto l
R:
	ee = m.Env.PyList_Append(m, g, B)
	a = m.M
	if 0 <= ee {
		goto g
	}
	D = g
	E = 157
	goto l
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto g
am:
	ek = m.Env.PyObject_GetAttr(m, au, b7)
	a = m.M
	k = ek
	goto an
B:
	if ca == 0 {
		goto bb
	}
	em = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if em != 0 {
		en = Fn11622(m, k, av)
		a = m.M
		i = en
		goto C
	}
bb:
	eo = Fn11623(m, k, av)
	a = m.M
	i = eo
	goto C
ao:
	if 1073741823 < Y {
		c = C
		goto b
	}
	cn = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		c = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = C
	goto b
}
