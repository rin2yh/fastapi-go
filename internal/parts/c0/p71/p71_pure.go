//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p70"
	"unsafe"
)

func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, cz, b, ao, G, ap, T, aq, U, ar, V, as, W, cA, cB, X int32
	var at, Y, au, Z, av, H, cC, cD, cE, aa, cF, cG, aw, ax, ab, ac int32
	var cH, ad, ae, t, u, cI, cJ, cK, cL, ay, I, az, f, g, cM, aA int32
	var cN, af, cO, y, aB, aC, cP, cQ, cR, cS, cT, aD, p, cU, cV, ag int32
	var ah, aE, aF, aG, aH, z, v, aI, aJ, aK, aL, aM, aN, aO, aP, cW int32
	var cX, aQ, cY, aR, cZ, c, c0, aS, c1, aT, c2, c3, h, aU, c4, c5 int32
	var c6, c7, aV, aW, aX, aY, c8, aZ, c9, a0, da, db, i, dc, dd, de int32
	var df, a1, a2, a3, a4, a5, a6, a7, dg, dh, j, a8, a9, di, dj, dk int32
	var dl, ba, bb, bc, bd, be, bf, dm, ai, dn, A, bg, bh, do, dp, dq int32
	var bi, bj, bk, dr, ds, k, bl, bm, dt, du, dv, dw, bn, bo, bp, bq int32
	var br, bs, dx, aj, dy, B, bt, bu, dz, dA, dB, bv, bw, bx, dC, dD int32
	var l, by, bz, dE, dF, dG, dH, bA, bB, bC, bD, bE, dI, dJ, C, bF int32
	var dK, dL, bG, bH, bI, bJ, bK, bL, bM, dM, dN, n, bN, bO, dO, dP int32
	var dQ, dR, bP, bQ, bR, bS, bT, dS, dT, D, bU, dU, dV, bV, bW, bX int32
	var bY, bZ, J, b0, b1, w, b2, dW, dX, b3, b4, b5, b6, b7, K, b8 int32
	var b9, x, ca, dY, dZ, cb, cc, cd, ce, cf, d0, ak, cg, d1, d2, r int32
	var s, ch, ci, al, am, d, e, cj, o, q, ck, cl, L, cm, cn, N int32
	var co, cp, O, cq, cr, E, P, d3, d4, d5, Q, cs, ct, R, cu, cv int32
	var S, cw, cx, cy, F int32
	var d6, d7 int64
	_, _ = cE, d5
	an = 0
	cz = m.G0
	b = cz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = m.G1
	d6 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	if l3 == an {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto o
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 25571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 30796
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, H+124823, b)
	a = m.M
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		goto j
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	cy = m.G1
	Fn389(m, cy+25552, 822, cy+2451)
	a = m.M
	F = 0
g:
	m.G0 = b + 96
	return F
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 25571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 30796
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, P+124823, b+32)
	a = m.M
	goto e
ai:
	E = u + 2
	goto c
aj:
	E = u + 3
	goto c
ak:
	E = l2 + ac
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = az + 1
al:
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cM = m.G5
	if I != cM {
		c = I
		goto r
	}
	aA = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	cO = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cN, af, cO)
	a = m.M
	if y == 0 {
		goto am
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		p = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
	p = y
s:
	cU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cV = m.G43
	if cU == cV {
		goto an
	}
	z = p
	v = 0
	aI = b + 84
	aJ = -2147483648
ao:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	aL = Fn400(m, z, aI, aJ)
	a = m.M
	if v == aK {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	cW = m.G5
	if aL != 0 {
		goto ap
	}
	d = cW
	e = 834
a:
	cj = m.G1
	Fn389(m, cj+25552, e, cj+2451)
	a = m.M
	o = 0
	q = d
b:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		F = o
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		F = o
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		F = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = o
	goto g
v:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ae = l2
		goto aq
	}
	ab = b + 64 + l2<<2
	ac = 0
ar:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cH == 0 {
		goto ak
	}
	ad = ac + 1
	if ax^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ar
	}
	ae = l2 + ad
aq:
	if uint32(l2) < 3 {
		goto h
	}
	t = b + 64 + ae<<2
	u = ae
as:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if cI == 0 {
		E = u
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cJ != 0 {
		goto at
	}
	E = u + 1
	goto c
af:
	aa = 0
	cF = m.G1
	cG = Fn526(m, l3, ap, b+80, aa, b+64, l2, G, cF+25571, aa)
	a = m.M
	if cG < aa {
		goto e
	}
	goto v
o:
	if l2 != 3 {
		goto ah
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	goto h
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = 0
	cA = m.G1
	cB = Fn526(m, l3, ap, b+80, W, b+64, l2, G, cA+25571, W)
	a = m.M
	if cB < W {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto v
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto p
ag:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	goto q
at:
	cK = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cK == 0 {
		goto ai
	}
	cL = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cL == 0 {
		goto aj
	}
	ay = u + 4
	if ay != 3 {
		t = t + 16
		u = ay
		goto as
	}
	goto h
r:
	c0 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[4])))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aT == 0 {
		goto aA
	}
	c2 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, g, aS)
	a = m.M
	h = c2
aB:
	aU = 836
	if h == 0 {
		d = c
		e = aU
		goto a
	}
	c4 = m.G31
	if h == c4 {
		goto w
	}
	c5 = m.G30
	if h == c5 {
		goto w
	}
	c6 = m.G5
	if h != c6 {
		goto aC
	}
w:
	c7 = m.G31
	aW = base.B2i32(h == c7)
aD:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if aW != 0 {
		goto y
	}
	c8 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[4])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a0 == 0 {
		goto aE
	}
	da = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, f, aZ)
	a = m.M
	i = da
aF:
	if i == 0 {
		d = c
		e = aU
		goto a
	}
	dc = m.G31
	if i == dc {
		goto z
	}
	dd = m.G30
	if i == dd {
		goto z
	}
	de = m.G5
	if i != de {
		goto aG
	}
z:
	df = m.G31
	a2 = base.B2i32(i == df)
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if a2 != 0 {
		goto y
	}
aI:
	d0 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[5])))
	cg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cg {
		o = ak
		q = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg + 1
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[5])))
	o = d2
	q = c
	goto b
am:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto B
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.G5
	cS = m.Env.PyErr_GivenExceptionMatches(m, aC, cQ)
	a = m.M
	if cS != 0 {
		goto aJ
	}
	d = cR
	e = 834
	goto a
B:
	cT = m.G5
	aD = Fn411(m, af)
	a = m.M
	if aD != 0 {
		p = aD
		goto s
	}
	d = cT
	e = 834
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
an:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
aK:
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aL:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	z = ag
	v = ah
	aI = b + 80
	aJ = 1
	goto ao
ap:
	cX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aQ {
		goto D
	}
	cY = m.G5
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = aR
	if aR != 0 {
		goto D
	}
	cZ = m.G5
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
D:
	c = aL
	goto r
aA:
	c3 = m.Env.PyObject_GetAttr(m, g, aS)
	a = m.M
	h = c3
	goto aB
n:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = c
	e = am
	goto a
d:
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ch {
		d = c
		e = s
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ci
	if ci != 0 {
		d = c
		e = s
		goto a
	}
	al = r
	am = s
	goto n
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
aM:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	j = m.Env.PyObject_VectorcallMethod(m, dh, b+80, int32(-2147483647), a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if j != 0 {
		goto aN
	}
	d = c
	e = 837
	goto a
F:
	r = a5
	s = 836
	goto d
aC:
	aV = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aV < 0 {
		a5 = h
		goto F
	}
	aW = aV
	goto aD
aE:
	db = m.Env.PyObject_GetAttr(m, f, aZ)
	a = m.M
	i = db
	goto aF
aG:
	a1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a1 < 0 {
		a5 = i
		goto F
	}
	a2 = a1
	goto aH
aN:
	di = m.G31
	if j == di {
		goto G
	}
	dj = m.G30
	if j == dj {
		goto G
	}
	dk = m.G5
	if j != dk {
		goto aO
	}
G:
	dl = m.G31
	bb = base.B2i32(j == dl)
aP:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bb == 0 {
		goto aQ
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
aR:
	bf = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[7])))
	dn = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ai, dn)
	a = m.M
	if A == 0 {
		goto aS
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		x = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bg + 1
	x = A
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	ca = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cb = m.Env.PyObject_VectorcallMethod(m, dZ, b+80, int32(-2147483644), int32(0))
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto J
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if cb != 0 {
		o = cb
		q = c
		goto b
	}
	d = c
	e = 838
	goto a
aO:
	ba = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto aP
	}
	r = j
	s = 837
	goto d
L:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		d = c
		e = K
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		d = c
		e = K
		goto a
	}
	al = c
	am = K
	goto n
M:
	K = 838
	goto L
aQ:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bj + 1
aT:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	k = m.Env.PyObject_VectorcallMethod(m, ds, b+80, int32(-2147483647), bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if k != 0 {
		goto aU
	}
	d = c
	e = 841
	goto a
aS:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aV
	}
	do = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bh, dp)
	a = m.M
	if dq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bi = Fn411(m, ai)
	a = m.M
	if bi != 0 {
		x = bi
		goto I
	}
	goto M
aU:
	dt = m.G31
	if k == dt {
		goto O
	}
	du = m.G30
	if k == du {
		goto O
	}
	dv = m.G5
	if k != dv {
		goto aW
	}
O:
	dw = m.G31
	bo = base.B2i32(k == dw)
aX:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	if bo == 0 {
		goto aY
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aZ:
	bs = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[7])))
	dy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aj, dy)
	a = m.M
	if B == 0 {
		goto a0
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		w = B
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bt + 1
	w = B
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	b2 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	b3 = m.Env.PyObject_VectorcallMethod(m, dX, b+80, int32(-2147483644), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if b3 != 0 {
		o = b3
		q = c
		goto b
	}
	d = c
	e = 842
	goto a
aW:
	bn = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bn {
		bo = bn
		goto aX
	}
	r = k
	s = 841
	goto d
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		d = c
		e = J
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 == 0 {
		al = c
		am = J
		goto n
	}
	d = c
	e = J
	goto a
U:
	J = 842
	goto T
aY:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
a1:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	l = m.Env.PyObject_VectorcallMethod(m, dD, b+80, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if l != 0 {
		goto a2
	}
	d = c
	e = 845
	goto a
a0:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto a3
	}
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bu, dA)
	a = m.M
	if dB == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bv = Fn411(m, aj)
	a = m.M
	if bv != 0 {
		w = bv
		goto Q
	}
	goto U
a2:
	dE = m.G31
	if l == dE {
		goto W
	}
	dF = m.G30
	if l == dF {
		goto W
	}
	dG = m.G5
	if l != dG {
		goto a4
	}
W:
	dH = m.G31
	bB = base.B2i32(l == dH)
a5:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	if bB == 0 {
		goto a6
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
a7:
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[7])))
	C = Fn383(m, dJ)
	a = m.M
	if C != 0 {
		goto a8
	}
	K = 846
	goto L
a4:
	bA = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto a5
	}
	r = l
	s = 845
	goto d
a6:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bL + 1
a9:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	n = m.Env.PyObject_VectorcallMethod(m, dN, b+80, int32(-2147483647), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto Y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if n != 0 {
		goto ba
	}
	d = c
	e = 849
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	bF = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bG = m.Env.PyObject_VectorcallMethod(m, dL, b+80, int32(-2147483644), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto Z
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto aa
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if bG != 0 {
		o = bG
		q = c
		goto b
	}
	d = c
	e = 846
	goto a
ba:
	dO = m.G31
	if n == dO {
		goto ab
	}
	dP = m.G30
	if n == dP {
		goto ab
	}
	dQ = m.G5
	if n != dQ {
		goto bb
	}
ab:
	dR = m.G31
	bQ = base.B2i32(n == dR)
bc:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto ac
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	if bQ == 0 {
		goto aI
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
bd:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[7])))
	D = Fn383(m, dT)
	a = m.M
	if D != 0 {
		goto be
	}
	J = 850
	goto T
bb:
	bP = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bP {
		bQ = bP
		goto bc
	}
	r = n
	s = 849
	goto d
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	bU = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bV = m.Env.PyObject_VectorcallMethod(m, dV, b+80, int32(-2147483644), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto ad
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bY {
		goto ae
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	if bZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	if bV != 0 {
		o = bV
		q = c
		goto b
	}
	d = c
	e = 850
	goto a
}
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, de, b, df, aF, aG, aX, aH, dg, dh, w, ai, di, dj, dk, aj int32
	var aY, c, dl, aZ, dm, a0, dn, ak, do, dp, dq, a1, a2, dr, j, ds int32
	var dt, du, dv, a3, a4, a5, a6, a7, a8, a9, dw, dx, l, ba, bb, dy int32
	var dz, dA, dB, bc, bd, dC, be, dD, bf, dE, dF, x, aI, dG, dH, bg int32
	var bh, bi, dI, bj, dJ, bk, dK, dL, q, bl, dM, aJ, dN, P, bm, bn int32
	var dO, dP, dQ, bo, y, dR, dS, al, aK, bp, bq, br, bs, bt, dT, aL int32
	var dU, Q, bu, bv, dV, dW, dX, bw, n, dY, bx, dZ, by, d0, d1, z int32
	var aM, bz, bA, A, bB, bC, bD, bE, d2, aN, d3, R, bF, bG, d4, d5 int32
	var d6, bH, B, am, bI, bJ, bK, bL, bM, bN, bO, bP, f, d7, bQ, d8 int32
	var bR, d9, ea, h, bS, eb, ec, bT, bU, bV, ed, aO, an, bW, r, bX int32
	var bY, s, bZ, b0, b1, b2, ee, aP, ef, S, b3, b4, eg, eh, ei, b5 int32
	var C, i, b6, b7, b8, b9, ca, ej, ek, cb, cc, cd, e, el, ce, cf int32
	var em, en, eo, ep, eq, cg, aQ, ch, er, aR, ci, es, et, ao, ap, aq int32
	var cj, aS, aT, aU, ck, cl, cm, cn, co, eu, ev, ar, ew, ex, T, cp int32
	var cq, cr, cs, ct, ey, ez, o, cu, cv, eA, eB, eC, eD, cw, cx, cy int32
	var cz, cA, eE, K, cB, eF, eG, cC, cD, cE, eH, cF, eI, cG, eJ, eK int32
	var k, eL, eM, eN, eO, cH, cI, cJ, cK, cL, cM, eP, as, eQ, p, cN int32
	var cO, eR, eS, eT, cP, cQ, cR, eU, eV, eW, cS, D, at, cT, cU, d int32
	var cV, U, V, W, aV, E, t, F, G, H, I, cW, cX, au, av, aw int32
	var ax, ay, cY, cZ, X, Y, Z, aa, az, aA, aB, aC, c0, c1, ab, ac int32
	var ad, L, N, O, c2, c3, ae, aD, c4, af, u, v, J, ag, c5, c6 int32
	var c7, c8, c9, da, g, aE, db, dc, dd, ah int32
	var eX int64
	var eY float64
	_, _ = dk, dq
	aW = 0
	de = m.G0
	b = de - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	df = m.G1
	eX = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	if l3 == aW {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 114217
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 125401
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ak+124823, b)
	a = m.M
c:
	dd = m.G1
	Fn389(m, dd+114051, 988, dd+2451)
	a = m.M
	ah = 0
h:
	m.G0 = b + 64
	return ah
t:
	if j != 0 {
		goto al
	}
	d = 995
a:
	cV = m.G1
	Fn389(m, cV+114051, d, cV+2451)
	a = m.M
	g = 0
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		ah = g
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < db {
		ah = g
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dc
	if dc != 0 {
		ah = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ah = g
	goto h
am:
	dr = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	j = dr
	goto t
an:
	if w == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
m:
	dl = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[4])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a0 == 0 {
		goto am
	}
	dn = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	j = dn
	goto t
r:
	if l2 != 1 {
		goto ak
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	c = aj
	goto m
s:
	aH = 0
	dg = m.G1
	dh = Fn526(m, l3, l1+l2<<2, b+56, aH, b+52, l2, aF, dg+114217, aH)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dh < aH {
		goto an
	}
	if l2 != 0 {
		c = w
		goto m
	}
	if w != 0 {
		c = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 114217
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 125401
	di = m.G10
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, ai+124823, b+32)
	a = m.M
	goto c
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aX + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto s
e:
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto u
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if u == 0 {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto n
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = da
	if da != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	g = ag
	goto b
i:
	c4 = m.G1
	Fn389(m, c4+114051, aD, c4+2451)
	a = m.M
	af = 0
	if ae == af {
		g = af
		goto b
	}
	u = af
	v = af
	J = ae
	ag = af
	goto e
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c2 {
		ae = N
		aD = O
		goto i
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c3
	if c3 != 0 {
		ae = N
		aD = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ae = N
	aD = O
	goto i
k:
	if ab == 0 {
		ae = ac
		aD = ad
		goto i
	}
	L = ab
	N = ac
	O = ad
	goto j
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		ab = az
		ac = aA
		ad = aC
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		ab = az
		ac = aA
		ad = aC
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ab = az
	ac = aA
	ad = aC
	goto k
l:
	if Z == 0 {
		ab = X
		ac = Y
		ad = aa
		goto k
	}
	az = X
	aA = Y
	aB = Z
	aC = aa
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		X = av
		Y = aw
		Z = ax
		aa = ay
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cZ
	if cZ != 0 {
		X = av
		Y = aw
		Z = ax
		aa = ay
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	X = av
	Y = aw
	Z = ax
	aa = ay
	goto l
d:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if E == 0 {
		X = F
		Y = G
		Z = H
		aa = I
		goto l
	}
	au = E
	av = F
	aw = G
	ax = H
	ay = I
	goto w
f:
	aV = 0
	E = aV
	t = U
	F = aV
	G = V
	H = aV
	I = W
	goto d
al:
	ds = m.G31
	if j == ds {
		goto y
	}
	dt = m.G30
	if j == dt {
		goto y
	}
	du = m.G5
	if j != du {
		goto aq
	}
y:
	dv = m.G31
	a5 = base.B2i32(j == dv)
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if a5 == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
at:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, dx, b+56, int32(-2147483647), a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if l != 0 {
		goto au
	}
	d = 996
	goto a
aq:
	a3 = 0
	a4 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a3 <= a4 {
		a5 = a4
		goto ar
	}
	U = j
	V = a3
	W = 995
	goto f
B:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto C
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if cl == 0 {
		goto av
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ev
	ar = 997
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	T = Fn400(m, ex, b+60, -2147483647)
	a = m.M
	if T == co {
		d = ar
		goto a
	}
	cp = 0
	Fn402(m, T, cp, cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		d = ar
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		d = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = ar
	goto a
as:
	dC = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[13])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bf == 0 {
		goto aw
	}
	dE = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	x = dE
ax:
	if x != 0 {
		goto ay
	}
	d = 1006
	goto a
au:
	dy = m.G31
	if l == dy {
		goto D
	}
	dz = m.G30
	if l == dz {
		goto D
	}
	dA = m.G5
	if l != dA {
		goto az
	}
D:
	dB = m.G31
	cl = base.B2i32(l == dB)
	goto B
az:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bc <= bd {
		cl = bd
		goto B
	}
	U = l
	V = bc
	W = 996
	goto f
aw:
	dF = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	x = dF
	goto ax
ay:
	aI = 0
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[5])))
	bg = Fn597(m, x, dH)
	a = m.M
	if aI <= bg {
		goto aA
	}
	aS = x
	aT = aI
	aU = 1006
E:
	ck = 0
	au = aS
	av = ck
	aw = ck
	ax = aT
	ay = aU
	goto w
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if bg == 0 {
		goto aB
	}
	dI = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[13])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bk == 0 {
		goto aC
	}
	dK = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	q = dK
aD:
	if q != 0 {
		goto aE
	}
	d = 1007
	goto a
G:
	aS = q
	aT = aI
	aU = 1007
	goto E
H:
	aS = A
	aT = n
	aU = 1009
	goto E
g:
	d7 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[16])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bR == 0 {
		goto aF
	}
	d9 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	h = d9
aG:
	if h != 0 {
		goto aH
	}
	bS = 0
	ao = bS
	ap = bS
	aq = 1010
p:
	cj = m.G1
	Fn389(m, cj+114051, aq, cj+2451)
	a = m.M
	u = ao
	v = ap
	J = f
	ag = 0
	goto e
I:
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	f = bP
	goto g
aB:
	bt = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	aL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	dU = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aL, dU)
	a = m.M
	if Q == 0 {
		goto aI
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		n = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu + 1
	n = Q
J:
	dY = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[13])))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if by == 0 {
		goto aJ
	}
	d0 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	z = d0
aK:
	aM = 1009
	if z != 0 {
		goto aL
	}
	bz = 0
	az = bz
	aA = bz
	aB = n
	aC = aM
	goto v
aC:
	dL = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	q = dL
	goto aD
aE:
	bl = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[15])))
	dN = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aJ, dN)
	a = m.M
	if P == 0 {
		goto aM
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		y = P
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bm + 1
	y = P
K:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[20])))
	al = m.Env.PyNumber_Power(m, dS, q, y)
	a = m.M
	if al != 0 {
		goto aN
	}
	aK = 0
	E = q
	t = y
	F = aK
	G = aK
	H = aK
	I = 1007
	goto d
aM:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aO
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bn, dP)
	a = m.M
	if dQ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bo = Fn411(m, aJ)
	a = m.M
	if bo == 0 {
		goto G
	}
	y = bo
	goto K
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		f = al
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs == 0 {
		bO = y
		bP = al
		goto I
	}
	f = al
	goto g
aI:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto M
	}
	dV = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bv, dW)
	a = m.M
	if dX != 0 {
		goto aP
	}
	d = 1009
	goto a
M:
	bw = Fn411(m, aL)
	a = m.M
	if bw != 0 {
		n = bw
		goto J
	}
	d = 1009
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aJ:
	d1 = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	z = d1
	goto aK
aL:
	bA = 0
	A = m.Env.PyNumber_Negative(m, z)
	a = m.M
	if A == 0 {
		bB = 0
		E = bB
		t = z
		F = bA
		G = bB
		H = n
		I = aM
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	bE = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[2])))
	aN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[15])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aN, d3)
	a = m.M
	if R == 0 {
		goto aQ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		B = R
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bF + 1
	B = R
O:
	am = m.Env.PyNumber_Power(m, n, A, B)
	a = m.M
	if am != 0 {
		goto aR
	}
	E = A
	t = B
	F = bA
	G = 0
	H = n
	I = aM
	goto d
aQ:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aS
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bG, d5)
	a = m.M
	if d6 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bH = Fn411(m, aN)
	a = m.M
	if bH == 0 {
		goto H
	}
	B = bH
	goto O
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		f = am
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		f = am
		goto g
	}
	bO = B
	bP = am
	goto I
aF:
	ea = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	h = ea
	goto aG
aH:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ec = m.G36
	if eb != ec {
		goto aT
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bT <= 1073741823 {
		goto aU
	}
	r = h
q:
	bX = 0
	bY = 1010
	s = Fn622(m, r, f)
	a = m.M
	if s != 0 {
		goto aV
	}
	bZ = 0
	E = bZ
	t = r
	F = bZ
	G = f
	H = bX
	I = bY
	goto d
R:
	if 1073741823 < aO {
		r = an
		goto q
	}
	bW = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		r = an
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = an
	goto q
aT:
	bV = m.Env.PyNumber_Long(m, h)
	a = m.M
	if bV != 0 {
		goto aW
	}
	L = h
	N = f
	O = 1010
	goto j
aU:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	aO = bU
	an = h
	goto R
aW:
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = ed
	an = bV
	goto R
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	b2 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[2])))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[15])))
	ef = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aP, ef)
	a = m.M
	if S == 0 {
		goto aX
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		C = S
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b3 + 1
	C = S
T:
	i = m.Env.PyNumber_Remainder(m, s, C)
	a = m.M
	if i != 0 {
		goto aY
	}
	E = 0
	t = C
	F = s
	G = f
	H = bX
	I = bY
	goto d
aX:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto U
	}
	eg = m.G11
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b4, eh)
	a = m.M
	if ei != 0 {
		goto aZ
	}
	L = s
	N = f
	O = 1010
	goto j
U:
	b5 = Fn411(m, aP)
	a = m.M
	if b5 != 0 {
		C = b5
		goto T
	}
	L = s
	N = f
	O = 1010
	goto j
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto V
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	ca = 1011
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[5])))
	cb = Fn597(m, c, ek)
	a = m.M
	if !(0 <= cb) {
		ao = i
		ap = 0
		aq = ca
		goto p
	}
	if cb == 0 {
		goto a0
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		e = i
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cc + 1
	e = i
X:
	el = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[17])))
	if e == ce {
		goto Y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	em = m.G36
	if cf != em {
		goto a1
	}
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if en&-6 != 10 {
		goto a2
	}
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = base.B2i32(eo == 1)
Z:
	if aQ != 0 {
		goto Y
	}
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ch + 1
a3:
	u = i
	v = e
	J = f
	ag = e
	goto e
a0:
	cd = m.Env.PyNumber_Negative(m, i)
	a = m.M
	if cd != 0 {
		e = cd
		goto X
	}
	ao = i
	ap = 0
	aq = ca
	goto p
Y:
	er = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[18])))
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ci {
		u = i
		v = e
		J = f
		ag = aR
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ci + 1
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[18])))
	u = i
	v = e
	J = f
	ag = et
	goto e
a1:
	ep = m.G35
	if cf == ep {
		eY = *(*float64)(unsafe.Add(a, uint32(e)+8))
		aQ = base.F64_eq(eY, float64(-1))
		goto Z
	}
	eq = m.Env.PyObject_RichCompare(m, e, ce, int32(2))
	a = m.M
	cg = Fn424(m, eq)
	a = m.M
	if 0 <= cg {
		aQ = cg
		goto Z
	}
	ao = i
	ap = e
	aq = 1012
	goto p
av:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
a4:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, ez, b+56, int32(-2147483647), ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto aa
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if o == 0 {
		d = 998
		goto a
	}
	eA = m.G31
	if o == eA {
		goto ab
	}
	eB = m.G30
	if o == eB {
		goto ab
	}
	eC = m.G5
	if o != eC {
		goto a5
	}
ab:
	eD = m.G31
	cy = base.B2i32(o == eD)
a6:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto ac
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	if cy == 0 {
		goto a7
	}
	eE = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[22])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cB + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	cC = m.Env.PyObject_VectorcallMethod(m, eG, b+56, int32(-2147483646), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	if cC != 0 {
		g = cC
		goto b
	}
	d = 999
	goto a
a5:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cw <= cx {
		cy = cx
		goto a6
	}
	U = o
	V = cw
	W = 998
	goto f
a7:
	eH = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[24])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cG == 0 {
		goto a9
	}
	eJ = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	k = eJ
ba:
	if k != 0 {
		goto bb
	}
	d = 1001
	goto a
a9:
	eK = m.Env.PyObject_GetAttr(m, c, cF)
	a = m.M
	k = eK
	goto ba
bb:
	eL = m.G31
	if k == eL {
		goto ae
	}
	eM = m.G30
	if k == eM {
		goto ae
	}
	eN = m.G5
	if k != eN {
		goto bc
	}
ae:
	eO = m.G31
	cJ = base.B2i32(k == eO)
bd:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	cM = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[2])))
	as = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[25])))
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, eP, as, eQ)
	a = m.M
	if cJ == 0 {
		goto be
	}
	if p == 0 {
		goto bf
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		D = p
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cN + 1
	D = p
ag:
	at = m.Env.PyNumber_Negative(m, D)
	a = m.M
	if at != 0 {
		goto bg
	}
	U = D
	V = 0
	W = 1002
	goto f
bc:
	cH = 0
	cI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cH <= cI {
		cJ = cI
		goto bd
	}
	U = k
	V = cH
	W = 1001
	goto f
be:
	if p == 0 {
		goto bh
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if cQ <= 1073741823 {
		goto bi
	}
	g = p
	goto b
bf:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ah
	}
	eR = m.G11
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, cO, eS)
	a = m.M
	if eT != 0 {
		goto bj
	}
	d = 1002
	goto a
ah:
	cP = Fn411(m, as)
	a = m.M
	if cP != 0 {
		D = cP
		goto ag
	}
	d = 1002
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bh:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto ai
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cR, eV)
	a = m.M
	if eW != 0 {
		goto bk
	}
	d = 1004
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ + 1
	g = p
	goto b
ai:
	cS = Fn411(m, as)
	a = m.M
	if cS != 0 {
		g = cS
		goto b
	}
	d = 1004
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		g = at
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		g = at
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = at
	goto b
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, c4, b, aM, aq, ar, aN, as, aO, at, aP, au, c5, c6, aQ, c7 int32
	var aR, c8, aS, W, c9, av, da, X, aT, aw, ax, aU, ay, aV, db, aW int32
	var dc, aX, K, dd, aY, aZ, de, df, dg, l, t, a0, f, a1, a2, dh int32
	var az, di, L, a3, a4, dj, dk, dl, a5, q, dm, dn, aA, aB, a6, a7 int32
	var a8, a9, ba, N, E, bb, d, bc, bd, be, bf, bg, bh, bi, do, dp int32
	var bj, bk, dq, bl, dr, aC, ds, O, bm, bn, dt, du, dv, dw, dx, bo int32
	var r, dy, dz, aD, aE, bp, bq, br, bs, bt, P, F, bu, bv, bw, bx int32
	var by, bz, bA, dA, bB, dB, bC, dC, bD, dD, c, bE, dE, dF, bF, e int32
	var bG, bH, dG, dH, dI, dJ, bI, bJ, bK, bL, bM, bN, o, dK, dL, p int32
	var bO, bP, dM, dN, dO, dP, bQ, bR, bS, bT, bU, bV, dQ, aF, dR, Q int32
	var bW, bX, dS, dT, dU, bY, dV, dW, dX, dY, bZ, b0, dZ, d0, d1, d2 int32
	var b1, b2, d3, d4, G, b3, b4, n, b5, b6, b7, d5, d6, u, b8, b9 int32
	var ca, cb, cc, cd, Y, d7, d8, R, ce, d9, ea, cf, cg, ch, ci, cj int32
	var ck, eb, ec, S, cl, ed, ee, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var Z, cv, cw, aa, ab, cx, cy, aG, aH, H, cz, ef, eg, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, g, h, i, j, k, cJ, v, s, w, x int32
	var y, eh, ac, aI, ad, ae, af, aJ, cK, z, A, B, C, cL, cM, I int32
	var T, U, ei, aK, aL, ag, ah, cN, D, J, cO, cP, ai, cQ, cR, aj int32
	var cS, cT, ak, cU, cV, cW, al, ej, ek, el, am, cX, cY, an, cZ, c0 int32
	var ao, c1, c2, c3, V int32
	var em, en int64
	_, _, _ = dd, dg, el
	ap = 0
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aM = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	if l3 == ap {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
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
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 115210
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 30796
	dd = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto af
	}
	aY = K + 6360
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto ah
	}
	aZ = 3
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, K+124823, b)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao == 0 {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto i
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	c3 = m.G1
	Fn389(m, c3+115155, 1516, c3+2451)
	a = m.M
	V = 0
e:
	m.G0 = b + 96
	return V
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 115210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 30796
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, al+124823, b+32)
	a = m.M
	goto g
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a0 + 1
aj:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
ak:
	a2 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	az = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[26])))
	di = *(*int32)(unsafe.Add(a, uint32(az)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dh, az, di)
	a = m.M
	if L == 0 {
		goto al
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		q = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a3 + 1
	q = L
v:
	dm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dn = m.G43
	if dm == dn {
		goto am
	}
	ba = b + 68
	N = q
	E = 0
	bb = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	d = Fn400(m, N, ba, bb)
	a = m.M
	if E == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	bg = 0
	if d != 0 {
		goto ao
	}
	cH = bg
	cI = 1520
ap:
	g = t
	h = cH
	i = cI
	j = l
	k = 0
a:
	cJ = m.G1
	Fn389(m, cJ+115155, i, cJ+2451)
	a = m.M
	v = g
	s = h
	w = 0
	x = j
	y = k
c:
	if s == 0 {
		z = v
		A = w
		B = x
		C = y
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = v
	aI = s
	ad = w
	ae = x
	af = y
	aJ = eh
aq:
	if 1073741823 < aJ {
		z = ac
		A = ad
		B = ae
		C = af
		goto k
	}
	cK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cK
	if cK != 0 {
		z = ac
		A = ad
		B = ae
		C = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	z = ac
	A = ad
	B = ae
	C = af
k:
	if C == 0 {
		I = z
		T = A
		U = B
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cL {
		I = z
		T = A
		U = B
		goto f
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cM
	if cM != 0 {
		I = z
		T = A
		U = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	I = z
	T = A
	U = B
f:
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = I
	aL = ei
	ag = T
	ah = U
ar:
	if 1073741823 < aL {
		D = ag
		J = ah
		goto l
	}
	cN = aL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cN
	if cN != 0 {
		D = ag
		J = ah
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	D = ag
	J = ah
l:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cO {
		goto x
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cP
	if cP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto m
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cS {
		goto n
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT
	if cT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		V = D
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cU {
		V = D
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cV
	if cV != 0 {
		V = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	V = D
	goto e
q:
	switch l2 + -2 {
	case 0:
		aw = ap
		goto y
	case 1:
		goto as
	default:
		goto ae
	}
r:
	au = 0
	c5 = m.G1
	c6 = Fn526(m, l3, l1+l2<<2, b+64, au, b+80, l2, aq, c5+115210, au)
	a = m.M
	if c6 < au {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ != 0 {
		W = aQ
		goto at
	}
	c7 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aR {
		goto au
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aR + 1
au:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	W = aS
at:
	if 1 < uint32(l2) {
		l = W
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if c9 == 0 {
		cW = l2
		goto u
	}
	av = l2 + 1
	if av == 2 {
		l = W
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(b+80+av<<2)))
	if da == 0 {
		cW = av
		goto u
	}
	l = W
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	goto r
t:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto s
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	goto t
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aU + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aV + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	if aw != 0 {
		l = aw
		goto b
	}
	db = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aW {
		goto aA
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aW + 1
aA:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	l = aX
	goto b
as:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	aw = X
	goto y
af:
	aY = K + 7330
	goto ag
ah:
	aZ = 2
	goto ai
z:
	cH = 0
	cI = 1520
	goto ap
al:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto aC
	}
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, a4, dk)
	a = m.M
	if dl == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a5 = Fn411(m, az)
	a = m.M
	if a5 == 0 {
		goto z
	}
	q = a5
	goto v
am:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a7 + 1
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	ba = b + 64
	N = aA
	E = aB
	bb = 2
	goto an
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[27])))
	if d != dp {
		goto aF
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj <= 1073741823 {
		goto aG
	}
	D = d
	J = l
	goto l
aF:
	dq = m.G5
	if l != dq {
		c = l
		goto C
	}
	bl = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	aC = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	ds = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aC, ds)
	a = m.M
	if O == 0 {
		goto aH
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		r = O
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bm + 1
	r = O
D:
	dy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dz = m.G43
	if dy == dz {
		goto aI
	}
	bt = b + 68
	P = r
	F = 0
	bu = -2147483648
aJ:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bw = Fn400(m, P, bt, bu)
	a = m.M
	if F == bv {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	dA = m.G5
	if bw != 0 {
		goto aK
	}
	bB = 0
	g = d
	h = bB
	i = 1525
	j = dA
	k = bB
	goto a
aG:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	aK = d
	aL = bk
	ag = d
	ah = l
	goto ar
F:
	g = d
	h = bg
	i = 1525
	j = cG
	k = 0
	goto a
C:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bF = 0
	e = m.Env.PyObject_VectorcallMethod(m, dF, b+64, int32(-2147483645), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto G
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if e != 0 {
		goto aM
	}
	g = d
	h = 0
	i = 1527
	j = c
	k = bF
	goto a
aH:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aN
	}
	dt = m.G11
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.G5
	dw = m.Env.PyErr_GivenExceptionMatches(m, bn, du)
	a = m.M
	if dw == 0 {
		cG = dv
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	dx = m.G5
	bo = Fn411(m, aC)
	a = m.M
	if bo == 0 {
		cG = dx
		goto F
	}
	r = bo
	goto D
aI:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bp + 1
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bq + 1
aP:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bt = b + 64
	P = aD
	F = aE
	bu = 1
	goto aJ
aK:
	dB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < bC {
		goto I
	}
	dC = m.G5
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = bD
	if bD != 0 {
		goto I
	}
	dD = m.G5
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
I:
	c = bw
	goto C
aM:
	dG = m.G31
	if e == dG {
		goto J
	}
	dH = m.G30
	if e == dH {
		goto J
	}
	dI = m.G5
	if e != dI {
		goto aQ
	}
J:
	dJ = m.G31
	bK = base.B2i32(e == dJ)
aR:
	if bK == 0 {
		goto aS
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if bL <= 1073741823 {
		goto aT
	}
	I = d
	T = e
	U = c
	goto f
aQ:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aR
	}
	g = d
	h = e
	i = 1528
	j = c
	k = bI
	goto a
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
aU:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, dL, b+64, int32(-2147483647), o)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if p != 0 {
		goto aV
	}
	g = d
	h = e
	i = 1531
	j = c
	k = o
	goto a
aT:
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	ac = d
	aI = e
	ad = e
	ae = c
	af = 0
	aJ = bM
	goto aq
aV:
	dM = m.G31
	if p == dM {
		goto L
	}
	dN = m.G30
	if p == dN {
		goto L
	}
	dO = m.G5
	if p != dO {
		goto aW
	}
L:
	dP = m.G31
	bR = base.B2i32(p == dP)
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	if bR == 0 {
		goto aY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
aZ:
	bV = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[2])))
	aF = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[7])))
	dR = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aF, dR)
	a = m.M
	if Q == 0 {
		goto a0
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		H = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW + 1
	H = Q
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	cz = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cA = m.Env.PyObject_VectorcallMethod(m, eg, b+64, int32(-2147483645), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cD {
		goto P
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cE
	if cE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	cF = 0
	if cA != 0 {
		v = d
		s = e
		w = cA
		x = c
		y = cF
		goto c
	}
	g = d
	h = e
	i = 1532
	j = c
	k = cF
	goto a
p:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	g = d
	h = e
	i = aG
	j = c
	k = o
	goto a
Q:
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		g = d
		h = e
		i = aa
		j = c
		k = o
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		g = d
		h = e
		i = aa
		j = c
		k = o
		goto a
	}
	aG = aa
	aH = ab
	goto p
aW:
	bQ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bQ {
		bR = bQ
		goto aX
	}
	aa = 1531
	ab = p
	goto Q
R:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		g = d
		h = e
		i = Z
		j = c
		k = o
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw == 0 {
		aG = Z
		aH = c
		goto p
	}
	g = d
	h = e
	i = Z
	j = c
	k = o
	goto a
S:
	Z = 1532
	goto R
aY:
	dV = m.G31
	if d == dV {
		goto T
	}
	dW = m.G30
	if d == dW {
		goto T
	}
	dX = m.G5
	if d != dX {
		goto a1
	}
T:
	dY = m.G31
	b0 = base.B2i32(d == dY)
a2:
	if b0 != 0 {
		goto a3
	}
	dZ = m.G31
	if f == dZ {
		goto U
	}
	d0 = m.G30
	if f == d0 {
		goto U
	}
	d1 = m.G5
	if f != d1 {
		goto a4
	}
U:
	d2 = m.G31
	cd = base.B2i32(f == d2)
a5:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if cd == 0 {
		goto a6
	}
	if 1073741823 < Y {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
a7:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[7])))
	R = Fn383(m, d8)
	a = m.M
	if R == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	ce = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cf = m.Env.PyObject_VectorcallMethod(m, ea, b+64, int32(-2147483645), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto V
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	ck = 0
	if cf != 0 {
		v = d
		s = e
		w = cf
		x = c
		y = ck
		goto c
	}
	g = d
	h = e
	i = 1535
	j = c
	k = ck
	goto a
a0:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto a9
	}
	dS = m.G11
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bX, dT)
	a = m.M
	if dU == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	bY = Fn411(m, aF)
	a = m.M
	if bY != 0 {
		H = bY
		goto N
	}
	goto S
a1:
	bZ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bZ {
		b0 = bZ
		goto a2
	}
	g = d
	h = e
	i = 1533
	j = c
	k = 0
	goto a
a3:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b2 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	G = m.Env.PyObject_VectorcallMethod(m, d4, b+64, int32(-2147483645), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto X
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if G != 0 {
		goto bb
	}
	g = d
	h = e
	i = 1539
	j = c
	k = 0
	goto a
a4:
	b1 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= b1 {
		cd = b1
		goto a5
	}
	g = d
	h = e
	i = 1534
	j = c
	k = 0
	goto a
bb:
	n = Fn540(m, G, 1, 0)
	a = m.M
	if n == 0 {
		aa = 1539
		ab = G
		goto Q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b7 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	u = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if u == 0 {
		g = d
		h = e
		i = 1540
		j = c
		k = n
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto aa
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(cc <= 1073741823) {
		v = d
		s = e
		w = u
		x = c
		y = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cc + 1
	v = d
	s = e
	w = u
	x = c
	y = u
	goto c
a8:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if cs <= 1073741823 {
		goto bd
	}
	g = d
	h = e
	i = 1535
	j = c
	k = o
	goto a
a6:
	if 1073741823 < Y {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
be:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[34])))
	S = Fn383(m, ec)
	a = m.M
	if S == 0 {
		Z = 1537
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	cl = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cm = m.Env.PyObject_VectorcallMethod(m, ee, b+64, int32(-2147483645), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ab
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	cr = 0
	if cm != 0 {
		v = d
		s = e
		w = cm
		x = c
		y = cr
		goto c
	}
	g = d
	h = e
	i = 1537
	j = c
	k = cr
	goto a
bd:
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	cu = 1535
	if ct != 0 {
		g = d
		h = e
		i = cu
		j = c
		k = o
		goto a
	}
	aG = cu
	aH = c
	goto p
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b9, b, aC, ak, al, aD, am, aE, an, aF, ao, ca, cb, cc, cd int32
	var aG, ce, cf, cg, ap, ch, aq, aH, aI, ar, aJ, as, aK, ci, aL, cj int32
	var ck, v, cl, aM, aN, cm, cn, co, d, aO, g, aP, cp, at, cq, w int32
	var aQ, aR, cr, cs, ct, aS, e, cu, cv, Q, x, aT, aU, aV, aW, cw int32
	var cx, aX, cy, au, cz, aY, y, l, aZ, z, a0, a1, f, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, cA, av, cB, A, bb, bc, cC, cD, cE, bd int32
	var c, cF, be, cG, bf, cH, cI, h, bg, cJ, bh, cK, bi, cL, cM, i int32
	var aw, bj, cN, bk, cO, bl, cP, cQ, n, bm, cR, bn, cS, bo, cT, cU int32
	var s, cV, cW, ax, ay, bp, bq, br, bs, t, B, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, az, u, C, D, E, F int32
	var G, H, bI, bJ, aA, R, S, T, U, V, W, bK, bL, I, J, K int32
	var L, N, X, Y, Z, aa, ab, bM, bN, o, p, q, r, bO, bP, bQ int32
	var bR, j, k, bS, ac, O, bT, bU, ad, bV, bW, ae, bX, bY, af, bZ int32
	var b0, b1, ag, cX, cY, cZ, ah, b2, b3, ai, b4, b5, aj, b6, b7, b8 int32
	var P int32
	var c0, c1 int64
	_, _, _ = cl, co, cZ
	aB = 0
	b9 = m.G0
	b = b9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	if l3 == aB {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto h
	}
	if ak == 0 {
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
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 52216
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30796
	cl = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto P
	}
	aM = v + 6360
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 2 {
		goto R
	}
	aN = 3
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, v+124823, b)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	b8 = m.G1
	Fn389(m, b8+52197, 3095, b8+2451)
	a = m.M
	P = 0
d:
	m.G0 = b + 112
	return P
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b2 {
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b3
	if b3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 52216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 30796
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, ag+124823, b+32)
	a = m.M
	goto h
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
T:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	at = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[26])))
	cq = *(*int32)(unsafe.Add(a, uint32(at)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cp, at, cq)
	a = m.M
	if w == 0 {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		e = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
	e = w
v:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = m.G43
	if cu != cv {
		goto V
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
W:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
X:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	cw = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	cx = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[36])))
	if aX == 0 {
		goto Y
	}
	y = x
	l = aX
	aZ = b + 80
	z = Q
	a0 = 2
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
aa:
	f = m.Env.PyObject_Vectorcall(m, z, aZ, a0, l)
	a = m.M
	if y == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if f != 0 {
		goto ab
	}
	j = d
	k = 3097
a:
	bS = m.G1
	Fn389(m, bS+52197, k, bS+2451)
	a = m.M
	ac = j
	O = 0
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto z
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		P = O
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bZ {
		P = O
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	if b0 != 0 {
		P = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	P = O
	goto d
q:
	switch l2 + -2 {
	case 0:
		aI = 1
		goto A
	case 1:
		goto ad
	default:
		goto O
	}
r:
	ao = 0
	ca = m.G1
	cb = Fn526(m, l3, l1+l2<<2, b+80, ao, b+64, l2, ak, ca+52216, ao)
	a = m.M
	if cb < ao {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cc != 0 {
		goto ae
	}
	cd = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aG {
		goto af
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aG + 1
af:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
ae:
	if 1 < uint32(l2) {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cg == 0 {
		b1 = l2
		goto u
	}
	ap = l2 + 1
	if ap == 2 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+64+ap<<2)))
	if ch == 0 {
		b1 = ap
		goto u
	}
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto r
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto s
N:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	goto t
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aJ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aK + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	if aI == 0 {
		goto b
	}
	ci = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aL {
		goto al
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aL + 1
al:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	goto b
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aH + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	aI = 0
	goto A
P:
	aM = v + 7330
	goto Q
R:
	aN = 2
	goto S
U:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto B
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aR, cs)
	a = m.M
	if ct != 0 {
		goto an
	}
	j = d
	k = 3097
	goto a
B:
	aS = Fn411(m, at)
	a = m.M
	if aS != 0 {
		e = aS
		goto v
	}
	j = d
	k = 3097
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
n:
	j = f
	k = 3098
	goto a
e:
	if q == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto o
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		j = o
		k = p
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		j = o
		k = p
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		j = o
		k = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = o
	k = p
	goto a
C:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		o = X
		p = Z
		q = aa
		r = ab
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		o = X
		p = Z
		q = aa
		r = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = X
	p = Z
	q = aa
	r = ab
	goto e
f:
	if J == 0 {
		o = I
		p = K
		q = L
		r = N
		goto e
	}
	X = I
	Y = J
	Z = K
	aa = L
	ab = N
	goto C
D:
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		I = R
		J = S
		K = U
		L = V
		N = W
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		I = R
		J = S
		K = U
		L = V
		N = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	I = R
	J = S
	K = U
	L = V
	N = W
	goto f
ao:
	aA = 0
	R = d
	S = aA
	T = e
	U = 3097
	V = aA
	W = aA
	goto D
g:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if E == 0 {
		I = C
		J = D
		K = F
		L = G
		N = H
		goto f
	}
	R = C
	S = D
	T = E
	U = F
	V = G
	W = H
	goto D
Y:
	az = 0
	u = x
	C = d
	D = az
	E = Q
	F = 3097
	G = az
	H = az
	goto g
V:
	cy = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	cz = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[36])))
	if aY == au {
		goto ao
	}
	y = au
	l = aY
	aZ = b + 84
	z = e
	a0 = -2147483647
	goto Z
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	ba = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[2])))
	av = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37])))
	cB = *(*int32)(unsafe.Add(a, uint32(av)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cA, av, cB)
	a = m.M
	if A == 0 {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		c = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bb + 1
	c = A
G:
	cF = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[24])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bf == 0 {
		goto aq
	}
	cH = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, f, be)
	a = m.M
	h = cH
ar:
	if h != 0 {
		goto as
	}
	bg = 0
	X = f
	Y = c
	Z = 3098
	aa = bg
	ab = bg
	goto C
ap:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto at
	}
	cC = m.G11
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bc, cD)
	a = m.M
	if cE == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bd = Fn411(m, av)
	a = m.M
	if bd == 0 {
		goto n
	}
	c = bd
	goto G
aq:
	cI = m.Env.PyObject_GetAttr(m, f, be)
	a = m.M
	h = cI
	goto ar
as:
	cJ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[16])))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bi == 0 {
		goto au
	}
	cL = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	i = cL
av:
	aw = 0
	if i != 0 {
		goto aw
	}
	bj = 0
	u = h
	C = f
	D = c
	E = aw
	F = 3098
	G = bj
	H = bj
	goto g
au:
	cM = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	i = cM
	goto av
aw:
	cN = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[13])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bl == 0 {
		goto ax
	}
	cP = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, g, bk)
	a = m.M
	n = cP
ay:
	bm = 3099
	if n != 0 {
		goto az
	}
	u = h
	C = f
	D = c
	E = aw
	F = bm
	G = i
	H = 0
	goto g
ax:
	cQ = m.Env.PyObject_GetAttr(m, g, bk)
	a = m.M
	n = cQ
	goto ay
az:
	cR = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[4])))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bo == 0 {
		goto aA
	}
	cT = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, g, bn)
	a = m.M
	s = cT
aB:
	if s != 0 {
		goto aC
	}
	u = h
	C = f
	D = c
	E = aw
	F = bm
	G = i
	H = n
	goto g
aA:
	cU = m.Env.PyObject_GetAttr(m, g, bn)
	a = m.M
	s = cU
	goto aB
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G43
	if cV == cW {
		goto aD
	}
	t = 0
	B = c
	bt = b + 80 | 4
	bu = -2147483644
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bv = Fn400(m, B, bt, bu)
	a = m.M
	if t == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if bv == 0 {
		goto n
	}
	ac = f
	O = bv
	goto ac
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
aF:
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aG:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	t = ay
	B = ax
	bt = b + 80
	bu = 5
	goto aE
}
func Fn1604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, dz, b, dA, au, av, bd, aw, dB, dC, C, X, dD, dE, dF, Y int32
	var be, d, bf, dG, ax, dH, K, bg, Z, dI, dJ, dK, bh, bi, bj, dL int32
	var dM, dN, bk, s, dO, bl, dP, bm, dQ, dR, g, bn, bo, bp, bq, br int32
	var dS, ay, dT, L, bs, bt, dU, dV, dW, bu, t, dX, bv, dY, bw, dZ int32
	var d0, u, bx, by, d1, d2, d3, d4, bz, bA, bB, bC, bD, d5, az, d6 int32
	var N, bE, bF, bG, bH, bI, d7, bJ, d8, bK, d9, ea, aa, bL, eb, ec int32
	var ed, ee, ef, bM, eg, eh, h, ei, bN, F, ej, bO, bP, ek, aA, el int32
	var aB, D, em, bQ, bR, en, eo, ab, ep, eq, bS, er, bT, es, bU, c int32
	var o, p, et, O, eu, aC, ev, ew, ex, ey, bV, ez, eA, eB, bW, E int32
	var bX, ac, bY, bZ, b0, eC, aD, eD, P, b1, b2, eE, eF, eG, b3, v int32
	var eH, eI, aE, aF, b4, b5, b6, b7, G, Q, b8, b9, R, ca, cb, cc int32
	var cd, ce, cf, eJ, aG, eK, S, cg, ch, eL, eM, eN, ci, w, eO, cj int32
	var eP, ck, eQ, eR, x, cl, cm, eS, eT, aH, aI, cn, co, cp, cq, cr int32
	var T, H, cs, ct, cu, cv, cw, cx, eU, eV, aJ, cy, eW, eX, cz, cA int32
	var cB, cC, cD, y, eY, eZ, e0, e1, e2, aK, cE, cF, cG, cH, aL, e3 int32
	var cI, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, e, ff, cJ, fg int32
	var cK, fh, fi, f, aM, cL, aN, fj, cM, cN, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, ad, fv, aO, ae, cO, q, fw, fx, cP, fy, fz int32
	var cQ, cR, cS, cT, cU, af, cV, cW, aP, cX, cY, cZ, c0, aQ, ag, ah int32
	var ai, fA, c1, fB, c2, fC, fD, aR, c3, aS, aT, aU, aV, aW, aX, aj int32
	var aY, aZ, a0, a1, a2, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, U, ak, a3, a4, a5, a6, a7, a8, dj, dk, al, am int32
	var an, ao, ap, aq, dl, dm, V, a9, ba, bb, i, j, k, l, n, dn int32
	var I, J, z, A, B, do, dp, dq, dr, ds, dt, ar, as, du, dv, r int32
	var at, dw, dx, dy, W int32
	var fE int64
	_, _ = dF, dK
	bc = 0
	dz = m.G0
	b = dz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	dA = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(dA)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fE
	if l3 == bc {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto c
	}
	if au == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 33968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 125401
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, Z+124823, b)
	a = m.M
c:
	dy = m.G1
	Fn1374(m, dy+33954, 1122, dy+2848)
	a = m.M
	W = 0
f:
	m.G0 = b + 80
	return W
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		W = r
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dw {
		W = r
		goto f
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dx
	if dx != 0 {
		W = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	W = r
	goto f
w:
	du = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < du {
		r = ar
		goto b
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dv
	if dv != 0 {
		r = ar
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	r = ar
	goto b
d:
	if B == 0 {
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dq {
		goto k
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dr
	if dr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if A == 0 {
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		goto l
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if J == 0 {
		r = I
		goto b
	}
	ar = I
	as = J
	goto w
a:
	dn = m.G1
	Fn1374(m, dn+33954, k, dn+2848)
	a = m.M
	I = 0
	J = i
	z = j
	A = l
	B = n
	goto d
m:
	bb = 0
	i = bb
	j = bb
	k = a9
	l = bb
	n = ba
	goto a
e:
	a9 = V
	ba = 0
	goto m
x:
	V = 1130
	goto e
n:
	dO = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[41])))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bm == 0 {
		goto an
	}
	dQ = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, s, bl)
	a = m.M
	g = dQ
ao:
	bn = 0
	bo = 1130
	if g != 0 {
		goto ap
	}
	aS = s
	aT = 0
	aU = bn
	aV = bo
y:
	aW = 0
	aX = aW
	aj = aS
	aY = aT
	aZ = aU
	a0 = aW
	a1 = aV
	a2 = aW
aq:
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto z
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if aY != 0 {
		c6 = aX
		c7 = aY
		c8 = aZ
		c9 = a0
		da = a1
		db = a2
		goto A
	}
	i = aZ
	j = a0
	k = a1
	l = a2
	n = aX
	goto a
ar:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto as
	}
	dL = m.G11
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bj, dM)
	a = m.M
	if dN == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bk = Fn1377(m, ax)
	a = m.M
	if bk == 0 {
		goto x
	}
	s = bk
	goto n
at:
	if C == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
o:
	bf = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[39])))
	ax = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[40])))
	dH = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dG, ax, dH)
	a = m.M
	if K == 0 {
		goto ar
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		s = K
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bg + 1
	s = K
	goto n
u:
	if l2 != 1 {
		goto am
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = be + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	d = Y
	goto o
v:
	aw = 0
	dB = m.G1
	dC = Fn1500(m, l3, l1+l2<<2, b+64, aw, b+60, l2, au, dB+33968, aw)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dC < aw {
		goto at
	}
	if l2 != 0 {
		d = C
		goto o
	}
	if C != 0 {
		d = C
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 33968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 125401
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, X+124823, b+32)
	a = m.M
	goto c
al:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bd + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	goto v
an:
	dR = m.Env.PyObject_GetAttr(m, s, bl)
	a = m.M
	g = dR
	goto ao
B:
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		i = al
		j = am
		k = an
		l = ap
		n = aq
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		i = al
		j = am
		k = an
		l = ap
		n = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	i = al
	j = am
	k = an
	l = ap
	n = aq
	goto a
C:
	dj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if a6 == 0 {
		i = a3
		j = a4
		k = a5
		l = a7
		n = a8
		goto a
	}
	al = a3
	am = a4
	an = a5
	ao = a6
	ap = a7
	aq = a8
	goto B
E:
	U = 0
	ak = g
	a3 = U
	a4 = U
	a5 = 1130
	a6 = U
	a7 = U
	a8 = U
	goto C
F:
	ak = dd
	a3 = de
	a4 = df
	a5 = dg
	a6 = dh
	a7 = di
	a8 = dc
	goto C
A:
	dc = c6
	dd = c7
	de = c8
	df = c9
	dg = da
	dh = 0
	di = db
	goto F
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	br = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[39])))
	ay = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[40])))
	dT = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dS, ay, dT)
	a = m.M
	if L == 0 {
		goto aw
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bs {
		t = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bs + 1
	t = L
H:
	dX = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[42])))
	dY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bw == 0 {
		goto ax
	}
	dZ = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, t, bv)
	a = m.M
	u = dZ
ay:
	if u == 0 {
		aS = t
		aT = g
		aU = bn
		aV = bo
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if d2 < 0 {
		goto J
	}
	d3 = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	if d3 != 0 {
		goto J
	}
	d4 = m.Env.PyObject_IsInstance(m, d, u)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if d4 != 0 {
		goto g
	}
	bD = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[39])))
	az = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[43])))
	d6 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d5, az, d6)
	a = m.M
	if N == 0 {
		goto az
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		E = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
	E = N
M:
	bX = m.Env.PyObject_IsInstance(m, d, E)
	a = m.M
	if bX != -1 {
		goto aA
	}
	ac = 0
	al = ac
	am = ac
	an = 1142
	ao = E
	ap = ac
	aq = ac
	goto B
aw:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aB
	}
	dU = m.G11
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bt, dV)
	a = m.M
	if dW == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bu = Fn1377(m, ay)
	a = m.M
	if bu == 0 {
		goto E
	}
	t = bu
	goto H
ax:
	d0 = m.Env.PyObject_GetAttr(m, t, bv)
	a = m.M
	u = d0
	goto ay
p:
	fA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[44])))
	fB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if c2 == 0 {
		goto aC
	}
	fC = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	aR = fC
aD:
	c3 = 0
	if aR != 0 {
		I = aR
		J = c3
		z = ag
		A = ah
		B = ai
		goto d
	}
	i = c3
	j = ag
	k = 1140
	l = ah
	n = ai
	goto a
N:
	ag = aQ
	ah = c0
	ai = aQ
	goto p
O:
	i = 0
	j = o
	k = cZ
	l = p
	n = c
	goto a
aE:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G17
	if aL != e3 {
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		e = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
	e = c
h:
	if e != 0 {
		goto aG
	}
	cZ = 1141
	goto O
q:
	ag = o
	ah = p
	ai = c
	goto p
P:
	if cH == 0 {
		goto aE
	}
	goto q
i:
	cD = 1139
	y = m.Env.PyObject_RichCompare(m, c, O, int32(2))
	a = m.M
	if y == 0 {
		cZ = cD
		goto O
	}
	eY = m.G31
	if y == eY {
		goto Q
	}
	eZ = m.G30
	if y == eZ {
		goto Q
	}
	e0 = m.G5
	if y != e0 {
		goto aH
	}
Q:
	e1 = m.G31
	aK = base.B2i32(y == e1)
aI:
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto R
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	cG = 0
	if cG <= aK {
		cH = aK
		goto P
	}
	i = cG
	j = o
	k = cD
	l = p
	n = c
	goto a
S:
	V = 1142
	goto e
az:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aJ
	}
	ez = m.G11
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bV, eA)
	a = m.M
	if eB == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bW = Fn1377(m, az)
	a = m.M
	if bW == 0 {
		goto S
	}
	E = bW
	goto M
g:
	d7 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[45])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bK == 0 {
		goto aK
	}
	d9 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, bJ)
	a = m.M
	aa = d9
aL:
	if aa != 0 {
		goto aM
	}
	V = 1131
	goto e
J:
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto T
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto g
aK:
	ea = m.Env.PyObject_GetAttr(m, d, bJ)
	a = m.M
	aa = ea
	goto aL
aM:
	bL = 0
	eb = m.G5
	if aa != eb {
		c = aa
		o = bL
		p = bL
		goto U
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[46])))
	ee = m.Env.PyObject_GetOptionalAttr(m, d, ed, b+64)
	a = m.M
	if ee != 0 {
		goto aN
	}
	ef = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bM {
		goto aO
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bM + 1
aO:
	eh = m.G5
	c0 = 0
	aQ = eh
	goto N
U:
	et = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[47])))
	eu = m.G5
	if O == eu {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = m.G35
	if aC == ev {
		goto i
	}
	ew = m.G36
	if aC != ew {
		goto aP
	}
	if c == O {
		goto q
	}
	goto i
aN:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ei = m.G5
	if h == 0 {
		a9 = 1135
		ba = ei
		goto m
	}
	bN = m.G5
	if h == bN {
		c0 = 0
		aQ = bN
		goto N
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if -1 < ej {
		goto aQ
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if bO <= 1073741823 {
		goto aR
	}
	aB = F
	D = h
V:
	em = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[45])))
	bR = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if bR == 0 {
		goto aS
	}
	en = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, D, bQ)
	a = m.M
	ab = en
aT:
	ep = m.G5
	if ab != 0 {
		goto aU
	}
	i = 0
	j = h
	k = 1138
	l = D
	n = ep
	goto a
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if bP <= 1073741823 {
		goto aV
	}
	aA = F
aW:
	el = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = el
	D = aA
	goto V
aR:
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
	aB = F
	D = h
	goto V
aV:
	*(*int32)(unsafe.Add(a, uint32(F))) = bP + 1
	ek = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = ek
	goto aW
aS:
	eo = m.Env.PyObject_GetAttr(m, D, bQ)
	a = m.M
	ab = eo
	goto aT
aU:
	eq = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bS {
		goto W
	}
	er = m.G5
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = bT
	if bT != 0 {
		goto W
	}
	es = m.G5
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
W:
	bU = m.G5
	if ab == bU {
		ag = h
		ah = D
		ai = bU
		goto p
	}
	c = ab
	o = h
	p = D
	goto U
aP:
	ex = m.G17
	if aC != ex {
		goto i
	}
	if c == O {
		goto q
	}
	ey = m.Env.PyUnicode_Equal(m, c, O)
	a = m.M
	cH = base.B2i32(ey != 0)
	goto P
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto X
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if bX == 0 {
		goto aX
	}
	b0 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[39])))
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[48])))
	eD = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aD, eD)
	a = m.M
	if P == 0 {
		goto aY
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		v = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b1 + 1
	v = P
Y:
	eH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eI = m.G43
	if eH == eI {
		goto aZ
	}
	G = 0
	Q = v
	b8 = b + 68
	b9 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	R = Fn1366(m, Q, b8, b9)
	a = m.M
	if G == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	ce = 0
	if R != 0 {
		goto a1
	}
	a9 = 1143
	ba = ce
	goto m
aa:
	V = 1143
	goto e
ab:
	cC = 0
	i = R
	j = cC
	k = cA
	l = cC
	n = cB
	goto a
ac:
	cA = 1144
	cB = ce
	goto ab
aX:
	eU = m.G61
	if d != eU {
		goto a2
	}
	eV = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[49])))
	cy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cy {
		r = aJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cy + 1
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[49])))
	r = eX
	goto b
aY:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto a3
	}
	eE = m.G11
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, b2, eF)
	a = m.M
	if eG == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	b3 = Fn1377(m, aD)
	a = m.M
	if b3 == 0 {
		goto aa
	}
	v = b3
	goto Y
aZ:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
a4:
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b5 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b5 + 1
a5:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto ad
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	G = aF
	Q = aE
	b8 = b + 64
	b9 = 2
	goto a0
a1:
	cf = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[39])))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[50])))
	eK = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, aG, eK)
	a = m.M
	if S == 0 {
		goto a6
	}
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cg {
		w = S
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cg + 1
	w = S
ae:
	eO = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[51])))
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if ck == 0 {
		goto a7
	}
	eQ = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, w, cj)
	a = m.M
	x = eQ
a8:
	if x != 0 {
		goto a9
	}
	aS = w
	aT = 0
	aU = R
	aV = 1144
	goto y
a6:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto ba
	}
	eL = m.G11
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, ch, eM)
	a = m.M
	if eN == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	ci = Fn1377(m, aG)
	a = m.M
	if ci == 0 {
		goto ac
	}
	w = ci
	goto ae
a7:
	eR = m.Env.PyObject_GetAttr(m, w, cj)
	a = m.M
	x = eR
	goto a8
a9:
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto af
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	eS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eT = m.G43
	if eS == eT {
		goto bb
	}
	cr = b + 68
	T = x
	H = 0
	cs = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	ct = Fn1366(m, T, cr, cs)
	a = m.M
	if H == 0 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cu {
		goto s
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cv
	if cv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if ct != 0 {
		ar = ct
		as = R
		goto w
	}
	cA = 1144
	cB = 0
	goto ab
bb:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cn {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cn + 1
bd:
	co = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < co {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = co + 1
be:
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto ah
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cq
	if cq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	cr = b + 64
	T = aH
	H = aI
	cs = 2
	goto bc
a2:
	cz = m.Env.PyObject_Repr(m, d)
	a = m.M
	if cz != 0 {
		r = cz
		goto b
	}
	V = 1147
	goto e
aH:
	e2 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aK = e2
	goto aI
aF:
	e4 = m.G36
	if aL == e4 {
		e5 = m.G36
		e6 = *(*int32)(unsafe.Add(a, uint32(e5)+44))
		e7 = m.T0[e6].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		e = e7
		goto h
	}
	e8 = m.G35
	if aL == e8 {
		e9 = m.G35
		fa = *(*int32)(unsafe.Add(a, uint32(e9)+44))
		fb = m.T0[fa].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		e = fb
		goto h
	}
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[52])))
	fe = m.Env.PyObject_Format(m, c, fd)
	a = m.M
	e = fe
	goto h
aG:
	ff = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[44])))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cK == 0 {
		goto bf
	}
	fh = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, d, cJ)
	a = m.M
	f = fh
bg:
	aM = 0
	cL = 1141
	if f == aM {
		c6 = c
		c7 = e
		c8 = aM
		c9 = o
		da = cL
		db = p
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fj = m.G17
	if aN != fj {
		goto bh
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if cM <= 1073741823 {
		goto bi
	}
	q = f
t:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	fy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cR = 25
	cS = 31
	cT = 2
	cU = 7
	af = Fn1549(m, b+64, 3, fy+fz+1, cQ<<(uint(cR)%32)>>(uint(cS)%32)+int32(uint32(cQ)>>(uint(cT)%32))&cU|(cP<<(uint(cR)%32)>>(uint(cS)%32)+int32(uint32(cP)>>(uint(cT)%32))&cU))
	a = m.M
	if af != 0 {
		goto bj
	}
	aX = c
	aj = q
	aY = e
	aZ = 0
	a0 = o
	a1 = 1141
	a2 = p
	goto aq
bf:
	fi = m.Env.PyObject_GetAttr(m, d, cJ)
	a = m.M
	f = fi
	goto bg
ai:
	if 1073741823 < aO {
		q = ae
		goto t
	}
	cO = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		q = ae
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = ae
	goto t
bh:
	fk = m.G36
	if aN != fk {
		goto bk
	}
	fl = m.G36
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+44))
	fn = m.T0[fm].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ad = fn
aj:
	if ad == 0 {
		dc = c
		dd = e
		de = aM
		df = o
		dg = cL
		dh = f
		di = p
		goto F
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = fv
	ae = ad
	goto ai
bi:
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	aO = cN
	ae = f
	goto ai
bk:
	fo = m.G35
	if aN == fo {
		fp = m.G35
		fq = *(*int32)(unsafe.Add(a, uint32(fp)+44))
		fr = m.T0[fq].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ad = fr
		goto aj
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[52])))
	fu = m.Env.PyObject_Format(m, f, ft)
	a = m.M
	ad = fu
	goto aj
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto ak
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	aP = 0
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(cX <= 1073741823) {
		I = af
		J = aP
		z = o
		A = p
		B = c
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		I = af
		J = aP
		z = o
		A = p
		B = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = af
	J = aP
	z = o
	A = p
	B = c
	goto d
aC:
	fD = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	aR = fD
	goto aD
}
func Fn3410(m *base.Module) int32 {
	a := m.M
	var aC, b, L, c, j, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, N, k, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, O int32
	var h, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, P, i int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, Q, p, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, R, d, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, S, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, T, t, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, U, w, ce, cf, cg, ch, ci, cj, V, x, ck int32
	var cl, cm, cn, co, cp, W, e, cq, cr, cs, ct, cu, cv, X, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, Y, cI, cJ, cK, cL, Z int32
	var o, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aa, q, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, ab, l, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, ac, f, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, ad, v, du, dv, dw, dx, dy, dz, dA, ae, u, dB, dC int32
	var dD, dE, dF, dG, dH, dI, af, g, dJ, dK, ag, ah, ai, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, aj, n, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, ak, y, d5, d6, d7, d8, d9, ea, al, z, eb, ec, ed int32
	var ee, ef, eg, am, A, eh, ei, ej, ek, el, em, an, B, en, eo, ep int32
	var eq, er, es, ao, C, et, eu, ev, ew, ex, ap, D, ey, ez, eA, eB int32
	var eC, aq, E, eD, eE, eF, eG, eH, ar, F, eI, eJ, eK, eL, eM, as int32
	var G, eN, eO, eP, eQ, eR, at, r, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, au, H, e1, e2, e3, e4, e5, av, s, e6, e7, e8, e9, fa, fb int32
	var fc, fd, aw, ax, ay, J, az, K, aA, aB, I int32
	var fe int64
	aC = m.G0
	b = aC - 256
	m.G0 = b
	L = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = L
		goto b
	}
	j = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	N = Fn3450(m, b+124, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))) = N
	if N == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	O = Fn3450(m, b+120, b+128, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69]))) = O
	if O == 0 {
		goto a
	}
	h = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	P = Fn3450(m, b+116, b+128, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73]))) = P
	if P == 0 {
		goto a
	}
	i = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	Q = Fn3450(m, b+112, b+128, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	R = Fn3450(m, b+108, b+128, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bJ
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	T = Fn3450(m, b+104, b+128, b4, b3, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62])))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	U = Fn3450(m, b+100, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	V = Fn3450(m, b+96, b+128, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112]))) = V
	if V == 0 {
		goto a
	}
	x = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	co = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	W = Fn3450(m, b+92, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cH
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Y
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	Z = Fn3450(m, b+88, b+128, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = Z
	if Z == 0 {
		goto a
	}
	o = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	aa = Fn3450(m, b+84, b+128, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139]))) = aa
	if aa == 0 {
		goto a
	}
	q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	ab = Fn3450(m, b+80, b+128, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144]))) = ab
	if ab == 0 {
		goto a
	}
	l = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	de = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	df = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = df
	ac = Fn3450(m, b+76, b+128, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148]))) = ac
	if ac == 0 {
		goto a
	}
	f = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	ad = Fn3450(m, b+72, b+128, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = ad
	if ad == 0 {
		goto a
	}
	v = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	ae = Fn3450(m, b+68, b+128, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159]))) = ae
	if ae == 0 {
		goto a
	}
	u = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162])))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
	af = Fn3450(m, b+64, b+128, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	aj = Fn3450(m, b+60, b+128, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175]))) = aj
	if aj == 0 {
		goto a
	}
	n = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	ak = Fn3450(m, b+56, b+128, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	al = Fn3450(m, b+52, b+128, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188]))) = al
	if al == 0 {
		goto a
	}
	z = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	ef = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[186])))
	eg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	am = Fn3450(m, b+48, b+128, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190]))) = am
	if am == 0 {
		goto a
	}
	A = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
	el = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[193])))
	em = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[194])))
	an = Fn3450(m, b+44, b+128, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[195]))) = an
	if an == 0 {
		goto a
	}
	B = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	er = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	es = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	ao = Fn3450(m, b+40, b+128, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[199]))) = ao
	if ao == 0 {
		goto a
	}
	C = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62])))
	ew = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	ex = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	ap = Fn3450(m, b+36, b+128, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = ap
	if ap == 0 {
		goto a
	}
	D = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	eB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[205])))
	eC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[206])))
	aq = Fn3450(m, b+32, b+128, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207]))) = aq
	if aq == 0 {
		goto a
	}
	E = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	eG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	eH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
	ar = Fn3450(m, b+28, b+128, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[212]))) = ar
	if ar == 0 {
		goto a
	}
	F = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	eL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214])))
	eM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215])))
	as = Fn3450(m, b+24, b+128, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216]))) = as
	if as == 0 {
		goto a
	}
	G = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[62])))
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	eR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219])))
	at = Fn3450(m, b+20, b+128, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[220]))) = at
	if at == 0 {
		goto a
	}
	r = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	eZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223])))
	e0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	au = Fn3450(m, b+16, b+128, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225]))) = au
	if au == 0 {
		goto a
	}
	H = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	e4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[227])))
	e5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[228])))
	av = Fn3450(m, b+12, b+128, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[229]))) = av
	if av == 0 {
		goto a
	}
	s = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e8
	fe = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = fe
	e9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	fc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[233])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[234])))
	aw = Fn3450(m, b+8, b+128, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235]))) = aw
	if aw == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		I = 0
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	J = 0
	if ay == J {
		aB = J
		goto c
	}
	I = J
b:
	m.G0 = b + 256
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aB
	goto b
a:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		I = L
		goto b
	}
	K = -1
	aA = az + K
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		I = K
		goto b
	}
	aB = K
	goto c
}
func Fn4563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, c7, b, c8, ad, ae, aJ, c9, da, B, Y, db, dc, dd, Z, aK int32
	var c, de, aL, df, aM, dg, aa, dh, di, dj, aN, aO, dk, d, aP, aQ int32
	var dl, af, dm, J, aR, aS, dn, do, dp, aT, n, dq, aU, dr, aV, ds int32
	var dt, o, ag, aW, aX, du, aY, dv, aZ, dw, dx, C, a0, a1, ah, a2 int32
	var a3, a4, ai, dy, dz, x, dA, dB, aj, ak, a5, a6, a7, a8, a9, al int32
	var K, ba, dC, dD, L, bb, bc, N, bd, be, bf, bg, bh, dE, am, dF int32
	var O, bi, bj, dG, dH, dI, bk, p, dJ, bl, dK, bm, dL, dM, q, an int32
	var bn, bo, dN, bp, dO, bq, dP, dQ, D, br, bs, ao, bt, bu, bv, dR int32
	var bw, dS, bx, dT, by, dU, dV, bz, dW, ap, dX, P, bA, bB, dY, dZ int32
	var d0, bC, r, d1, bD, d2, bE, d3, d4, s, aq, bF, bG, d5, bH, d6 int32
	var bI, d7, d8, E, bJ, bK, ar, bL, bM, bN, as, d9, ea, y, eb, ec int32
	var at, au, bO, bP, bQ, bR, bS, av, Q, bT, ed, ee, R, bU, bV, S int32
	var bW, bX, bY, aw, bZ, ef, ax, eg, T, b0, b1, eh, ei, ej, b2, t int32
	var ek, b3, el, b4, em, en, u, ay, b5, b6, eo, b7, ep, b8, eq, er int32
	var F, b9, ca, cb, cc, cd, ce, cf, cg, ch, ab, es, et, z, eu, ev int32
	var az, aA, ci, cj, ck, cl, aB, U, cm, cn, ew, ex, H, co, cp, aC int32
	var ey, cq, ez, cr, eA, eB, I, ac, cs, ct, cu, cv, cw, aD, cx, eC int32
	var aE, eD, V, cy, cz, eE, eF, eG, cA, v, eH, cB, eI, cC, eJ, eK int32
	var w, aF, cD, cE, eL, cF, eM, cG, eN, eO, G, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, eP, cQ, eQ, cR, eR, eS, W, cS, cT, cU, cV, cW int32
	var cX, cY, aG, aH, A, i, j, cZ, c0, c1, e, f, g, h, c2, c3 int32
	var k, l, c4, c5, c6, X int32
	var eT int64
	_, _ = dd, dj
	aI = 0
	c7 = m.G0
	b = c7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	c8 = m.G1
	eT = *(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eT
	if l3 == aI {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto e
	}
	if ad == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 50364
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 125401
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, aa+124823, b)
	a = m.M
e:
	c6 = m.G1
	Fn4395(m, c6+50334, 389, c6+1687)
	a = m.M
	X = 0
f:
	m.G0 = b + 64
	return X
k:
	aP = 0
	if d != 0 {
		goto W
	}
	A = 398
d:
	i = 0
	j = A
b:
	cZ = 0
	c0 = i
	c1 = j
X:
	e = cZ
	f = c0
	g = 0
	h = c1
a:
	Fn4369(m, d)
	a = m.M
	Fn4369(m, g)
	a = m.M
	Fn4369(m, e)
	a = m.M
	Fn4369(m, f)
	a = m.M
	c2 = m.G1
	Fn4395(m, c2+50334, h, c2+1687)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c3 == 0 {
		X = aP
		goto f
	}
	k = c3
	l = aP
c:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		X = l
		goto f
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		X = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	X = l
	goto f
Y:
	dk = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	d = dk
	goto k
Z:
	if B == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
g:
	de = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[237])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if aM == 0 {
		goto Y
	}
	dg = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	d = dg
	goto k
i:
	if l2 != 1 {
		goto V
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aK + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	c = Z
	goto g
j:
	c9 = m.G1
	da = Fn4519(m, l3, l1+l2<<2, b+56, b+52, l2, ad, c9+50364)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if da < 0 {
		goto Z
	}
	if l2 != 0 {
		c = B
		goto g
	}
	if B != 0 {
		c = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 50364
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 125401
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, Y+124823, b+32)
	a = m.M
	goto e
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto j
W:
	aQ = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[238])))
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[239])))
	dm = *(*int32)(unsafe.Add(a, uint32(af)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dl, af, dm)
	a = m.M
	if J == 0 {
		goto ac
	}
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		n = J
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
	n = J
l:
	dq = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[240])))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if aV == 0 {
		goto ad
	}
	ds = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, n, aU)
	a = m.M
	o = ds
ae:
	ag = 399
	if o == 0 {
		cH = n
		cI = ag
		goto m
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
	du = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[241])))
	dv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if aZ == 0 {
		goto af
	}
	dw = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, o, aY)
	a = m.M
	C = dw
ag:
	if C == 0 {
		b9 = o
		ca = ag
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ah = 0
	a2 = Fn4564(m, d, C)
	a = m.M
	if ah <= a2 {
		goto ah
	}
	e = ah
	f = 0
	g = C
	h = ag
	goto a
q:
	A = 399
	goto d
ac:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	dn = m.G11
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, aS, do)
	a = m.M
	if dp == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aT = Fn4398(m, af)
	a = m.M
	if aT == 0 {
		goto q
	}
	n = aT
	goto l
ad:
	dt = m.Env.PyObject_GetAttr(m, n, aU)
	a = m.M
	o = dt
	goto ae
h:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	A = aH
	goto d
r:
	i = 0
	j = 401
	goto b
s:
	i = 0
	j = 403
	goto b
t:
	i = 0
	j = 405
	goto b
u:
	i = 0
	j = 407
	goto b
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto v
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	cM = 0
	cN = Fn4564(m, d, G)
	a = m.M
	if cN < cM {
		cZ = cM
		c0 = G
		c1 = aF
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		goto w
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cP
	if cP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if cN == 0 {
		goto ak
	}
	eP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[242])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cR == 0 {
		goto al
	}
	eR = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	W = eR
am:
	if W != 0 {
		goto an
	}
	i = 0
	j = 408
	goto b
m:
	cJ = 0
	e = cJ
	f = cJ
	g = cH
	h = cI
	goto a
af:
	dx = m.Env.PyObject_GetAttr(m, o, aY)
	a = m.M
	C = dx
	goto ag
ao:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	ce = 0
	cf = Fn4564(m, d, F)
	a = m.M
	if ce <= cf {
		goto ap
	}
	e = 0
	f = ce
	g = F
	h = ay
	goto a
o:
	cb = 0
	e = b9
	f = cb
	g = cb
	h = ca
	goto a
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if a2 == 0 {
		goto aq
	}
	ai = 400
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[243])))
	x = Fn4384(m, dz)
	a = m.M
	if x == 0 {
		A = ai
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dB = m.G43
	if dA == dB {
		goto ar
	}
	a9 = b + 60
	al = 0
	K = x
	ba = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	L = Fn4386(m, K, a9, ba)
	a = m.M
	Fn4369(m, al)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	if L == 0 {
		A = ai
		goto d
	}
	N = 0
	Fn4429(m, L, N, N, N)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		i = N
		j = ai
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	bf = 400
	bg = 0
	if be != 0 {
		e = bg
		f = N
		g = bg
		h = bf
		goto a
	}
	aG = L
	aH = bf
	goto h
aq:
	bh = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[238])))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[239])))
	dF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dE, am, dF)
	a = m.M
	if O == 0 {
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		p = O
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bi + 1
	p = O
A:
	dJ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[240])))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bm == 0 {
		goto au
	}
	dL = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, p, bl)
	a = m.M
	q = dL
av:
	an = 401
	if q != 0 {
		goto aw
	}
	e = ah
	f = 0
	g = p
	h = an
	goto a
ar:
	aj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
ax:
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a6 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a6 + 1
ay:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	a9 = b + 56
	al = ak
	K = aj
	ba = 2
	goto as
at:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto az
	}
	dG = m.G11
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bj, dH)
	a = m.M
	if dI == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bk = Fn4398(m, am)
	a = m.M
	if bk == 0 {
		goto r
	}
	p = bk
	goto A
au:
	dM = m.Env.PyObject_GetAttr(m, p, bl)
	a = m.M
	q = dM
	goto av
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	dN = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[245])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bq == 0 {
		goto aA
	}
	dP = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, q, bp)
	a = m.M
	D = dP
aB:
	if D == 0 {
		i = q
		j = an
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	ao = 0
	bt = Fn4564(m, d, D)
	a = m.M
	if ao <= bt {
		goto aC
	}
	e = ao
	f = 0
	g = D
	h = an
	goto a
aA:
	dQ = m.Env.PyObject_GetAttr(m, q, bp)
	a = m.M
	D = dQ
	goto aB
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	if bt == 0 {
		goto aD
	}
	dR = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bw {
		goto aE
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = bw + 1
aE:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = m.G5
	if 1073741823 < bx {
		k = c
		l = dT
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	dU = m.G5
	if by != 0 {
		k = c
		l = dU
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dV = m.G5
	k = c
	l = dV
	goto c
aD:
	bz = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[238])))
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[239])))
	dX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dW, ap, dX)
	a = m.M
	if P == 0 {
		goto aF
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		r = P
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bA + 1
	r = P
F:
	d1 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[240])))
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bE == 0 {
		goto aG
	}
	d3 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, r, bD)
	a = m.M
	s = d3
aH:
	aq = 403
	if s != 0 {
		goto aI
	}
	e = ao
	f = 0
	g = r
	h = aq
	goto a
aF:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto aJ
	}
	dY = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bB, dZ)
	a = m.M
	if d0 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bC = Fn4398(m, ap)
	a = m.M
	if bC == 0 {
		goto s
	}
	r = bC
	goto F
aG:
	d4 = m.Env.PyObject_GetAttr(m, r, bD)
	a = m.M
	s = d4
	goto aH
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	d5 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[246])))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bI == 0 {
		goto aK
	}
	d7 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, s, bH)
	a = m.M
	E = d7
aL:
	if E == 0 {
		i = s
		j = aq
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto H
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	ar = 0
	bL = Fn4564(m, d, E)
	a = m.M
	if ar <= bL {
		goto aM
	}
	e = 0
	f = ar
	g = E
	h = aq
	goto a
aK:
	d8 = m.Env.PyObject_GetAttr(m, s, bH)
	a = m.M
	E = d8
	goto aL
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if bL == 0 {
		goto aN
	}
	as = 404
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[247])))
	y = Fn4384(m, ea)
	a = m.M
	if y == 0 {
		A = as
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ec = m.G43
	if eb == ec {
		goto aO
	}
	bS = b + 60
	av = 0
	Q = y
	bT = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ee
	R = Fn4386(m, Q, bS, bT)
	a = m.M
	Fn4369(m, av)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto J
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	if R == 0 {
		A = as
		goto d
	}
	S = 0
	Fn4429(m, R, S, S, S)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		i = S
		j = as
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	bY = 404
	aw = 0
	if bX == aw {
		aG = R
		aH = bY
		goto h
	}
	e = aw
	f = S
	g = aw
	h = bY
	goto a
aN:
	bZ = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[238])))
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[239])))
	eg = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ef, ax, eg)
	a = m.M
	if T == 0 {
		goto aQ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		t = T
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b0 + 1
	t = T
K:
	ek = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[240])))
	el = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if b4 == 0 {
		goto aR
	}
	em = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, t, b3)
	a = m.M
	u = em
aS:
	ay = 405
	if u != 0 {
		goto aT
	}
	e = 0
	f = ar
	g = t
	h = ay
	goto a
aO:
	at = *(*int32)(unsafe.Add(a, uint32(y)+8))
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bO + 1
aU:
	bP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bP + 1
aV:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	bS = b + 56
	av = au
	Q = at
	bT = 2
	goto aP
aQ:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aW
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, b1, ei)
	a = m.M
	if ej == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b2 = Fn4398(m, ax)
	a = m.M
	if b2 == 0 {
		goto t
	}
	t = b2
	goto K
aR:
	en = m.Env.PyObject_GetAttr(m, t, b3)
	a = m.M
	u = en
	goto aS
aT:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	eo = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[249])))
	ep = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b8 == 0 {
		goto aX
	}
	eq = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, u, b7)
	a = m.M
	F = eq
aY:
	if F != 0 {
		goto ao
	}
	b9 = u
	ca = ay
	goto o
aX:
	er = m.Env.PyObject_GetAttr(m, u, b7)
	a = m.M
	F = er
	goto aY
ap:
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if cf == 0 {
		goto aZ
	}
	ab = 406
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[247])))
	z = Fn4384(m, et)
	a = m.M
	if z == 0 {
		A = ab
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ev = m.G43
	if eu == ev {
		goto a0
	}
	aB = 0
	U = z
	cm = b + 60
	cn = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ex
	H = Fn4386(m, U, cm, cn)
	a = m.M
	Fn4369(m, aB)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto O
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	aC = 0
	if H == aC {
		i = aC
		j = ab
		goto b
	}
	ey = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[242])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cr == 0 {
		goto a2
	}
	eA = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	I = eA
a3:
	if I != 0 {
		goto a4
	}
	e = 0
	f = aC
	g = H
	h = ab
	goto a
aZ:
	cx = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[238])))
	aE = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[239])))
	eD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aE, eD)
	a = m.M
	if V == 0 {
		goto a5
	}
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		v = V
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cy + 1
	v = V
P:
	eH = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[240])))
	eI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cC == 0 {
		goto a6
	}
	eJ = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, v, cB)
	a = m.M
	w = eJ
a7:
	aF = 407
	if w == 0 {
		i = v
		j = aF
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto Q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	eL = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[250])))
	eM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cG == 0 {
		goto a8
	}
	eN = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, w, cF)
	a = m.M
	G = eN
a9:
	if G != 0 {
		goto aj
	}
	cH = w
	cI = aF
	goto m
a0:
	az = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ci {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ci + 1
ba:
	cj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cj + 1
bb:
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	aB = aA
	U = az
	cm = b + 56
	cn = 2
	goto a1
a2:
	eB = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	I = eB
	goto a3
a4:
	ac = 0
	Fn4429(m, H, ac, ac, I)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto S
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cu {
		i = ac
		j = ab
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cv
	cw = 406
	aD = 0
	if cv == aD {
		aG = I
		aH = cw
		goto h
	}
	e = aD
	f = ac
	g = aD
	h = cw
	goto a
a5:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bc
	}
	eE = m.G11
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, cz, eF)
	a = m.M
	if eG == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cA = Fn4398(m, aE)
	a = m.M
	if cA == 0 {
		goto u
	}
	v = cA
	goto P
a6:
	eK = m.Env.PyObject_GetAttr(m, v, cB)
	a = m.M
	w = eK
	goto a7
a8:
	eO = m.Env.PyObject_GetAttr(m, w, cF)
	a = m.M
	G = eO
	goto a9
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto T
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	cW = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < cX {
		k = c
		l = cW
		goto c
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX + 1
	k = c
	l = cY
	goto c
al:
	eS = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	W = eS
	goto am
an:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cS <= 1073741823) {
		k = c
		l = W
		goto c
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		k = c
		l = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = c
	l = W
	goto c
}
func Fn7413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, b, aH, c2, ah, ai, aI, aj, aJ, c3, c4, aK, c5, T, aL, ak int32
	var c6, U, c7, c8, c9, V, aM, aN, W, aO, al, am, aP, da, X, aQ int32
	var s, aR, Y, db, aS, dc, aT, aU, B, dd, t, de, aV, aW, aX, df int32
	var dg, dh, Z, aY, aZ, a0, di, a1, a2, a3, a4, a5, c, a6, a7, dj int32
	var an, dk, C, a8, a9, dl, dm, dn, ba, g, do, bb, dp, bc, dq, dr int32
	var f, aa, bd, be, ds, ao, dt, D, bf, bg, du, dv, dw, bh, h, bi int32
	var dx, ap, dy, E, bj, bk, dz, dA, dB, bl, u, dC, dD, aq, ar, bm int32
	var bn, bo, bp, F, v, bq, br, dE, G, bs, bt, bu, bv, bw, bx, dF int32
	var dG, as, at, by, bz, bA, bB, bC, w, H, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, au, bL, bM, dH, dI, dJ, bN, bO, dK, dL, ab, dM, dN, I int32
	var av, bP, bQ, dO, J, bR, bS, dP, dQ, dR, dS, bT, aw, bU, ax, dT int32
	var ay, bV, dU, dV, bW, dW, az, dX, K, bX, bY, dY, dZ, d0, bZ, l int32
	var d1, d2, aA, aB, b0, b1, b2, b3, x, L, b4, b5, b6, b7, b8, b9 int32
	var ca, q, aC, cb, d3, cc, d4, o, cd, d5, d6, ce, aD, d7, cf, cg int32
	var d8, d9, ea, eb, ec, ed, ee, ef, d, e, ch, ci, cj, eg, i, ck int32
	var eh, j, cl, cm, cn, ac, co, ei, cp, cq, r, ej, ek, cr, cs, ct int32
	var cu, p, cv, cw, el, N, em, en, eo, ep, eq, y, cx, cy, cz, cA int32
	var er, O, ad, cB, cC, cD, cE, cF, cG, cH, cI, z, cJ, cK, ae, A int32
	var P, aE, cL, cM, cN, cO, cP, aF, Q, R, cQ, cR, n, k, cS, cT int32
	var af, cU, cV, ag, cW, cX, S int32
	var es, cY, et, eu, cZ, c0, aG int64
	var ev, ew float64
	_, _, _, _, _ = c9, dd, de, dh, ej
	c1 = m.G0
	b = c1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aH = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	es = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = es
	if l3 == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto h
	}
	if ah == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 83445
	de = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	aV = t + 6360
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto ad
	}
	aW = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto af
	}
	aX = t + 30796
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, t+124823, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	a0 = m.G1
	Fn7068(m, a0+83429, 561, a0+1506)
	a = m.M
	S = 0
f:
	m.G0 = b + 80
	return S
b:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto w
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		S = k
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		S = k
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		S = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	S = k
	goto f
k:
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		n = c
		k = R
		goto b
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		n = c
		k = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = c
	k = R
	goto b
l:
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cL {
		goto x
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cM
	if cM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	if A == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	cP = m.G1
	Fn7068(m, cP+83429, aE, cP+1506)
	a = m.M
	aF = 0
	if ae == aF {
		n = c
		k = aF
		goto b
	}
	Q = ae
	R = aF
	goto k
n:
	cK = 0
	ae = cK
	A = cK
	P = f
	aE = 564
	goto l
y:
	ae = 0
	A = h
	P = f
	aE = 564
	goto l
c:
	ck = 572
	if i == 0 {
		z = ck
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	eh = m.G53
	j = Fn7060(m, eh, b+68, -2147483647)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		z = ck
		goto d
	}
	cn = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[261])))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[262])))
	if co < 1 {
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if ei != 28 {
		goto A
	}
	cp = m.G1
	cq = co + -1
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[262]))) = cq
	r = *(*int32)(unsafe.Add(a, uint32(cp+966500+cq<<2)+2352))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 0
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(r))) = aG
	ej = m.Env.PyObject_Init(m, r, ac)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	p = r
ah:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cw + 1
aj:
	el = m.G2
	N = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[263])))
	en = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[264])))
	eo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[265])))
	ep = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[266])))
	eq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[267])))
	y = Fn7323(m, em, el+4495, en, p, eo, ep, eq)
	a = m.M
	if y == 0 {
		O = p
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	er = m.Env.PyList_Extend(m, q, y)
	a = m.M
	if er != -1 {
		goto ak
	}
	ae = q
	A = 0
	P = y
	aE = 572
	goto l
al:
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cf != 0 {
		goto am
	}
	cj = ci
an:
	eg = m.Env.PyLong_FromLong(m, cj+-1)
	a = m.M
	i = eg
	goto c
a:
	ch = m.G1
	Fn7068(m, ch+83429, e, ch+1506)
	a = m.M
	n = d
	k = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a6 + 1
ao:
	a7 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[256])))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[257])))
	dk = *(*int32)(unsafe.Add(a, uint32(an)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dj, an, dk)
	a = m.M
	if C == 0 {
		goto ap
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		g = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a8 + 1
	g = C
E:
	do = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[258])))
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bc == 0 {
		goto aq
	}
	dq = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, g, bb)
	a = m.M
	f = dq
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto as
	}
	if 1073741823 < aa {
		goto F
	}
	bd = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	be = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[256])))
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[259])))
	dt = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ao, dt)
	a = m.M
	if D == 0 {
		goto at
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		h = D
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
	h = D
G:
	bi = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[256])))
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[260])))
	dy = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dx, ap, dy)
	a = m.M
	if E == 0 {
		goto au
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		u = E
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
	u = E
H:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dD = m.G43
	if dC == dD {
		goto av
	}
	F = h
	v = 0
	bq = b + 68
	br = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dE
	G = Fn7060(m, F, bq, br)
	a = m.M
	if v == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	if G == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G43
	if dF == dG {
		goto ax
	}
	bC = b + 68
	w = 0
	H = f
	bD = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bE = Fn7060(m, H, bC, bD)
	a = m.M
	if w == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	if bE != 0 {
		goto az
	}
	d = c
	e = 564
	goto a
M:
	di = *(*int32)(unsafe.Add(a, uint32(Y)+152))
	a1 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, Y, 0)
	a = m.M
	if a1 != 0 {
		c = a1
		goto D
	}
	a2 = 561
	a3 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		d = a3
		e = a2
		goto a
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 + 1
	d = a5
	e = a2
	goto a
g:
	aR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[254])))
	db = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[255])))
	if aS < 1 {
		goto M
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if dc != 16 {
		goto M
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[255]))) = aU
	B = *(*int32)(unsafe.Add(a, uint32(aT+966500+aU<<2)+2316))
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(B))) = cY
	dd = m.Env.PyObject_Init(m, B, Y)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	c = B
	goto D
t:
	switch l2 + -1 {
	case 0:
		al = 0
		goto N
	case 1:
		goto aA
	default:
		goto aa
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
u:
	c3 = m.G1
	c4 = Fn7321(m, l3, l1+l2<<2, b+64, b+56, l2, ah, c3+83445)
	a = m.M
	if c4 < 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK != 0 {
		ak = aK
		goto aB
	}
	c5 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[253])))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	ak = T
aB:
	if l2 != 0 {
		s = ak
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c6 != 0 {
		s = ak
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 83445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 125401
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, U+124823, b+32)
	a = m.M
	goto h
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	goto u
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	goto v
N:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	if al != 0 {
		s = al
		goto g
	}
	da = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[253])))
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	s = X
	goto g
aA:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	al = W
	goto N
ab:
	aV = t + 7330
	goto ac
ad:
	aW = 1
	goto ae
af:
	aX = t + 125401
	goto ag
ap:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto O
	}
	dl = m.G11
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, a9, dm)
	a = m.M
	if dn != 0 {
		goto aI
	}
	d = c
	e = 564
	goto a
O:
	ba = Fn7071(m, an)
	a = m.M
	if ba != 0 {
		g = ba
		goto E
	}
	d = c
	e = 564
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aq:
	dr = m.Env.PyObject_GetAttr(m, g, bb)
	a = m.M
	f = dr
	goto ar
aJ:
	bW = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[256])))
	az = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[268])))
	dX = *(*int32)(unsafe.Add(a, uint32(az)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dW, az, dX)
	a = m.M
	if K == 0 {
		goto aK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bX {
		l = K
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bX + 1
	l = K
P:
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d2 = m.G43
	if d1 == d2 {
		goto aL
	}
	x = 0
	L = l
	b4 = b + 68
	b5 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	b6 = Fn7060(m, L, b4, b5)
	a = m.M
	if x == 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	if b6 != 0 {
		goto aN
	}
	d = c
	e = 570
	goto a
R:
	dT = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[269])))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bV {
		n = c
		k = ay
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bV + 1
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[269])))
	n = c
	k = dV
	goto b
s:
	if ax == 0 {
		goto aJ
	}
	goto R
as:
	aw = 564
	if 1073741823 < aa {
		d = c
		e = aw
		goto a
	}
	bU = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		d = c
		e = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = aw
	goto a
at:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aO
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bg, dv)
	a = m.M
	if dw == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bh = Fn7071(m, ao)
	a = m.M
	if bh == 0 {
		goto n
	}
	h = bh
	goto G
au:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aP
	}
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bk, dA)
	a = m.M
	if dB == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bl = Fn7071(m, ap)
	a = m.M
	if bl == 0 {
		goto y
	}
	u = bl
	goto H
av:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aQ:
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
aR:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto S
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	F = aq
	v = ar
	bq = b + 64
	br = 3
	goto aw
ax:
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < by {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = by + 1
aS:
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bz + 1
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto T
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	bC = b + 64
	w = at
	H = as
	bD = 2
	goto ay
az:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[270])))
	bN = Fn7354(m, dI, dJ)
	a = m.M
	if !(0 <= bN) {
		d = c
		e = 565
		goto a
	}
	if bN == 0 {
		goto aU
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	ab = 566
	dM = m.G25
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	I = Fn7060(m, dN, b+68, -2147483647)
	a = m.M
	if I == bO {
		d = c
		e = ab
		goto a
	}
	av = 0
	Fn7104(m, I, av, av, av)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		d = c
		e = ab
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		d = c
		e = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = c
	e = ab
	goto a
aU:
	dO = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[270])))
	if J == bR {
		goto R
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dP = m.G36
	if bS == dP {
		dQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
		ax = dQ & 1
		goto s
	}
	dR = m.G35
	if bS == dR {
		ev = *(*float64)(unsafe.Add(a, uint32(J)+8))
		ax = base.F64_eq(ev, float64(0))
		goto s
	}
	dS = m.Env.PyObject_RichCompare(m, J, bR, int32(2))
	a = m.M
	bT = Fn7059(m, dS)
	a = m.M
	if 0 <= bT {
		ax = bT
		goto s
	}
	d = c
	e = 567
	goto a
aK:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto V
	}
	dY = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bY, dZ)
	a = m.M
	if d0 != 0 {
		goto aV
	}
	d = c
	e = 570
	goto a
V:
	bZ = Fn7071(m, az)
	a = m.M
	if bZ != 0 {
		l = bZ
		goto P
	}
	d = c
	e = 570
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aL:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b0 + 1
aW:
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b1 + 1
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	x = aB
	L = aA
	b4 = b + 64
	b5 = 2
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b6
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		d = c
		e = 571
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cb {
		cc = aC
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cb + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = d3
aY:
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(d4))) = cc
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d5 = m.G36
	d6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[272])))
	if cd != d5 {
		goto aZ
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aD&1 == 0 {
		goto a0
	}
	d7 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	i = d7
	goto c
aZ:
	ed = m.G35
	if cd != ed {
		goto a1
	}
	ew = *(*float64)(unsafe.Add(a, uint32(o)+8))
	ee = m.Env.PyFloat_FromDouble(m, base.F64_add(ew, float64(-1)))
	a = m.M
	i = ee
	goto c
a0:
	cf = aD & 2
	cg = int32(uint32(aD) >> 3)
	if cg == 1 {
		goto al
	}
	if cg != 2 {
		goto a2
	}
	et = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	cZ = et<<30 | eu
	if cf != 0 {
		goto a3
	}
	c0 = cZ
a4:
	d8 = m.Env.PyLong_FromLongLong(m, c0+-1)
	a = m.M
	i = d8
	goto c
a2:
	d9 = m.G36
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	ec = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, o, ce)
	a = m.M
	i = ec
	goto c
a3:
	c0 = 0 - cZ
	goto a4
a1:
	ef = m.Env.PyNumber_Subtract(m, o, ce)
	a = m.M
	i = ef
	goto c
am:
	cj = 0 - ci
	goto an
d:
	cJ = m.G1
	Fn7068(m, cJ+83429, z, cJ+1506)
	a = m.M
	Q = q
	R = 0
	goto k
ak:
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	cI = m.Env.PyList_AsTuple(m, q)
	a = m.M
	if cI != 0 {
		Q = q
		R = cI
		goto k
	}
	z = 573
	goto d
o:
	ad = 572
	cB = m.G1
	Fn7068(m, cB+33576, ad, cB+1506)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		z = ad
		goto d
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		z = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = ad
	goto d
A:
	ek = *(*int32)(unsafe.Add(a, uint32(ac)+152))
	cr = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ac, 0)
	a = m.M
	if cr != 0 {
		p = cr
		goto ah
	}
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		O = cs
		goto o
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	O = cu
	goto o
}
func Fn9046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var da, c, aJ, db, ap, aq, aK, ar, aL, as, dc, dd, aM, de, aN, df int32
	var aO, at, dg, Z, dh, di, dj, aa, aP, aQ, ab, aR, au, av, aS, dk int32
	var aT, dl, aU, r, b, aV, aW, dm, aw, dn, Q, aX, J, do, aY, aZ int32
	var a0, dp, dq, dr, ac, a1, a2, a3, a4, ds, dt, du, a5, e, a6, dv int32
	var ax, dw, R, a7, a8, dx, dy, dz, a9, f, ba, dA, ay, dB, S, bb int32
	var bc, dC, dD, dE, bd, i, be, dF, az, dG, T, bf, bg, dH, dI, dJ int32
	var bh, l, dK, dL, dM, dN, bi, bj, bk, bl, bm, bn, bo, bp, dO, bq int32
	var dP, br, dQ, dR, n, dS, bs, dT, bt, dU, dV, k, bu, bv, dW, aA int32
	var dX, bw, dY, dZ, d0, d1, K, ad, bx, by, d2, d3, U, bz, bA, ae int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, d4, bM, d5, bN, d6 int32
	var d7, j, bO, d8, d9, ea, eb, bP, bQ, bR, bS, bT, bU, bV, ec, bW int32
	var ed, bX, ee, ef, w, af, bY, s, bZ, b0, b1, eg, aB, eh, V, b2 int32
	var b3, ei, ej, ek, b4, x, b5, b6, b7, b8, b9, el, ca, em, cb, en int32
	var eo, y, ag, t, cc, cd, ep, ce, eq, cf, er, es, d, cg, ch, ci int32
	var cj, ck, et, aC, eu, W, cl, cm, ev, ew, ex, cn, z, co, cp, cq int32
	var ey, cr, ez, cs, eA, eB, L, eC, eD, ct, cu, eE, cv, eF, cw, eG int32
	var eH, o, eI, eJ, eK, eL, cx, cy, cz, cA, cB, cC, aD, eM, eN, p int32
	var cD, eO, eP, cE, cF, cG, cH, cI, aE, N, cJ, cK, aF, aG, cL, eQ int32
	var ah, aH, ai, aI, cM, A, B, cN, cO, X, cP, cQ, cR, g, h, cS int32
	var aj, ak, al, am, C, u, D, q, E, cT, cU, cV, cW, F, G, H int32
	var cX, cY, cZ, c0, c1, O, P, c2, c3, v, I, c4, c5, an, c6, c7 int32
	var ao, c8, c9, Y int32
	var eR int64
	_, _, _ = dj, do, dr
	da = m.G0
	c = da - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aJ = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = db
	eR = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eR
	if l3 == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto m
	}
	if ap == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 63655
	do = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ar
	}
	aY = J + 6360
as:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	if l2 < 1 {
		goto at
	}
	aZ = 2
au:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	if l2 < 1 {
		goto av
	}
	a0 = J + 30796
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, J+124823, c)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ac == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	a3 = m.G1
	Fn8873(m, a3+63651, 330, a3+775)
	a = m.M
	Y = 0
h:
	m.G0 = c + 80
	return Y
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ao == 0 {
		Y = v
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		Y = v
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		Y = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = v
	goto h
y:
	v = 0
	I = c3
	goto d
b:
	c2 = m.G1
	Fn8873(m, c2+63651, P, c2+775)
	a = m.M
	c3 = O
	goto y
z:
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	O = c0
	P = c1
	goto b
e:
	cX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cX {
		O = G
		P = H
		goto b
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cY
	if cY != 0 {
		O = G
		P = H
		goto b
	}
	cZ = F
	c0 = G
	c1 = H
	goto z
c:
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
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
	if C == 0 {
		O = D
		P = E
		goto b
	}
	F = C
	G = D
	H = E
	goto e
i:
	C = aj
	u = ak
	D = al
	q = 0
	E = am
	goto c
B:
	aj = 0
	ak = e
	al = b
	am = 339
	goto i
C:
	C = 0
	u = e
	D = b
	q = f
	E = 339
	goto c
a:
	cS = m.G1
	Fn8873(m, cS+63651, h, cS+775)
	a = m.M
	c3 = g
	goto y
q:
	a6 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[275])))
	ax = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[277])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ax, dw)
	a = m.M
	if R == 0 {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		f = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a7 + 1
	f = R
D:
	ba = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[275])))
	ay = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[278])))
	dB = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dA, ay, dB)
	a = m.M
	if S == 0 {
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		i = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb + 1
	i = S
E:
	be = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[275])))
	az = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[279])))
	dG = *(*int32)(unsafe.Add(a, uint32(az)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dF, az, dG)
	a = m.M
	if T == 0 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		l = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bf + 1
	l = T
F:
	dK = m.Env.PyObject_IsInstance(m, b, e)
	a = m.M
	if dK != 0 {
		goto r
	}
	dL = m.Env.PyObject_IsInstance(m, b, f)
	a = m.M
	if dL != 0 {
		goto r
	}
	dM = m.Env.PyObject_IsInstance(m, b, i)
	a = m.M
	if dM != 0 {
		goto r
	}
	dN = m.Env.PyObject_IsInstance(m, b, l)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if dN != 0 {
		goto j
	}
	dO = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[280])))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if br == 0 {
		goto aA
	}
	dQ = m.T0[br].(func(*base.Module, int32, int32) int32)(m, b, bq)
	a = m.M
	n = dQ
aB:
	if n != 0 {
		goto aC
	}
	g = b
	h = 340
	goto a
aD:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto K
	}
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a4, dt)
	a = m.M
	if du != 0 {
		goto aE
	}
	g = b
	h = 339
	goto a
k:
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 1
aF:
	aW = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[275])))
	aw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[276])))
	dn = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aw, dn)
	a = m.M
	if Q == 0 {
		goto aD
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		e = Q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
	e = Q
	goto q
u:
	switch l2 + -1 {
	case 0:
		au = 0
		goto L
	case 1:
		goto aG
	default:
		goto aq
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aa == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
v:
	as = 0
	dc = m.G1
	dd = Fn8992(m, l3, l1+l2<<2, c+56, as, c+72, l2, ap, dc+63655, as)
	a = m.M
	if dd < as {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aM != 0 {
		at = aM
		goto aH
	}
	de = m.G31
	aN = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aN {
		goto aI
	}
	df = m.G31
	*(*int32)(unsafe.Add(a, uint32(df))) = aN + 1
aI:
	aO = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aO
	at = aO
aH:
	if l2 != 0 {
		r = at
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dg != 0 {
		r = at
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z + 63655
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Z + 7330
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z + 125401
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, Z+124823, c+32)
	a = m.M
	goto m
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ar
	goto v
ap:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aK {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	goto w
L:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = av
	if au != 0 {
		r = au
		goto k
	}
	dk = m.G31
	aT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aT {
		goto aM
	}
	dl = m.G31
	*(*int32)(unsafe.Add(a, uint32(dl))) = aT + 1
aM:
	aU = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aU
	r = aU
	goto k
aG:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ab
	au = ab
	goto L
ar:
	aY = J + 7330
	goto as
at:
	aZ = 1
	goto au
av:
	a0 = J + 125401
	goto aw
K:
	a5 = Fn8880(m, aw)
	a = m.M
	if a5 != 0 {
		e = a5
		goto q
	}
	g = b
	h = 339
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ax:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aO
	}
	dx = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a8, dy)
	a = m.M
	if dz == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	a9 = Fn8880(m, ax)
	a = m.M
	if a9 == 0 {
		goto B
	}
	f = a9
	goto D
ay:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aP
	}
	dC = m.G11
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bc, dD)
	a = m.M
	if dE == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bd = Fn8880(m, ay)
	a = m.M
	if bd == 0 {
		goto C
	}
	i = bd
	goto E
az:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto M
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bg, dI)
	a = m.M
	if dJ != 0 {
		goto aQ
	}
	C = i
	u = e
	D = b
	q = f
	E = 339
	goto c
M:
	bh = Fn8880(m, az)
	a = m.M
	if bh != 0 {
		l = bh
		goto F
	}
	C = i
	u = e
	D = b
	q = f
	E = 339
	goto c
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if bT == 0 {
		goto P
	}
	ec = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[281])))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bX == 0 {
		goto aR
	}
	ee = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, b, bW)
	a = m.M
	w = ee
aS:
	if w == 0 {
		g = b
		h = bO
		goto a
	}
	af = 0
	bY = 341
	s = Fn9019(m, w, af, af)
	a = m.M
	if s != 0 {
		goto aT
	}
	C = 0
	u = w
	D = b
	q = af
	E = bY
	goto c
aU:
	if 1073741823 < ad {
		O = b
		P = 340
		goto b
	}
	bR = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	bS = 340
	if bR != 0 {
		O = b
		P = bS
		goto b
	}
	cZ = k
	c0 = b
	c1 = bS
	goto z
j:
	d4 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[281])))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bN == 0 {
		goto aV
	}
	d6 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, b, bM)
	a = m.M
	j = d6
aW:
	bO = 341
	if j == 0 {
		g = b
		h = bO
		goto a
	}
	d8 = m.G31
	if j == d8 {
		goto Q
	}
	d9 = m.G30
	if j == d9 {
		goto Q
	}
	ea = m.G5
	if j != ea {
		goto aX
	}
Q:
	eb = m.G31
	bT = base.B2i32(j == eb)
	goto N
r:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto T
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto j
aA:
	dR = m.Env.PyObject_GetAttr(m, b, bq)
	a = m.M
	n = dR
	goto aB
aC:
	dS = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[282])))
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bt == 0 {
		goto aY
	}
	dU = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, n, bs)
	a = m.M
	k = dU
aZ:
	if k != 0 {
		goto a0
	}
	F = n
	G = b
	H = 340
	goto e
aY:
	dV = m.Env.PyObject_GetAttr(m, n, bs)
	a = m.M
	k = dV
	goto aZ
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	dW = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[283])))
	dX = m.G5
	if aA == dX {
		goto a1
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	dZ = m.G17
	if bw == dZ {
		goto V
	}
	if dY&268435456 == 0 {
		goto V
	}
a1:
	d0 = m.Env.PyNumber_Remainder(m, aA, k)
	a = m.M
	K = d0
a2:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == 0 {
		goto aU
	}
	if 1073741823 < ad {
		goto W
	}
	bx = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	U = Fn8871(m, d3, c+60, -2147483647, by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto X
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	ae = 340
	if U == 0 {
		g = b
		h = ae
		goto a
	}
	bB = 0
	Fn8906(m, U, bB, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		g = b
		h = ae
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		g = b
		h = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	g = b
	h = ae
	goto a
V:
	d1 = m.Env.PyUnicode_Format(m, aA, k)
	a = m.M
	K = d1
	goto a2
aV:
	d7 = m.Env.PyObject_GetAttr(m, b, bM)
	a = m.M
	j = d7
	goto aW
aX:
	bP = 0
	bQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bP <= bQ {
		bT = bQ
		goto N
	}
	aj = bP
	ak = j
	al = b
	am = 341
	goto i
P:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		v = cP
		I = b
		goto d
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	v = cR
	I = b
	goto d
aR:
	ef = m.Env.PyObject_GetAttr(m, b, bW)
	a = m.M
	w = ef
	goto aS
aT:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	b1 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[275])))
	aB = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[284])))
	eh = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aB, eh)
	a = m.M
	if V == 0 {
		goto a3
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		x = V
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b2 + 1
	x = V
Z:
	b5 = m.Env.PyObject_IsInstance(m, s, x)
	a = m.M
	if b5 == -1 {
		C = s
		u = x
		D = b
		q = af
		E = bY
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto aa
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto ab
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	if b5 == 0 {
		goto P
	}
	el = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[281])))
	em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cb == 0 {
		goto a4
	}
	en = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b, ca)
	a = m.M
	y = en
a5:
	if y != 0 {
		goto a6
	}
	g = b
	h = 343
	goto a
a3:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto ac
	}
	ei = m.G11
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, b3, ej)
	a = m.M
	if ek != 0 {
		goto a7
	}
	F = s
	G = b
	H = 341
	goto e
ac:
	b4 = Fn8880(m, aB)
	a = m.M
	if b4 != 0 {
		x = b4
		goto Z
	}
	F = s
	G = b
	H = 341
	goto e
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
a4:
	eo = m.Env.PyObject_GetAttr(m, b, ca)
	a = m.M
	y = eo
	goto a5
a6:
	ag = 0
	t = Fn9019(m, y, ag, ag)
	a = m.M
	if t == 0 {
		aj = ag
		ak = y
		al = b
		am = 343
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto ad
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	ep = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[285])))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if cf == 0 {
		goto a8
	}
	er = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, t, ce)
	a = m.M
	d = er
a9:
	if d != 0 {
		goto ba
	}
	F = t
	G = b
	H = 343
	goto e
a8:
	es = m.Env.PyObject_GetAttr(m, t, ce)
	a = m.M
	d = es
	goto a9
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ci {
		goto af
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	if cj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
af:
	ck = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[275])))
	aC = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[286])))
	eu = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, et, aC, eu)
	a = m.M
	if W == 0 {
		goto bb
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		z = W
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cl + 1
	z = W
ag:
	co = m.Env.PyObject_IsInstance(m, d, z)
	a = m.M
	if co != -1 {
		goto bc
	}
	aj = ag
	ak = z
	al = d
	am = 344
	goto i
s:
	g = d
	h = 344
	goto a
bb:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bd
	}
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, cm, ew)
	a = m.M
	if ex == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cn = Fn8880(m, aC)
	a = m.M
	if cn == 0 {
		goto s
	}
	z = cn
	goto ag
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto ah
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	if co == 0 {
		goto ai
	}
	ey = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[285])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cs == 0 {
		goto be
	}
	eA = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, d, cr)
	a = m.M
	L = eA
bf:
	if L == 0 {
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+84))
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto aj
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	if eD&268435456 == 0 {
		goto ai
	}
	eE = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[285])))
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cw == 0 {
		goto bg
	}
	eG = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, d, cv)
	a = m.M
	o = eG
bh:
	if o != 0 {
		goto bi
	}
	g = d
	h = 345
	goto a
f:
	v = X
	I = d
	goto d
l:
	if B == 0 {
		X = A
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cN {
		X = A
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cO
	if cO != 0 {
		X = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	X = A
	goto f
ak:
	if 1073741823 < aI {
		A = ah
		B = ai
		goto l
	}
	cM = aI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cM
	if cM != 0 {
		A = ah
		B = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	A = ah
	B = ai
	goto l
t:
	cL = m.G1
	Fn8873(m, cL+63651, aF, cL+775)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = 0
	aH = o
	ai = aG
	aI = eQ
	goto ak
al:
	if cC != 0 {
		goto bj
	}
	aE = 0
	N = o
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if cJ <= 1073741823 {
		goto bl
	}
	A = N
	B = aE
	goto l
ai:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		X = cz
		goto f
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	v = cB
	I = d
	goto d
be:
	eB = m.Env.PyObject_GetAttr(m, d, cr)
	a = m.M
	L = eB
	goto bf
bg:
	eH = m.Env.PyObject_GetAttr(m, d, cv)
	a = m.M
	o = eH
	goto bh
bi:
	eI = m.G31
	if r == eI {
		goto am
	}
	eJ = m.G30
	if r == eJ {
		goto am
	}
	eK = m.G5
	if r != eK {
		goto bm
	}
am:
	eL = m.G31
	cC = base.B2i32(r == eL)
	goto al
bm:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cx <= cy {
		cC = cy
		goto al
	}
	aF = 348
	aG = cx
	goto t
bj:
	aD = 0
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[287])))
	p = Fn8862(m, eN, aD, aD)
	a = m.M
	if p == 0 {
		aF = 349
		aG = aD
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cD + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	cE = m.Env.PyObject_VectorcallMethod(m, eP, c+56, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto an
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	if cE == 0 {
		aF = 350
		aG = p
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto ao
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	aE = p
	N = cE
	goto bk
bl:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = cK
	ah = N
	aH = N
	ai = aE
	aI = cK
	goto ak
}
func Fn11259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, df, b, d, dg, dh, aM, di, dj, dk, aN, dl, am, dm, G, aO int32
	var aP, dn, do, dp, aQ, aR, n, dq, aS, dr, aT, ds, dt, o, aU, aV int32
	var aW, du, dv, an, ao, aX, aY, aZ, a0, H, z, a1, a2, dw, R, a3 int32
	var a4, a5, a6, a7, a8, dx, a9, ap, dy, ba, dz, dA, i, I, dB, dC int32
	var dD, dE, bb, bc, bd, be, A, bf, bg, dF, dG, k, bh, bi, dH, bj int32
	var bk, dI, dJ, dK, dL, bl, S, bm, bn, bo, dM, dN, T, dO, dP, J int32
	var aq, bp, bq, K, dQ, dR, dS, dT, br, U, bs, bt, bu, bv, dU, bw int32
	var bx, ar, by, bz, dV, as, r, dW, bA, at, bB, au, bC, dX, V, f int32
	var g, B, bD, dY, dZ, d0, d1, bE, bF, bG, W, bH, bI, bJ, X, bK int32
	var bL, bM, bN, bO, bP, bQ, d2, e, d3, s, d4, j, d5, d6, d7, L int32
	var av, aw, bR, bS, ax, ay, bT, az, d8, aA, bU, d9, bV, aB, bW, aC int32
	var aD, bX, bY, aE, bZ, ea, h, Y, eb, ec, b0, Z, b1, b2, b3, b4 int32
	var aa, b5, b6, b7, b8, b9, ca, C, cb, cc, ed, ee, cd, ce, cf, cg int32
	var ab, ch, ci, cj, ck, ac, cl, cm, D, cn, co, ef, eg, aF, cp, cq int32
	var ad, cr, eh, cs, ei, ej, ae, ct, cu, p, cv, ek, af, el, cw, em int32
	var cx, en, eo, E, ep, eq, er, es, et, eu, ev, cy, cz, cA, t, cB int32
	var cC, ew, ex, q, ey, cD, ez, cE, eA, eB, l, cF, cG, eC, cH, aG int32
	var eD, cI, eE, eF, u, eG, eH, aH, aI, cJ, cK, cL, cM, ag, F, cN int32
	var cO, eI, eJ, eK, v, cP, N, cQ, cR, cS, cT, cU, cV, aJ, eL, eM int32
	var ah, cW, cX, cY, cZ, eN, c0, aK, c1, c2, c3, O, P, Q, c4, c5 int32
	var c6, ai, aj, ak, al, c7, c8, w, x, y, c9, da, db, dc, c, eO int32
	var dd, eP, de int32
	var eQ float64
	aL = 0
	df = m.G0
	b = df - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dg {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		de = aL
	}
aa:
	m.G0 = b + 32
	return de
v:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	de = eP
	goto aa
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11061(m, l0)
	a = m.M
	goto v
a:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eO == 0 {
		goto c
	}
	dd = m.G1
	Fn11234(m)
	a = m.M
	Fn11032(m, dd+46640, c, dd+933)
	a = m.M
	goto c
e:
	dq = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[289])))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if aT == 0 {
		goto ab
	}
	ds = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, n, aS)
	a = m.M
	o = ds
ac:
	if o != 0 {
		goto ad
	}
	aU = 0
	ai = aU
	aj = n
	ak = 497
	al = aU
ae:
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c7 {
		w = ai
		x = ak
		y = al
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8
	if c8 != 0 {
		w = ai
		x = ak
		y = al
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	w = ai
	x = ak
	y = al
f:
	if w == 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c9 {
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	if da != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		c = x
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		c = x
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = x
	goto a
Z:
	if l2 != 0 {
		goto af
	}
	c = 514
	goto a
Y:
	dh = m.G5
	if l2 == dh {
		goto ag
	}
	aM = 491
	if l2 == 0 {
		c = aM
		goto a
	}
	di = m.G1
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetString(m, dk, di+79133)
	a = m.M
	c = aM
	goto a
ag:
	aN = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[290])))
	am = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[291])))
	dm = *(*int32)(unsafe.Add(a, uint32(am)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dl, am, dm)
	a = m.M
	if G == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		n = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
	n = G
	goto e
ah:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto w
	}
	dn = m.G11
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, aP, do)
	a = m.M
	if dp != 0 {
		goto ai
	}
	c = 497
	goto a
w:
	aQ = Fn11053(m, am)
	a = m.M
	if aQ != 0 {
		n = aQ
		goto e
	}
	c = 497
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aR + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
ab:
	dt = m.Env.PyObject_GetAttr(m, n, aS)
	a = m.M
	o = dt
	goto ac
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	du = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dv = m.G43
	if du == dv {
		goto ak
	}
	H = o
	z = 0
	a1 = b + 4
	a2 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	R = Fn11037(m, H, a1, a2)
	a = m.M
	if z == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if R != 0 {
		goto am
	}
	c = 497
	goto a
ak:
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aX {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
an:
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aY + 1
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	H = an
	z = ao
	a1 = b
	a2 = 2
	goto al
am:
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	dx = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[292])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if ba == 0 {
		goto ap
	}
	dz = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ap, a9)
	a = m.M
	i = dz
aq:
	I = 498
	if i == 0 {
		c = I
		goto a
	}
	dB = m.G31
	if i == dB {
		goto B
	}
	dC = m.G30
	if i == dC {
		goto B
	}
	dD = m.G5
	if i != dD {
		goto ar
	}
B:
	dE = m.G31
	bc = base.B2i32(i == dE)
as:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if bc == 0 {
		goto D
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bf + 1
at:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = m.Env.PyObject_VectorcallMethod(m, dG, b, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if k == 0 {
		c = I
		goto a
	}
	dH = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[294])))
	if k != bj {
		goto au
	}
	S = 0
i:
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
	if S == 0 {
		goto D
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	T = 499
	dO = m.G25
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	J = Fn11037(m, dP, b+4, -2147483647)
	a = m.M
	if J == bo {
		c = T
		goto a
	}
	aq = 0
	Fn11082(m, J, aq, aq, aq)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		c = T
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		c = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = T
	goto a
ap:
	dA = m.Env.PyObject_GetAttr(m, ap, a9)
	a = m.M
	i = dA
	goto aq
G:
	if bu != 0 {
		goto j
	}
	bv = 501
	dU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = m.Env.PyObject_Size(m, dU)
	a = m.M
	if bw == -1 {
		c = bv
		goto a
	}
	bx = m.Env.PyLong_FromSsize_t(m, bw)
	a = m.M
	if bx == 0 {
		c = bv
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = dV
av:
	r = *(*int32)(unsafe.Add(a, uint32(as)))
	if r == 0 {
		goto aw
	}
	dW = m.G5
	if r != dW {
		goto ax
	}
aw:
	bA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bA != 0 {
		as = bA
		goto av
	}
	at = 0
	V = at
	f = at
	g = at
ay:
	B = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bD {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bD + 1
az:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bE = m.Env.PyObject_VectorcallMethod(m, d1, b, int32(-2147483645), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if bE == 0 {
		goto aA
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	if W == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = V
	if X == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
I:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		c = I
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	c = I
	goto a
ar:
	bb = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bb < 0 {
		U = i
		goto I
	}
	bc = bb
	goto as
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dQ = m.G31
	if K == dQ {
		goto J
	}
	dR = m.G30
	if K == dR {
		goto J
	}
	dS = m.G5
	if K != dS {
		goto aB
	}
J:
	dT = m.G31
	bu = base.B2i32(K == dT)
	goto G
au:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G36
	if bk == dI {
		dJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
		S = (dJ ^ -1) & 1
		goto i
	}
	dK = m.G35
	if bk == dK {
		eQ = *(*float64)(unsafe.Add(a, uint32(k)+8))
		S = base.F64_ne(eQ, float64(0))
		goto i
	}
	dL = m.Env.PyObject_RichCompare(m, k, bj, int32(3))
	a = m.M
	bl = Fn11229(m, dL)
	a = m.M
	if bl < 0 {
		U = k
		goto I
	}
	S = bl
	goto i
aB:
	br = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= br {
		bu = br
		goto G
	}
	c = 500
	goto a
ax:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bB + 1
aC:
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC + 1
aD:
	dX = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	V = r
	f = au
	g = dX
	goto ay
aA:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bQ != 0 {
		goto aE
	}
	e = 0
aF:
	d3 = m.G80
	s = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = m.G79
	if e == s {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(d4)))
	if e == j {
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+84))
	if -1 < d6 {
		goto K
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if d7&64 == 0 {
		goto K
	}
	if s == 0 {
		goto aG
	}
	L = 1
	if e == s {
		h = L
		goto b
	}
	if e == j {
		h = L
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if av != 0 {
		goto aH
	}
	aw = e
aI:
	if aw == 0 {
		goto aJ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if bR != s {
		aw = bR
		goto aI
	}
	h = L
b:
	Y = h
o:
	b0 = Y
aK:
	if b0 == 0 {
		goto aL
	}
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = b1
	if Z == b1 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = V
	if aa == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cb + 1
aM:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	cd = m.Env.PyObject_VectorcallMethod(m, ee, b, int32(-2147483647), cc)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	if cd != 0 {
		goto aN
	}
	c = 507
	goto a
aE:
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	e = d2
	goto aF
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cd
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cn {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cn + 1
aO:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	aF = m.Env.PyObject_VectorcallMethod(m, eg, b, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto M
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if aF != 0 {
		goto aP
	}
	c = 508
	goto a
aL:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = V
	if ab == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto u
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ac = 504
	if g == 0 {
		c = ac
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cl {
		c = ac
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cm
	if cm != 0 {
		c = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = ac
	goto a
K:
	eb = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if eb != 0 {
		goto n
	}
	ec = m.Env.PyErr_GivenExceptionMatches(m, e, j)
	a = m.M
	b0 = ec
	goto aK
aG:
	bV = 1
	if e == j {
		h = bV
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aB == 0 {
		goto aQ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if 1 <= bW {
		goto aR
	}
	Y = 0
	goto o
aJ:
	d8 = m.G14
	if s == d8 {
		h = L
		goto b
	}
	aA = e
aS:
	if aA == 0 {
		goto aT
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	if bU != j {
		aA = bU
		goto aS
	}
	h = L
	goto b
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if !(1 <= bS) {
		Y = 0
		goto o
	}
	ax = av + 16
	ay = bS + -1
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = base.B2i32(bT == s) | base.B2i32(bT == j)
	if az != 0 {
		h = az
		goto b
	}
	if ay != 0 {
		ax = ax + 4
		ay = ay + -1
		goto aU
	}
	h = az
	goto b
aT:
	d9 = m.G14
	Y = base.B2i32(j == d9)
	goto o
aQ:
	aE = e
aV:
	if aE == 0 {
		goto aW
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if bZ != j {
		aE = bZ
		goto aV
	}
	h = bV
	goto b
aR:
	aC = aB + 16
	aD = bW + -1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(aC)))
	bY = base.B2i32(bX == j)
	if bX == j {
		h = bY
		goto b
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD + -1
		goto aX
	}
	h = bY
	goto b
aW:
	ea = m.G14
	h = base.B2i32(j == ea)
	goto b
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	ad = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		cs = aF
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr + 1
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = eh
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[299])))
	ae = m.Env.PyObject_VectorcallMethod(m, ej, b, int32(-2147483646), int32(0))
	a = m.M
	Fn11010(m, ad)
	a = m.M
	if ae == 0 {
		c = 509
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto N
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
N:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		af = p
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cv + 1
	ek = *(*int32)(unsafe.Add(a, uint32(d)+28))
	af = ek
aZ:
	el = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[300])))
	em = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cx == 0 {
		goto a0
	}
	en = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, af, cw)
	a = m.M
	E = en
a1:
	if E == 0 {
		goto a2
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	er = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	et = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = es
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[301])))
	cy = m.Env.PyObject_VectorcallMethod(m, ev, b, int32(-2147483641), int32(0))
	a = m.M
	Fn11010(m, p)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cz {
		goto O
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cA
	if cA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if cy != 0 {
		goto a3
	}
	c = 510
	goto a
a0:
	eo = m.Env.PyObject_GetAttr(m, af, cw)
	a = m.M
	E = eo
	goto a1
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto P
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	c6 = 513
	if P == 0 {
		w = O
		x = c6
		y = Q
		goto f
	}
	ai = O
	aj = P
	ak = c6
	al = Q
	goto ae
Q:
	O = 0
	P = cC
	Q = c3
	goto d
a2:
	aK = 510
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		c = aK
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		c = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = aK
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cy
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cB + 1
a4:
	cC = 0
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[302])))
	q = Fn11036(m, ex)
	a = m.M
	if q == 0 {
		c3 = 0
		goto Q
	}
	ey = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[303])))
	ez = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cE == 0 {
		goto a5
	}
	eA = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, q, cD)
	a = m.M
	l = eA
a6:
	if l != 0 {
		goto a7
	}
	O = q
	P = cC
	Q = 0
	goto d
a5:
	eB = m.Env.PyObject_GetAttr(m, q, cD)
	a = m.M
	l = eB
	goto a6
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto R
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	eC = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[304])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cI == 0 {
		goto a8
	}
	eE = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, aG, cH)
	a = m.M
	u = eE
a9:
	if u == 0 {
		c3 = l
		goto Q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = m.G43
	if eG == eH {
		goto ba
	}
	ag = 0
	F = l
	cN = -2147483646
	cO = b | 4
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	eI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eI
	eK = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[305])))
	if v == 0 {
		O = u
		P = ag
		Q = F
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cP + 1
bc:
	N = m.Env.PyObject_Vectorcall(m, F, cO, cN, v)
	a = m.M
	Fn11010(m, ag)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cQ {
		goto S
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cR
	if cR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto T
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto U
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if N != 0 {
		goto bd
	}
	aJ = 0
	O = aJ
	P = aJ
	Q = aJ
	goto d
a8:
	eF = m.Env.PyObject_GetAttr(m, aG, cH)
	a = m.M
	u = eF
	goto a9
ba:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cJ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ + 1
be:
	cK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cK + 1
bf:
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto V
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	ag = aI
	F = aH
	cN = 3
	cO = b
	goto bb
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	ah = m.Env.PyObject_VectorcallMethod(m, eM, b, int32(-2147483646), int32(0))
	a = m.M
	Fn11010(m, t)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cW {
		goto W
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cX
	if cX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	if ah == 0 {
		c = 512
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cY {
		goto X
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cZ
	if cZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	eN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c0 = Fn11233(m, l0, eN, b+28)
	a = m.M
	if c0 == 1 {
		goto bg
	}
	if c0 == 0 {
		goto c
	}
	c = 514
	goto a
bg:
	Fn11071(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
}
func Fn11260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dw, b, az, V, be, aA, bf, aB, bg, aC, bh, aD, bi, aE, bj int32
	var dx, dy, aF, bk, aG, bl, aH, bm, aI, bn, aJ, bo, W, dz, dA, dB int32
	var dC, dD, bp, aK, bq, aL, dE, br, bs, aM, z, A, dF, dG, dH, dI int32
	var bt, dJ, dK, u, c, r, bu, bv, dL, dM, p, bw, bx, by, bz, dN int32
	var dO, dP, dQ, aN, bA, bB, bC, bD, bE, bF, bG, l, dR, aO, v, dS int32
	var bH, aP, bI, aQ, bJ, dT, f, s, g, bK, dU, dV, t, bL, bM, bN int32
	var dW, dX, bO, I, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, X int32
	var J, dY, d, dZ, w, d0, n, d1, d2, d3, K, aR, aS, b0, b1, aT int32
	var aU, b2, aV, d4, aW, b3, d5, b4, aX, b5, aY, aZ, b6, b7, a0, b8 int32
	var d6, j, Y, d7, d8, d9, ea, Z, b9, x, ca, cb, cc, eb, cd, ec int32
	var ce, aa, cf, cg, ch, ci, ed, cj, ee, ck, ef, eg, eh, e, ei, y int32
	var ej, o, ek, el, em, L, a1, a2, cl, cm, a3, a4, cn, a5, en, a6 int32
	var co, eo, cp, a7, cq, a8, a9, cr, cs, ba, ct, ep, k, ab, eq, er int32
	var cu, cv, cw, B, ac, ad, es, et, ae, cx, cy, cz, cA, af, N, ag int32
	var ah, ai, cB, cC, eu, ev, ew, cD, h, cE, cF, ex, ey, aj, cG, cH int32
	var cI, cJ, cK, cL, ez, cM, cN, cO, eA, ak, cP, cQ, eB, eC, eD, eE int32
	var eF, eG, bb, O, P, Q, R, S, bc, C, D, cR, al, cS, cT, cU int32
	var cV, cW, cX, E, q, F, am, cY, cZ, c0, c1, an, c2, c3, c4, c5 int32
	var c6, c7, G, H, c8, c9, i, ao, da, db, ap, dc, dd, aq, de, df int32
	var ar, dg, dh, as, di, dj, T, at, eH, eI, eJ, au, dk, dl, av, dm int32
	var dn, aw, do, dp, ax, dq, dr, ay, ds, dt, du, U int32
	var dv, eK, eL, eM int64
	_, _, _ = dB, et, eJ
	bd = 0
	dw = m.G0
	b = dw - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	az = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eM
	if l3 == bd {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto g
	}
	if V == 0 {
		goto J
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 46574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 30796
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, W+124823, b)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == 0 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dq {
		goto n
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dr
	if dr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay == 0 {
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto o
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	du = m.G1
	Fn11032(m, du+46528, 516, du+933)
	a = m.M
	U = 0
i:
	m.G0 = b + 160
	return U
g:
	au = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if au == 0 {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dk {
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dl
	if dl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 46574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 30796
	eH = m.G10
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, at+124823, b+32)
	a = m.M
	goto g
ai:
	T = A + 2
	goto d
aj:
	T = A + 3
	goto d
j:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ak:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	bz = 520
	if p != 0 {
		goto al
	}
	E = 0
	q = by
	F = bz
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if an == 0 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c2 {
		goto r
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	c4 = m.G1
	Fn11032(m, c4+46528, F, c4+933)
	a = m.M
	G = 0
	H = E
P:
	if H == 0 {
		i = G
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c8 {
		i = G
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c9
	if c9 != 0 {
		i = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = G
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		goto t
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		U = i
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < di {
		U = i
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		U = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	U = i
	goto i
Q:
	bp = (1 - l2) & 3
	if bp == 0 {
		aM = l2
		goto am
	}
	aK = b + 96 + l2<<2
	bq = bp
	aL = l2
an:
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dE == 0 {
		T = aL
		goto d
	}
	br = aL + 1
	bs = bq + -1
	if bs != 0 {
		aK = aK + 4
		bq = bs
		aL = br
		goto an
	}
	aM = br
am:
	if uint32(l2+-2) < 3 {
		goto j
	}
	z = b + 96 + aM<<2
	A = aM
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(z)))
	if dF == 0 {
		T = A
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dG != 0 {
		goto ap
	}
	T = A + 1
	goto d
af:
	dC = m.G1
	dD = Fn11199(m, l3, be, b+64, b+96, l2, V, dC+46574)
	a = m.M
	if dD < 0 {
		goto g
	}
	goto Q
J:
	if l2 != 5 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bk {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bl {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bl + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bm {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bn + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	goto j
K:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	dx = m.G1
	dy = Fn11199(m, l3, be, b+64, b+96, l2, V, dx+46574)
	a = m.M
	if dy < 0 {
		goto g
	}
	if 4 < uint32(l2) {
		goto j
	}
	goto Q
L:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	goto K
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bh + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto L
N:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bg + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	goto M
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	goto N
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dH == 0 {
		goto ai
	}
	dI = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dI == 0 {
		goto aj
	}
	bt = A + 4
	if bt != 5 {
		z = z + 16
		A = bt
		goto ao
	}
	goto j
f:
	c5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < c6 {
		G = c5
		H = t
		goto P
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6 + 1
	G = c7
	H = t
	goto P
al:
	dN = m.G31
	if p == dN {
		goto R
	}
	dO = m.G30
	if p == dO {
		goto R
	}
	dP = m.G5
	if p != dP {
		goto aA
	}
R:
	dQ = m.G31
	bB = base.B2i32(p == dQ)
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bB == 0 {
		goto aC
	}
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		i = bE
		goto c
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	i = bG
	goto c
aA:
	aN = 0
	bA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bA < aN {
		E = aN
		q = aN
		F = bz
		goto e
	}
	bB = bA
	goto aB
aC:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aO = dR
aD:
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	if v == 0 {
		goto aE
	}
	dS = m.G5
	if v != dS {
		goto aF
	}
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bH != 0 {
		aO = bH
		goto aD
	}
	aP = 0
	f = aP
	s = aP
	g = aP
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bK + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	t = m.Env.PyObject_VectorcallMethod(m, dV, b+64, int32(-2147483645), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if t == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = 0
	I = m.Env.PyObject_VectorcallMethod(m, dX, b+64, int32(-2147483646), bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if I != 0 {
		goto aK
	}
	C = bO
	D = 531
V:
	cR = *(*int32)(unsafe.Add(a, uint32(l)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = s
	if al == 0 {
		goto w
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto w
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		goto x
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if g == 0 {
		E = t
		q = C
		F = D
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		E = t
		q = C
		F = D
		goto e
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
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
aF:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
aL:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bJ + 1
aM:
	dT = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	f = aQ
	s = v
	g = dT
	goto aG
aI:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	J = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if J == X {
		d = X
		goto aN
	}
	dY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = dY
aN:
	dZ = m.G80
	w = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = m.G79
	if d == w {
		x = J
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(d0)))
	if d == n {
		x = J
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if -1 < d2 {
		goto W
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if d3&64 == 0 {
		goto W
	}
	if w == 0 {
		goto aO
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
	aR = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aR != 0 {
		goto aP
	}
	aS = d
aQ:
	if aS == 0 {
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if b0 != w {
		aS = b0
		goto aQ
	}
	j = K
a:
	Y = j
z:
	Z = J
	b9 = Y
aS:
	if b9 == 0 {
		goto aT
	}
	x = Z
y:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = ca
	if x == ca {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto A
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	eb = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < cd {
		goto aU
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = cd + 1
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = s
	if aa == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto C
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ed = m.G5
	if g == 0 {
		i = ed
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	ee = m.G5
	if 1073741823 < cj {
		i = ee
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	ef = m.G5
	if ck != 0 {
		i = ef
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	eg = m.G5
	i = eg
	goto c
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		goto X
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bS
	if bS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	if f == bT {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if g == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
aT:
	if Z != 0 {
		goto aV
	}
	e = 0
aW:
	ei = m.G75
	y = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = m.G76
	if e == y {
		goto F
	}
	o = *(*int32)(unsafe.Add(a, uint32(ej)))
	if e == o {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if -1 < el {
		goto Y
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if em&64 == 0 {
		goto Y
	}
	if y == 0 {
		goto aX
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
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a1 != 0 {
		goto aY
	}
	a2 = e
aZ:
	if a2 == 0 {
		goto a0
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cl != y {
		a2 = cl
		goto aZ
	}
	k = L
b:
	ab = k
G:
	cu = ab
a1:
	if cu == 0 {
		goto a2
	}
F:
	cv = m.G1
	Fn11032(m, cv+46528, 523, cv+933)
	a = m.M
	Fn11033(m, l, b+156, b+152, b+148)
	a = m.M
	cw = m.Env.PyThreadState_Get(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ad == 0 {
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if es == B {
		goto Z
	}
	et = m.Env.PyException_SetTraceback(m, ad, B)
	a = m.M
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(cw)+88))
	*(*int32)(unsafe.Add(a, uint32(cw)+88)) = ad
	if ae == 0 {
		goto H
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		goto H
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy
	if cy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	if ac == 0 {
		goto I
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto I
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	af = 527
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
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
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
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bc
	*(*int32)(unsafe.Add(a, uint32(S))) = bc
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	C = O
	D = Q
	goto V
W:
	d7 = m.Env.PyErr_GivenExceptionMatches(m, d, w)
	a = m.M
	if d7 == 0 {
		goto a3
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+88))
	x = d8
	goto y
aO:
	b4 = 1
	if d == n {
		j = b4
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aX == 0 {
		goto a4
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if 1 <= b5 {
		goto a5
	}
	Y = 0
	goto z
aR:
	d4 = m.G14
	if w == d4 {
		j = K
		goto a
	}
	aW = d
a6:
	if aW == 0 {
		goto a7
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if b3 != n {
		aW = b3
		goto a6
	}
	j = K
	goto a
aP:
	b1 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if !(1 <= b1) {
		Y = 0
		goto z
	}
	aT = aR + 16
	aU = b1 + -1
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = base.B2i32(b2 == w) | base.B2i32(b2 == n)
	if aV != 0 {
		j = aV
		goto a
	}
	if aU != 0 {
		aT = aT + 4
		aU = aU + -1
		goto a8
	}
	j = aV
	goto a
a7:
	d5 = m.G14
	Y = base.B2i32(n == d5)
	goto z
a4:
	a0 = d
a9:
	if a0 == 0 {
		goto ba
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if b8 != n {
		a0 = b8
		goto a9
	}
	j = b4
	goto a
a5:
	aY = aX + 16
	aZ = b5 + -1
bb:
	b6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	b7 = base.B2i32(b6 == n)
	if b6 == n {
		j = b7
		goto a
	}
	if aZ != 0 {
		aY = aY + 4
		aZ = aZ + -1
		goto bb
	}
	j = b7
	goto a
ba:
	d6 = m.G14
	j = base.B2i32(n == d6)
	goto a
a3:
	d9 = m.Env.PyErr_GivenExceptionMatches(m, d, n)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(l)+88))
	Z = ea
	b9 = d9
	goto aS
aV:
	eh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e = eh
	goto aW
a2:
	eu = m.G70
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = Fn11031(m, l, ev)
	a = m.M
	if ew != 0 {
		goto bc
	}
	C = 0
	D = 523
	goto V
Y:
	eq = m.Env.PyErr_GivenExceptionMatches(m, e, y)
	a = m.M
	if eq != 0 {
		goto F
	}
	er = m.Env.PyErr_GivenExceptionMatches(m, e, o)
	a = m.M
	cu = er
	goto a1
aX:
	cp = 1
	if e == o {
		k = cp
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a7 == 0 {
		goto bd
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if 1 <= cq {
		goto be
	}
	ab = 0
	goto G
a0:
	en = m.G14
	if y == en {
		k = L
		goto b
	}
	a6 = e
bf:
	if a6 == 0 {
		goto bg
	}
	co = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if co != o {
		a6 = co
		goto bf
	}
	k = L
	goto b
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if !(1 <= cm) {
		ab = 0
		goto G
	}
	a3 = a1 + 16
	a4 = cm + -1
bh:
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = base.B2i32(cn == y) | base.B2i32(cn == o)
	if a5 != 0 {
		k = a5
		goto b
	}
	if a4 != 0 {
		a3 = a3 + 4
		a4 = a4 + -1
		goto bh
	}
	k = a5
	goto b
bg:
	eo = m.G14
	ab = base.B2i32(o == eo)
	goto G
bd:
	ba = e
bi:
	if ba == 0 {
		goto bj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ba)+128))
	if ct != o {
		ba = ct
		goto bi
	}
	k = cp
	goto b
be:
	a8 = a7 + 16
	a9 = cq + -1
bk:
	cr = *(*int32)(unsafe.Add(a, uint32(a8)))
	cs = base.B2i32(cr == o)
	if cr == o {
		k = cs
		goto b
	}
	if a9 != 0 {
		a8 = a8 + 4
		a9 = a9 + -1
		goto bk
	}
	k = cs
	goto b
bj:
	ep = m.G14
	k = base.B2i32(o == ep)
	goto b
bc:
	cD = m.G1
	Fn11032(m, cD+46528, 523, cD+933)
	a = m.M
	Fn11033(m, l, b+148, b+152, b+156)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cE + 1
bl:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ey, b+64, int32(-2147483646), int32(0))
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aj == 0 {
		goto bn
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cI {
		goto ab
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn11010(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto ad
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cO
	eA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn11010(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cO
	Fn11034(m, l, f, s, g)
	a = m.M
	goto f
bn:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn11228(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn11033(m, ak, b+144, b+140, b+136)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto ae
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11034(m, ak, eB, eC, eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11078(m, ak, eE, eF, eG)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	O = h
	P = b + 124
	Q = 529
	R = b + 128
	S = b + 132
	goto k
}
func Fn11272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dx, b, az, V, be, aA, bf, aB, bg, aC, bh, aD, bi, aE, bj int32
	var dy, dz, aF, bk, aG, bl, aH, bm, aI, bn, aJ, bo, W, dA, dB, dC int32
	var dD, dE, bp, aK, bq, aL, dF, br, bs, aM, z, A, dG, dH, dI, dJ int32
	var bt, dK, dL, u, c, r, bu, bv, dM, dN, p, bw, bx, by, bz, dO int32
	var dP, dQ, dR, aN, bA, bB, bC, bD, bE, bF, bG, l, dS, aO, v, dT int32
	var bH, aP, bI, aQ, bJ, dU, f, s, g, bK, bL, dV, dW, t, bM, bN int32
	var bO, dX, dY, bP, I, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var X, J, dZ, d, d0, w, d1, n, d2, d3, d4, K, aR, aS, b1, b2 int32
	var aT, aU, b3, aV, d5, aW, b4, d6, b5, aX, b6, aY, aZ, b7, b8, a0 int32
	var b9, d7, j, Y, d8, d9, ea, eb, Z, ca, x, cb, cc, cd, ec, ce int32
	var ed, cf, aa, cg, ch, ci, cj, ee, ck, ef, cl, eg, eh, ei, e, ej int32
	var y, ek, o, el, em, en, L, a1, a2, cm, cn, a3, a4, co, a5, eo int32
	var a6, cp, ep, cq, a7, cr, a8, a9, cs, ct, ba, cu, eq, k, ab, er int32
	var es, cv, cw, cx, B, ac, ad, et, eu, ae, cy, cz, cA, cB, af, N int32
	var ag, ah, ai, cC, cD, ev, ew, ex, cE, h, cF, cG, ey, ez, aj, cH int32
	var cI, cJ, cK, cL, cM, eA, cN, cO, cP, eB, ak, cQ, cR, eC, eD, eE int32
	var eF, eG, eH, bb, O, P, Q, R, S, bc, C, D, cS, al, cT, cU int32
	var cV, cW, cX, cY, E, q, F, am, cZ, c0, c1, c2, an, c3, c4, c5 int32
	var c6, c7, c8, G, H, c9, da, i, ao, db, dc, ap, dd, de, aq, df int32
	var dg, ar, dh, di, as, dj, dk, T, at, eI, eJ, eK, au, dl, dm, av int32
	var dn, do, aw, dp, dq, ax, dr, ds, ay, dt, du, dv, U int32
	var dw, eL, eM, eN int64
	_, _, _ = dC, eu, eK
	bd = 0
	dx = m.G0
	b = dx - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	az = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == bd {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto g
	}
	if V == 0 {
		goto J
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 46867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 30796
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, W+124823, b)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto l
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto m
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dp {
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dq
	if dq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == 0 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay == 0 {
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto o
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	dv = m.G1
	Fn11032(m, dv+46821, 611, dv+933)
	a = m.M
	U = 0
i:
	m.G0 = b + 160
	return U
g:
	au = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if au == 0 {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		goto h
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 46867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 30796
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, at+124823, b+32)
	a = m.M
	goto g
ai:
	T = A + 2
	goto d
aj:
	T = A + 3
	goto d
j:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ak:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, dN, b+64, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	bz = 612
	if p != 0 {
		goto al
	}
	E = 0
	q = by
	F = bz
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if an == 0 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto r
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	c5 = m.G1
	Fn11032(m, c5+46821, F, c5+933)
	a = m.M
	G = 0
	H = E
P:
	if H == 0 {
		i = G
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		i = G
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = da
	if da != 0 {
		i = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = G
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < db {
		goto s
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dc
	if dc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto t
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dd {
		goto t
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = de
	if de != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < df {
		goto u
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dg
	if dg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto v
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		U = i
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		U = i
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		U = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	U = i
	goto i
Q:
	bp = (1 - l2) & 3
	if bp == 0 {
		aM = l2
		goto am
	}
	aK = b + 96 + l2<<2
	bq = bp
	aL = l2
an:
	dF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dF == 0 {
		T = aL
		goto d
	}
	br = aL + 1
	bs = bq + -1
	if bs != 0 {
		aK = aK + 4
		bq = bs
		aL = br
		goto an
	}
	aM = br
am:
	if uint32(l2+-2) < 3 {
		goto j
	}
	z = b + 96 + aM<<2
	A = aM
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if dG == 0 {
		T = A
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dH != 0 {
		goto ap
	}
	T = A + 1
	goto d
af:
	dD = m.G1
	dE = Fn11199(m, l3, be, b+64, b+96, l2, V, dD+46867)
	a = m.M
	if dE < 0 {
		goto g
	}
	goto Q
J:
	if l2 != 5 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bk {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bl {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bl + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bm {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bn + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	goto j
K:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	dy = m.G1
	dz = Fn11199(m, l3, be, b+64, b+96, l2, V, dy+46867)
	a = m.M
	if dz < 0 {
		goto g
	}
	if 4 < uint32(l2) {
		goto j
	}
	goto Q
L:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	goto K
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bh + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto L
N:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bg + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	goto M
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	goto N
ap:
	dI = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dI == 0 {
		goto ai
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dJ == 0 {
		goto aj
	}
	bt = A + 4
	if bt != 5 {
		z = z + 16
		A = bt
		goto ao
	}
	goto j
f:
	c6 = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		G = c6
		H = t
		goto P
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	G = c8
	H = t
	goto P
al:
	dO = m.G31
	if p == dO {
		goto R
	}
	dP = m.G30
	if p == dP {
		goto R
	}
	dQ = m.G5
	if p != dQ {
		goto aA
	}
R:
	dR = m.G31
	bB = base.B2i32(p == dR)
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bB == 0 {
		goto aC
	}
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		i = bE
		goto c
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	i = bG
	goto c
aA:
	aN = 0
	bA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bA < aN {
		E = aN
		q = aN
		F = bz
		goto e
	}
	bB = bA
	goto aB
aC:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aO = dS
aD:
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	if v == 0 {
		goto aE
	}
	dT = m.G5
	if v != dT {
		goto aF
	}
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bH != 0 {
		aO = bH
		goto aD
	}
	aP = 0
	f = aP
	s = aP
	g = aP
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bK + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dK
	bL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	t = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483644), int32(0))
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if t == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bP = 0
	I = m.Env.PyObject_VectorcallMethod(m, dY, b+64, int32(-2147483646), bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto U
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if I != 0 {
		goto aK
	}
	C = bP
	D = 624
V:
	cS = *(*int32)(unsafe.Add(a, uint32(l)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = s
	if al == 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		goto x
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if g == 0 {
		E = t
		q = C
		F = D
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		E = t
		q = C
		F = D
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY != 0 {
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
aF:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
aL:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bJ + 1
aM:
	dU = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	f = aQ
	s = v
	g = dU
	goto aG
aI:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	J = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if J == X {
		d = X
		goto aN
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = dZ
aN:
	d0 = m.G80
	w = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = m.G79
	if d == w {
		x = J
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d == n {
		x = J
		goto y
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+84))
	if -1 < d3 {
		goto W
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if d4&64 == 0 {
		goto W
	}
	if w == 0 {
		goto aO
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
	aR = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aR != 0 {
		goto aP
	}
	aS = d
aQ:
	if aS == 0 {
		goto aR
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if b1 != w {
		aS = b1
		goto aQ
	}
	j = K
a:
	Y = j
z:
	Z = J
	ca = Y
aS:
	if ca == 0 {
		goto aT
	}
	x = Z
y:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = cb
	if x == cb {
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	ec = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ce {
		goto aU
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = ce + 1
aU:
	cf = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = s
	if aa == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto C
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ee = m.G5
	if g == 0 {
		i = ee
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	ef = m.G5
	if 1073741823 < ck {
		i = ef
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cl
	eg = m.G5
	if cl != 0 {
		i = eg
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	eh = m.G5
	i = eh
	goto c
aK:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bU
	if f == bU {
		goto D
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto D
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto E
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if g == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
aT:
	if Z != 0 {
		goto aV
	}
	e = 0
aW:
	ej = m.G75
	y = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = m.G76
	if e == y {
		goto F
	}
	o = *(*int32)(unsafe.Add(a, uint32(ek)))
	if e == o {
		goto F
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if -1 < em {
		goto Y
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if en&64 == 0 {
		goto Y
	}
	if y == 0 {
		goto aX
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
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a1 != 0 {
		goto aY
	}
	a2 = e
aZ:
	if a2 == 0 {
		goto a0
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cm != y {
		a2 = cm
		goto aZ
	}
	k = L
b:
	ab = k
G:
	cv = ab
a1:
	if cv == 0 {
		goto a2
	}
F:
	cw = m.G1
	Fn11032(m, cw+46821, 616, cw+933)
	a = m.M
	Fn11033(m, l, b+156, b+152, b+148)
	a = m.M
	cx = m.Env.PyThreadState_Get(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ad == 0 {
		goto Z
	}
	et = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if et == B {
		goto Z
	}
	eu = m.Env.PyException_SetTraceback(m, ad, B)
	a = m.M
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(cx)+88))
	*(*int32)(unsafe.Add(a, uint32(cx)+88)) = ad
	if ae == 0 {
		goto H
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		goto H
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	if ac == 0 {
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto I
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	af = 620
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
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		O = N
		P = ag
		Q = af
		R = ah
		S = ai
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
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
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bc
	*(*int32)(unsafe.Add(a, uint32(S))) = bc
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	C = O
	D = Q
	goto V
W:
	d8 = m.Env.PyErr_GivenExceptionMatches(m, d, w)
	a = m.M
	if d8 == 0 {
		goto a3
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+88))
	x = d9
	goto y
aO:
	b5 = 1
	if d == n {
		j = b5
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aX == 0 {
		goto a4
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if 1 <= b6 {
		goto a5
	}
	Y = 0
	goto z
aR:
	d5 = m.G14
	if w == d5 {
		j = K
		goto a
	}
	aW = d
a6:
	if aW == 0 {
		goto a7
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if b4 != n {
		aW = b4
		goto a6
	}
	j = K
	goto a
aP:
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if !(1 <= b2) {
		Y = 0
		goto z
	}
	aT = aR + 16
	aU = b2 + -1
a8:
	b3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = base.B2i32(b3 == w) | base.B2i32(b3 == n)
	if aV != 0 {
		j = aV
		goto a
	}
	if aU != 0 {
		aT = aT + 4
		aU = aU + -1
		goto a8
	}
	j = aV
	goto a
a7:
	d6 = m.G14
	Y = base.B2i32(n == d6)
	goto z
a4:
	a0 = d
a9:
	if a0 == 0 {
		goto ba
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if b9 != n {
		a0 = b9
		goto a9
	}
	j = b5
	goto a
a5:
	aY = aX + 16
	aZ = b6 + -1
bb:
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	b8 = base.B2i32(b7 == n)
	if b7 == n {
		j = b8
		goto a
	}
	if aZ != 0 {
		aY = aY + 4
		aZ = aZ + -1
		goto bb
	}
	j = b8
	goto a
ba:
	d7 = m.G14
	j = base.B2i32(n == d7)
	goto a
a3:
	ea = m.Env.PyErr_GivenExceptionMatches(m, d, n)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(l)+88))
	Z = eb
	ca = ea
	goto aS
aV:
	ei = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e = ei
	goto aW
a2:
	ev = m.G70
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = Fn11031(m, l, ew)
	a = m.M
	if ex != 0 {
		goto bc
	}
	C = 0
	D = 616
	goto V
Y:
	er = m.Env.PyErr_GivenExceptionMatches(m, e, y)
	a = m.M
	if er != 0 {
		goto F
	}
	es = m.Env.PyErr_GivenExceptionMatches(m, e, o)
	a = m.M
	cv = es
	goto a1
aX:
	cq = 1
	if e == o {
		k = cq
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a7 == 0 {
		goto bd
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if 1 <= cr {
		goto be
	}
	ab = 0
	goto G
a0:
	eo = m.G14
	if y == eo {
		k = L
		goto b
	}
	a6 = e
bf:
	if a6 == 0 {
		goto bg
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cp != o {
		a6 = cp
		goto bf
	}
	k = L
	goto b
aY:
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if !(1 <= cn) {
		ab = 0
		goto G
	}
	a3 = a1 + 16
	a4 = cn + -1
bh:
	co = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = base.B2i32(co == y) | base.B2i32(co == o)
	if a5 != 0 {
		k = a5
		goto b
	}
	if a4 != 0 {
		a3 = a3 + 4
		a4 = a4 + -1
		goto bh
	}
	k = a5
	goto b
bg:
	ep = m.G14
	ab = base.B2i32(o == ep)
	goto G
bd:
	ba = e
bi:
	if ba == 0 {
		goto bj
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ba)+128))
	if cu != o {
		ba = cu
		goto bi
	}
	k = cq
	goto b
be:
	a8 = a7 + 16
	a9 = cr + -1
bk:
	cs = *(*int32)(unsafe.Add(a, uint32(a8)))
	ct = base.B2i32(cs == o)
	if cs == o {
		k = ct
		goto b
	}
	if a9 != 0 {
		a8 = a8 + 4
		a9 = a9 + -1
		goto bk
	}
	k = ct
	goto b
bj:
	eq = m.G14
	k = base.B2i32(o == eq)
	goto b
bc:
	cE = m.G1
	Fn11032(m, cE+46821, 616, cE+933)
	a = m.M
	Fn11033(m, l, b+148, b+152, b+156)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cF + 1
bl:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cG + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), int32(0))
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aj == 0 {
		goto bn
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		goto ab
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cK
	if cK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn11010(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto ad
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cP
	eB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn11010(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cP
	Fn11034(m, l, f, s, g)
	a = m.M
	goto f
bn:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn11228(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn11033(m, ak, b+144, b+140, b+136)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11034(m, ak, eC, eD, eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11078(m, ak, eF, eG, eH)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	O = h
	P = b + 124
	Q = 622
	R = b + 128
	S = b + 132
	goto k
}
func Fn11298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cO, b, ar, cP, B, as, Y, at, Z, au, cQ, cR, aa, av, ab, aw int32
	var C, cS, cT, cU, cV, cW, ax, ac, ad, ay, cX, az, aA, ae, r, s int32
	var cY, cZ, c0, c1, aB, c2, c, D, c3, aC, c4, aD, c5, c6, f, aE int32
	var c7, c8, c9, da, aF, aG, aH, aI, db, aJ, dc, aK, dd, de, g, aL int32
	var aM, df, dg, aN, E, aO, af, aP, aQ, aR, aS, aT, dh, aU, di, aV int32
	var dj, dk, h, aW, aX, ag, dl, dm, F, aY, ah, aZ, a0, a1, a2, a3 int32
	var dn, a4, do, a5, dp, dq, dr, ds, a6, a7, dt, a8, du, a9, dv, dw int32
	var dx, dy, ba, bb, dz, bc, dA, bd, dB, dC, dD, dE, be, ai, dF, bf int32
	var dG, bg, dH, dI, d, dJ, bh, dK, dL, G, bi, bj, bk, bl, dM, bm int32
	var dN, bn, dO, dP, dQ, dR, bo, bp, bq, br, bs, bt, t, aj, u, H int32
	var bu, bv, bw, j, ak, dS, bx, by, al, bz, w, bA, am, bB, k, l int32
	var an, dT, bC, dU, bD, dV, dW, i, bE, bF, ao, dX, dY, I, bG, ap int32
	var bH, bI, bJ, bK, bL, dZ, bM, d0, bN, d1, d2, d3, d4, bO, bP, d5 int32
	var bQ, d6, bR, d7, d8, d9, ea, bS, bT, eb, bU, ec, bV, ed, ee, ef int32
	var eg, bW, aq, eh, bX, ei, bY, ej, ek, e, el, bZ, em, en, J, b0 int32
	var b1, b2, b3, eo, b4, ep, b5, eq, er, es, et, b6, b7, K, b8, b9 int32
	var ca, cb, cc, cd, v, L, N, eu, ev, O, ce, cf, cg, ch, ci, cj int32
	var ck, p, q, cl, P, cm, cn, co, cp, cq, cr, Q, cs, ct, cu, R int32
	var cv, cw, cx, S, cy, cz, cA, cB, n, o, cC, x, y, cD, cE, T int32
	var cF, cG, U, cH, cI, z, V, ew, ex, ey, W, cJ, cK, X, cL, cM int32
	var cN, A int32
	var ez int64
	_, _, _ = cU, ev, ey
	cO = m.G0
	b = cO - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ar = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	ez = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ez
	if l3 == 0 {
		goto D
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto D
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto E
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 6683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30796
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, C+124823, b)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		goto h
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	cN = m.G1
	Fn11032(m, cN+6509, 911, cN+933)
	a = m.M
	A = 0
f:
	m.G0 = b + 96
	return A
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cJ {
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cK
	if cK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 6683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 30796
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, V+124823, b+32)
	a = m.M
	goto d
W:
	z = r + 2
	goto c
X:
	z = r + 3
	goto c
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	c3 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[319])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aD == D {
		goto Y
	}
	c5 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	f = c5
Z:
	aE = 913
	if f == 0 {
		bt = aE
		goto F
	}
	c7 = m.G31
	if f == c7 {
		goto G
	}
	c8 = m.G30
	if f == c8 {
		goto G
	}
	c9 = m.G5
	if f != c9 {
		goto aa
	}
G:
	da = m.G31
	aG = base.B2i32(f == da)
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto H
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if aG == 0 {
		goto i
	}
	db = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[320])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if aK == 0 {
		goto ac
	}
	dd = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	g = dd
ad:
	aL = 914
	if g == 0 {
		bt = aL
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aN = 0
	E = m.Env.PyObject_VectorcallMethod(m, dg, b+56, int32(-2147483646), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto j
	}
	af = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		aQ = af
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP
af:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if E == 0 {
		t = aN
		aj = aL
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	dh = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[322])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aV == 0 {
		goto ag
	}
	dj = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	h = dj
ah:
	aW = 916
	if h != 0 {
		goto ai
	}
	n = aW
	o = 0
a:
	cC = m.G1
	Fn11032(m, cC+6509, n, cC+933)
	a = m.M
	x = 0
	y = o
aj:
	if y == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		A = x
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cH {
		A = x
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cI
	if cI != 0 {
		A = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	A = x
	goto f
I:
	ax = (2 - l2) & 3
	if ax == 0 {
		ae = l2
		goto ak
	}
	ac = l2
	ad = b + 72 + l2<<2
	ay = ax
al:
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cX == 0 {
		z = ac
		goto c
	}
	az = ac + 1
	aA = ay + -1
	if aA != 0 {
		ac = az
		ad = ad + 4
		ay = aA
		goto al
	}
	ae = az
ak:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = ae
	s = b + 72 + ae<<2
am:
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if cY == 0 {
		z = r
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cZ != 0 {
		goto an
	}
	z = r + 1
	goto c
T:
	cV = m.G1
	cW = Fn11199(m, l3, as, b+56, b+72, l2, B, cV+6683)
	a = m.M
	if cW < 0 {
		goto d
	}
	goto I
D:
	if l2 != 2 {
		goto V
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto g
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	cQ = m.G1
	cR = Fn11199(m, l3, as, b+56, b+72, l2, B, cQ+6683)
	a = m.M
	if cR < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto I
U:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto E
an:
	c0 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if c0 == 0 {
		goto W
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if c1 == 0 {
		goto X
	}
	aB = r + 4
	if aB != 2 {
		r = aB
		s = s + 16
		goto am
	}
	goto g
Y:
	c6 = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	f = c6
	goto Z
k:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	if t == H {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+92))
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = ak
	if j == ak {
		goto as
	}
	dS = m.G5
	if j != dS {
		goto at
	}
as:
	if j == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	bB = 0
	k = bB
	l = bB
	an = ak
au:
	Fn11033(m, u, b+92, b+88, b+84)
	a = m.M
	dT = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[322])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bD == 0 {
		goto av
	}
	dV = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	i = dV
aw:
	bE = 916
	if i != 0 {
		goto ax
	}
	p = bE
	q = 0
b:
	cl = *(*int32)(unsafe.Add(a, uint32(u)+92))
	P = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = an
	if P == 0 {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cn
	if cn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if l == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cu
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == cu {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == cx {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	cA = p
	cB = q
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	n = cA
	o = cB
	goto a
F:
	t = 0
	aj = bt
	goto k
aa:
	aF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aF < 0 {
		t = f
		aj = aE
		goto k
	}
	aG = aF
	goto ab
ac:
	de = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	g = de
	goto ad
ag:
	dk = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	h = dk
	goto ah
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aX + 1
az:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	F = m.Env.PyObject_VectorcallMethod(m, dm, b+56, int32(-2147483647), ag)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto v
	}
	ah = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		a0 = ah
		goto aA
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ
aA:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if F == 0 {
		n = aW
		o = ag
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto J
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	dn = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[322])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if a5 == 0 {
		goto aB
	}
	dp = m.G5
	dq = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, dp)
	a = m.M
	a6 = dq
aC:
	a7 = 0
	if a7 <= a6 {
		goto aD
	}
	n = 917
	o = a7
	goto a
aB:
	dr = m.G5
	ds = m.Env.PyObject_SetAttr(m, c, a4, dr)
	a = m.M
	a6 = ds
	goto aC
aD:
	dt = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[320])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if a9 == 0 {
		goto aE
	}
	dv = m.G5
	dw = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, dv)
	a = m.M
	ba = dw
aF:
	bb = 0
	if bb <= ba {
		goto aG
	}
	n = 918
	o = bb
	goto a
aE:
	dx = m.G5
	dy = m.Env.PyObject_SetAttr(m, c, a8, dx)
	a = m.M
	ba = dy
	goto aF
aG:
	dz = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[324])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bd == 0 {
		goto aH
	}
	dB = m.G5
	dC = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, c, bc, dB)
	a = m.M
	be = dC
aI:
	ai = 0
	if ai <= be {
		goto aJ
	}
	n = 919
	o = ai
	goto a
aH:
	dD = m.G5
	dE = m.Env.PyObject_SetAttr(m, c, bc, dD)
	a = m.M
	be = dE
	goto aI
aJ:
	dF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[325])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bg == 0 {
		goto aK
	}
	dH = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	d = dH
aL:
	if d != 0 {
		goto aM
	}
	n = 920
	o = ai
	goto a
aK:
	dI = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	d = dI
	goto aL
aM:
	dJ = m.G5
	if d == dJ {
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	G = m.Env.PyObject_VectorcallMethod(m, dL, b+56, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if G != 0 {
		goto aO
	}
	n = 922
	o = d
	goto a
K:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		bs = bp
		goto aP
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	bs = br
aP:
	x = bs
	y = d
	goto aj
aO:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	dM = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[325])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	if bn == 0 {
		goto aQ
	}
	dO = m.G5
	dP = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, dO)
	a = m.M
	bo = dP
aR:
	if 0 <= bo {
		goto K
	}
	n = 923
	o = d
	goto a
aQ:
	dQ = m.G5
	dR = m.Env.PyObject_SetAttr(m, c, bm, dQ)
	a = m.M
	bo = dR
	goto aR
at:
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
aS:
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != 0 {
		goto aT
	}
	am = 0
N:
	k = am
	l = al
	an = j
	goto au
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		am = w
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bA + 1
	am = w
	goto N
av:
	dW = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	i = dW
	goto aw
ax:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aU:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	I = m.Env.PyObject_VectorcallMethod(m, dY, b+56, int32(-2147483647), ao)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto w
	}
	ap = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		bI = ap
		goto aV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH
aV:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if I == 0 {
		p = bE
		q = ao
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	dZ = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[322])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d0)+76))
	if bN == 0 {
		goto aW
	}
	d1 = m.G5
	d2 = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, c, bM, d1)
	a = m.M
	bO = d2
aX:
	bP = 0
	if bP <= bO {
		goto aY
	}
	p = 917
	q = bP
	goto b
aW:
	d3 = m.G5
	d4 = m.Env.PyObject_SetAttr(m, c, bM, d3)
	a = m.M
	bO = d4
	goto aX
aY:
	d5 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[320])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d6)+76))
	if bR == 0 {
		goto aZ
	}
	d7 = m.G5
	d8 = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, d7)
	a = m.M
	bS = d8
a0:
	bT = 0
	if bT <= bS {
		goto a1
	}
	p = 918
	q = bT
	goto b
aZ:
	d9 = m.G5
	ea = m.Env.PyObject_SetAttr(m, c, bQ, d9)
	a = m.M
	bS = ea
	goto a0
a1:
	eb = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[324])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ec)+76))
	if bV == 0 {
		goto a2
	}
	ed = m.G5
	ee = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, c, bU, ed)
	a = m.M
	bW = ee
a3:
	aq = 0
	if aq <= bW {
		goto a4
	}
	p = 919
	q = aq
	goto b
a2:
	ef = m.G5
	eg = m.Env.PyObject_SetAttr(m, c, bU, ef)
	a = m.M
	bW = eg
	goto a3
a4:
	eh = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[325])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bY == 0 {
		goto a5
	}
	ej = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	e = ej
a6:
	if e != 0 {
		goto a7
	}
	p = 920
	q = aq
	goto b
a5:
	ek = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	e = ek
	goto a6
a7:
	el = m.G5
	if e == el {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = m.Env.PyObject_VectorcallMethod(m, en, b+56, int32(-2147483646), int32(0))
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if J != 0 {
		goto a9
	}
	p = 922
	q = e
	goto b
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	K = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = an
	if K == 0 {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto R
	}
	eu = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if eu == v {
		goto R
	}
	ev = m.Env.PyException_SetTraceback(m, N, v)
	a = m.M
R:
	O = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = N
	if O == 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if L == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if v == 0 {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		goto C
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cj
	if cj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	cA = aj
	cB = e
	goto ay
a9:
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	eo = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[325])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if b5 == 0 {
		goto ba
	}
	eq = m.G5
	er = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, c, b4, eq)
	a = m.M
	b6 = er
bb:
	if 0 <= b6 {
		goto P
	}
	p = 923
	q = e
	goto b
ba:
	es = m.G5
	et = m.Env.PyObject_SetAttr(m, c, b4, es)
	a = m.M
	b6 = et
	goto bb
}
func Fn14358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, dc, b, c, dd, de, aP, df, dg, dh, di, t, aQ, dj, dk, dl int32
	var aR, aS, dm, dn, y, aT, aU, aV, am, do, aW, aX, z, dp, aY, aZ int32
	var a0, u, dq, a1, a2, A, a3, a4, a5, T, dr, B, a6, ds, U, an int32
	var a7, a8, a9, ba, N, G, bb, bc, bd, H, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, dt, V, bn, bo, ao, du, bp, bq, ap, aq, W, br, e int32
	var ar, bs, bt, dv, as, C, dw, bu, at, bv, au, bw, dx, j, k, l int32
	var dy, dz, bx, dA, dB, dC, dD, n, by, dE, av, dF, bz, dG, dH, aw int32
	var dI, dJ, dK, dL, bA, O, bB, bC, bD, bE, bF, bG, dM, X, bH, bI int32
	var ax, ay, az, aA, bJ, aB, aC, I, p, J, bK, Y, bL, bM, bN, bO int32
	var bP, bQ, bR, aD, bS, dN, bT, dO, bU, dP, dQ, dR, bV, dS, aE, aF int32
	var aG, bW, bX, bY, dT, dU, bZ, dV, dW, dX, dY, D, b0, b1, b2, b3 int32
	var b4, b5, b6, dZ, Z, b7, b8, b9, ca, cb, aH, aI, aa, cc, P, d0 int32
	var d1, E, aJ, cd, ce, d2, d3, f, g, i, h, v, aK, cf, d4, d5 int32
	var d6, Q, R, cg, ch, ci, cj, ck, cl, cm, d7, cn, d8, co, d9, ea int32
	var o, S, w, q, x, eb, ec, ed, ee, ef, aL, cp, cq, eg, eh, ei int32
	var ej, aM, K, r, s, cr, ab, cs, ct, cu, cv, ac, cw, cx, ad, cy int32
	var cz, cA, ae, cB, cC, cD, af, cE, cF, cG, ag, cH, cI, cJ, cK, cL int32
	var cM, cN, ek, cO, el, cP, em, en, eo, cQ, ep, eq, er, es, F, cR int32
	var cS, cT, cU, cV, cW, cX, et, ah, cY, cZ, aN, aO, c0, c1, c2, eu int32
	var d, ai, c3, c4, aj, c5, c6, ak, c7, c8, ev, c9, ew, da int32
	var db, al int64
	_, _ = dl, dC
	L = 0
	dc = m.G0
	b = dc - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dd {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	default:
		da = L
	}
ai:
	m.G0 = b + 48
	return da
c:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+44))
	da = ew
	goto ai
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn14076(m, l0)
	a = m.M
	goto c
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ai == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c3 {
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c4
	if c4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aj == 0 {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c5 {
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c6
	if c6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ak == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ev == 0 {
		goto e
	}
	Fn14333(m, 0)
	a = m.M
	c9 = m.G1
	Fn14065(m, c9+39641, d, c9+2827)
	a = m.M
	goto e
f:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < c2 {
		goto e
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = c2 + 1
	goto e
F:
	if 1073741823 < aO {
		goto f
	}
	c0 = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = c0
	if c0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto f
aj:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ad == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ae == cA {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cB {
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cC
	if cC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cD
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if af == cD {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		goto o
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = S
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cH
	if ag == cH {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto p
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if w == 0 {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto r
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if q == 0 {
		goto f
	}
	ek = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[327])))
	el = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(el)+64))
	if cP != 0 {
		goto ak
	}
	em = m.Env.PyObject_Call(m, q, cO, int32(0))
	a = m.M
	F = em
G:
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto H
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cS
	if cS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	cT = 145
	if F == 0 {
		d = cT
		goto a
	}
	cU = Fn14343(m, l0, F, b+44)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		goto I
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cW
	if cW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if cU == 1 {
		goto al
	}
	if cU != 0 {
		d = cT
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(cX)))
	aN = cX
	aO = et
	goto F
d:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = K
	if ab == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto t
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	ac = 145
	if s == 0 {
		d = ac
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		d = ac
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		d = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = ac
	goto a
u:
	eb = m.G31
	if o == eb {
		goto J
	}
	ec = m.G30
	if o == ec {
		goto J
	}
	ed = m.G5
	if o != ed {
		goto am
	}
J:
	ee = m.G31
	aL = base.B2i32(o == ee)
an:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if aL < 0 {
		K = S
		r = w
		s = x
		goto d
	}
	if aL != 0 {
		goto aj
	}
	eg = m.Env.PyThreadState_Get(m)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn14093(m, eg, eh, ei, ej)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	K = S
	r = w
	s = x
	goto d
b:
	Fn14020(m, v)
	a = m.M
	aK = 0
	Fn14020(m, aK)
	a = m.M
	Fn14020(m, aK)
	a = m.M
	cf = m.G1
	Fn14065(m, cf+39550, 146, cf+2827)
	a = m.M
	Fn14334(m, l1, b+36, b+40, b+32)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d6
	Q = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if Q == aK {
		K = f
		r = g
		s = h
		goto d
	}
	R = Fn14102(m, i, Q, 0)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	if R == 0 {
		K = f
		r = g
		s = h
		goto d
	}
	ck = Fn14343(m, l0, R, b+44)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cl {
		goto N
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cm
	if cm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	if ck == 1 {
		goto ao
	}
	if ck != 0 {
		K = f
		r = g
		s = h
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cn
	o = d7
	S = f
	w = g
	q = cn
	x = h
	goto u
ap:
	d2 = m.G4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetObject(m, d3, aX)
	a = m.M
	d = am
	goto a
g:
	aJ = 145
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		d = aJ
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		d = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = aJ
	goto a
aq:
	d0 = m.G4
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetObject(m, d1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	E = u
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	goto e
O:
	if 1073741823 < aI {
		P = aa
		goto h
	}
	cc = aI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cc
	if cc != 0 {
		P = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	P = aa
	goto h
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto ar
	}
	d = 145
	goto a
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	b2 = 145
	if D == 0 {
		d = b2
		goto a
	}
	b3 = Fn14343(m, l0, D, b+44)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if b3 == 1 {
		goto as
	}
	if b3 != 0 {
		d = b2
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	aH = b6
	aI = dZ
	aa = aD
	goto O
at:
	dT = m.G1
	dU = m.Env.Py_EnterRecursiveCall(m, dT+19531)
	a = m.M
	if dU != 0 {
		goto R
	}
	bZ = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, p, bT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		D = bZ
		goto v
	}
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV != 0 {
		goto R
	}
	dW = m.G1
	dX = m.G12
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetString(m, dY, dW+56327)
	a = m.M
R:
	D = 0
	goto v
ag:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	if l2 != 0 {
		goto au
	}
	d = 145
	goto a
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = al
	bV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = al
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = al
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dS
	if l2 == 0 {
		K = aE
		r = aF
		s = aG
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		o = l2
		S = aE
		w = aF
		q = bV
		x = aG
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
	o = l2
	S = aE
	w = aF
	q = bV
	x = aG
	goto u
w:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aC
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	if Y == bL {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	if I == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if J == 0 {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	if p == bS {
		P = aD
		goto h
	}
	dN = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[327])))
	dO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	if bU != 0 {
		goto at
	}
	dP = m.Env.PyObject_Call(m, p, bT, int32(0))
	a = m.M
	D = dP
	goto v
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	db = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = db
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = db
	if l2 != 0 {
		goto av
	}
	f = aA
	g = ax
	i = ay
	h = az
	v = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = dv
aw:
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	if C == 0 {
		goto ax
	}
	dw = m.G5
	if C != dw {
		goto ay
	}
ax:
	bu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bu != 0 {
		as = bu
		goto aw
	}
	at = 0
	j = at
	k = at
	l = at
az:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	if dz != 0 {
		goto aA
	}
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx + 93366
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, bx+77819, b+16)
	a = m.M
	f = j
	g = k
	i = e
	h = l
	v = 0
	goto b
T:
	if 1073741823 < aq {
		e = W
		goto i
	}
	br = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = br
	if br != 0 {
		e = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = W
	goto i
ad:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	du = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if l2 == 0 {
		E = ao
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bp {
		e = ao
		goto i
	}
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq
	ap = l2
	aq = bq
	W = ao
	goto T
ac:
	de = m.G5
	if l2 == de {
		goto aB
	}
	aP = 144
	if l2 == 0 {
		d = aP
		goto a
	}
	df = m.G1
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetString(m, dh, df+79133)
	a = m.M
	d = aP
	goto a
aB:
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if t == 0 {
		aQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 67342
		dj = m.G15
		dk = *(*int32)(unsafe.Add(a, uint32(dj)))
		dl = m.Env.PyErr_Format(m, dk, aQ+77819, b)
		a = m.M
		d = 145
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
aC:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	y = m.Env.PyObject_VectorcallMethod(m, dn, b+20, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto U
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	am = 145
	if y == aV {
		d = am
		goto a
	}
	do = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[329])))
	z = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if z == 0 {
		goto ap
	}
	dp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dp)+136))
	if aY != 0 {
		goto aD
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		u = z
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
	u = z
V:
	dq = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[330])))
	A = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if A == 0 {
		goto aq
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto aE
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = A
	a6 = a3
aG:
	ds = m.G43
	if a6 == ds {
		goto aH
	}
	N = B
	G = 0
	bb = b + 24
	bc = -2147483648
aI:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	H = Fn14063(m, N, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if G == bd {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bg {
		goto W
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bh
	if bh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	if H == bi {
		E = u
		goto g
	}
	bj = Fn14343(m, l0, H, b+44)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto X
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bj == 1 {
		goto aJ
	}
	if bj != 0 {
		E = u
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(bm)))
	ap = bm
	aq = dt
	W = u
	goto T
aD:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, z, y, aW)
	a = m.M
	if a0 == 0 {
		d = am
		goto a
	}
	u = a0
	goto V
aE:
	T = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, A, y, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	if T == 0 {
		E = u
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(T)+4))
	B = T
	a6 = dr
	goto aG
aH:
	U = *(*int32)(unsafe.Add(a, uint32(B)+8))
	an = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a8 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto Y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	N = U
	G = an
	bb = b + 20
	bc = 1
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
ay:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bv + 1
aM:
	au = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bw {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bw + 1
aN:
	dx = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	j = C
	k = au
	l = dx
	goto az
aA:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = m.Env.PyDict_Copy(m, dD)
	a = m.M
	if n == 0 {
		f = j
		g = k
		i = e
		h = l
		v = 0
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+64))
	if bz == 0 {
		goto aO
	}
	dG = m.G1
	dH = m.Env.Py_EnterRecursiveCall(m, dG+19531)
	a = m.M
	if dH != 0 {
		f = j
		g = k
		i = e
		h = l
		v = n
		goto b
	}
	aw = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, av, by, n)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	O = aw
aQ:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto Z
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = Fn14343(m, l0, O, b+44)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto aa
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if bE == 1 {
		goto aR
	}
	if bE != 0 {
		f = j
		g = k
		i = e
		h = l
		v = bD
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = dM
	aC = j
	I = k
	p = e
	J = l
	goto w
aO:
	bA = m.Env.PyObject_Call(m, av, by, n)
	a = m.M
	if bA == 0 {
		f = j
		g = k
		i = e
		h = l
		v = n
		goto b
	}
	O = bA
	goto aQ
aP:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI != 0 {
		f = j
		g = k
		i = e
		h = l
		v = n
		goto b
	}
	dJ = m.G1
	dK = m.G12
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	m.Env.PyErr_SetString(m, dL, dJ+56327)
	a = m.M
	f = j
	g = k
	i = e
	h = l
	v = n
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bJ {
		aB = l2
		aC = aA
		I = ax
		p = ay
		J = az
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bJ + 1
	aB = l2
	aC = aA
	I = ax
	p = ay
	J = az
	goto w
au:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bY
	aN = l2
	aO = bY
	goto F
as:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		goto D
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ca {
		P = b9
		goto h
	}
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cb
	aH = l2
	aI = cb
	aa = b9
	goto O
ao:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d8
	co = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = co
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	ea = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ea
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
am:
	ef = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aL = ef
	goto an
ak:
	en = m.G1
	eo = m.Env.Py_EnterRecursiveCall(m, en+19531)
	a = m.M
	if eo != 0 {
		goto ab
	}
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, q, cO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cQ != 0 {
		F = cQ
		goto G
	}
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep != 0 {
		goto ab
	}
	eq = m.G1
	er = m.G12
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	m.Env.PyErr_SetString(m, es, eq+56327)
	a = m.M
ab:
	F = 0
	goto G
al:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cY {
		goto E
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cZ
	if cZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
}
