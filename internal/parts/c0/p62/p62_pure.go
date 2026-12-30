//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p61"
	"unsafe"
)

func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dL, b, a0, dM, ay, az, a1, aA, a2, aB, dN, dO, a3, dP, a4, dQ int32
	var a5, aC, dR, aj, dS, dT, dU, ak, a6, a7, al, a8, aD, aE, a9, dV int32
	var ba, dW, bb, w, d, bc, dX, bd, dY, aF, dZ, J, be, E, d0, bf int32
	var bg, bh, d1, d2, d3, am, bi, bj, bk, bl, d4, d5, d6, bm, p, d7 int32
	var d8, aG, aH, bn, bo, bp, bq, K, br, F, bs, bt, an, bu, bv, bw int32
	var bx, d9, by, ea, bz, eb, c, bA, ec, x, bB, ed, ee, f, bC, bD int32
	var bE, bF, bG, ef, eg, eh, ei, bH, bI, bJ, bK, ej, bL, bM, bN, bO int32
	var y, ek, el, k, bP, bQ, em, bR, bS, en, eo, ep, eq, bT, er, L int32
	var bU, bV, bW, es, aI, et, N, bX, bY, bZ, eu, ev, ew, b0, b1, b2 int32
	var b3, ex, ey, G, b4, b5, ez, eA, b6, ao, ap, b7, b8, b9, ca, eB int32
	var eC, l, eD, cb, eE, cc, eF, eG, z, aJ, cd, eH, eI, H, ce, cf int32
	var cg, aK, eJ, eK, O, ch, ci, eL, eM, aL, aM, cj, ck, cl, cm, aN int32
	var cn, P, co, eN, eO, cp, cq, cr, cs, ct, cu, cv, cw, cx, aO, eP int32
	var eQ, e, cy, cz, cA, cB, cC, eR, eS, Q, eT, eU, aq, cD, cE, cF int32
	var cG, cH, cI, cJ, aP, eV, eW, ar, cK, cL, cM, cN, cO, eX, eY, cP int32
	var j, cQ, cR, cS, cT, cU, as, eZ, e0, n, cV, cW, e1, e2, s, cX int32
	var cY, e3, e4, cZ, R, c0, c1, e5, e6, aQ, aR, c2, c3, c4, c5, S int32
	var c6, aS, c7, c8, e7, e8, T, c9, da, db, dc, e9, fa, dd, de, df int32
	var dg, dh, aT, di, dj, dk, dl, dm, dn, do, U, V, W, I, X, Y int32
	var dp, dq, Z, dr, A, aa, ab, ac, ad, ae, af, ds, dt, aU, aV, aW int32
	var ag, du, ah, dv, dw, dx, dy, dz, aX, dA, g, h, i, dB, q, t int32
	var u, v, fb, aY, aZ, at, au, av, dC, B, C, D, dD, dE, r, o int32
	var dF, dG, aw, dH, dI, ax, dJ, dK, ai int32
	var fc int64
	var fd float64
	_, _, _ = dU, d0, d3
	dL = m.G0
	b = dL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dM
	fc = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	if l3 == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto l
	}
	if ay == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 20204
	d0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aq
	}
	bf = E + 6181
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 1 {
		goto as
	}
	bg = 2
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	if l2 < 1 {
		goto au
	}
	bh = E + 30144
av:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, E+122397, b)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	bk = m.G1
	Fn388(m, bk+20185, 3598, bk+2351)
	a = m.M
	ai = 0
f:
	m.G0 = b + 80
	return ai
c:
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		ai = o
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dJ {
		ai = o
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dK
	if dK != 0 {
		ai = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ai = o
	goto f
g:
	if D == 0 {
		r = B
		o = C
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dD {
		r = B
		o = C
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dE
	if dE != 0 {
		r = B
		o = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = B
	o = C
	goto c
x:
	if 1073741823 < aY {
		B = at
		C = au
		D = av
		goto g
	}
	dC = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dC
	if dC != 0 {
		B = at
		C = au
		D = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	B = at
	C = au
	D = av
	goto g
b:
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = fb
	aZ = q
	at = t
	au = u
	av = v
	goto x
a:
	dB = m.G1
	Fn388(m, dB+20185, g, dB+2351)
	a = m.M
	q = f
	t = h
	u = 0
	v = i
	goto b
y:
	g = dA
	h = e
	i = j
	goto a
z:
	q = f
	t = e
	u = j
	v = j
	goto b
A:
	if ah == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	if ag == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	dz = m.G1
	Fn388(m, dz+20185, du, dz+2351)
	a = m.M
	aX = 0
	if aU == aX {
		B = aV
		C = aX
		D = aW
		goto g
	}
	q = aU
	t = aV
	u = aX
	v = aW
	goto b
d:
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	aU = aa
	aV = ab
	aW = ac
	ag = ad
	du = ae
	ah = af
	goto A
C:
	dr = 0
	A = d
	aa = f
	ab = e
	ac = j
	ad = dr
	ae = as
	af = dr
	goto d
h:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto D
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	Z = 0
	if U == Z {
		aU = V
		aV = W
		aW = Z
		ag = Z
		du = X
		ah = Y
		goto A
	}
	A = U
	aa = V
	ab = W
	ac = Z
	ad = Z
	ae = X
	af = Y
	goto d
E:
	U = dk
	V = dl
	W = dm
	I = dn
	X = do
	Y = 0
	goto h
F:
	if bL == 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if bM <= 1073741823 {
		goto ax
	}
	r = c
	o = f
	goto c
q:
	bK = m.G1
	Fn388(m, bK+20185, 3601, bK+2351)
	a = m.M
	ej = m.G5
	r = ej
	o = 0
	goto c
i:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ec = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[2])))
	if x == 0 {
		goto az
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bB + 1
aA:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[3])))
	f = m.Env.PyObject_VectorcallMethod(m, ee, b+64, int32(-2147483647), x)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if f != 0 {
		goto aB
	}
	bG = m.G1
	Fn388(m, bG+20185, 3603, bG+2351)
	a = m.M
	r = c
	o = 0
	goto c
r:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d8 = m.G43
	if d7 == d8 {
		goto aC
	}
	K = p
	br = b + 68
	F = 0
	bs = -2147483648
aD:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	an = Fn399(m, K, br, bs)
	a = m.M
	if F == bt {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if an == 0 {
		goto q
	}
	d9 = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < by {
		c = an
		goto i
	}
	ea = m.G5
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = bz
	if bz != 0 {
		c = an
		goto i
	}
	eb = m.G5
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	c = an
	goto i
aE:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aF
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bl, d5)
	a = m.M
	if d6 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bm = Fn410(m, aF)
	a = m.M
	if bm == 0 {
		goto q
	}
	p = bm
	goto r
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bc + 1
aG:
	dX = m.G5
	if w != dX {
		c = w
		goto i
	}
	bd = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[13])))
	aF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[14])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aF, dZ)
	a = m.M
	if J == 0 {
		goto aE
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		p = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
	p = J
	goto r
t:
	switch l2 + -1 {
	case 0:
		aD = 0
		goto J
	case 1:
		goto aH
	default:
		goto ap
	}
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
u:
	aB = 0
	dN = m.G1
	dO = Fn524(m, l3, l1+l2<<2, b+64, aB, b+56, l2, ay, dN+20204, aB)
	a = m.M
	if dO < aB {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 != 0 {
		aC = a3
		goto aI
	}
	dP = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < a4 {
		goto aJ
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a4 + 1
aJ:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	aC = a5
aI:
	if l2 != 0 {
		w = aC
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dR != 0 {
		w = aC
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 20204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 122975
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aj+122397, b+32)
	a = m.M
	goto l
v:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	goto u
ao:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a1 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	goto v
J:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	if aD != 0 {
		w = aD
		goto j
	}
	dV = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ba {
		goto aN
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = ba + 1
aN:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = bb
	goto j
aH:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	aD = al
	goto J
aq:
	bf = E + 7131
	goto ar
as:
	bg = 1
	goto at
au:
	bh = E + 122975
	goto av
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bo + 1
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	K = aG
	br = b + 64
	F = aH
	bs = 1
	goto aD
az:
	bJ = 0
	dk = bJ
	dl = bJ
	dm = c
	dn = d
	do = 3603
	goto E
aB:
	ef = m.G31
	if f == ef {
		goto L
	}
	eg = m.G30
	if f == eg {
		goto L
	}
	eh = m.G5
	if f != eh {
		goto aR
	}
L:
	ei = m.G31
	bL = base.B2i32(f == ei)
	goto F
aR:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bH <= bI {
		bL = bI
		goto F
	}
	g = 3604
	h = c
	i = bH
	goto a
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bO + 1
aS:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483647), y)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto M
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if k != 0 {
		goto aT
	}
	g = 3607
	h = c
	i = y
	goto a
ax:
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	aY = bN
	aZ = f
	at = c
	au = f
	av = 0
	goto x
aT:
	em = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[5])))
	if k != bR {
		goto aU
	}
	L = 1
k:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if L == 0 {
		goto aV
	}
	bW = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[13])))
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[15])))
	et = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, es, aI, et)
	a = m.M
	if N == 0 {
		goto aW
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		q = f
		t = c
		u = N
		v = bX
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bY + 1
	q = f
	t = c
	u = N
	v = bX
	goto b
aX:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if b6 == 0 {
		goto aY
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[12])))
	l = Fn382(m, eC)
	a = m.M
	if l != 0 {
		goto aZ
	}
	g = 3610
	h = c
	i = 0
	goto a
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b7 {
		g = ao
		h = c
		i = y
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b8
	if b8 != 0 {
		g = ao
		h = c
		i = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	g = ao
	h = c
	i = y
	goto a
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	en = m.G36
	if bS != en {
		goto a0
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eo&-6 != 8 {
		L = 0
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)+12))
	L = base.B2i32(er == 1)
	goto k
a0:
	ep = m.G35
	if bS == ep {
		fd = *(*float64)(unsafe.Add(a, uint32(k)+8))
		L = base.F64_eq(fd, float64(1))
		goto k
	}
	eq = m.Env.PyObject_RichCompare(m, k, bR, int32(2))
	a = m.M
	bT = Fn423(m, eq)
	a = m.M
	if 0 <= bT {
		L = bT
		goto k
	}
	ao = 3607
	ap = k
	goto P
aV:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 + 1
a1:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	G = m.Env.PyObject_VectorcallMethod(m, ey, b+64, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if G != 0 {
		goto a2
	}
	g = 3609
	h = c
	i = 0
	goto a
aW:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto R
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bZ, ev)
	a = m.M
	if ew != 0 {
		goto a3
	}
	g = 3608
	h = c
	i = y
	goto a
R:
	b0 = 0
	b1 = Fn410(m, aI)
	a = m.M
	if b1 != 0 {
		q = f
		t = c
		u = b1
		v = b0
		goto b
	}
	g = 3608
	h = c
	i = b0
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
a2:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[6])))
	b6 = Fn546(m, G, eA, -1)
	a = m.M
	if 0 <= b6 {
		goto aX
	}
	ao = 3609
	ap = G
	goto P
aY:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
a4:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, eQ, b+64, int32(-2147483647), aO)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if e != 0 {
		goto a5
	}
	g = 3612
	h = c
	i = aO
	goto a
aZ:
	eD = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[16])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if cc == 0 {
		goto a6
	}
	eF = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	z = eF
a7:
	aJ = 3610
	cd = 0
	if z != 0 {
		goto a8
	}
	U = 0
	V = f
	W = c
	I = l
	X = aJ
	Y = cd
	goto h
a6:
	eG = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	z = eG
	goto a7
a8:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[17])))
	H = m.Env.PyNumber_Multiply(m, eI, z)
	a = m.M
	if H == 0 {
		U = z
		V = f
		W = c
		I = l
		X = aJ
		Y = cd
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
a9:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, eK, b+64, int32(-2147483647), aK)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if O == 0 {
		U = aK
		V = f
		W = c
		I = l
		X = aJ
		Y = H
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eM = m.G43
	if eL == eM {
		goto ba
	}
	aN = 0
	cn = b + 64 | 4
	P = l
	co = -2147483645
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	cp = Fn399(m, P, cn, co)
	a = m.M
	Fn368(m, aN)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	cw = 0
	if cp != 0 {
		q = f
		t = c
		u = cp
		v = cw
		goto b
	}
	g = 3610
	h = c
	i = cw
	goto a
ba:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cj + 1
bc:
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ck {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ck + 1
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	aN = aM
	cn = b + 64
	P = aL
	co = 4
	goto bb
a5:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
be:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[8])))
	Q = Fn382(m, eS)
	a = m.M
	if Q == 0 {
		dk = 0
		dl = f
		dm = e
		dn = e
		do = 3613
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aq = m.Env.PyObject_VectorcallMethod(m, eU, b+64, int32(-2147483646), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	if aq == 0 {
		g = 3613
		h = e
		i = 0
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ + 1
bf:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ar = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483647), aP)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if ar == 0 {
		g = 3614
		h = e
		i = aP
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cP = 0
	j = m.Env.PyObject_VectorcallMethod(m, eY, b+64, int32(-2147483646), cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if j == 0 {
		g = 3615
		h = e
		i = cP
		goto a
	}
	cS = Fn630(m, j, d)
	a = m.M
	if !(0 <= cS) {
		dA = 3616
		goto y
	}
	if cS == 0 {
		goto bh
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cT + 1
	goto z
bh:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cU + 1
bi:
	as = 3618
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[12])))
	n = Fn382(m, e0)
	a = m.M
	if n == 0 {
		goto C
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cV + 1
bj:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	s = m.Env.PyObject_VectorcallMethod(m, e2, b+64, int32(-2147483647), cW)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto ag
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if s == 0 {
		goto ah
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[5])))
	cZ = 0
	R = Fn393(m, s, e4, 1, cZ)
	a = m.M
	if R == cZ {
		goto ah
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G43
	if e5 == e6 {
		goto bk
	}
	S = n
	c6 = b + 64 | 4
	aS = 0
	c7 = -2147483645
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	c8 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	T = Fn399(m, S, c6, c7)
	a = m.M
	Fn368(m, aS)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c9 {
		goto aj
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = da
	if da != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	db = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < db {
		goto ak
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dc
	if dc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	if T == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dd = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483645), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto am
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	if dd == 0 {
		goto bm
	}
	q = f
	t = e
	u = dd
	v = j
	goto b
ah:
	aT = 0
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if di <= 1073741823 {
		goto bn
	}
	A = d
	aa = f
	ab = e
	ac = j
	ad = s
	ae = as
	af = aT
	goto d
bk:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c2 + 1
bo:
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c3 + 1
bp:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	S = aQ
	c6 = b + 64
	aS = aR
	c7 = 4
	goto bl
bm:
	dA = 3618
	goto y
bn:
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dj
	if dj != 0 {
		A = d
		aa = f
		ab = e
		ac = j
		ad = s
		ae = as
		af = aT
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = d
	aa = f
	ab = e
	ac = j
	ad = s
	ae = as
	af = aT
	goto d
}
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, d, bf, g, l, n, H, o, I, p, J, q, K, r, L int32
	var s, N, t, O, u, P, v, Q, bg, bh, bi, bj, R, bk, bl, bm int32
	var bn, S, bo, bp, bq, br, T, bs, bt, bu, bv, U, bw, bx, by, bz int32
	var V, bA, bB, bC, bD, W, bE, bF, bG, bH, X, bI, bJ, bK, bL, Y int32
	var bM, bN, bO, bP, Z, bQ, bR, bS, h, bT, bU, bV, c, w, aa, ab int32
	var x, ac, ad, ae, y, af, ag, ah, ai, z, aj, ak, al, am, an, A int32
	var ao, ap, aq, ar, as, at, B, au, av, aw, ax, ay, az, aA, C, aB int32
	var aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, E, aS, bW, aT, bX, bY, bZ, aU, b0, b1, b2, aV, b3, b4, b5 int32
	var aW, b6, b7, b8, aX, b9, ca, cb, aY, cc, cd, ce, aZ, cf, cg, ch int32
	var a0, ci, cj, ck, a1, cl, cm, cn, a2, co, F, i, a3, a4, cp, a5 int32
	var e, cq, a6, a7, a8, cr, cs, ct, j, G, k, a9, ba, bb, bc, bd int32
	var f, cu, cv, cw, cx, cy int64
	_, _, _ = bV, cq, ct
	be = m.G0
	b = be - 160
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	d = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	cu = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
		goto e
	}
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < g {
		j = g
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 102489
	cq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	a6 = e + 6181
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto A
	}
	a7 = 9
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto C
	}
	a8 = e + 30144
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, e+122397, b)
	a = m.M
	j = 0
a:
	G = j
E:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+G)))
	if k == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	bb = G + 4
	if bb != 40 {
		G = bb
		goto E
	}
	bc = m.G1
	Fn4407(m, bc+102036, 257, bc+2539)
	a = m.M
	bd = 0
F:
	m.G0 = b + 160
	return bd
c:
	cn = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a2 {
		goto G
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = a2 + 1
G:
	F = 0
H:
	i = *(*int32)(unsafe.Add(a, uint32(b+112+F)))
	if i == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	cp = m.G5
	a5 = F + 4
	if a5 != 40 {
		F = a5
		goto H
	}
	bd = cp
	goto F
e:
	c = 1
	switch l2 + -1 {
	case 0:
		aK = c
		aL = c
		aM = c
		aN = c
		aO = c
		aP = c
		aQ = c
		aR = c
		goto o
	case 1:
		aC = c
		aD = c
		aE = c
		aF = c
		aG = c
		aH = c
		aI = c
		goto p
	case 2:
		av = c
		aw = c
		ax = c
		ay = c
		az = c
		aA = c
		goto q
	case 3:
		ap = c
		aq = c
		ar = c
		as = c
		at = c
		goto r
	case 4:
		ak = c
		al = c
		am = c
		an = c
		goto s
	case 5:
		ag = c
		ah = c
		ai = c
		goto t
	case 6:
		ad = c
		ae = c
		goto u
	case 7:
		ab = c
		goto v
	case 8:
		goto I
	default:
		goto x
	}
f:
	bg = m.G1
	bh = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, l, bg+102489)
	a = m.M
	if bh < 0 {
		j = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bi != 0 {
		goto J
	}
	bj = m.G61
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < R {
		goto K
	}
	bk = m.G61
	*(*int32)(unsafe.Add(a, uint32(bk))) = R + 1
K:
	bl = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
J:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm != 0 {
		goto L
	}
	bn = m.G61
	S = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < S {
		goto M
	}
	bo = m.G61
	*(*int32)(unsafe.Add(a, uint32(bo))) = S + 1
M:
	bp = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
L:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bq != 0 {
		goto N
	}
	br = m.G61
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < T {
		goto O
	}
	bs = m.G61
	*(*int32)(unsafe.Add(a, uint32(bs))) = T + 1
O:
	bt = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
N:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bu != 0 {
		goto P
	}
	bv = m.G61
	U = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < U {
		goto Q
	}
	bw = m.G61
	*(*int32)(unsafe.Add(a, uint32(bw))) = U + 1
Q:
	bx = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
P:
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if by != 0 {
		goto R
	}
	bz = m.G61
	V = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < V {
		goto S
	}
	bA = m.G61
	*(*int32)(unsafe.Add(a, uint32(bA))) = V + 1
S:
	bB = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
R:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bC != 0 {
		goto T
	}
	bD = m.G61
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < W {
		goto U
	}
	bE = m.G61
	*(*int32)(unsafe.Add(a, uint32(bE))) = W + 1
U:
	bF = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
T:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bG != 0 {
		goto V
	}
	bH = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < X {
		goto W
	}
	bI = m.G61
	*(*int32)(unsafe.Add(a, uint32(bI))) = X + 1
W:
	bJ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bJ
V:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK != 0 {
		goto X
	}
	bL = m.G61
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Y {
		goto Y
	}
	bM = m.G61
	*(*int32)(unsafe.Add(a, uint32(bM))) = Y + 1
Y:
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
X:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bO != 0 {
		goto Z
	}
	bP = m.G61
	Z = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Z {
		goto aa
	}
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Z + 1
aa:
	bR = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
Z:
	if l2 != 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bS != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 122975
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, h+122397, b+32)
	a = m.M
	j = g
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto f
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	goto h
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	goto i
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	goto j
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	goto l
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	goto m
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if aR == 0 {
		goto al
	}
	bW = m.G61
	aT = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aT {
		goto am
	}
	bX = m.G61
	*(*int32)(unsafe.Add(a, uint32(bX))) = aT + 1
am:
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
al:
	if aQ == 0 {
		goto an
	}
	bZ = m.G61
	aU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aU {
		goto ao
	}
	b0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b0))) = aU + 1
ao:
	b1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
an:
	if aO == 0 {
		goto ap
	}
	b2 = m.G61
	aV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aV {
		goto aq
	}
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b3))) = aV + 1
aq:
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
ap:
	if aN == 0 {
		goto ar
	}
	b5 = m.G61
	aW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aW {
		goto as
	}
	b6 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b6))) = aW + 1
as:
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
ar:
	if aM == 0 {
		goto at
	}
	b8 = m.G61
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aX {
		goto au
	}
	b9 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b9))) = aX + 1
au:
	ca = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
at:
	if aK == 0 {
		goto av
	}
	cb = m.G61
	aY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aY {
		goto aw
	}
	cc = m.G61
	*(*int32)(unsafe.Add(a, uint32(cc))) = aY + 1
aw:
	cd = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cd
av:
	if aL == 0 {
		goto ax
	}
	ce = m.G61
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aZ {
		goto ay
	}
	cf = m.G61
	*(*int32)(unsafe.Add(a, uint32(cf))) = aZ + 1
ay:
	cg = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
ax:
	if aP == 0 {
		goto az
	}
	ch = m.G61
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < a0 {
		goto aA
	}
	ci = m.G61
	*(*int32)(unsafe.Add(a, uint32(ci))) = a0 + 1
aA:
	cj = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
az:
	ck = m.G61
	a1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a1 {
		goto aB
	}
	cl = m.G61
	*(*int32)(unsafe.Add(a, uint32(cl))) = a1 + 1
aB:
	cm = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cm
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	aK = aE
	aL = aD
	aM = aF
	aN = aG
	aO = aH
	aP = aC
	aQ = aI
	aR = 0
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	aC = av
	aD = aw
	aE = ax
	aF = ay
	aG = az
	aH = aA
	aI = 0
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = 0
	goto q
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	ap = ak
	aq = al
	ar = am
	as = an
	at = 0
	goto r
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	ak = ag
	al = ah
	am = ai
	an = 0
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ag = ad
	ah = ae
	ai = 0
	goto t
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	ad = ab
	ae = 0
	goto u
I:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	ab = 0
	goto v
y:
	a6 = e + 7131
	goto z
A:
	a7 = 1
	goto B
C:
	a8 = e + 122975
	goto D
}
func Fn4695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dy, b, w, dz, H, ac, ad, aX, ae, aY, af, aZ, ag, a0, ah, a1 int32
	var ai, a2, aj, a3, ak, a4, al, a5, dA, dB, dC, dD, am, a6, dE, dF int32
	var an, a7, a8, dG, I, a9, ao, ba, dH, bb, dI, bc, ap, bd, dJ, be int32
	var dK, bf, aq, bg, dL, bh, dM, bi, ar, bj, dN, bk, dO, bl, as, bm int32
	var dP, bn, dQ, bo, at, bp, dR, bq, dS, br, au, dT, J, dU, dV, dW int32
	var av, bs, aw, bt, ax, bu, ay, bv, az, bw, aA, bx, aB, by, K, bz int32
	var bA, aC, bB, dX, bC, dY, aD, bD, dZ, d0, aE, bE, bF, d1, L, bG int32
	var aF, bH, d2, bI, d3, bJ, aG, bK, d4, bL, d5, bM, aH, bN, d6, bO int32
	var d7, bP, aI, bQ, d8, bR, d9, bS, aJ, bT, ea, bU, eb, bV, aK, bW int32
	var ec, bX, ed, bY, N, y, z, O, P, Q, A, bZ, b0, o, d, x int32
	var ee, b1, b2, b3, ef, eg, eh, R, aL, S, b4, b5, b6, b7, p, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, b8, eH, b9, eI, eJ, ca, h, cb int32
	var cc, cd, ce, eK, cf, eL, cg, eM, eN, ch, eO, eP, ci, e, eQ, eR int32
	var eS, cj, eT, eU, g, ck, cl, cm, eV, eW, q, eX, eY, aM, aN, cn int32
	var co, cp, cq, cr, aO, B, cs, C, ct, cu, eZ, e0, T, cv, cw, cx int32
	var cy, cz, cA, cB, cC, e1, e2, e3, cD, e4, e5, c, cE, cF, cG, cH int32
	var cI, e6, e7, l, cJ, e8, e9, r, fa, fb, aP, aQ, cK, cL, cM, cN int32
	var cO, D, cP, aR, t, cQ, cR, fc, fd, aS, aT, cS, cT, cU, cV, E int32
	var u, cW, cX, fe, ff, v, cY, F, cZ, c0, c1, c2, c3, c4, c5, fg int32
	var fh, U, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, aU int32
	var V, W, X, Y, Z, aa, dj, dk, i, n, j, k, s, dl, dm, dn int32
	var do, dp, dq, dr, ds, f, dt, aV, aW, ab, du, dv, dw, dx int32
	var G, fi, fj, fk, fl, fm int64
	_, _, _ = dW, ee, eh
	dy = m.G0
	b = dy - 160
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	w = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dz
	fi = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fm
	if l3 == 0 {
		goto m
	}
	H = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < H {
		R = H
		goto f
	}
	if ac == 0 {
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
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 102489
	ee = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	b1 = x + 6181
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	if l2 < 1 {
		goto ad
	}
	b2 = 9
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	if l2 < 1 {
		goto af
	}
	b3 = x + 30144
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	ef = m.G10
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, x+122397, b)
	a = m.M
	R = 0
f:
	aL = R
ah:
	S = *(*int32)(unsafe.Add(a, uint32(b+112+aL)))
	if S == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	b6 = aL + 4
	if b6 != 40 {
		aL = b6
		goto ah
	}
	b7 = m.G1
	Fn4407(m, b7+102036, 272, b7+2539)
	a = m.M
	dx = 0
ai:
	m.G0 = b + 160
	return dx
h:
	aW = 0
aj:
	ab = *(*int32)(unsafe.Add(a, uint32(b+112+aW)))
	if ab == 0 {
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < du {
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dv
	if dv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	dw = aW + 4
	if dw != 40 {
		aW = dw
		goto aj
	}
	dx = aV
	goto ai
a:
	dt = m.G1
	Fn4407(m, dt+102036, f, dt+2539)
	a = m.M
	aV = 0
	goto h
ak:
	p = 286
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[32])))
	ek = m.Env.PyDict_SetItem(m, d, ej, bZ)
	a = m.M
	if ek < 0 {
		h = p
		goto b
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[33])))
	en = m.Env.PyDict_SetItem(m, d, em, N)
	a = m.M
	if en < 0 {
		h = p
		goto b
	}
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[34])))
	eq = m.Env.PyDict_SetItem(m, d, ep, y)
	a = m.M
	if eq < 0 {
		h = p
		goto b
	}
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[35])))
	et = m.Env.PyDict_SetItem(m, d, es, z)
	a = m.M
	if et < 0 {
		h = p
		goto b
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[36])))
	ew = m.Env.PyDict_SetItem(m, d, ev, O)
	a = m.M
	if ew < 0 {
		h = p
		goto b
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[37])))
	ez = m.Env.PyDict_SetItem(m, d, ey, P)
	a = m.M
	if ez < 0 {
		h = p
		goto b
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[38])))
	eC = m.Env.PyDict_SetItem(m, d, eB, Q)
	a = m.M
	if eC < 0 {
		h = p
		goto b
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[39])))
	eF = m.Env.PyDict_SetItem(m, d, eE, A)
	a = m.M
	if eF < 0 {
		h = p
		goto b
	}
	eG = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[40])))
	eH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if b9 == 0 {
		goto al
	}
	eI = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, o, b8, d)
	a = m.M
	ca = eI
am:
	if 0 <= ca {
		goto an
	}
	h = 285
b:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		f = h
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = h
	goto a
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto ak
	}
	f = 286
	goto a
m:
	switch l2 + -1 {
	case 0:
		bA = 0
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
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto ao
	default:
		goto aa
	}
n:
	dA = m.G1
	dB = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, ac, dA+102489)
	a = m.M
	if dB < 0 {
		R = H
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dC != 0 {
		goto ap
	}
	dD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[29])))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dE != 0 {
		goto ar
	}
	dF = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[30])))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a8 != 0 {
		ao = a8
		goto at
	}
	dG = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[31])))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	ao = I
at:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ba != 0 {
		ap = ba
		goto av
	}
	dH = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bb {
		goto aw
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bb + 1
aw:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	ap = bc
av:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bd != 0 {
		aq = bd
		goto ax
	}
	dJ = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < be {
		goto ay
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = be + 1
ay:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	aq = bf
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bg != 0 {
		ar = bg
		goto az
	}
	dL = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bh {
		goto aA
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bh + 1
aA:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	ar = bi
az:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj != 0 {
		as = bj
		goto aB
	}
	dN = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < bk {
		goto aC
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = bk + 1
aC:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	as = bl
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bm != 0 {
		at = bm
		goto aD
	}
	dP = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bn {
		goto aE
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bn + 1
aE:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	at = bo
aD:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bp != 0 {
		au = bp
		goto aF
	}
	dR = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bq {
		goto aG
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = bq + 1
aG:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	au = br
aF:
	if l2 != 0 {
		N = ao
		y = ap
		z = aq
		O = ar
		P = as
		Q = at
		A = au
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dT != 0 {
		N = ao
		y = ap
		z = aq
		O = ar
		P = as
		Q = at
		A = au
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 122975
	dU = m.G10
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, J+122397, b+32)
	a = m.M
	R = H
	goto f
o:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	goto n
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	goto o
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	goto p
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto q
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	goto r
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	goto s
u:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aZ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aZ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	goto t
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ae
	goto u
Z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aX {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	goto v
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bB {
		bC = bA
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bB + 1
	dX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bC = dX
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	if bC != 0 {
		goto aR
	}
	dY = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[29])))
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bD + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
aR:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dZ != 0 {
		goto aT
	}
	d0 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[30])))
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
aT:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bF != 0 {
		aF = bF
		goto aV
	}
	d1 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[31])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	aF = L
aV:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bH != 0 {
		aG = bH
		goto aX
	}
	d2 = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bI {
		goto aY
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bI + 1
aY:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	aG = bJ
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bK != 0 {
		aH = bK
		goto aZ
	}
	d4 = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bL {
		goto a0
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bL + 1
a0:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bM
	aH = bM
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bN != 0 {
		aI = bN
		goto a1
	}
	d6 = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bO {
		goto a2
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bO + 1
a2:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	aI = bP
a1:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bQ != 0 {
		aJ = bQ
		goto a3
	}
	d8 = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < bR {
		goto a4
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = bR + 1
a4:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	aJ = bS
a3:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bT != 0 {
		aK = bT
		goto a5
	}
	ea = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bU {
		goto a6
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bU + 1
a6:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bV
	aK = bV
a5:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bW != 0 {
		N = aF
		y = aG
		z = aH
		O = aI
		P = aJ
		Q = aK
		A = bW
		goto e
	}
	ec = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bX {
		goto a7
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bX + 1
a7:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bY
	N = aF
	y = aG
	z = aH
	O = aI
	P = aJ
	Q = aK
	A = bY
	goto e
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bz + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	bA = K
	goto w
y:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < by {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = by + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	goto x
z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bx {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bx + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	goto y
A:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bw {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bw + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	goto z
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bv {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bv + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	goto A
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bu {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	goto B
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bt {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bt + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	goto C
ao:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	goto D
ab:
	b1 = x + 7131
	goto ac
ad:
	b2 = 1
	goto ae
af:
	b3 = x + 122975
	goto ag
an:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	eK = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[41])))
	eL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eL)+76))
	if cg == 0 {
		goto bg
	}
	eM = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, o, cf, b0)
	a = m.M
	ch = eM
bh:
	if 0 <= ch {
		goto bi
	}
	f = 295
	goto a
al:
	eJ = m.Env.PyObject_SetAttr(m, o, b8, d)
	a = m.M
	ca = eJ
	goto am
bg:
	eN = m.Env.PyObject_SetAttr(m, o, cf, b0)
	a = m.M
	ch = eN
	goto bh
bi:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[42])))
	ci = m.Env.PySequence_Contains(m, bZ, eP)
	a = m.M
	if !(0 <= ci) {
		f = 296
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ci != 1 {
		goto bj
	}
	if e != 0 {
		goto bk
	}
	eQ = m.G1
	eR = m.G6
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	m.Env.PyErr_SetString(m, eS, eQ+54429)
	a = m.M
	f = 297
	goto a
c:
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if k == 0 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dr {
		goto l
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ds
	if ds != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	f = s
	goto a
G:
	dj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dj {
		i = W
		n = X
		j = Y
		k = Z
		s = aa
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dk
	if dk != 0 {
		i = W
		n = X
		j = Y
		k = Z
		s = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	i = W
	n = X
	j = Y
	k = Z
	s = aa
	goto c
H:
	aU = 0
	V = g
	W = aU
	X = g
	Y = aU
	Z = aU
	aa = 297
	goto G
bl:
	di = 300
	if E == 0 {
		i = c
		n = c
		j = t
		k = u
		s = di
		goto c
	}
	V = E
	W = c
	X = c
	Y = t
	Z = u
	aa = di
	goto G
d:
	df = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < dg {
		aV = df
		goto h
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = dg + 1
	aV = dh
	goto h
I:
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	goto d
bj:
	if e != 0 {
		goto bm
	}
	e1 = m.G1
	e2 = m.G6
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	m.Env.PyErr_SetString(m, e3, e1+54429)
	a = m.M
	f = 299
	goto a
bk:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cj + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	g = Fn4403(m, eU, b+68, -2147483646)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if g == 0 {
		f = 297
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
bo:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[44])))
	q = Fn4397(m, eW)
	a = m.M
	if q == 0 {
		goto H
	}
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eY = m.G43
	if eX == eY {
		goto bp
	}
	cr = b + 68
	aO = 0
	B = q
	cs = -2147483648
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	C = Fn4403(m, B, cr, cs)
	a = m.M
	Fn4354(m, aO)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if C == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	T = m.Env.PyObject_VectorcallMethod(m, e0, b+64, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto M
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if T != 0 {
		goto br
	}
	f = 297
	goto a
bp:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cn + 1
bs:
	co = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < co {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = co + 1
bt:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		goto O
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	cr = b + 64
	aO = aN
	B = aM
	cs = 1
	goto bq
br:
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC == 0 {
		de = T
		goto I
	}
	goto d
bm:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	c = Fn4403(m, e5, b+68, -2147483646)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	cG = 299
	if c == 0 {
		f = cG
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cH {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cH + 1
bv:
	cI = 0
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[46])))
	l = Fn4397(m, e7)
	a = m.M
	if l == 0 {
		i = c
		n = c
		j = cI
		k = 0
		s = 300
		goto c
	}
	cJ = 301
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[44])))
	r = Fn4397(m, e9)
	a = m.M
	if r == 0 {
		i = c
		n = c
		j = cI
		k = l
		s = cJ
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fb = m.G43
	if fa == fb {
		goto bw
	}
	cO = -2147483648
	D = r
	cP = b + 68
	aR = 0
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	t = Fn4403(m, D, cP, cO)
	a = m.M
	Fn4354(m, aR)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto Q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if t != 0 {
		goto by
	}
	i = c
	n = c
	j = 0
	k = l
	s = cJ
	goto c
bw:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cK {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK + 1
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cL + 1
bA:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	cO = 1
	D = aP
	cP = b + 64
	aR = aQ
	goto bx
by:
	fc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fd = m.G43
	if fc == fd {
		goto bB
	}
	E = 0
	u = l
	cW = b + 64 | 4
	cX = -2147483647
bC:
	fe = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	ff = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[47])))
	if v == 0 {
		goto bl
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cY + 1
bD:
	F = m.Env.PyObject_Vectorcall(m, u, cW, cX, v)
	a = m.M
	Fn4354(m, E)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto S
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		goto T
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if F != 0 {
		goto bE
	}
	c5 = 0
	i = c
	n = c
	j = c5
	k = c5
	s = 300
	goto c
bB:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cS + 1
bF:
	cT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cT + 1
bG:
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto V
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	E = aT
	u = aS
	cW = b + 64
	cX = 2
	goto bC
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483646), int32(0))
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto W
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	c8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c8 {
		goto X
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c9
	if c9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if U == 0 {
		f = cG
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dc {
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dd
	if dd != 0 {
		goto d
	}
	de = U
	goto I
}
func Fn8745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, eq, b, ae, aY, aZ, bx, a0, by, a1, bz, a2, er, es, bA, et int32
	var af, bB, a3, bC, eu, ag, bD, a4, bE, ev, bF, ew, bG, a5, bH, ex int32
	var bI, ey, bJ, a6, bK, ez, ah, bL, a7, bM, eA, bN, eB, bO, a8, eC int32
	var ai, eD, eE, eF, aj, bP, bQ, ak, bR, bS, al, bT, a9, ba, bb, bU int32
	var eG, am, bV, bW, eH, an, bX, bY, eI, bZ, eJ, eK, eL, b0, eM, eN int32
	var eO, ao, b1, eP, b2, eQ, bc, eR, bd, c, k, be, o, bf, eS, b3 int32
	var b4, eT, bg, eU, H, b5, E, eV, b6, b7, b8, eW, eX, eY, ap, b9 int32
	var ca, aq, cb, cc, ar, cd, ce, as, cf, cg, at, ch, ci, au, cj, ck int32
	var cl, cm, eZ, e0, e1, cn, g, e2, p, e3, co, e4, e5, e6, I, bh int32
	var cp, bi, cq, cr, cs, ct, J, cu, bj, bk, bl, e7, e8, bm, cv, e9 int32
	var fa, bn, cw, cx, fb, fc, K, cy, av, cz, cA, fd, bo, fe, L, cB int32
	var cC, ff, fg, fh, cD, q, aw, cE, cF, cG, cH, cI, h, fi, fj, fk int32
	var fl, cJ, cK, cL, cM, fm, bp, fn, N, cN, cO, fo, fp, fq, cP, r int32
	var ax, cQ, cR, cS, cT, i, fr, fs, bq, cU, ft, fu, ay, fv, cV, cW int32
	var fw, cX, O, br, fx, cY, fy, fz, cZ, c0, az, c1, fA, c2, aA, c3 int32
	var c4, P, fB, fC, fD, fE, c5, c6, c7, c8, fF, fG, fH, aB, c9, aC int32
	var da, j, fI, bs, l, Q, fJ, fK, db, dc, d, e, fL, dd, de, fM int32
	var fN, fO, fP, fQ, df, bt, dg, dh, bu, fR, di, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, aD, dj, dk, dl, dm, s, t, n, dn, f3 int32
	var u, do, f4, f5, dp, dq, dr, v, f6, f7, R, ds, dt, du, f8, f9 int32
	var S, dv, dw, aE, dx, dy, dz, F, dA, dB, dC, ga, dD, dE, gb, gc int32
	var gd, dF, T, aF, aG, aH, aI, dG, dH, aJ, aK, aL, aM, dI, dJ, U int32
	var V, W, X, dK, dL, dM, dN, dO, dP, aN, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, bv, d0, d1, d2, w, x, y, z, A, d3, Y, B int32
	var G, Z, aa, C, d4, d5, d6, d7, d8, d9, aO, aP, aQ, ea, eb, D int32
	var f, aR, ec, ed, aS, ee, ef, aT, eg, eh, aU, ei, ej, aV, ek, el int32
	var aW, em, en, aX, eo, ep, ab, ac int32
	var bw, ge, gf, gg, gh int64
	var gi float64
	_, _, _, _, _, _ = eF, eV, eY, fE, fH, gd
	ad = 0
	eq = m.G0
	b = eq - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	ae = m.G1
	ge = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gh
	if l3 == ad {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto l
	}
	if aY == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 71565
	eV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	b6 = E + 6181
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if l2 < 1 {
		goto au
	}
	b7 = 3
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	if l2 < 1 {
		goto aw
	}
	b8 = E + 30144
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, E+122397, b)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if at == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if au == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
r:
	cl = m.G1
	Fn8628(m, cl+71561, 26, cl+726)
	a = m.M
	ab = 0
	ac = b
g:
	m.G0 = ac + 176
	return ab
h:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aR == 0 {
		goto s
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ec {
		goto s
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ed
	if ed != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if aS == 0 {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ee {
		goto t
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ef
	if ef != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if aT == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eg {
		goto u
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eh
	if eh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if aU == 0 {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ei {
		goto v
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ej
	if ej != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if aV == 0 {
		goto w
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ek {
		goto w
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = el
	if el != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if aW == 0 {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if aX == 0 {
		ab = D
		ac = f
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eo {
		ab = D
		ac = f
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ep
	if ep != 0 {
		ab = D
		ac = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ab = D
	ac = f
	goto g
L:
	ea = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ea {
		D = aO
		f = aP
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eb
	if eb != 0 {
		D = aO
		f = aP
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	D = aO
	f = aP
	goto h
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d4 {
		goto M
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d5
	if d5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if C == 0 {
		goto y
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d6 {
		goto y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d7
	if d7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if aa == 0 {
		D = Y
		f = Z
		goto h
	}
	aO = Y
	aP = Z
	aQ = aa
	goto L
a:
	d3 = m.G1
	Fn8628(m, d3+71561, A, d3+726)
	a = m.M
	Y = 0
	B = w
	G = x
	Z = b
	aa = y
	C = z
	goto i
N:
	d2 = 0
	w = d2
	x = g
	y = c
	z = d2
	A = 35
	goto a
O:
	w = d0
	x = h
	y = c
	z = 0
	A = d1
	goto a
P:
	d0 = 0
	d1 = 37
	goto O
Q:
	dZ = m.G1
	Fn8628(m, dZ+71561, 41, dZ+726)
	a = m.M
	bv = 0
	Y = bv
	B = bv
	G = i
	Z = b
	aa = c
	C = bv
	goto i
R:
	dY = m.G1
	Fn8628(m, dY+71561, dX, dY+726)
	a = m.M
	Y = 0
	B = dS
	G = dT
	Z = dU
	aa = dV
	C = dW
	goto i
S:
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
T:
	dS = dK
	dT = dL
	dU = dM
	dV = dN
	dW = dO
	dX = dP
	goto R
j:
	X = 0
	if W == X {
		dS = X
		dT = U
		dU = b
		dV = c
		dW = X
		dX = V
		goto R
	}
	dK = X
	dL = U
	dM = b
	dN = c
	dO = X
	dP = V
	aN = W
	goto S
U:
	dI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dI {
		U = aK
		V = aL
		W = aM
		goto j
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dJ
	if dJ != 0 {
		U = aK
		V = aL
		W = aM
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	U = aK
	V = aL
	W = aM
	goto j
A:
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto V
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	if aF == 0 {
		U = aG
		V = aH
		W = aI
		goto j
	}
	aJ = aF
	aK = aG
	aL = aH
	aM = aI
	goto U
b:
	fi = m.G31
	if o == fi {
		goto W
	}
	fj = m.G30
	if o == fj {
		goto W
	}
	fk = m.G5
	if o != fk {
		goto ay
	}
W:
	fl = m.G31
	cL = base.B2i32(o == fl)
az:
	if cL != 0 {
		goto aA
	}
	i = h
B:
	fr = m.G5
	if c != fr {
		goto aB
	}
	fs = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[52])))
	cU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cU {
		ay = bq
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cU + 1
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[52])))
	ay = fu
aC:
	fv = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(fv)))
	if cV <= 1073741823 {
		goto aD
	}
	cW = 0
	s = cW
	t = cW
	n = ay
e:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eS
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dn
	f3 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[53])))
	if u == dn {
		goto aE
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = do + 1
aF:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[54])))
	dp = m.Env.PyObject_Vectorcall(m, f5, b+144|4, int32(-2147483644), u)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	if dp != 0 {
		goto aG
	}
aE:
	w = s
	x = i
	y = n
	z = t
	A = 46
	goto a
Y:
	if cz != 0 {
		goto aH
	}
	h = g
	goto b
k:
	cz = base.B2i32(0 < av)
	goto Y
C:
	if K != 0 {
		goto aI
	}
	h = g
	goto b
aJ:
	fb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	K = fb - fc
	goto C
Z:
	cx = m.G1
	Fn8628(m, cx+71561, 33, cx+726)
	a = m.M
	aO = 0
	aP = b
	aQ = c
	goto L
D:
	e2 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[55])))
	e3 = m.G5
	if p == e3 {
		goto aa
	}
	if k != p {
		goto aK
	}
	h = g
	goto b
aL:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto aM
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cm, e0)
	a = m.M
	if e1 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	cn = Fn8635(m, bg)
	a = m.M
	if cn == 0 {
		goto Z
	}
	g = cn
	goto D
E:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aN:
	b4 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[56])))
	bg = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[57])))
	eU = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, eT, bg, eU)
	a = m.M
	if H == 0 {
		goto aL
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		g = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b5 + 1
	g = H
	goto D
H:
	switch l2 + -1 {
	case 0:
		a9 = ad
		ba = 0
		goto ab
	case 1:
		bS = ad
		goto ac
	case 2:
		goto aO
	default:
		goto ar
	}
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto f
I:
	a2 = 0
	er = m.G1
	es = Fn8746(m, l3, l1+l2<<2, b+144, a2, b+112, l2, aY, er+71565, a2)
	a = m.M
	if es < a2 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bA != 0 {
		a3 = bA
		goto aP
	}
	et = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[58])))
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	a3 = af
aP:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bC != 0 {
		a4 = bC
		goto aR
	}
	eu = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[59])))
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bD + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	a4 = ag
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bE != 0 {
		a5 = bE
		goto aT
	}
	ev = m.G30
	bF = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < bF {
		goto aU
	}
	ew = m.G30
	*(*int32)(unsafe.Add(a, uint32(ew))) = bF + 1
aU:
	bG = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	a5 = bG
aT:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bH != 0 {
		a6 = bH
		goto aV
	}
	ex = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < bI {
		goto aW
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = bI + 1
aW:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	a6 = bJ
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bK != 0 {
		a7 = bK
		goto aX
	}
	ez = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[52])))
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bL + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	a7 = ah
aX:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM != 0 {
		a8 = bM
		goto aZ
	}
	eA = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < bN {
		goto a0
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = bN + 1
a0:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	a8 = bO
aZ:
	if l2 != 0 {
		bd = a4
		c = a6
		k = a7
		be = a3
		o = a5
		bf = a8
		goto E
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eC != 0 {
		bd = a4
		c = a6
		k = a7
		be = a3
		o = a5
		bf = a8
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai + 71565
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai + 122975
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ai+122397, b+80)
	a = m.M
	goto l
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bz + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	goto I
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < by {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = by + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	goto J
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bx {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bx + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	goto K
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bU + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb
	if ba != 0 {
		bW = ba
		goto a5
	}
	eG = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[58])))
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bV {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bV + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	bW = am
a5:
	if a9 != 0 {
		bY = a9
		goto a7
	}
	eH = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[59])))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bX + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	bY = an
a7:
	eI = m.G30
	bZ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < bZ {
		goto a9
	}
	eJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bZ + 1
a9:
	eK = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	eL = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < b0 {
		goto ba
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = b0 + 1
ba:
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eN
	eO = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[52])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	eP = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < b2 {
		goto bc
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = b2 + 1
bc:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	eR = m.G30
	bd = bY
	c = bc
	k = ao
	be = bW
	o = eR
	bf = bc
	goto E
ac:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bT + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	a9 = bS
	ba = al
	goto ab
aO:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bR {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bR + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	bS = ak
	goto ac
as:
	b6 = E + 7131
	goto at
au:
	b7 = 1
	goto av
aw:
	b8 = E + 122975
	goto ax
ad:
	cw = 0
	if cw <= bn {
		cz = bn
		goto Y
	}
	w = cw
	x = g
	y = c
	z = 0
	A = 34
	goto a
aa:
	e9 = m.Env.PyObject_RichCompare(m, k, p, int32(4))
	a = m.M
	fa = Fn8748(m, e9)
	a = m.M
	bn = fa
	goto ad
aK:
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e4 = m.G35
	if co == e4 {
		e5 = Fn8747(m, k, p)
		a = m.M
		bn = e5
		goto ad
	}
	e6 = m.G36
	if co != e6 {
		goto aa
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if I != bh {
		goto bf
	}
	J = int32(uint32(I) >> 3)
bg:
	if J != 0 {
		goto bh
	}
	h = g
	goto b
bf:
	cp = 3
	bi = I & cp
	cq = bh & cp
	if !(uint32(bi) <= uint32(cq)) {
		av = -1
		goto k
	}
	if !(uint32(cq) <= uint32(bi)) {
		av = 1
		goto k
	}
	cr = 3
	cs = int32(uint32(I) >> (uint(cr) % 32))
	ct = (cs - int32(uint32(bh)>>(uint(cr)%32))) * (1 - bi)
	if ct != 0 {
		av = ct
		goto k
	}
	J = cs
	goto bg
bh:
	if J == 1 {
		goto aJ
	}
	cu = J<<2 + 8
	bj = k + cu
	bk = J
	bl = p + cu
bi:
	e7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = e7 - e8
	if uint32(bk) < 2 {
		K = bm
		goto C
	}
	cv = -4
	if bm == 0 {
		bj = bj + cv
		bk = bk + -1
		bl = bl + cv
		goto bi
	}
	K = bm
	goto C
aI:
	if I&2 != 0 {
		goto bj
	}
	cy = K
bk:
	av = cy
	goto k
bj:
	cy = 0 - K
	goto bk
aH:
	cA = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[56])))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[60])))
	fe = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, fd, bo, fe)
	a = m.M
	if L == 0 {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cB {
		q = L
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cB + 1
	q = L
ae:
	aw = Fn8749(m, g, q)
	a = m.M
	if aw != 0 {
		goto bm
	}
	cE = 0
	T = q
	aF = cE
	aG = g
	aH = 35
	aI = cE
	goto A
bl:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bn
	}
	ff = m.G11
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cC, fg)
	a = m.M
	if fh == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cD = Fn8635(m, bo)
	a = m.M
	if cD == 0 {
		goto N
	}
	q = cD
	goto ae
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		h = aw
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		h = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = aw
	goto b
ay:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cJ <= cK {
		cL = cK
		goto az
	}
	d0 = cJ
	d1 = 36
	goto O
aA:
	cM = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[56])))
	bp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[61])))
	fn = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bp, fn)
	a = m.M
	if N == 0 {
		goto bo
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		r = N
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cN + 1
	r = N
ag:
	ax = Fn8749(m, h, r)
	a = m.M
	if ax != 0 {
		goto bp
	}
	aJ = r
	aK = h
	aL = 37
	aM = 0
	goto U
bo:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bq
	}
	fo = m.G11
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cO, fp)
	a = m.M
	if fq == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cP = Fn8635(m, bp)
	a = m.M
	if cP == 0 {
		goto P
	}
	r = cP
	goto ag
bp:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		i = ax
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	if cT != 0 {
		i = ax
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = ax
	goto B
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	ga = Fn8751(m)
	a = m.M
	if ga != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dA
	dD = m.G1
	if l != 0 {
		goto bs
	}
	dE = 30144
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD + dE
	gb = m.G25
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dD+59132, b+64)
	a = m.M
br:
	if l == 0 {
		goto Q
	}
	dF = 0
	T = l
	aF = dF
	aG = i
	aH = 41
	aI = dF
	goto A
c:
	w = e
	x = i
	y = c
	z = d
	A = F
	goto a
F:
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[62])))
	R = m.Env.PyUnicode_Concat(m, f7, v)
	a = m.M
	if R != 0 {
		goto bu
	}
	dK = e
	dL = i
	dM = b
	dN = c
	dO = d
	dP = 43
	aN = v
	goto S
ak:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = dl
	t = dk
	n = dm
	goto e
aB:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if fx&4 != 0 {
		goto bv
	}
	cY = 0
	s = cY
	t = cY
	n = c
	goto e
aD:
	fw = m.G5
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = cX
	O = 0
	if cX == O {
		dk = O
		dl = O
		dm = ay
		goto ak
	}
	s = O
	t = O
	n = ay
	goto e
bv:
	fy = m.G21
	if br == fy {
		goto bw
	}
	fz = m.G20
	if br != fz {
		goto bx
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cZ != 2 {
		P = cZ
		goto al
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c1 {
		c2 = c0
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = c1 + 1
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c2 = fA
by:
	aA = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c3 {
		d = az
		e = aA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c3 + 1
	d = az
	e = aA
d:
	fL = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[63])))
	if d == dd {
		goto bz
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fM = m.G36
	if de != fM {
		goto bA
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fN&-6 != 8 {
		goto am
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = base.B2i32(fO != 3)
an:
	if bt != 0 {
		goto bB
	}
bz:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dg + 1
bC:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if dh <= 1073741823 {
		goto bD
	}
	s = e
	t = d
	n = e
	goto e
bx:
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == 0 {
		goto Q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(fI)+112))
	l = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if l != 0 {
		goto bE
	}
	dA = 0
	goto ai
bF:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9 + 1
bG:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		d = aB
		e = aC
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = da + 1
	d = aB
	e = aC
	goto d
al:
	if P < 3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fB = m.G1
	fC = m.G25
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+122481, b+32)
	a = m.M
	c5 = 0
	w = c5
	x = i
	y = c
	z = c5
	A = 41
	goto a
bw:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c4 == 2 {
		goto bF
	}
	P = c4
	goto al
bH:
	c6 = 0
	if P < c6 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	c7 = m.G1
	if P != 0 {
		goto bJ
	}
	c8 = 30144
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7 + c8
	fF = m.G25
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, c7+59132, b+48)
	a = m.M
bI:
	w = c6
	x = i
	y = c
	z = 0
	A = 41
	goto a
bJ:
	c8 = 122975
	goto bK
bE:
	Q = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Q == 0 {
		dA = 1
		goto ai
	}
	fJ = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	fK = Fn8750(m, fJ)
	a = m.M
	if !(0 <= fK) {
		T = l
		aF = Q
		aG = i
		aH = 41
		aI = j
		goto A
	}
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		d = l
		e = Q
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		d = l
		e = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = l
	e = Q
	goto d
bD:
	dj = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		s = e
		t = d
		n = e
		goto e
	}
	dk = d
	dl = e
	dm = e
	goto ak
G:
	if aD != 0 {
		v = aD
		goto F
	}
	F = 43
	goto c
bL:
	fW = m.G35
	if bu != fW {
		goto bM
	}
	fX = m.G35
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
	fZ = m.T0[fY].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aD = fZ
	goto G
am:
	fT = m.G36
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	fV = m.T0[fU].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aD = fV
	goto G
bB:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fR = m.G17
	if bu != fR {
		goto bN
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		v = d
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = di + 1
	v = d
	goto F
bA:
	fP = m.G35
	if de == fP {
		gi = *(*float64)(unsafe.Add(a, uint32(d)+8))
		bt = base.F64_ne(gi, float64(3))
		goto an
	}
	fQ = m.Env.PyObject_RichCompare(m, d, dd, int32(3))
	a = m.M
	df = Fn8748(m, fQ)
	a = m.M
	if 0 <= df {
		bt = df
		goto an
	}
	F = 42
	goto c
bN:
	fS = m.G36
	if bu != fS {
		goto bL
	}
	goto am
bM:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[64])))
	f2 = m.Env.PyObject_Format(m, d, f1)
	a = m.M
	aD = f2
	goto G
aG:
	Y = dp
	B = s
	G = i
	Z = b
	aa = n
	C = t
	goto i
bu:
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ds {
		goto ao
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dt
	if dt != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	f8 = m.G25
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	S = Fn8626(m, f9, b+148, -2147483647, du)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	aE = 43
	if S == 0 {
		F = aE
		goto c
	}
	dx = 0
	Fn8661(m, S, dx, dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		F = aE
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dz
	if dz != 0 {
		F = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = aE
	goto c
bs:
	dE = 122975
	goto bt
}
func Fn9424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, dJ, b, e, dK, dL, a7, ay, dM, dN, dO, v, a8, az, dP, dQ int32
	var j, a9, ba, bb, bc, dR, dS, dT, dU, bd, be, bf, bg, bh, aj, dV int32
	var dW, dX, dY, R, aA, bi, bj, bk, bl, dZ, aB, d0, S, bm, bn, d1 int32
	var d2, d3, bo, aC, aD, aE, aF, bp, bq, br, w, d4, bs, d5, bt, d6 int32
	var d7, k, bu, bv, d8, bw, d9, bx, ea, eb, l, by, bz, ec, ed, ee int32
	var ef, bA, aG, bB, bC, bD, bE, bF, eg, aH, eh, T, bG, bH, ei, ej int32
	var ek, bI, aI, x, el, bJ, em, bK, en, eo, n, bL, bM, ep, bN, eq int32
	var bO, er, es, y, bP, bQ, et, bR, bS, bT, eu, ev, ak, ew, ex, ey int32
	var bU, bV, ez, aJ, eA, U, bW, bX, eB, eC, eD, bY, aK, z, eE, bZ int32
	var eF, b0, eG, eH, o, b1, aL, b2, b3, eI, b4, eJ, b5, eK, eL, A int32
	var b6, b7, eM, b8, b9, eN, aM, B, eO, ca, aN, cb, aO, cc, eP, V int32
	var W, X, C, cd, eQ, eR, eS, eT, eU, eV, Y, ce, cf, cg, ch, ci int32
	var cj, eW, al, ck, cl, aP, aQ, D, E, cm, am, cn, co, cp, cq, cr int32
	var cs, ct, r, s, t, u, aR, cu, F, cv, G, cw, p, f, cx, eX int32
	var aS, eY, Z, cy, cz, eZ, e0, e1, cA, q, e2, cB, e3, cC, e4, e5 int32
	var g, cD, cE, e6, e7, e8, e9, cF, fa, cG, aT, cH, aU, aV, cI, cJ int32
	var aW, cK, fb, aa, cL, aX, aY, cM, fc, cN, aZ, H, fd, fe, ff, an int32
	var a0, cO, a1, cP, fg, cQ, a2, cR, fh, cS, ab, a3, fi, ao, cT, cU int32
	var fj, fk, ap, cV, cW, cX, cY, cZ, c0, aq, c1, ac, fl, fm, fn, fo int32
	var c2, c3, c4, fp, fq, fr, fs, ar, ft, a4, fu, fv, ad, fw, fx, fy int32
	var fz, c5, c6, c7, c8, fA, fB, ae, fC, fD, fE, a5, I, c9, fF, fG int32
	var fH, fI, fJ, fK, da, J, db, dc, dd, de, df, dg, dh, fL, as, di int32
	var dj, a6, af, fM, fN, ag, dk, dl, K, fO, fP, L, dm, dn, do, at int32
	var dp, dq, N, fQ, fR, O, dr, ds, ah, fS, fT, P, dt, du, dv, dw int32
	var au, dx, dy, c, d, av, dz, dA, h, i, aw, dB, dC, dD, dE, ai int32
	var ax, dF, dG, fU, dH, fV, dI int32
	_ = fk
	Q = 0
	dJ = m.G0
	b = dJ - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dK {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
		dI = Q
	}
ap:
	m.G0 = b + 48
	return dI
h:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dI = fV
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto h
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ax == 0 {
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		goto i
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fU == 0 {
		goto c
	}
	dH = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, dH+79704, ai, dH+918)
	a = m.M
	goto c
b:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aw == 0 {
		goto j
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto j
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC
	if dC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
j:
	if i == 0 {
		ai = h
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dD {
		ai = h
		goto d
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dE
	if dE != 0 {
		ai = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ai = h
	goto d
a:
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av == 0 {
		h = c
		i = d
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		h = c
		i = d
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dA
	if dA != 0 {
		h = c
		i = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = c
	i = d
	goto b
x:
	h = 1278
	i = 0
	goto b
y:
	c = 1279
	d = 0
	goto a
z:
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[65])))
	O = m.Env.PyUnicode_Concat(m, fR, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if O != 0 {
		goto aq
	}
	c = 1281
	d = N
	goto a
A:
	Fn8949(m, l1, s, r, t)
	a = m.M
	c = 1286
	d = 0
	goto a
B:
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[66])))
	ag = m.Env.PyUnicode_Concat(m, fN, af)
	a = m.M
	if ag != 0 {
		goto ar
	}
	c = 1292
	d = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	goto c
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fw = m.G31
	if ad == fw {
		goto D
	}
	fx = m.G30
	if ad == fx {
		goto D
	}
	fy = m.G5
	if ad != fy {
		goto as
	}
D:
	fz = m.G31
	c7 = base.B2i32(ad == fz)
at:
	if c7 != 0 {
		goto au
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ae = m.Env.PyObject_Repr(m, fB)
	a = m.M
	if ae != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h = 1293
	i = c8
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if u != 0 {
		goto aw
	}
	cu = 0
	p = cu
	f = cu
m:
	cx = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[67])))
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[68])))
	eY = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aS, eY)
	a = m.M
	if Z == 0 {
		goto ax
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		q = Z
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy + 1
	q = Z
E:
	e2 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[69])))
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cC == 0 {
		goto ay
	}
	e4 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, q, cB)
	a = m.M
	g = e4
az:
	if g != 0 {
		goto aA
	}
	Fn8949(m, l1, s, r, t)
	a = m.M
	c = 1286
	d = q
	goto a
n:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aQ
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	if am == cn {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if E == 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
F:
	d4 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[70])))
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bt == 0 {
		goto aB
	}
	d6 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, w, bs)
	a = m.M
	k = d6
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k != 0 {
		goto aD
	}
	c = 1278
	d = 0
	goto a
ao:
	if l2 != 0 {
		goto aE
	}
	c = 1294
	d = 0
	goto a
an:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bp
	if l2 == bp {
		r = aD
		s = aE
		t = aF
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bq {
		aP = l2
		aQ = aD
		D = aE
		E = aF
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq + 1
	aP = l2
	aQ = aD
	D = aE
	E = aF
	goto n
am:
	dL = m.G5
	if l2 == dL {
		goto aF
	}
	a7 = 1251
	ay = 0
	if l2 == ay {
		c = a7
		d = ay
		goto a
	}
	dM = m.G1
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	m.Env.PyErr_SetString(m, dO, dM+77816)
	a = m.M
	c = a7
	d = ay
	goto a
aF:
	v = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 + 1
aG:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	j = m.Env.PyObject_VectorcallMethod(m, dQ, b, int32(-2147483647), az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb
	bc = 1275
	if j == bb {
		c = bc
		d = az
		goto a
	}
	dR = m.G31
	if j == dR {
		goto H
	}
	dS = m.G30
	if j == dS {
		goto H
	}
	dT = m.G5
	if j != dT {
		goto aH
	}
H:
	dU = m.G31
	bf = base.B2i32(j == dU)
aI:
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
	if bf == 0 {
		goto aJ
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
	dX = m.G6
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	R = Fn8957(m, dY, b+4, -2147483647, aj)
	a = m.M
	Fn8899(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	if R != 0 {
		goto aK
	}
	ai = 1276
	goto d
aH:
	bd = 0
	be = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if be < bd {
		c = bc
		d = bd
		goto a
	}
	bf = be
	goto aI
aJ:
	bl = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[67])))
	aB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[73])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aB, d0)
	a = m.M
	if S == 0 {
		goto aL
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bm + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	w = S
	goto F
aK:
	aA = 0
	Fn8996(m, R, aA, aA, aA)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	h = 1276
	i = bk
	goto b
aL:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto K
	}
	d1 = m.G11
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bn, d2)
	a = m.M
	if d3 != 0 {
		goto aN
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	h = 1278
	i = bo
	goto b
K:
	aC = Fn8967(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	if aC != 0 {
		w = aC
		goto F
	}
	goto x
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aE:
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < br {
		a6 = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = br + 1
	a6 = l2
	goto k
aB:
	d7 = m.Env.PyObject_GetAttr(m, w, bs)
	a = m.M
	k = d7
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	d8 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[74])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bx == 0 {
		goto aO
	}
	ea = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, k, bw)
	a = m.M
	l = ea
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[75])))
	ef = m.Env.PyObject_GetOptionalAttr(m, ed, ee, b)
	a = m.M
	if ef != 0 {
		goto aQ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bA + 1
aR:
	bB = l
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bB
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[67])))
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[73])))
	eh = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aH, eh)
	a = m.M
	if T == bE {
		goto aT
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bG + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	x = T
aV:
	el = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[70])))
	em = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bK == 0 {
		goto aW
	}
	en = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, x, bJ)
	a = m.M
	n = en
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n != 0 {
		goto aY
	}
	h = 1279
	i = 0
	goto b
aO:
	eb = m.Env.PyObject_GetAttr(m, k, bw)
	a = m.M
	l = eb
	goto aP
aQ:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if aG != 0 {
		bB = aG
		goto aS
	}
	c = 1277
	d = 0
	goto a
aT:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto O
	}
	ei = m.G11
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bH, ej)
	a = m.M
	if ek != 0 {
		goto aZ
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	c = 1279
	d = bI
	goto a
O:
	aI = Fn8967(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI
	if aI == 0 {
		goto y
	}
	x = aI
	goto aV
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aW:
	eo = m.Env.PyObject_GetAttr(m, x, bJ)
	a = m.M
	n = eo
	goto aX
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	ep = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[74])))
	eq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bO == 0 {
		goto a0
	}
	er = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, n, bN)
	a = m.M
	y = er
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y == 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if et != y {
		goto a2
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ak = m.Env.PyObject_Repr(m, ev)
	a = m.M
	if ak != 0 {
		goto a3
	}
	h = 1281
	i = bT
	goto b
a0:
	es = m.Env.PyObject_GetAttr(m, n, bN)
	a = m.M
	y = es
	goto a1
a2:
	bV = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[67])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[73])))
	eA = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aJ, eA)
	a = m.M
	if U == 0 {
		goto a4
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	z = U
a6:
	eE = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[70])))
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if b0 == 0 {
		goto a7
	}
	eG = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, z, bZ)
	a = m.M
	o = eG
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	b1 = 1282
	aL = 0
	if o == aL {
		c = b1
		d = aL
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	eI = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[76])))
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b5 == 0 {
		goto a9
	}
	eK = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, o, b4)
	a = m.M
	A = eK
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	if A == 0 {
		c = b1
		d = aL
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if eM != A {
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aM = eN
bb:
	B = *(*int32)(unsafe.Add(a, uint32(aM)))
	if B == 0 {
		goto bc
	}
	eO = m.G5
	if B != eO {
		goto bd
	}
bc:
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if ca != 0 {
		aM = ca
		goto bb
	}
	aN = 0
	V = aN
	W = aN
	X = aN
be:
	C = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cd + 1
bf:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eT
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Y = m.Env.PyObject_VectorcallMethod(m, eV, b, int32(-2147483643), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cg
	if Y == cg {
		r = V
		s = W
		t = X
		goto l
	}
	ch = Fn9287(m, l0, Y, b+44)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	if ch == 1 {
		goto bg
	}
	if ch != 0 {
		r = V
		s = W
		t = X
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = eW
	aQ = V
	D = W
	E = X
	goto n
a3:
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[78])))
	ex = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ey = m.G17
	if ex == ey {
		N = ak
		goto z
	}
	bU = Fn9299(m, ak, ew)
	a = m.M
	if bU != 0 {
		N = bU
		goto z
	}
	c = 1281
	d = 0
	goto a
a4:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto X
	}
	eB = m.G11
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bX, eC)
	a = m.M
	if eD != 0 {
		goto bh
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bY
	c = 1282
	d = bY
	goto a
X:
	aK = Fn8967(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	if aK != 0 {
		z = aK
		goto a6
	}
	c = 1282
	d = 0
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a7:
	eH = m.Env.PyObject_GetAttr(m, z, bZ)
	a = m.M
	o = eH
	goto a8
a9:
	eL = m.Env.PyObject_GetAttr(m, o, b4)
	a = m.M
	A = eL
	goto ba
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cb + 1
bi:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cc {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc + 1
bj:
	eP = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	V = B
	W = aO
	X = eP
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = W
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ck {
		goto q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cl
	if cl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
aw:
	F = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cv + 1
bk:
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	if G == 0 {
		p = 0
		f = F
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		p = G
		f = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cw + 1
	p = G
	f = F
	goto m
ax:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bl
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cz, e0)
	a = m.M
	if e1 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cA = Fn8967(m, aS)
	a = m.M
	if cA == 0 {
		goto A
	}
	q = cA
	goto E
ay:
	e5 = m.Env.PyObject_GetAttr(m, q, cB)
	a = m.M
	g = e5
	goto az
aA:
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if f == g {
		ao = 1
		goto r
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+84))
	if -1 < e7 {
		goto s
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if e8&64 == 0 {
		goto s
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(e9)+84))
	if -1 < cF {
		goto Z
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fa&64 == 0 {
		goto Z
	}
	cG = 1
	if f == g {
		aa = cG
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aT == 0 {
		goto bm
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if 1 <= cH {
		goto bn
	}
	cL = 0
bo:
	ao = cL
r:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	if u == 0 {
		goto ab
	}
	fj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if fj == p {
		goto ab
	}
	fk = m.Env.PyException_SetTraceback(m, u, p)
	a = m.M
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = u
	if ap == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	if ao != 0 {
		goto bp
	}
	Fn8949(m, l1, s, r, t)
	a = m.M
	c = 1284
	d = aq
	goto a
s:
	fi = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	ao = fi
	goto r
Z:
	if cF&67108864 == 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aX {
		goto bq
	}
	a3 = 0
ac:
	ao = a3
	goto r
e:
	cL = aa
	goto bo
bm:
	aW = f
br:
	if aW == 0 {
		goto bs
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if cK != g {
		aW = cK
		goto br
	}
	aa = cG
	goto e
bn:
	aU = aT + 16
	aV = cH + -1
bt:
	cI = *(*int32)(unsafe.Add(a, uint32(aU)))
	cJ = base.B2i32(cI == g)
	if cI == g {
		aa = cJ
		goto e
	}
	if aV != 0 {
		aU = aU + 4
		aV = aV + -1
		goto bt
	}
	aa = cJ
	goto e
bs:
	fb = m.G14
	aa = base.B2i32(g == fb)
	goto e
bq:
	aY = g + 16
	cM = aX
bu:
	fc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if f == fc {
		goto bv
	}
	cN = cM + -1
	if cN != 0 {
		aY = aY + 4
		cM = cN
		goto bu
	}
	aZ = 0
bw:
	H = *(*int32)(unsafe.Add(a, uint32(g+16+aZ<<2)))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+84))
	if -1 < fe {
		goto f
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if ff&64 == 0 {
		goto f
	}
	an = 1
	if f == H {
		ab = an
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if a0 == 0 {
		goto bx
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if cO < 1 {
		goto f
	}
	a1 = a0 + 16
	cP = cO
by:
	fg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fg == H {
		ab = an
		goto g
	}
	cQ = cP + -1
	if cQ == 0 {
		goto f
	}
	a1 = a1 + 4
	cP = cQ
	goto by
bv:
	a3 = 1
	goto ac
g:
	a3 = ab
	goto ac
bz:
	ab = 0
	goto g
f:
	cS = aZ + 1
	if cS != aX {
		aZ = cS
		goto bw
	}
	goto bz
bx:
	a2 = f
bA:
	if a2 == 0 {
		goto bB
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cR != H {
		a2 = cR
		goto bA
	}
	ab = an
	goto g
bB:
	fh = m.G14
	if H == fh {
		ab = an
		goto g
	}
	goto f
bp:
	c1 = m.G1
	Fn8947(m, c1+79670, 1284, c1+918)
	a = m.M
	Fn8948(m, l1, b+40, b+32, b+36)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fl = m.G31
	if ac == fl {
		goto ad
	}
	fm = m.G30
	if ac == fm {
		goto ad
	}
	fn = m.G5
	if ac != fn {
		goto bC
	}
ad:
	fo = m.G31
	c4 = base.B2i32(ac == fo)
bD:
	if c4 != 0 {
		goto bE
	}
	fp = m.Env.PyThreadState_Get(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8992(m, fp, fq, fr, fs)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	Fn8949(m, l1, s, r, t)
	a = m.M
	c = 1288
	d = ar
	goto a
bC:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if c2 <= c3 {
		c4 = c3
		goto bD
	}
	Fn8949(m, l1, s, r, t)
	a = m.M
	c = 1287
	d = c2
	goto a
bE:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8899(m, ft)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	fu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8899(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	fv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8899(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	Fn8949(m, l1, s, r, t)
	a = m.M
	goto C
as:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto at
	}
	c = 1290
	d = c5
	goto a
au:
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c9 + 1
bF:
	fF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fI
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	da = 0
	J = m.Env.PyObject_VectorcallMethod(m, fK, b, int32(-2147483643), da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	dd = 1294
	if J == 0 {
		c = dd
		d = da
		goto a
	}
	de = Fn9287(m, l0, J, b+44)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh
	if de == 1 {
		goto bG
	}
	if de != 0 {
		c = dd
		d = dh
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a6 = fL
	goto k
av:
	fC = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[78])))
	fD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fE = m.G17
	if fD == fE {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
		af = ae
		goto B
	}
	a5 = Fn9299(m, ae, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	if a5 != 0 {
		af = a5
		goto B
	}
	h = 1293
	i = 0
	goto b
bG:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < di {
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	fO = m.G6
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	L = Fn8957(m, fP, b+4, -2147483647, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	Fn8899(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	dm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	do = 1291
	if L == 0 {
		c = do
		d = K
		goto a
	}
	at = 0
	Fn8996(m, L, at, at, at)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dp {
		goto ai
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dq
	if dq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = do
	d = at
	goto a
aq:
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dr {
		goto aj
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ds
	if ds != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	fS = m.G6
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	P = Fn8957(m, fT, b+4, -2147483647, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	Fn8899(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dv
	dw = 1280
	if P == dv {
		c = dw
		d = ah
		goto a
	}
	au = 0
	Fn8996(m, P, au, au, au)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = dw
	d = au
	goto a
}
func Fn10283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, dP, b, c, dQ, dR, aU, dS, dT, dU, dV, aV, ar, dW, aW, dX int32
	var dY, q, dZ, aX, aY, y, d0, aZ, a0, a1, r, d1, a2, a3, z, a4 int32
	var a5, a6, aa, d2, A, a7, d3, ab, as, a8, a9, ba, bb, S, I, bc int32
	var bd, be, J, bf, bg, bh, bi, bj, bk, bl, bm, bn, d4, ac, bo, bp int32
	var at, d5, bq, br, au, av, ad, bs, e, aw, bt, bu, d6, ax, B, d7 int32
	var bv, ay, bw, az, bx, d8, i, j, k, d9, by, aA, ea, bz, eb, ec int32
	var s, ed, ee, bA, bB, bC, ef, bD, aB, eg, bE, eh, ei, t, bF, ej int32
	var aC, ek, T, bG, bH, el, em, en, aD, C, eo, bI, ep, bJ, eq, er int32
	var D, bK, bL, bM, bN, bO, bP, bQ, es, aE, et, U, bR, bS, eu, ev int32
	var ew, aF, E, ex, bT, ey, bU, ez, eA, n, bV, bW, bX, eB, bY, aG int32
	var eC, bZ, eD, eE, b0, b1, b2, b3, b4, eF, aH, eG, V, b5, b6, eH int32
	var eI, eJ, aI, b7, eK, eL, eM, aJ, aK, aL, b8, b9, ca, eN, eO, F int32
	var aM, cb, cc, eP, eQ, u, eR, cd, eS, ce, eT, eU, v, cf, cg, ch int32
	var eV, ci, aN, eW, cj, eX, eY, ck, cl, cm, cn, co, cp, W, eZ, cq int32
	var aO, e0, cr, e1, e2, g, cs, ct, cu, e3, e4, X, cv, aP, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, K, L, cJ, cK, h int32
	var ae, cL, cM, N, af, cN, cO, cP, e5, e6, e7, O, e8, cQ, e9, fa int32
	var fb, cR, fc, fd, fe, ff, G, cS, cT, cU, cV, cW, cX, cY, fg, cZ int32
	var c0, fh, fi, fj, l, Y, P, w, x, fk, fl, fm, fn, fo, aQ, c1 int32
	var c2, fp, fq, fr, fs, aR, Q, o, p, c3, ag, c4, c5, c6, c7, ah int32
	var c8, c9, ai, da, db, dc, aj, dd, de, df, ak, dg, dh, di, al, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, f, ft, ds, fu, dt, fv, fw, fx int32
	var du, fy, fz, fA, fB, H, dv, dw, dx, dy, dz, dA, dB, fC, am, dC int32
	var dD, aS, aT, dE, dF, dG, fD, d, an, dH, dI, Z, ao, dJ, dK, ap int32
	var dL, dM, fE, dN, fF, dO int32
	var aq int64
	R = 0
	dP = m.G0
	b = dP - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dQ {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	default:
		dO = R
	}
ar:
	m.G0 = b + 32
	return dO
j:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dO = fF
	goto ar
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10033(m, l0)
	a = m.M
	goto j
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ap == 0 {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dL {
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dM
	if dM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fE == 0 {
		goto k
	}
	dN = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, dN+14509, Z, dN+1667)
	a = m.M
	goto k
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		Z = d
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		Z = d
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		Z = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Z = d
	goto f
g:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < dG {
		goto k
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = dG + 1
	goto k
H:
	if 1073741823 < aT {
		goto g
	}
	dE = aT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dE
	if dE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto g
c:
	if f == 0 {
		goto g
	}
	ft = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[80])))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fu)+64))
	if dt != 0 {
		goto as
	}
	fv = m.Env.PyObject_Call(m, f, ds, int32(0))
	a = m.M
	H = fv
I:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto J
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if dw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dx = 583
	if H == 0 {
		d = dx
		goto a
	}
	dy = Fn10201(m, l0, H, b+28)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if dy == 1 {
		goto at
	}
	if dy != 0 {
		d = dx
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aS = dB
	aT = fC
	goto H
L:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	f = dq
	goto c
au:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj == dc {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = df
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ak == df {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto r
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	al = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = Y
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	if al == dj {
		goto s
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		goto s
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto t
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if x == 0 {
		f = P
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < do {
		f = P
		goto c
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dp
	if dp != 0 {
		f = P
		goto c
	}
	dq = P
	dr = x
	goto L
d:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = Q
	if ag == 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto v
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	ah = 583
	if p == 0 {
		d = ah
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		d = ah
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		d = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = ah
	goto a
w:
	fk = m.G31
	if l == fk {
		goto M
	}
	fl = m.G30
	if l == fl {
		goto M
	}
	fm = m.G5
	if l != fm {
		goto av
	}
M:
	fn = m.G31
	aQ = base.B2i32(l == fn)
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto N
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if aQ < 0 {
		Q = Y
		o = w
		p = x
		goto d
	}
	if aQ != 0 {
		goto au
	}
	fp = m.Env.PyThreadState_Get(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10050(m, fp, fq, fr, fs)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	Q = Y
	o = w
	p = x
	goto d
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if af == 0 {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		goto x
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cO
	if cO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cP = m.G1
	Fn10022(m, cP+14459, N, cP+1667)
	a = m.M
	Fn10204(m, l1, b+16, b+20, b+24)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	O = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if O == 0 {
		Q = i
		o = j
		p = k
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(e8)+64))
	if cQ != 0 {
		goto ax
	}
	e9 = m.Env.PyObject_Call(m, e, O, int32(0))
	a = m.M
	G = e9
O:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto P
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		goto Q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	if G == 0 {
		Q = i
		o = j
		p = k
		goto d
	}
	cW = Fn10201(m, l0, G, b+28)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if cW == 1 {
		goto ay
	}
	if cW != 0 {
		Q = i
		o = j
		p = k
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cZ
	l = fg
	Y = i
	P = cZ
	w = j
	x = k
	goto w
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae == 0 {
		N = h
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cL {
		N = h
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cM
	if cM != 0 {
		N = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = h
	goto e
l:
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		h = L
		goto b
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		h = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = L
	goto b
y:
	K = t
	L = 585
	goto l
z:
	h = 587
	goto b
S:
	eZ = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[81])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cr == 0 {
		goto az
	}
	e1 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, aO, cq)
	a = m.M
	g = e1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	cs = 590
	if g == 0 {
		N = cs
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
aB:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	X = m.Env.PyObject_VectorcallMethod(m, e4, b+4, int32(-2147483647), cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if cv < 1073741824 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
A:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cz
	if X == cz {
		N = cs
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cC
	if j == cC {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		goto C
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if k == 0 {
		f = e
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		f = e
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI == 0 {
		dq = e
		dr = k
		goto L
	}
	f = e
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	goto S
U:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	W = cp
	goto h
V:
	eR = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[83])))
	eS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if ce == 0 {
		goto aD
	}
	eT = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, u, cd)
	a = m.M
	v = eT
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if v != 0 {
		goto aF
	}
	K = u
	L = 589
	goto l
D:
	d = 583
	goto a
aG:
	eP = m.G4
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetObject(m, eQ, aY)
	a = m.M
	goto D
i:
	aM = 583
	cb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cb {
		d = aM
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cc
	if cc != 0 {
		d = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = aM
	goto a
aH:
	eN = m.G4
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetObject(m, eO, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	F = r
	goto i
aq:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	if l2 == 0 {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ca
	aS = l2
	aT = ca
	goto H
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aq
	eL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aq
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aq
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eL
	if l2 == 0 {
		Q = aJ
		o = aK
		p = aL
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b8 {
		l = l2
		Y = aJ
		P = b7
		w = aK
		x = aL
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b8 + 1
	l = l2
	Y = aJ
	P = b7
	w = aK
	x = aL
	goto w
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bt {
		goto W
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bu
	if bu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ax = d6
aI:
	B = *(*int32)(unsafe.Add(a, uint32(ax)))
	if B == 0 {
		goto aJ
	}
	d7 = m.G5
	if B != d7 {
		goto aK
	}
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bv != 0 {
		ax = bv
		goto aI
	}
	ay = 0
	i = ay
	j = ay
	k = ay
aL:
	d9 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[84])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bz == 0 {
		goto aM
	}
	eb = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, aA, by)
	a = m.M
	s = eb
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s != 0 {
		goto aO
	}
	h = 584
	goto b
X:
	if 1073741823 < av {
		e = ad
		goto m
	}
	bs = av + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bs
	if bs != 0 {
		e = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	e = ad
	goto m
ao:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d5
	if l2 == 0 {
		F = at
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bq {
		e = at
		goto m
	}
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = br
	au = l2
	av = br
	ad = at
	goto X
an:
	dR = m.G5
	if l2 == dR {
		goto aP
	}
	aU = 577
	if l2 == 0 {
		d = aU
		goto a
	}
	dS = m.G1
	dT = m.G10
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+77816)
	a = m.M
	d = aU
	goto a
aP:
	dV = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[81])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if aW == 0 {
		goto aQ
	}
	dX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, ar, aV)
	a = m.M
	q = dX
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q != 0 {
		goto aS
	}
	Z = 583
	goto f
aQ:
	dY = m.Env.PyObject_GetAttr(m, ar, aV)
	a = m.M
	q = dY
	goto aR
aS:
	dZ = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[85])))
	y = m.Env.X_PyType_Lookup(m, aX, aY)
	a = m.M
	if y == 0 {
		goto aG
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d0)+136))
	if aZ != 0 {
		goto aT
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		r = y
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
	r = y
Y:
	d1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[86])))
	z = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if z == 0 {
		goto aH
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+136))
	if a5 != 0 {
		goto aU
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	A = z
	a7 = a4
aW:
	d3 = m.G43
	if a7 == d3 {
		goto aX
	}
	S = A
	I = 0
	bc = b + 8
	bd = -2147483648
aY:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = Fn10021(m, S, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if I == be {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto Z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bi
	if bi != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	if J == bj {
		F = r
		goto i
	}
	bk = Fn10201(m, l0, J, b+28)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto aa
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bk == 1 {
		goto aZ
	}
	if bk != 0 {
		F = r
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	au = bn
	av = d4
	ad = r
	goto X
aT:
	a1 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, y, q, aX)
	a = m.M
	if a1 == 0 {
		goto D
	}
	r = a1
	goto Y
aU:
	aa = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, z, q, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	if aa == 0 {
		F = r
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	A = aa
	a7 = d2
	goto aW
aX:
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	as = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a8 + 1
a0:
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto ab
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	S = ab
	I = as
	bc = b + 4
	bd = 1
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw + 1
a2:
	az = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bx {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bx + 1
a3:
	d8 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	i = B
	j = az
	k = d8
	goto aL
aM:
	ec = m.Env.PyObject_GetAttr(m, aA, by)
	a = m.M
	s = ec
	goto aN
aO:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[87])))
	bA = Fn10247(m, s, ee)
	a = m.M
	if !(0 <= bA) {
		K = s
		L = 584
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto ac
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if bA == 0 {
		goto a4
	}
	ef = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[88])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bE == 0 {
		goto a5
	}
	eh = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, aB, bD)
	a = m.M
	t = eh
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t != 0 {
		goto a7
	}
	h = 585
	goto b
a4:
	b4 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[90])))
	eG = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aH, eG)
	a = m.M
	if V == 0 {
		goto a8
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b5 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	u = V
	goto V
a5:
	ei = m.Env.PyObject_GetAttr(m, aB, bD)
	a = m.M
	t = ei
	goto a6
a7:
	bF = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[89])))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[90])))
	ek = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aC, ek)
	a = m.M
	if T == 0 {
		goto ba
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bG + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	C = T
bc:
	eo = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[91])))
	ep = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bJ == 0 {
		goto bd
	}
	eq = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, C, bI)
	a = m.M
	D = eq
be:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	if D == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto ad
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto ae
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		goto af
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if t == D {
		goto S
	}
	bQ = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[89])))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[90])))
	et = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, es, aE, et)
	a = m.M
	if U == 0 {
		goto bf
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bR + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	E = U
bh:
	ex = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[91])))
	ey = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bU == 0 {
		goto bi
	}
	ez = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, E, bT)
	a = m.M
	n = ez
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto ag
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bX
	eB = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[88])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eC)+76))
	if bZ == bX {
		goto bk
	}
	eD = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, aG, bY, n)
	a = m.M
	b0 = eD
bl:
	if 0 <= b0 {
		goto bm
	}
	K = n
	L = 587
	goto l
ba:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ah
	}
	el = m.G11
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bH, em)
	a = m.M
	if en != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto y
ah:
	aD = Fn10029(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	if aD == 0 {
		goto y
	}
	C = aD
	goto bc
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bd:
	er = m.Env.PyObject_GetAttr(m, C, bI)
	a = m.M
	D = er
	goto be
bf:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ai
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bS, ev)
	a = m.M
	if ew != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto z
ai:
	aF = Fn10029(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	if aF == 0 {
		goto z
	}
	E = aF
	goto bh
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bi:
	eA = m.Env.PyObject_GetAttr(m, E, bT)
	a = m.M
	n = eA
	goto bj
bk:
	eE = m.Env.PyObject_SetAttr(m, aG, bY, n)
	a = m.M
	b0 = eE
	goto bl
bm:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(b1 <= 1073741823) {
		W = b + 24
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	b3 = b + 24
	if b2 == 0 {
		co = n
		cp = b3
		goto U
	}
	W = b3
	goto h
a8:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aj
	}
	eH = m.G11
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, b6, eI)
	a = m.M
	if eJ != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = 589
	goto b
aj:
	aI = Fn10029(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	if aI != 0 {
		u = aI
		goto V
	}
	h = 589
	goto b
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aD:
	eU = m.Env.PyObject_GetAttr(m, u, cd)
	a = m.M
	v = eU
	goto aE
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cf {
		goto ak
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cg
	if cg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ch
	eV = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[88])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eW)+76))
	if cj == ch {
		goto bq
	}
	eX = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, aN, ci, v)
	a = m.M
	ck = eX
br:
	if 0 <= ck {
		goto bs
	}
	h = 589
	goto b
bq:
	eY = m.Env.PyObject_SetAttr(m, aN, ci, v)
	a = m.M
	ck = eY
	goto br
bs:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(cl <= 1073741823) {
		W = b + 16
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	cn = b + 16
	if cm != 0 {
		W = cn
		goto h
	}
	co = v
	cp = cn
	goto U
az:
	e2 = m.Env.PyObject_GetAttr(m, aO, cq)
	a = m.M
	g = e2
	goto aA
aC:
	aP = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cx = aP
bu:
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto A
bt:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw
	goto bu
ax:
	fa = m.G1
	fb = m.Env.Py_EnterRecursiveCall(m, fa+19140)
	a = m.M
	if fb != 0 {
		goto al
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, e, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		G = cR
		goto O
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		goto al
	}
	fd = m.G1
	fe = m.G12
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+55227)
	a = m.M
al:
	G = 0
	goto O
ay:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c0
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fi
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fj
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
av:
	fo = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aQ = fo
	goto aw
as:
	fw = m.G1
	fx = m.Env.Py_EnterRecursiveCall(m, fw+19140)
	a = m.M
	if fx != 0 {
		goto am
	}
	du = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, f, ds, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if du != 0 {
		H = du
		goto I
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto am
	}
	fz = m.G1
	fA = m.G12
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+55227)
	a = m.M
am:
	H = 0
	goto I
at:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto j
}
func Fn11255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dr, b, aH, ds, af, aI, an, aJ, ao, aK, dt, du, ap, aL, aq, aM int32
	var ag, dv, dw, dx, dy, dz, aN, ar, as, aO, dA, aP, aQ, at, I, J int32
	var dB, dC, dD, dE, aR, aS, w, d, dF, au, dG, P, aT, aU, dH, dI int32
	var dJ, aV, i, dK, aW, dL, aX, dM, dN, y, aY, aZ, ah, a0, a1, a2 int32
	var dO, a3, dP, a4, dQ, dR, h, a5, dS, av, dT, Q, a6, a7, dU, dV int32
	var dW, a8, j, dX, a9, dY, ba, dZ, d0, z, bb, bc, bd, be, bf, bg int32
	var bh, bi, d1, aw, d2, R, bj, bk, d3, d4, d5, bl, k, d6, bm, d7 int32
	var bn, d8, d9, A, bo, bp, bq, br, bs, bt, ea, bu, eb, bv, ec, ed int32
	var l, bw, ee, ax, ef, S, bx, by, eg, eh, ei, bz, n, ej, bA, ek int32
	var bB, el, em, B, bC, bD, bE, bF, bG, bH, bI, bJ, en, ay, eo, T int32
	var bK, bL, ep, eq, er, bM, o, es, bN, et, bO, eu, ev, C, bP, bQ int32
	var bR, bS, bT, bU, ew, bV, ex, bW, ey, ez, p, bX, eA, az, eB, U int32
	var bY, bZ, eC, eD, eE, b0, q, eF, b1, eG, b2, eH, eI, D, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, eJ, aA, eK, V, cb, cc, eL, eM, eN, cd int32
	var r, eO, ce, eP, cf, eQ, eR, E, cg, ch, ci, cj, ck, cl, eS, cm int32
	var eT, cn, eU, eV, s, co, eW, aB, eX, W, cp, cq, eY, eZ, e0, cr int32
	var t, e1, cs, e2, ct, e3, e4, F, cu, cv, cw, cx, cy, cz, cA, cB int32
	var e5, aC, e6, X, cC, cD, e7, e8, e9, cE, u, fa, cF, fb, cG, fc int32
	var fd, G, cH, cI, cJ, cK, cL, cM, fe, cN, ff, cO, fg, fh, cP, fi int32
	var v, cQ, fj, cR, fk, cS, fl, fm, K, fn, fo, x, cT, cU, cV, cW int32
	var cX, fp, fq, cY, fr, fs, ft, fu, fv, fw, Y, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, aD, aE, L, N, H, db, dc, e, f int32
	var g, dd, de, Z, aa, ab, ac, df, dg, aF, aG, c, dh, O, ai, di int32
	var dj, aj, dk, dl, ad, ak, fx, fy, fz, al, dm, dn, am, do, dp, dq int32
	var ae int32
	var fA int64
	_, _, _ = dx, fu, fz
	dr = m.G0
	b = dr - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aH = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ds
	fA = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fA
	if l3 == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto e
	}
	if af == 0 {
		goto m
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto n
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag + 70539
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag + 30144
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ag+122397, b+16)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	if dp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	dq = m.G1
	Fn11106(m, dq+70510, 496, dq+2201)
	a = m.M
	ae = 0
g:
	m.G0 = b + 96
	return ae
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dm {
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dn
	if dn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 70539
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 30144
	fx = m.G10
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, ak+122397, b+48)
	a = m.M
	goto e
as:
	ad = I + 2
	goto c
at:
	ad = I + 3
	goto c
h:
	aS = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dF = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[94])))
	au = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[95])))
	dG = *(*int32)(unsafe.Add(a, uint32(au)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dF, au, dG)
	a = m.M
	if P == 0 {
		goto au
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		i = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
	i = P
o:
	dK = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[96])))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if aX == 0 {
		goto av
	}
	dM = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	y = dM
aw:
	if y != 0 {
		goto ax
	}
	aD = 499
	aE = i
p:
	L = 0
	N = aD
	H = aE
i:
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if L == 0 {
		c = N
		goto a
	}
	e = L
	f = N
	g = 0
b:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		Z = f
		aa = g
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		Z = f
		aa = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Z = f
	aa = g
k:
	if aa == 0 {
		c = Z
		goto a
	}
	ab = Z
	ac = aa
r:
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < df {
		c = ab
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dg
	if dg != 0 {
		c = ab
		goto a
	}
	aF = ab
	aG = ac
s:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = aF
a:
	dh = m.G1
	Fn11106(m, dh+70510, c, dh+2201)
	a = m.M
	O = 0
t:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < di {
		goto l
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj
	if dj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		ae = O
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		ae = O
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		ae = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ae = O
	goto g
u:
	aN = (2 - l2) & 3
	if aN == 0 {
		at = l2
		goto ay
	}
	ar = l2
	as = b + 72 + l2<<2
	aO = aN
az:
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	if dA == 0 {
		ad = ar
		goto c
	}
	aP = ar + 1
	aQ = aO + -1
	if aQ != 0 {
		ar = aP
		as = as + 4
		aO = aQ
		goto az
	}
	at = aP
ay:
	if uint32(l2+1) < 3 {
		goto h
	}
	I = at
	J = b + 72 + at<<2
aA:
	dB = *(*int32)(unsafe.Add(a, uint32(J)))
	if dB == 0 {
		ad = I
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if dC != 0 {
		goto aB
	}
	ad = I + 1
	goto c
ap:
	dy = m.G1
	dz = Fn11177(m, l3, aI, b+80, b+72, l2, af, dy+70539)
	a = m.M
	if dz < 0 {
		goto e
	}
	goto u
m:
	if l2 != 2 {
		goto ar
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aL + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto h
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aK + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	dt = m.G1
	du = Fn11177(m, l3, aI, b+80, b+72, l2, af, dt+70539)
	a = m.M
	if du < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto u
aq:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto n
aB:
	dD = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if dD == 0 {
		goto as
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if dE == 0 {
		goto at
	}
	aR = I + 4
	if aR != 2 {
		I = aR
		J = J + 16
		goto aA
	}
	goto h
au:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto v
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, aU, dI)
	a = m.M
	if dJ != 0 {
		goto aG
	}
	c = 499
	goto a
v:
	aV = Fn11122(m, au)
	a = m.M
	if aV != 0 {
		i = aV
		goto o
	}
	c = 499
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
av:
	dN = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	y = dN
	goto aw
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	ah = 0
	a0 = Fn11229(m, w, y)
	a = m.M
	if !(ah <= a0) {
		e = y
		f = 499
		g = ah
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if a0 != 0 {
		goto d
	}
	dO = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[97])))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if a4 == 0 {
		goto aH
	}
	dQ = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, d, a3)
	a = m.M
	h = dQ
aI:
	if h != 0 {
		goto aJ
	}
	c = 503
	goto a
y:
	e = l
	f = 509
	g = 0
	goto b
z:
	e = p
	f = 515
	g = 0
	goto b
A:
	e = s
	f = 521
	g = 0
	goto b
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c8 <= 1073741823 {
		goto aL
	}
	c = 532
	goto a
aM:
	c5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < c6 {
		O = c5
		goto t
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6 + 1
	O = c7
	goto t
B:
	fi = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[98])))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ + 1
aN:
	fj = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[97])))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cS == 0 {
		goto aO
	}
	fl = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	K = fl
aP:
	if K == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	x = m.Env.PyObject_VectorcallMethod(m, fo, b+80, int32(-2147483645), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if x != 0 {
		goto aQ
	}
	c = 531
	goto a
d:
	fe = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[97])))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(ff)+76))
	if cO == 0 {
		goto aR
	}
	fg = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, d, cN, w)
	a = m.M
	cP = fg
aS:
	if 0 <= cP {
		goto aM
	}
	c = 527
	goto a
aH:
	dR = m.Env.PyObject_GetAttr(m, d, a3)
	a = m.M
	h = dR
	goto aI
aJ:
	a5 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[94])))
	av = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[95])))
	dT = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dS, av, dT)
	a = m.M
	if Q == 0 {
		goto aT
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		j = Q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6 + 1
	j = Q
E:
	dX = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[96])))
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ba == 0 {
		goto aU
	}
	dZ = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, j, a9)
	a = m.M
	z = dZ
aV:
	if z != 0 {
		goto aW
	}
	L = h
	N = 503
	H = j
	goto i
aT:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto F
	}
	dU = m.G11
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, a7, dV)
	a = m.M
	if dW != 0 {
		goto aX
	}
	e = h
	f = 503
	g = ah
	goto b
F:
	a8 = Fn11122(m, av)
	a = m.M
	if a8 != 0 {
		j = a8
		goto E
	}
	e = h
	f = 503
	g = ah
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aU:
	d0 = m.Env.PyObject_GetAttr(m, j, a9)
	a = m.M
	z = d0
	goto aV
aW:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bd = Fn11229(m, h, z)
	a = m.M
	if !(0 <= bd) {
		e = h
		f = 503
		g = z
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if bd == 0 {
		goto J
	}
	bi = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[94])))
	aw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[95])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aw, d2)
	a = m.M
	if R == 0 {
		goto aY
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		k = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bj + 1
	k = R
K:
	d6 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[100])))
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bn == 0 {
		goto aZ
	}
	d8 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, k, bm)
	a = m.M
	A = d8
a0:
	if A != 0 {
		goto a1
	}
	ab = 504
	ac = k
	goto r
J:
	ea = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[97])))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bv == 0 {
		goto a2
	}
	ec = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	l = ec
a3:
	if l != 0 {
		goto a4
	}
	c = 509
	goto a
aY:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto L
	}
	d3 = m.G11
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bk, d4)
	a = m.M
	if d5 != 0 {
		goto a5
	}
	c = 504
	goto a
L:
	bl = Fn11122(m, aw)
	a = m.M
	if bl != 0 {
		k = bl
		goto K
	}
	c = 504
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aZ:
	d9 = m.Env.PyObject_GetAttr(m, k, bm)
	a = m.M
	A = d9
	goto a0
a1:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bq = 0
	br = Fn11229(m, w, A)
	a = m.M
	if !(bq <= br) {
		e = A
		f = 504
		g = bq
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	if br != 0 {
		goto d
	}
	goto J
a2:
	ed = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	l = ed
	goto a3
a4:
	bw = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[94])))
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[95])))
	ef = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ee, ax, ef)
	a = m.M
	if S == 0 {
		goto a6
	}
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		n = S
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bx + 1
	n = S
O:
	ej = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[100])))
	ek = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bB == 0 {
		goto a7
	}
	el = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, n, bA)
	a = m.M
	B = el
a8:
	if B != 0 {
		goto a9
	}
	e = l
	f = 509
	g = n
	goto b
a6:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ba
	}
	eg = m.G11
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, by, eh)
	a = m.M
	if ei == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bz = Fn11122(m, ax)
	a = m.M
	if bz == 0 {
		goto y
	}
	n = bz
	goto O
a7:
	em = m.Env.PyObject_GetAttr(m, n, bA)
	a = m.M
	B = em
	goto a8
a9:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	bE = Fn11229(m, l, B)
	a = m.M
	if !(0 <= bE) {
		L = l
		N = 509
		H = B
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto R
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if bE == 0 {
		goto S
	}
	bJ = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[94])))
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[95])))
	eo = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, en, ay, eo)
	a = m.M
	if T == 0 {
		goto bb
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		o = T
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bK + 1
	o = T
T:
	es = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[101])))
	et = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bO == 0 {
		goto bc
	}
	eu = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, o, bN)
	a = m.M
	C = eu
bd:
	if C != 0 {
		goto be
	}
	aD = 510
	aE = o
	goto p
S:
	ew = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[97])))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if bW == 0 {
		goto bf
	}
	ey = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, d, bV)
	a = m.M
	p = ey
bg:
	if p != 0 {
		goto bh
	}
	c = 515
	goto a
bb:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto U
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bL, eq)
	a = m.M
	if er != 0 {
		goto bi
	}
	c = 510
	goto a
U:
	bM = Fn11122(m, ay)
	a = m.M
	if bM != 0 {
		o = bM
		goto T
	}
	c = 510
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
bc:
	ev = m.Env.PyObject_GetAttr(m, o, bN)
	a = m.M
	C = ev
	goto bd
be:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bR = 0
	bS = Fn11229(m, w, C)
	a = m.M
	if !(bR <= bS) {
		e = C
		f = 510
		g = bR
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	if bS != 0 {
		goto d
	}
	goto S
bf:
	ez = m.Env.PyObject_GetAttr(m, d, bV)
	a = m.M
	p = ez
	goto bg
bh:
	bX = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[94])))
	az = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[95])))
	eB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eA, az, eB)
	a = m.M
	if U == 0 {
		goto bj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		q = U
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
	q = U
X:
	eF = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[101])))
	eG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b2 == 0 {
		goto bk
	}
	eH = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, q, b1)
	a = m.M
	D = eH
bl:
	if D != 0 {
		goto bm
	}
	L = p
	N = 515
	H = q
	goto i
bj:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bn
	}
	eC = m.G11
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bZ, eD)
	a = m.M
	if eE == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	b0 = Fn11122(m, az)
	a = m.M
	if b0 == 0 {
		goto z
	}
	q = b0
	goto X
bk:
	eI = m.Env.PyObject_GetAttr(m, q, b1)
	a = m.M
	D = eI
	goto bl
bm:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b5 = Fn11229(m, p, D)
	a = m.M
	if !(0 <= b5) {
		e = p
		f = 515
		g = D
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	if b5 == 0 {
		goto ab
	}
	ca = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[94])))
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[95])))
	eK = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, aA, eK)
	a = m.M
	if V == 0 {
		goto bo
	}
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		r = V
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	r = V
ac:
	eO = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[102])))
	eP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cf == 0 {
		goto bp
	}
	eQ = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, r, ce)
	a = m.M
	E = eQ
bq:
	if E != 0 {
		goto br
	}
	ab = 516
	ac = r
	goto r
ab:
	eS = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[97])))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cn == 0 {
		goto bs
	}
	eU = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	s = eU
bt:
	if s != 0 {
		goto bu
	}
	c = 521
	goto a
bo:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ad
	}
	eL = m.G11
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cc, eM)
	a = m.M
	if eN != 0 {
		goto bv
	}
	c = 516
	goto a
ad:
	cd = Fn11122(m, aA)
	a = m.M
	if cd != 0 {
		r = cd
		goto ac
	}
	c = 516
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bp:
	eR = m.Env.PyObject_GetAttr(m, r, ce)
	a = m.M
	E = eR
	goto bq
br:
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	ci = 0
	cj = Fn11229(m, w, E)
	a = m.M
	if !(ci <= cj) {
		e = E
		f = 516
		g = ci
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	if cj != 0 {
		goto d
	}
	goto ab
bs:
	eV = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	s = eV
	goto bt
bu:
	co = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[94])))
	aB = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[95])))
	eX = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aB, eX)
	a = m.M
	if W == 0 {
		goto bw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cp {
		t = W
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cp + 1
	t = W
ag:
	e1 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[102])))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if ct == 0 {
		goto bx
	}
	e3 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, t, cs)
	a = m.M
	F = e3
by:
	if F != 0 {
		goto bz
	}
	e = s
	f = 521
	g = t
	goto b
bw:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bA
	}
	eY = m.G11
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cq, eZ)
	a = m.M
	if e0 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cr = Fn11122(m, aB)
	a = m.M
	if cr == 0 {
		goto A
	}
	t = cr
	goto ag
bx:
	e4 = m.Env.PyObject_GetAttr(m, t, cs)
	a = m.M
	F = e4
	goto by
bz:
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	cw = Fn11229(m, s, F)
	a = m.M
	if !(0 <= cw) {
		L = s
		N = 521
		H = F
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto aj
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if cw == 0 {
		goto B
	}
	cB = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[94])))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[95])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e5, aC, e6)
	a = m.M
	if X == 0 {
		goto bB
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		u = X
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cC + 1
	u = X
ak:
	fa = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[103])))
	fb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if cG == 0 {
		goto bC
	}
	fc = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, u, cF)
	a = m.M
	G = fc
bD:
	if G != 0 {
		goto bE
	}
	aD = 522
	aE = u
	goto p
bB:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto al
	}
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cD, e8)
	a = m.M
	if e9 != 0 {
		goto bF
	}
	c = 522
	goto a
al:
	cE = Fn11122(m, aC)
	a = m.M
	if cE != 0 {
		u = cE
		goto ak
	}
	c = 522
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bC:
	fd = m.Env.PyObject_GetAttr(m, u, cF)
	a = m.M
	G = fd
	goto bD
bE:
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cH {
		goto am
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cI
	if cI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	cJ = 0
	cK = Fn11229(m, w, G)
	a = m.M
	if !(cJ <= cK) {
		e = G
		f = 522
		g = cJ
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cL {
		goto an
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cM
	if cM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	if cK == 0 {
		goto B
	}
	goto d
aR:
	fh = m.Env.PyObject_SetAttr(m, d, cN, w)
	a = m.M
	cP = fh
	goto aS
aO:
	fm = m.Env.PyObject_GetAttr(m, d, cR)
	a = m.M
	K = fm
	goto aP
aQ:
	cX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fp = m.G17
	if cX == fp {
		goto bG
	}
	fq = m.G5
	if x != fq {
		cY = m.G1
		fr = *(*int32)(unsafe.Add(a, uint32(cX)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cY + 30210
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = fr
		fs = m.G10
		ft = *(*int32)(unsafe.Add(a, uint32(fs)))
		fu = m.Env.PyErr_Format(m, ft, cY+29915, b)
		a = m.M
		Z = 531
		aa = x
		goto k
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	fv = m.G6
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	Y = Fn11117(m, fw, b+84, -2147483647)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	c1 = 530
	if Y == 0 {
		c = c1
		goto a
	}
	Fn11178(m, Y)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		c = c1
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	c4 = 530
	if c3 == 0 {
		aF = c4
		aG = Y
		goto s
	}
	c = c4
	goto a
aL:
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	da = 532
	if c9 != 0 {
		c = da
		goto a
	}
	aF = da
	aG = v
	goto s
}
func Fn11279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, dw, b, dx, aq, ar, aJ, dy, dz, w, T, dA, dB, dC, U, aK int32
	var c, E, dD, aL, dE, aM, dF, V, dG, dH, dI, aN, aO, dJ, l, aP int32
	var dK, as, dL, F, aQ, aR, dM, dN, dO, aS, at, q, dP, aT, dQ, aU int32
	var dR, dS, x, aV, aW, au, aX, aY, aZ, a0, a1, a2, dT, av, dU, G int32
	var a3, a4, dV, dW, dX, a5, aw, a6, a7, y, dY, a8, dZ, a9, d0, d1 int32
	var r, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, H, d2, ax, z int32
	var d3, bl, ay, bm, az, bn, d4, A, f, h, d5, bo, d6, bp, d7, d8 int32
	var i, d9, ea, eb, ec, bq, br, bs, bt, ed, bu, ee, bv, ef, eg, j int32
	var eh, ei, ej, ek, bw, bx, by, bz, W, bA, el, em, I, bB, bC, bD int32
	var bE, bF, en, eo, X, bG, bH, bI, bJ, bK, ep, bL, eq, bM, er, es int32
	var k, et, eu, ev, ew, bN, bO, bP, bQ, bR, Y, bS, ex, ey, Z, bT int32
	var bU, bV, bW, bX, ez, eA, aa, bY, bZ, b0, b1, b2, b3, b4, eB, eC int32
	var ab, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, J, K, L, cf, cg int32
	var n, ch, ac, ci, cj, o, C, ad, ck, cl, cm, cn, eD, B, s, eE int32
	var co, eF, eG, eH, eI, eJ, aA, cp, aB, cq, eK, cr, aC, cs, eL, eM int32
	var aD, ct, g, cu, cv, cw, eN, eO, ae, cx, cy, cz, cA, cB, cC, af int32
	var cD, cE, cF, cG, ag, cH, cI, cJ, ah, cK, cL, cM, cN, cO, cP, N int32
	var cQ, p, aE, eP, cR, cS, aF, cT, O, cU, aG, cV, P, Q, cW, cX int32
	var cY, cZ, ai, c0, c1, c2, c3, c4, c5, D, aj, ak, eQ, eR, al, c6 int32
	var c7, c8, c9, da, db, aH, t, u, dc, am, dd, de, df, dg, dh, di int32
	var dj, dk, dl, d, e, an, dm, dn, do, dp, R, ao, dq, dr, ds, v int32
	var ap, dt, du, dv, S int32
	var eS int64
	_, _, _ = dC, dI, eR
	aI = 0
	dw = m.G0
	b = dw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	dx = m.G1
	eS = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eS
	if l3 == aI {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 90683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 122975
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, V+122397, b)
	a = m.M
b:
	dv = m.G1
	Fn11106(m, dv+90654, 735, dv+2201)
	a = m.M
	S = 0
i:
	m.G0 = b + 96
	return S
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto au
	}
	R = 737
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ds = m.G1
	Fn11106(m, ds+90654, R, ds+2201)
	a = m.M
	v = 0
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		S = v
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		S = v
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = du
	if du != 0 {
		S = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	S = v
	goto i
av:
	dJ = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	l = dJ
	goto L
aw:
	if w == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
p:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	dD = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[97])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if aM == E {
		goto av
	}
	dF = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	l = dF
	goto L
J:
	if l2 != 1 {
		goto at
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aK {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	c = U
	goto p
K:
	dy = m.G1
	dz = Fn11177(m, l3, l1+l2<<2, b+56, b+52, l2, aq, dy+90683)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dz < 0 {
		goto aw
	}
	if l2 != 0 {
		c = w
		goto p
	}
	if w != 0 {
		c = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 90683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 122975
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, T+122397, b+32)
	a = m.M
	goto b
as:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aJ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	goto K
au:
	aP = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[94])))
	as = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
	dL = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dK, as, dL)
	a = m.M
	if F == 0 {
		goto az
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	q = F
aB:
	dP = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[101])))
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if aU == 0 {
		goto aC
	}
	dR = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, q, aT)
	a = m.M
	x = dR
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	if x != 0 {
		goto aE
	}
	d = q
	e = 738
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	if d == 0 {
		R = e
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		R = e
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		R = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = e
	goto j
az:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto M
	}
	dM = m.G11
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, aR, dN)
	a = m.M
	if dO != 0 {
		goto aF
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	d = aS
	e = 738
	goto a
M:
	at = Fn11122(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if at != 0 {
		q = at
		goto aB
	}
	d = 0
	e = 738
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aC:
	dS = m.Env.PyObject_GetAttr(m, q, aT)
	a = m.M
	x = dS
	goto aD
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto N
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	aX = 737
	aY = Fn11228(m, l, x)
	a = m.M
	if aY < au {
		d = au
		e = aX
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto O
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	if aY == a1 {
		goto aG
	}
	a2 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[94])))
	av = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[95])))
	dU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dT, av, dU)
	a = m.M
	if G == 0 {
		goto aH
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	y = G
aJ:
	dY = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[102])))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if a9 == 0 {
		goto aK
	}
	d0 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, y, a8)
	a = m.M
	r = d0
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	if r == 0 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto Q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = Fn11228(m, l, r)
	a = m.M
	if bd < bc {
		d = r
		e = aX
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto R
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto S
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if bd == 0 {
		goto l
	}
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		v = bi
		goto k
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	v = bk
	goto k
P:
	d = 0
	e = 739
	goto a
l:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ax = d2
aM:
	z = *(*int32)(unsafe.Add(a, uint32(ax)))
	if z == 0 {
		goto aN
	}
	d3 = m.G5
	if z != d3 {
		goto aO
	}
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bl != 0 {
		ax = bl
		goto aM
	}
	ay = 0
	A = ay
	f = ay
	h = ay
aP:
	d5 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[105])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bp == 0 {
		goto aQ
	}
	d7 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	i = d7
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	if i != 0 {
		goto aS
	}
	n = 744
d:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == ch {
		o = n
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		o = n
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		o = n
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	o = n
m:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == C {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(H)+88))
	eD = m.G11
	if cn == cm {
		t = C
		u = o
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eD)))
	if B == s {
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eE)+84))
	if co&67108864 == 0 {
		goto aT
	}
	eF = Fn11120(m, B, s)
	a = m.M
	aD = eF
T:
	if aD == 0 {
		t = C
		u = o
		goto e
	}
s:
	ct = m.G1
	Fn11106(m, ct+90654, o, ct+2201)
	a = m.M
	Fn11107(m, H, b+92, b+88, b+84)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
aU:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	cw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, eO, b+56, int32(-2147483645), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto U
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if ae == 0 {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto W
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto X
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto u
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = A
	if ah == 0 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cK {
		goto v
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cL
	if cL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto w
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if h == 0 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto c
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP == 0 {
		goto Y
	}
c:
	dj = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < dk {
		v = dj
		goto k
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk + 1
	v = dl
	goto k
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto l
aH:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto Z
	}
	dV = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, a4, dW)
	a = m.M
	if dX != 0 {
		goto aX
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	d = a5
	e = 739
	goto a
Z:
	aw = Fn11122(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	if aw != 0 {
		y = aw
		goto aJ
	}
	goto P
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aK:
	d1 = m.Env.PyObject_GetAttr(m, y, a8)
	a = m.M
	r = d1
	goto aL
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
aY:
	az = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bn {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bn + 1
aZ:
	d4 = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	f = az
	h = d4
	goto aP
aQ:
	d8 = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	i = d8
	goto aR
Y:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
aS:
	d9 = m.G31
	if i == d9 {
		goto aa
	}
	ea = m.G30
	if i == ea {
		goto aa
	}
	eb = m.G5
	if i != eb {
		goto a0
	}
aa:
	ec = m.G31
	br = base.B2i32(i == ec)
a1:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto ab
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	if br != 0 {
		goto ac
	}
	ed = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[108])))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bv == 0 {
		goto a2
	}
	ef = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	j = ef
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto a4
	}
	n = 745
	goto d
x:
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		n = L
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		n = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	n = L
	goto d
a0:
	bq = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bq {
		br = bq
		goto a1
	}
	K = i
	L = 744
	goto x
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	o = J
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
a5:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eC, b+56, int32(-2147483647), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto ad
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if ab != 0 {
		goto a6
	}
	J = 753
	goto f
a2:
	eg = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	j = eg
	goto a3
a4:
	eh = m.G31
	if j == eh {
		goto ae
	}
	ei = m.G30
	if j == ei {
		goto ae
	}
	ej = m.G5
	if j != ej {
		goto a7
	}
ae:
	ek = m.G31
	bx = base.B2i32(j == ek)
a8:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto af
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx == 0 {
		goto a9
	}
	if 1073741823 < W {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
ba:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	I = m.Env.PyObject_VectorcallMethod(m, em, b+56, int32(-2147483647), bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto ag
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if I != 0 {
		goto bb
	}
	J = 746
	goto f
a7:
	bw = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto a8
	}
	K = j
	L = 745
	goto x
g:
	ep = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[111])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bM == 0 {
		goto bc
	}
	er = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	k = er
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto be
	}
	n = 749
	goto d
ah:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto g
a9:
	if 1073741823 < W {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
bf:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, eo, b+56, int32(-2147483647), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto ai
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if X != 0 {
		goto bg
	}
	J = 748
	goto f
bb:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE == 0 {
		bK = I
		goto ah
	}
	goto g
bg:
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto g
	}
	bK = X
	goto ah
bc:
	es = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	k = es
	goto bd
be:
	et = m.G31
	if k == et {
		goto aj
	}
	eu = m.G30
	if k == eu {
		goto aj
	}
	ev = m.G5
	if k != ev {
		goto bh
	}
aj:
	ew = m.G31
	bO = base.B2i32(k == ew)
bi:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto ak
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO == bR {
		goto bj
	}
	if 1073741823 < Y {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
bk:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, ey, b+56, int32(-2147483647), bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto al
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if Z != 0 {
		goto bl
	}
	J = 750
	goto f
bh:
	bN = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto bi
	}
	K = k
	L = 749
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ac
am:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto h
bj:
	if 1073741823 < Y {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
bm:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, eA, b+56, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto an
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aa != 0 {
		goto bn
	}
	J = 752
	goto f
bl:
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW == 0 {
		b2 = Z
		goto am
	}
	goto h
bn:
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto h
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto h
	}
	b2 = aa
	goto am
a6:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto ao
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	if f == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto c
	}
	goto Y
e:
	dc = *(*int32)(unsafe.Add(a, uint32(H)+92))
	am = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = A
	if am == 0 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if h == 0 {
		d = t
		e = u
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		d = t
		e = u
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		d = t
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = t
	e = u
	goto a
aT:
	eG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+84))
	if -1 < eH {
		goto n
	}
	if -1 < co {
		goto n
	}
	eI = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if eI&1073741824 == 0 {
		goto n
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if eJ&64 == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aA == 0 {
		goto bo
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if cp < 1 {
		t = C
		u = o
		goto e
	}
	aB = aA + 16
	cq = cp
bp:
	eK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eK == s {
		goto s
	}
	cr = cq + -1
	if cr == 0 {
		t = C
		u = o
		goto e
	}
	aB = aB + 4
	cq = cr
	goto bp
n:
	eM = m.Env.PyErr_GivenExceptionMatches(m, B, s)
	a = m.M
	aD = eM
	goto T
bo:
	aC = B
bq:
	if aC == 0 {
		goto br
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if cs != s {
		aC = cs
		goto bq
	}
	goto s
br:
	eL = m.G14
	aD = base.B2i32(s == eL)
	goto T
aW:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+92))
	p = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aE
	if p == aE {
		goto bs
	}
	eP = m.G5
	if p != eP {
		goto bt
	}
bs:
	if p == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	cV = 0
	P = cV
	Q = cV
	cW = aE
bu:
	Fn11107(m, N, b+80, b+76, b+72)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto ap
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cW
	if ai == 0 {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	if P == 0 {
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == 0 {
		goto aq
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if eQ == D {
		goto aq
	}
	eR = m.Env.PyException_SetTraceback(m, ak, D)
	a = m.M
aq:
	al = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = ak
	if al == 0 {
		goto G
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c8 {
		goto H
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c9
	if c9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if D == 0 {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto I
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	t = g
	u = 755
	goto e
bt:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cT {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cT + 1
bv:
	O = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if O != 0 {
		goto bw
	}
	aG = 0
ar:
	P = aG
	Q = aF
	cW = p
	goto bu
bw:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		aG = O
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cU + 1
	aG = O
	goto ar
}
func Fn11284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, eH, b, eI, aJ, aK, bj, eJ, eK, A, am, eL, eM, eN, an, bk int32
	var c, Y, B, eO, aL, C, eP, bl, aM, ao, eQ, eR, eS, bm, bn, bo int32
	var aN, bp, eT, D, f, h, eU, bq, eV, br, eW, eX, p, bs, eY, aO int32
	var eZ, Z, bt, bu, e0, e1, e2, aP, aQ, E, e3, bv, e4, bw, e5, e6 int32
	var F, bx, by, bz, bA, bB, aR, bC, bD, bE, bF, bG, bH, bI, e7, aS int32
	var e8, aa, bJ, bK, e9, fa, fb, bL, s, fc, bM, fd, bN, fe, ff, t int32
	var bO, bP, fg, bQ, fh, bR, fi, fj, bS, bT, bU, bV, fk, bW, fl, bX int32
	var fm, fn, n, bY, bZ, fo, fp, g, b0, aT, b1, b2, b3, b4, fq, fr int32
	var fs, ft, b5, b6, aU, b7, b8, b9, fu, aV, fv, ab, ca, cb, fw, fx int32
	var fy, cc, u, fz, cd, fA, ce, fB, fC, q, cf, cg, fD, fE, ap, aq int32
	var ch, ci, cj, ck, ac, S, cl, cm, fF, fG, ad, cn, co, cp, cq, cr int32
	var cs, ct, T, cu, cv, cw, cx, cy, cz, aW, cA, cB, G, H, I, J int32
	var cC, cD, cE, cF, i, j, k, cG, ar, cH, cI, cJ, cK, cL, v, r int32
	var as, cM, cN, aX, cO, fH, e, fI, K, fJ, o, fK, fL, fM, ae, aY int32
	var aZ, cP, cQ, a0, a1, cR, a2, fN, a3, cS, fO, cT, a4, cU, a5, a6 int32
	var cV, cW, a7, cX, fP, l, at, fQ, fR, cY, cZ, c0, U, au, av, fS int32
	var fT, aw, c1, c2, c3, c4, c5, a8, c6, c7, c8, c9, da, db, dc, dd int32
	var de, a9, df, fU, af, L, x, fV, dg, fW, fX, fY, fZ, f0, ba, dh int32
	var bb, di, f1, dj, bc, dk, f2, f3, bd, dl, d, dm, dn, do, f4, f5 int32
	var ax, dp, dq, dr, ds, dt, du, ay, dv, dw, dx, dy, dz, az, dA, dB int32
	var dC, aA, dD, dE, dF, dG, dH, dI, dJ, ag, dK, w, be, f6, dL, dM int32
	var bf, dN, ah, dO, bg, dP, dQ, ai, aj, dR, dS, dT, aB, dU, dV, dW int32
	var dX, dY, dZ, V, aC, aD, f7, f8, aE, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, N, O, P int32
	var Q, R, bh, y, ak, ek, aF, el, em, en, eo, ep, eq, aG, er, es int32
	var aH, et, eu, ev, ew, ex, ey, z, ez, eA, eB, W, X, eC, eD, aI int32
	var eE, eF, eG, al int32
	var f9 int64
	_, _, _, _ = eN, eS, fT, f8
	bi = 0
	eH = m.G0
	b = eH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	eI = m.G1
	f9 = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f9
	if l3 == bi {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto d
	}
	if aJ == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 86496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 122975
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, ao+122397, b)
	a = m.M
d:
	eG = m.G1
	Fn11106(m, eG+86467, 816, eG+2201)
	a = m.M
	al = 0
f:
	m.G0 = b + 96
	return al
Q:
	eU = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[115])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if br == 0 {
		goto aw
	}
	eW = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	p = eW
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p != 0 {
		goto ay
	}
	cE = 818
az:
	cF = 0
	i = cF
	j = cF
	k = cE
b:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == cG {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	if i == cJ {
		v = j
		r = k
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		v = j
		r = k
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		v = j
		r = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	v = j
	r = k
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	cO = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if cO == aX {
		e = aX
		goto aA
	}
	fH = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	e = fH
aA:
	fI = m.G75
	K = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = m.G74
	if e == K {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if e == o {
		goto m
	}
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+84))
	if -1 < fL {
		goto R
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fM&64 == 0 {
		goto R
	}
	if K == 0 {
		goto aB
	}
	ae = 1
	if e == K {
		l = ae
		goto a
	}
	if e == o {
		l = ae
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aY != 0 {
		goto aC
	}
	aZ = e
aD:
	if aZ == 0 {
		goto aE
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if cP != K {
		aZ = cP
		goto aD
	}
	l = ae
a:
	at = l
n:
	cY = at
aF:
	if cY == 0 {
		goto aG
	}
m:
	cZ = m.G1
	Fn11106(m, cZ+86467, r, cZ+2201)
	a = m.M
	Fn11107(m, B, b+92, b+84, b+88)
	a = m.M
	c0 = m.Env.PyThreadState_Get(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == 0 {
		goto S
	}
	fS = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if fS == U {
		goto S
	}
	fT = m.Env.PyException_SetTraceback(m, av, U)
	a = m.M
S:
	aw = *(*int32)(unsafe.Add(a, uint32(c0)+88))
	*(*int32)(unsafe.Add(a, uint32(c0)+88)) = av
	if aw == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	if au == 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	c5 = 825
	a8 = 0
	c6 = b + 88
	c7 = b + 84
	c8 = b + 92
	if U == a8 {
		N = a8
		O = c6
		P = c8
		Q = c5
		R = c7
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c9 {
		N = a8
		O = c6
		P = c8
		Q = c5
		R = c7
		goto e
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = da
	db = b + 88
	dc = b + 84
	dd = b + 92
	de = 825
	a9 = 0
	if da == a9 {
		ee = a9
		ef = U
		eg = db
		eh = dd
		ei = de
		ej = dc
		goto T
	}
	N = a9
	O = db
	P = dd
	Q = de
	R = dc
e:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bh
	*(*int32)(unsafe.Add(a, uint32(P))) = bh
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	y = N
	ak = Q
h:
	ek = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = D
	if aF == 0 {
		goto q
	}
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < el {
		goto q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = em
	if em != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aG == 0 {
		goto t
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		goto t
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = es
	if es != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == 0 {
		goto u
	}
	et = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < et {
		goto u
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eu
	if eu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto v
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	ex = m.G1
	Fn11106(m, ex+86467, ak, ex+2201)
	a = m.M
	W = 0
	X = v
U:
	if X == 0 {
		goto w
	}
	eC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eC {
		goto w
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eD
	if eD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI == 0 {
		al = W
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		al = W
		goto f
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF
	if eF != 0 {
		al = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	al = W
	goto f
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bo + 1
aI:
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bp + 1
aJ:
	eT = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	f = aN
	h = eT
	goto Q
aK:
	if A == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
x:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aL = eO
aL:
	C = *(*int32)(unsafe.Add(a, uint32(aL)))
	if C == 0 {
		goto aM
	}
	eP = m.G5
	if C != eP {
		goto aH
	}
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bl != 0 {
		aL = bl
		goto aL
	}
	aM = 0
	D = aM
	f = aM
	h = aM
	goto Q
O:
	if l2 != 1 {
		goto av
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	c = an
	goto x
P:
	eJ = m.G1
	eK = Fn11177(m, l3, l1+l2<<2, b+56, b+52, l2, aJ, eJ+86496)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eK < 0 {
		goto aK
	}
	if l2 != 0 {
		c = A
		goto x
	}
	if A != 0 {
		c = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 86496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 122975
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, am+122397, b+32)
	a = m.M
	goto d
au:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	goto P
aw:
	eX = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	p = eX
	goto ax
c:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < eA {
		W = ez
		X = z
		goto U
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	W = eB
	X = z
	goto U
V:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = ey
	goto c
ay:
	bs = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94])))
	aO = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[116])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aO, eZ)
	a = m.M
	if Z == 0 {
		goto aP
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	E = Z
aR:
	e3 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[117])))
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if bw == 0 {
		goto aS
	}
	e5 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, E, bv)
	a = m.M
	F = e5
aT:
	bx = 818
	if F != 0 {
		goto aU
	}
	by = bx
aV:
	bz = 0
	G = p
	H = bz
	I = bz
	J = by
i:
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		i = H
		j = I
		k = J
		goto b
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		i = H
		j = I
		k = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	j = I
	k = J
	goto b
W:
	cE = 819
	goto az
X:
	i = 0
	j = g
	k = 822
	goto b
aU:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto Y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	bC = Fn11229(m, p, F)
	a = m.M
	if bC < aR {
		G = p
		H = F
		I = aR
		J = bx
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto Z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto aa
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	if bC == 0 {
		T = bF
		goto y
	}
	bI = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[94])))
	aS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[116])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aS, e8)
	a = m.M
	if aa == 0 {
		goto aW
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		s = aa
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ + 1
	s = aa
ab:
	fc = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[118])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bN == 0 {
		goto aX
	}
	fe = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, s, bM)
	a = m.M
	t = fe
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t != 0 {
		goto aZ
	}
	i = s
	j = 0
	k = 819
	goto b
aP:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto ac
	}
	e0 = m.G11
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bu, e1)
	a = m.M
	if e2 != 0 {
		goto a0
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	G = p
	H = aP
	I = aP
	J = 818
	goto i
ac:
	aQ = Fn11122(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	if aQ != 0 {
		E = aQ
		goto aR
	}
	by = 818
	goto aV
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aS:
	e6 = m.Env.PyObject_GetAttr(m, E, bv)
	a = m.M
	F = e6
	goto aT
a1:
	aW = 0
	cA = 822
	cB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cB == aW {
		i = aW
		j = g
		k = cA
		goto b
	}
	G = cB
	H = aW
	I = g
	J = cA
	goto i
y:
	if f == 0 {
		goto z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if h == 0 {
		z = T
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		z = T
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		z = T
		goto c
	}
	ey = T
	goto V
aW:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto a2
	}
	e9 = m.G11
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, bK, fa)
	a = m.M
	if fb == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bL = Fn11122(m, aS)
	a = m.M
	if bL == 0 {
		goto W
	}
	s = bL
	goto ab
aX:
	ff = m.Env.PyObject_GetAttr(m, s, bM)
	a = m.M
	t = ff
	goto aY
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto ad
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	fg = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[115])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fh)+76))
	if bR == 0 {
		goto a3
	}
	fi = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, t)
	a = m.M
	bS = fi
a4:
	bT = 0
	if bT <= bS {
		goto a5
	}
	G = t
	H = 0
	I = bT
	J = 819
	goto i
a3:
	fj = m.Env.PyObject_SetAttr(m, c, bQ, t)
	a = m.M
	bS = fj
	goto a4
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto ae
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	fk = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[119])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if bX == 0 {
		goto a6
	}
	fm = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	n = fm
a7:
	if n == 0 {
		goto af
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bY + 1
a8:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	g = m.Env.PyObject_VectorcallMethod(m, fp, b+56, int32(-2147483647), bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto B
	}
	aT = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		b2 = aT
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto B
	}
	b2 = b1
a9:
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	if g == b4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fq = m.G31
	if g == fq {
		goto ag
	}
	fr = m.G30
	if g == fr {
		goto ag
	}
	fs = m.G5
	if g != fs {
		goto ba
	}
ag:
	ft = m.G31
	b7 = base.B2i32(g == ft)
bb:
	if b7 == 0 {
		T = g
		goto y
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94])))
	aV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[121])))
	fv = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aV, fv)
	a = m.M
	if ab == b8 {
		goto bc
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		u = ab
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca + 1
	u = ab
ah:
	fz = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[122])))
	fA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if ce == 0 {
		goto bd
	}
	fB = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, u, cd)
	a = m.M
	q = fB
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q != 0 {
		goto bf
	}
	i = u
	j = g
	k = 822
	goto b
a6:
	fn = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	n = fn
	goto a7
af:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	v = aU
	r = 820
	goto g
ba:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto bb
	}
	i = b5
	j = g
	k = 821
	goto b
bc:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto bg
	}
	fw = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cb, fx)
	a = m.M
	if fy == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cc = Fn11122(m, aV)
	a = m.M
	if cc == 0 {
		goto X
	}
	u = cc
	goto ah
bd:
	fC = m.Env.PyObject_GetAttr(m, u, cd)
	a = m.M
	q = fC
	goto be
bf:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cf {
		goto ai
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cg
	if cg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	fD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fE = m.G43
	if fD == fE {
		goto bh
	}
	ac = q
	S = 0
	cl = b + 60
	cm = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fG
	ad = Fn11117(m, ac, cl, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if S == 0 {
		goto C
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto aj
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	if ad == cr {
		goto a1
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cs {
		goto ak
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ct
	if ct != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	T = g
	goto y
bh:
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ch {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ch + 1
bj:
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ci {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ci + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto al
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	ac = aq
	S = ap
	cl = b + 56
	cm = 2
	goto bi
T:
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	N = ee
	O = eg
	P = eh
	Q = ei
	R = ej
	goto e
aG:
	df = *(*int32)(unsafe.Add(a, uint32(B)+88))
	fU = m.G70
	af = 0
	if df == af {
		y = af
		ak = r
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(df)+4))
	x = *(*int32)(unsafe.Add(a, uint32(fU)))
	if L == x {
		goto D
	}
	fV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fV)+84))
	if dg&67108864 == 0 {
		goto bl
	}
	fW = Fn11120(m, L, x)
	a = m.M
	bd = fW
am:
	if bd == 0 {
		y = af
		ak = r
		goto h
	}
D:
	dl = m.G1
	Fn11106(m, dl+86467, r, dl+2201)
	a = m.M
	Fn11107(m, B, b+88, b+84, b+92)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bm:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	do = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, f5, b+56, int32(-2147483645), int32(0))
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto an
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if ax == 0 {
		goto bo
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto ao
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto ap
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto E
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		goto E
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw
	if dw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto aq
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dz
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == dz {
		goto F
	}
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dA {
		goto F
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dB
	if dB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	dC = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = D
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dD
	if aA == dD {
		goto G
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dE {
		goto G
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dF
	if dF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto H
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if h == 0 {
		z = v
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		z = v
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ == 0 {
		ey = v
		goto V
	}
	z = v
	goto c
R:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, e, K)
	a = m.M
	if fQ != 0 {
		goto m
	}
	fR = m.Env.PyErr_GivenExceptionMatches(m, e, o)
	a = m.M
	cY = fR
	goto aF
aB:
	cT = 1
	if e == o {
		l = cT
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a4 == 0 {
		goto bp
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if 1 <= cU {
		goto bq
	}
	at = 0
	goto n
aE:
	fN = m.G14
	if K == fN {
		l = ae
		goto a
	}
	a3 = e
br:
	if a3 == 0 {
		goto bs
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if cS != o {
		a3 = cS
		goto br
	}
	l = ae
	goto a
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if !(1 <= cQ) {
		at = 0
		goto n
	}
	a0 = aY + 16
	a1 = cQ + -1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = base.B2i32(cR == K) | base.B2i32(cR == o)
	if a2 != 0 {
		l = a2
		goto a
	}
	if a1 != 0 {
		a0 = a0 + 4
		a1 = a1 + -1
		goto bt
	}
	l = a2
	goto a
bs:
	fO = m.G14
	at = base.B2i32(o == fO)
	goto n
bp:
	a7 = e
bu:
	if a7 == 0 {
		goto bv
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cX != o {
		a7 = cX
		goto bu
	}
	l = cT
	goto a
bq:
	a5 = a4 + 16
	a6 = cU + -1
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(a5)))
	cW = base.B2i32(cV == o)
	if cV == o {
		l = cW
		goto a
	}
	if a6 != 0 {
		a5 = a5 + 4
		a6 = a6 + -1
		goto bw
	}
	l = cW
	goto a
bv:
	fP = m.G14
	l = base.B2i32(o == fP)
	goto a
bl:
	fX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	if -1 < fY {
		goto j
	}
	if -1 < dg {
		goto j
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if fZ&1073741824 == 0 {
		goto j
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if f0&64 == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if ba == 0 {
		goto bx
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if dh < 1 {
		y = af
		ak = r
		goto h
	}
	bb = ba + 16
	di = dh
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if f1 == x {
		goto D
	}
	dj = di + -1
	if dj == 0 {
		y = af
		ak = r
		goto h
	}
	bb = bb + 4
	di = dj
	goto by
j:
	f3 = m.Env.PyErr_GivenExceptionMatches(m, L, x)
	a = m.M
	bd = f3
	goto am
bx:
	bc = L
bz:
	if bc == 0 {
		goto bA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if dk != x {
		bc = dk
		goto bz
	}
	goto D
bA:
	f2 = m.G14
	bd = base.B2i32(x == f2)
	goto am
bo:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	w = *(*int32)(unsafe.Add(a, uint32(dK)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(dK))) = be
	if w == be {
		goto bB
	}
	f6 = m.G5
	if w != f6 {
		goto bC
	}
bB:
	if w == 0 {
		goto I
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto I
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	dP = 0
	dQ = be
	ai = dP
	aj = dP
bD:
	Fn11107(m, ag, b+80, b+76, b+72)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		goto ar
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dQ
	if aB == 0 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if aj == 0 {
		goto K
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if ai == 0 {
		goto L
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD == 0 {
		goto as
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if f7 == V {
		goto as
	}
	f8 = m.Env.PyException_SetTraceback(m, aD, V)
	a = m.M
as:
	aE = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = aD
	if aE == 0 {
		goto M
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
M:
	if aC == 0 {
		goto N
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d2 {
		goto N
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d3
	if d3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	d4 = 827
	d5 = b + 72
	d6 = b + 76
	d7 = b + 80
	if V == 0 {
		N = d
		O = d5
		P = d7
		Q = d4
		R = d6
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d8 {
		N = d
		O = d5
		P = d7
		Q = d4
		R = d6
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d9
	ea = b + 72
	eb = b + 76
	ec = b + 80
	ed = 827
	if d9 != 0 {
		N = d
		O = ea
		P = ec
		Q = ed
		R = eb
		goto e
	}
	ee = d
	ef = V
	eg = ea
	eh = ec
	ei = ed
	ej = eb
	goto T
bC:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dN {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dN + 1
bE:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ah != 0 {
		goto bF
	}
	bg = 0
at:
	dQ = w
	ai = bg
	aj = bf
	goto bD
bF:
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dO {
		bg = ah
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dO + 1
	bg = ah
	goto at
}
func Fn12803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dB, b, dC, aJ, aK, ba, dD, dE, u, ao, dF, dG, dH, ap, bb int32
	var g, j, V, dI, aL, v, dJ, bc, aM, aq, dK, dL, dM, bd, be, bf int32
	var aN, bg, dN, w, x, y, f, dO, dP, dQ, bh, bi, bj, bk, bl, bm int32
	var dR, bn, dS, bo, dT, bp, H, bq, dU, br, dV, bs, dW, dX, k, aO int32
	var bt, dY, bu, dZ, bv, d0, d1, l, bw, bx, d2, aP, d3, by, d4, d5 int32
	var d6, d7, z, bz, bA, bB, I, ar, d8, d9, W, bC, bD, J, K, L int32
	var aQ, bE, aR, bF, as, N, bG, bH, ea, eb, ec, ed, ee, ef, O, bI int32
	var eg, c, bJ, at, eh, bK, ei, ej, ek, el, X, aS, bL, bM, em, bN int32
	var en, eo, ep, eq, er, bO, es, bP, et, Y, bQ, eu, bR, ev, bS, ew int32
	var ex, ey, Z, aT, bT, bU, ez, bV, eA, eB, eC, eD, eE, bW, eF, bX int32
	var eG, aa, bY, eH, bZ, b0, eI, b1, eJ, eK, eL, ab, aU, b2, b3, eM int32
	var b4, eN, eO, eP, eQ, eR, b5, eS, b6, eT, ac, b7, eU, b8, eV, eW int32
	var eX, b9, ca, eY, eZ, e0, ad, cb, cc, cd, e1, ce, e2, cf, e3, e4 int32
	var A, au, aV, e5, ae, cg, e6, e7, e8, aW, ch, e9, ci, fa, av, af int32
	var aw, fb, cj, ck, cl, cm, ax, fc, cn, co, fd, aX, cp, aY, fe, ay int32
	var i, aZ, az, P, aA, cq, cr, ff, aB, cs, aC, aD, aE, fg, ct, fh int32
	var cu, fi, cv, fj, a0, a1, a2, a3, cw, fk, cx, cy, fl, a4, h, fm int32
	var cz, fn, cA, fo, fp, n, ag, cB, fq, cC, fr, cD, fs, ft, B, cE int32
	var cF, fu, ah, fv, fw, fx, a5, cG, cH, cI, cJ, C, cK, cL, cM, fy int32
	var fz, cN, fA, fB, ai, cO, cP, cQ, cR, cS, fC, fD, Q, cT, cU, cV int32
	var D, cW, cX, fE, cY, fF, cZ, fG, fH, o, fI, c0, fJ, c1, fK, fL int32
	var p, c2, c3, fM, aj, c4, c5, c6, fN, fO, fP, a6, E, c7, c8, c9 int32
	var fQ, fR, da, fS, fT, db, dc, dd, de, df, ak, dg, dh, di, dj, a7 int32
	var fU, fV, R, dk, dl, dm, q, r, s, dn, do, d, e, aF, dp, dq int32
	var al, aG, aH, dr, ds, dt, a8, S, T, U, du, dv, F, G, t, dw int32
	var dx, aI, dy, dz, dA, am, an int32
	var fW int64
	_, _, _ = dH, dM, fd
	a9 = 0
	dB = m.G0
	b = dB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	dC = m.G1
	fW = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	if l3 == a9 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto c
	}
	if aJ == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 58847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 122975
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, aq+122397, b)
	a = m.M
c:
	dA = m.G1
	Fn12714(m, dA+58840, 430, dA+2921)
	a = m.M
	am = 0
	an = b
g:
	m.G0 = an + 128
	return am
y:
	f = m.Env.PyMemoryView_FromObject(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if f != 0 {
		goto ab
	}
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = Fn12769(m, V, dP)
	a = m.M
	if dQ != 0 {
		goto ac
	}
	Fn12771(m, V, y, x, w)
	a = m.M
	d = 432
	e = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	al = e
	aG = d
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	dt = m.G1
	Fn12714(m, dt+58840, aG, dt+2921)
	a = m.M
	a8 = 0
	if f == a8 {
		F = a8
		G = al
		t = b
		goto n
	}
	S = a8
	T = al
	U = b
o:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		F = S
		G = T
		t = U
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		F = S
		G = T
		t = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	F = S
	G = T
	t = U
n:
	if G == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if aI == 0 {
		am = F
		an = t
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dy {
		am = F
		an = t
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dz
	if dz != 0 {
		am = F
		an = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	am = F
	an = t
	goto g
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bf + 1
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bg {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bg + 1
af:
	dN = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = dN
	x = v
	y = aN
	goto y
ag:
	if u == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
q:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aL = dI
ah:
	v = *(*int32)(unsafe.Add(a, uint32(aL)))
	if v == 0 {
		goto ai
	}
	dJ = m.G5
	if v != dJ {
		goto ad
	}
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bc != 0 {
		aL = bc
		goto ah
	}
	aM = 0
	w = aM
	x = aM
	y = aM
	goto y
w:
	if l2 != 1 {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bb {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	g = ap
	goto q
x:
	dD = m.G1
	dE = Fn12760(m, l3, l1+l2<<2, b+64, b+52, l2, aJ, dD+58847)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dE < 0 {
		goto ag
	}
	if l2 != 0 {
		g = u
		goto q
	}
	if u != 0 {
		g = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 58847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 122975
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ao+122397, b+32)
	a = m.M
	goto c
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ba {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ba + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	goto x
b:
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		d = q
		e = r
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		d = q
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = q
	e = r
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bJ = 0
	at = 436
	if c == bJ {
		d = at
		e = bJ
		goto a
	}
	eh = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[126])))
	if c == bK {
		goto d
	}
	ei = m.G5
	if c == ei {
		goto al
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G17
	if ej != ek {
		goto am
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if el != 1 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = X & 32
	bL = int32(uint32(X)>>2) & 7
	if bL == 1 {
		goto an
	}
	if bL != 2 {
		goto ao
	}
	if aS == 0 {
		goto ap
	}
	if X&64 != 0 {
		goto aq
	}
	bM = 28
ar:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+bM))))
	Y = em
h:
	if Y != 99 {
		goto r
	}
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
as:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+48))
	switch ch + 1 {
	case 0:
		goto at
	default:
		av = ch
	case 2:
		goto au
	}
B:
	af = b + 79
	aw = av
av:
	fb = m.G1
	cj = 100
	ck = base.I32_div_s(aw, cj)
	cl = aw - ck*cj
	cm = cl >> 31
	ax = cl ^ cm - cm
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(fb+588544+ax<<1))))
	*(*uint16)(unsafe.Add(a, uint32(af+-3))) = uint16(fc)
	cn = af + -2
	if 198 < uint32(aw+99) {
		af = cn
		aw = ck
		goto av
	}
	co = af + -3
	fd = base.B2i32(uint32(ax) < 10)
	if uint32(ax) < 10 {
		goto aw
	}
	aX = co
ax:
	cp = b + 78 - aX
	if -1 < av {
		ay = aX
		i = cp
		goto ay
	}
	if uint32(ax) < 10 {
		goto az
	}
	aY = af + -4
aA:
	fe = 45
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(fe)
	ay = aY
	i = cp + 1
ay:
	if i == 1 {
		goto aB
	}
	aZ = 0
	if aZ < i {
		goto aC
	}
	az = aZ
aD:
	P = m.Env.PyUnicode_New(m, az, int32(127))
	a = m.M
	if P != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d = 442
	e = aZ
	goto a
aF:
	eg = m.Env.PyObject_GetAttr(m, f, bn)
	a = m.M
	c = eg
	goto z
ac:
	bp = m.G1
	Fn12714(m, bp+58840, 432, bp+2921)
	a = m.M
	Fn12762(m, V, b+124, b+120, b+116)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bq + 1
aG:
	dU = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[127])))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bs == 0 {
		goto aH
	}
	dW = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, g, br)
	a = m.M
	k = dW
aI:
	aO = 434
	if k != 0 {
		goto aJ
	}
	bt = 0
	J = aO
	K = bt
	L = bt
e:
	aQ = J
	bE = K
	aR = L
	bF = 0
aK:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	Fn12696(m, bE)
	a = m.M
	Fn12696(m, bF)
	a = m.M
	Fn12804(m, as, b+100, b+96, b+92)
	a = m.M
	Fn12762(m, as, b+112, b+108, b+104)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn12771(m, as, ea, eb, ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12805(m, as, ed, ee, ef)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12771(m, V, y, x, w)
	a = m.M
	if bI != 0 {
		q = aQ
		r = aR
		s = bI
		goto b
	}
	d = aQ
	e = aR
	goto a
ab:
	if y == 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto t
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	dR = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[128])))
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bo == 0 {
		goto aF
	}
	dT = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, f, bn)
	a = m.M
	c = dT
	goto z
aH:
	dX = m.Env.PyObject_GetAttr(m, g, br)
	a = m.M
	k = dX
	goto aI
aJ:
	dY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[129])))
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bv == 0 {
		goto aL
	}
	d0 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, k, bu)
	a = m.M
	l = d0
aM:
	if l != 0 {
		goto aN
	}
	J = aO
	K = k
	L = 0
	goto e
aL:
	d1 = m.Env.PyObject_GetAttr(m, k, bu)
	a = m.M
	l = d1
	goto aM
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	d2 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[130])))
	d3 = m.G5
	if aP == d3 {
		goto aO
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(by)+84))
	d5 = m.G17
	if by == d5 {
		goto E
	}
	if d4&268435456 == 0 {
		goto E
	}
aO:
	d6 = m.Env.PyNumber_Remainder(m, aP, l)
	a = m.M
	z = d6
aP:
	if z != 0 {
		goto aQ
	}
	bz = 0
	aQ = aO
	bE = bz
	aR = bz
	bF = l
	goto aK
E:
	d7 = m.Env.PyUnicode_Format(m, aP, l)
	a = m.M
	z = d7
	goto aP
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ar = 435
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	W = Fn12713(m, d9, b+68, -2147483647)
	a = m.M
	if W == I {
		J = ar
		K = I
		L = z
		goto e
	}
	Fn12763(m, W, H)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bC {
		J = ar
		K = I
		L = z
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		J = ar
		K = I
		L = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	J = ar
	K = I
	L = z
	goto e
aR:
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[131])))
	fO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fP = m.G17
	if fO != fP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	E = aj
aT:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	c9 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	da = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	fS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	db = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dc = 25
	dd = 31
	de = 2
	df = 7
	ak = Fn12780(m, b+64, 4, fS+fT+41, db<<(uint(dc)%32)>>(uint(dd)%32)+int32(uint32(db)>>(uint(de)%32))&df|(da<<(uint(dc)%32)>>(uint(dd)%32)+int32(uint32(da)>>(uint(de)%32))&df))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	if ak != 0 {
		goto aU
	}
	d = 437
	e = 0
	goto a
H:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	q = c4
	r = c6
	s = c5
	goto b
I:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto J
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	fE = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[127])))
	fF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cZ == 0 {
		goto aV
	}
	fG = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, g, cY)
	a = m.M
	o = fG
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	if o == 0 {
		d = aV
		e = au
		goto a
	}
	fI = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[129])))
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if c1 == 0 {
		goto aX
	}
	fK = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, o, c0)
	a = m.M
	p = fK
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	if p == 0 {
		d = aV
		e = au
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c2 {
		goto K
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	fM = m.G1
	aj = m.Env.PyObject_Str(m, p)
	a = m.M
	if aj != 0 {
		goto aR
	}
	c4 = 438
	c5 = p
	goto H
f:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	if ad == cd {
		goto as
	}
	e1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[128])))
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cf == 0 {
		goto aZ
	}
	e3 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, f, ce)
	a = m.M
	A = e3
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	au = 0
	aV = 438
	if A == au {
		d = aV
		e = au
		goto a
	}
	e5 = m.G1
	ae = m.Env.PyObject_Repr(m, A)
	a = m.M
	if ae != 0 {
		goto a1
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	al = cg
	aG = 438
	goto l
a2:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[134])))
	e0 = m.G5
	ad = base.B2i32(eZ != e0)
	goto f
al:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[135])))
	eX = m.G5
	if eW != eX {
		goto a2
	}
	goto d
r:
	ev = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[135])))
	if c == bS {
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G17
	if ew != ex {
		goto a3
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ey != 1 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = Z & 32
	bT = int32(uint32(Z)>>2) & 7
	if bT == 1 {
		goto a4
	}
	if bT != 2 {
		goto a5
	}
	if aT == 0 {
		goto a6
	}
	if Z&64 != 0 {
		goto a7
	}
	bU = 28
a8:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+bU))))
	aa = ez
i:
	if aa != 98 {
		goto v
	}
	goto d
am:
	bQ = 0
	eu = m.Env.PyObject_RichCompare(m, c, bK, int32(3))
	a = m.M
	bR = Fn12792(m, eu)
	a = m.M
	if bR < bQ {
		d = at
		e = bQ
		goto a
	}
	if bR == 0 {
		goto d
	}
	goto r
ao:
	if aS == 0 {
		goto a9
	}
	if X&64 != 0 {
		goto ba
	}
	bO = 28
bb:
	bP = c + bO
bc:
	et = *(*int32)(unsafe.Add(a, uint32(bP)))
	Y = et
	goto h
ap:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(eq))))
	Y = er
	goto h
an:
	if aS == 0 {
		goto bd
	}
	if X&64 != 0 {
		goto be
	}
	bN = 28
bf:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c+bN))))
	Y = en
	goto h
aq:
	bM = 20
	goto ar
bd:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	Y = ep
	goto h
be:
	bN = 20
	goto bf
a9:
	es = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = es
	goto bc
ba:
	bO = 20
	goto bb
v:
	b0 = 0
	eI = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[134])))
	if c == b1 {
		ad = b0
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = m.G17
	if eJ != eK {
		goto bg
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eL != 1 {
		goto bh
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = ab & 32
	b2 = int32(uint32(ab)>>2) & 7
	if b2 == 1 {
		goto bi
	}
	if b2 != 2 {
		goto bj
	}
	if aU == 0 {
		goto bk
	}
	if ab&64 != 0 {
		goto bl
	}
	b3 = 28
bm:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+b3))))
	ac = eM
j:
	if ac == 66 {
		ad = b0
		goto f
	}
bh:
	ad = 1
	goto f
a3:
	bY = 0
	eH = m.Env.PyObject_RichCompare(m, c, bS, int32(3))
	a = m.M
	bZ = Fn12792(m, eH)
	a = m.M
	if bZ < bY {
		d = at
		e = bY
		goto a
	}
	if bZ == 0 {
		goto d
	}
	goto v
a5:
	if aT == 0 {
		goto bn
	}
	if Z&64 != 0 {
		goto bo
	}
	bW = 28
bp:
	bX = c + bW
bq:
	eG = *(*int32)(unsafe.Add(a, uint32(bX)))
	aa = eG
	goto i
a6:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	aa = eE
	goto i
a4:
	if aT == 0 {
		goto br
	}
	if Z&64 != 0 {
		goto bs
	}
	bV = 28
bt:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c+bV))))
	aa = eA
	goto i
a7:
	bU = 20
	goto a8
br:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	aa = eC
	goto i
bs:
	bV = 20
	goto bt
bn:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = eF
	goto bq
bo:
	bW = 20
	goto bp
bg:
	b7 = 0
	eU = m.Env.PyObject_RichCompare(m, c, b1, int32(3))
	a = m.M
	b8 = Fn12792(m, eU)
	a = m.M
	if b8 < b7 {
		d = at
		e = b7
		goto a
	}
	ad = b8
	goto f
bj:
	if aU == 0 {
		goto bu
	}
	if ab&64 != 0 {
		goto bv
	}
	b5 = 28
bw:
	b6 = c + b5
bx:
	eT = *(*int32)(unsafe.Add(a, uint32(b6)))
	ac = eT
	goto j
bk:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	ac = eR
	goto j
bi:
	if aU == 0 {
		goto by
	}
	if ab&64 != 0 {
		goto bz
	}
	b4 = 28
bA:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c+b4))))
	ac = eN
	goto j
bl:
	b3 = 20
	goto bm
by:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	ac = eP
	goto j
bz:
	b4 = 20
	goto bA
bu:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b6 = eS
	goto bx
bv:
	b5 = 20
	goto bw
aZ:
	e4 = m.Env.PyObject_GetAttr(m, f, ce)
	a = m.M
	A = e4
	goto a0
a1:
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[131])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e8 = m.G17
	if e7 == e8 {
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
		D = ae
		goto I
	}
	aW = Fn12775(m, ae, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	if aW != 0 {
		D = aW
		goto I
	}
	al = 0
	aG = 438
	goto l
M:
	d = 442
	e = 0
	goto a
N:
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto O
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	cM = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	fB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = Fn12780(m, b+64, 4, fA+fB+36, cN<<25>>31+int32(uint32(cN)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if ai != 0 {
		goto bB
	}
	q = 441
	r = ag
	s = h
	goto b
au:
	cG = 0
	cH = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < cI {
		S = cH
		T = cG
		U = b
		goto o
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI + 1
	S = cJ
	T = cG
	U = b
	goto o
at:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 != 0 {
		d = 440
		e = 0
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ci != -1 {
		av = ci
		goto B
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa != 0 {
		goto M
	}
	av = -1
	goto B
aw:
	aX = cn
	goto ax
az:
	aY = co
	goto aA
P:
	fm = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[127])))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cA == 0 {
		goto bC
	}
	fo = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, cz)
	a = m.M
	n = fo
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	ag = 0
	cB = 442
	if n == ag {
		q = cB
		r = ag
		s = h
		goto b
	}
	fq = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[129])))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cD == 0 {
		goto bE
	}
	fs = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, n, cC)
	a = m.M
	B = fs
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	if B == 0 {
		q = cB
		r = ag
		s = h
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	fu = m.G1
	ah = m.Env.PyObject_Str(m, B)
	a = m.M
	if ah != 0 {
		goto bG
	}
	c4 = 442
	c5 = h
	goto H
aB:
	fl = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	a4 = m.Env.PyUnicode_FromOrdinal(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	if a4 == 0 {
		goto M
	}
	h = a4
	goto P
aE:
	aA = az - i
	cq = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cq&32 == 0 {
		goto bH
	}
	if cq&64 != 0 {
		goto bI
	}
	cr = 28
bJ:
	aB = P + cr
bK:
	if aA < 1 {
		goto R
	}
	if aA == 0 {
		goto R
	}
	base.MemoryFill(m, aB, int32(32), aA)
R:
	if i < 1 {
		goto S
	}
	cs = i & 3
	if uint32(i) < 4 {
		a1 = 0
		goto bL
	}
	aC = 0
bM:
	aD = aB + aA + aC
	aE = ay + aC
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(fg)
	ct = 1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aE+ct))))
	*(*uint8)(unsafe.Add(a, uint32(aD+ct))) = uint8(fh)
	cu = 2
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cu))))
	*(*uint8)(unsafe.Add(a, uint32(aD+cu))) = uint8(fi)
	cv = 3
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cv))))
	*(*uint8)(unsafe.Add(a, uint32(aD+cv))) = uint8(fj)
	a0 = aC + 4
	if i&2147483644 != a0 {
		aC = a0
		goto bM
	}
	if cs == 0 {
		goto S
	}
	a1 = a0
bL:
	a2 = aB + (a1 + az - i)
	a3 = ay + a1
	cw = cs
bN:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(fk)
	cx = 1
	cy = cw + -1
	if cy != 0 {
		a2 = a2 + cx
		a3 = a3 + cx
		cw = cy
		goto bN
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	h = P
	goto P
aC:
	az = i
	goto aD
bH:
	ff = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aB = ff
	goto bK
bI:
	cr = 20
	goto bJ
bC:
	fp = m.Env.PyObject_GetAttr(m, g, cz)
	a = m.M
	n = fp
	goto bD
bE:
	ft = m.Env.PyObject_GetAttr(m, n, cC)
	a = m.M
	B = ft
	goto bF
bG:
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[131])))
	fw = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fx = m.G17
	if fw == fx {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
		C = ah
		goto N
	}
	a5 = Fn12775(m, ah, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	if a5 != 0 {
		C = a5
		goto N
	}
	q = 442
	r = ag
	s = h
	goto b
bB:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto T
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto U
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cS
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	Q = Fn12713(m, fD, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	if Q == 0 {
		cT = m.G1
		Fn12714(m, cT+58840, 443, cT+2921)
		a = m.M
		S = 0
		T = ai
		U = b
		goto o
	}
	Fn12763(m, Q, 0)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cU {
		goto V
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cV
	if cV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	al = ai
	aG = 443
	goto l
aV:
	fH = m.Env.PyObject_GetAttr(m, g, cY)
	a = m.M
	o = fH
	goto aW
aX:
	fL = m.Env.PyObject_GetAttr(m, o, c0)
	a = m.M
	p = fL
	goto aY
aS:
	a6 = Fn12775(m, aj, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	if a6 != 0 {
		E = a6
		goto aT
	}
	q = 438
	r = 0
	s = p
	goto b
aU:
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto X
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	R = Fn12713(m, fV, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	dk = 439
	if R == a7 {
		d = dk
		e = ak
		goto a
	}
	Fn12763(m, R, 0)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dl {
		goto Y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dm
	if dm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d = dk
	e = ak
	goto a
}
func Fn13179(m *base.Module) int32 {
	a := m.M
	var be, b, af, c, L, bf, bg, bh, bi, bj, ag, h, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, ah, N, bt, bu, bv, bw, bx, ai, e, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, aj, bH, bI, bJ, bK, ak, O, bL, bM int32
	var bN, bO, bP, al, j, bQ, bR, bS, bT, bU, bV, bW, am, P, bX, bY int32
	var bZ, b0, b1, an, Q, b2, b3, b4, b5, b6, ao, r, b7, b8, b9, ca int32
	var cb, cc, ap, s, cd, ce, cf, cg, ch, ci, aq, t, cj, ck, cl, cm int32
	var cn, co, ar, R, cp, cq, cr, cs, ct, as, u, cu, cv, cw, cx, cy int32
	var cz, at, v, cA, cB, cC, cD, cE, cF, au, w, cG, cH, cI, cJ, cK int32
	var cL, av, x, cM, cN, cO, cP, cQ, cR, aw, y, cS, cT, cU, cV, cW int32
	var cX, ax, z, cY, cZ, c0, c1, c2, c3, ay, k, c4, c5, c6, c7, c8 int32
	var c9, da, az, S, db, dc, dd, de, df, aA, A, dg, dh, di, dj, dk int32
	var dl, aB, B, dm, dn, do, dp, dq, dr, aC, C, ds, dt, du, dv, dw int32
	var dx, aD, D, dy, dz, dA, dB, dC, dD, aE, E, dE, dF, dG, dH, dI int32
	var dJ, aF, l, dK, dL, dM, dN, dO, dP, dQ, aG, g, dR, dS, dT, dU int32
	var dV, aH, dW, dX, dY, dZ, aI, f, d0, d1, d2, d3, d4, d5, aJ, aK int32
	var d6, d7, d8, d9, aL, F, ea, eb, ec, ed, ee, ef, aM, T, eg, eh int32
	var ei, ej, ek, aN, G, el, em, en, eo, ep, eq, aO, U, er, es, et int32
	var eu, ev, aP, V, ew, ex, ey, ez, eA, aQ, W, eB, eC, eD, eE, eF int32
	var aR, X, eG, eH, eI, eJ, eK, aS, Y, eL, eM, eN, eO, eP, aT, Z int32
	var eQ, eR, eS, eT, eU, aU, H, eV, eW, eX, eY, eZ, e0, aV, I, e1 int32
	var e2, e3, e4, e5, e6, aW, J, e7, e8, e9, fa, fb, fc, aX, K, fd int32
	var fe, ff, fg, fh, fi, aY, n, fj, fk, fl, fm, fn, fo, fp, aZ, o int32
	var fq, fr, fs, ft, fu, fv, fw, a0, aa, fx, fy, fz, fA, fB, a1, i int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, a2, d, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, a3, a4, fU, fV, fW, fX, fY, a5, p, fZ, f0, f1 int32
	var f2, f3, f4, f5, a6, ab, f6, f7, f8, f9, ga, a7, q, gb, gc, gd int32
	var ge, gf, gg, a8, a9, ba, ad, bb, ae, bc, bd, ac int32
	var gh int64
	be = m.G0
	b = be - 272
	m.G0 = b
	af = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ac = af
		goto b
	}
	L = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[141])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[142])))
	ag = Fn13204(m, b+204, b+208, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[143]))) = ag
	if ag == 0 {
		goto a
	}
	h = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	ah = Fn13204(m, b+200, b+208, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151]))) = ah
	if ah == 0 {
		goto a
	}
	N = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[140])))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[141])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[153])))
	ai = Fn13204(m, b+196, b+208, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154]))) = ai
	if ai == 0 {
		goto a
	}
	e = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bG
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aj
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	ak = Fn13204(m, b+192, b+208, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))) = ak
	if ak == 0 {
		goto a
	}
	O = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[140])))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	al = Fn13204(m, b+188, b+208, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[167]))) = al
	if al == 0 {
		goto a
	}
	j = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	am = Fn13204(m, b+184, b+208, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174]))) = am
	if am == 0 {
		goto a
	}
	P = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[141])))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[176])))
	an = Fn13204(m, b+180, b+208, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[177]))) = an
	if an == 0 {
		goto a
	}
	Q = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[180])))
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[181])))
	ao = Fn13204(m, b+176, b+208, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[182]))) = ao
	if ao == 0 {
		goto a
	}
	r = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184])))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185])))
	ap = Fn13204(m, b+172, b+208, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186]))) = ap
	if ap == 0 {
		goto a
	}
	s = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	aq = Fn13204(m, b+168, b+208, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189]))) = aq
	if aq == 0 {
		goto a
	}
	t = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	ar = Fn13204(m, b+164, b+208, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192]))) = ar
	if ar == 0 {
		goto a
	}
	R = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	cs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	ct = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[194])))
	as = Fn13204(m, b+160, b+208, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[195]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	at = Fn13204(m, b+156, b+208, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198]))) = at
	if at == 0 {
		goto a
	}
	v = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[188])))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	au = Fn13204(m, b+152, b+208, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201]))) = au
	if au == 0 {
		goto a
	}
	w = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[191])))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200])))
	av = Fn13204(m, b+148, b+208, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203]))) = av
	if av == 0 {
		goto a
	}
	x = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205])))
	aw = Fn13204(m, b+144, b+208, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[206]))) = aw
	if aw == 0 {
		goto a
	}
	y = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	ax = Fn13204(m, b+140, b+208, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209]))) = ax
	if ax == 0 {
		goto a
	}
	z = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	ay = Fn13204(m, b+136, b+208, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	da = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	az = Fn13204(m, b+132, b+208, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216]))) = az
	if az == 0 {
		goto a
	}
	S = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[140])))
	de = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[218])))
	df = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[219])))
	aA = Fn13204(m, b+128, b+208, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[220]))) = aA
	if aA == 0 {
		goto a
	}
	A = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[222])))
	aB = Fn13204(m, b+124, b+208, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[223]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[188])))
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[225])))
	aC = Fn13204(m, b+120, b+208, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[226]))) = aC
	if aC == 0 {
		goto a
	}
	C = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[191])))
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[228])))
	aD = Fn13204(m, b+116, b+208, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[229]))) = aD
	if aD == 0 {
		goto a
	}
	D = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[232])))
	aE = Fn13204(m, b+112, b+208, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[233]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	dI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[235])))
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	aF = Fn13204(m, b+108, b+208, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[237]))) = aF
	if aF == 0 {
		goto a
	}
	l = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	dP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[239])))
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[236])))
	aG = Fn13204(m, b+104, b+208, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240]))) = aG
	if aG == 0 {
		goto a
	}
	g = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dV
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aH
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	aI = Fn13204(m, b+100, b+208, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246]))) = aI
	if aI == 0 {
		goto a
	}
	f = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d5
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aK
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	aL = Fn13204(m, b+96, b+208, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[252]))) = aL
	if aL == 0 {
		goto a
	}
	F = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	ee = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[255])))
	ef = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[256])))
	aM = Fn13204(m, b+92, b+208, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[257]))) = aM
	if aM == 0 {
		goto a
	}
	T = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[259])))
	aN = Fn13204(m, b+88, b+208, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[260]))) = aN
	if aN == 0 {
		goto a
	}
	G = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = el
	em = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = em
	en = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	ep = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[263])))
	eq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[264])))
	aO = Fn13204(m, b+84, b+208, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[265]))) = aO
	if aO == 0 {
		goto a
	}
	U = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = er
	es = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = es
	et = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	eu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[267])))
	ev = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[268])))
	aP = Fn13204(m, b+80, b+208, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[269]))) = aP
	if aP == 0 {
		goto a
	}
	V = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	ez = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[271])))
	eA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[272])))
	aQ = Fn13204(m, b+76, b+208, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[273]))) = aQ
	if aQ == 0 {
		goto a
	}
	W = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140])))
	eE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[275])))
	eF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[276])))
	aR = Fn13204(m, b+72, b+208, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[277]))) = aR
	if aR == 0 {
		goto a
	}
	X = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[140])))
	eJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[279])))
	eK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[280])))
	aS = Fn13204(m, b+68, b+208, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[281]))) = aS
	if aS == 0 {
		goto a
	}
	Y = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[140])))
	eO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[247])))
	eP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[283])))
	aT = Fn13204(m, b+64, b+208, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[284]))) = aT
	if aT == 0 {
		goto a
	}
	Z = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[140])))
	eT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[286])))
	eU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[287])))
	aU = Fn13204(m, b+60, b+208, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[288]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[140])))
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[291])))
	e0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[292])))
	aV = Fn13204(m, b+56, b+208, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[293]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140])))
	e5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[295])))
	e6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[296])))
	aW = Fn13204(m, b+52, b+208, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[297]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[140])))
	fb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[299])))
	fc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[300])))
	aX = Fn13204(m, b+48, b+208, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[301]))) = aX
	if aX == 0 {
		goto a
	}
	K = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[140])))
	fh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[303])))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[304])))
	aY = Fn13204(m, b+44, b+208, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[305]))) = aY
	if aY == 0 {
		goto a
	}
	n = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307])))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[308])))
	aZ = Fn13204(m, b+40, b+208, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[309]))) = aZ
	if aZ == 0 {
		goto a
	}
	o = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	fv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311])))
	fw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312])))
	a0 = Fn13204(m, b+36, b+208, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[313]))) = a0
	if a0 == 0 {
		goto a
	}
	aa = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[140])))
	fA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[315])))
	fB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[316])))
	a1 = Fn13204(m, b+32, b+208, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[317]))) = a1
	if a1 == 0 {
		goto a
	}
	i = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[320])))
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[321])))
	a2 = Fn13204(m, b+28, b+208, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322]))) = a2
	if a2 == 0 {
		goto a
	}
	d = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fT
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a4
	fU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	a5 = Fn13204(m, b+24, b+208, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331]))) = a5
	if a5 == 0 {
		goto a
	}
	p = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[334])))
	f5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[335])))
	a6 = Fn13204(m, b+20, b+208, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[336]))) = a6
	if a6 == 0 {
		goto a
	}
	ab = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[140])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[235])))
	ga = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[338])))
	a7 = Fn13204(m, b+16, b+208, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[339]))) = a7
	if a7 == 0 {
		goto a
	}
	q = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gb
	gh = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = gh
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239])))
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[343])))
	a8 = Fn13204(m, b+12, b+208, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[344]))) = a8
	if a8 == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		ac = 0
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	ad = 0
	if ba == ad {
		bd = ad
		goto c
	}
	ac = ad
b:
	m.G0 = b + 272
	return ac
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = bd
	goto b
a:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		ac = af
		goto b
	}
	ae = -1
	bc = bb + ae
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		ac = ae
		goto b
	}
	bd = ae
	goto c
}
func Fn14079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eb, b, bk, ec, al, bl, aG, bm, aH, bn, aI, ed, ee, aJ, bo, aK int32
	var bp, am, ef, eg, eh, aL, ei, ej, bq, aM, aN, br, ek, bs, bt, aO int32
	var D, E, el, em, en, eo, bu, bv, an, aP, aQ, bw, ep, bx, by, J int32
	var eq, er, bz, bA, bB, bC, bD, d, bE, bF, bG, es, aR, et, K, bH int32
	var bI, eu, ev, ew, bJ, l, ex, ey, aS, aT, bK, bL, bM, bN, L, F int32
	var bO, bP, ez, c, bQ, bR, bS, bT, bU, eA, aU, eB, N, bV, bW, eC int32
	var eD, eE, bX, n, eF, eG, aV, aW, bY, bZ, b0, b1, b2, O, G, b3 int32
	var eH, i, b4, b5, b6, b7, P, b8, eI, eJ, eK, eL, b9, ca, cb, cc int32
	var Q, eM, eN, eO, eP, ao, cd, ce, eQ, eR, R, S, cf, cg, aX, aY int32
	var ch, ci, ap, q, t, aq, cj, ck, cl, cm, cn, aZ, co, eS, a0, eT int32
	var T, cp, cq, eU, eV, eW, cr, o, eX, eY, a1, a2, cs, ct, cu, cv int32
	var cw, U, H, cx, eZ, j, cy, cz, cA, cB, e0, e1, e2, e3, cC, cD int32
	var cE, cF, V, e4, e5, e6, e7, ar, cG, e8, e9, W, X, cH, cI, a3 int32
	var a4, cJ, cK, as, r, u, at, cL, cM, cN, cO, cP, a5, cQ, fa, a6 int32
	var fb, Y, cR, cS, fc, fd, fe, cT, p, ff, fg, a7, a8, cU, cV, cW int32
	var cX, cY, I, Z, cZ, fh, k, c0, c1, c2, c3, a9, fi, fj, fk, fl int32
	var c4, c5, c6, c7, c8, c9, da, db, ba, fm, fn, au, dc, dd, fo, fp int32
	var aa, ab, de, df, bb, bc, dg, dh, av, v, ac, aw, di, dj, dk, bd int32
	var dl, dm, be, fq, fr, ax, dn, do, fs, ft, ad, ae, dp, dq, bf, bg int32
	var dr, ds, ay, w, af, az, dt, du, dv, bh, dw, dx, bi, dy, dz, dA int32
	var dB, dC, dD, ag, aA, dE, dF, dG, dH, bj, e, f, g, h, dI, dJ int32
	var dK, dL, dM, dN, x, y, z, A, B, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, ah, ai, dY, s, C, dZ, d0, aB, d1, d2, aC, d3, d4 int32
	var aj, aD, fu, fv, fw, aE, d5, d6, aF, d7, d8, d9, ak int32
	var fx, ea int64
	_, _, _ = eh, eq, fw
	eb = m.G0
	b = eb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bk = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
	fx = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fx
	if l3 == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto c
	}
	if al == 0 {
		goto z
	}
	bl = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto A
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 30144
	ef = m.G10
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, am+122397, b)
	a = m.M
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d7 {
		goto i
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d8
	if d8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
i:
	d9 = m.G1
	Fn13806(m, d9+110737, 87, d9+2690)
	a = m.M
	ak = 0
e:
	m.G0 = b + 80
	return ak
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE == 0 {
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d5 {
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d6
	if d6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 30144
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aD+122397, b+32)
	a = m.M
	goto c
al:
	aj = D + 2
	goto b
am:
	aj = D + 3
	goto b
f:
	bv = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[347])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[348])))
	if bw < 1 {
		goto B
	}
	ep = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if ep != 16 {
		goto B
	}
	bx = m.G1
	by = bw + -1
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[348]))) = by
	J = *(*int32)(unsafe.Add(a, uint32(bx+989924+by<<2)+1996))
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(J))) = ea
	eq = m.Env.PyObject_Init(m, J, an)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	d = J
an:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	bE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF + 1
ap:
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[349])))
	aR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[350])))
	et = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, es, aR, et)
	a = m.M
	if K == 0 {
		goto aq
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		l = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	l = K
C:
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ey = m.G43
	if ex == ey {
		goto ar
	}
	L = l
	F = 0
	bO = b + 60
	bP = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	ez = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ez
	c = Fn13804(m, L, bO, bP)
	a = m.M
	if F == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if c != 0 {
		goto at
	}
	ah = 88
	ai = d
g:
	dY = m.G1
	Fn13806(m, dY+110737, ah, dY+2690)
	a = m.M
	s = 0
	C = ai
h:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dZ {
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d0
	if d0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d1 {
		goto k
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d2
	if d2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		ak = s
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d3 {
		ak = s
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d4
	if d4 != 0 {
		ak = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ak = s
	goto e
F:
	bq = (2 - l2) & 3
	if bq == 0 {
		aO = l2
		goto au
	}
	aM = l2
	aN = b + 72 + l2<<2
	br = bq
av:
	ek = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ek == 0 {
		aj = aM
		goto b
	}
	bs = aM + 1
	bt = br + -1
	if bt != 0 {
		aM = bs
		aN = aN + 4
		br = bt
		goto av
	}
	aO = bs
au:
	if uint32(l2+1) < 3 {
		goto f
	}
	D = aO
	E = b + 72 + aO<<2
aw:
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if el == 0 {
		aj = D
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if em != 0 {
		goto ax
	}
	aj = D + 1
	goto b
ai:
	aL = 0
	ei = m.G1
	ej = Fn14062(m, l3, bl, b+56, aL, b+72, l2, al, ei+111019, aL)
	a = m.M
	if ej < aL {
		goto c
	}
	goto F
z:
	if l2 != 2 {
		goto ak
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto f
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = 0
	ed = m.G1
	ee = Fn14062(m, l3, bl, b+56, aI, b+72, l2, al, ed+111019, aI)
	a = m.M
	if ee < aI {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto F
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bm + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	goto A
ax:
	en = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if en == 0 {
		goto al
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if eo == 0 {
		goto am
	}
	bu = D + 4
	if bu != 2 {
		D = bu
		E = E + 16
		goto aw
	}
	goto f
B:
	er = *(*int32)(unsafe.Add(a, uint32(an)+152))
	bz = m.T0[er].(func(*base.Module, int32, int32) int32)(m, an, 0)
	a = m.M
	if bz != 0 {
		d = bz
		goto an
	}
	bA = 87
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		ah = bA
		ai = bB
		goto g
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	ah = bA
	ai = bD
	goto g
aq:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto G
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bI, ev)
	a = m.M
	if ew != 0 {
		goto aC
	}
	ah = 88
	ai = d
	goto g
G:
	bJ = Fn13809(m, aR)
	a = m.M
	if bJ != 0 {
		l = bJ
		goto C
	}
	ah = 88
	ai = d
	goto g
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bK {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bK + 1
aD:
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
aE:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto H
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	L = aS
	F = aT
	bO = b + 56
	bP = 2
	goto as
at:
	bU = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[349])))
	aU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[351])))
	eB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aU, eB)
	a = m.M
	if N == 0 {
		goto aF
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		n = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bV + 1
	n = N
I:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eG = m.G43
	if eF == eG {
		goto aG
	}
	b2 = b + 60
	O = n
	G = 0
	b3 = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eH
	i = Fn13804(m, O, b2, b3)
	a = m.M
	if G == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	P = 0
	if i != 0 {
		goto aI
	}
	b8 = 0
	e = P
	f = b8
	g = b8
	h = 89
a:
	dI = e
	dJ = f
	dK = g
	dL = 0
	dM = h
aJ:
	dN = m.G1
	Fn13806(m, dN+110737, dM, dN+2690)
	a = m.M
	x = 0
	y = dI
	z = dJ
	A = dK
	B = dL
m:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if y == 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if z == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		goto o
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto p
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if B == 0 {
		s = x
		C = d
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		s = x
		C = d
		goto h
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dX
	if dX != 0 {
		s = x
		C = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = x
	C = d
	goto h
L:
	bj = 0
	e = bj
	f = bj
	g = bj
	h = 89
	goto a
aF:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto aK
	}
	eC = m.G11
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bW, eD)
	a = m.M
	if eE == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bX = Fn13809(m, aU)
	a = m.M
	if bX == 0 {
		goto L
	}
	n = bX
	goto I
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bY + 1
aL:
	bZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bZ + 1
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	b2 = b + 56
	O = aV
	G = aW
	b3 = 2
	goto aH
aI:
	eI = m.G31
	if i == eI {
		goto N
	}
	eJ = m.G30
	if i == eJ {
		goto N
	}
	eK = m.G5
	if i != eK {
		goto aN
	}
N:
	eL = m.G31
	ca = base.B2i32(i == eL)
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if ca == 0 {
		goto aP
	}
	Q = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[352])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[353])))
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[349])))
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[354])))
	ao = Fn13803(m, Q+883648, 8, eM, d, eN, eO, eP)
	a = m.M
	if ao != 0 {
		goto aQ
	}
	cd = 0
	e = P
	f = cd
	g = cd
	h = 91
	goto a
q:
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dE {
		goto P
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dF
	if dF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	dG = 0
	e = P
	f = dG
	g = dG
	h = aA
	goto a
aN:
	b9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto aO
	}
	ag = i
	aA = 89
	goto q
Q:
	dD = 0
	x = dA
	y = dB
	z = dC
	A = dD
	B = dD
	goto m
aP:
	co = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[349])))
	a0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[355])))
	eT = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a0, eT)
	a = m.M
	if T == 0 {
		goto aR
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		o = T
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cp + 1
	o = T
R:
	eX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eY = m.G43
	if eX == eY {
		goto aS
	}
	cw = b + 60
	U = o
	H = 0
	cx = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eZ
	j = Fn13804(m, U, cw, cx)
	a = m.M
	if H == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	if j != 0 {
		goto aU
	}
	bi = 98
T:
	dy = 0
	e = dy
	f = 0
	g = dy
	h = bi
	goto a
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
aV:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = m.G43
	if eQ == eR {
		goto aW
	}
	ap = b + 60
	q = 0
	t = c
	aq = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	cj = Fn13804(m, t, ap, aq)
	a = m.M
	if q == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	aZ = 0
	if cj == aZ {
		goto aX
	}
	dA = cj
	dB = ao
	dC = aZ
	goto Q
aW:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cf + 1
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cg + 1
aZ:
	aX = 2
	aY = b + 56
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		ap = aY
		q = S
		t = R
		aq = aX
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		ap = aY
		q = S
		t = R
		aq = aX
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ap = aY
	q = S
	t = R
	aq = aX
	goto s
aX:
	e = ao
	f = aZ
	g = 0
	h = 97
	goto a
V:
	dz = 0
	e = P
	f = dz
	g = dz
	h = 98
	goto a
aR:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a0
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cq, eV)
	a = m.M
	if eW == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cr = Fn13809(m, a0)
	a = m.M
	if cr == 0 {
		goto V
	}
	o = cr
	goto R
aS:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cs + 1
a1:
	ct = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ct {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ct + 1
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cu {
		goto W
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	cw = b + 56
	U = a1
	H = a2
	cx = 2
	goto aT
aU:
	e0 = m.G31
	if j == e0 {
		goto X
	}
	e1 = m.G30
	if j == e1 {
		goto X
	}
	e2 = m.G5
	if j != e2 {
		goto a3
	}
X:
	e3 = m.G31
	cD = base.B2i32(j == e3)
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	if cD == 0 {
		goto a5
	}
	V = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[356])))
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[353])))
	e6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[349])))
	e7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[357])))
	ar = Fn13803(m, V+883664, 8, e4, d, e5, e6, e7)
	a = m.M
	if ar != 0 {
		goto a6
	}
	bi = 100
	goto T
a3:
	cC = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cC {
		cD = cC
		goto a4
	}
	ag = j
	aA = 98
	goto q
a5:
	cQ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[349])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[358])))
	fb = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a6, fb)
	a = m.M
	if Y == 0 {
		goto a7
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		p = Y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cR + 1
	p = Y
Z:
	ff = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fg = m.G43
	if ff == fg {
		goto a8
	}
	cY = b + 60
	I = 0
	Z = p
	cZ = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	fh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fh
	k = Fn13804(m, Z, cY, cZ)
	a = m.M
	if I == 0 {
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		goto u
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto aa
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	if k != 0 {
		goto ba
	}
	a9 = 0
	e = a9
	f = a9
	g = a9
	h = 105
	goto a
a6:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cG + 1
bb:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = m.G43
	if e8 == e9 {
		goto bc
	}
	as = b + 60
	r = 0
	u = c
	at = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cL = Fn13804(m, u, as, at)
	a = m.M
	if r == 0 {
		goto w
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto w
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	a5 = 0
	if cL == a5 {
		goto bd
	}
	dA = cL
	dB = a5
	dC = ar
	goto Q
bc:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cH + 1
be:
	cI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cI + 1
bf:
	a3 = 2
	a4 = b + 56
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		as = a4
		r = X
		u = W
		at = a3
		goto v
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		as = a4
		r = X
		u = W
		at = a3
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = a4
	r = X
	u = W
	at = a3
	goto v
bd:
	e = a5
	f = ar
	g = 0
	h = 104
	goto a
ac:
	bi = 105
	goto T
a7:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto bg
	}
	fc = m.G11
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cS, fd)
	a = m.M
	if fe == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cT = Fn13809(m, a6)
	a = m.M
	if cT == 0 {
		goto ac
	}
	p = cT
	goto Z
a8:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cU {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cU + 1
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cV + 1
bi:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	cY = b + 56
	I = a8
	Z = a7
	cZ = 2
	goto a9
ba:
	fi = m.G31
	if k == fi {
		goto ae
	}
	fj = m.G30
	if k == fj {
		goto ae
	}
	fk = m.G5
	if k != fk {
		goto bj
	}
ae:
	fl = m.G31
	c5 = base.B2i32(k == fl)
bk:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[349])))
	da = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[353])))
	if c5 == 0 {
		goto bl
	}
	db = 0
	ba = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[359])))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[360])))
	au = Fn13803(m, ba+883680, db, fm, d, da, c9, fn)
	a = m.M
	if au != 0 {
		goto bm
	}
	dc = 0
	e = db
	f = dc
	g = dc
	h = 107
	goto a
bj:
	c4 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bk
	}
	ag = k
	aA = 105
	goto q
bn:
	e = bd
	f = 0
	g = au
	h = 111
	goto a
bl:
	dm = 0
	be = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[361])))
	fr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[362])))
	ax = Fn13803(m, be+883696, dm, fq, d, da, c9, fr)
	a = m.M
	if ax != 0 {
		goto bo
	}
	dn = 0
	e = dm
	f = dn
	g = dn
	h = 114
	goto a
bm:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bp:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fp = m.G43
	if fo == fp {
		goto bq
	}
	av = b + 60
	v = c
	ac = 0
	aw = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	di = Fn13804(m, v, av, aw)
	a = m.M
	Fn13761(m, ac)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	bd = 0
	if di == bd {
		goto bn
	}
	dl = 0
	x = di
	y = bd
	z = dl
	A = au
	B = dl
	goto m
bq:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < de {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = de + 1
br:
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = df + 1
bs:
	bb = 2
	bc = b + 56
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		av = bc
		v = aa
		ac = ab
		aw = bb
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		av = bc
		v = aa
		ac = ab
		aw = bb
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = bc
	v = aa
	ac = ab
	aw = bb
	goto x
bo:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bt:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = m.G43
	if fs == ft {
		goto bu
	}
	ay = b + 60
	w = c
	af = 0
	az = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	dt = Fn13804(m, w, ay, az)
	a = m.M
	Fn13761(m, af)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < du {
		goto ah
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dv
	if dv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	bh = 0
	if dt == bh {
		goto bv
	}
	dw = 0
	x = dt
	y = bh
	z = dw
	A = dw
	B = ax
	goto m
bu:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp + 1
bw:
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dq {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq + 1
bx:
	bf = 2
	bg = b + 56
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		ay = bg
		w = ad
		af = ae
		az = bf
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		ay = bg
		w = ad
		af = ae
		az = bf
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ay = bg
	w = ad
	af = ae
	az = bf
	goto y
bv:
	dx = 0
	dI = bh
	dJ = dx
	dK = dx
	dL = ax
	dM = 118
	goto aJ
P:
	dH = 0
	e = P
	f = dH
	g = dH
	h = aA
	goto a
}
