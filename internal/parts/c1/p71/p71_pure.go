//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p70"
	"unsafe"
)

func Fn935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, cN, b, cO, am, an, aO, cP, cQ, w, Y, cR, cS, cT, Z, aP int32
	var D, aQ, cU, ao, cV, E, aR, aa, cW, cX, cY, aS, aT, aU, cZ, c0 int32
	var c1, aV, k, c2, c3, ap, aq, aW, aX, aY, aZ, z, F, a0, a1, c4 int32
	var i, a2, a3, a4, a5, ab, c5, c6, c7, c8, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, c9, ar, da, G, bf, bg, db, dc, dd, bh, l, de, df int32
	var as, at, bi, bj, bk, bl, bm, A, H, bn, c, bo, bp, bq, br, u int32
	var bs, dg, au, dh, I, bt, bu, bv, di, dj, dk, av, dl, J, aw, bw int32
	var bx, dm, ax, dn, K, by, bz, bA, do, dp, dq, ay, dr, L, az, bB int32
	var bC, ds, aA, dt, N, bD, bE, du, dv, dw, bF, n, dx, dy, aB, aC int32
	var bG, bH, bI, bJ, B, bK, O, bL, h, bM, bN, bO, bP, bQ, dz, dA int32
	var bR, bS, bT, bU, aD, ac, dB, bV, dC, aE, ad, ae, af, bW, ag, d int32
	var P, x, o, dD, dE, bX, dF, aF, bY, aG, bZ, b0, aH, aI, b1, b2 int32
	var dG, dH, dI, b3, b4, b5, v, b6, b7, b8, dJ, aJ, dK, Q, b9, ca int32
	var dL, dM, dN, cb, p, dO, dP, aK, aL, cc, cd, ce, cf, R, cg, C int32
	var ch, dQ, j, ci, cj, ck, cl, dR, dS, dT, dU, cm, cn, co, cp, dV int32
	var cq, dW, cr, dX, cs, dY, dZ, y, ct, cu, cv, aM, cw, cx, cy, cz int32
	var ah, ai, S, aj, ak, cA, cB, T, U, V, W, cC, cD, cE, e, f int32
	var g, cF, q, r, s, cG, cH, cI, cJ, t, al, cK, cL, cM, X int32
	var d0 int64
	_, _ = cT, cY
	aN = 0
	cN = m.G0
	b = cN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	cO = m.G1
	d0 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	if l3 == aN {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 42284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 95378
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aa+94797, b)
	a = m.M
b:
	cM = m.G1
	Fn814(m, cM+42261, 134, cM+3294)
	a = m.M
	X = 0
g:
	m.G0 = b + 80
	return X
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		X = t
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		X = t
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		X = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = t
	goto g
d:
	if q == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if r == 0 {
		t = s
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		t = s
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = s
	goto c
a:
	cF = m.G1
	Fn814(m, cF+42261, g, cF+3294)
	a = m.M
	q = e
	r = f
	s = 0
	goto d
y:
	e = 0
	f = cE
	g = 135
	goto a
z:
	cE = 0
	goto y
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c3 = m.G21
	if c2 == c3 {
		goto ad
	}
	z = 0
	F = k
	a0 = b + 68
	a1 = -2147483646
ae:
	c4 = m.G35
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	i = Fn811(m, F, a0, a1)
	a = m.M
	if z == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	ab = 0
	if i == ab {
		cE = ab
		goto y
	}
	c5 = m.G12
	if i == c5 {
		goto B
	}
	c6 = m.G11
	if i == c6 {
		goto B
	}
	c7 = m.G5
	if i != c7 {
		goto af
	}
B:
	c8 = m.G12
	a8 = base.B2i32(i == c8)
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if a8 == 0 {
		goto ah
	}
	bb = m.G12
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		t = bb
		goto c
	}
	bd = m.G12
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	t = bd
	goto c
ai:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aj
	}
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, aU, c0)
	a = m.M
	if c1 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aV = Fn817(m, ao)
	a = m.M
	if aV == 0 {
		goto z
	}
	k = aV
	goto j
ak:
	if w == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
l:
	aQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	ao = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2])))
	cV = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ao, cV)
	a = m.M
	if E == 0 {
		goto ai
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		k = E
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aR + 1
	k = E
	goto j
w:
	if l2 != 1 {
		goto ac
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	D = Z
	goto l
x:
	cP = m.G1
	cQ = Fn915(m, l3, l1+l2<<2, b+64, b+60, l2, am, cP+42284)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cQ < 0 {
		goto ak
	}
	if l2 != 0 {
		D = w
		goto l
	}
	if w != 0 {
		D = w
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 42284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 95378
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, Y+94797, b+32)
	a = m.M
	goto b
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto x
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
an:
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	z = aq
	F = ap
	a0 = b + 64
	a1 = 3
	goto ae
m:
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cC {
		e = T
		f = U
		g = V
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cD
	if cD != 0 {
		e = T
		f = U
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	e = T
	f = U
	g = V
	goto a
n:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if ak == 0 {
		e = ah
		f = ai
		g = aj
		goto a
	}
	T = ah
	U = ai
	V = aj
	W = ak
	goto m
F:
	ah = cw
	ai = cx
	S = cy
	aj = cz
	ak = 0
	goto n
af:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a6 <= a7 {
		a8 = a7
		goto ag
	}
	cw = a6
	cx = 0
	cy = i
	cz = 135
	goto F
ah:
	be = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[3])))
	da = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ar, da)
	a = m.M
	if G == 0 {
		goto ap
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		l = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	l = G
G:
	de = *(*int32)(unsafe.Add(a, uint32(l)+4))
	df = m.G21
	if de == df {
		goto aq
	}
	bm = b + 68
	A = 0
	H = l
	bn = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	c = Fn811(m, H, bm, bn)
	a = m.M
	if A == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	u = 0
	if c == u {
		aM = u
		goto p
	}
	bs = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, au, dh)
	a = m.M
	if I == 0 {
		goto as
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if bt < 1073741824 {
		goto at
	}
	if c != I {
		goto q
	}
f:
	bC = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[5])))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aA, dt)
	a = m.M
	if N == 0 {
		goto au
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		n = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	n = N
I:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G21
	if dx == dy {
		goto av
	}
	B = 0
	bK = b + 68
	O = n
	bL = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	h = Fn811(m, O, bK, bL)
	a = m.M
	if B == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if h != 0 {
		goto ax
	}
	e = c
	f = 0
	g = 139
	goto a
p:
	e = 0
	f = aM
	g = 137
	goto a
ap:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto ay
	}
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bg, dc)
	a = m.M
	if dd == 0 {
		aM = ab
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bh = Fn817(m, ar)
	a = m.M
	if bh == 0 {
		aM = ab
		goto p
	}
	l = bh
	goto G
aq:
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bi + 1
az:
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	bm = b + 64
	A = at
	H = as
	bn = 2
	goto ar
s:
	T = c
	U = v
	V = 140
	W = d
	goto m
e:
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		q = c
		r = y
		s = ct
		goto d
	}
	cv = m.G11
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu + 1
	q = c
	r = y
	s = cv
	goto d
q:
	bx = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6])))
	dn = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ax, dn)
	a = m.M
	if K == 0 {
		goto aB
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if by < 1073741824 {
		goto aC
	}
	if c == K {
		goto f
	}
	y = 0
	goto e
L:
	if 1073741823 < aw {
		goto M
	}
	bw = aw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	if c == J {
		goto f
	}
	goto q
as:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto N
	}
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bv, dj)
	a = m.M
	if dk != 0 {
		goto aD
	}
	e = c
	f = u
	g = 138
	goto a
at:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	J = I
	aw = bu
	goto L
N:
	av = Fn817(m, au)
	a = m.M
	if av != 0 {
		goto aE
	}
	e = c
	f = u
	g = 138
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aE:
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	J = av
	aw = dl
	goto L
M:
	if c == J {
		goto f
	}
	goto q
O:
	if 1073741823 < az {
		goto P
	}
	bB = az + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	if c == L {
		goto f
	}
	y = 0
	goto e
aB:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto Q
	}
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bA, dp)
	a = m.M
	if dq != 0 {
		goto aF
	}
	e = c
	f = u
	g = 138
	goto a
aC:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	L = K
	az = bz
	goto O
Q:
	ay = Fn817(m, ax)
	a = m.M
	if ay != 0 {
		goto aG
	}
	e = c
	f = u
	g = 138
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aG:
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	L = ay
	az = dr
	goto O
P:
	if c == L {
		goto f
	}
	y = 0
	goto e
au:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto R
	}
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bE, dv)
	a = m.M
	if dw != 0 {
		goto aH
	}
	e = c
	f = u
	g = 139
	goto a
R:
	bF = Fn817(m, aA)
	a = m.M
	if bF != 0 {
		n = bF
		goto I
	}
	e = c
	f = u
	g = 139
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
av:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bG + 1
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bH {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH + 1
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	B = aC
	bK = b + 64
	O = aB
	bL = 2
	goto aw
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dz = m.G30
	if bQ == dz {
		goto aK
	}
	dA = m.G31
	if bQ != dA {
		goto aL
	}
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if bR <= 1073741823 {
		goto aM
	}
	ag = 0
	d = h
	P = 0
t:
	x = ag
	o = 0
aN:
	if P != 0 {
		goto aO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = m.G30
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dD != dE {
		goto aP
	}
	if bX <= x {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(dF+x<<2)))
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bY < 1073741824 {
		b0 = bY
		aH = aF
		goto T
	}
	aI = aF
U:
	b5 = x + 1
	v = aI
aQ:
	if o == 0 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	b8 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[2])))
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aJ, dK)
	a = m.M
	if Q == 0 {
		goto aR
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		p = Q
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9 + 1
	p = Q
V:
	dO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dP = m.G21
	if dO == dP {
		goto aS
	}
	R = p
	cg = -2147483646
	C = 0
	ch = b + 68
aT:
	dQ = m.G35
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	j = Fn811(m, R, ch, cg)
	a = m.M
	if C == 0 {
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto W
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if j == 0 {
		goto s
	}
	dR = m.G12
	if j == dR {
		goto X
	}
	dS = m.G11
	if j == dS {
		goto X
	}
	dT = m.G5
	if j != dT {
		goto aU
	}
X:
	dU = m.G12
	cn = base.B2i32(j == dU)
aV:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	if cn == 0 {
		x = b5
		o = v
		goto aN
	}
	dV = m.G12
	cq = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < cq {
		goto aW
	}
	dW = m.G12
	*(*int32)(unsafe.Add(a, uint32(dW))) = cq + 1
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	dX = m.G12
	if cr <= 1073741823 {
		goto aX
	}
	q = c
	r = v
	s = dX
	goto d
Z:
	if 1073741823 < aE {
		ag = ad
		d = ae
		P = af
		goto t
	}
	bW = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		ag = ad
		d = ae
		P = af
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ag = ad
	d = ae
	P = af
	goto t
aL:
	bU = 139
	aD = 0
	ac = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ac == aD {
		cw = c
		cx = aD
		cy = h
		cz = bU
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+112))
	if bV == 0 {
		ah = c
		ai = aD
		S = h
		aj = bU
		ak = ac
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = dC
	ad = -1
	ae = ac
	af = bV
	goto Z
aM:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	bT = 0
	aE = bS
	ad = bT
	ae = h
	af = bT
	goto Z
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		y = o
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		y = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = o
	goto e
aO:
	b1 = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b1 != 0 {
		b5 = x
		v = b1
		goto aQ
	}
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto h
	}
	dG = m.G25
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = Fn838(m, b2, dH)
	a = m.M
	if dI != 0 {
		goto aY
	}
	T = c
	U = o
	V = 139
	W = d
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(aH))) = b0 + 1
	aI = aH
	goto U
aP:
	if bX <= x {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bZ {
		aI = aG
		goto U
	}
	b0 = bZ
	aH = aG
	goto T
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aR:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aZ
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, ca, dM)
	a = m.M
	if dN == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cb = Fn817(m, aJ)
	a = m.M
	if cb == 0 {
		goto s
	}
	p = cb
	goto V
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cc {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cc + 1
a0:
	cd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cd {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cd + 1
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	R = aK
	cg = 3
	C = aL
	ch = b + 64
	goto aT
aU:
	cm = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cm {
		cn = cm
		goto aV
	}
	ah = c
	ai = v
	S = j
	aj = 140
	ak = d
	goto n
aX:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	dY = m.G12
	if cs != 0 {
		q = c
		r = v
		s = dY
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dZ = m.G12
	q = c
	r = v
	s = dZ
	goto d
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, ck, b, cl, ag, ah, aC, cm, cn, v, F, co, cp, cq, G, aD int32
	var c, aE, cr, aF, cs, aG, ct, H, cu, cv, cw, aH, aI, cx, k, z int32
	var aJ, cy, cz, cA, cB, aK, aL, aM, aN, aO, cC, aP, cD, aQ, cE, cF int32
	var l, cG, cH, cI, cJ, aR, aS, aT, aU, aV, cK, aW, cL, aX, cM, cN int32
	var n, cO, cP, cQ, cR, aY, aZ, a0, a1, a2, cS, a3, cT, a4, cU, cV int32
	var o, a5, cW, cX, cY, cZ, a6, a7, a8, a9, ba, c0, bb, c1, bc, c2 int32
	var c3, d, ai, aj, c4, bd, be, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, I, dg, ak, J, bf, r, dh, di, bg, bh, bi, dj, al, bj int32
	var dk, dl, dm, dn, bk, do, bl, dp, dq, e, w, am, dr, bm, bn, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, K, dD, an, L, bo, f int32
	var dE, bp, dF, bq, dG, dH, g, br, bs, bt, ao, dI, bu, bv, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, N, bw, dU, ap, O, bx, j int32
	var dV, by, dW, bz, dX, dY, h, aq, dZ, bA, bB, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, P, eb, Q, ar, bC, q, as, ec, ed, ee int32
	var bD, ef, eg, eh, bE, at, au, av, aw, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, ei, bN, ej, bO, ek, el, p, bP, em, en, eo, ep, bQ, bR, bS int32
	var bT, bU, eq, bV, er, bW, es, et, i, R, ax, eu, bX, bY, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, S, eG, ay, T, bZ, s, eH int32
	var eI, A, b0, b1, b2, b3, b4, az, b5, b6, aA, b7, b8, U, V, b9 int32
	var eJ, B, C, D, ca, t, cb, cc, cd, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, ce, eK, x, y, cf, cg, u, af, ch, ci, cj, E int32
	var eL int64
	_, _ = cq, cw
	aB = 0
	ck = m.G0
	b = ck - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	cl = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eL
	if l3 == aB {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 6117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 95378
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, H+94797, b)
	a = m.M
b:
	cj = m.G1
	Fn2452(m, cj+6078, 193, cj+1773)
	a = m.M
	E = 0
d:
	m.G0 = b + 96
	return E
s:
	z = 194
	aJ = 0
	if k == aJ {
		t = z
		goto a
	}
	cy = m.G12
	if k == cy {
		goto t
	}
	cz = m.G11
	if k == cz {
		goto t
	}
	cA = m.G5
	if k != cA {
		goto Y
	}
t:
	cB = m.G12
	aM = base.B2i32(k == cB)
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if aM == 0 {
		goto v
	}
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[10])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto aa
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	l = cE
ab:
	if l == 0 {
		t = z
		goto a
	}
	cG = m.G12
	if l == cG {
		goto w
	}
	cH = m.G11
	if l == cH {
		goto w
	}
	cI = m.G5
	if l != cI {
		goto ac
	}
w:
	cJ = m.G12
	aT = base.B2i32(l == cJ)
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if aT == 0 {
		goto v
	}
	cK = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[11])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aX == 0 {
		goto ae
	}
	cM = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	n = cM
af:
	if n == 0 {
		t = z
		goto a
	}
	cO = m.G12
	if n == cO {
		goto y
	}
	cP = m.G11
	if n == cP {
		goto y
	}
	cQ = m.G5
	if n != cQ {
		goto ag
	}
y:
	cR = m.G12
	a0 = base.B2i32(n == cR)
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if a0 != 0 {
		goto ai
	}
v:
	cS = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[9])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a4 == 0 {
		goto aj
	}
	cU = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	o = cU
ak:
	a5 = 195
	if o == 0 {
		t = a5
		goto a
	}
	cW = m.G12
	if o == cW {
		goto A
	}
	cX = m.G11
	if o == cX {
		goto A
	}
	cY = m.G5
	if o != cY {
		goto al
	}
A:
	cZ = m.G12
	a8 = base.B2i32(o == cZ)
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if a8 == 0 {
		goto an
	}
	c0 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[9])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bc == 0 {
		goto ao
	}
	c2 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	d = c2
ap:
	ai = 196
	if d == 0 {
		t = ai
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G20
	if aj != c4 {
		goto aq
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd <= 1073741823 {
		goto ar
	}
	r = d
i:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[12])))
	bg = m.Env.PyUnicode_Concat(m, di, r)
	a = m.M
	if bg == 0 {
		br = r
		bs = ai
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	b9 = bg
as:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = b9
	y = eJ
j:
	if y == 0 {
		u = x
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cf {
		u = x
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cg
	if cg != 0 {
		u = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = x
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		E = u
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ch {
		E = u
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	E = u
	goto d
at:
	cx = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	k = cx
	goto s
au:
	if v == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
k:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	cr = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[8])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aG == aE {
		goto at
	}
	ct = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	k = ct
	goto s
q:
	if l2 != 1 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	c = G
	goto k
r:
	cm = m.G1
	cn = Fn2492(m, l3, l1+l2<<2, b+64, b+60, l2, ag, cm+6117)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn < 0 {
		goto au
	}
	if l2 != 0 {
		c = v
		goto k
	}
	if v != 0 {
		c = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 6117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 95378
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, F+94797, b+32)
	a = m.M
	goto b
W:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	goto r
f:
	Fn2434(m, aa)
	a = m.M
	Fn2434(m, ac)
	a = m.M
	Fn2434(m, ae)
	a = m.M
	Fn2434(m, ab)
	a = m.M
	ce = m.G1
	Fn2452(m, ce+6078, ad, ce+1773)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = aJ
	y = eK
	goto j
g:
	aa = 0
	ab = W
	ac = X
	ad = Y
	ae = Z
	goto f
E:
	cd = 0
	W = cb
	X = cd
	Y = cc
	Z = cd
	goto g
a:
	cb = 0
	cc = t
	goto E
c:
	ca = 0
	aa = B
	ab = C
	ac = ca
	ad = D
	ae = ca
	goto f
Y:
	aK = 0
	aL = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aL < aK {
		B = k
		C = aK
		D = z
		goto c
	}
	aM = aL
	goto Z
h:
	B = U
	C = 0
	D = V
	goto c
ax:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dI = m.G20
	if ao != dI {
		goto ay
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if bu <= 1073741823 {
		goto az
	}
	j = g
l:
	dV = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[11])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bz == 0 {
		goto aA
	}
	dX = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	h = dX
aB:
	if h != 0 {
		goto aC
	}
	W = 0
	X = f
	Y = w
	Z = j
	goto g
C:
	bt = 0
	W = bt
	X = br
	Y = bs
	Z = bt
	goto g
ai:
	dn = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[8])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bl == 0 {
		goto aD
	}
	dp = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	e = dp
aE:
	w = 199
	if e == 0 {
		t = w
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dr = m.G20
	if am != dr {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm <= 1073741823 {
		goto aG
	}
	f = e
m:
	dE = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[10])))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bq == 0 {
		goto aH
	}
	dG = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	g = dG
aI:
	if g != 0 {
		goto ax
	}
	br = f
	bs = w
	goto C
aa:
	cF = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	l = cF
	goto ab
ac:
	aR = 0
	aS = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if aS < aR {
		B = l
		C = aR
		D = z
		goto c
	}
	aT = aS
	goto ad
ae:
	cN = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	n = cN
	goto af
ag:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if aZ < aY {
		B = n
		C = aY
		D = z
		goto c
	}
	a0 = aZ
	goto ah
aj:
	cV = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	o = cV
	goto ak
al:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if a7 < a6 {
		B = o
		C = a6
		D = a5
		goto c
	}
	a8 = a7
	goto am
an:
	dj = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[13])))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		b9 = al
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[13])))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = dl
	y = dm
	goto j
ao:
	c3 = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	d = c3
	goto ap
F:
	if 1073741823 < ak {
		r = J
		goto i
	}
	bf = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		r = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = J
	goto i
aq:
	c5 = m.G34
	if aj != c5 {
		goto aJ
	}
	c6 = m.G34
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+44))
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	I = c8
G:
	if I == 0 {
		U = d
		V = ai
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = dg
	J = I
	goto F
ar:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	ak = be
	J = d
	goto F
aJ:
	c9 = m.G33
	if aj == c9 {
		da = m.G33
		db = *(*int32)(unsafe.Add(a, uint32(da)+44))
		dc = m.T0[db].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		I = dc
		goto G
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[14])))
	df = m.Env.PyObject_Format(m, d, de)
	a = m.M
	I = df
	goto G
aD:
	dq = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	e = dq
	goto aE
H:
	if 1073741823 < an {
		f = L
		goto m
	}
	bo = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		f = L
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = L
	goto m
aF:
	ds = m.G34
	if am != ds {
		goto aK
	}
	dt = m.G34
	du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = dv
I:
	if K == 0 {
		U = e
		V = w
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	an = dD
	L = K
	goto H
aG:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	an = bn
	L = e
	goto H
aK:
	dw = m.G33
	if am == dw {
		dx = m.G33
		dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
		dz = m.T0[dy].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		K = dz
		goto I
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[14])))
	dC = m.Env.PyObject_Format(m, e, dB)
	a = m.M
	K = dC
	goto I
aH:
	dH = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	g = dH
	goto aI
J:
	if 1073741823 < ap {
		j = O
		goto l
	}
	bx = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		j = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = O
	goto l
ay:
	dJ = m.G34
	if ao != dJ {
		goto aL
	}
	dK = m.G34
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+44))
	dM = m.T0[dL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	N = dM
K:
	if N != 0 {
		goto aM
	}
	bw = 0
	aa = g
	ab = bw
	ac = f
	ad = w
	ae = bw
	goto f
az:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	ap = bv
	O = g
	goto J
aL:
	dN = m.G33
	if ao == dN {
		dO = m.G33
		dP = *(*int32)(unsafe.Add(a, uint32(dO)+44))
		dQ = m.T0[dP].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		N = dQ
		goto K
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[14])))
	dT = m.Env.PyObject_Format(m, g, dS)
	a = m.M
	N = dT
	goto K
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = dU
	O = N
	goto J
aA:
	dY = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	h = dY
	goto aB
aC:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dZ = m.G20
	if aq != dZ {
		goto aN
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if bA <= 1073741823 {
		goto aO
	}
	q = h
n:
	as = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ef = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = 25
	au = 31
	av = 2
	aw = 7
	bF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bG = Fn2501(m, b+64, 6, ef+eg+eh+22, bE<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(bE)>>(uint(av)%32))&aw|(bD<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(bD)>>(uint(av)%32))&aw)|(bF<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(bF)>>(uint(av)%32))&aw))
	a = m.M
	if bG == 0 {
		W = q
		X = f
		Y = w
		Z = j
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bG
	ei = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[9])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bO == 0 {
		goto aP
	}
	ek = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	p = ek
aQ:
	bP = 200
	if p == 0 {
		t = bP
		goto a
	}
	em = m.G12
	if p == em {
		goto O
	}
	en = m.G11
	if p == en {
		goto O
	}
	eo = m.G5
	if p != eo {
		goto aR
	}
O:
	ep = m.G12
	bS = base.B2i32(p == ep)
aS:
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	if bS == 0 {
		goto o
	}
	eq = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[9])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bW == 0 {
		goto aT
	}
	es = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	i = es
aU:
	R = 201
	if i == 0 {
		t = R
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eu = m.G20
	if ax != eu {
		goto aV
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if bX <= 1073741823 {
		goto aW
	}
	s = i
p:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[18])))
	A = m.Env.PyUnicode_Concat(m, eI, s)
	a = m.M
	if A == 0 {
		cb = s
		cc = R
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	b2 = Fn2502(m, b+92, A)
	a = m.M
	if b2 == 0 {
		U = A
		V = R
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b7 {
		u = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = b8
	y = b8
	goto j
S:
	if 1073741823 < ar {
		q = Q
		goto n
	}
	bC = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		q = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = Q
	goto n
aN:
	d0 = m.G34
	if aq != d0 {
		goto aX
	}
	d1 = m.G34
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+44))
	d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	P = d3
T:
	if P != 0 {
		goto aY
	}
	aa = h
	ab = 0
	ac = f
	ad = w
	ae = j
	goto f
aO:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	Q = h
	ar = bB
	goto S
aX:
	d4 = m.G33
	if aq == d4 {
		d5 = m.G33
		d6 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
		d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		P = d7
		goto T
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[14])))
	ea = m.Env.PyObject_Format(m, h, d9)
	a = m.M
	P = ea
	goto T
aY:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = P
	ar = eb
	goto S
aP:
	el = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	p = el
	goto aQ
aR:
	bQ = 0
	bR = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bR < bQ {
		B = p
		C = bQ
		D = bP
		goto c
	}
	bS = bR
	goto aS
aT:
	et = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	i = et
	goto aU
U:
	if 1073741823 < ay {
		s = T
		goto p
	}
	bZ = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		s = T
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = T
	goto p
aV:
	ev = m.G34
	if ax != ev {
		goto aZ
	}
	ew = m.G34
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+44))
	ey = m.T0[ex].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = ey
V:
	if S == 0 {
		U = i
		V = R
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = eG
	T = S
	goto U
aW:
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	ay = bY
	T = i
	goto U
aZ:
	ez = m.G33
	if ax == ez {
		eA = m.G33
		eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
		eC = m.T0[eB].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		S = eC
		goto V
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[14])))
	eF = m.Env.PyObject_Format(m, i, eE)
	a = m.M
	S = eF
	goto V
}
func Fn2525(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, h, cl, am, cm, cn, co, an, ao, I, S, ap, aq, ar, as, at int32
	var au, T, cp, cq, cr, cs, U, av, V, aw, ct, ax, W, cu, ay, cv int32
	var az, aA, aB, aC, X, aD, aE, Y, J, Z, aa, aF, cw, aG, aH, K int32
	var cx, L, cy, aI, aJ, aK, aL, aM, ab, N, cz, aN, ac, cA, cB, cC int32
	var aO, cD, aP, D, aQ, aR, aS, aT, cE, cF, ad, cG, cH, cI, aU, aV int32
	var aW, aX, aY, aZ, a0, cJ, cK, cL, cM, cN, ae, cO, cP, cQ, cR, af int32
	var cS, cT, a1, cU, cV, o, ag, cW, cX, cY, cZ, a2, c0, a3, c1, t int32
	var a4, c2, a5, w, a6, c3, c4, c5, a7, a8, a9, ba, O, c6, c7, bb int32
	var c8, j, P, bc, bd, be, q, bf, x, bg, c9, da, db, bh, bi, y int32
	var bj, dc, dd, de, bk, bl, z, bm, df, dg, dh, bn, bo, A, bp, di int32
	var dj, dk, bq, br, bs, bt, bu, dl, dm, b, B, l, bv, bw, dn, do int32
	var dp, bx, by, dq, dr, ds, bz, bA, dt, du, dv, ah, E, dw, dx, dy int32
	var dz, n, dA, dB, ai, bB, F, dC, dD, dE, bC, dF, dG, bD, bE, bF int32
	var bG, u, k, bH, bI, dH, dI, dJ, bJ, bK, dK, dL, dM, bL, bM, dN int32
	var dO, dP, aj, bN, dQ, dR, dS, G, dT, dU, dV, dW, p, dX, H, dY int32
	var dZ, d0, bO, d1, d2, bP, bQ, bR, bS, bT, bU, d3, d4, v, d5, bV int32
	var bW, d6, d7, d8, bX, bY, bZ, b0, C, b1, b2, d9, ea, eb, b3, b4 int32
	var r, s, b5, b6, b7, c, d, i, e, b8, b9, ca, cb, Q, cc, cd int32
	var ce, f, g, ec, cf, ed, ee, ak, cg, R, ef, ch, ci, eg, eh, ei int32
	var ej, ek, el, cj, al int32
	var em int64
	_, _, _, _ = ct, dA, dX, d5
	ck = m.G0
	h = ck - 256
	m.G0 = h
	cl = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[19])))
	if am == 0 {
		goto y
	}
	if am != l0 {
		goto z
	}
	al = 0
i:
	m.G0 = h + 256
	return al
y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < an {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = an + 1
A:
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[19]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20]))) = I
	S = 0
	if I != 0 {
		goto B
	}
	f = S
	g = 1
a:
	ec = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[19])))
	if cf == 0 {
		goto C
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[20])))
	if f^1|base.B2i32(ee == 0) != 0 {
		R = cf
		goto D
	}
	ak = m.G1
	Fn2536(m, ak+48018, g, ak+2912)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[19])))
	if cg == 0 {
		goto d
	}
	R = cg
D:
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[19]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
d:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[19])))
	if el != 0 {
		goto E
	}
	cj = -1
F:
	al = cj
	goto i
z:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+92409)
	a = m.M
	al = -1
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ap {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap + 1
G:
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21]))) = ar
	if ar == 0 {
		f = S
		g = 1
		goto a
	}
	as = m.G1
	at = m.Env.PyImport_AddModuleRef(m, as+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[22]))) = at
	if at == 0 {
		f = S
		g = 1
		goto a
	}
	au = 0
	T = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	cq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[21])))
	cr = m.Env.PyObject_SetAttrString(m, cp, T+76223, cq)
	a = m.M
	if !(au <= cr) {
		f = au
		g = 1
		goto a
	}
	cs = m.G7
	U = *(*int32)(unsafe.Add(a, uint32(cs)))
	if U&-65536 == 51314688 {
		goto H
	}
	av = 16
	*(*int32)(unsafe.Add(a, uint32(h+32))) = int32(uint32(U) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+36))) = int32(uint32(U)>>(uint(av)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 64424509443
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V + 48023
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V + 49329
	aw = h + 48
	ct = m.Env.PyOS_snprintf(m, aw, int32(200), V+66380, h+av)
	a = m.M
	ax = 1
	W = 0
	cu = m.Env.PyErr_WarnEx(m, W, aw, ax)
	a = m.M
	if cu < W {
		f = W
		g = ax
		goto a
	}
H:
	ay = 0
	cv = m.G1
	az = m.Env.PyTuple_New(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[23]))) = az
	if az == 0 {
		f = ay
		g = 1
		goto a
	}
	aA = 0
	aB = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, aB+95378, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[24]))) = aC
	if aC == 0 {
		f = aA
		g = 1
		goto a
	}
	X = 0
	aD = m.G1
	aE = m.Env.PyUnicode_FromStringAndSize(m, aD+95378, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[25]))) = aE
	if aE == X {
		f = X
		g = 1
		goto a
	}
	Y = 0
	J = Y
	Z = Y
	aa = Y
I:
	aF = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aF+160992+J))))
	aG = cw & 63
	aH = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aF+161216+Z, aG, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = K
	if K == aH {
		L = K
		goto j
	}
	if uint32(aa) < 7 {
		L = K
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, h+48)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(h)+48))
	L = cx
j:
	if L != 0 {
		goto J
	}
	f = 0
	g = 1
	goto a
K:
	aK = m.G1
	aL = aK + 161216 + aI
	aM = m.Env.PyBytes_FromStringAndSize(m, aL, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[26]))) = aM
	ab = 1
	N = 0
	if aM == N {
		f = N
		g = ab
		goto a
	}
	cz = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, aL+27, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[27]))) = aN
	if aN == 0 {
		f = N
		g = ab
		goto a
	}
	ac = 108
L:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA+833652+ac)))
	cC = m.Env.PyObject_Hash(m, cB)
	a = m.M
	if cC == -1 {
		f = N
		g = ab
		goto a
	}
	aO = ac + 4
	if aO != 340 {
		ac = aO
		goto L
	}
	cD = m.G8
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	aP = 1
	D = m.Env.PyTuple_Pack(m, aP, h)
	a = m.M
	if D == 0 {
		goto M
	}
	aQ = m.G1
	aR = Fn2526(m, 0, aQ+670720, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[28]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		ad = aR
		goto N
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[28])))
	ad = cF
N:
	if ad != 0 {
		aU = ad
		goto k
	}
M:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto P
	}
	f = aP
	g = 1
	goto a
J:
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+833652+J+108))) = L
	aI = Z + aG
	aJ = aa + 1
	if aJ != 56 {
		J = J + 4
		Z = aI
		aa = aJ
		goto I
	}
	goto K
k:
	aV = m.G1
	aW = 0
	aX = Fn2526(m, aU, aV+670808, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[29]))) = aX
	if aX == aW {
		goto Q
	}
	aY = m.G1
	aZ = 0
	a0 = Fn2526(m, aZ, aY+670828, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[30]))) = a0
	if a0 != 0 {
		goto R
	}
Q:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		goto c
	}
R:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK != 0 {
		goto c
	}
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL != 0 {
		goto c
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[31])))
	if cN == 0 {
		goto S
	}
	ae = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	cR = m.Env.PyObject_SetAttr(m, cO, cP, cQ)
	a = m.M
	if cR < 0 {
		goto c
	}
S:
	af = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if af == 0 {
		goto c
	}
	cS = m.G1
	cT = m.Env.PyDict_GetItemString(m, af, cS+48023)
	a = m.M
	if cT != 0 {
		goto T
	}
	a1 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[19])))
	cV = m.Env.PyDict_SetItemString(m, af, a1+48023, cU)
	a = m.M
	if cV < 0 {
		goto c
	}
T:
	o = m.G1
	ag = m.G9
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35]))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36]))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))) = o + 833980
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38]))) = o + 833932
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))) = o + 833924
	cW = Fn2527(m)
	a = m.M
	if cW < 0 {
		goto c
	}
	cX = Fn2528(m)
	a = m.M
	if cX < 0 {
		goto c
	}
	cY = Fn2529(m)
	a = m.M
	if cY < 0 {
		goto c
	}
	cZ = Fn2530(m)
	a = m.M
	if cZ < 0 {
		goto c
	}
	a2 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c0
	a3 = 1
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
	t = Fn2531(m, c1, h+48, a3)
	a = m.M
	if t != 0 {
		goto U
	}
	f = a3
	g = 1
	goto a
P:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[28])))
	aU = cI
	goto k
c:
	ce = 1
	f = ce
	g = ce
	goto a
U:
	a4 = 1
	c2 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[40])))
	w = Fn2532(m, t, a5)
	a = m.M
	if w == 0 {
		r = a4
		s = t
		goto e
	}
	a6 = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[20])))
	c5 = m.Env.PyDict_SetItem(m, c4, a5, w)
	a = m.M
	if c5 < a6 {
		c = w
		d = a4
		i = t
		e = a6
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	O = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = c7
	em = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = em
	bb = 1
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	j = Fn2531(m, c8, h+48, 4)
	a = m.M
	if j != 0 {
		goto V
	}
	f = bb
	g = 3
	goto a
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if c == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto f
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	Q = 1
	if e == 0 {
		f = Q
		g = d
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		f = Q
		g = d
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		f = Q
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = Q
	g = d
	goto a
o:
	c = 0
	d = b5
	i = b6
	e = b7
	goto b
e:
	b5 = r
	b6 = s
	b7 = 0
	goto o
V:
	P = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	be = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	q = 3
	bf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	x = Fn2532(m, j, bf)
	a = m.M
	if x == 0 {
		r = q
		s = j
		goto e
	}
	bg = 0
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[20])))
	db = m.Env.PyDict_SetItem(m, da, bf, x)
	a = m.M
	if db < bg {
		c = x
		d = q
		i = j
		e = bg
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = Fn2532(m, j, be)
	a = m.M
	if y == 0 {
		r = q
		s = j
		goto e
	}
	bj = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[20])))
	de = m.Env.PyDict_SetItem(m, dd, be, y)
	a = m.M
	if de < bj {
		c = y
		d = q
		i = j
		e = bj
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = Fn2532(m, j, bd)
	a = m.M
	if z == 0 {
		r = q
		s = j
		goto e
	}
	bm = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[20])))
	dh = m.Env.PyDict_SetItem(m, dg, bd, z)
	a = m.M
	if dh < bm {
		c = z
		d = q
		i = j
		e = bm
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = Fn2532(m, j, bc)
	a = m.M
	if A == 0 {
		r = q
		s = j
		goto e
	}
	bp = 0
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[20])))
	dk = m.Env.PyDict_SetItem(m, dj, bc, A)
	a = m.M
	if dk < bp {
		c = A
		d = q
		i = j
		e = bp
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bu = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[47])))
	dm = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[48])))
	b = Fn2533(m, dl, dm)
	a = m.M
	if b == 0 {
		f = bb
		g = 8
		goto a
	}
	B = 9
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		r = B
		s = b
		goto e
	}
	bv = 0
	bw = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[49])))
	do = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[42])))
	dp = m.Env.PyDict_SetItem(m, l, dn, do)
	a = m.M
	if dp < bv {
		c = l
		d = B
		i = b
		e = bv
		goto b
	}
	bx = 0
	by = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[50])))
	dr = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[51])))
	ds = m.Env.PyDict_SetItem(m, l, dq, dr)
	a = m.M
	if ds < bx {
		c = l
		d = B
		i = b
		e = bx
		goto b
	}
	bz = 0
	bA = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[52])))
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[53])))
	dv = m.Env.PyDict_SetItem(m, l, dt, du)
	a = m.M
	if dv < bz {
		c = l
		d = B
		i = b
		e = bz
		goto b
	}
	ah = 0
	E = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	n = Fn2534(m, E+670688, ah, dw, dx, dy, dz)
	a = m.M
	if n == ah {
		c = l
		d = B
		i = b
		e = ah
		goto b
	}
	dA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dB = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ai
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB + 1
W:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = F + 1
	if F == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dD = m.G9
	dE = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[57])))
	if dC != dD {
		goto X
	}
	dF = m.Env.PyDict_SetItem(m, b, bC, n)
	a = m.M
	bD = dF
Y:
	bE = 0
	if bE <= bD {
		goto Z
	}
	c = bE
	d = B
	i = b
	e = n
	goto b
X:
	dG = m.Env.PyObject_SetItem(m, b, bC, n)
	a = m.M
	bD = dG
	goto Y
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	u = 15
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		r = u
		s = b
		goto e
	}
	bH = 0
	bI = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[58])))
	dI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[44])))
	dJ = m.Env.PyDict_SetItem(m, k, dH, dI)
	a = m.M
	if dJ < bH {
		c = bH
		d = u
		i = b
		e = k
		goto b
	}
	bJ = 0
	bK = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[59])))
	dL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	dM = m.Env.PyDict_SetItem(m, k, dK, dL)
	a = m.M
	if dM < bJ {
		c = bJ
		d = u
		i = b
		e = k
		goto b
	}
	bL = 0
	bM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[60])))
	dO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[46])))
	dP = m.Env.PyDict_SetItem(m, k, dN, dO)
	a = m.M
	if dP < bL {
		c = bL
		d = u
		i = b
		e = k
		goto b
	}
	aj = 0
	bN = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[52])))
	dR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[53])))
	dS = m.Env.PyDict_SetItem(m, k, dQ, dR)
	a = m.M
	if dS < aj {
		c = aj
		d = u
		i = b
		e = k
		goto b
	}
	G = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[61])))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	dV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	dW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[62])))
	p = Fn2534(m, G+670704, 8, dT, dU, dV, dW)
	a = m.M
	if p == 0 {
		c = aj
		d = u
		i = b
		e = k
		goto b
	}
	dX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = k
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	if H == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dZ = m.G9
	d0 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[63])))
	if dY != dZ {
		goto aa
	}
	d1 = m.Env.PyDict_SetItem(m, b, bO, p)
	a = m.M
	bP = d1
ab:
	bQ = 0
	if bQ <= bP {
		goto ac
	}
	c = p
	d = u
	i = b
	e = bQ
	goto b
aa:
	d2 = m.Env.PyObject_SetItem(m, b, bO, p)
	a = m.M
	bP = d2
	goto ab
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bT = 8
	bU = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[47])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[23])))
	v = Fn2535(m, d3, d4, b)
	a = m.M
	if v == 0 {
		r = bT
		s = b
		goto e
	}
	d5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bV = 0
	bW = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[20])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[47])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, v)
	a = m.M
	if d8 < bV {
		c = v
		d = bT
		i = b
		e = bV
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
x:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto c
	}
	b1 = 0
	b2 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[20])))
	ea = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[64])))
	eb = m.Env.PyDict_SetItem(m, d9, ea, C)
	a = m.M
	if !(b1 <= eb) {
		b5 = 1
		b6 = C
		b7 = b1
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
C:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg != 0 {
		goto d
	}
	eh = m.G1
	ei = m.G3
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.Env.PyErr_SetString(m, ej, eh+48018)
	a = m.M
	goto d
E:
	cj = 0
	goto F
}
func Fn3997(m *base.Module, l0 int32) int32 {
	a := m.M
	var cm, e, cn, aJ, co, cp, cq, aK, aL, K, L, aM, aN, aO, aP, aQ int32
	var aR, aa, cr, cs, ct, cu, ab, aS, ac, aT, cv, aU, ad, cw, ae, cx int32
	var aV, af, aW, aX, ag, aY, aZ, ah, N, ai, aj, a0, cy, a1, a2, O int32
	var cz, P, cA, a3, f, g, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, ak, dj, dk, dl, dm, al, dn, do, a4, dp, dq, am, dr, ds int32
	var dt, p, a5, du, a6, z, dv, dw, dx, a7, a8, a9, ba, an, dy, bb int32
	var dz, dA, q, bc, dB, bd, A, dC, dD, dE, be, bf, bg, bh, ao, dF int32
	var dG, dH, r, bi, dI, bj, B, dJ, dK, dL, bk, bl, bm, bn, C, bo int32
	var bp, dM, dN, dO, bq, br, s, ap, aq, k, t, l, bs, bt, Q, bu int32
	var bv, bw, c, b, dP, dQ, dR, dS, dT, F, G, dU, R, bx, dV, S int32
	var ar, H, as, at, au, dW, dX, dY, dZ, d0, by, bz, av, bA, d1, T int32
	var bB, j, aw, u, bC, i, bD, bE, ax, bF, bG, bH, bI, bJ, bK, d2 int32
	var d3, bL, bM, bN, D, d, E, U, bO, bP, bQ, bR, bS, bT, d4, v int32
	var V, bU, bV, d5, n, bW, d6, W, ay, I, az, aA, aB, d7, bX, bY int32
	var J, aC, d8, aD, bZ, b0, b1, w, d9, ea, b2, aE, aF, eb, o, X int32
	var aG, Y, b3, b4, aH, x, b5, b6, b7, b8, b9, ec, ed, ca, ee, cb int32
	var cc, h, ef, eg, cd, y, eh, ce, cf, cg, ch, ci, ei, Z, ej, cj int32
	var ck, ek, el, cl, aI int32
	var em, en, eo, ep, eq int64
	_, _, _ = cv, d3, eh
	cm = m.G0
	e = cm - 240
	m.G0 = e
	cn = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[65])))
	if aJ == 0 {
		goto D
	}
	if aJ != l0 {
		goto E
	}
	aI = 0
o:
	m.G0 = e + 240
	return aI
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aK {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK + 1
F:
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[65]))) = l0
	K = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[66]))) = K
	L = 0
	if K == L {
		s = L
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aM {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aM + 1
G:
	aN = m.G1
	aO = m.Env.PyImport_AddModuleRef(m, aN+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[67]))) = aO
	if aO == 0 {
		s = L
		goto e
	}
	aP = m.G1
	aQ = m.Env.PyImport_AddModuleRef(m, aP+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[68]))) = aQ
	if aQ == 0 {
		s = L
		goto e
	}
	aR = 0
	aa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[65])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[67])))
	ct = m.Env.PyObject_SetAttrString(m, cr, aa+76223, cs)
	a = m.M
	if ct < aR {
		s = aR
		goto e
	}
	cu = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ab&-65536 == 51314688 {
		goto H
	}
	aS = 16
	*(*int32)(unsafe.Add(a, uint32(e+aS))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ab)>>(uint(aS)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 284
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac + 49329
	aT = e + 32
	cv = m.Env.PyOS_snprintf(m, aT, int32(200), ac+66380, e)
	a = m.M
	aU = 1
	ad = 0
	cw = m.Env.PyErr_WarnEx(m, ad, aT, aU)
	a = m.M
	if cw < ad {
		c = ad
		b = aU
		goto a
	}
H:
	ae = 0
	cx = m.G1
	aV = m.Env.PyTuple_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[69]))) = aV
	if aV == ae {
		s = ae
		goto e
	}
	af = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+95378, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[70]))) = aX
	if aX == af {
		s = af
		goto e
	}
	ag = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+95378, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[71]))) = aZ
	if aZ == ag {
		c = ag
		b = 1
		goto a
	}
	ah = 0
	N = ah
	ai = ah
	aj = ah
I:
	a0 = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a0+213520+N))))
	a1 = cy & 31
	a2 = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, a0+213584+ai, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	if O == a2 {
		P = O
		goto p
	}
	if uint32(aj) < 3 {
		P = O
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	P = cz
p:
	if P == 0 {
		goto J
	}
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA+845988+N+24))) = P
	a3 = aj + 1
	if a3 != 14 {
		N = N + 4
		ai = ai + a1
		aj = a3
		goto I
	}
	f = 0
	g = 1
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[72])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = f
		b = g
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[73])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = f
		b = g
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[74])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = f
		b = g
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[75])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = f
		b = g
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[76])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = f
		b = g
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[77])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = f
		b = g
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[78])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = f
		b = g
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[79])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = f
		b = g
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[80])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = f
		b = g
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[81])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[82])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = f
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[83])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = f
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[84])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = f
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[85])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = f
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[86])))
	if di == 0 {
		goto K
	}
	ak = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[65])))
	dk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	dl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[77])))
	dm = m.Env.PyObject_SetAttr(m, dj, dk, dl)
	a = m.M
	if dm < 0 {
		goto f
	}
K:
	al = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if al == 0 {
		goto f
	}
	dn = m.G1
	do = m.Env.PyDict_GetItemString(m, al, dn+284)
	a = m.M
	if do != 0 {
		goto L
	}
	a4 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[65])))
	dq = m.Env.PyDict_SetItemString(m, al, a4+284, dp)
	a = m.M
	if dq < 0 {
		goto f
	}
L:
	am = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[82])))
	dt = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[74])))
	p = Fn3998(m, ds, e+32, dt)
	a = m.M
	if p == 0 {
		goto f
	}
	a5 = 1
	du = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[75])))
	z = Fn3999(m, p, a6)
	a = m.M
	if z == 0 {
		ap = a5
		aq = p
		goto i
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[66])))
	dx = m.Env.PyDict_SetItem(m, dw, a6, z)
	a = m.M
	if dx < 0 {
		k = a5
		t = p
		l = z
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	an = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dy
	bb = 1
	dz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[82])))
	dA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[74])))
	q = Fn3998(m, dz, e+32, dA)
	a = m.M
	if q != 0 {
		goto M
	}
	c = bb
	b = 2
a:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[65])))
	if dQ == 0 {
		goto N
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[66])))
	if c^1|base.B2i32(dS == 0) != 0 {
		goto c
	}
	dT = m.G1
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[87])))
	if G == 0 {
		goto h
	}
	dU = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[88])))
	if R < 1 {
		goto s
	}
	bx = R + -1
	dV = *(*int32)(unsafe.Add(a, uint32(G+bx<<3)+4))
	if dV < b {
		goto h
	}
	if R == 1 {
		goto s
	}
	S = 0
	ar = bx
O:
	H = int32(uint32(ar-S)>>1) + S
	as = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+4))
	if b < as {
		at = S
		au = H
		goto P
	}
	if b <= as {
		av = H
		goto Q
	}
	at = H + 1
	au = ar
P:
	if at < au {
		S = at
		ar = au
		goto O
	}
	by = H
	bz = as
R:
	av = by + base.B2i32(bz < b)
Q:
	if R <= av {
		goto h
	}
	bA = G + av<<3
	d1 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if d1 != b {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		h = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bB + 1
	h = T
b:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[66])))
	cd = 0
	y = m.Env.PyFrame_New(m, F, h, eg, cd)
	a = m.M
	if y == cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b
	eh = m.Env.PyTraceBack_Here(m, y)
	a = m.M
S:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if y == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto c
	}
	ci = y
T:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
c:
	ei = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[65])))
	if Z == 0 {
		goto d
	}
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[65]))) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
d:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[65])))
	if el != 0 {
		goto U
	}
	cl = -1
V:
	aI = cl
	goto o
E:
	co = m.G1
	cp = m.G6
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.Env.PyErr_SetString(m, cq, co+86928)
	a = m.M
	aI = -1
	goto o
f:
	bw = 1
	c = bw
	b = bw
	goto a
g:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	Q = 1
	if l == 0 {
		c = Q
		b = k
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		c = Q
		b = k
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		c = Q
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = Q
	b = k
	goto a
i:
	k = ap
	t = aq
	l = 0
	goto g
e:
	c = s
	b = 1
	goto a
J:
	s = 0
	goto e
M:
	bc = 2
	dB = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[76])))
	A = Fn3999(m, q, bd)
	a = m.M
	if A == 0 {
		ap = bc
		aq = q
		goto i
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[66])))
	dE = m.Env.PyDict_SetItem(m, dD, bd, A)
	a = m.M
	if dE < 0 {
		k = bc
		t = q
		l = A
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	ao = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[82])))
	dH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[74])))
	r = Fn3998(m, dG, e+32, dH)
	a = m.M
	if r == 0 {
		c = bb
		b = 3
		goto a
	}
	bi = 3
	dI = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[84])))
	B = Fn3999(m, r, bj)
	a = m.M
	if B == 0 {
		ap = bi
		aq = r
		goto i
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[66])))
	dL = m.Env.PyDict_SetItem(m, dK, bj, B)
	a = m.M
	if dL < 0 {
		k = bi
		t = r
		l = B
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto f
	}
	bo = 0
	bp = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[66])))
	dN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[81])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, C)
	a = m.M
	if !(bo <= dO) {
		k = 1
		t = C
		l = bo
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(F)+88))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = aw
	if j == aw {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bC + 1
X:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
z:
	bE = m.G1
	ax = m.Env.PyCode_NewEmpty(m, bE+3495, bE+279, b)
	a = m.M
	if ax != 0 {
		goto Y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK == 0 {
		ci = i
		goto T
	}
	goto c
s:
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = 0
	bz = d0
	goto R
N:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW != 0 {
		goto d
	}
	dX = m.G1
	dY = m.G3
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	m.Env.PyErr_SetString(m, dZ, dX+279)
	a = m.M
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = j
	if U == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	d4 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[87])))
	if v != 0 {
		goto Z
	}
	V = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if V == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[87]))) = V
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[88]))) = 274877906945
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
	h = d
	goto b
W:
	bL = 0
	bM = m.G1
	bN = m.Env.PyCode_NewEmpty(m, bM+3495, bM+279, b)
	a = m.M
	if bN == bL {
		goto c
	}
	D = bL
	d = bN
	E = aw
	goto j
Y:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if d2 == i {
		D = i
		d = ax
		E = u
		goto j
	}
	d3 = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	D = i
	d = ax
	E = u
	goto j
Z:
	d5 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[88])))
	if n < 1 {
		goto C
	}
	bW = n + -1
	d6 = *(*int32)(unsafe.Add(a, uint32(v+bW<<3)+4))
	if d6 < b {
		w = n
		goto n
	}
	if n == 1 {
		goto C
	}
	W = 0
	ay = bW
aa:
	I = int32(uint32(ay-W)>>1) + W
	az = *(*int32)(unsafe.Add(a, uint32(v+I<<3)+4))
	if b < az {
		aA = W
		aB = I
		goto ab
	}
	if b <= az {
		J = I
		goto ac
	}
	aA = I + 1
	aB = ay
ab:
	if aA < aB {
		W = aA
		ay = aB
		goto aa
	}
	bX = I
	bY = az
ad:
	J = bX + base.B2i32(bY < b)
ac:
	if n <= J {
		w = J
		goto n
	}
	aC = v + J<<3
	d8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if d8 != b {
		w = J
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = d
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b0 {
		h = d
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b1
	if b1 != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	h = d
	goto b
n:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[89])))
	if n != ea {
		o = n
		X = v
		goto af
	}
	b2 = n + 64
	aE = m.Env.PyMem_Realloc(m, v, b2<<3)
	a = m.M
	if aE == 0 {
		h = d
		goto b
	}
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[89]))) = b2
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[87]))) = aE
	eb = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[88])))
	o = eb
	X = aE
af:
	if o <= w {
		ca = o
		goto ag
	}
	aG = (o - w) & 3
	if aG == 0 {
		aH = o
		goto ah
	}
	Y = o<<3 + X + -8
	b3 = aG
ai:
	em = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = em
	b4 = b3 + -1
	if b4 != 0 {
		Y = Y + -8
		b3 = b4
		goto ai
	}
	aH = o - aG
ah:
	if 4294967292 < uint32(w-o) {
		goto aj
	}
	x = aH<<3 + X + -32
	b5 = aH
ak:
	b6 = x + 24
	en = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(x+32))) = en
	b7 = x + 16
	eo = *(*int64)(unsafe.Add(a, uint32(b7)))
	b8 = x + 8
	ep = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = ep
	*(*int64)(unsafe.Add(a, uint32(b6))) = eo
	eq = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = eq
	b9 = b5 + -4
	if w < b9 {
		x = x + -32
		b5 = b9
		goto ak
	}
aj:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[88])))
	ca = ed
ag:
	ee = m.G1
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[88]))) = ca + 1
	cb = X + w<<3
	*(*int32)(unsafe.Add(a, uint32(cb))) = d
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	h = d
	goto b
C:
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = 0
	bY = d7
	goto ad
U:
	cl = 0
	goto V
}
func Fn4435(m *base.Module, l0 int32) int32 {
	a := m.M
	var cm, e, cn, aG, co, cp, cq, aH, aI, K, L, aJ, aK, aL, aM, aN int32
	var aO, aa, cr, cs, ct, cu, ab, aP, ac, aQ, cv, aR, ad, cw, ae, cx int32
	var aS, af, aT, aU, ag, aV, aW, ah, N, ai, aj, aX, cy, aY, aZ, O int32
	var cz, P, cA, a0, g, h, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, ak int32
	var dg, dh, di, dj, al, dk, dl, a1, dm, dn, a2, do, dp, p, a3, dq int32
	var a4, z, dr, ds, dt, a5, a6, a7, a8, a9, du, ba, dv, q, bb, dw int32
	var bc, A, dx, dy, dz, bd, be, bf, bg, bh, dA, dB, r, bi, dC, bj int32
	var B, dD, dE, dF, bk, bl, bm, bn, C, bo, bp, dG, dH, dI, bq, br int32
	var s, am, an, k, t, l, bs, bt, Q, bu, bv, bw, c, b, dJ, dK int32
	var dL, dM, dN, F, G, dO, R, bx, dP, S, ao, H, ap, aq, ar, dQ int32
	var dR, dS, dT, dU, by, bz, as, bA, dV, T, bB, j, at, u, bC, i int32
	var bD, bE, au, bF, bG, bH, bI, bJ, bK, dW, dX, bL, bM, bN, D, d int32
	var E, U, bO, bP, bQ, bR, bS, bT, dY, v, V, bU, bV, dZ, n, bW int32
	var d0, W, av, I, aw, ax, ay, d1, bX, bY, J, az, d2, aA, bZ, b0 int32
	var b1, w, d3, d4, b2, aB, aC, d5, o, X, aD, Y, b3, b4, aE, x int32
	var b5, b6, b7, b8, b9, d6, d7, ca, d8, cb, cc, f, d9, ea, cd, y int32
	var eb, ce, cf, cg, ch, ci, ec, Z, ed, cj, ck, ee, ef, cl, aF int32
	var eg, eh, ei, ej, ek int64
	_, _, _ = cv, dX, eb
	cm = m.G0
	e = cm - 240
	m.G0 = e
	cn = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[90])))
	if aG == 0 {
		goto D
	}
	if aG != l0 {
		goto E
	}
	aF = 0
o:
	m.G0 = e + 240
	return aF
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
F:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[90]))) = l0
	K = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[91]))) = K
	L = 0
	if K == L {
		s = L
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
G:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[92]))) = aL
	if aL == 0 {
		s = L
		goto e
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[93]))) = aN
	if aN == 0 {
		s = L
		goto e
	}
	aO = 0
	aa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[90])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	ct = m.Env.PyObject_SetAttrString(m, cr, aa+76223, cs)
	a = m.M
	if ct < aO {
		s = aO
		goto e
	}
	cu = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ab&-65536 == 51314688 {
		goto H
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(e+aP))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ab)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 15767
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac + 49329
	aQ = e + 32
	cv = m.Env.PyOS_snprintf(m, aQ, int32(200), ac+66380, e)
	a = m.M
	aR = 1
	ad = 0
	cw = m.Env.PyErr_WarnEx(m, ad, aQ, aR)
	a = m.M
	if cw < ad {
		c = ad
		b = aR
		goto a
	}
H:
	ae = 0
	cx = m.G1
	aS = m.Env.PyTuple_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[94]))) = aS
	if aS == ae {
		s = ae
		goto e
	}
	af = 0
	aT = m.G1
	aU = m.Env.PyBytes_FromStringAndSize(m, aT+95378, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[95]))) = aU
	if aU == af {
		s = af
		goto e
	}
	ag = 0
	aV = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, aV+95378, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[96]))) = aW
	if aW == ag {
		c = ag
		b = 1
		goto a
	}
	ah = 0
	N = ah
	ai = ah
	aj = ah
I:
	aX = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aX+226368+N))))
	aY = cy & 31
	aZ = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, aX+226432+ai, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	if O == aZ {
		P = O
		goto p
	}
	if uint32(aj) < 2 {
		P = O
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	P = cz
p:
	if P == 0 {
		goto J
	}
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA+850340+N+24))) = P
	a0 = aj + 1
	if a0 != 13 {
		N = N + 4
		ai = ai + aY
		aj = a0
		goto I
	}
	g = 0
	h = 1
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[97])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = g
		b = h
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[98])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = g
		b = h
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[99])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = g
		b = h
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[100])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = g
		b = h
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[101])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = g
		b = h
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[102])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = g
		b = h
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[103])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = g
		b = h
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[104])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = g
		b = h
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[105])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = h
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[106])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = h
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[107])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = h
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[108])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = h
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[109])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = h
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[110])))
	if df == 0 {
		goto K
	}
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[104])))
	di = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[102])))
	dj = m.Env.PyObject_SetAttr(m, dg, dh, di)
	a = m.M
	if dj < 0 {
		goto f
	}
K:
	al = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if al == 0 {
		goto f
	}
	dk = m.G1
	dl = m.Env.PyDict_GetItemString(m, al, dk+15767)
	a = m.M
	if dl != 0 {
		goto L
	}
	a1 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[90])))
	dn = m.Env.PyDict_SetItemString(m, al, a1+15767, dm)
	a = m.M
	if dn < 0 {
		goto f
	}
L:
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[109])))
	p = Fn4436(m, dp, e+32)
	a = m.M
	if p == 0 {
		goto f
	}
	a3 = 1
	dq = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[99])))
	z = Fn4437(m, p, a4)
	a = m.M
	if z == 0 {
		am = a3
		an = p
		goto i
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[91])))
	dt = m.Env.PyDict_SetItem(m, ds, a4, z)
	a = m.M
	if dt < 0 {
		k = a3
		t = p
		l = z
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	a9 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = du
	ba = 1
	dv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[109])))
	q = Fn4436(m, dv, e+32)
	a = m.M
	if q != 0 {
		goto M
	}
	c = ba
	b = 2
a:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[90])))
	if dK == 0 {
		goto N
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[91])))
	if c^1|base.B2i32(dM == 0) != 0 {
		goto c
	}
	dN = m.G1
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[111])))
	if G == 0 {
		goto h
	}
	dO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[112])))
	if R < 1 {
		goto s
	}
	bx = R + -1
	dP = *(*int32)(unsafe.Add(a, uint32(G+bx<<3)+4))
	if dP < b {
		goto h
	}
	if R == 1 {
		goto s
	}
	S = 0
	ao = bx
O:
	H = int32(uint32(ao-S)>>1) + S
	ap = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+4))
	if b < ap {
		aq = S
		ar = H
		goto P
	}
	if b <= ap {
		as = H
		goto Q
	}
	aq = H + 1
	ar = ao
P:
	if aq < ar {
		S = aq
		ao = ar
		goto O
	}
	by = H
	bz = ap
R:
	as = by + base.B2i32(bz < b)
Q:
	if R <= as {
		goto h
	}
	bA = G + as<<3
	dV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dV != b {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		f = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bB + 1
	f = T
b:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[91])))
	cd = 0
	y = m.Env.PyFrame_New(m, F, f, ea, cd)
	a = m.M
	if y == cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b
	eb = m.Env.PyTraceBack_Here(m, y)
	a = m.M
S:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if y == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto c
	}
	ci = y
T:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
c:
	ec = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[90])))
	if Z == 0 {
		goto d
	}
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[90]))) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
d:
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[90])))
	if ef != 0 {
		goto U
	}
	cl = -1
V:
	aF = cl
	goto o
E:
	co = m.G1
	cp = m.G6
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.Env.PyErr_SetString(m, cq, co+88580)
	a = m.M
	aF = -1
	goto o
f:
	bw = 1
	c = bw
	b = bw
	goto a
g:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	Q = 1
	if l == 0 {
		c = Q
		b = k
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		c = Q
		b = k
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		c = Q
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = Q
	b = k
	goto a
i:
	k = am
	t = an
	l = 0
	goto g
e:
	c = s
	b = 1
	goto a
J:
	s = 0
	goto e
M:
	bb = 2
	dw = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[100])))
	A = Fn4437(m, q, bc)
	a = m.M
	if A == 0 {
		am = bb
		an = q
		goto i
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[91])))
	dz = m.Env.PyDict_SetItem(m, dy, bc, A)
	a = m.M
	if dz < 0 {
		k = bb
		t = q
		l = A
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	bh = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	r = Fn4436(m, dB, e+32)
	a = m.M
	if r == 0 {
		c = ba
		b = 3
		goto a
	}
	bi = 3
	dC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[101])))
	B = Fn4437(m, r, bj)
	a = m.M
	if B == 0 {
		am = bi
		an = r
		goto i
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[91])))
	dF = m.Env.PyDict_SetItem(m, dE, bj, B)
	a = m.M
	if dF < 0 {
		k = bi
		t = r
		l = B
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto f
	}
	bo = 0
	bp = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[91])))
	dH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[106])))
	dI = m.Env.PyDict_SetItem(m, dG, dH, C)
	a = m.M
	if !(bo <= dI) {
		k = 1
		t = C
		l = bo
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(F)+88))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = at
	if j == at {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bC + 1
X:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
z:
	bE = m.G1
	au = m.Env.PyCode_NewEmpty(m, bE+1529, bE+15762, b)
	a = m.M
	if au != 0 {
		goto Y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK == 0 {
		ci = i
		goto T
	}
	goto c
s:
	dU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = 0
	bz = dU
	goto R
N:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		goto d
	}
	dR = m.G1
	dS = m.G3
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+15762)
	a = m.M
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = j
	if U == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	dY = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[111])))
	if v != 0 {
		goto Z
	}
	V = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if V == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[111]))) = V
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[112]))) = 274877906945
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
	f = d
	goto b
W:
	bL = 0
	bM = m.G1
	bN = m.Env.PyCode_NewEmpty(m, bM+1529, bM+15762, b)
	a = m.M
	if bN == bL {
		goto c
	}
	D = bL
	d = bN
	E = at
	goto j
Y:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dW == i {
		D = i
		d = au
		E = u
		goto j
	}
	dX = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	D = i
	d = au
	E = u
	goto j
Z:
	dZ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[112])))
	if n < 1 {
		goto C
	}
	bW = n + -1
	d0 = *(*int32)(unsafe.Add(a, uint32(v+bW<<3)+4))
	if d0 < b {
		w = n
		goto n
	}
	if n == 1 {
		goto C
	}
	W = 0
	av = bW
aa:
	I = int32(uint32(av-W)>>1) + W
	aw = *(*int32)(unsafe.Add(a, uint32(v+I<<3)+4))
	if b < aw {
		ax = W
		ay = I
		goto ab
	}
	if b <= aw {
		J = I
		goto ac
	}
	ax = I + 1
	ay = av
ab:
	if ax < ay {
		W = ax
		av = ay
		goto aa
	}
	bX = I
	bY = aw
ad:
	J = bX + base.B2i32(bY < b)
ac:
	if n <= J {
		w = J
		goto n
	}
	az = v + J<<3
	d2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if d2 != b {
		w = J
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = d
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		f = d
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b1
	if b1 != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	f = d
	goto b
n:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[113])))
	if n != d4 {
		o = n
		X = v
		goto af
	}
	b2 = n + 64
	aB = m.Env.PyMem_Realloc(m, v, b2<<3)
	a = m.M
	if aB == 0 {
		f = d
		goto b
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[113]))) = b2
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[111]))) = aB
	d5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[112])))
	o = d5
	X = aB
af:
	if o <= w {
		ca = o
		goto ag
	}
	aD = (o - w) & 3
	if aD == 0 {
		aE = o
		goto ah
	}
	Y = o<<3 + X + -8
	b3 = aD
ai:
	eg = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = eg
	b4 = b3 + -1
	if b4 != 0 {
		Y = Y + -8
		b3 = b4
		goto ai
	}
	aE = o - aD
ah:
	if 4294967292 < uint32(w-o) {
		goto aj
	}
	x = aE<<3 + X + -32
	b5 = aE
ak:
	b6 = x + 24
	eh = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(x+32))) = eh
	b7 = x + 16
	ei = *(*int64)(unsafe.Add(a, uint32(b7)))
	b8 = x + 8
	ej = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = ej
	*(*int64)(unsafe.Add(a, uint32(b6))) = ei
	ek = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = ek
	b9 = b5 + -4
	if w < b9 {
		x = x + -32
		b5 = b9
		goto ak
	}
aj:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[112])))
	ca = d7
ag:
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[112]))) = ca + 1
	cb = X + w<<3
	*(*int32)(unsafe.Add(a, uint32(cb))) = d
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	f = d
	goto b
C:
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = 0
	bY = d1
	goto ad
U:
	cl = 0
	goto V
}
func Fn5056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b9, b, aq, Z, aa, ar, ab, as, ac, at, ca, cb, au, cc, av int32
	var cd, aw, G, ce, ad, cf, H, ax, ae, af, ay, ag, az, cg, aA, ch int32
	var ci, cj, ck, w, cl, aB, aC, cm, cn, co, I, cp, cq, cr, c, h int32
	var aD, cs, aE, ct, aF, cu, cv, J, aG, cw, f, aH, cx, aI, aJ, cy int32
	var cz, cA, cB, aK, cC, x, aL, aM, cD, aN, cE, aO, cF, cG, k, cH int32
	var cI, aP, aQ, aR, cJ, aS, cK, aT, cL, cM, l, cN, K, aU, aV, aW int32
	var cO, ah, cP, y, aX, aY, cQ, cR, cS, aZ, j, cT, a0, cU, a1, cV int32
	var cW, n, L, a2, a3, a4, a5, a6, a7, cX, ai, cY, z, a8, a9, cZ int32
	var c0, c1, ba, c2, bb, c3, bc, c4, c5, g, c6, bd, be, c7, c8, c9 int32
	var da, bf, db, A, bg, bh, dc, bi, dd, bj, de, df, q, dg, B, bk int32
	var bl, dh, di, bm, N, dj, dk, dl, bn, r, dm, O, bo, bp, aj, bq int32
	var br, bs, i, dn, bt, do, bu, dp, dq, s, bv, ak, al, dr, bw, ds int32
	var bx, dt, du, t, dv, dw, am, an, by, bz, bA, bB, C, u, bC, bD int32
	var dx, bE, bF, bG, bH, bI, bJ, bK, bL, v, dy, P, bM, bN, o, p int32
	var bO, bP, D, Q, E, bQ, bR, bS, bT, ao, ap, d, bU, e, R, bV int32
	var bW, S, bX, bY, T, bZ, b0, b1, U, dz, dA, dB, V, b2, b3, W int32
	var b4, b5, X, b6, b7, b8, F int32
	var dC, dD int64
	var dE, dF float64
	_, _, _ = cl, co, dB
	Y = 0
	b9 = m.G0
	b = b9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aq = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	if l3 == Y {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto i
	}
	if Z == 0 {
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
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 68217
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24961
	cl = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aB = w + 7248
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 2 {
		goto U
	}
	aC = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, w+94797, b)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	b8 = m.G1
	Fn4859(m, b8+68198, 919, b8+1878)
	a = m.M
	F = 0
e:
	m.G0 = b + 96
	return F
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 68217
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 24961
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, U+94797, b+32)
	a = m.M
	goto i
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		F = e
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		F = e
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		F = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = e
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	aH = 923
	if f == 0 {
		d = aH
		goto a
	}
	cx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[118])))
	if f != aI {
		goto W
	}
	x = 1
f:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if x == 0 {
		goto y
	}
	cD = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[122])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aO == 0 {
		goto X
	}
	cF = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cF
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k == 0 {
		d = aH
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[123])))
	aP = Fn4965(m, k, cI)
	a = m.M
	if 0 <= aP {
		goto Z
	}
	o = k
	p = 923
c:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		d = p
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP == 0 {
		ao = o
		ap = p
		goto n
	}
	d = p
a:
	bU = m.G1
	Fn4859(m, bU+68198, d, bU+1878)
	a = m.M
	e = 0
	goto b
aa:
	cw = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	f = cw
	goto w
ab:
	cv = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[116])))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		e = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aG + 1
	e = J
	goto b
z:
	cs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[117])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aF == 0 {
		goto aa
	}
	cu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	f = cu
	goto w
g:
	cp = m.G5
	if I != cp {
		goto ab
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = cr
	h = cq
	aD = b + 68
	goto z
r:
	switch l2 + -2 {
	case 0:
		ae = Y
		goto A
	case 1:
		goto ac
	default:
		goto R
	}
s:
	ca = m.G1
	cb = Fn4959(m, l3, l1+l2<<2, b+64, b+80, l2, Z, ca+68217)
	a = m.M
	if cb < 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au != 0 {
		G = au
		goto ad
	}
	cc = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < av {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	G = aw
ad:
	if 1 < uint32(l2) {
		I = G
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ce == 0 {
		b1 = l2
		goto v
	}
	ad = l2 + 1
	if ad == 2 {
		I = G
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+80+ad<<2)))
	if cf == 0 {
		b1 = ad
		goto v
	}
	I = G
	goto g
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto t
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto u
A:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	if ae != 0 {
		I = ae
		goto g
	}
	cg = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aA {
		goto ak
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aA + 1
ak:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = cj
	h = ck
	aD = b + 68
	goto z
ac:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	ae = H
	goto A
S:
	aB = w + 7675
	goto T
U:
	aC = 2
	goto V
n:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto a
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if D == 0 {
		d = E
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		d = E
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		d = E
		goto a
	}
	ao = D
	ap = E
	goto n
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G34
	if aJ != cy {
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cz&-6 != 8 {
		x = 0
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = base.B2i32(cC == 1)
	goto f
am:
	cA = m.G33
	if aJ == cA {
		dE = *(*float64)(unsafe.Add(a, uint32(f)+8))
		x = base.F64_eq(dE, float64(1))
		goto f
	}
	cB = m.Env.PyObject_RichCompare(m, f, aI, int32(2))
	a = m.M
	aK = Fn4966(m, cB)
	a = m.M
	if 0 <= aK {
		x = aK
		goto f
	}
	o = f
	p = 923
	goto c
y:
	aW = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[119])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[120])))
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ah, cP)
	a = m.M
	if y == 0 {
		goto an
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		j = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	j = y
D:
	cT = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[121])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a1 == 0 {
		goto ao
	}
	cV = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, j, a0)
	a = m.M
	n = cV
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		goto aq
	}
	if 1073741823 < L {
		goto E
	}
	a2 = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	a3 = m.Env.PyObject_IsInstance(m, h, n)
	a = m.M
	if a3 != -1 {
		goto ar
	}
	o = n
	p = 927
	goto c
X:
	cG = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cG
	goto Y
Z:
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
	if aP == 0 {
		goto y
	}
	cJ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[122])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aT == 0 {
		goto as
	}
	cL = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	l = cL
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto au
	}
	d = 925
	goto a
as:
	cM = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	l = cM
	goto at
au:
	cN = m.G5
	K = m.Env.PyNumber_Power(m, h, l, cN)
	a = m.M
	if K == 0 {
		o = l
		p = 925
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		e = K
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		e = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = K
	goto b
an:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto G
	}
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aY, cR)
	a = m.M
	if cS != 0 {
		goto av
	}
	d = 927
	goto a
G:
	aZ = Fn4855(m, ah)
	a = m.M
	if aZ != 0 {
		j = aZ
		goto D
	}
	d = 927
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ao:
	cW = m.Env.PyObject_GetAttr(m, j, a0)
	a = m.M
	n = cW
	goto ap
aw:
	dr = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[124])))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bx == 0 {
		goto ax
	}
	dt = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, h, bw)
	a = m.M
	t = dt
ay:
	if t != 0 {
		goto az
	}
	D = s
	Q = i
	E = bv
	goto B
o:
	D = 0
	Q = ak
	E = al
	goto B
p:
	dn = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[125])))
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bu == 0 {
		goto aA
	}
	dp = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, h, bt)
	a = m.M
	s = dp
aB:
	bv = 928
	if s != 0 {
		goto aw
	}
	ak = i
	al = bv
	goto o
aq:
	if L <= 1073741823 {
		goto aC
	}
	d = 927
	goto a
ar:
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
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	if a3 == a6 {
		goto aD
	}
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[119])))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[126])))
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ai, cY)
	a = m.M
	if z == 0 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		i = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a8 + 1
	i = z
	goto p
aD:
	c2 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[117])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bc == 0 {
		goto aF
	}
	c4 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	g = c4
aG:
	if g != 0 {
		goto aH
	}
	d = 930
	goto a
aE:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto I
	}
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a9, c0)
	a = m.M
	if c1 != 0 {
		goto aI
	}
	d = 928
	goto a
I:
	ba = Fn4855(m, ai)
	a = m.M
	if ba != 0 {
		i = ba
		goto p
	}
	d = 928
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aF:
	c5 = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	g = c5
	goto aG
aH:
	c6 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[118])))
	if g != bd {
		goto aJ
	}
	A = 1
h:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if A == 0 {
		goto aK
	}
	dc = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[122])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bj == 0 {
		goto aL
	}
	de = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	q = de
aM:
	if q != 0 {
		goto aN
	}
	d = 931
	goto a
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = m.G34
	if be != c7 {
		goto aO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c8&-6 != 8 {
		A = 0
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = base.B2i32(db == 1)
	goto h
aO:
	c9 = m.G33
	if be == c9 {
		dF = *(*float64)(unsafe.Add(a, uint32(g)+8))
		A = base.F64_eq(dF, float64(1))
		goto h
	}
	da = m.Env.PyObject_RichCompare(m, g, bd, int32(2))
	a = m.M
	bf = Fn4966(m, da)
	a = m.M
	if 0 <= bf {
		A = bf
		goto h
	}
	ak = g
	al = 930
	goto o
aK:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = m.G33
	if dh != di {
		goto aP
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	r = c
K:
	dm = m.G5
	O = m.Env.PyNumber_Power(m, h, r, dm)
	a = m.M
	if O == 0 {
		aj = r
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		e = O
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		e = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = O
	goto b
aL:
	df = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	q = df
	goto aM
aN:
	dg = m.G5
	B = m.Env.PyNumber_Power(m, h, q, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	if B == 0 {
		ak = q
		al = 931
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		e = B
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		e = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = B
	goto b
L:
	bq = 933
	if aj == 0 {
		d = bq
		goto a
	}
	o = aj
	p = bq
	goto c
aP:
	N = Fn5045(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	if N == 0 {
		d = 933
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dk = m.G33
	if dj == dk {
		r = N
		goto K
	}
	dl = Fn5046(m, b+92)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dl < 0 {
		aj = bn
		goto L
	}
	r = bn
	goto K
aC:
	br = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	bs = 927
	if br != 0 {
		d = bs
		goto a
	}
	ao = j
	ap = bs
	goto n
aA:
	dq = m.Env.PyObject_GetAttr(m, h, bt)
	a = m.M
	s = dq
	goto aB
ax:
	du = m.Env.PyObject_GetAttr(m, h, bw)
	a = m.M
	t = du
	goto ay
az:
	dv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dw = m.G21
	if dv == dw {
		goto aR
	}
	C = i
	u = 0
	bC = -2147483646
	bD = aD
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dx = Fn4845(m, C, bD, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	if u == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v != 0 {
		goto aT
	}
	d = 928
	goto a
aR:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aU:
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bz + 1
aV:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	C = am
	u = an
	bC = 3
	bD = b + 64
	goto aS
aT:
	dy = m.G5
	P = m.Env.PyNumber_Power(m, v, c, dy)
	a = m.M
	if P == 0 {
		o = v
		p = 928
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		e = P
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		e = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = P
	goto b
}
func Fn5293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, ar, cR, I, as, at, aW, au, aX, av, aY, aw, aZ, ax, cS int32
	var cT, a0, J, a1, K, a2, L, a3, N, cU, ay, cV, az, O, a4, a5 int32
	var P, a6, aA, aB, aC, a7, aD, a8, Q, a9, aE, R, ba, F, cW, bb int32
	var bc, cX, cY, cZ, o, p, y, g, bd, c0, c1, be, bf, S, bg, c2 int32
	var bh, aF, bi, h, aG, bj, i, c, f, c3, c4, bk, c5, aH, bl, aI int32
	var bm, bn, aJ, aK, bo, bp, c6, c7, c8, bq, br, bs, c9, da, bt, bu int32
	var T, db, bv, bw, d, aL, q, j, dc, dd, bx, de, aM, by, aN, bz int32
	var bA, aO, aP, bB, bC, df, dg, dh, bD, bE, di, bF, dj, bG, dk, dl int32
	var bH, bI, U, k, bJ, bK, dm, dn, do, bL, dp, dq, e, aQ, aR, bM int32
	var r, dr, bN, bO, G, bP, bQ, ds, dt, V, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, z, l, b1, b2, A, du, aS, t, dv, b3, aT, b4 int32
	var aU, b5, dw, u, v, w, dx, dy, dz, b6, dA, dB, s, dC, dD, dE int32
	var b7, b8, dF, b9, ca, cb, cc, cd, ce, W, cf, cg, ch, ci, cj, X int32
	var Y, Z, aa, ab, n, ac, ad, B, x, ae, ck, cl, cm, aV, cn, co int32
	var cp, cq, cr, af, ag, ah, cs, C, D, E, ct, cu, cv, cw, ai, cx int32
	var cy, aj, cz, cA, ak, cB, cC, al, cD, cE, cF, am, dG, dH, dI, an int32
	var cG, cH, ao, cI, cJ, ap, cK, cL, aq, cM, cN, cO, H int32
	var cP, dJ, dK int64
	_, _, _ = cW, cZ, dI
	cQ = m.G0
	b = cQ - 112
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	ar = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	dJ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 35854
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 24961
	cW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	bb = F + 7248
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 2 {
		goto ad
	}
	bc = 4
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, F+94797, b)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	cO = m.G1
	Fn5134(m, cO+35844, 35, cO+2003)
	a = m.M
	H = 0
d:
	m.G0 = b + 112
	return H
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 35854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 24961
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, am+94797, b+32)
	a = m.M
	goto h
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c0 = m.G30
	if bd == c0 {
		goto af
	}
	c1 = m.G31
	if bd != c1 {
		goto ag
	}
af:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		bf = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = be + 1
	bf = 0
ah:
	bi = 0
	h = o
	aG = bf
ai:
	bj = 0
	i = bi
	c = bj
	f = bj
b:
	if aG != 0 {
		goto aj
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c3 != c4 {
		goto ak
	}
	if bk <= i {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c5+i<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl < 1073741824 {
		bn = bl
		aJ = aH
		goto H
	}
	aK = aH
I:
	z = i + 1
	l = aK
al:
	if f == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aS = du
am:
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	if t == 0 {
		goto an
	}
	dv = m.G5
	if t != dv {
		goto ao
	}
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if b3 != 0 {
		aS = b3
		goto am
	}
	aT = 0
	u = aT
	v = aT
	w = aT
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&16 == 0 {
		goto J
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if b6 == 0 {
		goto J
	}
	dA = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, y, l)
	a = m.M
	s = dA
aq:
	if s != 0 {
		goto ar
	}
	dC = m.G4
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = Fn5124(m, A, dD)
	a = m.M
	if dE != 0 {
		goto as
	}
	ci = c
	cj = 52
at:
	Fn5125(m, A, v, u, w)
	a = m.M
	X = 0
	Y = ci
	Z = l
	aa = h
	ab = cj
m:
	n = X
	ac = Y
	ad = Z
	B = aa
	x = 0
	ae = ab
n:
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		goto K
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if n == 0 {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto f
	}
	aV = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		co = aV
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto f
	}
	co = cn
au:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if x == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	af = ad
	ag = ac
	ah = ae
p:
	cs = m.G1
	Fn5134(m, cs+35844, ah, cs+2003)
	a = m.M
	C = af
	D = ag
	E = 0
L:
	if C == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if D == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ai == 0 {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cz {
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cA
	if cA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		H = E
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		H = E
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		H = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	H = E
	goto d
B:
	az = 0
	switch l2 + -2 {
	case 0:
		aA = az
		aB = az
		goto M
	case 1:
		a5 = az
		goto N
	case 2:
		goto av
	default:
		goto aa
	}
C:
	ax = 0
	cS = m.G1
	cT = Fn5294(m, l3, l1+l2<<2, b+64, ax, b+96, l2, as, cS+35854, ax)
	a = m.M
	if cT < ax {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 != 0 {
		K = a0
		goto aw
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a1 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = J
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 != 0 {
		N = a2
		goto ay
	}
	L = *(*int32)(unsafe.Add(a, uint32(I)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a3 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = L
ay:
	if 1 < uint32(l2) {
		o = K
		p = N
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cU == 0 {
		cF = l2
		goto G
	}
	ay = l2 + 1
	if ay == 2 {
		o = K
		p = N
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+96+ay<<2)))
	if cV == 0 {
		cF = ay
		goto G
	}
	o = K
	p = N
	goto a
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aZ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	goto C
E:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aY + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	goto D
F:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aX + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	goto E
Z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto F
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	if aA != 0 {
		aE = aA
		goto aG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	aE = Q
aG:
	if aB != 0 {
		o = aE
		p = aB
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	o = aE
	p = R
	goto a
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	aA = P
	aB = a5
	goto M
av:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a5 = O
	goto N
ab:
	bb = F + 7675
	goto ac
ad:
	bc = 2
	goto ae
ag:
	S = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if S == 0 {
		bg = 0
		af = bg
		ag = bg
		ah = 50
		goto p
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c2)+112))
	if bh != 0 {
		bi = -1
		h = S
		aG = bh
		goto ai
	}
	aF = 0
	X = aF
	Y = aF
	Z = aF
	aa = S
	ab = 50
	goto m
O:
	X = 0
	Y = c
	Z = f
	aa = bZ
	ab = b0
	goto m
e:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c9 = m.G30
	if bs == c9 {
		goto aL
	}
	da = m.G31
	if bs != da {
		goto aM
	}
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		bu = 0
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bt + 1
	bu = 0
aN:
	bw = 0
	d = p
	aL = bu
aO:
	q = bw
	j = f
v:
	if aL != 0 {
		goto aP
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = m.G30
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc != dd {
		goto aQ
	}
	if bx <= q {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(de+q<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aM)))
	if by < 1073741824 {
		bA = by
		aO = aM
		goto Q
	}
	aP = aM
R:
	U = q + 1
	k = aP
aR:
	if j == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn&16 == 0 {
		goto S
	}
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bL == 0 {
		goto S
	}
	dp = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	e = dp
aS:
	aQ = 58
	aR = 0
	if e == aR {
		goto T
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bM + 1
aT:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto aU
	}
	n = e
	ac = c
	ad = k
	B = d
	x = aR
	ae = aQ
	goto n
aj:
	bo = m.T0[aG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if bo != 0 {
		z = i
		l = bo
		goto al
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto e
	}
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = Fn5158(m, bp, c7)
	a = m.M
	if c8 != 0 {
		goto aV
	}
	bZ = h
	b0 = 50
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
	aK = aJ
	goto I
ak:
	if bk <= i {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+16+i<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bm {
		aK = aI
		goto I
	}
	bn = bm
	aJ = aI
	goto H
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aW:
	bZ = T
	b0 = 57
	goto O
aM:
	T = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if T == 0 {
		af = f
		ag = c
		ah = 57
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(db)+112))
	if bv == 0 {
		goto aW
	}
	bw = -1
	d = T
	aL = bv
	goto aO
aX:
	n = 0
	ac = c
	ad = k
	B = d
	x = aR
	ae = aQ
	goto n
g:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	di = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[130])))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bG == 0 {
		goto aY
	}
	dk = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, g, bF, y)
	a = m.M
	bH = dk
aZ:
	if 0 <= bH {
		goto a0
	}
	af = j
	ag = c
	ah = 61
	goto p
aP:
	bB = m.T0[aL].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bB != 0 {
		U = q
		k = bB
		goto aR
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto g
	}
	df = m.G25
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = Fn5158(m, bC, dg)
	a = m.M
	if dh != 0 {
		goto a1
	}
	X = 0
	Y = c
	Z = j
	aa = d
	ab = 57
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bA + 1
	aP = aO
	goto R
aQ:
	if bx <= q {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bz {
		aP = aN
		goto R
	}
	bA = bz
	aO = aN
	goto Q
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aY:
	dl = m.Env.PyObject_SetAttr(m, g, bF, y)
	a = m.M
	bH = dl
	goto aZ
a0:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		C = j
		D = c
		E = g
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bI + 1
	C = j
	D = c
	E = g
	goto L
S:
	dq = m.Env.PyObject_GetAttr(m, g, k)
	a = m.M
	e = dq
	goto aS
T:
	goto aX
aU:
	dr = m.Env.PyObject_GetOptionalAttr(m, y, k, b+64)
	a = m.M
	if dr != 0 {
		goto a2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bN + 1
a3:
	G = r
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = m.Env.PyObject_VectorcallMethod(m, dt, b+64, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if V == 0 {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		q = U
		j = k
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		q = U
		j = k
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = U
	j = k
	goto v
a2:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bO != 0 {
		G = bO
		goto a4
	}
	n = e
	ac = c
	ad = k
	B = d
	x = r
	ae = aQ
	goto n
ao:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b4 + 1
a5:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b5 + 1
a6:
	dw = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	v = aU
	w = dw
	goto ap
J:
	dB = m.Env.PyObject_GetAttr(m, y, l)
	a = m.M
	s = dB
	goto aq
as:
	W = *(*int32)(unsafe.Add(a, uint32(A)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = cf
	if W == cf {
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cg {
		goto x
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch
	if ch != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	Fn5125(m, A, v, u, w)
	a = m.M
	i = z
	f = l
	goto b
ar:
	if c == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	dF = m.Env.PyObject_SetAttr(m, g, l, s)
	a = m.M
	if dF == -1 {
		ci = s
		cj = 56
		goto at
	}
	if v == 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if u == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto A
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if w == 0 {
		i = z
		c = s
		f = l
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		i = z
		c = s
		f = l
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		i = z
		c = s
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = z
	c = s
	f = l
	goto b
}
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, cw, b, X, Y, Z, az, aa, aA, ab, aB, ac, aC, ad, aD, cx int32
	var cy, aE, cz, aF, cA, aG, q, cB, ae, cC, af, cD, ag, cE, E, aH int32
	var ah, ai, aI, aj, aJ, ak, aK, al, aL, cF, aM, cG, aN, u, cH, aO int32
	var aP, cI, cJ, cK, g, aQ, cL, cM, aR, cN, cO, am, cP, v, aS, aT int32
	var cQ, cR, cS, aU, j, cT, cU, an, ao, aV, aW, aX, aY, w, r, aZ int32
	var a0, c, a1, a2, a3, a4, cV, cW, cX, cY, a5, a6, a7, a8, cZ, ap int32
	var c0, x, a9, ba, c1, c2, c3, bb, k, c4, c5, aq, ar, bc, bd, be int32
	var bf, bg, s, bh, y, f, bi, bj, bk, bl, bm, c6, c7, c8, c9, bn int32
	var bo, bp, bq, br, F, bs, da, bt, bu, n, db, dc, bv, bw, bx, by int32
	var bz, bA, bB, o, bC, dd, z, de, df, dg, dh, di, bD, bE, bF, bG int32
	var bH, h, bI, dj, as, dk, A, bJ, B, bK, bL, bM, bN, bO, bP, dl int32
	var dm, dn, bQ, i, do, bR, dp, bS, dq, dr, l, G, bT, ds, dt, at int32
	var au, bU, bV, bW, bX, bY, t, bZ, C, b0, b1, b2, b3, b4, b5, b6 int32
	var av, aw, ax, d, e, b7, H, I, b8, b9, p, J, ca, cb, K, cc int32
	var cd, L, ce, cf, N, cg, ch, O, ci, cj, P, Q, du, dv, dw, R int32
	var ck, cl, S, cm, cn, T, co, cp, U, cq, cr, V, cs, ct, cu, D int32
	var cv, dx, dy, dz, ay int64
	_, _, _, _ = cH, cK, db, dw
	W = 0
	cw = m.G0
	b = cw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	X = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	if l3 == W {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto f
	}
	if Y == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 85623
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	cH = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto X
	}
	aO = u + 7248
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 4 {
		goto Z
	}
	aP = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, u+94797, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	cu = m.G1
	Fn5477(m, cu+85618, 135, cu+3391)
	a = m.M
	D = 0
d:
	m.G0 = b + 128
	return D
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 85623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24961
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, Q+94797, b+32)
	a = m.M
	goto f
b:
	aQ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[135])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[136])))
	cP = *(*int32)(unsafe.Add(a, uint32(am)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cO, am, cP)
	a = m.M
	if v == 0 {
		goto ab
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		j = v
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
	j = v
B:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G21
	if cT == cU {
		goto ac
	}
	w = j
	r = 0
	aZ = b + 64 | 4
	a0 = -2147483645
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	c = Fn5470(m, w, aZ, a0)
	a = m.M
	if r == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	if c == 0 {
		goto l
	}
	cV = m.G12
	if g == cV {
		goto D
	}
	cW = m.G11
	if g == cW {
		goto D
	}
	cX = m.G5
	if g != cX {
		goto ae
	}
D:
	cY = m.G12
	a7 = base.B2i32(g == cY)
af:
	if a7 != 0 {
		h = c
		goto E
	}
	a8 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[135])))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[137])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ap, c0)
	a = m.M
	if x == 0 {
		goto ag
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		k = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a9 + 1
	k = x
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c5 = m.G21
	if c4 == c5 {
		goto ah
	}
	bg = b + 68
	s = 0
	bh = -2147483647
	y = k
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	f = Fn5470(m, y, bg, bh)
	a = m.M
	if s == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	bm = 137
	if f == 0 {
		d = bm
		e = c
		goto a
	}
	c6 = m.G12
	if f == c6 {
		goto H
	}
	c7 = m.G11
	if f == c7 {
		goto H
	}
	c8 = m.G5
	if f != c8 {
		goto aj
	}
H:
	c9 = m.G12
	bo = base.B2i32(f == c9)
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if bo != 0 {
		h = c
		goto E
	}
	br = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[138])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[139])))
	if bs < 1 {
		goto J
	}
	da = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if da != 28 {
		goto J
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[139]))) = bu
	n = *(*int32)(unsafe.Add(a, uint32(bt+858884+bu<<2)+1556))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(n))) = ay
	db = m.Env.PyObject_Init(m, n, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	o = n
al:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
am:
	dd = m.G2
	z = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144])))
	bD = Fn5639(m, de, dd+2979, df, o, dg, dh, di)
	a = m.M
	if bD == 0 {
		B = o
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	h = bD
E:
	bI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[135])))
	as = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[145])))
	dk = *(*int32)(unsafe.Add(a, uint32(as)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dj, as, dk)
	a = m.M
	if A == 0 {
		goto an
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		i = A
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ + 1
	i = A
M:
	do = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[146])))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bS == 0 {
		goto ao
	}
	dq = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, i, bR)
	a = m.M
	l = dq
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto aq
	}
	if 1073741823 < G {
		goto N
	}
	bT = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	ds = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dt = m.G21
	if ds == dt {
		goto ar
	}
	bY = b + 68
	t = 0
	bZ = -2147483646
	C = l
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	b0 = Fn5470(m, C, bY, bZ)
	a = m.M
	if t == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if b0 != 0 {
		H = b0
		I = h
		goto at
	}
	d = 139
	e = h
a:
	b7 = m.G1
	Fn5477(m, b7+85618, d, b7+3391)
	a = m.M
	H = 0
	I = e
at:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		p = H
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		p = H
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = H
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto t
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		D = p
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		D = p
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		D = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = p
	goto d
v:
	switch l2 + -4 {
	case 0:
		ah = W
		goto P
	case 1:
		goto au
	default:
		goto W
	}
w:
	cx = m.G1
	cy = Fn5627(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cx+85623)
	a = m.M
	if cy < 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE != 0 {
		q = aE
		goto av
	}
	cz = m.G11
	aF = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aF {
		goto aw
	}
	cA = m.G11
	*(*int32)(unsafe.Add(a, uint32(cA))) = aF + 1
aw:
	aG = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	q = aG
av:
	if 3 < uint32(l2) {
		g = q
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cB != 0 {
		goto ax
	}
	P = l2
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	goto y
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto z
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto A
ax:
	ae = l2 + 1
	if ae == 4 {
		g = q
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b+96+ae<<2)))
	if cC == 0 {
		P = ae
		goto e
	}
	af = l2 + 2
	if af == 4 {
		g = q
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if cD == 0 {
		P = af
		goto e
	}
	ag = l2 + 3
	if ag == 4 {
		g = q
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+96+ag<<2)))
	if cE == 0 {
		P = ag
		goto e
	}
	g = q
	goto b
P:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if ah != 0 {
		g = ah
		goto b
	}
	cF = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aM {
		goto aH
	}
	cG = m.G11
	*(*int32)(unsafe.Add(a, uint32(cG))) = aM + 1
aH:
	aN = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	g = aN
	goto b
au:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aH + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ah = E
	goto P
X:
	aO = u + 7675
	goto Y
Z:
	aP = 4
	goto aa
l:
	a6 = m.G1
	Fn5477(m, a6+85618, 136, a6+3391)
	a = m.M
	p = 0
	goto p
ab:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto aJ
	}
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aT, cR)
	a = m.M
	if cS == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	aU = Fn5484(m, am)
	a = m.M
	if aU == 0 {
		goto l
	}
	j = aU
	goto B
ac:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV + 1
aK:
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aW {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
aL:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto Q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	w = an
	r = ao
	aZ = b + 64
	a0 = 4
	goto ad
ae:
	a5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= a5 {
		a7 = a5
		goto af
	}
	d = 137
	e = c
	goto a
u:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	d = aw
	e = ax
	goto a
an:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto R
	}
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bP, dm)
	a = m.M
	if dn != 0 {
		goto aM
	}
	d = 139
	e = h
	goto a
n:
	bK = 138
	bL = m.G1
	Fn5477(m, bL+31964, bK, bL+3391)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		d = bK
		e = c
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	bO = 138
	if bN == 0 {
		av = B
		aw = bO
		ax = c
		goto u
	}
	d = bO
	e = c
	goto a
ag:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto S
	}
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, ba, c2)
	a = m.M
	if c3 != 0 {
		goto aN
	}
	d = 137
	e = c
	goto a
S:
	bb = Fn5484(m, ap)
	a = m.M
	if bb != 0 {
		k = bb
		goto F
	}
	d = 137
	e = c
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc + 1
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bd + 1
aP:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto T
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	bg = b + 64
	s = ar
	bh = 2
	y = aq
	goto ai
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		d = bm
		e = c
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	bB = 137
	if bA == 0 {
		av = f
		aw = bB
		ax = c
		goto u
	}
	d = bB
	e = c
	goto a
aj:
	bn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bn < 0 {
		goto aQ
	}
	bo = bn
	goto ak
J:
	dc = *(*int32)(unsafe.Add(a, uint32(F)+152))
	bv = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if bv != 0 {
		o = bv
		goto al
	}
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		B = bw
		goto n
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	B = by
	goto n
R:
	bQ = Fn5484(m, as)
	a = m.M
	if bQ != 0 {
		i = bQ
		goto M
	}
	d = 139
	e = h
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ao:
	dr = m.Env.PyObject_GetAttr(m, i, bR)
	a = m.M
	l = dr
	goto ap
aq:
	if G <= 1073741823 {
		goto aR
	}
	d = 139
	e = h
	goto a
ar:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bV {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bV + 1
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto U
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bY = b + 64
	t = au
	bZ = 3
	C = at
	goto as
aR:
	b5 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	b6 = 139
	if b5 != 0 {
		d = b6
		e = h
		goto a
	}
	av = i
	aw = b6
	ax = h
	goto u
}
func Fn5663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, aN, cW, S, aO, ag, aP, ah, aQ, cX, cY, ai, aR, aj, aS int32
	var T, cZ, c0, c1, c2, c3, aT, ak, al, aU, c4, aV, aW, am, z, A int32
	var c5, c6, c7, c8, aX, c9, aY, aZ, a0, da, an, db, K, a1, a2, dc int32
	var dd, de, a3, g, df, a4, dg, a5, dh, di, e, U, a6, a7, dj, dk int32
	var a8, a9, ba, ao, bb, bc, bd, be, B, dl, ap, t, dm, bf, aq, bg int32
	var ar, bh, dn, as, k, l, bi, do, at, dp, L, bj, bk, dq, dr, ds int32
	var bl, h, dt, bm, du, bn, dv, dw, n, V, bo, dx, dy, au, av, bp int32
	var bq, br, bs, i, p, bt, bu, dz, u, bv, v, bw, bx, by, bz, bA int32
	var bB, bC, dA, aw, dB, N, bD, bE, dC, dD, dE, bF, o, dF, bG, dG int32
	var bH, dH, dI, j, ax, bI, bJ, dJ, bK, dK, bL, dL, dM, C, dN, dO int32
	var ay, az, bM, bN, bO, bP, O, bQ, D, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, dP, c, dQ, w, dR, f, dS, dT int32
	var dU, P, aA, aB, b6, b7, aC, aD, b8, aE, dV, aF, b9, dW, ca, aG int32
	var cb, aH, aI, cc, cd, aJ, ce, dX, d, W, dY, dZ, cf, aK, X, Y int32
	var cg, ch, ci, cj, ck, E, F, cl, Z, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, aL, aM, G, H, I, J, cv, aa, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, x, y, cJ, q, r, cK, cL, s, ab int32
	var cM, cN, ac, cO, cP, Q, ad, d0, d1, d2, ae, cQ, cR, af, cS, cT int32
	var cU, R int32
	var d3 int64
	_, _ = c1, d2
	cV = m.G0
	b = cV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	d3 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d3
	if l3 == 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto C
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto D
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 33927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24961
	cZ = m.G10
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, T+94797, b)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cT
	if cT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	cU = m.G1
	Fn5477(m, cU+33922, 225, cU+3391)
	a = m.M
	R = 0
g:
	m.G0 = b + 80
	return R
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 33927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 24961
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, ad+94797, b+32)
	a = m.M
	goto e
Z:
	Q = z + 2
	goto d
aa:
	Q = z + 3
	goto d
h:
	c9 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c9 != aZ {
		goto ab
	}
	a0 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[135])))
	an = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[149])))
	db = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, da, an, db)
	a = m.M
	if K == 0 {
		goto ac
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a1 {
		g = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a1 + 1
	g = K
E:
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[150])))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a5 == 0 {
		goto ad
	}
	dh = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	e = dh
ae:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto af
	}
	if 1073741823 < U {
		goto F
	}
	a6 = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a8 = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, dk, b+64, int32(-2147483646), a8)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto m
	}
	ao = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		bc = ao
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb
ah:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a9 != 0 {
		s = a9
		goto i
	}
	x = a8
	y = 228
c:
	cJ = m.G1
	Fn5477(m, cJ+33922, y, cJ+3391)
	a = m.M
	q = x
	r = 0
j:
	if q == 0 {
		s = r
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		s = r
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		s = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		R = s
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		R = s
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cP
	if cP != 0 {
		R = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	R = s
	goto g
G:
	aT = (2 - l2) & 3
	if aT == 0 {
		am = l2
		goto ai
	}
	ak = l2
	al = b + 56 + l2<<2
	aU = aT
aj:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c4 == 0 {
		Q = ak
		goto d
	}
	aV = ak + 1
	aW = aU + -1
	if aW != 0 {
		ak = aV
		al = al + 4
		aU = aW
		goto aj
	}
	am = aV
ai:
	if uint32(l2+1) < 3 {
		goto h
	}
	z = am
	A = b + 56 + am<<2
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c5 == 0 {
		Q = z
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c6 != 0 {
		goto al
	}
	Q = z + 1
	goto d
W:
	c2 = m.G1
	c3 = Fn5627(m, l3, aO, b+64, b+56, l2, S, c2+33927)
	a = m.M
	if c3 < 0 {
		goto e
	}
	goto G
C:
	if l2 != 2 {
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto h
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	cX = m.G1
	cY = Fn5627(m, l3, aO, b+64, b+56, l2, S, cX+33927)
	a = m.M
	if cY < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
X:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto D
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c7 == 0 {
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c8 == 0 {
		goto aa
	}
	aX = z + 4
	if aX != 2 {
		z = aX
		A = A + 16
		goto ak
	}
	goto h
o:
	x = 0
	y = 228
	goto c
H:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	x = cG
	y = cI
	goto c
p:
	cv = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = as
	if aa == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if H == 0 {
		x = G
		y = J
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		x = G
		y = J
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		x = G
		y = J
		goto c
	}
	cG = G
	cH = H
	cI = J
	goto H
u:
	G = v
	H = aL
	I = 0
	J = aM
	goto p
I:
	aL = 0
	aM = 234
	goto u
af:
	if 1073741823 < U {
		goto o
	}
	cs = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cs
	ct = 228
	cu = 0
	if cs != 0 {
		x = cu
		y = ct
		goto c
	}
	cG = cu
	cH = g
	cI = ct
	goto H
ab:
	be = b + 68
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ap = dl
aq:
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	if t == 0 {
		goto ar
	}
	dm = m.G5
	if t != dm {
		goto as
	}
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bf != 0 {
		ap = bf
		goto aq
	}
	aq = 0
	as = aq
	k = aq
	l = aq
at:
	bi = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[135])))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[149])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, do, at, dp)
	a = m.M
	if L == 0 {
		goto au
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		h = L
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bj + 1
	h = L
J:
	dt = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[152])))
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bn == 0 {
		goto av
	}
	dv = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	n = dv
aw:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto ax
	}
	if 1073741823 < V {
		goto K
	}
	bo = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G21
	if dx == dy {
		goto ay
	}
	i = 0
	p = n
	bt = -2147483647
	bu = be
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	dz = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[153])))
	if u == 0 {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + 1
aB:
	v = m.Env.PyObject_Vectorcall(m, p, bu, bt, u)
	a = m.M
	if i == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	if v == 0 {
		goto b
	}
	bC = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[135])))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[152])))
	dB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aw, dB)
	a = m.M
	if N == 0 {
		goto aC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		o = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	o = N
N:
	dF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[154])))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bH == 0 {
		goto aD
	}
	dH = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, o, bG)
	a = m.M
	j = dH
aE:
	ax = 234
	if j != 0 {
		goto aF
	}
	G = v
	H = 0
	I = o
	J = ax
	goto p
ac:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aG
	}
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a2, dd)
	a = m.M
	if de == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	a3 = Fn5484(m, an)
	a = m.M
	if a3 == 0 {
		goto o
	}
	g = a3
	goto E
ad:
	di = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	e = di
	goto ae
as:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bg + 1
aH:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bh {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bh + 1
aI:
	dn = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	as = t
	k = ar
	l = dn
	goto at
w:
	cl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = as
	if Z == 0 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cm {
		goto x
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if k == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if l == 0 {
		q = E
		r = F
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cq {
		q = E
		r = F
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cr
	if cr != 0 {
		q = E
		r = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = E
	r = F
	goto j
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if b5 != 0 {
		goto aJ
	}
	c = 0
aK:
	dQ = m.G67
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = m.G24
	if c == w {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(dR)))
	if c == f {
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+84))
	if -1 < dT {
		goto O
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dU&64 == 0 {
		goto O
	}
	if w == 0 {
		goto aL
	}
	P = 1
	if c == w {
		d = P
		goto a
	}
	if c == f {
		d = P
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aA != 0 {
		goto aM
	}
	aB = c
aN:
	if aB == 0 {
		goto aO
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if b6 != w {
		aB = b6
		goto aN
	}
	d = P
a:
	W = d
z:
	cf = W
aP:
	if cf != 0 {
		goto k
	}
	aK = 0
	G = aK
	H = aK
	I = aK
	J = 230
	goto p
au:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aQ
	}
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bk, dr)
	a = m.M
	if ds == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bl = Fn5484(m, at)
	a = m.M
	if bl == 0 {
		goto b
	}
	h = bl
	goto J
av:
	dw = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	n = dw
	goto aw
P:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto b
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if i == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto b
	}
	b4 = i
	goto P
ax:
	if 1073741823 < V {
		goto b
	}
	bZ = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ == 0 {
		b4 = h
		goto P
	}
	goto b
ay:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
aS:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	i = av
	p = au
	bt = 2
	bu = b + 64
	goto az
aC:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aT
	}
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bE, dD)
	a = m.M
	if dE == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bF = Fn5484(m, aw)
	a = m.M
	if bF == 0 {
		goto I
	}
	o = bF
	goto N
aD:
	dI = m.Env.PyObject_GetAttr(m, o, bG)
	a = m.M
	j = dI
	goto aE
aF:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	dJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[155])))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bL == 0 {
		goto aU
	}
	dL = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, v, bK)
	a = m.M
	C = dL
aV:
	if C == 0 {
		aL = j
		aM = ax
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = m.G21
	if dN == dO {
		goto aW
	}
	O = j
	bQ = -2147483647
	D = 0
	bR = be
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bS = Fn5470(m, O, bR, bQ)
	a = m.M
	if D == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto A
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	if bS != 0 {
		E = v
		F = bS
		goto w
	}
	aL = 0
	aM = ax
	goto u
aU:
	dM = m.Env.PyObject_GetAttr(m, v, bK)
	a = m.M
	C = dM
	goto aV
aW:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bM {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
aY:
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	O = ay
	bQ = 2
	D = az
	bR = b + 64
	goto aX
aJ:
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	c = dP
	goto aK
k:
	X = *(*int32)(unsafe.Add(a, uint32(B)+88))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = Y
	if X == Y {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		E = Y
		F = ci
		goto w
	}
	ck = m.G11
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	E = Y
	F = ck
	goto w
O:
	dY = m.Env.PyErr_GivenExceptionMatches(m, c, w)
	a = m.M
	if dY != 0 {
		goto k
	}
	dZ = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	cf = dZ
	goto aP
aL:
	ca = 1
	if c == f {
		d = ca
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aG == 0 {
		goto a0
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if 1 <= cb {
		goto a1
	}
	W = 0
	goto z
aO:
	dV = m.G18
	if w == dV {
		d = P
		goto a
	}
	aF = c
a2:
	if aF == 0 {
		goto a3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if b9 != f {
		aF = b9
		goto a2
	}
	d = P
	goto a
aM:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if !(1 <= b7) {
		W = 0
		goto z
	}
	aC = aA + 16
	aD = b7 + -1
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = base.B2i32(b8 == w) | base.B2i32(b8 == f)
	if aE != 0 {
		d = aE
		goto a
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD + -1
		goto a4
	}
	d = aE
	goto a
a3:
	dW = m.G18
	W = base.B2i32(f == dW)
	goto z
a0:
	aJ = c
a5:
	if aJ == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if ce != f {
		aJ = ce
		goto a5
	}
	d = ca
	goto a
a1:
	aH = aG + 16
	aI = cb + -1
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	cd = base.B2i32(cc == f)
	if cc == f {
		d = cd
		goto a
	}
	if aI != 0 {
		aH = aH + 4
		aI = aI + -1
		goto a7
	}
	d = cd
	goto a
a6:
	dX = m.G18
	d = base.B2i32(f == dX)
	goto a
}
func Fn6695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cw, b, aC, J, aD, ad, aE, ae, aF, af, aG, cx, cy, ag, aH int32
	var ah, aI, ai, aJ, K, cz, cA, cB, cC, cD, aK, aL, aj, ak, cE, al int32
	var am, r, s, cF, cG, cH, cI, aM, g, L, an, N, aN, cJ, cK, c int32
	var aO, aP, aQ, aR, cL, aS, cM, aT, cN, cO, q, aU, aV, aW, cP, cQ int32
	var h, cR, ao, ap, O, cS, cT, cU, aX, t, cV, cW, w, aY, aZ, cX int32
	var cY, aq, ar, a0, a1, a2, a3, a4, as, x, a5, y, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, cZ, at, c0, z, bg, bh, c1, c2, c3, bi int32
	var o, c4, c5, au, av, bj, bk, bl, bm, bn, A, u, bo, k, bp, bq int32
	var br, bs, c6, c7, c8, c9, bt, bu, bv, bw, da, db, f, dc, aw, B int32
	var P, dd, de, df, bx, l, dg, ax, Q, dh, di, dj, by, p, bz, dk int32
	var dl, bA, dm, dn, bB, bC, bD, bE, bF, C, D, bG, bH, i, j, n int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, do, dp, ay, az, bQ, bR, bS, bT int32
	var bU, aA, E, bV, F, bW, bX, bY, bZ, b0, b1, b2, b3, b4, dq, b5 int32
	var dr, ds, dt, b6, R, b7, du, b8, dv, b9, ca, cb, cc, cd, S, T int32
	var ce, cf, U, V, d, e, cg, v, G, ch, ci, W, cj, ck, X, cl int32
	var cm, Y, cn, co, H, Z, dw, dx, dy, aa, cp, cq, ab, cr, cs, ac int32
	var ct, cu, cv, I int32
	var dz, dA int64
	_, _ = cB, dy
	aB = 0
	cw = m.G0
	b = cw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	dz = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dA
	if l3 == aB {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto n
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 24961
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+94797, b)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	cv = m.G1
	Fn6578(m, cv+79543, 303, cv+2443)
	a = m.M
	I = 0
f:
	m.G0 = b + 96
	return I
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24961
	dw = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+94797, b+32)
	a = m.M
	goto d
T:
	H = s + 2
	goto c
U:
	H = s + 3
	goto c
V:
	H = l2 + ak
	goto c
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	if L == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 2
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+64))
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483647), aN)
	a = m.M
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
	if c != 0 {
		goto W
	}
	d = 304
	e = g
a:
	cg = m.G1
	Fn6578(m, cg+79543, d, cg+2443)
	a = m.M
	v = 0
	G = e
s:
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		I = v
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cn {
		I = v
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = co
	if co != 0 {
		I = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	I = v
	goto f
u:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		am = l2
		goto X
	}
	aj = b + 56 + l2<<2
	ak = 0
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cE == 0 {
		goto V
	}
	al = ak + 1
	if aL^al != 3 {
		aj = aj + 4
		ak = al
		goto Y
	}
	am = l2 + al
X:
	if uint32(l2) < 3 {
		goto g
	}
	r = b + 56 + am<<2
	s = am
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if cF == 0 {
		H = s
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cG != 0 {
		goto aa
	}
	H = s + 1
	goto c
Q:
	cC = m.G1
	cD = Fn6669(m, l3, aD, b+80, b+56, l2, J, cC+79599)
	a = m.M
	if cD < 0 {
		goto d
	}
	goto u
n:
	if l2 != 3 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	goto g
o:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	cx = m.G1
	cy = Fn6669(m, l3, aD, b+80, b+56, l2, J, cx+79599)
	a = m.M
	if cy < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto o
R:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto p
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cH == 0 {
		goto T
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cI == 0 {
		goto U
	}
	aM = s + 4
	if aM != 3 {
		r = r + 16
		s = aM
		goto Z
	}
	goto g
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	cL = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[159])))
	cM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aT == 0 {
		goto ah
	}
	cN = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, N, aS)
	a = m.M
	q = cN
ai:
	if q != 0 {
		goto aj
	}
	d = 305
	e = c
	goto a
ah:
	cO = m.Env.PyObject_GetAttr(m, N, aS)
	a = m.M
	q = cO
	goto ai
aj:
	aU = m.Env.PySequence_Contains(m, q, c)
	a = m.M
	if 0 <= aU {
		goto ak
	}
	S = q
	T = 305
al:
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		d = T
		e = c
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		d = T
		e = c
		goto a
	}
	U = S
	V = T
l:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	e = c
	goto a
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if aU != 0 {
		goto am
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[160])))
	h = Fn6568(m, cQ)
	a = m.M
	if h != 0 {
		goto an
	}
	d = 306
	e = c
	goto a
ao:
	dq = m.G9
	b5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < b5 {
		goto ap
	}
	dr = m.G9
	*(*int32)(unsafe.Add(a, uint32(dr))) = b5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[161])))
	b6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b6
	R = m.Env.PyObject_VectorcallMethod(m, dt, b+80, int32(-2147483644), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		goto x
	}
	du = m.G9
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = b8
	if b8 != 0 {
		goto x
	}
	dv = m.G9
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
x:
	if R != 0 {
		goto aq
	}
	d = 309
	e = c
	goto a
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dp = m.G21
	if do == dp {
		goto as
	}
	bU = b + 76
	aA = 0
	E = f
	bV = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	F = Fn6570(m, E, bU, bV)
	a = m.M
	Fn6552(m, aA)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	b0 = 308
	if F == 0 {
		d = b0
		e = c
		goto a
	}
	b1 = 0
	Fn6609(m, F, b1, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		d = b0
		e = c
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	b4 = 308
	if b3 != 0 {
		d = b4
		e = c
		goto a
	}
	U = F
	V = b4
	goto l
b:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if i == 0 {
		d = j
		e = c
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		d = j
		e = c
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL == 0 {
		U = i
		V = j
		goto l
	}
	d = j
	e = c
	goto a
am:
	bf = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[162])))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[163])))
	c0 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, at, c0)
	a = m.M
	if z == 0 {
		goto au
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		o = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bg + 1
	o = z
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c5 = m.G21
	if c4 == c5 {
		goto av
	}
	bn = b + 84
	A = o
	u = 0
	bo = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	k = Fn6570(m, A, bn, bo)
	a = m.M
	if u == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if k != 0 {
		goto ax
	}
	d = 307
	e = c
	goto a
an:
	cR = m.G1
	ao = 0
	ap = 306
	O = m.Env.PyObject_Repr(m, c)
	a = m.M
	if O == ao {
		i = ao
		j = ap
		n = h
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[164])))
	cT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cU = m.G20
	if cT == cU {
		t = O
		goto ay
	}
	aX = Fn6687(m, O, cS)
	a = m.M
	if aX == 0 {
		i = ao
		j = ap
		n = h
		goto b
	}
	t = aX
ay:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[165])))
	w = m.Env.PyUnicode_Concat(m, cW, t)
	a = m.M
	if w == 0 {
		i = t
		j = ap
		n = h
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = m.G21
	if cX == cY {
		goto az
	}
	a4 = b + 84
	as = 0
	x = h
	a5 = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	y = Fn6570(m, x, a4, a5)
	a = m.M
	Fn6552(m, as)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	ba = 306
	if y == 0 {
		d = ba
		e = c
		goto a
	}
	bb = 0
	Fn6609(m, y, bb, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		d = ba
		e = c
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	be = 306
	if bd == 0 {
		U = y
		V = be
		goto l
	}
	d = be
	e = c
	goto a
az:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + 1
aC:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a4 = b + 80
	as = ar
	x = aq
	a5 = 2
	goto aA
au:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto J
	}
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bh, c2)
	a = m.M
	if c3 != 0 {
		goto aD
	}
	d = 307
	e = c
	goto a
J:
	bi = Fn6571(m, at)
	a = m.M
	if bi != 0 {
		o = bi
		goto D
	}
	d = 307
	e = c
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
av:
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bk + 1
aF:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bn = b + 80
	A = au
	u = av
	bo = 3
	goto aw
ax:
	c6 = m.G12
	if k == c6 {
		goto L
	}
	c7 = m.G11
	if k == c7 {
		goto L
	}
	c8 = m.G5
	if k != c8 {
		goto aG
	}
L:
	c9 = m.G12
	bu = base.B2i32(k == c9)
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if bu == 0 {
		goto ao
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[160])))
	f = Fn6568(m, db)
	a = m.M
	if f != 0 {
		goto aI
	}
	d = 308
	e = c
	goto a
aG:
	bt = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bt {
		bu = bt
		goto aH
	}
	S = k
	T = 307
	goto al
aI:
	dc = m.G1
	aw = 0
	B = 308
	P = m.Env.PyObject_Repr(m, c)
	a = m.M
	if P == aw {
		i = aw
		j = B
		n = f
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[164])))
	de = *(*int32)(unsafe.Add(a, uint32(P)+4))
	df = m.G20
	if de == df {
		l = P
		goto aJ
	}
	bx = Fn6687(m, P, dd)
	a = m.M
	if bx == 0 {
		i = aw
		j = B
		n = f
		goto b
	}
	l = bx
aJ:
	dg = m.G1
	ax = 0
	Q = m.Env.PyObject_Repr(m, an)
	a = m.M
	if Q == ax {
		D = ax
		goto N
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[164])))
	di = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dj = m.G20
	if di == dj {
		p = Q
		goto aK
	}
	by = Fn6687(m, Q, dh)
	a = m.M
	if by == 0 {
		D = ax
		goto N
	}
	p = by
aK:
	bz = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	bA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bC = 25
	bD = 31
	bE = 2
	bF = 7
	C = Fn6688(m, b+80, 4, dm+dn+47, bB<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(bB)>>(uint(bE)%32))&bF|(bA<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(bA)>>(uint(bE)%32))&bF))
	a = m.M
	if C != 0 {
		goto ar
	}
	D = p
N:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		i = D
		j = B
		n = f
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		i = D
		j = B
		n = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = D
	j = B
	n = f
	goto b
as:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
aL:
	bR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bR {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bR + 1
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bU = b + 72
	aA = az
	E = ay
	bV = 2
	goto at
aq:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cc {
		v = cb
		G = c
		goto s
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc + 1
	v = cd
	G = c
	goto s
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, aD, cA, aj, ak, aE, al, aF, cB, cC, aG, cD, aH, cE, aI int32
	var am, cF, U, cG, cH, cI, V, aJ, aK, W, aL, an, ao, aM, cJ, aN int32
	var cK, aO, r, cL, e, ap, aP, cM, cN, f, aQ, aR, cO, cP, aS, p int32
	var aT, aU, t, cQ, aV, aW, aX, cR, cS, cT, X, aY, aZ, a0, cU, cV int32
	var cW, cX, a1, a2, a3, a4, a5, cY, cZ, c0, c1, a6, a7, a8, c2, a9 int32
	var aq, Y, c3, c4, c5, ba, u, c6, c7, G, bb, bc, bd, c8, c9, H int32
	var be, bf, bg, bh, bi, bj, bk, ar, bl, da, db, bm, bn, bo, Z, dc int32
	var bp, j, as, aa, c, n, s, dd, de, bq, df, at, br, au, bs, av int32
	var bt, aw, bu, bv, dg, dh, di, bw, bx, d, ab, by, bz, dj, bA, dk int32
	var dl, dm, dn, I, ax, bB, bC, do, bD, dp, dq, dr, ds, dt, bE, du int32
	var bF, dv, J, dw, bG, bH, dx, dy, v, ay, bI, bJ, bK, dz, dA, dB int32
	var dC, dD, dE, dF, dG, bL, bM, dH, w, K, bN, bO, bP, bQ, bR, bS int32
	var k, o, bT, dI, az, dJ, L, bU, bV, dK, dL, dM, bW, q, dN, bX int32
	var dO, bY, dP, dQ, l, ac, bZ, b0, aA, dR, b1, b2, N, dS, O, b3 int32
	var b4, dT, dU, aB, aC, b5, b6, b7, b8, b9, x, P, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, dV, dW, dX, dY, dZ, y, z, A, B, ck int32
	var cl, C, D, E, F, cm, cn, ad, ae, af, ag, g, h, i, co, Q int32
	var R, S, cp, cq, cr, cs, ah, ct, cu, ai, cv, cw, T int32
	var d0, d1, d2, cx, cy int64
	var d3 float64
	_, _, _, _ = cI, cQ, cT, dZ
	cz = m.G0
	b = cz - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aD = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	d0 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d0
	if l3 == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto n
	}
	if aj == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 57621
	cQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aV = t + 7248
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto Y
	}
	aW = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto aa
	}
	aX = t + 24961
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, t+94797, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	a0 = m.G1
	Fn6747(m, a0+57611, 71, a0+4249)
	a = m.M
	T = 0
d:
	m.G0 = b + 96
	return T
y:
	if R == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		T = Q
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		T = Q
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		T = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = Q
	goto d
a:
	co = m.G1
	Fn6747(m, co+57611, i, co+4249)
	a = m.M
	Q = 0
	R = g
	S = h
	goto y
ac:
	cU = m.G12
	if p == cU {
		goto z
	}
	cV = m.G11
	if p == cV {
		goto z
	}
	cW = m.G5
	if p != cW {
		goto ad
	}
z:
	cX = m.G12
	a3 = base.B2i32(p == cX)
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if a3 != 0 {
		goto af
	}
	k = f
	o = 0
e:
	bT = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[170])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[171])))
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dI, az, dJ)
	a = m.M
	if L == 0 {
		goto ag
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		q = L
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bU + 1
	q = L
B:
	dN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[172])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bY == 0 {
		goto ah
	}
	dP = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, q, bX)
	a = m.M
	l = dP
ai:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if l == 0 {
		goto aj
	}
	if 1073741823 < ac {
		goto C
	}
	bZ = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if aA == 0 {
		goto D
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if dR == 0 {
		goto D
	}
	b1 = 88
	b2 = m.G5
	N = m.Env.PySlice_New(m, k, b2, b2)
	a = m.M
	if N == 0 {
		y = k
		z = o
		A = l
		B = b1
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	O = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto E
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	if O == 0 {
		y = k
		z = o
		A = l
		B = b1
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dU = m.G21
	if dT == dU {
		goto ak
	}
	b9 = b + 80 | 4
	x = 0
	P = l
	ca = -2147483645
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	cb = Fn6750(m, P, b9, ca)
	a = m.M
	if x == 0 {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto G
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ch
	if ch != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	if cb == 0 {
		goto g
	}
	Q = cb
	R = k
	S = o
	goto y
h:
	cL = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[173])))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		f = ap
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[173])))
	f = cN
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
an:
	aR = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aS = 0
	p = m.Env.PyObject_VectorcallMethod(m, cP, b+80, int32(-2147483646), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if p != 0 {
		goto ac
	}
	g = f
	h = aS
	i = 80
	goto a
v:
	switch l2 + -1 {
	case 0:
		an = 0
		goto I
	case 1:
		goto ao
	default:
		goto V
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
w:
	cB = m.G1
	cC = Fn6797(m, l3, l1+l2<<2, b+80, b+72, l2, aj, cB+57621)
	a = m.M
	if cC < 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG != 0 {
		am = aG
		goto ap
	}
	cD = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aH {
		goto aq
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aH + 1
aq:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	am = aI
ap:
	if l2 != 0 {
		r = am
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cF != 0 {
		r = am
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 57621
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 95378
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, U+94797, b+48)
	a = m.M
	goto n
x:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	goto w
U:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto x
I:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if an != 0 {
		r = an
		goto h
	}
	cJ = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aN {
		goto au
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aN + 1
au:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	r = aO
	goto h
ao:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	an = W
	goto I
W:
	aV = t + 7675
	goto X
Y:
	aW = 1
	goto Z
aa:
	aX = t + 95378
	goto ab
i:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	g = ae
	h = af
	i = ag
	goto a
j:
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		g = D
		h = E
		i = F
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cn
	if cn != 0 {
		g = D
		h = E
		i = F
		goto a
	}
	ad = C
	ae = D
	af = E
	ag = F
	goto i
ad:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ae
	}
	C = p
	D = f
	E = a1
	F = 80
	goto j
g:
	g = k
	h = o
	i = 88
	goto a
f:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if ck <= 1073741823 {
		goto aw
	}
	g = y
	h = z
	i = B
	goto a
af:
	cY = m.G12
	if r == cY {
		goto J
	}
	cZ = m.G11
	if r == cZ {
		goto J
	}
	c0 = m.G5
	if r != c0 {
		goto ax
	}
J:
	c1 = m.G12
	a8 = base.B2i32(r == c1)
ay:
	if a8 != 0 {
		goto az
	}
	c2 = m.G1
	a9 = 83
	aq = 0
	Y = m.Env.PyObject_Repr(m, e)
	a = m.M
	if Y == aq {
		g = f
		h = aq
		i = a9
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[176])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c5 = m.G20
	if c4 == c5 {
		u = Y
		goto aA
	}
	ba = Fn6798(m, Y, c3)
	a = m.M
	if ba == 0 {
		g = f
		h = aq
		i = a9
		goto a
	}
	u = ba
aA:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[177])))
	G = m.Env.PyUnicode_Concat(m, c7, u)
	a = m.M
	if G != 0 {
		goto aB
	}
	y = f
	z = 0
	A = u
	B = 82
	goto f
ax:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if a6 <= a7 {
		a8 = a7
		goto ay
	}
	g = f
	h = a6
	i = 81
	goto a
az:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = m.G30
	if bl == da {
		goto aC
	}
	db = m.G31
	if bl != db {
		goto aD
	}
aC:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		j = e
		as = bm
		aa = bm
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bn + 1
	bo = 0
	j = e
	as = bo
	aa = bo
K:
	c = f
	n = 0
	s = as
t:
	if aa != 0 {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = m.G30
	bq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dd != de {
		goto aF
	}
	if bq <= s {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(df+s<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if br < 1073741824 {
		av = at
		bt = br
		goto L
	}
	aw = at
M:
	d = aw
	ab = s + 1
aG:
	if n == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	dj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[174])))
	if d == bA {
		goto N
	}
	dk = m.G5
	if d == dk {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G20
	if dl != dm {
		goto aH
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != 1 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = I & 32
	bB = int32(uint32(I)>>2) & 7
	if bB == 1 {
		goto aI
	}
	if bB != 2 {
		goto aJ
	}
	if ax == 0 {
		goto aK
	}
	if I&64 != 0 {
		goto aL
	}
	bC = 28
aM:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(d+bC))))
	J = do
m:
	if J != 46 {
		goto l
	}
N:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = m.G34
	dy = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[178])))
	if bH != dx {
		goto aN
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay&1 == 0 {
		goto aO
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		K = v
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
	K = v
O:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		c = K
		n = d
		s = ab
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		c = K
		n = d
		s = ab
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = K
	n = d
	s = ab
	goto t
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	H = Fn6750(m, c9, b+84, -2147483647)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	bg = 82
	if H == 0 {
		g = f
		h = bd
		i = bg
		goto a
	}
	bh = 0
	Fn6799(m, H, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		g = f
		h = bh
		i = bg
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	bk = 82
	ar = 0
	if bj == ar {
		ad = H
		ae = f
		af = ar
		ag = bk
		goto i
	}
	g = f
	h = ar
	i = bk
	goto a
aD:
	Z = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if Z == 0 {
		g = f
		h = 0
		i = 84
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if bp != 0 {
		j = Z
		as = -1
		aa = bp
		goto K
	}
	C = Z
	D = f
	E = 0
	F = 84
	goto j
R:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = c
	o = bS
	goto e
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto aP
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR == 0 {
		bS = d
		goto R
	}
aP:
	k = c
	o = d
	goto e
aQ:
	C = j
	D = c
	E = d
	F = bP
	goto j
k:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		k = c
		o = n
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		k = c
		o = n
		goto e
	}
	bS = n
	goto R
aE:
	bu = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bu != 0 {
		d = bu
		ab = s
		goto aG
	}
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto k
	}
	dg = m.G25
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = Fn6794(m, bv, dh)
	a = m.M
	if di != 0 {
		goto aR
	}
	C = j
	D = c
	E = n
	F = 84
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(av))) = bt + 1
	aw = av
	goto M
aF:
	if bq <= s {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(j+16+s<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bs {
		aw = au
		goto M
	}
	av = au
	bt = bs
	goto L
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
S:
	goto aQ
aH:
	dw = m.Env.PyObject_RichCompare(m, d, bA, int32(3))
	a = m.M
	bG = Fn6800(m, dw)
	a = m.M
	if 0 <= bG {
		goto aS
	}
	bP = 85
	goto S
aJ:
	if ax == 0 {
		goto aT
	}
	if I&64 != 0 {
		goto aU
	}
	bE = 28
aV:
	bF = d + bE
aW:
	dv = *(*int32)(unsafe.Add(a, uint32(bF)))
	J = dv
	goto m
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	J = dt
	goto m
aI:
	if ax == 0 {
		goto aX
	}
	if I&64 != 0 {
		goto aY
	}
	bD = 28
aZ:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d+bD))))
	J = dp
	goto m
aL:
	bC = 20
	goto aM
aX:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	J = dr
	goto m
aY:
	bD = 20
	goto aZ
aT:
	du = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bF = du
	goto aW
aU:
	bE = 20
	goto aV
aS:
	if bG != 0 {
		goto l
	}
	goto N
b:
	if w != 0 {
		K = w
		goto O
	}
	bP = 87
	goto S
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bJ != 0 {
		goto a1
	}
	bM = bL
a2:
	dH = m.Env.PyLong_FromLong(m, bM+1)
	a = m.M
	w = dH
	goto b
aN:
	dE = m.G33
	if bH != dE {
		goto a3
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dF = m.Env.PyFloat_FromDouble(m, base.F64_add(d3, float64(1)))
	a = m.M
	w = dF
	goto b
aO:
	bJ = ay & 2
	bK = int32(uint32(ay) >> 3)
	if bK == 1 {
		goto a0
	}
	if bK != 2 {
		goto a4
	}
	d1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	d2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cx = d1<<30 | d2
	if bJ != 0 {
		goto a5
	}
	cy = cx
a6:
	dz = m.Env.PyLong_FromLongLong(m, cy+1)
	a = m.M
	w = dz
	goto b
a4:
	dA = m.G34
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	w = dD
	goto b
a5:
	cy = 0 - cx
	goto a6
a3:
	dG = m.Env.PyNumber_InPlaceAdd(m, c, v)
	a = m.M
	w = dG
	goto b
a1:
	bM = 0 - bL
	goto a2
ag:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto a7
	}
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bV, dL)
	a = m.M
	if dM == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bW = Fn6754(m, az)
	a = m.M
	if bW == 0 {
		goto g
	}
	q = bW
	goto B
ah:
	dQ = m.Env.PyObject_GetAttr(m, q, bX)
	a = m.M
	l = dQ
	goto ai
D:
	dV = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dV
	dW = m.G1
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, dW+58379, b+32)
	a = m.M
	y = k
	z = o
	A = l
	B = 88
	goto f
aj:
	if 1073741823 < ac {
		goto g
	}
	ci = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	cj = 88
	if ci == 0 {
		ad = q
		ae = k
		af = o
		ag = cj
		goto i
	}
	g = k
	h = o
	i = cj
	goto a
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
a8:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b6 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b6 + 1
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	b9 = b + 80
	x = aC
	P = aB
	ca = 4
	goto al
aw:
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		g = y
		h = z
		i = B
		goto a
	}
	ad = A
	ae = y
	af = z
	ag = B
	goto i
}
func Fn7221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, b, c, av, aw, I, ax, ay, az, J, i, K, aA, aB, aC, L int32
	var N, O, d, z, g, A, P, h, f, j, aD, aE, aF, aG, aH, Q int32
	var B, R, S, aI, T, aJ, aK, C, U, aL, aM, aN, D, V, W, aO int32
	var X, Y, Z, aa, q, r, o, k, s, p, ab, ac, ad, ae, af, ag int32
	var E, t, ah, ai, u, aj, v, ak, al, aP, e, am, aQ, aR, aS, an int32
	var F, aT, aU, aV, ao, aW, aX, G, ap, aq, aY, w, ar, as, l, n int32
	var x, aZ, at, y, H int32
	_, _ = aC, aS
	au = m.G0
	b = au - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch av {
	case 0:
		goto p
	case 1:
		goto q
	default:
		H = 0
	}
i:
	m.G0 = b + 32
	return H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7019(m, l0)
	a = m.M
	H = y
	goto i
a:
	Fn6965(m, n)
	a = m.M
	Fn6965(m, l)
	a = m.M
	x = 0
	Fn6965(m, x)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == x {
		y = x
		goto b
	}
	at = m.G1
	Fn7208(m)
	a = m.M
	Fn7008(m, at+31976, 276, at+4278)
	a = m.M
	y = x
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	if v == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if e != 0 {
		goto r
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 51033
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, am+55760, b+16)
	a = m.M
	l = 0
	n = u
	goto a
c:
	ah = A
	ai = t
	u = d
	aj = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 1
	t = E
	goto c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		y = ad
		goto b
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	y = af
	goto b
d:
	switch r + 1 {
	case 0:
		l = o
		n = k
		goto a
	case 1:
		p = k
		goto f
	default:
		ah = q
		ai = o
		u = k
		aj = s
		goto j
	}
m:
	q = X
	r = Y
	o = 0
	k = Z
	s = aa
	goto d
s:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G31
	if T != aJ {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= g {
		p = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 1
	C = *(*int32)(unsafe.Add(a, uint32(d+g<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= U {
		t = C
		goto c
	}
	ag = U
	E = C
	goto k
g:
	aD = m.Env.PyDict_Size(m, f)
	a = m.M
	if h == aD {
		goto u
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+42663)
	a = m.M
	X = h
	Y = -1
	Z = f
	aa = j
	goto m
q:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if l2 == z {
		l = z
		n = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P == 0 {
		goto s
	}
	h = A
	f = d
	j = P
	goto g
p:
	aw = m.G5
	if l2 == aw {
		goto v
	}
	I = 0
	if l2 == I {
		goto w
	}
	ax = m.G1
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+32934)
	a = m.M
w:
	l = I
	n = 0
	goto a
v:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = K + 85806
		aA = m.G37
		aB = *(*int32)(unsafe.Add(a, uint32(aA)))
		aC = m.Env.PyErr_Format(m, aB, K+9457, b)
		a = m.M
		l = J
		n = 0
		goto a
	}
	L = m.Env.PyDict_Size(m, i)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		h = L
		f = i
		j = 1
		goto g
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = N + O
	h = L
	f = i
	j = O
	goto g
u:
	aH = m.Env.PyDict_Next(m, f, b+20, b+28, b+24)
	a = m.M
	if aH == 0 {
		Q = 0
		q = h
		r = Q
		o = Q
		k = f
		s = j
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		q = h
		r = 1
		o = B
		k = f
		s = j
		goto d
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = R + S
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = h
	r = S
	o = aI
	k = f
	s = j
	goto d
t:
	aL = m.G30
	if T != aL {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM <= g {
		p = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aN+g<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if V < 1073741824 {
		ag = V
		E = D
		goto k
	}
	t = D
	goto c
x:
	W = m.Env.PyIter_Next(m, d)
	a = m.M
	if W != 0 {
		t = W
		goto c
	}
	aO = Fn7204(m)
	a = m.M
	X = A
	Y = aO
	Z = d
	aa = 0
	goto m
r:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&16 == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ao == 0 {
		goto n
	}
	aW = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	G = aW
z:
	if G == 0 {
		l = e
		n = u
		goto a
	}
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	H = G
	goto i
n:
	aX = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	G = aX
	goto z
}
func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, cD, b, aC, aD, ae, af, aE, ag, aF, ah, aG, cE, cF, aH, L int32
	var aI, N, cG, ai, cH, O, aJ, aj, ak, aK, al, aL, P, aM, B, cI int32
	var aN, aO, cJ, cK, cL, c, h, aP, aQ, aR, cM, cN, v, am, aS, aT int32
	var aU, cO, cP, cQ, cR, cS, cT, cU, cV, aV, aW, cW, w, x, cX, cY int32
	var an, ao, aX, aY, aZ, a0, y, a1, C, a2, f, a3, a4, a5, a6, a7 int32
	var a8, a9, cZ, l, c0, ap, t, c1, ba, aq, bb, ar, bc, c2, Q, d int32
	var e, bd, be, c3, c4, D, bf, bg, bh, c5, bi, c6, c7, as, c8, c9 int32
	var bj, da, bk, db, dc, dd, de, z, bl, bm, bn, R, bo, bp, bq, br int32
	var E, bs, bt, F, df, u, n, dg, bu, dh, di, dj, dk, dl, at, bv int32
	var bw, au, dm, bx, av, by, dn, do, aw, dp, S, bz, T, bA, bB, bC int32
	var U, bD, bE, bF, bG, bH, bI, dq, ax, bJ, dr, ds, o, bK, dt, ay int32
	var du, G, bL, bM, V, bN, bO, bP, bQ, az, bR, bS, bT, bU, bV, bW int32
	var dv, dw, dx, bX, bY, bZ, b0, i, dy, dz, aA, aB, b1, b2, b3, b4 int32
	var A, H, b5, b6, I, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var j, k, ci, p, q, r, cj, ck, cl, cm, g, s, W, cn, co, X int32
	var cp, cq, Y, cr, cs, ct, Z, dA, dB, dC, aa, cu, cv, ab, cw, cx int32
	var ac, cy, cz, cA, J, K int32
	var dD, dE, dF, dG, cB, cC int64
	var dH float64
	_, _, _ = cI, cL, dC
	ad = 0
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ad {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto k
	}
	if ae == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 84500
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24961
	cI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aN = B + 7248
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if l2 < 2 {
		goto Z
	}
	aO = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, B+94797, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	cA = m.G1
	Fn8610(m, cA+84487, 60, cA+2627)
	a = m.M
	J = b
	K = 0
g:
	m.G0 = J + 96
	return K
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 84500
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24961
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, Z+94797, b+32)
	a = m.M
	goto k
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = m.G34
	cN = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[181])))
	if aR != cM {
		goto ac
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am&1 == 0 {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		x = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
	x = v
E:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G21
	if cX == cY {
		goto ae
	}
	y = 0
	a1 = b + 84
	C = c
	a2 = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	f = Fn8622(m, C, a1, a2)
	a = m.M
	if y == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if f != 0 {
		goto ag
	}
	a9 = m.G1
	Fn8610(m, a9+84487, 61, a9+2627)
	a = m.M
ah:
	g = b
	s = 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if W == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if X == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if Y == 0 {
		J = g
		K = s
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		J = g
		K = s
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		J = g
		K = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	J = g
	K = s
	goto g
z:
	switch l2 + -2 {
	case 0:
		aj = ad
		goto H
	case 1:
		goto ai
	default:
		goto W
	}
A:
	cE = m.G1
	cF = Fn8688(m, l3, l1+l2<<2, b+80, b+64, l2, ae, cE+84500)
	a = m.M
	if cF < 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH != 0 {
		N = aH
		goto aj
	}
	L = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = L
aj:
	if 1 < uint32(l2) {
		c = N
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cG == 0 {
		ct = l2
		goto D
	}
	ai = l2 + 1
	if ai == 2 {
		c = N
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b+64+ai<<2)))
	if cH == 0 {
		ct = ai
		goto D
	}
	c = N
	goto b
B:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	goto A
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	goto B
V:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	goto C
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	if aj != 0 {
		c = aj
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	c = P
	goto b
ai:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	aj = O
	goto H
X:
	aN = B + 7675
	goto Y
Z:
	aO = 2
	goto aa
c:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto I
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if p == 0 {
		g = q
		s = r
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		g = q
		s = r
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		g = q
		s = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = q
	s = r
	goto h
a:
	ci = m.G1
	Fn8610(m, ci+84487, k, ci+2627)
	a = m.M
	p = j
	q = b
	r = 0
	goto c
J:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	j = cf
	k = cg
	goto a
q:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G21
	if dy == dz {
		goto as
	}
	A = 0
	H = i
	b5 = b + 80 | 4
	b6 = -2147483645
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	I = Fn8622(m, H, b5, b6)
	a = m.M
	if A == 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	cb = 68
	if I == 0 {
		j = o
		k = cb
		goto a
	}
	Fn8697(m, I, 0)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		j = o
		k = cb
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	ce = 68
	if cd != 0 {
		j = o
		k = ce
		goto a
	}
	cf = o
	cg = ce
	ch = I
	goto J
au:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto L
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	b0 = m.G1
	Fn8610(m, b0+84487, 61, b0+2627)
	a = m.M
	goto ah
d:
	if w == 0 {
		goto au
	}
	x = w
	goto E
av:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT != 0 {
		goto aw
	}
	aW = aV
ax:
	cW = m.Env.PyLong_FromLong(m, aW+1)
	a = m.M
	w = cW
	goto d
ac:
	cT = m.G33
	if aR != cT {
		goto ay
	}
	dH = *(*float64)(unsafe.Add(a, uint32(h)+8))
	cU = m.Env.PyFloat_FromDouble(m, base.F64_add(dH, float64(1)))
	a = m.M
	w = cU
	goto d
ad:
	aT = am & 2
	aU = int32(uint32(am) >> 3)
	if aU == 1 {
		goto av
	}
	if aU != 2 {
		goto az
	}
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	cB = dF<<30 | dG
	if aT != 0 {
		goto aA
	}
	cC = cB
aB:
	cO = m.Env.PyLong_FromLongLong(m, cC+1)
	a = m.M
	w = cO
	goto d
az:
	cP = m.G34
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, h, v)
	a = m.M
	w = cS
	goto d
aA:
	cC = 0 - cB
	goto aB
ay:
	cV = m.Env.PyNumber_Add(m, h, v)
	a = m.M
	w = cV
	goto d
aw:
	aW = 0 - aV
	goto ax
ae:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
aC:
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aY + 1
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	y = ao
	a1 = b + 80
	C = an
	a2 = 3
	goto af
ag:
	cZ = m.G5
	if f == cZ {
		goto e
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	ap = c0
aE:
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	if t == 0 {
		goto aF
	}
	c1 = m.G5
	if t != c1 {
		goto aG
	}
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if ba != 0 {
		ap = ba
		goto aE
	}
	aq = 0
	Q = aq
	d = aq
	e = aq
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
aI:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	D = m.Env.PyObject_VectorcallMethod(m, c4, b+80, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if D == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bh = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	bi = b + 84
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[184])))
	c7 = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c6 != as {
		goto aJ
	}
	bj = 24
aK:
	da = m.G34
	bk = *(*int32)(unsafe.Add(a, uint32(da+bj)))
	if bk == 0 {
		goto P
	}
	db = m.G34
	dc = m.T0[bk].(func(*base.Module, int32, int32, int32, int32) int32)(m, db, bi, -2147483646, 0)
	a = m.M
	z = dc
aL:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto Q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if z == 0 {
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Q
	if R == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto s
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	E = 0
	if d == E {
		p = E
		q = b
		r = z
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		p = E
		q = b
		r = z
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		p = E
		q = b
		r = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = E
	q = b
	r = z
	goto c
aM:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto R
	}
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bW, dw)
	a = m.M
	if dx != 0 {
		goto aN
	}
	j = o
	k = 68
	goto a
i:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = Q
	if V == 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	az = 0
	bR = 64
	if d == az {
		j = az
		k = bR
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		j = az
		k = bR
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	bU = 0
	bV = 64
	if bT != 0 {
		j = bU
		k = bV
		goto a
	}
	cf = bU
	cg = bV
	ch = d
	goto J
e:
	dq = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[185])))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bJ {
		o = ax
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bJ + 1
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[185])))
	o = ds
aO:
	bK = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[186])))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[187])))
	du = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ay, du)
	a = m.M
	if G == 0 {
		goto aM
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		i = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bL + 1
	i = G
	goto q
aG:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bb + 1
aP:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bc {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc + 1
aQ:
	c2 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	Q = t
	d = c2
	e = ar
	goto aH
O:
	F = *(*int32)(unsafe.Add(a, uint32(l)+88))
	df = m.G24
	if F == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int32)(unsafe.Add(a, uint32(df)))
	if u != n {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	T = F
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = Q
	if U == 0 {
		goto x
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if d == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
P:
	dd = m.G34
	de = m.Env.PyObject_VectorcallDict(m, dd, bi, int32(-2147483646), int32(0))
	a = m.M
	z = de
	goto aL
aJ:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+85)))
	if c8&8 == 0 {
		goto P
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+28))
	bj = c9
	goto aK
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+84))
	if bu&67108864 == 0 {
		goto aT
	}
	dh = Fn8630(m, u, n)
	a = m.M
	aw = dh
S:
	if aw == 0 {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)+88))
	S = dp
T:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = bz
	if S == bz {
		goto w
	}
	T = S
	goto aS
aT:
	di = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+84))
	if -1 < dj {
		goto j
	}
	if -1 < bu {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if dk&1073741824 == 0 {
		goto j
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dl&64 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if at == 0 {
		goto aU
	}
	bv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bv < 1 {
		goto i
	}
	bw = bv
	au = at + 16
aV:
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	if dm == n {
		S = F
		goto T
	}
	bx = bw + -1
	if bx == 0 {
		goto i
	}
	bw = bx
	au = au + 4
	goto aV
j:
	do = m.Env.PyErr_GivenExceptionMatches(m, u, n)
	a = m.M
	aw = do
	goto S
aU:
	av = u
aW:
	if av == 0 {
		goto aX
	}
	by = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if by != n {
		av = by
		goto aW
	}
	S = F
	goto T
aX:
	dn = m.G18
	aw = base.B2i32(n == dn)
	goto S
R:
	bX = Fn8632(m, ay)
	a = m.M
	if bX != 0 {
		i = bX
		goto q
	}
	j = o
	k = 68
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
as:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
aZ:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	A = aB
	H = aA
	b5 = b + 80
	b6 = 4
	goto at
}
func Fn9547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, c1, b, c2, az, aA, a2, c3, c4, v, ab, c5, c6, c7, ac, a3 int32
	var t, a4, a5, c8, c9, f, a6, a7, a8, a9, ad, da, db, dc, ba, bb int32
	var bc, dd, de, bd, be, ae, bf, df, aB, af, bg, dg, bh, aC, bi, bj int32
	var J, dh, di, dj, dk, bk, bl, dl, dm, dn, ag, bm, ah, bn, aD, bo int32
	var bp, bq, br, aE, K, L, N, bs, bt, l, bu, bv, do, dp, ai, w int32
	var bw, dq, B, dr, O, bx, ds, dt, by, bz, bA, bB, bC, bD, bE, c int32
	var e, d, bF, du, aF, dv, P, bG, bH, dw, dx, dy, bI, o, bJ, bK int32
	var dz, dA, bL, Q, bM, bN, bO, dB, dC, aG, aH, bP, bQ, bR, bS, bT int32
	var R, C, bU, g, bV, bW, bX, bY, bZ, b0, dD, dE, dF, dG, b1, b2 int32
	var b3, x, b4, dH, dI, dJ, dK, b5, b6, b7, b8, b9, ca, dL, aI, dM int32
	var S, cb, cc, dN, dO, dP, cd, q, dQ, ce, dR, cf, dS, dT, p, cg int32
	var ch, ci, cj, dU, dV, ck, T, cl, cm, dW, dX, aJ, aK, cn, co, cp int32
	var cq, D, cr, U, cs, r, ct, cu, cv, cw, cx, cy, V, cz, cA, aL int32
	var aM, aj, cB, cC, dY, dZ, d0, d1, d2, cD, n, aN, W, aO, aP, aQ int32
	var aR, aS, aT, cE, cF, aU, aV, aW, aX, aY, aZ, a0, ak, al, am, an int32
	var ao, ap, aq, cG, cH, E, F, u, G, H, I, cI, cJ, ar, as, at int32
	var au, av, cK, cL, X, Y, Z, aw, cM, ax, h, i, j, k, cN, cO int32
	var y, z, A, cP, cQ, cR, cS, cT, cU, cV, cW, s, ay, cX, cY, cZ int32
	var c0, aa int32
	var d3 int64
	_, _, _, _, _ = c7, dc, dk, dn, d2
	a1 = 0
	c1 = m.G0
	b = c1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	c2 = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d3
	if l3 == a1 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad + 22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad + 95378
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ad+94797, b+48)
	a = m.M
c:
	cZ = m.G1
	c0 = 0
	Fn9497(m, cZ+c0, 105, cZ+4169)
	a = m.M
	aa = c0
e:
	m.G0 = b + 112
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		aa = s
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		aa = s
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cY
	if cY != 0 {
		aa = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aa = s
	goto e
S:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G31
	if bc == dd {
		goto T
	}
	de = m.G30
	if bc != de {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bd != 3 {
		J = bd
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bf {
		aB = be
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bf + 1
	df = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = df
V:
	af = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bg {
		bh = aB
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bg + 1
	dg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = dg
W:
	aC = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bi <= 1073741823 {
		bp = ae
		bq = bi
		br = af
		aE = aC
		goto t
	}
	K = ae
	L = af
	N = aC
u:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		c = K
		e = L
		d = N
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt == 0 {
		bB = K
		bC = f
		bD = L
		bE = N
		goto v
	}
	c = K
	e = L
	d = N
f:
	bF = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[191])))
	aF = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[192])))
	dv = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, du, aF, dv)
	a = m.M
	if P == 0 {
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		o = P
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
	o = P
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
Y:
	bK = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bL = 0
	Q = m.Env.PyObject_VectorcallMethod(m, dA, b+104, int32(-2147483646), bL)
	a = m.M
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
	if Q != 0 {
		goto Z
	}
	bO = 0
	aN = bL
	W = o
	aO = bO
	aP = bO
	aQ = d
	aR = 107
	aS = e
	aT = c
y:
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aU = aT
	aV = aO
	aW = aN
	aX = aS
	aY = aQ
	aZ = aP
	a0 = aR
aa:
	if aZ == 0 {
		E = aU
		F = aV
		u = aW
		G = aX
		H = aY
		I = a0
		goto g
	}
	ak = aU
	al = aV
	am = aW
	an = aX
	ao = aY
	ap = aZ
	aq = a0
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cG {
		E = ak
		F = al
		u = am
		G = an
		H = ao
		I = aq
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH
	if cH != 0 {
		E = ak
		F = al
		u = am
		G = an
		H = ao
		I = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	E = ak
	F = al
	u = am
	G = an
	H = ao
	I = aq
g:
	if u == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if F == 0 {
		X = E
		Y = G
		Z = H
		aw = I
		goto j
	}
	ar = E
	as = F
	at = G
	au = H
	av = I
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cK {
		X = ar
		Y = at
		Z = au
		aw = av
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cL
	if cL != 0 {
		X = ar
		Y = at
		Z = au
		aw = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = ar
	Y = at
	Z = au
	aw = av
j:
	cM = m.G1
	ax = 0
	Fn9497(m, cM+ax, aw, cM+4169)
	a = m.M
	if X == ax {
		y = ax
		z = Y
		A = Z
		goto k
	}
	h = X
	i = ax
	j = Y
	k = Z
a:
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		y = i
		z = j
		A = k
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		y = i
		z = j
		A = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = i
	z = j
	A = k
k:
	if z == 0 {
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if A == 0 {
		s = y
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		s = y
		goto d
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		s = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = y
	goto d
ad:
	if v == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a4 + 1
ae:
	a5 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	f = m.Env.PyObject_VectorcallMethod(m, c9, b+104, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if f != 0 {
		goto S
	}
	a8 = m.G1
	a9 = 0
	Fn9497(m, a8+a9, 106, a8+4169)
	a = m.M
	s = a9
	goto d
q:
	if l2 != 1 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a3 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	t = ac
	goto m
r:
	c3 = m.G1
	c4 = Fn9536(m, l3, l1+l2<<2, b+104, b+100, l2, az, c3+22)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c4 < 0 {
		goto ad
	}
	if l2 != 0 {
		t = v
		goto m
	}
	if v != 0 {
		t = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab + 95378
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, ab+94797, b+80)
	a = m.M
	goto c
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a2 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto r
h:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto B
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cV = m.G1
	cW = 0
	Fn9497(m, cV+cW, 106, cV+4169)
	a = m.M
	s = cW
	goto d
n:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	dY = Fn9549(m)
	a = m.M
	if dY != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	dZ = m.G1
	d0 = m.G24
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, dZ+48057, b+32)
	a = m.M
ah:
	cD = 106
	n = 0
	if w == n {
		aU = n
		aV = n
		aW = n
		aX = n
		aY = n
		aZ = aj
		a0 = cD
		goto aa
	}
	aN = n
	W = w
	aO = n
	aP = aj
	aQ = n
	aR = cD
	aS = n
	aT = n
	goto y
v:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	c = bB
	e = bD
	d = bE
	goto f
U:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	w = m.T0[ai].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if w != 0 {
		goto ai
	}
	bw = 0
	aL = bw
	aM = do + 24961
	aj = bw
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq + 1
	K = bp
	L = br
	N = aE
	goto u
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bm {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm + 1
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bn {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + 1
al:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= bo {
		K = ag
		L = ah
		N = aD
		goto u
	}
	bp = ag
	bq = bo
	br = ah
	aE = aD
	goto t
s:
	if J < 4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dh = m.G1
	di = m.G24
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, dh+94881, b)
	a = m.M
	goto h
T:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bj == 3 {
		goto aj
	}
	J = bj
	goto s
am:
	if J < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bk = m.G1
	if J == 1 {
		goto an
	}
	bl = 24961
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk + bl
	dl = m.G24
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, bk+48057, b+16)
	a = m.M
	goto h
an:
	bl = 95378
	goto ao
ai:
	dq = m.G1
	B = m.T0[ai].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if B == 0 {
		aL = 1
		aM = dq + 95378
		aj = 0
		goto n
	}
	dr = m.G1
	O = m.T0[ai].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if O == 0 {
		aL = 2
		aM = dr + 24961
		aj = B
		goto n
	}
	bx = 0
	ds = m.T0[ai].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	dt = Fn9548(m, ds)
	a = m.M
	if !(bx <= dt) {
		by = 0
		aN = O
		W = w
		aO = l
		aP = B
		aQ = bx
		aR = 106
		aS = by
		aT = by
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(bz <= 1073741823) {
		c = w
		e = B
		d = O
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		c = w
		e = B
		d = O
		goto f
	}
	bB = w
	bC = l
	bD = B
	bE = O
	goto v
b:
	cz = m.G1
	cA = 0
	Fn9497(m, cz+cA, 107, cz+4169)
	a = m.M
	h = c
	i = cA
	j = e
	k = d
	goto a
X:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dw = m.G15
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bH, dx)
	a = m.M
	if dy == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn9494(m, aF)
	a = m.M
	if bI == 0 {
		goto b
	}
	o = bI
	goto w
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dC = m.G21
	if dB == dC {
		goto aq
	}
	bT = b + 108
	R = o
	C = 0
	bU = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	g = Fn9492(m, R, bT, bU)
	a = m.M
	if C == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto E
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto F
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
F:
	if g == 0 {
		goto b
	}
	dD = m.G12
	if g == dD {
		goto G
	}
	dE = m.G11
	if g == dE {
		goto G
	}
	dF = m.G5
	if g != dF {
		goto as
	}
G:
	dG = m.G12
	b3 = base.B2i32(g == dG)
at:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if b3 == 0 {
		goto au
	}
	if 1073741823 < x {
		goto H
	}
	b4 = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	dH = m.G12
	if e == dH {
		goto I
	}
	dI = m.G11
	if e == dI {
		goto I
	}
	dJ = m.G5
	if e != dJ {
		goto av
	}
I:
	dK = m.G12
	b6 = base.B2i32(e == dK)
aw:
	if b6 != 0 {
		goto ax
	}
	b7 = m.G12
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		h = c
		i = b7
		j = e
		k = d
		goto a
	}
	b9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	h = c
	i = b9
	j = e
	k = d
	goto a
aq:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bP + 1
ay:
	bQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bQ + 1
az:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bT = b + 104
	R = aG
	C = aH
	bU = 2
	goto ar
as:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b1 <= b2 {
		b3 = b2
		goto at
	}
	E = c
	F = b1
	u = g
	G = e
	H = d
	I = 107
	goto g
av:
	b5 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if b5 < 0 {
		goto b
	}
	b6 = b5
	goto aw
au:
	if 1073741823 < x {
		h = c
		i = g
		j = e
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	if x == 1073741823 {
		h = c
		i = g
		j = e
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		h = c
		i = g
		j = e
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = c
	i = g
	j = e
	k = d
	goto a
ax:
	ca = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[191])))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[195])))
	dM = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aI, dM)
	a = m.M
	if S == 0 {
		goto aA
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		q = S
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cb + 1
	q = S
K:
	dQ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[196])))
	dR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if cf == 0 {
		goto aB
	}
	dS = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, q, ce)
	a = m.M
	p = dS
aC:
	if p != 0 {
		goto aD
	}
	ar = c
	as = q
	at = e
	au = d
	av = 107
	goto ac
aA:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aE
	}
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, cc, dO)
	a = m.M
	if dP == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	cd = Fn9494(m, aI)
	a = m.M
	if cd == 0 {
		goto b
	}
	q = cd
	goto K
aB:
	dT = m.Env.PyObject_GetAttr(m, q, ce)
	a = m.M
	p = dT
	goto aC
aD:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ci + 1
aF:
	cj = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	ck = 0
	T = m.Env.PyObject_VectorcallMethod(m, dV, b+104, int32(-2147483646), ck)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto M
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if T == 0 {
		ak = c
		al = ck
		am = 0
		an = e
		ao = d
		ap = p
		aq = 107
		goto ab
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dX = m.G21
	if dW == dX {
		goto aG
	}
	D = 0
	cr = b + 108
	U = p
	cs = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	r = Fn9492(m, U, cr, cs)
	a = m.M
	if D == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		goto N
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if r == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		h = c
		i = r
		j = e
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	if V == 1073741823 {
		h = c
		i = r
		j = e
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		h = c
		i = r
		j = e
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = c
	i = r
	j = e
	k = d
	goto a
aG:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cn + 1
aI:
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < co {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = co + 1
aJ:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		goto P
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	D = aK
	cr = b + 104
	U = aJ
	cs = 2
	goto aH
}
func Fn9942(m *base.Module, l0 int32) int32 {
	a := m.M
	var ca, i, cb, av, cc, cd, ce, aw, ax, E, F, ay, az, aA, aB, aC int32
	var aD, T, cf, cg, ch, ci, U, aE, V, aF, cj, aG, W, ck, X, cl int32
	var aH, Y, aI, aJ, Z, aK, aL, y, aM, cm, aN, cn, G, aa, aO, co int32
	var aP, aQ, aR, aS, cp, aT, e, f, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var ab, dk, dl, dm, dn, ac, do, dp, aU, dq, dr, h, aV, ds, aW, dt int32
	var aX, du, aY, dv, aZ, dw, a0, dx, a1, dy, a2, dz, a3, dA, a4, dB int32
	var a5, dC, a6, dD, a7, dE, a8, dF, a9, dG, ba, dH, bb, dI, bc, dJ int32
	var dK, dL, u, bd, dM, dN, dO, be, bf, v, bg, dP, dQ, dR, bh, bi int32
	var H, I, bj, bk, k, c, b, dS, dT, dU, dV, dW, z, A, dX, J int32
	var bl, dY, K, ad, B, ae, af, ag, dZ, d0, d1, d2, d3, bm, bn, ah int32
	var bo, d4, L, bp, l, ai, p, bq, j, br, bs, aj, bt, bu, bv, bw int32
	var bx, by, d5, d6, bz, bA, bB, w, d, x, N, bC, bD, bE, bF, bG int32
	var bH, d7, q, O, bI, bJ, d8, n, bK, d9, P, ak, C, al, am, an int32
	var ea, bL, bM, D, ao, eb, ap, bN, bO, bP, r, ec, ed, bQ, aq, ar int32
	var ee, o, Q, as, R, bR, bS, at, s, bT, bU, bV, bW, bX, ef, eg int32
	var bY, eh, bZ, b0, g, ei, ej, b1, t, ek, b2, b3, b4, b5, b6, el int32
	var S, em, b7, b8, en, eo, b9, au int32
	var ep, eq, er, es, et int64
	_, _, _ = cj, d6, ek
	ca = m.G0
	i = ca - 240
	m.G0 = i
	cb = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[197])))
	if av == 0 {
		goto u
	}
	if av != l0 {
		goto v
	}
	au = 0
m:
	m.G0 = i + 240
	return au
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw + 1
w:
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[197]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[198]))) = E
	F = 0
	if E == F {
		k = F
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ay + 1
x:
	az = m.G1
	aA = m.Env.PyImport_AddModuleRef(m, az+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[199]))) = aA
	if aA == 0 {
		k = F
		goto b
	}
	aB = m.G1
	aC = m.Env.PyImport_AddModuleRef(m, aB+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[200]))) = aC
	if aC == 0 {
		k = F
		goto b
	}
	aD = 0
	T = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[197])))
	cg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[199])))
	ch = m.Env.PyObject_SetAttrString(m, cf, T+76223, cg)
	a = m.M
	if ch < aD {
		k = aD
		goto b
	}
	ci = m.G7
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	if U&-65536 == 51314688 {
		goto y
	}
	aE = 16
	*(*int32)(unsafe.Add(a, uint32(i+aE))) = int32(uint32(U) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+20))) = int32(uint32(U)>>(uint(aE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i))) = 64424509443
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V + 22479
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V + 49329
	aF = i + 32
	cj = m.Env.PyOS_snprintf(m, aF, int32(200), V+66380, i)
	a = m.M
	aG = 1
	W = 0
	ck = m.Env.PyErr_WarnEx(m, W, aF, aG)
	a = m.M
	if ck < W {
		c = W
		b = aG
		goto a
	}
y:
	X = 0
	cl = m.G1
	aH = m.Env.PyTuple_New(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[201]))) = aH
	if aH == X {
		k = X
		goto b
	}
	Y = 0
	aI = m.G1
	aJ = m.Env.PyBytes_FromStringAndSize(m, aI+95378, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[202]))) = aJ
	if aJ == Y {
		k = Y
		goto b
	}
	Z = 0
	aK = m.G1
	aL = m.Env.PyUnicode_FromStringAndSize(m, aK+95378, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[203]))) = aL
	if aL == Z {
		c = Z
		b = 1
		goto a
	}
	y = 0
	aM = 1
	cm = m.G1
	aN = m.Env.PyUnicode_DecodeUTF8(m, cm+541904, aM, y)
	a = m.M
	if aN == y {
		k = y
		goto b
	}
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[204]))) = aN
	G = 28
	aa = aM
z:
	aO = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aO+541824+G+-24))))
	aP = co & 31
	aQ = 0
	aR = m.Env.PyUnicode_DecodeUTF8(m, aO+541904+aa, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aR
	if aR == aQ {
		k = y
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, i+32)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if aS == 0 {
		k = y
		goto b
	}
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(cp+921652+G))) = aS
	aT = G + 4
	if aT != 96 {
		G = aT
		aa = aa + aP
		goto z
	}
	e = 1
	f = 0
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[204])))
	cs = m.Env.PyObject_Hash(m, cr)
	a = m.M
	if cs == -1 {
		c = f
		b = e
		goto a
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[205])))
	cv = m.Env.PyObject_Hash(m, cu)
	a = m.M
	if cv == -1 {
		c = f
		b = e
		goto a
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[206])))
	cy = m.Env.PyObject_Hash(m, cx)
	a = m.M
	if cy == -1 {
		c = f
		b = e
		goto a
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[207])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		c = f
		b = e
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[208])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		c = f
		b = e
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[209])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		c = f
		b = e
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[210])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		c = f
		b = e
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[211])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		c = f
		b = e
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[212])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		c = f
		b = e
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[213])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		c = f
		b = e
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[214])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		c = f
		b = e
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[215])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		c = f
		b = e
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[216])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		c = f
		b = e
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[217])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		c = f
		b = e
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[218])))
	c8 = m.Env.PyObject_Hash(m, c7)
	a = m.M
	if c8 == -1 {
		c = f
		b = e
		goto a
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[219])))
	db = m.Env.PyObject_Hash(m, da)
	a = m.M
	if db == -1 {
		c = f
		b = e
		goto a
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[220])))
	de = m.Env.PyObject_Hash(m, dd)
	a = m.M
	if de == -1 {
		c = f
		b = e
		goto a
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[221])))
	dh = m.Env.PyObject_Hash(m, dg)
	a = m.M
	if dh == -1 {
		c = f
		b = e
		goto a
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[222])))
	if dj == 0 {
		goto A
	}
	ab = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[197])))
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[217])))
	dm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[215])))
	dn = m.Env.PyObject_SetAttr(m, dk, dl, dm)
	a = m.M
	if dn < 0 {
		goto f
	}
A:
	ac = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ac == 0 {
		goto f
	}
	do = m.G1
	dp = m.Env.PyDict_GetItemString(m, ac, do+22479)
	a = m.M
	if dp != 0 {
		goto B
	}
	aU = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[197])))
	dr = m.Env.PyDict_SetItemString(m, ac, aU+22479, dq)
	a = m.M
	if dr < 0 {
		goto f
	}
B:
	h = 1
	aV = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[198])))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[205])))
	dt = m.Env.PyDict_SetItem(m, ds, aW, aW)
	a = m.M
	if 0 <= dt {
		goto C
	}
	c = h
	b = 4
a:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[197])))
	if dT == 0 {
		goto D
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[198])))
	if c^1|base.B2i32(dV == 0) != 0 {
		goto d
	}
	dW = m.G1
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[223])))
	if A == 0 {
		goto g
	}
	dX = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[224])))
	if J < 1 {
		goto n
	}
	bl = J + -1
	dY = *(*int32)(unsafe.Add(a, uint32(A+bl<<3)+4))
	if dY < b {
		goto g
	}
	if J == 1 {
		goto n
	}
	K = 0
	ad = bl
E:
	B = int32(uint32(ad-K)>>1) + K
	ae = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+4))
	if b < ae {
		af = K
		ag = B
		goto F
	}
	if b <= ae {
		ah = B
		goto G
	}
	af = B + 1
	ag = ad
F:
	if af < ag {
		K = af
		ad = ag
		goto E
	}
	bm = B
	bn = ae
H:
	ah = bm + base.B2i32(bn < b)
G:
	if J <= ah {
		goto g
	}
	bo = A + ah<<3
	d4 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if d4 != b {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		g = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bp + 1
	g = L
c:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[198])))
	b1 = 0
	t = m.Env.PyFrame_New(m, z, g, ej, b1)
	a = m.M
	if t == b1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b
	ek = m.Env.PyTraceBack_Here(m, t)
	a = m.M
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if t == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b5
	if b5 != 0 {
		goto d
	}
	b6 = t
J:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
d:
	el = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[197])))
	if S == 0 {
		goto e
	}
	em = m.G1
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[197]))) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
e:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[197])))
	if eo != 0 {
		goto K
	}
	b9 = -1
L:
	au = b9
	goto m
v:
	cc = m.G1
	cd = m.G6
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetString(m, ce, cc+90630)
	a = m.M
	au = -1
	goto m
b:
	c = k
	b = 1
	goto a
f:
	k = 1
	goto b
C:
	aX = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[198])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[206])))
	dv = m.Env.PyDict_SetItem(m, du, aY, aY)
	a = m.M
	if !(0 <= dv) {
		c = h
		b = 10
		goto a
	}
	aZ = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[198])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[207])))
	dx = m.Env.PyDict_SetItem(m, dw, a0, a0)
	a = m.M
	if !(0 <= dx) {
		c = h
		b = 39
		goto a
	}
	a1 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[198])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[208])))
	dz = m.Env.PyDict_SetItem(m, dy, a2, a2)
	a = m.M
	if !(0 <= dz) {
		c = h
		b = 44
		goto a
	}
	a3 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[198])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[209])))
	dB = m.Env.PyDict_SetItem(m, dA, a4, a4)
	a = m.M
	if !(0 <= dB) {
		c = h
		b = 49
		goto a
	}
	a5 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[198])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[213])))
	dD = m.Env.PyDict_SetItem(m, dC, a6, a6)
	a = m.M
	if !(0 <= dD) {
		c = h
		b = 54
		goto a
	}
	a7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[198])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[212])))
	dF = m.Env.PyDict_SetItem(m, dE, a8, a8)
	a = m.M
	if !(0 <= dF) {
		c = h
		b = 59
		goto a
	}
	a9 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[198])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[211])))
	dH = m.Env.PyDict_SetItem(m, dG, ba, ba)
	a = m.M
	if !(0 <= dH) {
		c = h
		b = 64
		goto a
	}
	bb = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[198])))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[210])))
	dJ = m.Env.PyDict_SetItem(m, dI, bc, bc)
	a = m.M
	if !(0 <= dJ) {
		c = h
		b = 69
		goto a
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[210])))
	u = Fn9943(m, dL)
	a = m.M
	if u == 0 {
		c = h
		b = 74
		goto a
	}
	bd = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[198])))
	dN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[214])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, u)
	a = m.M
	if 0 <= dO {
		goto M
	}
	H = 74
	I = u
N:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		c = h
		b = H
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		c = h
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = h
	b = H
	goto a
M:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		goto f
	}
	bg = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[198])))
	dQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[219])))
	dR = m.Env.PyDict_SetItem(m, dP, dQ, v)
	a = m.M
	if !(0 <= dR) {
		H = 1
		I = v
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(z)+88))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = ai
	if l == ai {
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bq + 1
P:
	j = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if j == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = br + 1
q:
	bs = m.G1
	aj = m.Env.PyCode_NewEmpty(m, bs+3690, bs+22474, b)
	a = m.M
	if aj != 0 {
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if j == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by == 0 {
		b6 = j
		goto J
	}
	goto d
n:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bm = 0
	bn = d3
	goto H
D:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto e
	}
	d0 = m.G1
	d1 = m.G3
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	m.Env.PyErr_SetString(m, d2, d0+22474)
	a = m.M
	goto e
h:
	N = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = l
	if N == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	d7 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[223])))
	if q != 0 {
		goto R
	}
	O = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if O == 0 {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[223]))) = O
	*(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[224]))) = 274877906945
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
	g = d
	goto c
O:
	bz = 0
	bA = m.G1
	bB = m.Env.PyCode_NewEmpty(m, bA+3690, bA+22474, b)
	a = m.M
	if bB == bz {
		goto d
	}
	w = bz
	d = bB
	x = ai
	goto h
Q:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if d5 == j {
		w = j
		d = aj
		x = p
		goto h
	}
	d6 = m.Env.PyException_SetTraceback(m, l, j)
	a = m.M
	w = j
	d = aj
	x = p
	goto h
R:
	d8 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[224])))
	if n < 1 {
		goto t
	}
	bK = n + -1
	d9 = *(*int32)(unsafe.Add(a, uint32(q+bK<<3)+4))
	if d9 < b {
		r = n
		goto l
	}
	if n == 1 {
		goto t
	}
	P = 0
	ak = bK
S:
	C = int32(uint32(ak-P)>>1) + P
	al = *(*int32)(unsafe.Add(a, uint32(q+C<<3)+4))
	if b < al {
		am = P
		an = C
		goto T
	}
	if b <= al {
		D = C
		goto U
	}
	am = C + 1
	an = ak
T:
	if am < an {
		P = am
		ak = an
		goto S
	}
	bL = C
	bM = al
V:
	D = bL + base.B2i32(bM < b)
U:
	if n <= D {
		r = D
		goto l
	}
	ao = q + D<<3
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if eb != b {
		r = D
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = d
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
W:
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		g = d
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bP
	if bP != 0 {
		g = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	g = d
	goto c
l:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[225])))
	if n != ed {
		o = n
		Q = q
		goto X
	}
	bQ = n + 64
	aq = m.Env.PyMem_Realloc(m, q, bQ<<3)
	a = m.M
	if aq == 0 {
		g = d
		goto c
	}
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[225]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[223]))) = aq
	ee = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[224])))
	o = ee
	Q = aq
X:
	if o <= r {
		bY = o
		goto Y
	}
	as = (o - r) & 3
	if as == 0 {
		at = o
		goto Z
	}
	R = o<<3 + Q + -8
	bR = as
aa:
	ep = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R+8))) = ep
	bS = bR + -1
	if bS != 0 {
		R = R + -8
		bR = bS
		goto aa
	}
	at = o - as
Z:
	if 4294967292 < uint32(r-o) {
		goto ab
	}
	s = at<<3 + Q + -32
	bT = at
ac:
	bU = s + 24
	eq = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(s+32))) = eq
	bV = s + 16
	er = *(*int64)(unsafe.Add(a, uint32(bV)))
	bW = s + 8
	es = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bV))) = es
	*(*int64)(unsafe.Add(a, uint32(bU))) = er
	et = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = et
	bX = bT + -4
	if r < bX {
		s = s + -32
		bT = bX
		goto ac
	}
ab:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[224])))
	bY = eg
Y:
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[224]))) = bY + 1
	bZ = Q + r<<3
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = b
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
	g = d
	goto c
t:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bL = 0
	bM = ea
	goto V
K:
	b9 = 0
	goto L
}
func Fn10808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, cC, b, l, aF, v, N, aG, O, aH, P, aI, Q, aJ, R, aK int32
	var S, aL, T, aM, U, aN, V, aO, W, aP, cD, cE, X, aQ, Y, Z int32
	var aa, aR, aS, aT, ab, ac, cF, aU, aV, cG, cH, ad, aW, ae, aX, cI int32
	var aY, cJ, cK, cL, cM, aZ, cN, cO, a0, w, a1, x, a2, cP, a3, cQ int32
	var a4, y, a5, cR, a6, cS, a7, z, a8, cT, a9, cU, ba, A, bb, cV int32
	var bc, cW, bd, B, be, cX, bf, cY, bg, C, bh, cZ, bi, c0, bj, D int32
	var bk, c1, bl, c2, bm, E, bn, af, bo, ag, c3, bp, bq, ah, n, o int32
	var c4, c5, c6, c7, br, ai, bs, aj, bt, ak, bu, al, bv, am, bw, an int32
	var bx, ao, by, ap, bz, aq, bA, ar, bB, c8, c9, bC, da, db, bD, F int32
	var bE, as, bF, dc, bG, dd, bH, at, bI, de, bJ, df, bK, au, bL, dg int32
	var bM, dh, bN, av, bO, di, bP, dj, bQ, aw, bR, dk, bS, dl, bT, ax int32
	var bU, dm, bV, dn, bW, ay, bX, do, bY, dp, bZ, d, e, f, g, h int32
	var i, j, k, b0, G, az, aA, aB, b1, dq, b2, b3, H, dr, p, ds int32
	var b4, b5, dt, du, dv, dw, b6, b7, b8, b9, c, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, dx, q, dy, dz, dA, dB, dC, I, cm int32
	var cn, r, co, cp, cq, cr, cs, ct, s, aC, J, cu, cv, cw, t, K int32
	var dD, dE, dF, aD, L, cx, cy, cz, cA, cB int32
	var u, dG, dH, dI, dJ, dK, dL int64
	_, _, _, _ = dr, ds, dv, dF
	aE = 0
	cC = m.G0
	b = cC - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	l = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aE {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 44467
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	ds = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	b4 = p + 7248
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	if l2 < 2 {
		goto I
	}
	b5 = 10
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, p+94797, b)
	a = m.M
d:
	aD = 0
K:
	L = *(*int32)(unsafe.Add(a, uint32(b+112+aD)))
	if L == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	cz = aD + 4
	if cz != 44 {
		aD = cz
		goto K
	}
	cA = m.G1
	Fn10677(m, cA+44387, 503, cA+4210)
	a = m.M
	cB = 0
L:
	m.G0 = b + 160
	return cB
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 44467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24961
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, K+94797, b+32)
	a = m.M
	goto d
M:
	t = o + 2
	goto a
N:
	t = o + 3
	goto a
b:
	aC = 0
O:
	J = *(*int32)(unsafe.Add(a, uint32(b+112+aC)))
	if J == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	cw = aC + 4
	if cw != 44 {
		aC = cw
		goto O
	}
	cB = s
	goto L
s:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	s = cs
	goto b
g:
	co = m.G1
	Fn10677(m, co+44387, 503, co+4210)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		s = 0
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	cr = 0
	if cq != 0 {
		s = cr
		goto b
	}
	cs = cr
	ct = r
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aB
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ca + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cb + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	cc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cc {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cc + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ce + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cf {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cf + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cg + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ch + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ci + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ck + 1
Z:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl
	dx = m.G2
	q = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	dz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	dA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	dB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	I = Fn10803(m, dy, dx+5888, dz, c, dA, dB, dC)
	a = m.M
	if I == cl {
		r = c
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		s = I
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn == 0 {
		cs = I
		ct = c
		goto s
	}
	s = I
	goto b
u:
	dw = *(*int32)(unsafe.Add(a, uint32(G)+152))
	b6 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if b6 != 0 {
		c = b6
		goto t
	}
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		r = b7
		goto g
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	r = b9
	goto g
c:
	b0 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[237])))
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[238])))
	if b1 < 1 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if dq != 76 {
		goto u
	}
	b2 = m.G1
	b3 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[238]))) = b3
	H = *(*int32)(unsafe.Add(a, uint32(b2+928212+b3<<2)+1264))
	base.MemoryFill(m, H, int32(0), int32(76))
	dr = m.Env.PyObject_Init(m, H, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, H)
	a = m.M
	c = H
	goto t
h:
	switch l2 + -2 {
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
		goto aa
	default:
		goto F
	}
i:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if cE&4 == 0 {
		goto ab
	}
	X = l2 << 2
	aQ = l1 + X
	Y = b + 64 + X
	Z = 0
ac:
	aa = Z << 2
	aR = *(*int32)(unsafe.Add(a, uint32(l3+16+aa)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aS == 0 {
		goto ad
	}
	aT = aS
	ab = b + 112 + X
	ac = Y + 4
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cF == aR {
		goto af
	}
	aU = 4
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aV != 0 {
		aT = aV
		ab = ab + aU
		ac = ac + aU
		goto ae
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cG = m.G1
	cH = Fn10780(m, aR, b+64, Y, b+156, cG+44467)
	a = m.M
	switch cH + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ag
	}
D:
	aY = Z + 1
	if aY != v {
		Z = aY
		goto ac
	}
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cL != 0 {
		goto ai
	}
	cM = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aZ {
		goto aj
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aZ + 1
aj:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 != 0 {
		x = a0
		goto ak
	}
	w = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	x = w
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a2 != 0 {
		y = a2
		goto am
	}
	cP = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a3 {
		goto an
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a3 + 1
an:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	y = a4
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a5 != 0 {
		z = a5
		goto ao
	}
	cR = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a6 {
		goto ap
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a6 + 1
ap:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	z = a7
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a8 != 0 {
		A = a8
		goto aq
	}
	cT = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a9 {
		goto ar
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a9 + 1
ar:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	A = ba
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		B = bb
		goto as
	}
	cV = m.G12
	bc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bc {
		goto at
	}
	cW = m.G12
	*(*int32)(unsafe.Add(a, uint32(cW))) = bc + 1
at:
	bd = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	B = bd
as:
	be = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if be != 0 {
		C = be
		goto au
	}
	cX = m.G12
	bf = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bf {
		goto av
	}
	cY = m.G12
	*(*int32)(unsafe.Add(a, uint32(cY))) = bf + 1
av:
	bg = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	C = bg
au:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bh != 0 {
		D = bh
		goto aw
	}
	cZ = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bi {
		goto ax
	}
	c0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c0))) = bi + 1
ax:
	bj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	D = bj
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bk != 0 {
		E = bk
		goto ay
	}
	c1 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bl {
		goto az
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bl + 1
az:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	E = bm
ay:
	if 1 < l2 {
		d = x
		e = B
		f = D
		g = C
		h = A
		i = E
		j = y
		k = z
		goto c
	}
	bn = (2 - l2) & 3
	if bn == 0 {
		ah = l2
		goto aA
	}
	af = b + 112 + l2<<2
	bo = bn
	ag = l2
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if c3 == 0 {
		t = ag
		goto a
	}
	bp = ag + 1
	bq = bo + -1
	if bq != 0 {
		af = af + 4
		bo = bq
		ag = bp
		goto aB
	}
	ah = bp
aA:
	if uint32(l2+1) < 3 {
		d = x
		e = B
		f = D
		g = C
		h = A
		i = E
		j = y
		k = z
		goto c
	}
	n = b + 112 + ah<<2
	o = ah
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c4 == 0 {
		t = o
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if c5 != 0 {
		goto aD
	}
	t = o + 1
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	goto i
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	goto j
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aN {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aN + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	goto k
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	goto l
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	goto m
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aK + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	goto n
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aI + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	goto p
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	goto q
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	goto r
ab:
	cJ = m.G1
	cK = Fn10782(m, l3, b+64, b+112, l2, v, cJ+44467, 1)
	a = m.M
	if cK < 0 {
		goto d
	}
	goto ah
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(aQ+aa)))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
aO:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+cI<<2))) = ae
	goto D
af:
	ad = *(*int32)(unsafe.Add(a, uint32(aQ+aa)))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	goto D
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if c6 == 0 {
		goto M
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if c7 == 0 {
		goto N
	}
	br = o + 4
	if br != 2 {
		n = n + 16
		o = br
		goto aC
	}
	d = x
	e = B
	f = D
	g = C
	h = A
	i = E
	j = y
	k = z
	goto c
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bA + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bB {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c8 != 0 {
		goto aS
	}
	c9 = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bC {
		goto aT
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = bC + 1
aT:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = db
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bD != 0 {
		as = bD
		goto aU
	}
	F = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bE + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	as = F
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF != 0 {
		at = bF
		goto aW
	}
	dc = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < bG {
		goto aX
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = bG + 1
aX:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bH
	at = bH
aW:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bI != 0 {
		au = bI
		goto aY
	}
	de = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < bJ {
		goto aZ
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = bJ + 1
aZ:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	au = bK
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		av = bL
		goto a0
	}
	dg = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bM {
		goto a1
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = bM + 1
a1:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	av = bN
a0:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO != 0 {
		aw = bO
		goto a2
	}
	di = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < bP {
		goto a3
	}
	dj = m.G12
	*(*int32)(unsafe.Add(a, uint32(dj))) = bP + 1
a3:
	bQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	aw = bQ
a2:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bR != 0 {
		ax = bR
		goto a4
	}
	dk = m.G12
	bS = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < bS {
		goto a5
	}
	dl = m.G12
	*(*int32)(unsafe.Add(a, uint32(dl))) = bS + 1
a5:
	bT = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	ax = bT
a4:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU != 0 {
		ay = bU
		goto a6
	}
	dm = m.G12
	bV = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bV {
		goto a7
	}
	dn = m.G12
	*(*int32)(unsafe.Add(a, uint32(dn))) = bV + 1
a7:
	bW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	ay = bW
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX != 0 {
		d = as
		e = aw
		f = ay
		g = ax
		h = av
		i = bX
		j = at
		k = au
		goto c
	}
	do = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bY {
		goto a8
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = bY + 1
a8:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	d = as
	e = aw
	f = ay
	g = ax
	h = av
	i = bZ
	j = at
	k = au
	goto c
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	goto v
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < by {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	goto w
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	goto x
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	goto y
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	goto z
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	goto A
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aj
	goto B
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	goto C
G:
	b4 = p + 7675
	goto H
I:
	b5 = 2
	goto J
}
func Fn11559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, as, cf, K, at, X, au, Y, av, cg, ch, Z, aw, aa, ax int32
	var L, ci, cj, ck, cl, cm, ay, ab, ac, az, cn, aA, aB, ad, s, t int32
	var co, cp, cq, cr, aC, aD, N, ae, af, aE, cs, aF, aG, z, ct, cu int32
	var aH, aI, aJ, aK, aL, c, aM, aN, aO, cv, ag, cw, A, aP, aQ, cx int32
	var cy, cz, aR, j, cA, aS, cB, aT, cC, cD, l, O, aU, cE, cF, ah int32
	var ai, aV, aW, aX, aY, aZ, u, B, a0, cG, g, a1, a2, a3, a4, P int32
	var cH, cI, cJ, cK, a5, a6, a7, a8, a9, cL, aj, cM, C, ba, bb, cN int32
	var cO, cP, bc, r, cQ, cR, cS, bd, cT, be, bf, Q, ak, cU, cV, cW int32
	var bg, bh, cX, cY, h, bi, bj, bk, bl, cZ, c0, c1, bm, bn, al, bo int32
	var bp, bq, br, bs, am, bt, k, c2, bu, c3, bv, c4, c5, n, R, bw int32
	var c6, c7, an, ao, bx, by, bz, bA, v, bB, D, bC, c8, i, bD, bE int32
	var bF, bG, w, f, bH, c9, da, db, bI, dc, dd, de, bJ, df, dg, dh int32
	var E, di, dj, dk, dl, x, F, dm, dn, ap, aq, bK, bL, bM, bN, y int32
	var bO, G, bP, o, bQ, bR, bS, bT, bU, bV, H, bW, bX, bY, bZ, ar int32
	var b0, d, e, b1, p, q, b2, b3, S, b4, b5, T, b6, b7, I, U int32
	var do, dp, dq, V, b8, b9, W, ca, cb, cc, J int32
	var dr, cd int64
	_, _, _ = ck, ct, dq
	ce = m.G0
	b = ce - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	as = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	dr = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	if l3 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto p
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 24961
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, L+94797, b)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	cc = m.G1
	Fn11441(m, cc+81799, 48, cc+2497)
	a = m.M
	J = 0
g:
	m.G0 = b + 80
	return J
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 24961
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, U+94797, b+32)
	a = m.M
	goto e
P:
	I = s + 2
	goto b
Q:
	I = s + 3
	goto b
h:
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[241])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[242])))
	if aE < 1 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if cs != 16 {
		goto r
	}
	aF = m.G1
	aG = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[242]))) = aG
	z = *(*int32)(unsafe.Add(a, uint32(aF+933748+aG<<2)+476))
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(z))) = cd
	ct = m.Env.PyObject_Init(m, z, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	c = z
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
T:
	aO = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[243])))
	ag = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[244])))
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ag, cw)
	a = m.M
	if A == 0 {
		goto U
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		j = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + 1
	j = A
s:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[245])))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aT == 0 {
		goto V
	}
	cC = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	l = cC
W:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l == 0 {
		goto X
	}
	if 1073741823 < O {
		goto t
	}
	aU = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cF = m.G21
	if cE == cF {
		goto Y
	}
	aZ = b + 68
	u = 0
	B = l
	a0 = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	g = Fn11433(m, B, aZ, a0)
	a = m.M
	if u == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	P = 49
	if g == 0 {
		d = c
		e = P
		goto a
	}
	cH = m.G12
	if g == cH {
		goto v
	}
	cI = m.G11
	if g == cI {
		goto v
	}
	cJ = m.G5
	if g != cJ {
		goto aa
	}
v:
	cK = m.G12
	a6 = base.B2i32(g == cK)
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if a6 == 0 {
		goto ac
	}
	a9 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[243])))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[246])))
	cM = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, aj, cM)
	a = m.M
	if C == 0 {
		goto ad
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		k = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ba + 1
	k = C
x:
	c2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[247])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bv == 0 {
		goto ae
	}
	c4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, k, bu)
	a = m.M
	n = c4
af:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto ag
	}
	if 1073741823 < R {
		goto y
	}
	bw = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G21
	if c6 == c7 {
		goto ah
	}
	v = 0
	bB = b + 68
	D = n
	bC = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	i = Fn11433(m, D, bB, bC)
	a = m.M
	if v == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	w = 51
	if i == 0 {
		d = c
		e = w
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto c
	}
	bH = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[248])))
	da = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[249])))
	db = m.Env.PyDict_SetItem(m, f, c9, da)
	a = m.M
	if db < 0 {
		goto c
	}
	bI = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[250])))
	dd = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[251])))
	de = m.Env.PyDict_SetItem(m, f, dc, dd)
	a = m.M
	if de < 0 {
		goto c
	}
	bJ = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[252])))
	dg = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[253])))
	dh = m.Env.PyDict_SetItem(m, f, df, dg)
	a = m.M
	if dh < 0 {
		goto c
	}
	E = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[254])))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[255])))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[243])))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[256])))
	x = Fn11438(m, E+808180, 8, di, c, dj, dk, dl)
	a = m.M
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = f
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	if F == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dn = m.G21
	if dm == dn {
		goto aj
	}
	y = 0
	bO = b + 68
	G = i
	bP = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	o = Fn11433(m, G, bO, bP)
	a = m.M
	if y == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto A
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		goto B
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if o == 0 {
		d = c
		e = w
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= H {
		p = o
		q = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	if H == 1073741823 {
		p = o
		q = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		p = o
		q = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = o
	q = c
d:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto C
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		J = p
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		J = p
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		J = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	J = p
	goto g
D:
	ay = (2 - l2) & 3
	if ay == 0 {
		ad = l2
		goto al
	}
	ab = l2
	ac = b + 56 + l2<<2
	az = ay
am:
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cn == 0 {
		I = ab
		goto b
	}
	aA = ab + 1
	aB = az + -1
	if aB != 0 {
		ab = aA
		ac = ac + 4
		az = aB
		goto am
	}
	ad = aA
al:
	if uint32(l2+1) < 3 {
		goto h
	}
	s = ad
	t = b + 56 + ad<<2
an:
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if co == 0 {
		I = s
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cp != 0 {
		goto ao
	}
	I = s + 1
	goto b
M:
	cl = m.G1
	cm = Fn11549(m, l3, at, b+64, b+56, l2, K, cl+82336)
	a = m.M
	if cm < 0 {
		goto e
	}
	goto D
p:
	if l2 != 2 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto h
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	cg = m.G1
	ch = Fn11549(m, l3, at, b+64, b+56, l2, K, cg+82336)
	a = m.M
	if ch < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto D
N:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto q
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cq == 0 {
		goto P
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cr == 0 {
		goto Q
	}
	aC = s + 4
	if aC != 2 {
		s = aC
		t = t + 16
		goto an
	}
	goto h
a:
	b1 = m.G1
	Fn11441(m, b1+81799, e, b1+2497)
	a = m.M
	p = 0
	q = d
	goto d
r:
	cu = *(*int32)(unsafe.Add(a, uint32(N)+152))
	aH = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if aH != 0 {
		c = aH
		goto R
	}
	aI = 48
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		d = aJ
		e = aI
		goto a
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	d = aL
	e = aI
	goto a
U:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto E
	}
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aQ, cy)
	a = m.M
	if cz != 0 {
		goto at
	}
	d = c
	e = 49
	goto a
E:
	aR = Fn11444(m, ag)
	a = m.M
	if aR != 0 {
		j = aR
		goto s
	}
	d = c
	e = 49
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
V:
	cD = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	l = cD
	goto W
X:
	am = 49
	if 1073741823 < O {
		d = c
		e = am
		goto a
	}
	bt = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		d = c
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = c
	e = am
	goto a
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
av:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	aZ = b + 64
	u = ai
	B = ah
	a0 = 2
	goto Z
aw:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		d = c
		e = P
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		d = c
		e = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = P
	goto a
aa:
	a5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if a5 < 0 {
		goto aw
	}
	a6 = a5
	goto ab
ac:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto ax
	}
	cQ = m.G1
	cR = m.G6
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+45664)
	a = m.M
	d = c
	e = 57
	goto a
ad:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto G
	}
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, bb, cO)
	a = m.M
	if cP != 0 {
		goto ay
	}
	d = c
	e = 51
	goto a
G:
	bc = Fn11444(m, aj)
	a = m.M
	if bc != 0 {
		k = bc
		goto x
	}
	d = c
	e = 51
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	be = b + 68
	bf = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[257])))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[258])))
	if ak != cU {
		goto aA
	}
	bg = 24
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(Q+bg)))
	if bh == 0 {
		goto H
	}
	cX = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, be, -2147483646, 0)
	a = m.M
	h = cX
aC:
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
	bk = 57
	if h == 0 {
		d = c
		e = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bl + 1
aD:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bm = m.Env.PyObject_VectorcallMethod(m, c1, b+64, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto o
	}
	al = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		bp = al
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo
aE:
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if bm == 0 {
		d = c
		e = bk
		goto a
	}
	p = bm
	q = c
	goto d
H:
	cY = m.Env.PyObject_VectorcallDict(m, Q, be, int32(-2147483646), int32(0))
	a = m.M
	h = cY
	goto aC
aA:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+85)))
	if cV&8 == 0 {
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	bg = cW
	goto aB
ae:
	c5 = m.Env.PyObject_GetAttr(m, k, bu)
	a = m.M
	n = c5
	goto af
ag:
	ar = 51
	if 1073741823 < R {
		d = c
		e = ar
		goto a
	}
	b0 = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		d = c
		e = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = c
	e = ar
	goto a
ah:
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
aF:
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aG:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	v = ao
	bB = b + 64
	D = an
	bC = 2
	goto ai
c:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if f == 0 {
		d = c
		e = w
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		d = c
		e = w
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		d = c
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = w
	goto a
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aH:
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
aI:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	y = aq
	bO = b + 64
	G = ap
	bP = 2
	goto ak
}
