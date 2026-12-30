//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p76"
	"unsafe"
)

func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 20677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24710
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, H+98279, b)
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
	Fn393(m, cy+20658, 822, cy+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 20677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 24710
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, P+98279, b+32)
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
	aL = Fn404(m, z, aI, aJ)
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
	Fn393(m, cj+20658, e, cj+1936)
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
	cG = Fn529(m, l3, ap, b+80, aa, b+64, l2, G, cF+20677, aa)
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
	cB = Fn529(m, l3, ap, b+80, W, b+64, l2, G, cA+20677, W)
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
	aD = Fn415(m, af)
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
	bi = Fn415(m, ai)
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
	bv = Fn415(m, aj)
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
	C = Fn387(m, dJ)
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
	D = Fn387(m, dT)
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
func Fn908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, dj, c, a9, ai, ba, aH, bb, aI, bc, aJ, bd, aK, dk, dl, aL int32
	var be, aM, bf, aN, bg, aj, dm, dn, do, aO, dp, dq, bh, bi, aP, aQ int32
	var dr, aR, aS, v, w, ds, dt, du, dv, bj, H, I, k, bk, dw, dx int32
	var bl, dy, dz, dA, x, bm, dB, dC, bn, dD, dE, dF, r, bo, bp, bq int32
	var br, aT, y, bs, s, bt, bu, bv, bw, z, bx, A, by, bz, bA, bB int32
	var bC, d, bD, bE, bF, dG, dH, bG, dI, dJ, dK, b, dL, bH, dM, dN int32
	var dO, dP, J, aU, bI, bJ, dQ, bK, dR, dS, dT, dU, dV, bL, dW, bM int32
	var dX, K, dY, bN, bO, B, ak, bP, bQ, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, bR, d8, bS, d9, ea, eb, L, aV, bT, bU, ec, bV, ed, ee int32
	var ef, eg, eh, bW, ei, bX, ej, N, ek, bY, C, al, bZ, b0, el, b1 int32
	var em, en, eo, O, aW, b2, b3, ep, b4, eq, er, es, et, eu, b5, ev int32
	var b6, ew, P, ex, b7, b8, D, am, b9, ca, ey, cb, ez, eA, eB, Q int32
	var aX, cc, cd, eC, ce, eD, eE, eF, eG, eH, cf, eI, cg, eJ, R, eK int32
	var ch, aY, ci, cj, aZ, eL, a0, ck, S, cl, T, cm, cn, eM, E, co int32
	var cp, cq, F, cr, cs, ct, i, cu, cv, cw, a1, eN, a2, U, cx, V int32
	var cy, cz, eO, G, cA, cB, cC, an, cD, cE, cF, cG, ao, ap, h, cH int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, cI, cJ, eZ, e0, aq, e1 int32
	var e2, W, cK, cL, cM, e, f, g, cN, cO, X, Y, Z, aa, ab, a3 int32
	var ar, a4, a5, a6, a7, cP, cQ, as, at, au, av, aw, cR, cS, ac, ad int32
	var ae, af, l, n, o, p, cT, cU, ax, ay, az, cV, t, j, u, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, q, aA, c6, c7, aB, c8, c9 int32
	var aC, da, db, ag, aD, e3, e4, e5, aE, dc, dd, aF, de, df, aG, dg int32
	var dh, di, ah int32
	var e6, e7 int64
	_, _, _, _ = do, eT, eY, e5
	a8 = 0
	dj = m.G0
	c = dj - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	a9 = m.G1
	e6 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e7
	if l3 == a8 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto f
	}
	if ai == 0 {
		goto H
	}
	ba = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj + 43369
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj + 24710
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aj+98279, c+32)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aF == 0 {
		goto v
	}
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < de {
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = df
	if df != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aG == 0 {
		goto w
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dg {
		goto w
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dh
	if dh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	di = m.G1
	Fn393(m, di+43358, 6344, di+1936)
	a = m.M
	ah = 0
h:
	m.G0 = c + 128
	return ah
f:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aE == 0 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dc {
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dd
	if dd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aD + 43369
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aD + 24710
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aD+98279, c+64)
	a = m.M
	goto f
ah:
	ag = w + 2
	goto d
ai:
	ag = w + 3
	goto d
aj:
	ag = l2 + aQ
	goto d
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+116))
	I = *(*int32)(unsafe.Add(a, uint32(c)+112))
	k = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dw = m.G9
	dx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[14])))
	if bk == dw {
		goto ak
	}
	dy = m.G28
	if bk != dy {
		goto al
	}
ak:
	dz = Fn787(m, k, bl)
	a = m.M
	x = dz
am:
	if x == 0 {
		goto an
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dB = m.G9
	dC = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[15])))
	if bm == dB {
		goto ao
	}
	dD = m.G28
	if bm != dD {
		goto ap
	}
ao:
	dE = Fn787(m, k, bn)
	a = m.M
	r = dE
aq:
	if r != 0 {
		goto ar
	}
	bq = 6353
as:
	br = 0
	e = br
	f = br
	g = bq
a:
	cN = m.G1
	Fn393(m, cN+43358, g, cN+1936)
	a = m.M
	t = e
	j = 0
	u = f
x:
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if r == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if t == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto A
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if j != 0 {
		goto at
	}
	q = 0
j:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aA == 0 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aB == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aC == 0 {
		ah = q
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		ah = q
		goto h
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		ah = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ah = q
	goto h
L:
	bh = 3
	bi = l2 & bh
	if bi == bh {
		aS = l2
		goto au
	}
	aP = c + 112 + l2<<2
	aQ = 0
av:
	dr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dr == 0 {
		goto aj
	}
	aR = aQ + 1
	if bi^aR != 3 {
		aP = aP + 4
		aQ = aR
		goto av
	}
	aS = l2 + aR
au:
	if uint32(l2) < 3 {
		goto i
	}
	v = c + 112 + aS<<2
	w = aS
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if ds == 0 {
		ag = w
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if dt != 0 {
		goto ax
	}
	ag = w + 1
	goto d
ae:
	aO = 0
	dp = m.G1
	dq = Fn529(m, l3, ba, c+96, aO, c+112, l2, ai, dp+43369, aO)
	a = m.M
	if dq < aO {
		goto f
	}
	goto L
H:
	if l2 != 3 {
		goto ag
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = be + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aN
	goto i
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aJ
	aK = 0
	dk = m.G1
	dl = Fn529(m, l3, ba, c+96, aK, c+112, l2, ai, dk+43369, aK)
	a = m.M
	if dl < aK {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto L
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aI
	goto I
af:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bb + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aH
	goto J
ax:
	du = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if du == 0 {
		goto ah
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dv == 0 {
		goto ai
	}
	bj = w + 4
	if bj != 3 {
		v = v + 16
		w = bj
		goto aw
	}
	goto i
al:
	dA = m.Env.PyObject_GetItem(m, k, bl)
	a = m.M
	x = dA
	goto am
k:
	cV = m.G1
	Fn393(m, cV+43358, az, cV+1936)
	a = m.M
	t = ax
	j = 0
	u = ay
	goto x
c:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		ax = l
		ay = n
		az = o
		goto k
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		ax = l
		ay = n
		az = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ax = l
	ay = n
	az = o
	goto k
l:
	if af == 0 {
		ax = ac
		ay = ad
		az = ae
		goto k
	}
	l = ac
	n = ad
	o = ae
	p = af
	goto c
M:
	cR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cR {
		ac = as
		ad = at
		ae = av
		af = aw
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cS
	if cS != 0 {
		ac = as
		ad = at
		ae = av
		af = aw
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ac = as
	ad = at
	ae = av
	af = aw
	goto l
N:
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cP {
		goto O
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cQ
	if cQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
O:
	if a5 == 0 {
		ac = a3
		ad = a4
		ae = a6
		af = a7
		goto l
	}
	as = a3
	at = a4
	au = a5
	av = a6
	aw = a7
	goto M
e:
	a3 = X
	ar = Y
	a4 = Z
	a5 = aa
	a6 = ab
	a7 = 0
	goto N
P:
	cO = 0
	as = 0
	at = cO
	au = s
	av = 6354
	aw = cO
	goto M
m:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cJ
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e0
	aq = 6367
	e1 = m.G25
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	W = Fn404(m, e2, c+100, -2147483647)
	a = m.M
	if W == cJ {
		e = b
		f = d
		g = aq
		goto a
	}
	cK = 0
	Fn406(m, W, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cL {
		e = b
		f = d
		g = aq
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cM
	if cM != 0 {
		e = b
		f = d
		g = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	e = b
	f = d
	g = aq
	goto a
Q:
	l = b
	n = d
	o = 6365
	p = cI
	goto c
R:
	eU = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eU
	eV = m.G1
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, eV+67404, c+16)
	a = m.M
	cI = i
	goto Q
S:
	eP = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	eQ = m.G1
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, eQ+67404, c)
	a = m.M
	e = b
	f = d
	g = 6365
	goto a
b:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		t = b
		j = h
		u = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cH + 1
	t = b
	j = h
	u = d
	goto x
n:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	h = ao
	goto b
o:
	aY = m.Env.PyObject_Size(m, d)
	a = m.M
	if aY != -1 {
		goto aE
	}
	e = b
	f = d
	g = 6364
	goto a
D:
	ey = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[17])))
	if b == cb {
		goto o
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eA = m.G17
	if ez != eA {
		goto aF
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eB != 1 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = Q & 32
	cc = int32(uint32(Q)>>2) & 7
	if cc == 1 {
		goto aG
	}
	if cc != 2 {
		goto aH
	}
	if aX == 0 {
		goto aI
	}
	if Q&64 != 0 {
		goto aJ
	}
	cd = 28
aK:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(b+cd))))
	R = eC
p:
	if R == 94 {
		goto o
	}
	goto m
q:
	b8 = 0
	D = Fn595(m, I, d, b8)
	a = m.M
	if D != 0 {
		goto aL
	}
	e = b
	f = d
	g = 6362
	goto a
E:
	el = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[18])))
	if b == b1 {
		goto q
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	en = m.G17
	if em != en {
		goto aM
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eo != 1 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aW = O & 32
	b2 = int32(uint32(O)>>2) & 7
	if b2 == 1 {
		goto aN
	}
	if b2 != 2 {
		goto aO
	}
	if aW == 0 {
		goto aP
	}
	if O&64 != 0 {
		goto aQ
	}
	b3 = 28
aR:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(b+b3))))
	P = ep
r:
	if P == 61 {
		goto q
	}
	goto D
s:
	C = Fn595(m, d, I, 0)
	a = m.M
	if C != 0 {
		goto aS
	}
	e = b
	f = d
	g = 6360
	goto a
F:
	d8 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[19])))
	if b == bS {
		goto s
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ea = m.G17
	if d9 != ea {
		goto aT
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eb != 1 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = L & 32
	bT = int32(uint32(L)>>2) & 7
	if bT == 1 {
		goto aU
	}
	if bT != 2 {
		goto aV
	}
	if aV == 0 {
		goto aW
	}
	if L&64 != 0 {
		goto aX
	}
	bU = 28
aY:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(b+bU))))
	N = ec
t:
	if N == 62 {
		goto s
	}
	goto E
an:
	bR = m.G1
	Fn393(m, bR+43358, 6352, bR+1936)
	a = m.M
	q = 0
	goto j
ap:
	dF = m.Env.PyObject_GetItem(m, k, bn)
	a = m.M
	r = dF
	goto aq
aZ:
	aT = 0
	y = m.Env.PyLong_FromSsize_t(m, bp)
	a = m.M
	if y == aT {
		e = aT
		f = aT
		g = bo
		goto a
	}
	bs = 0
	s = Fn631(m, x, y, bs)
	a = m.M
	if s != 0 {
		goto a0
	}
	bt = 0
	X = bs
	Y = y
	Z = bt
	aa = bt
	ab = 6354
	goto e
ar:
	bo = 6354
	bp = m.Env.PyObject_Size(m, I)
	a = m.M
	if bp != -1 {
		goto aZ
	}
	bq = bo
	goto as
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	bw = m.Env.PyObject_Size(m, H)
	a = m.M
	if bw == -1 {
		goto P
	}
	z = m.Env.PyLong_FromSsize_t(m, bw)
	a = m.M
	if z == 0 {
		goto P
	}
	bx = 0
	A = Fn631(m, s, z, bx)
	a = m.M
	if A == 0 {
		X = bx
		Y = z
		Z = 0
		aa = s
		ab = 6354
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto U
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto V
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	bC = 0
	d = Fn577(m, r, A, bC)
	a = m.M
	if d == 0 {
		l = bC
		n = 0
		o = 6354
		p = A
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto W
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dG = m.G9
	dH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[20])))
	if bF == dG {
		goto a1
	}
	dI = m.G28
	if bF != dI {
		goto a2
	}
a1:
	dJ = Fn787(m, k, bG)
	a = m.M
	b = dJ
a3:
	if b != 0 {
		goto a4
	}
	e = 0
	f = d
	g = 6356
	goto a
a2:
	dK = m.Env.PyObject_GetItem(m, k, bG)
	a = m.M
	b = dK
	goto a3
a4:
	dL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[21])))
	if b == bH {
		goto G
	}
	dM = m.G5
	if b == dM {
		goto a5
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dO = m.G17
	if dN != dO {
		goto a6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dP != 1 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = J & 32
	bI = int32(uint32(J)>>2) & 7
	if bI == 1 {
		goto a7
	}
	if bI != 2 {
		goto a8
	}
	if aU == 0 {
		goto a9
	}
	if J&64 != 0 {
		goto ba
	}
	bJ = 28
bb:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+bJ))))
	K = dQ
u:
	if K == 60 {
		goto G
	}
	goto F
a5:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[19])))
	d1 = m.G5
	if d0 == d1 {
		goto s
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[18])))
	d4 = m.G5
	if d3 == d4 {
		goto q
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[17])))
	d7 = m.G5
	if d6 != d7 {
		goto m
	}
	goto o
G:
	bO = 0
	B = Fn595(m, I, H, bO)
	a = m.M
	if B != 0 {
		goto bc
	}
	e = b
	f = d
	g = 6358
	goto a
a6:
	dY = m.Env.PyObject_RichCompare(m, b, bH, int32(2))
	a = m.M
	bN = Fn428(m, dY)
	a = m.M
	if 0 <= bN {
		goto bd
	}
	e = b
	f = d
	g = 6357
	goto a
a8:
	if aU == 0 {
		goto be
	}
	if J&64 != 0 {
		goto bf
	}
	bL = 28
bg:
	bM = b + bL
bh:
	dX = *(*int32)(unsafe.Add(a, uint32(bM)))
	K = dX
	goto u
a9:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	K = dV
	goto u
a7:
	if aU == 0 {
		goto bi
	}
	if J&64 != 0 {
		goto bj
	}
	bK = 28
bk:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b+bK))))
	K = dR
	goto u
ba:
	bJ = 20
	goto bb
bi:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	K = dT
	goto u
bj:
	bK = 20
	goto bk
be:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bM = dW
	goto bh
bf:
	bL = 20
	goto bg
bd:
	if bN == 0 {
		goto F
	}
	goto G
bc:
	ak = Fn595(m, B, d, 0)
	a = m.M
	if ak == 0 {
		X = b
		Y = B
		Z = d
		aa = bO
		ab = 6358
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		h = ak
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ == 0 {
		ao = ak
		ap = B
		goto n
	}
	h = ak
	goto b
aT:
	ek = m.Env.PyObject_RichCompare(m, b, bS, int32(2))
	a = m.M
	bY = Fn428(m, ek)
	a = m.M
	if 0 <= bY {
		goto bl
	}
	e = b
	f = d
	g = 6359
	goto a
aV:
	if aV == 0 {
		goto bm
	}
	if L&64 != 0 {
		goto bn
	}
	bW = 28
bo:
	bX = b + bW
bp:
	ej = *(*int32)(unsafe.Add(a, uint32(bX)))
	N = ej
	goto t
aW:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	N = eh
	goto t
aU:
	if aV == 0 {
		goto bq
	}
	if L&64 != 0 {
		goto br
	}
	bV = 28
bs:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b+bV))))
	N = ed
	goto t
aX:
	bU = 20
	goto aY
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	N = ef
	goto t
br:
	bV = 20
	goto bs
bm:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bX = ei
	goto bp
bn:
	bW = 20
	goto bo
bl:
	if bY == 0 {
		goto E
	}
	goto s
aS:
	al = Fn595(m, C, H, 0)
	a = m.M
	if al == 0 {
		l = b
		n = d
		o = 6360
		p = C
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		h = al
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 == 0 {
		ao = al
		ap = C
		goto n
	}
	h = al
	goto b
aM:
	ex = m.Env.PyObject_RichCompare(m, b, b1, int32(2))
	a = m.M
	b7 = Fn428(m, ex)
	a = m.M
	if 0 <= b7 {
		goto bt
	}
	e = b
	f = d
	g = 6361
	goto a
aO:
	if aW == 0 {
		goto bu
	}
	if O&64 != 0 {
		goto bv
	}
	b5 = 28
bw:
	b6 = b + b5
bx:
	ew = *(*int32)(unsafe.Add(a, uint32(b6)))
	P = ew
	goto r
aP:
	et = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	P = eu
	goto r
aN:
	if aW == 0 {
		goto by
	}
	if O&64 != 0 {
		goto bz
	}
	b4 = 28
bA:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b+b4))))
	P = eq
	goto r
aQ:
	b3 = 20
	goto aR
by:
	er = *(*int32)(unsafe.Add(a, uint32(b)+28))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	P = es
	goto r
bz:
	b4 = 20
	goto bA
bu:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b6 = ev
	goto bx
bv:
	b5 = 20
	goto bw
bt:
	if b7 == 0 {
		goto D
	}
	goto q
aL:
	am = Fn595(m, D, H, 0)
	a = m.M
	if am == 0 {
		X = b
		Y = D
		Z = d
		aa = b8
		ab = 6362
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		h = am
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca == 0 {
		ao = am
		ap = D
		goto n
	}
	h = am
	goto b
aF:
	eK = m.Env.PyObject_RichCompare(m, b, cb, int32(2))
	a = m.M
	ch = Fn428(m, eK)
	a = m.M
	if 0 <= ch {
		goto bB
	}
	e = b
	f = d
	g = 6363
	goto a
aH:
	if aX == 0 {
		goto bC
	}
	if Q&64 != 0 {
		goto bD
	}
	cf = 28
bE:
	cg = b + cf
bF:
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	R = eJ
	goto p
aI:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	R = eH
	goto p
aG:
	if aX == 0 {
		goto bG
	}
	if Q&64 != 0 {
		goto bH
	}
	ce = 28
bI:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b+ce))))
	R = eD
	goto p
aJ:
	cd = 20
	goto aK
bG:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	R = eF
	goto p
bH:
	ce = 20
	goto bI
bC:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cg = eI
	goto bF
bD:
	cf = 20
	goto bE
bB:
	if ch == 0 {
		goto m
	}
	goto o
aE:
	ci = base.I32_div_s(aY, int32(2))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cj)+56))
	if aZ == 0 {
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if eL == 0 {
		goto S
	}
	a0 = 6365
	ck = ci - base.B2i32(aY < ci<<1)
	S = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if S == 0 {
		e = b
		f = d
		g = a0
		goto a
	}
	cl = m.G5
	T = m.Env.PySlice_New(m, cl, S, cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	if T == 0 {
		e = b
		f = d
		g = a0
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	E = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	if E == 0 {
		e = b
		f = d
		g = a0
		goto a
	}
	cq = 0
	F = Fn595(m, E, I, cq)
	a = m.M
	if F == cq {
		cI = E
		goto Q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		goto Z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	ct = 0
	i = Fn595(m, F, H, ct)
	a = m.M
	if i == 0 {
		X = b
		Y = F
		Z = d
		aa = ct
		ab = 6365
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cu {
		goto aa
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cv
	if cv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if a1 == 0 {
		goto R
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if eN == 0 {
		goto R
	}
	a2 = 6365
	U = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if U == 0 {
		l = b
		n = d
		o = a2
		p = i
		goto c
	}
	cx = m.G5
	V = m.Env.PySlice_New(m, U, cx, cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto ab
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	if V == 0 {
		l = b
		n = d
		o = a2
		p = i
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	G = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	if G == 0 {
		l = b
		n = d
		o = a2
		p = i
		goto c
	}
	cC = 0
	an = Fn595(m, i, G, cC)
	a = m.M
	if an == 0 {
		a3 = b
		ar = G
		a4 = d
		a5 = cC
		a6 = 6365
		a7 = i
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cF {
		h = an
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cG
	if cG != 0 {
		h = an
		goto b
	}
	ao = an
	ap = G
	goto n
at:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		q = j
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		q = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = j
	goto j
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
	fE = *(*int64)(unsafe.Add(a, uint32(dA)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 29499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 98896
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, Z+98279, b)
	a = m.M
c:
	dy = m.G1
	Fn1375(m, dy+29485, 1122, dy+2201)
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
	Fn1375(m, dn+29485, k, dn+2201)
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
	bl = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[25])))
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
	bk = Fn1378(m, ax)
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
	dG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[23])))
	ax = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[24])))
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
	dC = Fn1500(m, l3, l1+l2<<2, b+64, aw, b+60, l2, au, dB+29499, aw)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 29499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 98896
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, X+98279, b+32)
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
	dS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[23])))
	ay = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[24])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[26])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[23])))
	az = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[27])))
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
	bu = Fn1378(m, ay)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[28])))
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
	bW = Fn1378(m, az)
	a = m.M
	if bW == 0 {
		goto S
	}
	E = bW
	goto M
g:
	d7 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[29])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[30])))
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
	O = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[31])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[29])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[23])))
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[32])))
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
	R = Fn1367(m, Q, b8, b9)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[33])))
	cy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cy {
		r = aJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cy + 1
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[33])))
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
	b3 = Fn1378(m, aD)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[23])))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[34])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[35])))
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
	ci = Fn1378(m, aG)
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
	ct = Fn1367(m, T, cr, cs)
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
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[36])))
	fe = m.Env.PyObject_Format(m, c, fd)
	a = m.M
	e = fe
	goto h
aG:
	ff = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[28])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[37])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[36])))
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
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eK = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 38772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 24710
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, W+98279, b)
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
	Fn3792(m, du+38726, 516, du+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 38772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 24710
	eH = m.G10
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, at+98279, b+32)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[41])))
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
	Fn3792(m, c4+38726, F, c4+969)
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
	dD = Fn3958(m, l3, be, b+64, b+96, l2, V, dC+38772)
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
	dy = Fn3958(m, l3, be, b+64, b+96, l2, V, dx+38772)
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[42])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[43])))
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
	dZ = m.G77
	w = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = m.G76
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
	ei = m.G64
	y = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = m.G65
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
	Fn3792(m, cv+38726, 523, cv+969)
	a = m.M
	Fn3793(m, l, b+156, b+152, b+148)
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
	eu = m.G71
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = Fn3791(m, l, ev)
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
	Fn3792(m, cD+38726, 523, cD+969)
	a = m.M
	Fn3793(m, l, b+148, b+152, b+156)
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
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[44])))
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
	Fn3770(m, ez)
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
	Fn3770(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cO
	Fn3794(m, l, f, s, g)
	a = m.M
	goto f
bn:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn3987(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn3793(m, ak, b+144, b+140, b+136)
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
	Fn3794(m, ak, eB, eC, eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3838(m, ak, eE, eF, eG)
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
func Fn4031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eL = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 38978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 24710
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, W+98279, b)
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
	Fn3792(m, dv+38932, 611, dv+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 38978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 24710
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, at+98279, b+32)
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[41])))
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
	Fn3792(m, c5+38932, F, c5+969)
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
	dE = Fn3958(m, l3, be, b+64, b+96, l2, V, dD+38978)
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
	dz = Fn3958(m, l3, be, b+64, b+96, l2, V, dy+38978)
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
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[49])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[43])))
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
	d0 = m.G77
	w = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = m.G76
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
	ej = m.G64
	y = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = m.G65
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
	Fn3792(m, cw+38932, 616, cw+969)
	a = m.M
	Fn3793(m, l, b+156, b+152, b+148)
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
	ev = m.G71
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = Fn3791(m, l, ew)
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
	Fn3792(m, cE+38932, 616, cE+969)
	a = m.M
	Fn3793(m, l, b+148, b+152, b+156)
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
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[44])))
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
	Fn3770(m, eA)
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
	Fn3770(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cP
	Fn3794(m, l, f, s, g)
	a = m.M
	goto f
bn:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn3987(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn3793(m, ak, b+144, b+140, b+136)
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
	Fn3794(m, ak, eC, eD, eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3838(m, ak, eF, eG, eH)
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
func Fn4057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	ez = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, C+98279, b)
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
	Fn3792(m, cN+5941, 911, cN+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 24710
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, V+98279, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[52])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[53])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[54])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[55])))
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
	Fn3792(m, cC+5941, n, cC+969)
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
	cW = Fn3958(m, l3, as, b+56, b+72, l2, B, cV+6115)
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
	cR = Fn3958(m, l3, as, b+56, b+72, l2, B, cQ+6115)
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
	Fn3793(m, u, b+92, b+88, b+84)
	a = m.M
	dT = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[55])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[56])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[55])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[53])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[57])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[59])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[58])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[56])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[55])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[53])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[57])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[58])))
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[59])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[58])))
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
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c0, b, aL, c1, O, aM, am, aN, an, aO, ao, c2, c3, ap, aP, aq int32
	var aQ, P, c4, c5, c6, ar, c7, c8, aR, as, at, aS, c9, aT, aU, au int32
	var v, w, da, db, dc, dd, aV, n, c, B, aW, aX, aY, de, av, df int32
	var C, aZ, a0, dg, dh, di, dj, dk, a1, a2, i, dl, a3, dm, a4, dn int32
	var do, g, dp, a5, a6, dq, dr, Q, R, a7, a8, a9, ba, D, x, bb int32
	var bc, bd, y, be, bf, bg, bh, bi, ds, bj, bk, bl, E, dt, aw, p int32
	var du, bm, ax, bn, ay, bo, dv, q, d, e, bp, bq, dw, dx, z, br int32
	var bs, dy, bt, bu, bv, bw, dz, dA, F, bx, by, dB, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, az, dC, bI, dD, S, T, r, o, dE, bJ, dF int32
	var dG, dH, dI, dJ, aA, dK, bK, bL, aB, dL, bM, aC, bN, dM, dN, aD int32
	var dO, f, bO, bP, dP, dQ, U, bQ, bR, bS, bT, bU, bV, V, bW, bX int32
	var bY, bZ, W, b0, b1, b2, X, b3, b4, b5, b6, b7, b8, G, b9, j int32
	var aE, dR, ca, cb, aF, cc, H, cd, aG, ce, I, J, cf, cg, ch, ci int32
	var Y, cj, ck, cl, cm, cn, co, A, Z, aa, dS, dT, ab, cp, cq, cr int32
	var cs, ct, cu, aH, dU, k, l, cv, ac, cw, cx, cy, cz, K, cA, cB int32
	var h, s, t, ad, cC, cD, ae, cE, cF, cG, cH, af, cI, cJ, dV, dW int32
	var dX, cK, dY, cL, cM, cN, cO, aI, cP, aJ, ag, aK, cQ, u, ah, cR int32
	var cS, ai, cT, cU, L, aj, dZ, d0, d1, ak, cV, cW, al, cX, cY, cZ int32
	var N int32
	var d2 int64
	_, _, _ = c6, dT, d1
	c0 = m.G0
	b = c0 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aL = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	d2 = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d2
	if l3 == 0 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto H
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto I
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 36754
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 24710
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, P+98279, b)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cZ = m.G1
	Fn4709(m, cZ+36735, 368, cZ+1425)
	a = m.M
	N = 0
g:
	m.G0 = b + 112
	return N
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		goto f
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 36754
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 24710
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aj+98279, b+32)
	a = m.M
	goto e
ah:
	L = v + 2
	goto c
ai:
	L = v + 3
	goto c
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
aj:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[62])))
	av = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[63])))
	df = *(*int32)(unsafe.Add(a, uint32(av)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, de, av, df)
	a = m.M
	if C == aX {
		goto ak
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		i = C
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
	i = C
J:
	dl = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[64])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a4 == 0 {
		goto al
	}
	dn = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, i, a3)
	a = m.M
	g = dn
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	dp = m.G1
	if g != 0 {
		goto an
	}
	h = i
	s = 369
	t = dp + 1425
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		goto o
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cJ
	if cJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	dV = m.G1
	Fn4709(m, dV+36735, s, t)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = dW
	ag = 0
	aK = c
ao:
	if 1073741823 < aJ {
		u = ag
		goto p
	}
	cQ = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cQ
	if cQ != 0 {
		u = ag
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	u = ag
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cR {
		goto q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS
	if cS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		N = u
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cT {
		N = u
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU
	if cU != 0 {
		N = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	N = u
	goto g
K:
	aR = (2 - l2) & 3
	if aR == 0 {
		au = l2
		goto ap
	}
	as = l2
	at = b + 64 + l2<<2
	aS = aR
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c9 == 0 {
		L = as
		goto c
	}
	aT = as + 1
	aU = aS + -1
	if aU != 0 {
		as = aT
		at = at + 4
		aS = aU
		goto aq
	}
	au = aT
ap:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = au
	w = b + 64 + au<<2
ar:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if da == 0 {
		L = v
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if db != 0 {
		goto as
	}
	L = v + 1
	goto c
ae:
	ar = 0
	c7 = m.G1
	c8 = Fn4877(m, l3, aM, b+72, ar, b+64, l2, O, c7+36754, ar)
	a = m.M
	if c8 < ar {
		goto e
	}
	goto K
H:
	if l2 != 2 {
		goto ag
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	goto h
I:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = 0
	c2 = m.G1
	c3 = Fn4877(m, l3, aM, b+72, ao, b+64, l2, O, c2+36754, ao)
	a = m.M
	if c3 < ao {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto K
af:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto I
as:
	dc = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dc == 0 {
		goto ah
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dd == 0 {
		goto ai
	}
	aV = v + 4
	if aV != 2 {
		v = aV
		w = w + 16
		goto ar
	}
	goto h
a:
	dX = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < cK {
		goto ax
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = cK + 1
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		u = cN
		goto p
	}
	aI = m.G5
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cP
	aJ = cP
	ag = aI
	aK = aI
	goto ao
M:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
ak:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto N
	}
	dg = m.G1
	dh = m.G11
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a0, di)
	a = m.M
	if dj != 0 {
		goto ay
	}
	a2 = dg + 1425
az:
	h = 0
	s = 369
	t = a2
	goto b
N:
	dk = m.G1
	a1 = Fn4712(m, av)
	a = m.M
	if a1 != 0 {
		i = a1
		goto J
	}
	a2 = dk + 1425
	goto az
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
al:
	do = m.Env.PyObject_GetAttr(m, i, a3)
	a = m.M
	g = do
	goto am
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto O
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dr = m.G43
	if dq == dr {
		goto aA
	}
	D = g
	x = 0
	bb = b + 76
	bc = -2147483646
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	bd = 0
	y = Fn4697(m, D, bb, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if x == bd {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto P
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ds = m.G1
	if y != 0 {
		goto aC
	}
	h = bg
	s = 369
	t = ds + 1425
	goto b
aA:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7 + 1
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a8 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto Q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	D = R
	x = Q
	bb = b + 72
	bc = 3
	goto aB
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if y != 0 {
		goto aF
	}
	bl = 369
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aw = dt
aH:
	p = *(*int32)(unsafe.Add(a, uint32(aw)))
	if p == 0 {
		goto aI
	}
	du = m.G5
	if p != du {
		goto aJ
	}
aI:
	bm = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bm != 0 {
		aw = bm
		goto aH
	}
	ax = 0
	q = ax
	d = ax
	e = ax
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bp + 1
aL:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	z = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	dy = m.G1
	if z == 0 {
		goto aM
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto T
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aN:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	F = m.Env.PyObject_VectorcallMethod(m, dA, b+72, int32(-2147483647), bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto U
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dB = m.G1
	if F != 0 {
		goto aO
	}
	k = 382
	l = dB + 1425
d:
	cv = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = q
	if ac == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto t
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	K = 0
	if e == K {
		h = K
		s = k
		t = l
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		h = K
		s = k
		t = l
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		h = K
		s = k
		t = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = K
	s = k
	t = l
	goto b
aF:
	bl = 0
	goto aG
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo + 1
aQ:
	dv = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	d = ay
	e = dv
	goto aK
aM:
	bH = 371
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	dC = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(E)+88))
	dD = m.G71
	if bI != 0 {
		goto aR
	}
	k = bH
	l = dC + 1425
	goto d
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto V
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if d == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if q == 0 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if e == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto a
	}
	goto M
aR:
	if z != 0 {
		goto aS
	}
	S = 371
aT:
	if z != 0 {
		goto aU
	}
	T = dy + 1425
aV:
	r = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	o = *(*int32)(unsafe.Add(a, uint32(dD)))
	if r == o {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if bJ&67108864 == 0 {
		goto aW
	}
	dF = Fn4717(m, r, o)
	a = m.M
	aD = dF
W:
	if aD != 0 {
		goto i
	}
	k = S
	l = T
	goto d
aS:
	S = bl
	goto aT
aU:
	T = 0
	goto aV
i:
	dO = m.G1
	Fn4709(m, dO+36735, S, T)
	a = m.M
	Fn4888(m, E, b+108, b+100, b+104)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bO + 1
aX:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	U = m.Env.PyObject_VectorcallMethod(m, dQ, b+72, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto X
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if U == 0 {
		goto aZ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto Y
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto Z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W == 0 {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	X = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = q
	if X == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 == 0 {
		goto M
	}
	goto a
aW:
	dG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	if -1 < dH {
		goto j
	}
	if -1 < bJ {
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if dI&1073741824 == 0 {
		goto j
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if dJ&64 == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if aA == 0 {
		goto a0
	}
	dK = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if 1 <= bK {
		goto a1
	}
	k = bH
	l = dK + 1425
	goto d
j:
	dN = m.Env.PyErr_GivenExceptionMatches(m, r, o)
	a = m.M
	aD = dN
	goto W
a0:
	aC = r
a2:
	if aC == 0 {
		goto a3
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bN == o {
		goto i
	}
	aC = bN
	goto a2
a1:
	bL = bK
	aB = aA + 16
a4:
	dL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dL == o {
		goto i
	}
	bM = bL + -1
	if bM != 0 {
		bL = bM
		aB = aB + 4
		goto a4
	}
	k = S
	l = T
	goto d
a3:
	dM = m.G14
	aD = base.B2i32(o == dM)
	goto W
aZ:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+92))
	j = *(*int32)(unsafe.Add(a, uint32(b9)))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b9))) = aE
	if j == aE {
		goto a5
	}
	dR = m.G5
	if j != dR {
		goto a6
	}
a5:
	if j == 0 {
		goto A
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto A
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	ce = 0
	I = ce
	J = ce
	cf = aE
a7:
	Fn4888(m, G, b+96, b+92, b+88)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cf
	if Y == 0 {
		goto B
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if J == 0 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if I == 0 {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto ac
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if dS == A {
		goto ac
	}
	dT = m.Env.PyException_SetTraceback(m, aa, A)
	a = m.M
ac:
	ab = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = aa
	if ab == 0 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto E
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if Z == 0 {
		goto F
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto F
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	if A == 0 {
		goto G
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto G
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	dU = m.G1
	k = 374
	l = dU + 1425
	goto d
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cc + 1
a8:
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if H != 0 {
		goto a9
	}
	aG = 0
ad:
	I = aG
	J = aF
	cf = j
	goto a7
a9:
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cd {
		aG = H
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cd + 1
	aG = H
	goto ad
}
func Fn4971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, dB, b, p, a0, F, dC, at, t, dD, a1, au, a2, av, a3, dE int32
	var G, j, k, a4, dF, aw, dG, P, a5, a6, dH, dI, dJ, a7, ax, q int32
	var dK, a8, dL, a9, dM, dN, ay, ba, bb, bc, bd, dO, az, dP, Q, be int32
	var bf, dQ, dR, dS, bg, i, dT, bh, dU, dV, dW, dX, bi, dY, dZ, d0 int32
	var d1, d2, aA, aB, bj, bk, bl, bm, bn, H, u, bo, d3, d4, d5, v int32
	var bp, d6, bq, br, bs, bt, bu, bv, I, bw, bx, by, d7, bz, d8, d9 int32
	var ea, w, eb, ec, J, R, bA, bB, aC, aD, bC, bD, X, r, x, Y int32
	var ed, bE, S, bF, bG, bH, bI, bJ, bK, bL, Z, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, aa, bY, y, z, A, ab, bZ, b0, b1 int32
	var b2, b3, b4, ac, b5, b6, b7, b8, b9, ca, cb, cc, ee, c, ef, B int32
	var eg, g, eh, ei, ej, T, aE, aF, cd, ce, aG, aH, cf, aI, ek, aJ int32
	var cg, el, ch, aK, ci, aL, aM, cj, ck, aN, cl, em, d, ad, en, eo int32
	var cm, cn, co, K, ae, af, ep, eq, ag, cp, cq, cr, cs, ct, cu, aO int32
	var cv, er, ah, C, s, es, cw, et, eu, ev, ew, ex, aP, cx, aQ, cy int32
	var ey, cz, aR, cA, ez, eA, aS, cB, l, cC, D, cD, eB, eC, eD, eE int32
	var cE, cF, eF, eG, e, cG, cH, eH, eI, eJ, eK, eL, cI, cJ, cK, cL int32
	var E, cM, eM, eN, eO, eP, cN, eQ, eR, ai, cO, cP, eS, cQ, cR, cS int32
	var aj, eT, L, eU, ak, cT, cU, cV, cW, cX, cY, aT, eV, aU, aV, cZ int32
	var c0, f, h, c1, n, aW, eW, c2, c3, aX, c4, U, c5, aY, c6, V int32
	var W, c7, c8, c9, da, al, db, dc, dd, de, df, dg, N, am, an, eX int32
	var eY, ao, dh, di, dj, dk, dl, dm, o, dn, ap, do, dp, dq, dr, ds int32
	var dt, aq, du, dv, ar, dw, dx, as, dy, dz, dA, aZ int32
	_, _, _, _, _, _, _, _ = dW, d0, ea, eq, eD, eO, eU, eY
	O = 0
	dB = m.G0
	b = dB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 80
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(F)+92))
	at = dC
ai:
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	if t == 0 {
		goto aj
	}
	dD = m.G5
	if t != dD {
		goto ak
	}
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if a1 != 0 {
		at = a1
		goto ai
	}
	au = 0
	G = au
	j = au
	k = au
al:
	a4 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[62])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[63])))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aw, dG)
	a = m.M
	if P == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a5 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	q = P
ao:
	dK = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[67])))
	dL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if a9 == 0 {
		goto ap
	}
	dM = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, q, a8)
	a = m.M
	ay = dM
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if ay == 0 {
		aa = q
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto O
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[62])))
	az = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[68])))
	dP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dO, az, dP)
	a = m.M
	if Q == bc {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < be {
		i = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = be + 1
	i = Q
P:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dT != 0 {
		goto as
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 39174
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, bh+63452, b+32)
	a = m.M
at:
	bX = 0
	y = bX
	z = i
	A = bX
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0
	if b0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	if y == b1 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == b4 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	if A == b7 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if cc != 0 {
		goto au
	}
	c = 0
av:
	ef = m.G64
	B = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = m.G65
	if c == B {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(eg)))
	if c == g {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+84))
	if -1 < ei {
		goto Q
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ej&64 == 0 {
		goto Q
	}
	if B == 0 {
		goto aw
	}
	T = 1
	if c == B {
		d = T
		goto a
	}
	if c == g {
		d = T
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aE != 0 {
		goto ax
	}
	aF = c
ay:
	if aF == 0 {
		goto az
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if cd != B {
		aF = cd
		goto ay
	}
	d = T
a:
	ad = d
n:
	cm = ad
aA:
	if cm == 0 {
		goto aB
	}
m:
	cn = m.G1
	Fn4709(m, cn+50356, 1030, cn+1425)
	a = m.M
	Fn4888(m, F, b+108, b+100, b+104)
	a = m.M
	co = m.Env.PyThreadState_Get(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto R
	}
	ep = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if ep == K {
		goto R
	}
	eq = m.Env.PyException_SetTraceback(m, af, K)
	a = m.M
R:
	ag = *(*int32)(unsafe.Add(a, uint32(co)+88))
	*(*int32)(unsafe.Add(a, uint32(co)+88)) = af
	if ag == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if K == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	o = 1032
b:
	dn = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = G
	if ap == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto t
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	dA = m.G1
	Fn4709(m, dA+50356, o, dA+1425)
	a = m.M
	aZ = 0
S:
	m.G0 = b + 112
	return aZ
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a2 + 1
aC:
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aD:
	dE = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	G = t
	j = av
	k = dE
	goto al
d:
	bY = 0
	y = aa
	z = bY
	A = bY
	goto g
x:
	aa = 0
	goto d
am:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto T
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, a6, dI)
	a = m.M
	if dJ != 0 {
		goto aE
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	aa = a7
	goto d
T:
	ax = Fn4712(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	if ax == 0 {
		goto x
	}
	q = ax
	goto ao
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
ap:
	dN = m.Env.PyObject_GetAttr(m, q, a8)
	a = m.M
	ay = dN
	goto aq
ar:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aF
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bf, dR)
	a = m.M
	if dS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bg = Fn4712(m, az)
	a = m.M
	if bg == 0 {
		goto x
	}
	i = bg
	goto P
as:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if dX == 0 {
		bi = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi + 37479
		dY = m.G15
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		d0 = m.Env.PyErr_Format(m, dZ, bi+63452, b+48)
		a = m.M
		goto at
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d2 = m.G43
	if d1 == d2 {
		goto aG
	}
	bn = a0
	H = i
	u = 0
	bo = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	d5 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[69])))
	if v == 0 {
		bx = H
		by = u
		goto aI
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bp + 1
aJ:
	d6 = m.Env.PyObject_Vectorcall(m, H, bn, bo, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d6
	if u == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto U
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto V
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I != 0 {
		goto aK
	}
	bw = 0
	bx = bw
	by = bw
aI:
	y = 0
	z = bx
	A = by
	goto g
aG:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bj + 1
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bk {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bk + 1
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto W
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	bn = b + 76
	H = aA
	u = aB
	bo = 2
	goto aH
aK:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d7 == 0 {
		bz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz + 61994
		d8 = m.G15
		d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
		ea = m.Env.PyErr_Format(m, d9, bz+63452, b+64)
		a = m.M
		aa = I
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ec = m.G43
	if eb == ec {
		goto aN
	}
	X = a0
	r = 0
	x = w
	Y = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	ed = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ed
	bE = 0
	S = Fn4697(m, x, X, Y, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	if r == bE {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto X
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto Y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if S == Z {
		y = bJ
		z = Z
		A = Z
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if j == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if G == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		aZ = bU
		goto S
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	aZ = bW
	goto S
aN:
	J = *(*int32)(unsafe.Add(a, uint32(w)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bB + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	aC = 3
	aD = b + 76
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		X = aD
		r = R
		x = J
		Y = aC
		goto z
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		X = aD
		r = R
		x = J
		Y = aC
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	X = aD
	r = R
	x = J
	Y = aC
	goto z
au:
	ee = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	c = ee
	goto av
aB:
	cv = *(*int32)(unsafe.Add(a, uint32(F)+88))
	er = m.G71
	ah = 1030
	if cv == 0 {
		o = ah
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	s = *(*int32)(unsafe.Add(a, uint32(er)))
	if C == s {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(es)+84))
	if cw&67108864 == 0 {
		goto aQ
	}
	et = Fn4717(m, C, s)
	a = m.M
	aS = et
aa:
	if aS == 0 {
		o = ah
		goto b
	}
E:
	cB = m.G1
	Fn4709(m, cB+50356, 1030, cB+1425)
	a = m.M
	Fn4888(m, F, b+104, b+100, b+108)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cC + 1
aR:
	D = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if D != 0 {
		goto aS
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD + 61994
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cD+63452, b)
	a = m.M
	eE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = eE
	h = 1034
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	n = *(*int32)(unsafe.Add(a, uint32(c1)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c1))) = aW
	if n == aW {
		goto aT
	}
	eW = m.G5
	if n != eW {
		goto aU
	}
aT:
	if n == 0 {
		goto F
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	c6 = 0
	V = c6
	W = c6
	c7 = aW
aV:
	Fn4888(m, f, b+96, b+92, b+88)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(f)+92))
	al = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = c7
	if al == 0 {
		goto G
	}
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	if V == 0 {
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	if W == 0 {
		goto I
	}
	df = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dg
	if dg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		goto ac
	}
	eX = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if eX == N {
		goto ac
	}
	eY = m.Env.PyException_SetTraceback(m, an, N)
	a = m.M
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = an
	if ao == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dj {
		goto K
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dk
	if dk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	if N == 0 {
		o = h
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		o = h
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		o = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	o = h
	goto b
Q:
	en = m.Env.PyErr_GivenExceptionMatches(m, c, B)
	a = m.M
	if en != 0 {
		goto m
	}
	eo = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	cm = eo
	goto aA
aw:
	ch = 1
	if c == g {
		d = ch
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aK == 0 {
		goto aW
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if 1 <= ci {
		goto aX
	}
	ad = 0
	goto n
az:
	ek = m.G14
	if B == ek {
		d = T
		goto a
	}
	aJ = c
aY:
	if aJ == 0 {
		goto aZ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if cg != g {
		aJ = cg
		goto aY
	}
	d = T
	goto a
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if !(1 <= ce) {
		ad = 0
		goto n
	}
	aG = aE + 16
	aH = ce + -1
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = base.B2i32(cf == B) | base.B2i32(cf == g)
	if aI != 0 {
		d = aI
		goto a
	}
	if aH != 0 {
		aG = aG + 4
		aH = aH + -1
		goto a0
	}
	d = aI
	goto a
aZ:
	el = m.G14
	ad = base.B2i32(g == el)
	goto n
aW:
	aN = c
a1:
	if aN == 0 {
		goto a2
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aN)+128))
	if cl != g {
		aN = cl
		goto a1
	}
	d = ch
	goto a
aX:
	aL = aK + 16
	aM = ci + -1
a3:
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	ck = base.B2i32(cj == g)
	if cj == g {
		d = ck
		goto a
	}
	if aM != 0 {
		aL = aL + 4
		aM = aM + -1
		goto a3
	}
	d = ck
	goto a
a2:
	em = m.G14
	d = base.B2i32(g == em)
	goto a
aQ:
	eu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < ev {
		goto e
	}
	if -1 < cw {
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if ew&1073741824 == 0 {
		goto e
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if ex&64 == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aP == 0 {
		goto a4
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if cx < 1 {
		o = ah
		goto b
	}
	aQ = aP + 16
	cy = cx
a5:
	ey = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ey == s {
		goto E
	}
	cz = cy + -1
	if cz == 0 {
		o = ah
		goto b
	}
	aQ = aQ + 4
	cy = cz
	goto a5
e:
	eA = m.Env.PyErr_GivenExceptionMatches(m, C, s)
	a = m.M
	aS = eA
	goto aa
a4:
	aR = C
a6:
	if aR == 0 {
		goto a7
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aR)+128))
	if cA != s {
		aR = cA
		goto a6
	}
	goto E
a7:
	ez = m.G14
	aS = base.B2i32(s == ez)
	goto aa
aS:
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cE + 1
a8:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	e = m.Env.PyObject_VectorcallMethod(m, eG, b+76, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	if e == 0 {
		eH = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = eH
		h = 1034
		goto c
	}
	eI = m.G31
	if e == eI {
		goto ae
	}
	eJ = m.G30
	if e == eJ {
		goto ae
	}
	eK = m.G5
	if e != eK {
		goto a9
	}
ae:
	eL = m.G31
	cJ = base.B2i32(e == eL)
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	if cJ == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if E != 0 {
		goto bb
	}
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM + 61994
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, cM+63452, b+16)
	a = m.M
	eP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = eP
	h = 1035
	goto c
bc:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = 1034
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		f = aU
		h = aV
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	if c0 != 0 {
		f = aU
		h = aV
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aU
	h = aV
	goto c
a9:
	cI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cI < 0 {
		goto bc
	}
	cJ = cI
	goto ba
f:
	cS = m.Env.PyThreadState_Get(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eT == L {
		goto bd
	}
	eU = m.Env.PyException_SetTraceback(m, l, L)
	a = m.M
bd:
	ak = *(*int32)(unsafe.Add(a, uint32(cS)+88))
	*(*int32)(unsafe.Add(a, uint32(cS)+88)) = l
	if ak == 0 {
		goto L
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU
	if cU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if aj == 0 {
		goto M
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	eV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = eV
	h = 1036
	goto c
bb:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cN + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ai = m.Env.PyObject_VectorcallMethod(m, eR, b+76, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto ag
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	if ai == 0 {
		eS = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = eS
		h = 1035
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
aU:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c4 + 1
bf:
	U = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if U != 0 {
		goto bg
	}
	aY = 0
ah:
	V = aX
	W = aY
	c7 = n
	goto aV
bg:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c5 {
		aY = U
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c5 + 1
	aY = U
	goto ah
}
func Fn5798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, b, K, dj, ah, ai, aH, aj, aI, ak, aJ, dk, dl, aK, dm, aL int32
	var dn, aM, al, aN, do, aO, dp, aP, am, aQ, dq, aR, dr, aS, an, aT int32
	var ds, L, aU, ao, aV, dt, aW, du, aX, ap, dv, N, dw, dx, dy, O int32
	var aY, aZ, aq, P, a0, a1, Q, a2, ar, as, at, a3, dz, a4, dA, a5 int32
	var a6, dB, a7, dC, a8, a9, dD, ba, dE, dF, dG, R, bb, dH, bc, dI int32
	var bd, dJ, g, s, au, av, aw, l, be, bf, bg, dK, ax, dL, x, bh int32
	var u, dM, bi, bj, bk, dN, dO, dP, S, bl, bm, T, bn, bo, U, bp int32
	var bq, V, br, bs, W, bt, bu, bv, bw, dQ, dR, dS, bx, n, dT, dU int32
	var ay, az, by, bz, bA, bB, bC, y, v, bD, f, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, dV, aA, dW, z, bM, bN, dX, dY, dZ, bO, o, d0, d1 int32
	var aB, aC, bP, bQ, bR, bS, A, w, bT, bU, B, bV, bW, bX, bY, bZ int32
	var b0, b1, d2, b2, d3, d4, d5, d6, C, b3, d7, d8, b4, D, b5, d9 int32
	var b6, ea, b7, b8, eb, ec, b9, ca, cb, cc, cd, ce, cf, h, i, ed int32
	var ee, ef, eg, cg, ch, ci, cj, eh, ei, ck, cl, cm, cn, co, j, cp int32
	var ej, aD, ek, E, cq, cr, el, em, en, cs, p, eo, ct, ep, cu, eq int32
	var er, q, cv, cw, es, et, aE, aF, cx, cy, cz, cA, cB, k, r, cC int32
	var eu, t, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, X, F, G, H, cS, Y, cT, cU, cV, cW, cX, cY, cZ, c0, c int32
	var d, e, c1, Z, I, aa, c2, c3, c4, c5, ab, c6, c7, ac, c8, c9 int32
	var ad, da, db, ae, dc, dd, af, de, df, ag, dg, dh, J int32
	var aG, ev, ew, ex int64
	_, _, _ = dy, dM, dP
	di = m.G0
	b = di - 128
	m.G0 = b
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	K = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	ev = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	if l3 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto d
	}
	if ah == 0 {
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
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 68885
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ah
	}
	bi = u + 5792
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	if l2 < 1 {
		goto aj
	}
	bj = 3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	if l2 < 1 {
		goto al
	}
	bk = u + 24710
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, u+98279, b)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	bv = m.G1
	Fn5725(m, bv+68878, 235, bv+2436)
	a = m.M
	J = 0
c:
	m.G0 = b + 128
	return J
z:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto A
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto j
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto m
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto n
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		J = I
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		J = I
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		J = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	J = I
	goto c
a:
	c1 = m.G1
	Fn5725(m, c1+68878, d, c1+2436)
	a = m.M
	Z = c
	I = 0
	aa = e
	goto z
o:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dU = m.G43
	if dT == dU {
		goto an
	}
	bC = b + 68
	y = n
	v = 0
	bD = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	f = Fn5724(m, y, bC, bD)
	a = m.M
	if v == 0 {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if f != 0 {
		goto ap
	}
	c = l
	d = 237
	e = g
	goto a
aq:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto D
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bw, dR)
	a = m.M
	if dS != 0 {
		goto ar
	}
	c = l
	d = 237
	e = g
	goto a
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
as:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + 1
at:
	bg = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[77])))
	ax = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[78])))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ax, dL)
	a = m.M
	if x == 0 {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		n = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bh + 1
	n = x
	goto o
v:
	aq = 0
	switch l2 + -1 {
	case 0:
		ar = aq
		as = aq
		goto E
	case 1:
		a1 = aq
		goto F
	case 2:
		goto au
	default:
		goto ag
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
w:
	dk = m.G1
	dl = Fn5771(m, l3, l1+l2<<2, b+64, b+96, l2, ah, dk+68885)
	a = m.M
	if dl < 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK != 0 {
		al = aK
		goto av
	}
	dm = m.G30
	aL = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aL {
		goto aw
	}
	dn = m.G30
	*(*int32)(unsafe.Add(a, uint32(dn))) = aL + 1
aw:
	aM = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	al = aM
av:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN != 0 {
		am = aN
		goto ax
	}
	do = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aO {
		goto ay
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = aO + 1
ay:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	am = aP
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ != 0 {
		an = aQ
		goto az
	}
	dq = m.G31
	aR = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aR {
		goto aA
	}
	dr = m.G31
	*(*int32)(unsafe.Add(a, uint32(dr))) = aR + 1
aA:
	aS = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	an = aS
az:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aT != 0 {
		ao = aT
		goto aB
	}
	ds = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[76])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ao = L
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		ap = aV
		goto aD
	}
	dt = m.G30
	aW = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < aW {
		goto aE
	}
	du = m.G30
	*(*int32)(unsafe.Add(a, uint32(du))) = aW + 1
aE:
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ap = aX
aD:
	if l2 != 0 {
		g = am
		s = al
		au = an
		av = ao
		aw = ap
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dv != 0 {
		g = am
		s = al
		au = an
		av = ao
		aw = ap
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 68885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 98896
	dw = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, N+98279, b+32)
	a = m.M
	goto d
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto x
af:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto y
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	if as != 0 {
		a6 = as
		goto aJ
	}
	dz = m.G30
	a4 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < a4 {
		goto aK
	}
	dA = m.G30
	*(*int32)(unsafe.Add(a, uint32(dA))) = a4 + 1
aK:
	a5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = a5
aJ:
	if ar != 0 {
		a9 = ar
		goto aL
	}
	dB = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < a7 {
		goto aM
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = a7 + 1
aM:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = a8
aL:
	dD = m.G31
	ba = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ba {
		goto aN
	}
	dE = m.G31
	*(*int32)(unsafe.Add(a, uint32(dE))) = ba + 1
aN:
	dF = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dF
	dG = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[76])))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	dH = m.G30
	bc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bc {
		goto aP
	}
	dI = m.G30
	*(*int32)(unsafe.Add(a, uint32(dI))) = bc + 1
aP:
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	dJ = m.G31
	g = a9
	s = a6
	au = dJ
	av = R
	aw = bd
	goto q
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	ar = a1
	as = Q
	goto E
au:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	a1 = P
	goto F
ah:
	bi = u + 6863
	goto ai
aj:
	bj = 1
	goto ak
al:
	bk = u + 98896
	goto am
D:
	bx = Fn5731(m, ax)
	a = m.M
	if bx != 0 {
		n = bx
		goto o
	}
	c = l
	d = 237
	e = g
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
an:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < by {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = by + 1
aS:
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz + 1
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bC = b + 64
	y = ay
	v = az
	bD = 2
	goto ao
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bK = m.G5
	if g != bK {
		goto aU
	}
	h = f
	i = bK
aV:
	ed = m.G31
	if s == ed {
		goto I
	}
	ee = m.G30
	if s == ee {
		goto I
	}
	ef = m.G5
	if s != ef {
		goto aW
	}
I:
	eg = m.G31
	ch = base.B2i32(s == eg)
aX:
	if ch == 0 {
		j = h
		goto J
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ci + 1
aY:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ck = m.Env.PyObject_VectorcallMethod(m, ei, b+64, int32(-2147483647), cj)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto K
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if ck != 0 {
		goto aZ
	}
	c = h
	d = 245
	e = i
	goto a
r:
	c = f
	d = 242
	e = g
	goto a
L:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	c = cX
	d = cY
	e = cZ
	goto a
M:
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	if cS != 0 {
		c = F
		d = G
		e = H
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		c = F
		d = G
		e = H
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		c = F
		d = G
		e = H
		goto a
	}
	cX = F
	cY = G
	cZ = H
	c0 = Y
	goto L
O:
	X = f
	F = f
	G = 243
	H = B
	cS = cQ
	Y = cR
	goto M
aU:
	bL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[77])))
	aA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[78])))
	dW = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aA, dW)
	a = m.M
	if z == 0 {
		goto a0
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		o = z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bM + 1
	o = z
P:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d1 = m.G43
	if d0 == d1 {
		goto a1
	}
	A = o
	w = 0
	bT = b + 68
	bU = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	B = Fn5724(m, A, bT, bU)
	a = m.M
	if w == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if B == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
a3:
	d2 = m.G37
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < b2 {
		goto a4
	}
	d3 = m.G37
	*(*int32)(unsafe.Add(a, uint32(d3))) = b2 + 1
a4:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[80])))
	d6 = m.G37
	C = m.Env.PyNumber_Add(m, d5, B)
	a = m.M
	if C != 0 {
		goto a5
	}
	cQ = 0
	cR = d6
	goto O
a0:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto a6
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bN, dY)
	a = m.M
	if dZ == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bO = Fn5731(m, aA)
	a = m.M
	if bO == 0 {
		goto r
	}
	o = bO
	goto P
a1:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bP + 1
a7:
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bQ + 1
a8:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	A = aB
	w = aC
	bT = b + 64
	bU = 2
	goto a2
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	b3 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[82])))
	b4 = m.G37
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	D = m.Env.PyObject_VectorcallMethod(m, d8, b+64, int32(-2147483645), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		goto T
	}
	d9 = m.G37
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = b6
	if b6 != 0 {
		goto T
	}
	ea = m.G37
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if D == 0 {
		cQ = 1
		cR = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	b9 = m.Env.PyObject_VectorcallMethod(m, ec, b+64, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	if b9 == 0 {
		c = f
		d = 243
		e = B
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	h = b9
	i = B
	goto aV
aW:
	cg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= cg {
		ch = cg
		goto aX
	}
	c = h
	d = 244
	e = i
	goto a
J:
	cp = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[77])))
	aD = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[84])))
	ek = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aD, ek)
	a = m.M
	if E == 0 {
		goto a9
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		p = E
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cq + 1
	p = E
Y:
	eo = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[85])))
	ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cu == 0 {
		goto ba
	}
	eq = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, p, ct)
	a = m.M
	q = eq
bb:
	if q != 0 {
		goto bc
	}
	X = p
	F = j
	G = 246
	H = i
	cS = 1
	Y = 0
	goto M
aZ:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	j = ck
	goto J
a9:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aa
	}
	el = m.G11
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, cr, em)
	a = m.M
	if en != 0 {
		goto bd
	}
	c = j
	d = 246
	e = i
	goto a
aa:
	cs = Fn5731(m, aD)
	a = m.M
	if cs != 0 {
		p = cs
		goto Y
	}
	c = j
	d = 246
	e = i
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
ba:
	er = m.Env.PyObject_GetAttr(m, p, ct)
	a = m.M
	q = er
	goto bb
bc:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	es = *(*int32)(unsafe.Add(a, uint32(q)+4))
	et = m.G43
	if es == et {
		goto be
	}
	cB = b + 64 | 4
	k = 0
	r = q
	cC = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	eu = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[86])))
	if t == 0 {
		goto bg
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cD + 1
bh:
	cE = m.Env.PyObject_Vectorcall(m, r, cB, cC, t)
	a = m.M
	if k == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cJ {
		goto ad
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if cE != 0 {
		Z = j
		I = cE
		aa = i
		goto z
	}
	c = j
	d = 246
	e = i
	goto a
be:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	cB = b + 64
	k = aF
	r = aE
	cC = 2
	goto bf
bg:
	if k == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(cN <= 1073741823) {
		c = j
		d = 246
		e = i
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cO
	cP = 246
	if cO != 0 {
		c = j
		d = cP
		e = i
		goto a
	}
	cX = j
	cY = cP
	cZ = i
	c0 = r
	goto L
}
func Fn6769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, dI, b, dJ, aH, aI, bi, dK, dL, v, ad, dM, dN, dO, ae, bj int32
	var J, bk, bl, w, dP, aJ, x, dQ, bm, aK, af, dR, dS, dT, bn, bo int32
	var bp, aL, bq, dU, B, l, n, br, dV, aM, dW, K, bs, bt, dX, dY int32
	var dZ, aN, aO, aP, y, d0, bu, d1, bv, d2, d3, j, bw, bx, by, d4 int32
	var bz, d5, bA, d6, d7, z, d8, d9, ag, aQ, bB, bC, bD, bE, L, C int32
	var bF, bG, d, bH, bI, bJ, bK, ah, bL, bM, bN, bO, ea, eb, bP, bQ int32
	var ai, bR, ec, bS, aj, bT, bU, N, ed, ee, ef, eg, aR, bV, bW, eh int32
	var ei, ej, aS, O, bX, P, bY, aT, aU, bZ, b0, b1, i, b2, b3, aV int32
	var ek, aW, o, Q, b4, b5, b6, b7, el, b8, b9, em, en, eo, ep, eq int32
	var ca, cb, k, e, aX, cc, cd, ce, cf, cg, ch, er, es, et, eu, D int32
	var ci, ev, ew, cj, ck, cl, cm, ex, aY, ey, R, cn, co, ez, eA, eB int32
	var aZ, q, eC, eD, ak, al, cp, cq, cr, cs, S, ct, E, cu, a0, cv int32
	var cw, cx, cy, eE, cz, eF, cA, eG, g, h, am, cB, cC, cD, cE, cF int32
	var an, cG, cH, cI, cJ, cK, r, a1, cL, F, cM, G, cN, c, p, cO int32
	var eH, a2, eI, T, cP, cQ, eJ, eK, eL, cR, f, eM, eN, eO, eP, cS int32
	var eQ, cT, a3, cU, cV, a4, cW, eR, cX, a5, cY, eS, U, cZ, a6, a7 int32
	var c0, eT, c1, a8, H, eU, eV, eW, ao, a9, c2, ba, c3, eX, c4, bb int32
	var c5, eY, c6, V, bc, eZ, ap, c7, c8, e0, e1, aq, c9, da, db, dc int32
	var dd, de, ar, df, dg, I, as, at, e2, e3, au, dh, di, dj, dk, dl int32
	var dm, av, aw, ax, dn, ay, do, dp, dq, dr, ds, dt, du, W, X, Y int32
	var Z, dv, dw, s, t, u, az, dx, dy, aA, dz, dA, dB, bd, be, aB int32
	var e4, bf, aC, aD, bg, dC, aa, ab, aE, aF, dD, dE, A, aG, dF, dG int32
	var dH, ac int32
	var e5 int64
	_, _, _, _, _, _, _ = dO, dT, eg, ej, eo, e1, e3
	bh = 0
	dI = m.G0
	b = dI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	dJ = m.G1
	e5 = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e5
	if l3 == bh {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto c
	}
	if aH == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 12800
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 98896
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, af+98279, b+48)
	a = m.M
c:
	dH = m.G1
	Fn6668(m, dH+12730, 273, dH+1487)
	a = m.M
	ac = 0
g:
	m.G0 = b + 128
	return ac
M:
	br = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[88])))
	aM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89])))
	dW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aM, dW)
	a = m.M
	if K == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bs + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	y = K
as:
	d0 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[90])))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bv == 0 {
		goto at
	}
	d2 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, y, bu)
	a = m.M
	j = d2
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	bw = 0
	if j != 0 {
		goto av
	}
	g = 0
	h = bw
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == 0 {
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cB {
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cC
	if cC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	if h == cD {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	if g == cI {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(w)+88))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	if r != 0 {
		goto aw
	}
	cL = 0
	c = cL
	p = cL
p:
	cO = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[88])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[91])))
	eI = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a2, eI)
	a = m.M
	if T == 0 {
		goto ax
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		f = T
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cP + 1
	f = T
N:
	if c == f {
		ap = 1
		goto h
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+84))
	if -1 < eN {
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if eO&64 == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(eP)+84))
	if -1 < cS {
		goto O
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eQ&64 == 0 {
		goto O
	}
	cT = 1
	if c == f {
		U = cT
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a3 == 0 {
		goto ay
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if cV < 1 {
		U = cU
		goto d
	}
	a4 = a3 + 16
	cW = cV
az:
	eR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eR == f {
		goto aA
	}
	cX = cW + -1
	if cX == 0 {
		U = cU
		goto d
	}
	a4 = a4 + 4
	cW = cX
	goto az
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
aC:
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
aD:
	dU = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	B = x
	l = aL
	n = dU
	goto M
aE:
	if v == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
r:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	bl = b + 108
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aJ = dP
aF:
	x = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if x == 0 {
		goto aG
	}
	dQ = m.G5
	if x != dQ {
		goto aB
	}
aG:
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bm != 0 {
		aJ = bm
		goto aF
	}
	aK = 0
	B = aK
	l = aK
	n = aK
	goto M
K:
	if l2 != 1 {
		goto ap
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bj {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	J = ae
	goto r
L:
	dK = m.G1
	dL = Fn6714(m, l3, l1+l2<<2, b+104, b+100, l2, aH, dK+12800)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dL < 0 {
		goto aE
	}
	if l2 != 0 {
		J = v
		goto r
	}
	if v != 0 {
		J = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad + 12800
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad + 98896
	dM = m.G10
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, ad+98279, b+80)
	a = m.M
	goto c
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bi + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	goto L
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		ac = A
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dF {
		ac = A
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dG
	if dG != 0 {
		ac = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ac = A
	goto g
P:
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		A = aE
		goto i
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		A = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	A = aE
	goto i
j:
	if ab == 0 {
		A = aa
		goto i
	}
	aE = aa
	aF = ab
	goto P
Q:
	if 1073741823 < bf {
		aa = aC
		ab = aD
		goto j
	}
	dC = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dC
	if dC != 0 {
		aa = aC
		ab = aD
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aa = aC
	ab = aD
	goto j
R:
	if aB == 0 {
		aa = bd
		ab = be
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	bf = e4
	aC = bd
	aD = be
	bg = aB
	goto Q
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if az == 0 {
		goto s
	}
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		goto s
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA == 0 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dz {
		goto t
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dA
	if dA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	dB = m.G1
	Fn6668(m, dB+12730, u, dB+1487)
	a = m.M
	bd = 0
	be = s
	aB = t
	goto R
S:
	if W == 0 {
		s = X
		t = Y
		u = Z
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		s = X
		t = Y
		u = Z
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		s = X
		t = Y
		u = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	s = X
	t = Y
	u = Z
	goto b
aq:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto T
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bt, dY)
	a = m.M
	if dZ != 0 {
		goto aJ
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	g = aN
	h = aN
	goto a
T:
	aO = Fn6670(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = 0
	if aO == aP {
		g = aP
		h = aP
		goto a
	}
	y = aO
	goto as
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
at:
	d3 = m.Env.PyObject_GetAttr(m, y, bu)
	a = m.M
	j = d3
	goto au
av:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto U
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	d4 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[92])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bA == 0 {
		goto aK
	}
	d6 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, J, bz)
	a = m.M
	z = d6
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	if z != 0 {
		goto aM
	}
	g = j
	h = bw
	goto a
aK:
	d7 = m.Env.PyObject_GetAttr(m, J, bz)
	a = m.M
	z = d7
	goto aL
aM:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d9 = m.G43
	if d8 == d9 {
		goto aN
	}
	L = j
	C = 0
	bF = -2147483647
	bG = bl
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	d = Fn6663(m, L, bG, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if C == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	if d == bN {
		aS = ah
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = m.G21
	if bO == ea {
		goto aP
	}
	eb = m.G20
	if bO != eb {
		goto aQ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bP != 2 {
		N = bP
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bR {
		bS = bQ
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 1
	ec = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = ec
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	aT = aj
	aU = ai
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	k = aT
	e = aU
w:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	if l == aX {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	er = m.G5
	if k == er {
		goto aT
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[93])))
	if et == 0 {
		goto aa
	}
	eu = m.G5
	if e == eu {
		goto aa
	}
	D = m.Env.PyObject_Repr(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	ci = 284
	if D == 0 {
		s = k
		t = e
		u = ci
		goto b
	}
	ev = m.G23
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	Fn6730(m, ew, D)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	s = k
	t = e
	u = ci
	goto b
aN:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bB {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bB + 1
aU:
	bC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bC + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto ac
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	L = ag
	C = aQ
	bF = 2
	bG = b + 104
	goto aO
aQ:
	b1 = 0
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i == b1 {
		g = ah
		h = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto ad
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	ek = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ek)+112))
	o = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	if o == aV {
		b4 = aV
		goto aW
	}
	Q = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	if Q != 0 {
		goto aX
	}
	b4 = 1
aW:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto ae
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	b7 = 0
	el = Fn6722(m)
	a = m.M
	if el != 0 {
		g = o
		h = b7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	b8 = m.G1
	if o != 0 {
		goto aY
	}
	b9 = 24710
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	em = m.G25
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, b8+49421, b+32)
	a = m.M
	g = o
	h = b7
	goto a
a0:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
a1:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		aT = P
		aU = O
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bY + 1
	aT = P
	aU = O
	goto Y
v:
	g = aS
	h = 0
	goto a
X:
	if N < 3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ed = m.G1
	ee = m.G25
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ed+98363, b)
	a = m.M
	g = ah
	h = 0
	goto a
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU == 2 {
		goto a0
	}
	N = bU
	goto X
a2:
	aR = 0
	if N < aR {
		aS = aR
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	bV = m.G1
	if N == 1 {
		goto a3
	}
	bW = 24710
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV + bW
	eh = m.G25
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, bV+49421, b+16)
	a = m.M
	aS = aR
	goto v
a3:
	bW = 98896
	goto a4
aX:
	ep = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eq = Fn6721(m, ep, 2)
	a = m.M
	if 0 <= eq {
		goto a5
	}
	g = o
	h = i
	goto a
aY:
	b9 = 98896
	goto aZ
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		k = Q
		e = o
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		k = Q
		e = o
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = Q
	e = o
	goto w
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = m.G5
	if cz <= 1073741823 {
		goto a6
	}
	aE = e
	aF = eF
	goto P
aa:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[88])))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[94])))
	ey = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aY, ey)
	a = m.M
	if R == cl {
		goto a7
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cn + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	q = R
a9:
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eD = m.G43
	if eC == eD {
		goto ba
	}
	S = q
	ct = -2147483647
	E = 0
	cu = bl
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	a0 = Fn6663(m, S, cu, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	if E == 0 {
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	if cw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if a0 != 0 {
		goto bc
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = eE
	X = k
	Y = e
	Z = 285
	goto S
a7:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto ag
	}
	ez = m.G11
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, co, eA)
	a = m.M
	if eB != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	s = k
	t = e
	u = 285
	goto b
ag:
	aZ = Fn6670(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	if aZ == 0 {
		s = k
		t = e
		u = 285
		goto b
	}
	q = aZ
	goto a9
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
ba:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cp {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cp + 1
be:
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cq + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto ah
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	S = al
	ct = 2
	E = ak
	cu = b + 104
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bd = a0
	be = k
	aB = e
	goto R
a6:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	eG = m.G5
	bf = cA
	aC = e
	aD = eG
	bg = e
	goto Q
aw:
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cM + 1
bg:
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if G == 0 {
		c = F
		p = 0
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		c = F
		p = G
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cN + 1
	c = F
	p = G
	goto p
k:
	dn = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = B
	if ay == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if l == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ds = 0
	if n == ds {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto D
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = du
	if du != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	W = aw
	X = 0
	Y = ds
	Z = ax
	goto S
ax:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto ai
	}
	eJ = m.G11
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cQ, eK)
	a = m.M
	if eL != 0 {
		goto bh
	}
	aw = c
	ax = 281
	goto k
ai:
	cR = Fn6670(m, a2)
	a = m.M
	if cR != 0 {
		f = cR
		goto N
	}
	aw = c
	ax = 281
	goto k
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
h:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto aj
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	if r == 0 {
		goto ak
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if e0 == p {
		goto ak
	}
	e1 = m.Env.PyException_SetTraceback(m, r, p)
	a = m.M
ak:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = r
	if aq == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	if c == 0 {
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if p == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	if ap != 0 {
		goto bi
	}
	aw = ar
	ax = 280
	goto k
q:
	eZ = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	ap = eZ
	goto h
O:
	if cS&67108864 == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= a6 {
		goto bj
	}
	bc = 0
al:
	ap = bc
	goto h
am:
	ap = cZ
	goto h
d:
	cZ = U
	goto am
ay:
	a5 = c
bk:
	if a5 == 0 {
		goto bl
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cY != f {
		a5 = cY
		goto bk
	}
	U = cT
	goto d
aA:
	cZ = 1
	goto am
bl:
	eS = m.G14
	U = base.B2i32(f == eS)
	goto d
bj:
	a7 = f + 16
	c0 = a6
bm:
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if c == eT {
		goto bn
	}
	c1 = c0 + -1
	if c1 != 0 {
		a7 = a7 + 4
		c0 = c1
		goto bm
	}
	a8 = 0
bo:
	H = *(*int32)(unsafe.Add(a, uint32(f+16+a8<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+84))
	if -1 < eV {
		goto e
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if eW&64 == 0 {
		goto e
	}
	ao = 1
	if c == H {
		V = ao
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a9 == 0 {
		goto bp
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c2 < 1 {
		goto e
	}
	ba = a9 + 16
	c3 = c2
bq:
	eX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if eX == H {
		V = ao
		goto f
	}
	c4 = c3 + -1
	if c4 == 0 {
		goto e
	}
	ba = ba + 4
	c3 = c4
	goto bq
bn:
	bc = 1
	goto al
f:
	bc = V
	goto al
br:
	V = 0
	goto f
e:
	c6 = a8 + 1
	if c6 != a6 {
		a8 = c6
		goto bo
	}
	goto br
bp:
	bb = c
bs:
	if bb == 0 {
		goto bt
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if c5 != H {
		bb = c5
		goto bs
	}
	V = ao
	goto f
bt:
	eY = m.G14
	if H == eY {
		V = ao
		goto f
	}
	goto e
bi:
	df = m.G1
	Fn6668(m, df+12730, 280, df+1487)
	a = m.M
	Fn6744(m, w, b+116, b+120, b+124)
	a = m.M
	dg = m.Env.PyThreadState_Get(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+124))
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto an
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if e2 == I {
		goto an
	}
	e3 = m.Env.PyException_SetTraceback(m, at, I)
	a = m.M
an:
	au = *(*int32)(unsafe.Add(a, uint32(dg)+88))
	*(*int32)(unsafe.Add(a, uint32(dg)+88)) = at
	if au == 0 {
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		goto H
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	if as == 0 {
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto I
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	if I == 0 {
		goto J
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dl {
		goto J
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dm
	if dm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aw = av
	ax = 282
	goto k
}
func Fn7197(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, d, cO, aY, cP, cQ, cR, aZ, a0, N, am, a1, a2, a3, a4, a5 int32
	var a6, an, cS, cT, cU, cV, ao, a7, ap, a8, cW, a9, aq, cX, ba, cY int32
	var bb, bc, bd, be, ar, bf, bg, as, O, at, au, bh, cZ, bi, bj, P int32
	var c0, Q, c1, bk, f, g, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, av, dW int32
	var dX, dY, dZ, aw, d0, d1, bl, d2, d3, R, d4, d5, bm, S, d6, d7 int32
	var w, bn, d8, d9, ea, bo, bp, T, eb, ec, q, ed, k, ax, ee, ef int32
	var ay, B, eg, bq, eh, ei, az, ej, ek, el, aA, br, C, em, en, U int32
	var aB, eo, bs, bt, V, aC, aD, aE, ep, eq, er, es, x, et, eu, ev int32
	var bu, bv, bw, bx, by, aF, ew, ex, ey, ez, W, eA, eB, l, eC, bz int32
	var eD, bA, eE, eF, i, X, bB, bC, eG, eH, D, eI, eJ, Y, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, y, bL, bM, eK, eL, eM, bN, bO, bP, bQ int32
	var Z, aa, E, bR, bS, F, ab, G, bT, bU, ac, bV, bW, bX, c, b int32
	var eN, eO, eP, eQ, eR, H, I, eS, ad, bY, eT, ae, aG, J, aH, aI int32
	var aJ, eU, eV, eW, eX, eY, bZ, b0, aK, b1, eZ, af, b2, n, aL, r int32
	var b3, j, b4, b5, aM, b6, b7, b8, b9, ca, cb, e0, e1, cc, cd, ce int32
	var z, e, A, ag, cf, cg, ch, ci, cj, ck, e2, s, ah, cl, cm, e3 int32
	var o, cn, e4, ai, aN, K, aO, aP, aQ, e5, co, cp, L, aR, e6, aS int32
	var cq, cr, cs, t, e7, e8, ct, aT, aU, e9, p, aj, aV, ak, cu, cv int32
	var aW, u, cw, cx, cy, cz, cA, fa, fb, cB, fc, cC, cD, h, fd, fe int32
	var cE, v, ff, cF, cG, cH, cI, cJ, fg, al, fh, cK, cL, fi, fj, cM int32
	var aX int32
	var fk, fl, fm, fn, fo, fp, fq, fr int64
	_, _, _, _ = cW, es, e1, ff
	cN = m.G0
	d = cN - 256
	m.G0 = d
	cO = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[95])))
	if aY == 0 {
		goto J
	}
	if aY != l0 {
		goto K
	}
	aX = 0
l:
	m.G0 = d + 256
	return aX
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
L:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[95]))) = l0
	N = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[96]))) = N
	am = 0
	if N != 0 {
		goto M
	}
	c = am
	b = 1
a:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[95])))
	if eO == 0 {
		goto N
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[96])))
	if c^1|base.B2i32(eQ == 0) != 0 {
		goto c
	}
	eR = m.G1
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[97])))
	if I == 0 {
		goto f
	}
	eS = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[98])))
	if ad < 1 {
		goto m
	}
	bY = ad + -1
	eT = *(*int32)(unsafe.Add(a, uint32(I+bY<<3)+4))
	if eT < b {
		goto f
	}
	if ad == 1 {
		goto m
	}
	ae = 0
	aG = bY
O:
	J = int32(uint32(aG-ae)>>1) + ae
	aH = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+4))
	if b < aH {
		aI = ae
		aJ = J
		goto P
	}
	if b <= aH {
		aK = J
		goto Q
	}
	aI = J + 1
	aJ = aG
P:
	if aI < aJ {
		ae = aI
		aG = aJ
		goto O
	}
	bZ = J
	b0 = aH
R:
	aK = bZ + base.B2i32(b0 < b)
Q:
	if ad <= aK {
		goto f
	}
	b1 = I + aK<<3
	eZ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if eZ != b {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b2 {
		h = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b2 + 1
	h = af
b:
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[96])))
	cE = 0
	v = m.Env.PyFrame_New(m, H, h, fe, cE)
	a = m.M
	if v == cE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = b
	ff = m.Env.PyTraceBack_Here(m, v)
	a = m.M
S:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if v == 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto c
	}
	cJ = v
T:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
c:
	fg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[95])))
	if al == 0 {
		goto d
	}
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[95]))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[95])))
	if fj != 0 {
		goto U
	}
	cM = -1
V:
	aX = cM
	goto l
K:
	cP = m.G1
	cQ = m.G6
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+94623)
	a = m.M
	aX = -1
	goto l
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
W:
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[99]))) = a3
	if a3 == 0 {
		c = am
		b = 1
		goto a
	}
	a4 = m.G1
	a5 = m.Env.PyImport_AddModuleRef(m, a4+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[100]))) = a5
	if a5 == 0 {
		c = am
		b = 1
		goto a
	}
	a6 = 0
	an = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[95])))
	cT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99])))
	cU = m.Env.PyObject_SetAttrString(m, cS, an+83040, cT)
	a = m.M
	if !(a6 <= cU) {
		c = a6
		b = 1
		goto a
	}
	cV = m.G7
	ao = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ao&-65536 == 51314688 {
		goto X
	}
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ao) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ao)>>(uint(a7)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap + 19932
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap + 50801
	a8 = d + 48
	cW = m.Env.PyOS_snprintf(m, a8, int32(200), ap+74492, d+a7)
	a = m.M
	a9 = 1
	aq = 0
	cX = m.Env.PyErr_WarnEx(m, aq, a8, a9)
	a = m.M
	if cX < aq {
		c = aq
		b = a9
		goto a
	}
X:
	ba = 0
	cY = m.G1
	bb = m.Env.PyTuple_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[101]))) = bb
	if bb == 0 {
		c = ba
		b = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, bd+98896, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[102]))) = be
	if be == 0 {
		c = bc
		b = 1
		goto a
	}
	ar = 0
	bf = m.G1
	bg = m.Env.PyUnicode_FromStringAndSize(m, bf+98896, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[103]))) = bg
	if bg == ar {
		c = ar
		b = 1
		goto a
	}
	as = 0
	O = as
	at = as
	au = as
Y:
	bh = m.G1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+457744+O))))
	bi = cZ & 31
	bj = 0
	P = m.Env.PyUnicode_DecodeUTF8(m, bh+457824+at, bi, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	if P == bj {
		Q = P
		goto o
	}
	if uint32(au) < 2 {
		Q = P
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Q = c0
o:
	if Q == 0 {
		goto Z
	}
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c1+829508+O+28))) = Q
	bk = au + 1
	if bk != 18 {
		O = O + 4
		at = at + bi
		au = bk
		goto Y
	}
	f = 0
	g = 1
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[104])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[105])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = f
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[106])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = f
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[107])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = f
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[108])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = f
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[109])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = f
		b = g
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[110])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = f
		b = g
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[111])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = f
		b = g
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[112])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = f
		b = g
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[113])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = f
		b = g
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[114])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = f
		b = g
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[115])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = f
		b = g
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[116])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = f
		b = g
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[117])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = f
		b = g
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[118])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = f
		b = g
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[119])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = f
		b = g
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[120])))
	dQ = m.Env.PyObject_Hash(m, dP)
	a = m.M
	if dQ == -1 {
		c = f
		b = g
		goto a
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[121])))
	dT = m.Env.PyObject_Hash(m, dS)
	a = m.M
	if dT == -1 {
		c = f
		b = g
		goto a
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[122])))
	if dV == 0 {
		goto aa
	}
	av = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	dX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[113])))
	dY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[111])))
	dZ = m.Env.PyObject_SetAttr(m, dW, dX, dY)
	a = m.M
	if dZ < 0 {
		goto e
	}
aa:
	aw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aw == 0 {
		goto e
	}
	d0 = m.G1
	d1 = m.Env.PyDict_GetItemString(m, aw, d0+19932)
	a = m.M
	if d1 != 0 {
		goto ab
	}
	bl = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[95])))
	d3 = m.Env.PyDict_SetItemString(m, aw, bl+19932, d2)
	a = m.M
	if d3 < 0 {
		goto e
	}
ab:
	R = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fk
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d5
	bm = m.Env.PyTuple_FromArray(m, d+48, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123]))) = bm
	if bm == 0 {
		goto e
	}
	S = 0
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[116])))
	w = Fn7198(m, d7, S, S)
	a = m.M
	if w == S {
		goto e
	}
	bn = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[96])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[116])))
	ea = m.Env.PyDict_SetItem(m, d8, d9, w)
	a = m.M
	if 0 <= ea {
		goto ac
	}
	Z = 1
	aa = S
	E = w
p:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if aa == 0 {
		goto ad
	}
	F = Z
	ab = aa
	G = 0
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto r
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = 1
	if G == 0 {
		c = ac
		b = F
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		c = ac
		b = F
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		c = ac
		b = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = ac
	b = F
	goto a
e:
	bX = 1
	c = bX
	b = bX
	goto a
ad:
	c = 1
	b = Z
	goto a
s:
	Z = 2
	aa = bQ
	E = k
	goto p
Z:
	c = 0
	b = 1
	goto a
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	T = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fl
	eb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ec
	q = 1
	ed = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[117])))
	k = Fn7198(m, ed, d+48, 4)
	a = m.M
	if k == 0 {
		c = q
		b = 2
		goto a
	}
	ax = m.G1
	fm = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fm
	ee = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ef
	ay = 0
af:
	B = *(*int32)(unsafe.Add(a, uint32(d+48+ay)))
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bq == 0 {
		goto ag
	}
	eh = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, k, B)
	a = m.M
	az = eh
ah:
	if az != 0 {
		x = az
		goto u
	}
	ej = m.G4
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_ExceptionMatches(m, ek)
	a = m.M
	if el == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aA = 0
	br = m.Env.PyModule_GetName(m, k)
	a = m.M
	if br == aA {
		goto v
	}
	C = m.Env.PyUnicode_FromString(m, br)
	a = m.M
	if C == 0 {
		goto v
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[104])))
	U = m.Env.PyUnicode_Concat(m, C, en)
	a = m.M
	if U == 0 {
		bs = C
		goto w
	}
	aB = m.Env.PyUnicode_Concat(m, U, B)
	a = m.M
	if aB != 0 {
		goto aj
	}
	V = aA
	aC = C
	aD = U
	aE = 0
x:
	Fn7196(m, aE)
	a = m.M
	Fn7196(m, aD)
	a = m.M
	Fn7196(m, aC)
	a = m.M
	if V != 0 {
		x = V
		goto u
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	ep = m.G1
	eq = m.G3
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ep+91022, d)
	a = m.M
	bQ = 0
	goto s
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aF = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[96])))
	ex = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[110])))
	ey = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[123])))
	ez = m.Env.PyDict_SetItem(m, ew, ex, ey)
	a = m.M
	if 0 <= ez {
		goto al
	}
	c = q
	b = 5
	goto a
ag:
	ei = m.Env.PyObject_GetAttr(m, k, B)
	a = m.M
	az = ei
	goto ah
u:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[96])))
	ev = m.Env.PyDict_SetItem(m, eu, B, x)
	a = m.M
	if ev < 0 {
		bQ = x
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bw = ay + 4
	if bw != 16 {
		ay = bw
		goto af
	}
	goto ak
w:
	bt = 0
	V = aA
	aC = bs
	aD = bt
	aE = bt
	goto x
v:
	bs = 0
	goto w
aj:
	eo = m.Env.PyImport_GetModule(m, aB)
	a = m.M
	V = eo
	aC = C
	aD = U
	aE = aB
	goto x
al:
	W = 8
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[116])))
	l = Fn7199(m, eB)
	a = m.M
	if l == 0 {
		c = q
		b = W
		goto a
	}
	eC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[108])))
	eD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bA == 0 {
		goto am
	}
	eE = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l, bz)
	a = m.M
	i = eE
an:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		goto ao
	}
	if 1073741823 < X {
		goto A
	}
	bB = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bC + 1
ap:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[106])))
	D = Fn7199(m, eH)
	a = m.M
	if D != 0 {
		goto aq
	}
	F = 8
	ab = i
	G = i
	goto ae
am:
	eF = m.Env.PyObject_GetAttr(m, l, bz)
	a = m.M
	i = eF
	goto an
ao:
	if 1073741823 < X {
		c = q
		b = W
		goto a
	}
	bP = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		c = q
		b = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = q
	b = W
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = D
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i
	Y = m.Env.PyObject_VectorcallMethod(m, eJ, d+48, int32(-2147483646), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if Y == 0 {
		c = q
		b = 8
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto e
	}
	bL = 0
	bM = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[96])))
	eL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[115])))
	eM = m.Env.PyDict_SetItem(m, eK, eL, y)
	a = m.M
	if !(bL <= eM) {
		Z = 1
		aa = bL
		E = y
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bO
	if bO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(H)+88))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = aL
	if n == aL {
		goto ar
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b3 + 1
as:
	j = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if j == 0 {
		goto F
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b4 + 1
F:
	b5 = m.G1
	aM = m.Env.PyCode_NewEmpty(m, b5+1224, b5+19927, b)
	a = m.M
	if aM != 0 {
		goto at
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		goto G
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if j == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb == 0 {
		cJ = j
		goto T
	}
	goto c
m:
	eY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bZ = 0
	b0 = eY
	goto R
N:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto d
	}
	eV = m.G1
	eW = m.G3
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+19927)
	a = m.M
	goto d
g:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = n
	if ag == 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	e2 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[97])))
	if s != 0 {
		goto au
	}
	ah = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ah == 0 {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[97]))) = ah
	*(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[98]))) = 274877906945
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
	h = e
	goto b
ar:
	cc = 0
	cd = m.G1
	ce = m.Env.PyCode_NewEmpty(m, cd+1224, cd+19927, b)
	a = m.M
	if ce == cc {
		goto c
	}
	z = cc
	e = ce
	A = aL
	goto g
at:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if e0 == j {
		z = j
		e = aM
		A = r
		goto g
	}
	e1 = m.Env.PyException_SetTraceback(m, n, j)
	a = m.M
	z = j
	e = aM
	A = r
	goto g
au:
	e3 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[98])))
	if o < 1 {
		goto I
	}
	cn = o + -1
	e4 = *(*int32)(unsafe.Add(a, uint32(s+cn<<3)+4))
	if e4 < b {
		t = o
		goto k
	}
	if o == 1 {
		goto I
	}
	ai = 0
	aN = cn
av:
	K = int32(uint32(aN-ai)>>1) + ai
	aO = *(*int32)(unsafe.Add(a, uint32(s+K<<3)+4))
	if b < aO {
		aP = ai
		aQ = K
		goto aw
	}
	if b <= aO {
		L = K
		goto ax
	}
	aP = K + 1
	aQ = aN
aw:
	if aP < aQ {
		ai = aP
		aN = aQ
		goto av
	}
	co = K
	cp = aO
ay:
	L = co + base.B2i32(cp < b)
ax:
	if o <= L {
		t = L
		goto k
	}
	aR = s + L<<3
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if e6 != b {
		t = L
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = e
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
az:
	cr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cr {
		h = e
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cs
	if cs != 0 {
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	h = e
	goto b
k:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[124])))
	if o != e8 {
		p = o
		aj = s
		goto aA
	}
	ct = o + 64
	aT = m.Env.PyMem_Realloc(m, s, ct<<3)
	a = m.M
	if aT == 0 {
		h = e
		goto b
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[124]))) = ct
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[97]))) = aT
	e9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[98])))
	p = e9
	aj = aT
aA:
	if p <= t {
		cB = p
		goto aB
	}
	aV = (p - t) & 3
	if aV == 0 {
		aW = p
		goto aC
	}
	ak = p<<3 + aj + -8
	cu = aV
aD:
	fn = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(ak+8))) = fn
	cv = cu + -1
	if cv != 0 {
		ak = ak + -8
		cu = cv
		goto aD
	}
	aW = p - aV
aC:
	if 4294967292 < uint32(t-p) {
		goto aE
	}
	u = aW<<3 + aj + -32
	cw = aW
aF:
	cx = u + 24
	fo = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(u+32))) = fo
	cy = u + 16
	fp = *(*int64)(unsafe.Add(a, uint32(cy)))
	cz = u + 8
	fq = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = fq
	*(*int64)(unsafe.Add(a, uint32(cx))) = fp
	fr = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = fr
	cA = cw + -4
	if t < cA {
		u = u + -32
		cw = cA
		goto aF
	}
aE:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[98])))
	cB = fb
aB:
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[98]))) = cB + 1
	cC = aj + t<<3
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = b
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
	h = e
	goto b
I:
	e5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	co = 0
	cp = e5
	goto ay
U:
	cM = 0
	goto V
}
func Fn8250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, b, bf, dB, al, bg, aJ, bh, aK, bi, aL, dC, dD, aM, bj, aN int32
	var bk, am, dE, dF, dG, aO, dH, dI, bl, aP, aQ, bm, dJ, bn, bo, aR int32
	var K, L, dK, dL, dM, dN, bp, dO, N, dP, dQ, dR, dS, bq, br, bs int32
	var dT, aS, bt, dU, dV, bu, dW, aT, dX, W, bv, bw, dY, dZ, d0, bx int32
	var z, d1, d2, aU, aV, by, bz, bA, bB, X, bC, O, bD, d3, d4, P int32
	var bE, bF, bG, bH, Y, aW, r, bI, bJ, aX, d5, d6, c, k, bK, bL int32
	var aY, bM, bN, d7, d8, d9, an, bO, bP, bQ, bR, bS, ea, eb, ec, bT int32
	var bU, bV, f, ao, bW, ap, bX, Z, aZ, ed, Q, bY, bZ, g, ee, a0 int32
	var b0, b1, a1, b2, a2, R, a3, aq, ar, b3, ef, eg, b4, eh, ei, d int32
	var b5, b6, b7, b8, b9, ca, cb, ej, ek, el, em, e, a4, cc, en, cd int32
	var eo, ep, eq, er, aa, a5, ce, cf, es, cg, et, eu, ev, ew, ex, ch int32
	var ey, ci, ez, ab, cj, eA, ck, as, cl, cm, cn, co, ac, cp, cq, cr int32
	var cs, eB, eC, eD, eE, B, ct, cu, cv, cw, at, cx, cy, cz, cA, eF int32
	var eG, eH, eI, s, cB, au, cC, eJ, eK, a6, cD, cE, av, ad, a7, cF int32
	var cG, C, aw, cH, eL, eM, eN, cI, cJ, cK, cL, eO, eP, eQ, a8, cM int32
	var eR, eS, ax, cN, cO, cP, cQ, cR, l, ae, E, S, eT, eU, D, cS int32
	var cT, a9, eV, cU, af, eW, ba, cV, cW, eX, eY, eZ, e0, e1, cX, F int32
	var e2, T, cY, cZ, e3, e4, bb, c0, c1, e5, e6, ag, c2, ah, c3, c4 int32
	var v, w, x, y, U, V, bc, c5, c6, c7, c8, c9, bd, n, o, p int32
	var h, t, i, q, j, ay, da, db, dc, dd, de, df, dg, dh, di, be int32
	var az, aA, aB, aC, aD, dj, dk, G, H, I, J, dl, dm, dn, do, dp int32
	var dq, A, u, aE, dr, ds, aF, dt, du, ai, aG, e7, e8, e9, aH, dv int32
	var dw, aI, dx, dy, dz, aj, ak int32
	var fa int64
	_, _, _, _, _ = dG, ec, eQ, e1, e9
	dA = m.G0
	b = dA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bf = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	fa = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fa
	if l3 == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto h
	}
	if al == 0 {
		goto A
	}
	bg = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto B
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 19971
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 24710
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, am+98279, b+48)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	dz = m.G1
	Fn7966(m, dz+19944, 1036, dz+1698)
	a = m.M
	aj = 0
	ak = b
j:
	m.G0 = ak + 128
	return aj
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dv {
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dw
	if dw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 19971
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG + 24710
	e7 = m.G10
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, aG+98279, b+80)
	a = m.M
	goto h
ap:
	ai = K + 2
	goto e
aq:
	ai = K + 3
	goto e
k:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dP = m.G31
	if N == dP {
		goto C
	}
	dQ = m.G30
	if N == dQ {
		goto C
	}
	dR = m.G5
	if N != dR {
		goto ar
	}
C:
	dS = m.G31
	bs = base.B2i32(N == dS)
as:
	if bs != 0 {
		goto at
	}
	dT = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[127])))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		A = aS
		u = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[127])))
	A = dV
	u = b
f:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if aE == 0 {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dr {
		goto o
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ds
	if ds != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if aF == 0 {
		aj = A
		ak = u
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dt {
		aj = A
		ak = u
		goto j
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = du
	if du != 0 {
		aj = A
		ak = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aj = A
	ak = u
	goto j
D:
	bl = (2 - l2) & 3
	if bl == 0 {
		aR = l2
		goto au
	}
	aP = l2
	aQ = b + 104 + l2<<2
	bm = bl
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dJ == 0 {
		ai = aP
		goto e
	}
	bn = aP + 1
	bo = bm + -1
	if bo != 0 {
		aP = bn
		aQ = aQ + 4
		bm = bo
		goto av
	}
	aR = bn
au:
	if uint32(l2+1) < 3 {
		goto k
	}
	K = aR
	L = b + 104 + aR<<2
aw:
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	if dK == 0 {
		ai = K
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if dL != 0 {
		goto ax
	}
	ai = K + 1
	goto e
am:
	aO = 0
	dH = m.G1
	dI = Fn8112(m, l3, bg, b+112, aO, b+104, l2, al, dH+19971, aO)
	a = m.M
	if dI < aO {
		goto h
	}
	goto D
A:
	if l2 != 2 {
		goto ao
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bj {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bj + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bk + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	goto k
B:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = 0
	dC = m.G1
	dD = Fn8112(m, l3, bg, b+112, aL, b+104, l2, al, dC+19971, aL)
	a = m.M
	if dD < aL {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto D
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bh + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	goto B
ax:
	dM = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if dM == 0 {
		goto ap
	}
	dN = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dN == 0 {
		goto aq
	}
	bp = K + 4
	if bp != 2 {
		K = bp
		L = L + 16
		goto aw
	}
	goto k
l:
	if J == 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dl {
		goto p
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dm
	if dm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if I == 0 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dn {
		goto q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = do
	if do != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if G == 0 {
		A = H
		u = b
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dp {
		A = H
		u = b
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dq
	if dq != 0 {
		A = H
		u = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = H
	u = b
	goto f
E:
	dj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dj {
		G = az
		H = aA
		I = aC
		J = aD
		goto l
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		G = az
		H = aA
		I = aC
		J = aD
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	G = az
	H = aA
	I = aC
	J = aD
	goto l
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ay == 0 {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		goto r
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = db
	if db != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	di = m.G1
	Fn7966(m, di+19944, t, di+1698)
	a = m.M
	be = 0
	if o == be {
		G = n
		H = be
		I = p
		J = q
		goto l
	}
	az = n
	aA = be
	aB = o
	aC = p
	aD = q
	goto E
F:
	bd = 0
	n = c5
	o = bd
	p = bd
	h = c6
	t = c7
	i = c8
	q = bd
	j = c9
	goto a
c:
	bc = 0
	c5 = bc
	c6 = U
	c7 = V
	c8 = bc
	c9 = bc
	goto F
ar:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if bq <= br {
		bs = br
		goto as
	}
	U = bq
	V = 1045
	goto c
at:
	bu = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[128])))
	aT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[129])))
	dX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aT, dX)
	a = m.M
	if W == 0 {
		goto aC
	}
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bv {
		z = W
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bv + 1
	z = W
G:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d2 = m.G43
	if d1 == d2 {
		goto aD
	}
	X = z
	bC = b + 116
	O = 0
	bD = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	P = Fn7958(m, X, bC, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	if O == 0 {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	Y = 1047
	aW = 0
	if P == aW {
		U = aW
		V = Y
		goto c
	}
	r = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if r == 0 {
		U = aW
		V = Y
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+112))
	c = m.T0[d6].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if c == aX {
		goto aF
	}
	k = m.Env.PySequence_List(m, r)
	a = m.M
	if k != 0 {
		goto aG
	}
	c5 = aX
	c6 = c
	c7 = Y
	c8 = r
	c9 = 0
	goto F
J:
	U = 0
	V = 1047
	goto c
aC:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aH
	}
	dY = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bw, dZ)
	a = m.M
	if d0 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bx = Fn7969(m, aT)
	a = m.M
	if bx == 0 {
		goto J
	}
	z = bx
	goto G
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = by + 1
aI:
	bz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bz {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bz + 1
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	X = aU
	bC = b + 112
	O = aV
	bD = 3
	goto aE
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bV = 0
	f = m.Env.PyList_New(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f != 0 {
		goto aK
	}
	ao = 0
	n = ao
	o = c
	p = ao
	h = bV
	t = 1048
	i = ao
	q = k
	j = ao
	goto a
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	if bM == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto d
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn7990(m, bN, d8)
	a = m.M
	if d9 != 0 {
		goto aL
	}
	U = 0
	V = Y
	goto c
d:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS + 24710
	ea = m.G25
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, bS+49421, b)
	a = m.M
	U = bR
	V = Y
	goto c
aL:
	an = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+88)) = bO
	if an == bO {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bP {
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bQ
	if bQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto d
aK:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	ap = 1051
	bX = m.Env.PyObject_Size(m, c)
	a = m.M
	if bX == -1 {
		goto N
	}
	Z = m.Env.PyLong_FromSsize_t(m, bX)
	a = m.M
	if Z == 0 {
		goto N
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	ed = m.G53
	Q = Fn7958(m, ed, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if Q == 0 {
		goto P
	}
	g = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if g == 0 {
		goto P
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ee)+112))
	if a0 == 0 {
		cI = aZ
		goto aM
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	if a1 != 0 {
		goto aN
	}
	b2 = 0
	C = b2
	aw = b2
aO:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto R
	}
	eL = m.G22
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = Fn7990(m, cH, eM)
	a = m.M
	if eN != 0 {
		goto aP
	}
	cI = C
aM:
	v = cI
	w = g
	x = ap
	y = 0
b:
	n = v
	o = c
	p = f
	h = w
	t = x
	i = 0
	q = k
	j = y
	goto a
N:
	c4 = 0
	v = c4
	w = bW
	x = ap
	y = c4
	goto b
P:
	c3 = 0
	v = aZ
	w = c3
	x = ap
	y = c3
	goto b
g:
	E = 1066
	S = 0
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[131])))
	D = m.Env.PyUnicode_Join(m, eU, f)
	a = m.M
	if D != 0 {
		goto aQ
	}
	cS = 0
	n = l
	o = c
	p = f
	h = cS
	t = E
	i = S
	q = k
	j = cS
	goto a
S:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	l = cP
	ae = cQ
	goto g
R:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto T
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if C != 0 {
		goto aR
	}
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cL + 20160
	eO = m.G27
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, cL+11032, b+16)
	a = m.M
	a8 = 0
	v = a8
	w = a8
	x = 1065
	y = a8
	goto b
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aN:
	a2 = 0
	R = a2
	a3 = a2
	aq = a1
	ar = a2
aS:
	b3 = m.G5
	if aq == b3 {
		d = b3
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eg = m.G36
	if ef == eg {
		d = aq
		goto w
	}
	b4 = 0
	eh = Fn8251(m, b+124)
	a = m.M
	if b4 <= eh {
		goto aT
	}
	v = R
	w = g
	x = ap
	y = b4
	goto b
U:
	v = d
	w = g
	x = 1063
	y = a4
	goto b
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		l = d
		ae = ac
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG == 0 {
		cP = d
		cQ = ac
		cR = g
		goto S
	}
	l = d
	ae = ac
	goto g
w:
	if R == 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+52))
	ca = *(*int32)(unsafe.Add(a, uint32(b8)+56))
	if ca == b7 {
		goto V
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if cb == 0 {
		goto V
	}
	ej = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	e = ej
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	a4 = 0
	if e != 0 {
		goto aV
	}
	v = d
	w = g
	x = 1052
	y = a4
	goto b
aT:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = ei
	goto w
V:
	if b9 == 0 {
		goto aW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	if ek != 0 {
		el = Fn8252(m, c, d)
		a = m.M
		e = el
		goto W
	}
aW:
	em = Fn8253(m, c, d)
	a = m.M
	e = em
	goto W
aV:
	cc = 1
	en = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[132])))
	if e == cd {
		as = cc
		goto y
	}
	eo = m.G5
	if e == eo {
		goto X
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = m.G17
	if ep != eq {
		goto aX
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if er != 1 {
		goto X
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = aa & 32
	ce = int32(uint32(aa)>>2) & 7
	if ce == 1 {
		goto aY
	}
	if ce != 2 {
		goto aZ
	}
	if a5 == 0 {
		goto a0
	}
	if aa&64 != 0 {
		goto a1
	}
	cf = 28
a2:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(e+cf))))
	ab = es
m:
	if ab == 92 {
		as = cc
		goto y
	}
X:
	as = 0
y:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	if as == cn {
		goto a3
	}
	co = 1
	if a3 != 0 {
		ac = co
		goto Z
	}
	av = co
	ad = ar
z:
	a7 = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	if a7 == 0 {
		C = d
		aw = ad
		goto aO
	}
	R = d
	a3 = av
	aq = a7
	ar = ad
	goto aS
aX:
	cj = 0
	eA = m.Env.PyObject_RichCompare(m, e, cd, int32(2))
	a = m.M
	ck = Fn8148(m, eA)
	a = m.M
	if cj <= ck {
		as = ck
		goto y
	}
	n = d
	o = c
	p = f
	h = g
	t = 1052
	i = cj
	q = k
	j = 0
	goto a
aZ:
	if a5 == 0 {
		goto a4
	}
	if aa&64 != 0 {
		goto a5
	}
	ch = 28
a6:
	ci = e + ch
a7:
	ez = *(*int32)(unsafe.Add(a, uint32(ci)))
	ab = ez
	goto m
a0:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ew))))
	ab = ex
	goto m
aY:
	if a5 == 0 {
		goto a8
	}
	if aa&64 != 0 {
		goto a9
	}
	cg = 28
ba:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(e+cg))))
	ab = et
	goto m
a1:
	cf = 20
	goto a2
a8:
	eu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	ab = ev
	goto m
a9:
	cg = 20
	goto ba
a4:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ci = ey
	goto a7
a5:
	ch = 20
	goto a6
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+52))
	cz = *(*int32)(unsafe.Add(a, uint32(cx)+56))
	if cz == 0 {
		goto ab
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if cA == 0 {
		goto ab
	}
	eF = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	s = eF
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if s == 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cB <= au {
		goto ad
	}
	if au <= cB>>1 {
		goto ad
	}
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cC + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au + 1
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(eJ+au<<2))) = s
bc:
	a6 = 0
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		av = a6
		ad = at
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		av = a6
		ad = at
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	av = a6
	ad = at
	goto z
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if cr == 0 {
		goto ae
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		goto ae
	}
	eB = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	B = eB
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B != 0 {
		goto bd
	}
	v = d
	w = g
	x = 1061
	y = a4
	goto b
a3:
	if a3 != 0 {
		at = ar
		goto aa
	}
	ac = ar
	goto Z
ae:
	if cq == 0 {
		goto be
	}
	eC = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if eC != 0 {
		eD = Fn8252(m, c, d)
		a = m.M
		B = eD
		goto af
	}
be:
	eE = Fn8253(m, c, d)
	a = m.M
	B = eE
	goto af
bd:
	ct = 0
	cu = m.Env.PySequence_Contains(m, dO, B)
	a = m.M
	if !(ct <= cu) {
		n = d
		o = c
		p = f
		h = g
		t = 1061
		i = ct
		q = k
		j = 0
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if cu == 1 {
		goto aU
	}
	at = ac
	goto aa
ab:
	if cy == 0 {
		goto bf
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if eG != 0 {
		eH = Fn8252(m, c, d)
		a = m.M
		s = eH
		goto ac
	}
bf:
	eI = Fn8253(m, c, d)
	a = m.M
	s = eI
	goto ac
ad:
	eK = m.Env.PyList_Append(m, f, s)
	a = m.M
	if eK == -1 {
		goto U
	}
	goto bc
aR:
	cM = 0
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[130])))
	ax = Fn8228(m, C, eS, 1, cM)
	a = m.M
	if ax == 0 {
		v = C
		w = cM
		x = 1065
		y = 0
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(cN <= 1073741823) {
		l = ax
		ae = aw
		goto g
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		l = ax
		ae = aw
		goto g
	}
	cP = ax
	cQ = aw
	cR = C
	goto S
aQ:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)+56))
	if a9 == 0 {
		goto ah
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if eV == 0 {
		goto ah
	}
	cU = m.G5
	af = m.Env.PySlice_New(m, l, cU, cU)
	a = m.M
	if af == 0 {
		goto ai
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ba = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cV {
		goto aj
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cW
	if cW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	if ba == 0 {
		n = l
		o = c
		p = f
		h = D
		t = E
		i = S
		q = k
		j = 0
		goto a
	}
	F = m.Env.PyList_New(m, int32(1))
	a = m.M
	if F != 0 {
		goto bg
	}
	n = l
	o = c
	p = f
	h = D
	t = E
	i = S
	q = k
	j = 0
	goto a
ai:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	v = l
	w = D
	x = E
	y = cX
	goto b
ah:
	eX = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX
	eY = m.G1
	eZ = m.G10
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+67404, b+32)
	a = m.M
	goto ai
bg:
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(e2))) = ba
	T = m.Env.PyNumber_Add(m, F, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	if T == 0 {
		n = l
		o = c
		p = f
		h = D
		t = E
		i = S
		q = k
		j = F
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[131])))
	bb = m.Env.PyUnicode_Join(m, e4, T)
	a = m.M
	if bb == 0 {
		n = l
		o = c
		p = f
		h = D
		t = E
		i = S
		q = k
		j = 0
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	e5 = m.G30
	e6 = m.G31
	if ae != 0 {
		goto bh
	}
	ag = e5
bi:
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	ah = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ah == 0 {
		n = l
		o = c
		p = f
		h = D
		t = E
		i = S
		q = k
		j = bb
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	az = l
	aA = ah
	aB = c
	aC = f
	aD = k
	goto E
bh:
	ag = e6
	goto bi
}
func Fn8807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, W, a6, w, X, D, Y, E, Z, a7, a8, F, aa, G, ab int32
	var x, a9, ba, bb, bc, bd, ac, H, I, ad, be, ae, af, J, o, p int32
	var bf, bg, bh, bi, ag, bj, ah, r, f, bk, ai, bl, bm, c, aj, ak int32
	var bn, bo, bp, bq, al, am, an, i, ao, br, K, ap, bs, bt, d, aq int32
	var bu, L, bv, s, ar, as, bw, bx, by, at, g, bz, bA, N, O, au int32
	var av, aw, ax, t, ay, q, az, h, aA, aB, aC, aD, aE, bB, bC, aF int32
	var e, aG, aH, bD, aI, bE, bF, aJ, bG, bH, aK, aL, aM, aN, aO, P int32
	var Q, R, S, T, U, V, aP, j, k, l, n, aQ, aR, aS, aT, aU int32
	var aV, y, aW, aX, z, aY, aZ, u, A, bI, bJ, bK, B, a0, a1, C int32
	var a2, a3, a4, v int32
	var bL int64
	_, _ = bb, bK
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bL = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 68464
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+98279, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a4 = m.G1
	Fn8725(m, a4+68411, 318, a4+801)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 68464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+98279, b+32)
	a = m.M
	goto c
E:
	u = o + 2
	goto a
F:
	u = o + 3
	goto a
f:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[135])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto G
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	c = bl
H:
	aj = 329
	if c != 0 {
		goto I
	}
	ak = 0
	P = ak
	Q = ak
	R = aj
q:
	S = 0
	T = P
	U = Q
	V = R
r:
	aP = m.G1
	Fn8725(m, aP+68411, V, aP+801)
	a = m.M
	j = S
	k = T
	l = U
	n = 0
h:
	if k == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		v = n
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		v = n
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		v = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = n
	goto e
s:
	ac = (2 - l2) & 3
	if ac == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	ad = ac
K:
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if be == 0 {
		u = H
		goto a
	}
	ae = H + 1
	af = ad + -1
	if af != 0 {
		H = ae
		I = I + 4
		ad = af
		goto K
	}
	J = ae
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = J
	p = b + 56 + J<<2
L:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if bf == 0 {
		u = o
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bg != 0 {
		goto M
	}
	u = o + 1
	goto a
B:
	bc = m.G1
	bd = Fn8772(m, l3, X, b+64, b+56, l2, w, bc+68464)
	a = m.M
	if bd < 0 {
		goto c
	}
	goto s
o:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a7 = m.G1
	a8 = Fn8772(m, l3, X, b+64, b+56, l2, w, a7+68464)
	a = m.M
	if a8 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto p
M:
	bh = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bh == 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bi == 0 {
		goto F
	}
	ag = o + 4
	if ag != 2 {
		o = ag
		p = p + 16
		goto L
	}
	goto f
G:
	bm = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	c = bm
	goto H
I:
	bn = m.G31
	if c == bn {
		goto t
	}
	bo = m.G30
	if c == bo {
		goto t
	}
	bp = m.G5
	if c != bp {
		goto R
	}
t:
	bq = m.G31
	an = base.B2i32(c == bq)
S:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if an != 0 {
		goto T
	}
	if 1073741823 < i {
		goto u
	}
	ao = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	br = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[136])))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		d = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[136])))
	d = bt
b:
	aq = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[137])))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[138])))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, L, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		g = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
	g = s
v:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G43
	if bz == bA {
		goto V
	}
	t = g
	ay = b + 68
	q = 0
	az = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	h = Fn8752(m, t, ay, az)
	a = m.M
	if q == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if h == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aF = 0
	e = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if e != 0 {
		goto Y
	}
	S = aF
	T = d
	U = h
	V = 332
	goto r
n:
	P = d
	Q = 0
	R = 330
	goto q
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	P = 0
	Q = al
	R = aj
	goto q
R:
	al = 0
	am = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if am < al {
		goto Z
	}
	an = am
	goto S
T:
	if 1073741823 < i {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
U:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto aa
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	at = Fn8727(m, L)
	a = m.M
	if at == 0 {
		goto n
	}
	g = at
	goto v
V:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	t = N
	ay = b + 64
	q = O
	az = 3
	goto W
Y:
	bD = m.G5
	if e != bD {
		goto ad
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = m.G5
	if aI <= 1073741823 {
		goto ae
	}
	j = bE
	k = d
	l = h
	n = r
	goto h
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aK = m.Env.PyObject_VectorcallMethod(m, bH, b+64, int32(-2147483645), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if aK == 0 {
		goto ag
	}
	j = e
	k = d
	l = h
	n = aK
	goto h
ae:
	*(*int32)(unsafe.Add(a, uint32(r))) = aI + 1
	bF = m.G5
	j = bF
	k = d
	l = h
	n = r
	goto h
ag:
	S = e
	T = d
	U = h
	V = 335
	goto r
}
func Fn9395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cY, c, cZ, ak, al, aB, c0, c1, I, Y, c2, c3, c4, Z, aC int32
	var b, c5, aD, c6, aE, c7, aa, c8, c9, da, aF, aG, db, h, aH, dc int32
	var dd, aI, de, aJ, df, dg, dh, di, g, am, aK, aL, aM, dj, dk, v int32
	var dl, dm, dn, do, dp, an, aN, aO, dq, aP, dr, aQ, ds, dt, w, du int32
	var aR, dv, aS, dw, dx, i, aT, aU, aV, dy, dz, aW, aX, ao, s, dA int32
	var aY, aZ, dB, dC, a0, a1, a2, dD, dE, dF, dG, a3, a4, ab, a5, a6 int32
	var a7, a8, a9, ba, dH, bb, dI, bc, dJ, dK, J, bd, be, bf, dL, bg int32
	var dM, bh, dN, dO, n, ap, bi, bj, dP, dQ, t, bk, aq, bl, bm, bn int32
	var dR, dS, dT, dU, bo, bp, bq, br, bs, dV, bt, dW, bu, dX, dY, o int32
	var dZ, d0, d1, d2, bv, bw, bx, by, bz, d3, bA, d4, bB, d5, d6, d int32
	var B, d7, bC, d8, bD, d9, ea, j, ar, bE, eb, ec, bF, bG, bH, ed int32
	var as, ac, bI, C, e, bJ, bK, bL, bM, S, ee, bN, bO, ef, bP, at int32
	var bQ, bR, eg, eh, ei, ej, U, au, bS, bT, ek, bU, bV, bW, V, av int32
	var bX, bY, ad, el, bZ, b0, b1, b2, em, en, eo, aw, ep, eq, b3, b4 int32
	var er, W, ax, b5, b6, p, b7, es, b8, et, b9, eu, ev, f, ew, ca int32
	var ex, cb, ey, ez, k, cc, eA, eB, cd, ce, cf, eC, ae, ay, cg, l int32
	var eD, eE, ch, af, ci, eF, eG, eH, eI, ag, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, eJ, cu, eK, cv, eL, eM, q, cw, cx, cy, eN int32
	var eO, ah, cz, az, cA, cB, cC, cD, cE, cF, cG, cH, x, u, y, z int32
	var A, cI, cJ, D, E, F, G, cK, cL, K, L, N, O, P, Q, cM int32
	var cN, R, ai, cO, cP, cQ, cR, r, cS, T, cT, cU, H, aj, cV, cW int32
	var cX, X int32
	var eP int64
	_, _ = c4, da
	aA = 0
	cY = m.G0
	c = cY - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aA
	cZ = m.G1
	eP = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eP
	if l3 == aA {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto d
	}
	if ak == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 64798
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 98896
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, aa+98279, c)
	a = m.M
d:
	cX = m.G1
	Fn9254(m, cX+64769, 433, cX+1766)
	a = m.M
	X = 0
h:
	m.G0 = c + 64
	return X
A:
	if h != 0 {
		goto af
	}
	aH = m.G1
	Fn9254(m, aH+64769, 434, aH+1766)
	a = m.M
	H = 0
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aj == 0 {
		X = H
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		X = H
		goto h
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		X = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	X = H
	goto h
ag:
	db = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	h = db
	goto A
ah:
	if I == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
p:
	c5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[142])))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aE == 0 {
		goto ag
	}
	c7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	h = c7
	goto A
y:
	if l2 != 1 {
		goto ae
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	b = Z
	goto p
z:
	c0 = m.G1
	c1 = Fn9343(m, l3, l1+l2<<2, c+56, c+52, l2, ak, c0+64798)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if c1 < 0 {
		goto ah
	}
	if l2 != 0 {
		b = I
		goto p
	}
	if I != 0 {
		b = I
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y + 64798
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y + 98896
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Y+98279, c+32)
	a = m.M
	goto d
ad:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = al
	goto z
af:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dd = m.G20
	if dc != dd {
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	de = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aI <= de>>1 {
		goto al
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(df+aJ<<2)))
	g = dg
B:
	if g != 0 {
		goto am
	}
	am = 0
	x = am
	u = h
	y = am
	z = am
	A = 434
c:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if y == 0 {
		K = x
		L = z
		N = A
		goto f
	}
	D = x
	E = y
	F = z
	G = A
g:
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		K = D
		L = F
		N = G
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		K = D
		L = F
		N = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	K = D
	L = F
	N = G
f:
	if K == 0 {
		R = L
		ai = N
		goto q
	}
	O = K
	P = L
	Q = N
j:
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cM {
		R = P
		ai = Q
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cN
	if cN != 0 {
		R = P
		ai = Q
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	R = P
	ai = Q
q:
	if R == 0 {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	cQ = m.G1
	Fn9254(m, cQ+64769, ai, cQ+1766)
	a = m.M
	cR = 0
	if g != 0 {
		T = cR
		goto k
	}
	H = cR
	goto i
ak:
	di = Fn9397(m, h)
	a = m.M
	g = di
	goto B
al:
	dh = Fn9396(m, h)
	a = m.M
	g = dh
	goto B
k:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		H = T
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		H = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = T
	goto i
a:
	cS = m.G1
	Fn9254(m, cS+64769, r, cS+1766)
	a = m.M
	T = 0
	goto k
am:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aM = 435
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[143])))
	v = m.Env.PyObject_RichCompare(m, g, dk, int32(3))
	a = m.M
	if v == 0 {
		r = aM
		goto a
	}
	dl = m.G31
	if v == dl {
		goto E
	}
	dm = m.G30
	if v == dm {
		goto E
	}
	dn = m.G5
	if v != dn {
		goto an
	}
E:
	do = m.G31
	an = base.B2i32(v == do)
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if an < 0 {
		r = aM
		goto a
	}
	if an == 0 {
		goto l
	}
	dq = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[142])))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if aQ == 0 {
		goto ap
	}
	ds = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, b, aP)
	a = m.M
	w = ds
aq:
	if w != 0 {
		goto ar
	}
	r = 436
	goto a
an:
	dp = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	an = dp
	goto ao
l:
	dH = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[142])))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bc == 0 {
		goto as
	}
	dJ = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, b, bb)
	a = m.M
	J = dJ
at:
	if J != 0 {
		goto au
	}
	r = 437
	goto a
ap:
	dt = m.Env.PyObject_GetAttr(m, b, aP)
	a = m.M
	w = dt
	goto aq
ar:
	du = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[144])))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if aS == 0 {
		goto av
	}
	dw = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, w, aR)
	a = m.M
	i = dw
aw:
	if i != 0 {
		goto ax
	}
	aT = 0
	D = aT
	E = w
	F = aT
	G = 436
	goto g
av:
	dx = m.Env.PyObject_GetAttr(m, w, aR)
	a = m.M
	i = dx
	goto aw
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto G
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dz = m.G21
	if dy != dz {
		goto ay
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		s = g
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
	s = g
H:
	dA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dA)+64))
	if aY == 0 {
		goto az
	}
	aZ = 436
	dB = m.G1
	dC = m.Env.Py_EnterRecursiveCall(m, dB+15237)
	a = m.M
	if dC == 0 {
		goto aA
	}
	a0 = 0
	x = a0
	u = i
	y = s
	z = a0
	A = aZ
	goto c
ay:
	aX = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if aX != 0 {
		s = aX
		goto H
	}
	ao = 0
	x = ao
	u = i
	y = ao
	z = ao
	A = 436
	goto c
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto l
az:
	a3 = 0
	a4 = m.Env.PyObject_Call(m, i, s, a3)
	a = m.M
	if a4 != 0 {
		ab = a4
		goto I
	}
	x = a3
	u = i
	y = s
	z = 0
	A = 436
	goto c
aA:
	a1 = 0
	a2 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, i, s, a1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		ab = a2
		goto I
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD != 0 {
		goto aB
	}
	dE = m.G1
	dF = m.G12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+46857)
	a = m.M
aB:
	x = a1
	u = i
	y = s
	z = 0
	A = aZ
	goto c
as:
	dK = m.Env.PyObject_GetAttr(m, b, bb)
	a = m.M
	J = dK
	goto at
au:
	bd = m.Env.PyObject_Size(m, J)
	a = m.M
	if bd == -1 {
		O = J
		P = 0
		Q = 437
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto L
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	if bd < 1 {
		goto e
	}
	dL = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[142])))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bh == 0 {
		goto aC
	}
	dN = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	n = dN
aD:
	ap = 438
	if n == 0 {
		r = ap
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aE:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	t = m.Env.PyObject_VectorcallMethod(m, dQ, c+56, int32(-2147483647), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto s
	}
	aq = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		bm = aq
		goto aF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl
aF:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if t == 0 {
		r = ap
		goto a
	}
	dR = m.G31
	if t == dR {
		goto M
	}
	dS = m.G30
	if t == dS {
		goto M
	}
	dT = m.G5
	if t != dT {
		goto aG
	}
M:
	dU = m.G31
	bq = base.B2i32(t == dU)
aH:
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if bq == 0 {
		goto O
	}
	dV = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[146])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bu == 0 {
		goto aI
	}
	dX = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, b, bt)
	a = m.M
	o = dX
aJ:
	if o == 0 {
		r = ap
		goto a
	}
	dZ = m.G31
	if o == dZ {
		goto P
	}
	d0 = m.G30
	if o == d0 {
		goto P
	}
	d1 = m.G5
	if o != d1 {
		goto aK
	}
P:
	d2 = m.G31
	bx = base.B2i32(o == d2)
aL:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if bx == 0 {
		goto O
	}
	d3 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[146])))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bB == 0 {
		goto aM
	}
	d5 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, b, bA)
	a = m.M
	d = d5
aN:
	if d != 0 {
		goto aO
	}
	r = 439
	goto a
e:
	eJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[142])))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if cv == 0 {
		goto aP
	}
	eL = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, b, cu)
	a = m.M
	q = eL
aQ:
	cw = 442
	if q == 0 {
		r = cw
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cx + 1
aR:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cy
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	ah = m.Env.PyObject_VectorcallMethod(m, eO, c+56, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto t
	}
	az = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		cB = az
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA
aS:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if ah == 0 {
		r = cw
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
R:
	cF = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < cG {
		T = cF
		goto k
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG + 1
	T = cH
	goto k
aC:
	dO = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	n = dO
	goto aD
aG:
	bo = 0
	bp = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bo <= bp {
		bq = bp
		goto aH
	}
	K = t
	L = bo
	N = 438
	goto f
S:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	goto e
m:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto e
	}
	ct = d
	goto S
u:
	D = d
	E = e
	F = 0
	G = 439
	goto g
O:
	es = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[146])))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if b9 == 0 {
		goto aT
	}
	eu = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, b, b8)
	a = m.M
	f = eu
aU:
	if f != 0 {
		goto aV
	}
	r = 441
	goto a
aI:
	dY = m.Env.PyObject_GetAttr(m, b, bt)
	a = m.M
	o = dY
	goto aJ
aK:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aL
	}
	K = o
	L = bv
	N = 438
	goto f
aM:
	d6 = m.Env.PyObject_GetAttr(m, b, bA)
	a = m.M
	d = d6
	goto aN
aO:
	B = Fn9350(m, d, -1, 1)
	a = m.M
	if B == 0 {
		O = d
		P = 0
		Q = 439
		goto j
	}
	d7 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[142])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bD == 0 {
		goto aW
	}
	d9 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, b, bC)
	a = m.M
	j = d9
aX:
	ar = 439
	bE = 0
	if j != 0 {
		goto aY
	}
	x = d
	u = B
	y = 0
	z = bE
	A = ar
	goto c
aW:
	ea = m.Env.PyObject_GetAttr(m, b, bC)
	a = m.M
	j = ea
	goto aX
aY:
	eb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ec = m.G17
	if eb != ec {
		goto aZ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if bF <= 1073741823 {
		goto a0
	}
	C = j
v:
	e = m.Env.PyNumber_InPlaceAdd(m, B, C)
	a = m.M
	if e != 0 {
		goto a1
	}
	x = d
	u = B
	y = 0
	z = C
	A = ar
	goto c
U:
	if 1073741823 < as {
		C = ac
		goto v
	}
	bI = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		C = ac
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = ac
	goto v
aZ:
	bH = m.Env.PyObject_Str(m, j)
	a = m.M
	if bH == 0 {
		x = d
		u = B
		y = j
		z = bE
		A = ar
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	as = ed
	ac = bH
	goto U
a0:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	as = bG
	ac = j
	goto U
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G20
	if S != ee {
		goto a2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
a3:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = ef + bN<<2 + -4
	at = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = e
	bQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto m
b:
	b7 = 0
	if b7 <= p {
		goto m
	}
	D = d
	E = e
	F = b7
	G = 439
	goto g
n:
	W = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if W == 0 {
		goto u
	}
	ax = m.Env.PyObject_SetItem(m, d, W, e)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		p = ax
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		p = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	p = ax
	goto b
a2:
	eg = m.G9
	if S != eg {
		goto a4
	}
	eh = m.G9
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+56))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	U = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if U == 0 {
		goto u
	}
	au = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, d, U, e)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		p = au
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		p = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	p = au
	goto b
a4:
	ek = *(*int32)(unsafe.Add(a, uint32(S)+84))
	bU = ek & 96
	if bU == 32 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if bV == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if bW == 0 {
		goto w
	}
	V = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if V == 0 {
		goto u
	}
	av = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, d, V, e)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		p = av
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		p = av
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	p = av
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if ad == 0 {
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if el == 0 {
		goto X
	}
	bZ = -1
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b0 == 0 {
		aw = bZ
		goto Y
	}
	b1 = 0
	b2 = m.T0[b0].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b2 < b1 {
		goto a5
	}
	aw = b2 + -1
Y:
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, d, aw, e)
	a = m.M
	p = eq
	goto b
X:
	if bU != 32 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if b3 == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if b4 == 0 {
		goto n
	}
	er = Fn9398(m, d, b4, -1, e)
	a = m.M
	p = er
	goto b
a5:
	em = m.G44
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_ExceptionMatches(m, en)
	a = m.M
	if eo == 0 {
		D = d
		E = e
		F = b1
		G = 439
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aw = bZ
	goto Y
aT:
	ev = m.Env.PyObject_GetAttr(m, b, b8)
	a = m.M
	f = ev
	goto aU
aV:
	ew = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[142])))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cb == 0 {
		goto a6
	}
	ey = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b, ca)
	a = m.M
	k = ey
a7:
	cc = 441
	if k != 0 {
		goto a8
	}
	O = f
	P = 0
	Q = cc
	goto j
a6:
	ez = m.Env.PyObject_GetAttr(m, b, ca)
	a = m.M
	k = ez
	goto a7
a8:
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eB = m.G17
	if eA != eB {
		goto a9
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if cd <= 1073741823 {
		goto ba
	}
	l = k
x:
	eD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G20
	if eD != eE {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ch <= af {
		goto Z
	}
	if af <= ch>>1 {
		goto Z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ci + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af + 1
	eF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(eF+af<<2))) = l
o:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto e
	}
	ct = l
	goto S
ab:
	if 1073741823 < ay {
		l = ae
		goto x
	}
	cg = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cg
	if cg != 0 {
		l = ae
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = ae
	goto x
a9:
	cf = m.Env.PyObject_Str(m, k)
	a = m.M
	if cf != 0 {
		goto bd
	}
	D = f
	E = k
	F = 0
	G = 441
	goto g
ba:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	ae = k
	ay = ce
	goto ab
bd:
	eC = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = cf
	ay = eC
	goto ab
be:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto o
ac:
	O = f
	P = l
	Q = cc
	goto j
bb:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	ag = m.Env.PyObject_VectorcallMethod(m, eI, c+56, int32(-2147483646), int32(0))
	a = m.M
	if ag != 0 {
		goto be
	}
	goto ac
Z:
	eG = m.Env.PyList_Append(m, f, l)
	a = m.M
	if eG < 0 {
		goto ac
	}
	goto o
aP:
	eM = m.Env.PyObject_GetAttr(m, b, cu)
	a = m.M
	q = eM
	goto aQ
}
