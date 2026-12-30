//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p68"
	"unsafe"
)

func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 24968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 30144
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, H+122397, b)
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
	Fn388(m, cy+24949, 822, cy+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 24968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 30144
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, P+122397, b+32)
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
	aL = Fn399(m, z, aI, aJ)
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
	Fn388(m, cj+24949, e, cj+2351)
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
	cG = Fn524(m, l3, ap, b+80, aa, b+64, l2, G, cF+24968, aa)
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
	cB = Fn524(m, l3, ap, b+80, W, b+64, l2, G, cA+24968, W)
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
	aD = Fn410(m, af)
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
	bi = Fn410(m, ai)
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
	bv = Fn410(m, aj)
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
	C = Fn382(m, dJ)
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
	D = Fn382(m, dT)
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
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 113149
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 30144
	dd = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto af
	}
	aY = K + 6181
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
	dg = m.Env.PyErr_Format(m, df, K+122397, b)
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
	Fn388(m, c3+113094, 1516, c3+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 113149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 30144
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, al+122397, b+32)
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
	az = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[12])))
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
	d = Fn399(m, N, ba, bb)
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
	Fn388(m, cJ+113094, i, cJ+2351)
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
	c6 = Fn524(m, l3, l1+l2<<2, b+64, au, b+80, l2, aq, c5+113149, au)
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
	aY = K + 7131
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
	a5 = Fn410(m, az)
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
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[13])))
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
	bw = Fn399(m, P, bt, bu)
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[14])))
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
	bo = Fn410(m, aC)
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[15])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[18])))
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
	R = Fn382(m, d8)
	a = m.M
	if R == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	ce = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[19])))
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
	bY = Fn410(m, aF)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[16])))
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
	n = Fn538(m, G, 1, 0)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[17])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[20])))
	S = Fn382(m, ec)
	a = m.M
	if S == 0 {
		Z = 1537
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	cl = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[21])))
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
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 33316
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 122975
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, Z+122397, b)
	a = m.M
c:
	dy = m.G1
	Fn1370(m, dy+33302, 1122, dy+2711)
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
	Fn1370(m, dn+33302, k, dn+2711)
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
	bk = Fn1373(m, ax)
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
	dC = Fn1495(m, l3, l1+l2<<2, b+64, aw, b+60, l2, au, dB+33316, aw)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 33316
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 122975
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, X+122397, b+32)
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
	bu = Fn1373(m, ay)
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
	bW = Fn1373(m, az)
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
	R = Fn1362(m, Q, b8, b9)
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
	b3 = Fn1373(m, aD)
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
	ci = Fn1373(m, aG)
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
	ct = Fn1362(m, T, cr, cs)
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
	af = Fn1544(m, b+64, 3, fy+fz+1, cQ<<(uint(cR)%32)>>(uint(cS)%32)+int32(uint32(cQ)>>(uint(cT)%32))&cU|(cP<<(uint(cR)%32)>>(uint(cS)%32)+int32(uint32(cP)>>(uint(cT)%32))&cU))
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
func Fn1984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, c8, b, c9, aI, aJ, a9, da, db, p, ah, dc, dd, de, ai, ba int32
	var d, q, df, dg, dh, di, v, aj, dj, dk, dl, bb, bc, bd, be, bf int32
	var ak, dm, dn, do, bg, dp, bh, dq, dr, w, bi, bj, ds, bk, dt, bl int32
	var du, bm, dv, dw, l, aK, al, dx, bn, dy, bo, dz, dA, h, bp, bq int32
	var aL, dB, br, bs, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, am int32
	var dN, aM, an, bt, j, bu, dO, dP, dQ, bv, A, bw, bx, dR, dS, dT int32
	var B, dU, by, bz, bA, ao, C, bB, bC, bD, D, dV, dW, c, bE, bF int32
	var bG, dX, aN, dY, E, bH, bI, dZ, d0, d1, bJ, r, bK, bL, bM, bN int32
	var d2, aO, d3, F, bO, bP, d4, d5, d6, aP, d7, bQ, d8, bR, d9, ea int32
	var x, eb, bS, ec, bT, ed, ee, i, bU, aQ, bV, bW, aR, ef, bX, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, ap, bY, bZ, aS, er, es int32
	var y, b0, b1, et, b2, eu, b3, ev, ew, b4, b5, b6, b7, b8, ex, ey int32
	var G, H, I, aT, b9, ca, aU, ez, eA, J, cb, cc, aq, K, cd, ce int32
	var ar, eB, eC, aV, L, cf, cg, aW, aX, aY, ch, ci, n, as, at, eD int32
	var k, cj, ck, aZ, cl, cm, cn, eE, eF, eG, eH, co, cp, cq, cr, cs int32
	var ct, eI, eJ, eK, eL, N, eM, O, a0, cu, cv, eN, cw, eO, cx, eP int32
	var eQ, o, a1, P, eR, au, eS, eT, eU, cy, z, cz, cA, eV, eW, Q int32
	var cB, cC, eX, eY, eZ, R, av, cD, cE, cF, cG, cH, aw, S, cI, cJ int32
	var a2, cK, cL, ax, ay, az, cM, cN, cO, cP, cQ, cR, T, U, V, cS int32
	var cT, e, f, g, a3, a4, a5, a6, W, X, Y, Z, aa, aA, cU, cV int32
	var aB, aC, aD, aE, aF, cW, cX, ab, ac, s, aG, cY, cZ, c0, a7, ad int32
	var ae, af, c1, c2, t, u, c3, c4, aH, c5, c6, c7, ag int32
	var e0 int64
	_, _ = de, dl
	a8 = 0
	c8 = m.G0
	b = c8 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	c9 = m.G1
	e0 = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	if l3 == a8 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto b
	}
	if aI == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 122975
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aj+122397, b)
	a = m.M
b:
	c7 = m.G1
	Fn1878(m, c7+108885, 40, c7+1152)
	a = m.M
	ag = 0
d:
	m.G0 = b + 80
	return ag
e:
	if t == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH == 0 {
		ag = u
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c5 {
		ag = u
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c6
	if c6 != 0 {
		ag = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ag = u
	goto d
j:
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c1 {
		t = ad
		u = af
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2
	if c2 != 0 {
		t = ad
		u = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	t = ad
	u = af
	goto e
f:
	if s == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	c0 = m.G1
	Fn1878(m, c0+108885, aG, c0+1152)
	a = m.M
	a7 = 0
	if ac == a7 {
		t = ab
		u = a7
		goto e
	}
	ad = ab
	ae = ac
	af = a7
	goto j
x:
	cW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cW {
		ab = aB
		ac = aC
		s = aE
		aG = aF
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cX
	if cX != 0 {
		ab = aB
		ac = aC
		s = aE
		aG = aF
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ab = aB
	ac = aC
	s = aE
	aG = aF
	goto f
g:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if Y == 0 {
		ab = W
		ac = X
		s = Z
		aG = aa
		goto f
	}
	aB = W
	aC = X
	aD = Y
	aE = Z
	aF = aa
	goto x
m:
	W = a3
	X = a4
	Y = 0
	Z = a5
	aa = a6
	goto g
a:
	a3 = e
	a4 = f
	a5 = 0
	a6 = g
	goto m
n:
	cS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cS {
		e = q
		f = T
		g = V
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cT
	if cT != 0 {
		e = q
		f = T
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = q
	f = T
	g = V
	goto a
y:
	do = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[40])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bh == 0 {
		goto ad
	}
	dq = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, d, bg)
	a = m.M
	w = dq
ae:
	if w != 0 {
		goto af
	}
	e = q
	f = 0
	g = 44
	goto a
ag:
	bd = m.Env.PyObject_IsInstance(m, d, v)
	a = m.M
	if bd != -1 {
		goto ah
	}
	T = 0
	U = v
	V = 43
	goto n
ai:
	if p == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
o:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[39])))
	if dg == q {
		goto y
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[45])))
	v = Fn1870(m, di)
	a = m.M
	if v != 0 {
		goto ag
	}
	e = q
	f = 0
	g = 43
	goto a
v:
	if l2 != 1 {
		goto ac
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ba + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	d = ai
	goto o
w:
	da = m.G1
	db = Fn1978(m, l3, l1+l2<<2, b+64, b+52, l2, aI, da+109232)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if db < 0 {
		goto ai
	}
	if l2 != 0 {
		d = p
		goto o
	}
	if p != 0 {
		d = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 122975
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ah+122397, b+32)
	a = m.M
	goto b
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a9 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	goto w
ah:
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if bd != 0 {
		goto y
	}
	ak = 0
	dm = m.G23
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	Fn1912(m, dn, ak, ak)
	a = m.M
	e = ak
	f = ak
	g = 43
	goto a
ad:
	dr = m.Env.PyObject_GetAttr(m, d, bg)
	a = m.M
	w = dr
	goto ae
af:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	ds = m.G5
	if w == ds {
		goto al
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	dt = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[46])))
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bm == bk {
		goto am
	}
	dv = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	l = dv
an:
	aK = 46
	al = 0
	if l == al {
		H = al
		I = aK
		goto c
	}
	dx = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[47])))
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bo == 0 {
		goto ao
	}
	dz = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l, bn)
	a = m.M
	h = dz
ap:
	if h == 0 {
		cN = l
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dB = m.G17
	if aL != dB {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if br <= 1073741823 {
		goto ar
	}
	j = h
p:
	bu = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = Fn1985(m, b+64, dQ+30, bv<<25>>31+int32(uint32(bv)>>2)&7)
	a = m.M
	if A == 0 {
		cN = j
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	dS = m.G6
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	B = Fn1877(m, dT, b+60, -2147483647)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1860(m, dU)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	ao = 45
	if B == 0 {
		H = by
		I = ao
		goto c
	}
	C = 0
	Fn1912(m, B, C, C)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		H = C
		I = ao
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		H = C
		I = ao
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = 0
	f = C
	g = ao
	goto a
F:
	W = cO
	X = cP
	Y = cQ
	Z = 0
	aa = cR
	goto g
B:
	cO = 0
	cP = al
	cQ = cN
	cR = aK
	goto F
h:
	cM = 0
	W = cM
	X = ax
	Y = cM
	Z = ay
	aa = az
	goto g
G:
	ax = c
	ay = D
	az = 50
	goto h
q:
	cK = m.G1
	Fn1878(m, cK+108885, a2, cK+1152)
	a = m.M
	cL = 0
	ad = cL
	ae = c
	af = cL
	goto j
r:
	a2 = 51
	goto q
H:
	eB = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eC = m.G43
	if eB == eC {
		goto as
	}
	n = 0
	as = b + 68
	at = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	eD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn1877(m, eD, as, at)
	a = m.M
	if n == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cl {
		goto I
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cm
	if cm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	if k == cn {
		goto r
	}
	eE = m.G31
	if k == eE {
		goto J
	}
	eF = m.G30
	if k == eF {
		goto J
	}
	eG = m.G5
	if k != eG {
		goto at
	}
J:
	eH = m.G31
	cp = base.B2i32(k == eH)
au:
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto K
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	if cp == cs {
		goto av
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ
	eK = m.G10
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	N = Fn1877(m, eL, b+68, -2147483647)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1860(m, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ct
	if N != 0 {
		goto aw
	}
	a2 = 52
	goto q
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	J = Fn1877(m, eA, b+68, -2147483647)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto M
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	aq = 64
	if J == 0 {
		e = aU
		f = c
		g = aq
		goto a
	}
	K = 0
	Fn1912(m, J, K, K)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		e = K
		f = c
		g = aq
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	if ce != 0 {
		e = K
		f = c
		g = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = K
	f = c
	g = aq
	goto a
c:
	e = 0
	f = H
	g = I
	goto a
al:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
ay:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483647), D)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if c != 0 {
		goto az
	}
	ax = 0
	ay = D
	az = 49
	goto h
am:
	dw = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	l = dw
	goto an
ao:
	dA = m.Env.PyObject_GetAttr(m, l, bn)
	a = m.M
	h = dA
	goto ap
O:
	if 1073741823 < aM {
		j = an
		goto p
	}
	bt = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		j = an
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = an
	goto p
aq:
	dC = m.G36
	if aL != dC {
		goto aA
	}
	dD = m.G36
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	am = dF
P:
	if am == 0 {
		ax = al
		ay = h
		az = aK
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = dN
	an = am
	goto O
ar:
	bs = br + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	aM = bs
	an = h
	goto O
aA:
	dG = m.G35
	if aL == dG {
		dH = m.G35
		dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
		dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		am = dJ
		goto P
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[51])))
	dM = m.Env.PyObject_Format(m, h, dL)
	a = m.M
	am = dM
	goto P
az:
	bG = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[42])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[43])))
	dY = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aN, dY)
	a = m.M
	if E == 0 {
		goto aB
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		r = E
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bH + 1
	r = E
Q:
	bK = m.Env.PyObject_IsInstance(m, c, r)
	a = m.M
	if bK != -1 {
		goto aC
	}
	T = c
	U = r
	V = 50
	goto n
aB:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aD
	}
	dZ = m.G11
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bI, d0)
	a = m.M
	if d1 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bJ = Fn1881(m, aN)
	a = m.M
	if bJ == 0 {
		goto G
	}
	r = bJ
	goto Q
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	if bK != 0 {
		goto aE
	}
	bN = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[42])))
	aO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[52])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aO, d3)
	a = m.M
	if F == 0 {
		goto aF
	}
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bO + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	ar = F
	goto H
aE:
	if c != d {
		goto aH
	}
	d7 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[46])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bR == 0 {
		goto aI
	}
	d9 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	x = d9
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if x != 0 {
		goto aK
	}
	a2 = 65
	goto q
aF:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto S
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bP, d5)
	a = m.M
	if d6 != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto r
S:
	aP = Fn1881(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	if aP != 0 {
		ar = aP
		goto H
	}
	goto r
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[53])))
	G = Fn1986(m, b+76, ey)
	a = m.M
	if G != 0 {
		goto ax
	}
	H = c
	I = bU
	goto c
aH:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aM:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, es, b+64, int32(-2147483647), aS)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if y != 0 {
		goto aN
	}
	e = aS
	f = c
	g = 70
	goto a
aI:
	ea = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	x = ea
	goto aJ
aK:
	eb = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[47])))
	ec = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bT == 0 {
		goto aO
	}
	ed = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, x, bS)
	a = m.M
	i = ed
aP:
	bU = 65
	if i == 0 {
		ax = c
		ay = D
		az = bU
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bV {
		goto W
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bW
	if bW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ef = m.G17
	if aR != ef {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bX + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto T
aO:
	ee = m.Env.PyObject_GetAttr(m, x, bS)
	a = m.M
	i = ee
	goto aP
aQ:
	eg = m.G36
	if aR != eg {
		goto aS
	}
	eh = m.G36
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+44))
	ej = m.T0[ei].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ap = ej
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	if ap != 0 {
		goto T
	}
	bY = 0
	aB = bY
	aC = c
	aD = i
	aE = bY
	aF = 65
	goto x
aS:
	ek = m.G35
	if aR == ek {
		el = m.G35
		em = *(*int32)(unsafe.Add(a, uint32(el)+44))
		en = m.T0[em].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ap = en
		goto X
	}
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[51])))
	eq = m.Env.PyObject_Format(m, i, ep)
	a = m.M
	ap = eq
	goto X
aN:
	et = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[40])))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if b3 == 0 {
		goto aT
	}
	ev = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, d, b2, c)
	a = m.M
	b4 = ev
aU:
	b5 = 0
	if b5 <= b4 {
		goto aV
	}
	W = y
	X = c
	Y = 0
	Z = b5
	aa = 71
	goto g
aT:
	ew = m.Env.PyObject_SetAttr(m, d, b2, c)
	a = m.M
	b4 = ew
	goto aU
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b6 + 1
aW:
	ad = y
	ae = c
	af = y
	goto j
as:
	aV = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cf + 1
aX:
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cg + 1
aY:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aX = 2
	aY = b + 64
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ch {
		n = L
		as = aY
		at = aX
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ci
	if ci != 0 {
		n = L
		as = aY
		at = aX
		goto s
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	n = L
	as = aY
	at = aX
	goto s
at:
	co = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= co {
		cp = co
		goto au
	}
	T = c
	U = k
	V = 51
	goto n
av:
	eN = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[46])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cx == 0 {
		goto aZ
	}
	eP = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	o = eP
a0:
	a1 = 60
	P = 0
	if o == P {
		e = P
		f = c
		g = a1
		goto a
	}
	eR = m.G1
	au = m.Env.PyObject_Repr(m, o)
	a = m.M
	if au == 0 {
		a3 = P
		a4 = c
		a5 = o
		a6 = a1
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[51])))
	eT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eU = m.G17
	if eT == eU {
		z = au
		goto a1
	}
	cy = Fn1987(m, au, eS)
	a = m.M
	if cy == 0 {
		a3 = P
		a4 = c
		a5 = o
		a6 = a1
		goto m
	}
	z = cy
a1:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[54])))
	Q = m.Env.PyUnicode_Concat(m, eW, z)
	a = m.M
	if Q != 0 {
		goto a2
	}
	cO = P
	cP = c
	cQ = z
	cR = 59
	goto F
aw:
	O = 0
	Fn1912(m, N, O, O)
	a = m.M
	a0 = 52
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		e = O
		f = c
		g = a0
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cv
	if cv != 0 {
		e = O
		f = c
		g = a0
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = O
	f = c
	g = a0
	goto a
aZ:
	eQ = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	o = eQ
	goto a0
a2:
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eX
	eY = m.G10
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	R = Fn1877(m, eZ, b+68, -2147483647)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	aw = 58
	if R == 0 {
		e = cF
		f = c
		g = aw
		goto a
	}
	S = 0
	Fn1912(m, R, S, S)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		e = S
		f = c
		g = aw
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		e = S
		f = c
		g = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = S
	f = c
	g = aw
	goto a
}
func Fn3398(m *base.Module) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	N = Fn3438(m, b+124, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67]))) = N
	if N == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	O = Fn3438(m, b+120, b+128, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70]))) = O
	if O == 0 {
		goto a
	}
	h = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	P = Fn3438(m, b+116, b+128, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74]))) = P
	if P == 0 {
		goto a
	}
	i = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	Q = Fn3438(m, b+112, b+128, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	R = Fn3438(m, b+108, b+128, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bJ
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	T = Fn3438(m, b+104, b+128, b4, b3, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	U = Fn3438(m, b+100, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112])))
	V = Fn3438(m, b+96, b+128, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[113]))) = V
	if V == 0 {
		goto a
	}
	x = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	co = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	W = Fn3438(m, b+92, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[118]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cH
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Y
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	Z = Fn3438(m, b+88, b+128, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))) = Z
	if Z == 0 {
		goto a
	}
	o = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	aa = Fn3438(m, b+84, b+128, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))) = aa
	if aa == 0 {
		goto a
	}
	q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	ab = Fn3438(m, b+80, b+128, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145]))) = ab
	if ab == 0 {
		goto a
	}
	l = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	de = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	df = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = df
	ac = Fn3438(m, b+76, b+128, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))) = ac
	if ac == 0 {
		goto a
	}
	f = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	ad = Fn3438(m, b+72, b+128, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154]))) = ad
	if ad == 0 {
		goto a
	}
	v = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	ae = Fn3438(m, b+68, b+128, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160]))) = ae
	if ae == 0 {
		goto a
	}
	u = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	af = Fn3438(m, b+64, b+128, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[165]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	aj = Fn3438(m, b+60, b+128, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176]))) = aj
	if aj == 0 {
		goto a
	}
	n = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	ak = Fn3438(m, b+56, b+128, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	al = Fn3438(m, b+52, b+128, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189]))) = al
	if al == 0 {
		goto a
	}
	z = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	ef = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	eg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	am = Fn3438(m, b+48, b+128, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191]))) = am
	if am == 0 {
		goto a
	}
	A = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	el = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[194])))
	em = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[195])))
	an = Fn3438(m, b+44, b+128, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[196]))) = an
	if an == 0 {
		goto a
	}
	B = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	er = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	es = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[199])))
	ao = Fn3438(m, b+40, b+128, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[200]))) = ao
	if ao == 0 {
		goto a
	}
	C = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	ew = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	ex = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	ap = Fn3438(m, b+36, b+128, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204]))) = ap
	if ap == 0 {
		goto a
	}
	D = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	eB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[206])))
	eC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207])))
	aq = Fn3438(m, b+32, b+128, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[208]))) = aq
	if aq == 0 {
		goto a
	}
	E = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	eG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
	eH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[212])))
	ar = Fn3438(m, b+28, b+128, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[213]))) = ar
	if ar == 0 {
		goto a
	}
	F = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	eL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215])))
	eM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216])))
	as = Fn3438(m, b+24, b+128, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[217]))) = as
	if as == 0 {
		goto a
	}
	G = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[63])))
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219])))
	eR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[220])))
	at = Fn3438(m, b+20, b+128, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221]))) = at
	if at == 0 {
		goto a
	}
	r = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	eZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	e0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225])))
	au = Fn3438(m, b+16, b+128, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[226]))) = au
	if au == 0 {
		goto a
	}
	H = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	e4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[228])))
	e5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[229])))
	av = Fn3438(m, b+12, b+128, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[230]))) = av
	if av == 0 {
		goto a
	}
	s = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e8
	fe = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = fe
	e9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	fc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[234])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235])))
	aw = Fn3438(m, b+8, b+128, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[236]))) = aw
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
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	es = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[238])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 81927
	de = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	aV = t + 6181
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
	aX = t + 30144
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, t+122397, b)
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
	Fn6832(m, a0+81911, 561, a0+1435)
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
	Fn6832(m, cP+81911, aE, cP+1435)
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
	j = Fn6824(m, eh, b+68, -2147483647)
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
	ac = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[247])))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[248])))
	if co < 1 {
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if ei != 28 {
		goto A
	}
	cp = m.G1
	cq = co + -1
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[248]))) = cq
	r = *(*int32)(unsafe.Add(a, uint32(cp+937076+cq<<2)+2352))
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
	em = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[249])))
	en = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[250])))
	eo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[251])))
	ep = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[252])))
	eq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[253])))
	y = Fn7086(m, em, el+4345, en, p, eo, ep, eq)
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
	Fn6832(m, ch+81911, e, ch+1435)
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
	dj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[242])))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[243])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[244])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[242])))
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[245])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[242])))
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[246])))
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
	G = Fn6824(m, F, bq, br)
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
	bE = Fn6824(m, H, bC, bD)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[240])))
	db = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[241])))
	if aS < 1 {
		goto M
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if dc != 16 {
		goto M
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[241]))) = aU
	B = *(*int32)(unsafe.Add(a, uint32(aT+937076+aU<<2)+2316))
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
	c4 = Fn7084(m, l3, l1+l2<<2, b+64, b+56, l2, ah, c3+81927)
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
	T = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[239])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 81927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 122975
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, U+122397, b+32)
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
	X = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[239])))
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
	aV = t + 7131
	goto ac
ad:
	aW = 1
	goto ae
af:
	aX = t + 122975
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
	ba = Fn6835(m, an)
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
	dW = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[242])))
	az = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[254])))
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
	b6 = Fn6824(m, L, b4, b5)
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
	ay = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[255])))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bV {
		n = c
		k = ay
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bV + 1
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[255])))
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
	bh = Fn6835(m, ao)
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
	bl = Fn6835(m, ap)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[256])))
	bN = Fn7117(m, dI, dJ)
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	ab = 566
	dM = m.G25
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	I = Fn6824(m, dN, b+68, -2147483647)
	a = m.M
	if I == bO {
		d = c
		e = ab
		goto a
	}
	av = 0
	Fn6868(m, I, av, av, av)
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
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[256])))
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
	bT = Fn6823(m, dS)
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
	bZ = Fn6835(m, az)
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
	ce = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[258])))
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
	Fn6832(m, cJ+81911, z, cJ+1435)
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
	Fn6832(m, cB+32924, ad, cB+1435)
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
func Fn8164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, b3, c, t, b4, b5, ah, b6, b7, b8, ai, b9, K, ca, u, aj int32
	var ak, cb, cc, cd, al, g, ce, cf, L, N, am, an, ao, ap, k, v int32
	var aq, ar, cg, w, as, at, au, av, aw, ax, ay, az, O, aA, aB, aC int32
	var ch, P, ci, x, aD, E, aE, aF, aG, cj, ck, cl, aH, h, cm, cn int32
	var Q, R, aI, aJ, aK, aL, aM, y, l, aN, aO, n, aP, aQ, aR, aS int32
	var co, aT, aU, aV, aW, cp, S, cq, z, aX, aY, cr, cs, ct, aZ, f int32
	var cu, a0, cv, a1, cw, cx, e, F, a2, a3, cy, T, cz, A, a4, a5 int32
	var cA, cB, cC, a6, o, cD, cE, U, V, a7, a8, a9, ba, bb, B, p int32
	var bc, d, bd, be, bf, bg, bh, bi, q, bj, cF, bk, cG, j, bl, cH int32
	var cI, G, bm, bn, bo, bp, bq, br, bs, bt, cJ, cK, W, H, X, bu int32
	var bv, Y, cL, bw, Z, bx, cM, by, cN, aa, cO, C, bz, bA, cP, cQ int32
	var cR, bB, bC, ab, bD, bE, bF, ac, bG, ad, bH, bI, i, cS, cT, ae int32
	var af, bJ, bK, bL, bM, bN, D, r, bO, bP, s, bQ, bR, bS, bT, cU int32
	var bU, bV, bW, bX, bY, cV, I, J, bZ, b0, b, cW, b1, cX, b2 int32
	ag = 0
	b3 = m.G0
	c = b3 - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b4 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		b2 = ag
	}
P:
	m.G0 = c + 16
	return b2
n:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = cX
	goto P
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto n
a:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cW == 0 {
		goto c
	}
	b1 = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, b1+34615, b, b1+1407)
	a = m.M
	goto c
e:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = m.G43
	if cm == cn {
		goto Q
	}
	aM = c + 4
	y = h
	l = 0
	aN = -2147483648
R:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = Fn7949(m, y, aM, aN)
	a = m.M
	if l == aO {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if n != 0 {
		goto S
	}
	b = 360
	goto a
T:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto p
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aG, ck)
	a = m.M
	if cl != 0 {
		goto U
	}
	b = 360
	goto a
V:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
q:
	aC = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[259])))
	P = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[260])))
	ci = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ch, P, ci)
	a = m.M
	if x == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		h = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	h = x
	goto e
h:
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = m.G43
	if ce == cf {
		goto W
	}
	k = 0
	v = g
	aq = c + 4
	ar = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	cg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cg
	w = Fn7949(m, v, aq, ar)
	a = m.M
	if k == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	aw = 357
	if w == 0 {
		b = aw
		goto a
	}
	ax = Fn8133(m, l0, w, c+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if ax == 1 {
		goto V
	}
	if ax != 0 {
		b = aw
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto q
O:
	if l2 != 0 {
		goto q
	}
	b = 357
	goto a
N:
	b5 = m.G5
	if l2 == b5 {
		goto Y
	}
	ah = 341
	if l2 == 0 {
		b = ah
		goto a
	}
	b6 = m.G1
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+77816)
	a = m.M
	b = ah
	goto a
Y:
	ai = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[259])))
	K = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[261])))
	ca = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b9, K, ca)
	a = m.M
	if u == 0 {
		goto Z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		g = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	g = u
	goto h
Z:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto u
	}
	cb = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, ak, cc)
	a = m.M
	if cd != 0 {
		goto aa
	}
	b = 357
	goto a
u:
	al = Fn7960(m, K)
	a = m.M
	if al != 0 {
		g = al
		goto h
	}
	b = 357
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
W:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	k = N
	v = L
	aq = c
	ar = 2
	goto X
p:
	aH = Fn7960(m, P)
	a = m.M
	if aH != 0 {
		h = aH
		goto e
	}
	b = 360
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aM = c
	y = Q
	l = R
	aN = 1
	goto R
S:
	co = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aT = m.Env.PyObject_IsInstance(m, co, n)
	a = m.M
	if aT != -1 {
		goto af
	}
	I = n
	J = 360
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		b = J
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = J
	goto a
af:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if aT != 0 {
		goto j
	}
	aW = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[259])))
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[262])))
	cq = *(*int32)(unsafe.Add(a, uint32(S)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cp, S, cq)
	a = m.M
	if z == 0 {
		goto ah
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		f = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
	f = z
y:
	cu = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[263])))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if a1 == 0 {
		goto ai
	}
	cw = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, f, a0)
	a = m.M
	e = cw
aj:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto ak
	}
	if 1073741823 < F {
		goto z
	}
	a2 = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	a3 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[259])))
	T = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[264])))
	cz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cy, T, cz)
	a = m.M
	if A == 0 {
		goto al
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		o = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
	o = A
A:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = m.G43
	if cD == cE {
		goto am
	}
	bb = c + 4
	B = e
	p = 0
	bc = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	d = Fn7949(m, B, bb, bc)
	a = m.M
	if p == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	q = 365
	if d == 0 {
		b = q
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	cF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cF
	bk = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	j = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[266])))
	if j == 0 {
		goto ap
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
aq:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[267])))
	G = m.Env.PyObject_VectorcallMethod(m, cI, c, int32(-2147483646), j)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if G == 0 {
		b = q
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	H = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if W == H {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if X == 0 {
		goto ar
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if bu < 1 {
		goto b
	}
	bv = bu
	Y = X + 16
as:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cL == H {
		goto d
	}
	bw = bv + -1
	if bw == 0 {
		goto b
	}
	bv = bw
	Y = Y + 4
	goto as
at:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		goto c
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = bY + 1
	goto c
b:
	Fn8165(m)
	a = m.M
	b = 371
	goto a
l:
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cT = m.G43
	if cS == cT {
		goto au
	}
	bN = c + 4
	D = i
	r = 0
	bO = -2147483648
av:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = Fn7949(m, D, bN, bO)
	a = m.M
	if r == bP {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if s != 0 {
		goto aw
	}
	b = 370
	goto a
H:
	ad = 365
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		b = ad
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		b = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = ad
	goto a
ak:
	ac = 365
	if 1073741823 < F {
		b = ac
		goto a
	}
	bG = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		b = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ac
	goto a
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		b = q
		goto a
	}
	ab = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		bE = ab
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		b = q
		goto a
	}
	bE = bD
ax:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = q
	goto a
ah:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto I
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aY, cs)
	a = m.M
	if ct != 0 {
		goto ay
	}
	b = 365
	goto a
I:
	aZ = Fn7960(m, S)
	a = m.M
	if aZ != 0 {
		f = aZ
		goto y
	}
	b = 365
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ai:
	cx = m.Env.PyObject_GetAttr(m, f, a0)
	a = m.M
	e = cx
	goto aj
al:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto az
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, a5, cB)
	a = m.M
	if cC == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a6 = Fn7960(m, T)
	a = m.M
	if a6 == 0 {
		goto H
	}
	o = a6
	goto A
am:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a7 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a7 + 1
aA:
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a8 + 1
aB:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bb = c
	B = U
	p = V
	bc = 2
	goto an
d:
	by = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[259])))
	aa = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[260])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cN, aa, cO)
	a = m.M
	if C == 0 {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		i = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
	i = C
	goto l
ar:
	Z = W
aD:
	if Z == 0 {
		goto aE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	if bx != H {
		Z = bx
		goto aD
	}
	goto d
aE:
	cM = m.G14
	if H != cM {
		goto b
	}
	goto d
aC:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto K
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bA, cQ)
	a = m.M
	if cR != 0 {
		goto aF
	}
	b = 370
	goto a
K:
	bB = Fn7960(m, aa)
	a = m.M
	if bB != 0 {
		i = bB
		goto l
	}
	b = 370
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
au:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bJ + 1
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bK + 1
aH:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bN = c
	D = ae
	r = af
	bO = 1
	goto av
aw:
	cU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bU = m.Env.PyObject_IsInstance(m, cU, s)
	a = m.M
	if bU == -1 {
		I = s
		J = 370
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if bU == 0 {
		goto at
	}
	goto b
	goto b
}
func Fn9375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, de, b, aU, aV, o, aW, as, at, aX, au, aY, av, aZ, a0, a1 int32
	var df, a2, dg, a3, a4, aw, ax, dh, ay, az, H, I, di, dj, dk, dl int32
	var a5, aA, a6, aB, a7, aC, a8, X, dm, dn, do, c, k, a9, ba, Y int32
	var bb, dp, dq, Z, bc, bd, be, bf, dr, bg, ds, bh, dt, du, f, aa int32
	var dv, dw, dx, dy, bi, bj, bk, bl, bm, bn, dz, dA, ab, bo, bp, bq int32
	var br, dB, dC, bs, dD, bt, dE, dF, O, dG, dH, bu, dI, bv, dJ, bw int32
	var bx, dK, dL, ac, by, bz, bA, bB, dM, bC, dN, aD, dO, P, bD, bE int32
	var dP, dQ, dR, dS, dT, bF, bG, bH, l, dU, bI, dV, bJ, dW, dX, g int32
	var dY, bK, bL, bM, bN, dZ, w, bO, d0, d1, Q, bP, bQ, bR, bS, bT int32
	var bU, aE, d2, d3, bV, d4, bW, d5, d6, bX, d7, bY, d8, d9, bZ, d int32
	var b0, ea, aF, eb, R, b1, b2, ec, ed, ee, b3, i, j, b4, n, ef int32
	var b5, eg, b6, eh, ei, e, b7, b8, ej, b9, ek, ca, el, em, h, ad int32
	var S, aG, x, cb, cc, p, cd, ce, en, cf, eo, ep, aH, cg, eq, er int32
	var es, et, aI, ch, J, ci, cj, ck, cl, eu, ev, aJ, aK, cm, cn, co int32
	var cp, cq, cr, y, K, ew, z, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, aL, cC, cD, cE, aM, aN, aO, aP, aQ, aR, aS, A, B, C, D int32
	var E, q, F, cF, cG, cH, cI, cJ, cK, cL, ae, af, ag, ah, ai, aj int32
	var cM, cN, r, s, t, u, v, cO, cP, cQ, cR, cS, cT, G, L, cU int32
	var aT, T, U, cV, cW, N, ak, cX, cY, al, cZ, c0, am, c1, c2, c3 int32
	var c4, V, an, ex, ey, ez, ao, c5, c6, ap, c7, c8, aq, c9, da, db int32
	var dc, dd, W int32
	var eA, eB int64
	_, _ = do, ez
	ar = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aU = 3
	if aU < l2 {
		goto ac
	}
	aV = aU
ad:
	o = m.Env.PyTuple_FromArray(m, l1+12, aV+-3)
	a = m.M
	if o == 0 {
		W = ar
		goto e
	}
	aW = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	if l3 == 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto x
	}
	if as == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
ag:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
af:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
ae:
	a0 = 3
	if l2 < a0 {
		goto ak
	}
	a1 = a0
al:
	df = m.G1
	a2 = 0
	dg = Fn9245(m, l3, l1+l2<<2, b+64, 0, b+80, a1, as, df+33662, a2)
	a = m.M
	if dg < a2 {
		goto x
	}
	if 2 < l2 {
		goto f
	}
	a3 = 3
	a4 = l2 & a3
	if a4 == a3 {
		az = l2
		goto am
	}
	aw = b + 80 + l2<<2
	ax = 0
an:
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dh == 0 {
		goto ao
	}
	ay = ax + 1
	if a4^ay != 3 {
		aw = aw + 4
		ax = ay
		goto an
	}
	az = l2 + ay
am:
	if uint32(l2) < 3 {
		goto f
	}
	H = az
	I = b + 80 + az<<2
ap:
	di = *(*int32)(unsafe.Add(a, uint32(I)))
	if di == 0 {
		V = H
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dj != 0 {
		goto aq
	}
	V = H + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 33662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 30144
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, an+122397, b+32)
	a = m.M
x:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c5 {
		goto h
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6
	if c6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto k
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	dd = m.G1
	Fn8947(m, dd+33628, 889, dd+918)
	a = m.M
	W = ar
e:
	m.G0 = b + 96
	return W
ac:
	aV = l2
	goto ad
ar:
	V = H + 2
	goto g
as:
	V = H + 3
	goto g
ao:
	V = l2 + ax
	goto g
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a9 + 1
at:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
au:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if Z != 0 {
		goto av
	}
	i = k
	j = 890
a:
	b4 = m.G1
	Fn8947(m, b4+33628, j, b4+918)
	a = m.M
	T = i
	U = 0
A:
	cV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cV {
		N = U
		goto l
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cW
	if cW != 0 {
		N = U
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	N = U
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= c3 {
		W = N
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		W = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	W = N
	goto e
w:
	if l2 < 3 {
		goto aw
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	goto f
ak:
	a1 = l2
	goto al
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dk == 0 {
		goto ar
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dl == 0 {
		goto as
	}
	a5 = H + 4
	if a5 != 3 {
		H = a5
		I = I + 16
		goto ap
	}
	goto f
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 33662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 30144
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, X+122397, b)
	a = m.M
	goto h
b:
	cU = m.G1
	Fn8947(m, cU+33628, L, cU+918)
	a = m.M
	aT = 0
	if G == aT {
		N = aT
		goto l
	}
	T = G
	U = aT
	goto A
d:
	if t == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if s == 0 {
		G = r
		L = v
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cS {
		G = r
		L = v
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cT
	if cT != 0 {
		G = r
		L = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = r
	L = v
	goto b
B:
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cM {
		r = ae
		s = ag
		t = ah
		u = ai
		v = aj
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cN
	if cN != 0 {
		r = ae
		s = ag
		t = ah
		u = ai
		v = aj
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	r = ae
	s = ag
	t = ah
	u = ai
	v = aj
	goto d
C:
	cL = 0
	ae = cH
	af = cI
	ag = cJ
	ah = cL
	ai = cL
	aj = cK
	goto B
c:
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto D
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if B == 0 {
		r = A
		s = C
		t = D
		u = E
		v = F
		goto d
	}
	ae = A
	af = B
	ag = C
	ah = D
	ai = E
	aj = F
	goto B
r:
	A = d
	B = h
	C = p
	D = 0
	E = aS
	q = e
	F = S
	goto c
E:
	aR = 0
	if aP != 0 {
		A = aM
		B = aR
		C = aR
		D = aN
		E = aO
		q = aP
		F = aQ
		goto c
	}
	r = aM
	s = aR
	t = aN
	u = aO
	v = aQ
	goto d
s:
	ef = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[271])))
	eg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if b6 == 0 {
		goto aA
	}
	eh = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, n, b5)
	a = m.M
	e = eh
aB:
	if e != 0 {
		goto aC
	}
	cH = d
	cI = n
	cJ = 0
	cK = 902
	goto C
av:
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	dr = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[272])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bh == 0 {
		goto aD
	}
	dt = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	f = dt
aE:
	aa = 891
	if f == 0 {
		i = k
		j = aa
		goto a
	}
	dv = m.G31
	if f == dv {
		goto G
	}
	dw = m.G30
	if f == dw {
		goto G
	}
	dx = m.G5
	if f != dx {
		goto aF
	}
G:
	dy = m.G31
	bj = base.B2i32(f == dy)
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if bj == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	bn = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, dA, b+64, int32(-2147483645), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if ab != 0 {
		goto aI
	}
	i = k
	j = 892
	goto a
aD:
	du = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	f = du
	goto aE
t:
	b0 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[275])))
	aF = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[276])))
	eb = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aF, eb)
	a = m.M
	if R == 0 {
		goto aJ
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		n = R
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b1 + 1
	n = R
	goto s
u:
	dU = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[276])))
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bJ == 0 {
		goto aK
	}
	dW = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dW
aL:
	dY = m.G5
	if g != 0 {
		goto aM
	}
	cH = dY
	cI = l
	cJ = 0
	cK = 898
	goto C
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		i = k
		j = aa
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		i = k
		j = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = k
	j = aa
	goto a
aF:
	bi = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bi < 0 {
		goto aN
	}
	bj = bi
	goto aG
i:
	dB = m.G5
	if k != dB {
		d = k
		goto t
	}
	dC = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[277])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bt == 0 {
		goto aO
	}
	dE = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	O = dE
aP:
	dG = m.G5
	if O != 0 {
		goto aQ
	}
	i = dG
	j = 894
	goto a
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto i
aO:
	dF = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	O = dF
	goto aP
aQ:
	dH = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bu {
		goto J
	}
	dI = m.G5
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = bv
	if bv != 0 {
		goto J
	}
	dJ = m.G5
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
J:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aR:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, dL, b+64, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if ac == 0 {
		i = O
		j = 896
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
L:
	dM = m.G5
	if O != dM {
		d = O
		goto t
	}
	bC = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[275])))
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[279])))
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aD, dO)
	a = m.M
	if P == 0 {
		goto aS
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		l = P
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bD + 1
	l = P
	goto u
aS:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto M
	}
	dP = m.G11
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.G5
	dS = m.Env.PyErr_GivenExceptionMatches(m, bE, dQ)
	a = m.M
	if dS != 0 {
		goto aT
	}
	i = dR
	j = 898
	goto a
M:
	dT = m.G5
	bF = Fn8967(m, aD)
	a = m.M
	if bF != 0 {
		l = bF
		goto u
	}
	i = dT
	j = 898
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aK:
	dX = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dX
	goto aL
aM:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bM + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bN = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	w = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[281])))
	if w == 0 {
		aE = g
		goto aV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bO + 1
aW:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[282])))
	Q = m.Env.PyObject_VectorcallMethod(m, d1, b+64, int32(-2147483647), w)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if Q != 0 {
		goto aX
	}
	aE = 0
aV:
	d2 = m.G5
	aM = d2
	aN = aE
	aO = 0
	aP = aE
	aQ = 898
	goto E
aX:
	d3 = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bV {
		goto R
	}
	d4 = m.G5
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = bW
	if bW != 0 {
		goto R
	}
	d5 = m.G5
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
R:
	d6 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[277])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d7)+76))
	if bY == 0 {
		goto aY
	}
	d8 = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, c, bX, Q)
	a = m.M
	bZ = d8
aZ:
	if 0 <= bZ {
		d = Q
		goto t
	}
	i = Q
	j = 901
	goto a
aY:
	d9 = m.Env.PyObject_SetAttr(m, c, bX, Q)
	a = m.M
	bZ = d9
	goto aZ
aJ:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto S
	}
	ec = m.G11
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, b2, ed)
	a = m.M
	if ee != 0 {
		goto a0
	}
	G = d
	L = 902
	goto b
S:
	b3 = Fn8967(m, aF)
	a = m.M
	if b3 != 0 {
		n = b3
		goto s
	}
	G = d
	L = 902
	goto b
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aA:
	ei = m.Env.PyObject_GetAttr(m, n, b5)
	a = m.M
	e = ei
	goto aB
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	ej = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[283])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if ca == 0 {
		goto a1
	}
	el = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	h = el
a2:
	ad = 0
	S = 903
	if h != 0 {
		goto a3
	}
	aG = 0
	A = d
	B = aG
	C = aG
	D = ad
	E = aG
	q = e
	F = S
	goto c
a1:
	em = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	h = em
	goto a2
a3:
	x = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if x == 0 {
		cb = 0
		A = d
		B = h
		C = cb
		D = ad
		E = cb
		q = e
		F = S
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cc + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Y
	p = m.Env.PyNumber_Add(m, x, o)
	a = m.M
	if p == 0 {
		A = d
		B = h
		C = 0
		D = ad
		E = x
		q = e
		F = S
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(en)+64))
	if cf == 0 {
		goto a5
	}
	eo = m.G1
	ep = m.Env.Py_EnterRecursiveCall(m, eo+19140)
	a = m.M
	if ep == 0 {
		goto a6
	}
	A = d
	B = h
	C = p
	D = ad
	E = 0
	q = e
	F = S
	goto c
V:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	eu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ev = m.G43
	if eu == ev {
		goto a7
	}
	cq = b + 68
	cr = -2147483647
	y = 0
	K = e
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	ew = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[284])))
	if z != 0 {
		goto a9
	}
	cC = y
	cD = J
	cE = K
ba:
	aM = d
	aN = cC
	aO = cD
	aP = cE
	aQ = 902
	goto E
a5:
	aI = 0
	ch = m.Env.PyObject_Call(m, h, p, aI)
	a = m.M
	if ch == aI {
		aS = aI
		goto r
	}
	J = ch
	goto V
a6:
	aH = 0
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, h, p, aH)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cg != 0 {
		J = cg
		goto V
	}
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq != 0 {
		aS = aH
		goto r
	}
	er = m.G1
	es = m.G12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetString(m, et, er+55227)
	a = m.M
	aS = aH
	goto r
a7:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cn + 1
bc:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cq = b + 64
	cr = 2
	y = aK
	K = aJ
	goto a8
a9:
	cs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cs {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cs + 1
bd:
	ct = m.Env.PyObject_Vectorcall(m, K, cq, cr, z)
	a = m.M
	if y == 0 {
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto ab
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	if ct != 0 {
		T = d
		U = ct
		goto A
	}
	aL = 0
	cC = aL
	cD = aL
	cE = aL
	goto ba
}
func Fn11007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10810(m, l0)
	a = m.M
	goto v
a:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eO == 0 {
		goto c
	}
	dd = m.G1
	Fn10982(m)
	a = m.M
	Fn10781(m, dd+45773, c, dd+884)
	a = m.M
	goto c
e:
	dq = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[285])))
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
	m.Env.PyErr_SetString(m, dk, di+77816)
	a = m.M
	c = aM
	goto a
ag:
	aN = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[286])))
	am = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[287])))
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
	aQ = Fn10802(m, am)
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
	R = Fn10786(m, H, a1, a2)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[288])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[289])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[290])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	T = 499
	dO = m.G25
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	J = Fn10786(m, dP, b+4, -2147483647)
	a = m.M
	if J == bo {
		c = T
		goto a
	}
	aq = 0
	Fn10831(m, J, aq, aq, aq)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[292])))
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
	bl = Fn10977(m, dL)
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[293])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[294])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[295])))
	ae = m.Env.PyObject_VectorcallMethod(m, ej, b, int32(-2147483646), int32(0))
	a = m.M
	Fn10759(m, ad)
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
	cw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[296])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[297])))
	cy = m.Env.PyObject_VectorcallMethod(m, ev, b, int32(-2147483641), int32(0))
	a = m.M
	Fn10759(m, p)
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[298])))
	q = Fn10785(m, ex)
	a = m.M
	if q == 0 {
		c3 = 0
		goto Q
	}
	ey = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[299])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[300])))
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
	v = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[301])))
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
	Fn10759(m, ag)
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	ah = m.Env.PyObject_VectorcallMethod(m, eM, b, int32(-2147483646), int32(0))
	a = m.M
	Fn10759(m, t)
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
	c0 = Fn10981(m, l0, eN, b+28)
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
	Fn10820(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
}
func Fn11008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eK = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[305])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 45707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 30144
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, W+122397, b)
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
	Fn10781(m, du+45661, 516, du+884)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 45707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 30144
	eH = m.G10
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, at+122397, b+32)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[306])))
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
	Fn10781(m, c4+45661, F, c4+884)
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
	dD = Fn10947(m, l3, be, b+64, b+96, l2, V, dC+45707)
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
	dy = Fn10947(m, l3, be, b+64, b+96, l2, V, dx+45707)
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[292])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[307])))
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
	ei = m.G74
	y = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = m.G75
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
	Fn10781(m, cv+45661, 523, cv+884)
	a = m.M
	Fn10782(m, l, b+156, b+152, b+148)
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
	ew = Fn10780(m, l, ev)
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
	Fn10781(m, cD+45661, 523, cD+884)
	a = m.M
	Fn10782(m, l, b+148, b+152, b+156)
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
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[308])))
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
	Fn10759(m, ez)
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
	Fn10759(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cO
	Fn10783(m, l, f, s, g)
	a = m.M
	goto f
bn:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn10976(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn10782(m, ak, b+144, b+140, b+136)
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
	Fn10783(m, ak, eB, eC, eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10827(m, ak, eE, eF, eG)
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
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eL = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[311])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 46000
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 30144
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, W+122397, b)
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
	Fn10781(m, dv+45954, 611, dv+884)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 46000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 30144
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, at+122397, b+32)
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[306])))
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
	Fn10781(m, c5+45954, F, c5+884)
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
	dE = Fn10947(m, l3, be, b+64, b+96, l2, V, dD+46000)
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
	dz = Fn10947(m, l3, be, b+64, b+96, l2, V, dy+46000)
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
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[312])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[307])))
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
	ej = m.G74
	y = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = m.G75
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
	Fn10781(m, cw+45954, 616, cw+884)
	a = m.M
	Fn10782(m, l, b+156, b+152, b+148)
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
	ex = Fn10780(m, l, ew)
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
	Fn10781(m, cE+45954, 616, cE+884)
	a = m.M
	Fn10782(m, l, b+148, b+152, b+156)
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
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[308])))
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
	Fn10759(m, eA)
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
	Fn10759(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cP
	Fn10783(m, l, f, s, g)
	a = m.M
	goto f
bn:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn10976(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn10782(m, ak, b+144, b+140, b+136)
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
	Fn10783(m, ak, eC, eD, eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10827(m, ak, eF, eG, eH)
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
func Fn11046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	ez = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[314])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30144
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, C+122397, b)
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
	Fn10781(m, cN+6330, 911, cN+884)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 30144
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, V+122397, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[315])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[316])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[317])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[318])))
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
	Fn10781(m, cC+6330, n, cC+884)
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
	cW = Fn10947(m, l3, as, b+56, b+72, l2, B, cV+6504)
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
	cR = Fn10947(m, l3, as, b+56, b+72, l2, B, cQ+6504)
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
	Fn10782(m, u, b+92, b+88, b+84)
	a = m.M
	dT = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[318])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[319])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[318])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[316])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[320])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[321])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[322])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[321])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[319])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[318])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[316])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[320])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[321])))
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[322])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[321])))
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
func Fn13037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, cP, b, a6, ab, a7, ay, a8, az, a9, aA, ba, cQ, cR, aB, bb int32
	var aC, bc, aD, bd, ac, cS, cT, cU, cV, cW, be, bf, aE, aF, cX, aG int32
	var aH, K, L, cY, cZ, c0, c1, bg, c2, aI, c3, i, j, aJ, c4, c5 int32
	var c6, c7, c8, c9, l, bh, bi, w, bj, bk, bl, da, aK, db, dc, dd int32
	var de, df, dg, dh, n, bm, bn, d, bo, bp, bq, br, di, aL, dj, dk int32
	var dl, dm, dn, do, dp, o, N, bs, bt, bu, bv, dq, aM, dr, ds, dt int32
	var du, dv, dw, dx, p, e, bw, bx, by, bz, bA, bB, bC, bD, bE, dy int32
	var aN, dz, dA, dB, dC, dD, dE, dF, q, bF, x, bG, bH, dG, aO, dH int32
	var dI, dJ, dK, dL, dM, dN, r, f, ad, ae, bI, bJ, bK, bL, bM, dO int32
	var O, dP, bN, dQ, dR, dS, dT, dU, aP, bO, dV, dW, af, bP, dX, dY int32
	var Q, bQ, bR, R, dZ, d0, y, h, d1, bS, d2, d3, d4, d5, d6, aQ int32
	var bT, bU, d7, d8, ag, bV, d9, ea, S, bW, bX, T, eb, ec, g, z int32
	var ed, bY, ee, ef, eg, eh, ei, aR, bZ, b0, ej, ek, ah, b1, el, em int32
	var ai, b2, b3, c, en, P, eo, b4, ep, eq, er, es, et, aS, b5, b6 int32
	var eu, ev, aj, b7, ew, ex, U, b8, b9, V, ey, ez, A, s, eA, ca int32
	var eB, eC, eD, eE, eF, aT, cb, cc, eG, eH, ak, cd, eI, eJ, W, ce int32
	var cf, X, eK, eL, B, C, eM, cg, eN, eO, eP, eQ, eR, aU, ch, ci int32
	var eS, eT, al, cj, eU, eV, am, ck, cl, k, Y, cm, cn, co, aV, aW int32
	var aX, aY, aZ, a0, cp, cq, cr, cs, ct, cu, a1, a2, a3, a4, t, D int32
	var u, E, F, v, G, cv, an, ao, ap, aq, cw, cx, H, I, J, cy int32
	var cz, cA, cB, ar, cC, cD, as, cE, cF, at, cG, cH, Z, au, eW, eX int32
	var eY, av, cI, cJ, aw, cK, cL, ax, cM, cN, cO, aa int32
	var eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg float64
	var fh, fi, fj, fk, fl, fm, fn, fo float64
	_, _ = cU, eY
	a5 = 0
	cP = m.G0
	b = cP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a6 = m.G1
	eZ = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	if l3 == a5 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto e
	}
	if ab == 0 {
		goto v
	}
	a7 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 92211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 30144
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, ac+122397, b)
	a = m.M
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn12988(m, cO+92202, 46, cO+779)
	a = m.M
	aa = 0
g:
	m.G0 = b + 96
	return aa
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av == 0 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cI {
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cJ
	if cJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 92211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 30144
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, au+122397, b+32)
	a = m.M
	goto e
ak:
	Z = L + 2
	goto b
al:
	Z = L + 3
	goto b
am:
	Z = l2 + aF
	goto b
h:
	c2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[325])))
	c3 = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aI == c3 {
		goto an
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G35
	if c4 != c5 {
		goto ao
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	e2 = *(*float64)(unsafe.Add(a, uint32(aI)+8))
	c6 = m.Env.PyFloat_FromDouble(m, base.F64_mul(e1, e2))
	a = m.M
	l = c6
y:
	bh = 0
	if l != 0 {
		goto ap
	}
	bi = 0
	bm = bi
	bn = bi
aq:
	a1 = 0
	a2 = bm
	a3 = bn
z:
	a4 = 0
	t = a4
	D = a1
	u = a4
	E = a2
	F = a3
	v = a4
	G = 51
a:
	Fn12981(m, D)
	a = m.M
	Fn12981(m, F)
	a = m.M
	Fn12981(m, E)
	a = m.M
	cv = m.G1
	Fn12988(m, cv+92202, G, cv+779)
	a = m.M
	if v == 0 {
		H = t
		I = u
		J = bh
		goto o
	}
	an = t
	ao = u
	ap = v
	aq = bh
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cw {
		H = an
		I = ao
		J = aq
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cx
	if cx != 0 {
		H = an
		I = ao
		J = aq
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	H = an
	I = ao
	J = aq
o:
	if H == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	if I == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar == 0 {
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cC {
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cD
	if cD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		aa = J
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cG {
		aa = J
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cH
	if cH != 0 {
		aa = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aa = J
	goto g
A:
	be = 3
	bf = l2 & be
	if bf == be {
		aH = l2
		goto as
	}
	aE = b + 80 + l2<<2
	aF = 0
at:
	cX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cX == 0 {
		goto am
	}
	aG = aF + 1
	if bf^aG != 3 {
		aE = aE + 4
		aF = aG
		goto at
	}
	aH = l2 + aG
as:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 80 + aH<<2
	L = aH
au:
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	if cY == 0 {
		Z = L
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if cZ != 0 {
		goto av
	}
	Z = L + 1
	goto b
ah:
	cV = m.G1
	cW = Fn13028(m, l3, a7, b+64, b+80, l2, ab, cV+92211)
	a = m.M
	if cW < 0 {
		goto e
	}
	goto A
v:
	if l2 != 3 {
		goto aj
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bc + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bd {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bd + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	goto h
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	cQ = m.G1
	cR = Fn13028(m, l3, a7, b+64, b+80, l2, ab, cQ+92211)
	a = m.M
	if cR < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto A
x:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a9 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a9 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	goto w
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	goto x
av:
	c0 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if c0 == 0 {
		goto ak
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if c1 == 0 {
		goto al
	}
	bg = L + 4
	if bg != 3 {
		K = K + 16
		L = bg
		goto au
	}
	goto h
an:
	c8 = m.G5
	c9 = m.Env.PyNumber_Multiply(m, c8, j)
	a = m.M
	l = c9
	goto y
ao:
	c7 = Fn13029(m, aI, j)
	a = m.M
	l = c7
	goto y
aC:
	d = Fn13030(m, w, n)
	a = m.M
	if d != 0 {
		goto aD
	}
	a1 = n
	a2 = 0
	a3 = w
	goto z
ap:
	w = Fn13030(m, aJ, l)
	a = m.M
	if w == 0 {
		bj = 0
		a1 = l
		a2 = bj
		a3 = bj
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	da = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[326])))
	db = m.G5
	if aK == db {
		goto aE
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dd = m.G35
	if dc != dd {
		goto aF
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	e4 = *(*float64)(unsafe.Add(a, uint32(aK)+8))
	de = m.Env.PyFloat_FromDouble(m, base.F64_mul(e3, e4))
	a = m.M
	n = de
C:
	if n != 0 {
		goto aC
	}
	bm = 0
	bn = w
	goto aq
aE:
	dg = m.G5
	dh = m.Env.PyNumber_Multiply(m, dg, i)
	a = m.M
	n = dh
	goto C
aF:
	df = Fn13029(m, aK, i)
	a = m.M
	n = df
	goto C
aD:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	di = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[327])))
	dj = m.G5
	if aL == dj {
		goto aG
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dl = m.G35
	if dk != dl {
		goto aH
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	e6 = *(*float64)(unsafe.Add(a, uint32(aL)+8))
	dm = m.Env.PyFloat_FromDouble(m, base.F64_mul(e5, e6))
	a = m.M
	o = dm
F:
	if o != 0 {
		goto aI
	}
	bs = 0
aJ:
	bt = 0
	bx = bt
	by = bs
	bz = bt
aK:
	bA = 0
	t = bA
	D = bx
	u = bA
	E = by
	F = bz
	v = d
	G = 52
	goto a
aG:
	do = m.G5
	dp = m.Env.PyNumber_Multiply(m, do, j)
	a = m.M
	o = dp
	goto F
aH:
	dn = Fn13029(m, aL, j)
	a = m.M
	o = dn
	goto F
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	dy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[328])))
	dz = m.G5
	if aN == dz {
		goto aM
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dB = m.G35
	if dA != dB {
		goto aN
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fa = *(*float64)(unsafe.Add(a, uint32(aN)+8))
	dC = m.Env.PyFloat_FromDouble(m, base.F64_mul(e9, fa))
	a = m.M
	q = dC
I:
	if q != 0 {
		goto aO
	}
	bF = 0
	ad = bF
	ae = bF
t:
	bI = 0
	t = e
	D = bI
	u = bI
	E = ad
	F = ae
	v = d
	G = 53
	goto a
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	dq = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[329])))
	dr = m.G5
	if aM == dr {
		goto aQ
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dt = m.G35
	if ds != dt {
		goto aR
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	e8 = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	du = m.Env.PyFloat_FromDouble(m, base.F64_mul(e7, e8))
	a = m.M
	p = du
K:
	if p != 0 {
		goto aS
	}
	bw = 0
aT:
	bx = N
	by = bw
	bz = 0
	goto aK
aI:
	N = Fn13031(m, aJ, o)
	a = m.M
	if N != 0 {
		goto aP
	}
	bs = o
	goto aJ
aQ:
	dw = m.G5
	dx = m.Env.PyNumber_Multiply(m, dw, i)
	a = m.M
	p = dx
	goto K
aR:
	dv = Fn13029(m, aM, i)
	a = m.M
	p = dv
	goto K
aS:
	e = Fn13031(m, N, p)
	a = m.M
	if e != 0 {
		goto aL
	}
	bw = p
	goto aT
aM:
	dE = m.G5
	dF = m.Env.PyNumber_Multiply(m, dE, j)
	a = m.M
	q = dF
	goto I
aN:
	dD = Fn13029(m, aN, j)
	a = m.M
	q = dD
	goto I
aU:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	dO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[330])))
	dP = m.G5
	if O == dP {
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = m.G35
	if bN != dQ {
		goto aV
	}
	fd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fe = *(*float64)(unsafe.Add(a, uint32(O)+8))
	if base.F64_lt(fd, fe) != 0 {
		af = O
		goto O
	}
	R = d
i:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[330])))
	y = d0
	h = R
aW:
	d1 = m.G5
	if y == d1 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = m.G35
	if bS != d2 {
		goto aX
	}
	ff = *(*float64)(unsafe.Add(a, uint32(e)+8))
	fg = *(*float64)(unsafe.Add(a, uint32(y)+8))
	if base.F64_lt(ff, fg) != 0 {
		ag = y
		goto Q
	}
	T = e
j:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[330])))
	g = T
	z = ec
aY:
	ed = m.G5
	if z == ed {
		goto R
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ee = m.G35
	if bY != ee {
		goto aZ
	}
	fh = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fi = *(*float64)(unsafe.Add(a, uint32(z)+8))
	if base.F64_lt(fh, fi) != 0 {
		ah = z
		goto S
	}
	c = f
c:
	en = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[331])))
	eo = m.G5
	if P == eo {
		goto T
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ep = m.G35
	if b4 != ep {
		goto a0
	}
	fj = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fk = *(*float64)(unsafe.Add(a, uint32(P)+8))
	if base.F64_gt(fj, fk) != 0 {
		aj = P
		goto U
	}
	V = h
k:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[331])))
	A = ez
	s = V
a1:
	eA = m.G5
	if A == eA {
		goto V
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eB = m.G35
	if ca != eB {
		goto a2
	}
	fl = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fm = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if base.F64_gt(fl, fm) != 0 {
		ak = A
		goto W
	}
	X = g
l:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[331])))
	B = X
	C = eL
a3:
	eM = m.G5
	if C == eM {
		goto X
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = m.G35
	if cg != eN {
		goto a4
	}
	fn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fo = *(*float64)(unsafe.Add(a, uint32(C)+8))
	if base.F64_gt(fn, fo) != 0 {
		al = C
		goto Y
	}
	k = c
d:
	Y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Y != 0 {
		goto a5
	}
	cp = B
	cq = k
	cr = 0
	cs = s
	ct = 67
a6:
	cu = 0
	t = cp
	D = cu
	u = cq
	E = cr
	F = cu
	v = cs
	G = ct
	goto a
aO:
	x = Fn13031(m, aJ, q)
	a = m.M
	if x == 0 {
		ad = 0
		ae = q
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto Z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	dG = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[332])))
	dH = m.G5
	if aO == dH {
		goto a7
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dJ = m.G35
	if dI != dJ {
		goto a8
	}
	fb = *(*float64)(unsafe.Add(a, uint32(i)+8))
	fc = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	dK = m.Env.PyFloat_FromDouble(m, base.F64_mul(fb, fc))
	a = m.M
	r = dK
aa:
	if r != 0 {
		goto a9
	}
	ad = x
	ae = 0
	goto t
a7:
	dM = m.G5
	dN = m.Env.PyNumber_Multiply(m, dM, i)
	a = m.M
	r = dN
	goto aa
a8:
	dL = Fn13029(m, aO, i)
	a = m.M
	r = dL
	goto aa
a9:
	f = Fn13030(m, x, r)
	a = m.M
	if f != 0 {
		goto aU
	}
	ad = x
	ae = r
	goto t
O:
	bP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bP {
		Q = af
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bP + 1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[330])))
	Q = dY
ba:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bQ <= 1073741823 {
		goto bb
	}
	y = Q
	h = Q
	goto aW
ab:
	bO = 0
	if bO <= aP {
		goto bc
	}
	cp = e
	cq = f
	cr = bO
	cs = d
	ct = 55
	goto a6
N:
	dT = m.Env.PyObject_RichCompare(m, d, O, int32(0))
	a = m.M
	dU = Fn13039(m, dT)
	a = m.M
	aP = dU
	goto ab
aV:
	dR = m.G36
	if bN != dR {
		goto N
	}
	if d == O {
		R = d
		goto i
	}
	dS = Fn13038(m, d, O)
	a = m.M
	aP = dS
	goto ab
bc:
	if aP == 0 {
		R = d
		goto i
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[330])))
	af = dW
	goto O
bb:
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		R = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = Q
	goto i
u:
	t = aV
	D = aW
	u = aX
	E = aY
	F = aZ
	v = h
	G = a0
	goto a
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bV {
		S = ag
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV + 1
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[330])))
	S = ea
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if bW <= 1073741823 {
		goto be
	}
	g = S
	z = S
	goto aY
ac:
	bT = 0
	if bT <= aQ {
		goto bf
	}
	bU = 0
	aV = e
	aW = bU
	aX = f
	aY = bT
	aZ = bU
	a0 = 57
	goto u
P:
	d5 = m.Env.PyObject_RichCompare(m, e, y, int32(0))
	a = m.M
	d6 = Fn13039(m, d5)
	a = m.M
	aQ = d6
	goto ac
aX:
	d3 = m.G36
	if bS != d3 {
		goto P
	}
	if e == y {
		T = e
		goto j
	}
	d4 = Fn13038(m, e, y)
	a = m.M
	aQ = d4
	goto ac
bf:
	if aQ == 0 {
		T = e
		goto j
	}
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[330])))
	ag = d8
	goto Q
be:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		T = S
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	T = S
	goto j
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b1 {
		ai = ah
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1 + 1
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[330])))
	ai = em
bg:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		c = ai
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		c = ai
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = ai
	goto c
ad:
	bZ = 0
	if bZ <= aR {
		goto bh
	}
	b0 = 0
	aV = g
	aW = b0
	aX = f
	aY = bZ
	aZ = b0
	a0 = 59
	goto u
R:
	eh = m.Env.PyObject_RichCompare(m, f, z, int32(0))
	a = m.M
	ei = Fn13039(m, eh)
	a = m.M
	aR = ei
	goto ad
aZ:
	ef = m.G36
	if bY != ef {
		goto R
	}
	if f == z {
		c = f
		goto c
	}
	eg = Fn13038(m, f, z)
	a = m.M
	aR = eg
	goto ad
bh:
	if aR == 0 {
		c = f
		goto c
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[330])))
	ah = ek
	goto S
U:
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b7 {
		U = aj
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7 + 1
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[331])))
	U = ex
bi:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b8 <= 1073741823 {
		goto bj
	}
	A = U
	s = U
	goto a1
ae:
	b5 = 0
	if b5 <= aS {
		goto bk
	}
	b6 = 0
	aV = g
	aW = b6
	aX = c
	aY = b5
	aZ = b6
	a0 = 61
	goto u
T:
	es = m.Env.PyObject_RichCompare(m, h, P, int32(4))
	a = m.M
	et = Fn13039(m, es)
	a = m.M
	aS = et
	goto ae
a0:
	eq = m.G36
	if b4 != eq {
		goto T
	}
	if h == P {
		V = h
		goto k
	}
	er = Fn13040(m, h, P)
	a = m.M
	aS = er
	goto ae
bk:
	if aS == 0 {
		V = h
		goto k
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[331])))
	aj = ev
	goto U
bj:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		V = U
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	V = U
	goto k
W:
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		W = ak
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd + 1
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[331])))
	W = eJ
bl:
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if ce <= 1073741823 {
		goto bm
	}
	B = W
	C = W
	goto a3
af:
	cb = 0
	if cb <= aT {
		goto bn
	}
	cc = 0
	t = g
	D = cc
	u = c
	E = cb
	F = cc
	v = s
	G = 63
	goto a
V:
	eE = m.Env.PyObject_RichCompare(m, g, A, int32(4))
	a = m.M
	eF = Fn13039(m, eE)
	a = m.M
	aT = eF
	goto af
a2:
	eC = m.G36
	if ca != eC {
		goto V
	}
	if g == A {
		X = g
		goto l
	}
	eD = Fn13040(m, g, A)
	a = m.M
	aT = eD
	goto af
bn:
	if aT == 0 {
		X = g
		goto l
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[331])))
	ak = eH
	goto W
bm:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		X = W
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = W
	goto l
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cj {
		am = al
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cj + 1
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[331])))
	am = eV
bo:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		k = am
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		k = am
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = am
	goto d
ag:
	ch = 0
	if ch <= aU {
		goto bp
	}
	ci = 0
	t = B
	D = ci
	u = c
	E = ch
	F = ci
	v = s
	G = 65
	goto a
X:
	eQ = m.Env.PyObject_RichCompare(m, c, C, int32(4))
	a = m.M
	eR = Fn13039(m, eQ)
	a = m.M
	aU = eR
	goto ag
a4:
	eO = m.G36
	if cg != eO {
		goto X
	}
	if c == C {
		k = c
		goto d
	}
	eP = Fn13040(m, c, C)
	a = m.M
	aU = eP
	goto ag
bp:
	if aU == 0 {
		k = c
		goto d
	}
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[331])))
	al = eT
	goto Y
a5:
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cm + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = s
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cn + 1
br:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = B
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = co + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = k
	an = B
	ao = k
	ap = s
	aq = Y
	goto ar
}
func Fn14098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13817(m, l0)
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
	Fn14073(m, 0)
	a = m.M
	c9 = m.G1
	Fn13806(m, c9+38811, d, c9+2690)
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
	cO = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[333])))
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
	cU = Fn14083(m, l0, F, b+44)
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
	Fn13834(m, eg, eh, ei, ej)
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
	Fn13761(m, v)
	a = m.M
	aK = 0
	Fn13761(m, aK)
	a = m.M
	Fn13761(m, aK)
	a = m.M
	cf = m.G1
	Fn13806(m, cf+38720, 146, cf+2690)
	a = m.M
	Fn14074(m, l1, b+36, b+40, b+32)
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
	R = Fn13843(m, i, Q, 0)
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
	ck = Fn14083(m, l0, R, b+44)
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
	b3 = Fn14083(m, l0, D, b+44)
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
	dU = m.Env.Py_EnterRecursiveCall(m, dT+19140)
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
	m.Env.PyErr_SetString(m, dY, dW+55227)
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
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[333])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx + 91684
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, bx+76502, b+16)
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
	m.Env.PyErr_SetString(m, dh, df+77816)
	a = m.M
	d = aP
	goto a
aB:
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if t == 0 {
		aQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 66154
		dj = m.G15
		dk = *(*int32)(unsafe.Add(a, uint32(dj)))
		dl = m.Env.PyErr_Format(m, dk, aQ+76502, b)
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[334])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[335])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[336])))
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
	H = Fn13804(m, N, bb, bc)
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
	bj = Fn14083(m, l0, H, b+44)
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
	dH = m.Env.Py_EnterRecursiveCall(m, dG+19140)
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
	bE = Fn14083(m, l0, O, b+44)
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
	m.Env.PyErr_SetString(m, dL, dJ+55227)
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
	eo = m.Env.Py_EnterRecursiveCall(m, en+19140)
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
	m.Env.PyErr_SetString(m, es, eq+55227)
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
