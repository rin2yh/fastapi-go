//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p72"
	"unsafe"
)

func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, cY, b, cZ, aK, aL, a3, aM, c0, c1, w, ak, c2, c3, c4, al int32
	var a4, c, am, d, Q, an, c5, c6, c7, a5, a6, a7, c8, a8, c9, a9 int32
	var da, db, e, ba, ao, dc, bb, dd, de, df, bc, dg, dh, bd, di, dj int32
	var be, bf, aN, r, bg, bh, bi, dk, dl, aO, aP, bj, bk, dm, s, H int32
	var x, aQ, bl, bm, ap, h, i, dn, do, p, bn, bo, bp, n, bq, br int32
	var dp, dq, dr, ds, bs, bt, bu, bv, bw, bx, by, bz, g, aq, bA, dt int32
	var bB, du, bC, dv, dw, f, bD, ar, dx, bE, dy, dz, dA, bF, dB, dC int32
	var bG, dD, dE, bH, bI, aR, t, bJ, bK, bL, dF, dG, aS, aT, bM, bN int32
	var dH, u, I, y, aU, bO, bP, as, j, k, dI, dJ, q, bQ, bR, bS int32
	var o, bT, bU, dK, dL, dM, dN, bV, bW, bX, bY, bZ, b0, b1, dO, b2 int32
	var dP, b3, dQ, dR, at, au, dS, b4, dT, b5, dU, dV, z, av, aV, dW int32
	var b6, dX, b7, dY, dZ, aw, d0, b8, d1, b9, d2, d3, ax, d4, ca, d5 int32
	var cb, d6, d7, J, d8, cc, d9, cd, ea, eb, R, ce, ec, cf, ed, cg int32
	var ee, ef, ay, l, ch, ci, aW, az, cj, ck, cl, aX, aY, S, T, U int32
	var V, W, X, cm, eg, aZ, cn, eh, ei, K, L, co, cp, cq, cr, cs int32
	var aA, aB, Y, ct, ej, a0, cu, ek, el, N, O, cv, cw, cx, cy, cz int32
	var Z, aC, P, A, v, aa, ab, ac, ad, ae, af, ag, cA, cB, cC, cD int32
	var ah, ai, B, C, D, aD, E, aE, cE, cF, aF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, a1, aG, aH, aI, cR, cS, F, G, cT, cU int32
	var aJ, cV, cW, cX, aj int32
	var em int64
	_, _, _, _ = c4, c7, df, dA
	a2 = 0
	cY = m.G0
	b = cY - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	cZ = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = em
	if l3 == a2 {
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto a
	}
	if aK == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 115055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 125401
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, an+124823, b+32)
	a = m.M
a:
	cX = m.G1
	Fn389(m, cX+114781, 4059, cX+2451)
	a = m.M
	aj = 0
d:
	m.G0 = b + 128
	return aj
e:
	if F == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		aj = G
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cV {
		aj = G
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cW
	if cW != 0 {
		aj = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aj = G
	goto d
M:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cR {
		F = aH
		G = aI
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cS
	if cS != 0 {
		F = aH
		G = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	F = aH
	G = aI
	goto e
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cE {
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cF
	if cF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cG {
		goto k
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cH
	if cH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if B == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	cQ = m.G1
	Fn389(m, cQ+114781, aD, cQ+2451)
	a = m.M
	a1 = 0
	if ah == a1 {
		F = ai
		G = a1
		goto e
	}
	aG = ah
	aH = ai
	aI = a1
	goto M
Z:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	c8 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a9 == a7 {
		goto aa
	}
	da = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	e = da
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	ba = 4060
	ao = 0
	if e == ao {
		aC = ao
		goto p
	}
	dc = m.G5
	if e != dc {
		goto ac
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 25667
	dd = m.G4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, bb+125044, b)
	a = m.M
	aC = ao
p:
	P = 0
	A = d
	v = P
	aa = P
	ab = P
	ac = P
	ad = ba
	ae = P
	af = aC
	ag = P
g:
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto N
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	if v == 0 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		goto q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	ah = af
	ai = ag
	B = aa
	C = ab
	D = ac
	aD = ad
	E = ae
	goto f
ad:
	if w == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	d = m.Env.PyList_New(m, am)
	a = m.M
	if d != 0 {
		goto Z
	}
	Q = 0
	ah = Q
	ai = Q
	B = Q
	C = am
	D = Q
	aD = 4060
	E = Q
	goto f
K:
	if l2 != 1 {
		goto Y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	c = al
	goto r
L:
	aM = 0
	c0 = m.G1
	c1 = Fn526(m, l3, l1+l2<<2, b+96, aM, b+108, l2, aK, c0+115055, aM)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c1 < aM {
		goto ad
	}
	if l2 != 0 {
		c = w
		goto r
	}
	if w != 0 {
		c = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 115055
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 125401
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, ak+124823, b+64)
	a = m.M
	goto a
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < a3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = a3 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	goto L
aa:
	db = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	e = db
	goto ab
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = m.G9
	dh = m.G1
	if bc == dg {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[2])))
	di = m.G28
	if bc != di {
		goto ah
	}
ag:
	dj = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dj
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		s = e
		H = 1
		goto b
	}
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = be + bf
	s = e
	H = bf
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	if s == 0 {
		aC = ao
		goto p
	}
	x = s
	aQ = H
O:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	h = ap
	i = ap
s:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	do = Fn554(m, x, dn, b+124, b+112, b+116, aQ)
	a = m.M
	switch do + 1 {
	case 0:
		N = h
		O = i
		goto t
	case 1:
		goto ai
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == bp {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dp = m.G31
	if n == dp {
		goto Q
	}
	dq = m.G30
	if n == dq {
		goto Q
	}
	dr = m.G5
	if n != dr {
		goto aj
	}
Q:
	ds = m.G31
	ct = base.B2i32(n == ds)
ak:
	if ct == 0 {
		h = n
		i = p
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ej <= a0 {
		goto al
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cu + 1
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0 + 1
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ek+a0<<2))) = p
	h = n
	i = p
	goto s
ah:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	if bd == aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	r = m.Env.PyObject_VectorcallMethod(m, bd, b+96, int32(-2147483647), int32(0))
	a = m.M
	if r != 0 {
		goto ao
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	aC = bg
	goto p
an:
	dm = m.Env.PyObject_GetIter(m, e)
	a = m.M
	s = dm
	H = aN
	goto b
ao:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dk = m.G21
	if bi == dk {
		x = r
		aQ = bh
		goto O
	}
	dl = m.G20
	if bi == dl {
		x = r
		aQ = bh
		goto O
	}
	aO = m.Env.PyObject_GetIter(m, r)
	a = m.M
	aP = 0
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		s = aO
		H = aP
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		s = aO
		H = aP
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = aO
	H = aP
	goto b
t:
	if O == 0 {
		goto w
	}
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		goto w
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cw
	if cw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	cx = 0
	if N == cx {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	Z = 0
	A = d
	v = x
	aa = Z
	ab = Z
	ac = Z
	ad = ba
	ae = Z
	af = cx
	ag = Z
	goto g
R:
	N = n
	O = p
	goto t
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	if i == 0 {
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if h == 0 {
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bz = 0
	g = m.Env.PyList_New(m, bz)
	a = m.M
	if g != 0 {
		goto ap
	}
	aq = 0
	ah = d
	ai = aq
	B = aq
	C = bz
	D = aq
	aD = 4061
	E = aq
	goto f
aj:
	bs = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bs {
		ct = bs
		goto ak
	}
	N = n
	O = p
	goto t
ap:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	dt = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[3])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bC == bA {
		goto aq
	}
	dv = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	f = dv
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bD = 4061
	ar = 0
	if f == ar {
		aB = ar
		goto A
	}
	dx = m.G5
	if f != dx {
		goto as
	}
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE + 25667
	dy = m.G4
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, bE+125044, b+16)
	a = m.M
	aB = ar
A:
	Y = 0
	A = g
	v = Y
	aa = Y
	ab = Y
	ac = Y
	ad = bD
	ae = Y
	af = d
	ag = aB
	goto g
aq:
	dw = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	f = dw
	goto ar
as:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dB = m.G9
	dC = m.G1
	if bF == dB {
		goto at
	}
	bG = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2])))
	dD = m.G28
	if bF != dD {
		goto au
	}
at:
	dE = m.Env.PyDict_Size(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dE
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		u = f
		I = 1
		goto c
	}
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH + bI
	u = f
	I = bI
c:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	if u == 0 {
		aB = ar
		goto A
	}
	y = u
	aU = I
T:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	j = as
	k = as
B:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dJ = Fn554(m, y, dI, b+120, b+112, b+116, aU)
	a = m.M
	switch dJ + 1 {
	case 0:
		K = j
		L = k
		goto C
	case 1:
		goto av
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		goto D
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto D
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == bS {
		goto E
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto E
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dK = m.G31
	if o == dK {
		goto V
	}
	dL = m.G30
	if o == dL {
		goto V
	}
	dM = m.G5
	if o != dM {
		goto aw
	}
V:
	dN = m.G31
	cm = base.B2i32(o == dN)
ax:
	if cm == 0 {
		j = o
		k = q
		goto B
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eg <= aZ {
		goto ay
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cn + 1
az:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ + 1
	eh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eh+aZ<<2))) = q
	j = o
	k = q
	goto B
au:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	if bG == aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bG, b+96, int32(-2147483647), int32(0))
	a = m.M
	if t != 0 {
		goto aB
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	aB = bJ
	goto A
aA:
	dH = m.Env.PyObject_GetIter(m, f)
	a = m.M
	u = dH
	I = aR
	goto c
aB:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = m.G21
	if bL == dF {
		y = t
		aU = bK
		goto T
	}
	dG = m.G20
	if bL == dG {
		y = t
		aU = bK
		goto T
	}
	aS = m.Env.PyObject_GetIter(m, t)
	a = m.M
	aT = 0
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		u = aS
		I = aT
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		u = aS
		I = aT
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = aS
	I = aT
	goto c
C:
	if L == 0 {
		goto F
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	cq = 0
	if K == cq {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	aA = 0
	A = g
	v = y
	aa = aA
	ab = aA
	ac = aA
	ad = bD
	ae = aA
	af = d
	ag = cq
	goto g
aC:
	K = o
	L = q
	goto C
av:
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto W
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	if k == 0 {
		goto H
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto I
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	dO = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[4])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if b3 == 0 {
		goto aD
	}
	dQ = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	at = dQ
aE:
	if at != 0 {
		goto aF
	}
	au = 0
	ah = d
	ai = g
	B = au
	C = au
	D = au
	aD = 4062
	E = au
	goto f
aw:
	bV = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bV {
		cm = bV
		goto ax
	}
	K = o
	L = q
	goto C
aD:
	dR = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	at = dR
	goto aE
aF:
	dS = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[5])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if b5 == 0 {
		goto aG
	}
	dU = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, c, b4)
	a = m.M
	z = dU
aH:
	av = 0
	aV = 4063
	if z != 0 {
		goto aI
	}
	cj = 0
	ck = aV
	cl = av
aJ:
	aX = 0
	S = aX
	T = cj
	U = aX
	V = aX
	W = ck
	X = cl
h:
	A = at
	v = S
	aa = T
	ab = U
	ac = V
	ad = W
	ae = X
	af = d
	ag = g
	goto g
aG:
	dV = m.Env.PyObject_GetAttr(m, c, b4)
	a = m.M
	z = dV
	goto aH
J:
	aY = 0
	S = z
	T = aY
	U = aY
	V = aY
	W = aV
	X = av
	goto h
aK:
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = at
	aG = d
	aH = g
	aI = az
	goto M
aI:
	dW = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[6])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b7 == 0 {
		goto aL
	}
	dY = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	aw = dY
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	if aw == 0 {
		goto J
	}
	d0 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[7])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b9 == 0 {
		goto aN
	}
	d2 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	ax = d2
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	if ax == 0 {
		goto J
	}
	d4 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[8])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if cb == 0 {
		goto aP
	}
	d6 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	J = d6
aQ:
	if J == 0 {
		goto J
	}
	d8 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[9])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cd == 0 {
		goto aR
	}
	ea = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	R = ea
aS:
	if R != 0 {
		goto aT
	}
	ce = 0
	S = z
	T = ce
	U = J
	V = ce
	W = 4064
	X = av
	goto h
aL:
	dZ = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	aw = dZ
	goto aM
aN:
	d3 = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	ax = d3
	goto aO
aP:
	d7 = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	J = d7
	goto aQ
aR:
	eb = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	R = eb
	goto aS
aT:
	ec = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[10])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if cg == 0 {
		goto aU
	}
	ee = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	ay = ee
aV:
	if ay != 0 {
		goto aW
	}
	S = z
	T = 0
	U = J
	V = R
	W = 4064
	X = av
	goto h
aU:
	ef = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	ay = ef
	goto aV
aW:
	l = m.Env.PyTuple_New(m, int32(8))
	a = m.M
	if l == 0 {
		S = z
		T = 0
		U = J
		V = R
		W = aV
		X = ay
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ch + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = d
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ci + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = g
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	az = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if az != 0 {
		goto aK
	}
	cj = l
	ck = 4062
	cl = aW
	goto aJ
ay:
	ei = m.Env.PyList_Append(m, g, q)
	a = m.M
	if ei == 0 {
		j = o
		k = q
		goto B
	}
	goto aC
al:
	el = m.Env.PyList_Append(m, d, p)
	a = m.M
	if el == 0 {
		h = n
		i = p
		goto s
	}
	goto R
	goto R
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, c5, b, e, c6, c7, aG, c8, c9, da, aH, db, am, dc, K, aI int32
	var aJ, dd, de, df, aK, aL, aM, aN, q, C, L, aO, N, dg, aP, dh int32
	var di, dj, dk, dl, aQ, aR, aS, aT, r, dm, aU, dn, aV, do, dp, s int32
	var aW, aX, dq, dr, aY, t, ds, dt, du, dv, dw, an, aZ, a0, a1, a2 int32
	var dx, a3, ao, dy, a4, dz, dA, h, a5, a6, a7, dB, dC, a8, a9, ap int32
	var ba, bb, bc, bd, dD, aq, dE, O, be, bf, dF, dG, dH, bg, ar, bh int32
	var bi, u, dI, bj, dJ, bk, dK, dL, f, bl, bm, bn, bo, bp, bq, dM int32
	var br, as, dN, bs, dO, dP, v, dQ, bt, dR, bu, dS, dT, w, bv, bw int32
	var dU, bx, at, dV, by, dW, dX, x, dY, dZ, au, av, bz, bA, bB, bC int32
	var D, y, bD, bE, d0, d1, z, bF, P, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, d2, ae, bU, bV, af, bW, d3, aw, d4 int32
	var Q, bX, bY, d5, d6, d7, bZ, p, d8, b0, ax, d9, b1, ea, eb, E int32
	var ec, ed, ay, az, b2, b3, b4, b5, F, R, b6, b7, ee, ef, eg, g int32
	var b8, b9, ca, cb, cc, cd, eh, aA, ei, ce, cf, cg, ch, ej, ek, el int32
	var em, en, ci, eo, aB, ag, cj, c, ep, aC, eq, er, es, et, ck, cl int32
	var cm, cn, eu, ev, co, S, cp, cq, cr, ew, ex, ey, ez, eA, cs, T int32
	var ct, cu, cv, eB, ah, cw, cx, aD, aE, ai, cy, cz, aF, cA, eC, U int32
	var aj, cB, cC, eD, cD, cE, cF, cG, G, V, cH, W, eE, cI, eF, eG int32
	var eH, eI, eJ, eK, eL, cJ, cK, cL, X, Y, cM, cN, ak, H, cO, cP int32
	var cQ, cR, eM, Z, cS, cT, cU, cV, al, aa, ab, ac, ad, cW, cX, cY int32
	var cZ, i, j, k, l, n, o, c0, c1, A, B, c2, c3, d, eN, c4 int32
	var eO, I int32
	_, _ = en, eA
	J = 0
	c5 = m.G0
	b = c5 - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c6 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
		I = J
	}
d:
	m.G0 = b + 64
	return I
k:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = eO
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto k
a:
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eN == 0 {
		goto g
	}
	Fn2890(m, 1)
	a = m.M
	c4 = m.G1
	Fn2382(m, c4+35790, d, c4+2328)
	a = m.M
	goto g
h:
	if B == 0 {
		d = A
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		d = A
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		d = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = A
	goto a
c:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		A = l
		B = o
		goto h
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		A = l
		B = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = l
	B = o
	goto h
b:
	if j == 0 {
		A = i
		B = k
		goto h
	}
	l = i
	n = j
	o = k
	goto c
w:
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if ad == 0 {
		i = aa
		j = ab
		k = ac
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cY {
		i = aa
		j = ab
		k = ac
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cZ
	if cZ != 0 {
		i = aa
		j = ab
		k = ac
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	i = aa
	j = ab
	k = ac
	goto b
y:
	al = cS
	aa = cT
	ab = cU
	ac = 0
	ad = cV
	goto w
e:
	l = 752
	n = Z
	o = 0
	goto c
i:
	m.Env.PyErr_Clear(m)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cO {
		goto z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cP
	if cP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		goto g
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = cR + 1
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = U
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	I = ak
	goto d
l:
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		d = X
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		d = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = X
	goto a
ab:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[15])))
	cJ = m.Env.X_PyObject_GC_New(m, eL)
	a = m.M
	if cJ != 0 {
		ak = cJ
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cK {
		I = J
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cL
	if cL != 0 {
		I = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = J
	goto d
ac:
	G = 0
	V = 752
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cH == G {
		l = V
		n = c
		o = G
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if W == 0 {
		l = V
		n = c
		o = G
		goto c
	}
	eE = m.G63
	cI = *(*int32)(unsafe.Add(a, uint32(eE)))
	if W == cI {
		H = c
		goto i
	}
	eF = m.G22
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.G29
	if W == eG {
		l = V
		n = c
		o = G
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if W == eI {
		l = V
		n = c
		o = G
		goto c
	}
	eJ = Fn2418(m, W, cI)
	a = m.M
	if eJ == 0 {
		l = V
		n = c
		o = G
		goto c
	}
	H = c
	goto i
m:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	if ai == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cz
	if cz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cA {
		U = aF
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cA + 1
	eC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = eC
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aE
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	eD = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[16])))
	if cD == 0 {
		goto ab
	}
	cE = m.G1
	cF = cD + -1
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[16]))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(cE+933860+cF<<2)+uint32(_consts[17])))
	m.Env.X_Py_NewReference(m, cG)
	a = m.M
	ak = cG
	goto A
f:
	ep = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[18])))
	if aC != eq {
		goto ae
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if er != 0 {
		goto af
	}
	es = Fn2445(m, c)
	a = m.M
	if es != 0 {
		Z = c
		goto e
	}
af:
	et = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[19])))
	if ck == 0 {
		goto ag
	}
	cl = m.G1
	cm = ck + -1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[19]))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(cl+933860+cm<<2)+uint32(_consts[20])))
	m.Env.X_Py_NewReference(m, cn)
	a = m.M
	S = cn
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
ai:
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c
	m.Env.PyObject_GC_Track(m, S)
	a = m.M
	T = S
aj:
	ct = Fn2889(m, l0, T, b+60)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if ct == 1 {
		goto ak
	}
	if ct != 0 {
		goto ac
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = eB
	aE = c
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	bW = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[11])))
	aw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[21])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aw, d4)
	a = m.M
	if Q == 0 {
		goto al
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		p = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX + 1
	p = Q
C:
	d8 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[22])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b1 == 0 {
		goto am
	}
	ea = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, ax, b0)
	a = m.M
	E = ea
an:
	if E == 0 {
		Z = p
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ed = m.G43
	if ec == ed {
		goto ao
	}
	F = 0
	R = p
	b6 = b + 32 | 4
	b7 = -2147483645
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eg
	g = Fn2378(m, R, b6, b7)
	a = m.M
	if F == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto D
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if g != 0 {
		goto aq
	}
	d = 752
	goto a
q:
	dm = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[13])))
	dn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aV == 0 {
		goto ar
	}
	do = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, r, aU)
	a = m.M
	s = do
as:
	if s != 0 {
		goto at
	}
	bm = r
	bn = 747
au:
	bo = 0
	cS = bm
	cT = bn
	cU = bo
	cV = bo
	goto y
av:
	aT = 748
	if aL == 0 {
		d = aT
		goto a
	}
	X = aT
	Y = aL
	goto l
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aS
	if l2 != 0 {
		c = aR
		goto f
	}
	i = 753
	j = aR
	k = aS
	goto b
Z:
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	if l2 != 0 {
		goto aw
	}
	L = 752
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aO == 0 {
		i = L
		j = q
		k = C
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if N == 0 {
		i = L
		j = q
		k = C
		goto b
	}
	dg = m.G63
	aP = *(*int32)(unsafe.Add(a, uint32(dg)))
	if N == aP {
		H = q
		goto i
	}
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.G29
	if N == di {
		i = L
		j = q
		k = C
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if N == dk {
		i = L
		j = q
		k = C
		goto b
	}
	dl = Fn2418(m, N, aP)
	a = m.M
	if dl == 0 {
		i = L
		j = q
		k = C
		goto b
	}
	H = q
	goto i
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aM
	if l2 == aM {
		goto av
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aN {
		af = l2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN + 1
	af = l2
	goto j
X:
	c7 = m.G5
	if l2 == c7 {
		goto ax
	}
	aG = 744
	if l2 == 0 {
		d = aG
		goto a
	}
	c8 = m.G1
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetString(m, da, c8+34790)
	a = m.M
	d = aG
	goto a
ax:
	aH = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[11])))
	am = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[12])))
	dc = *(*int32)(unsafe.Add(a, uint32(am)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, db, am, dc)
	a = m.M
	if K == 0 {
		goto ay
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		r = K
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
	r = K
	goto q
ay:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto F
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, aJ, de)
	a = m.M
	if df != 0 {
		goto az
	}
	d = 747
	goto a
F:
	aK = Fn2385(m, am)
	a = m.M
	if aK != 0 {
		r = aK
		goto q
	}
	d = 747
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aQ {
		aD = l2
		aE = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aQ + 1
	aD = l2
	aE = q
	goto m
ar:
	dp = m.Env.PyObject_GetAttr(m, r, aU)
	a = m.M
	s = dp
	goto as
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	dM = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[23])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bs == 0 {
		goto aB
	}
	dO = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, as, br)
	a = m.M
	v = dO
aC:
	if v != 0 {
		goto aD
	}
	l = 749
	n = f
	o = 0
	goto c
at:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[14])))
	aY = 0
	t = m.Env.PyObject_RichCompare(m, s, dr, aY)
	a = m.M
	if t == aY {
		goto I
	}
	ds = m.G31
	if t == ds {
		goto J
	}
	dt = m.G30
	if t == dt {
		goto J
	}
	du = m.G5
	if t != du {
		goto aE
	}
J:
	dv = m.G31
	an = base.B2i32(t == dv)
aF:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto K
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if an < 0 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto L
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	if an == 0 {
		goto aG
	}
	dx = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[23])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if a4 == 0 {
		goto aH
	}
	dz = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, ao, a3)
	a = m.M
	h = dz
aI:
	a5 = 746
	if h == 0 {
		d = a5
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
aJ:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	a8 = m.Env.PyObject_VectorcallMethod(m, dC, b+32, int32(-2147483647), a7)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto r
	}
	ap = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		bb = ap
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba
aK:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if a8 != 0 {
		af = a8
		goto j
	}
	d = a5
	goto a
s:
	dI = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[25])))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bk == 0 {
		goto aL
	}
	dK = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, u, bj)
	a = m.M
	f = dK
aM:
	bl = 748
	if f != 0 {
		goto aA
	}
	bm = u
	bn = bl
	goto au
I:
	ar = 747
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		d = ar
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		d = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = ar
	goto a
aE:
	dw = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	an = dw
	goto aF
aG:
	bd = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[26])))
	dE = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aq, dE)
	a = m.M
	if O == 0 {
		goto aN
	}
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		u = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = be + 1
	u = O
	goto s
aH:
	dA = m.Env.PyObject_GetAttr(m, ao, a3)
	a = m.M
	h = dA
	goto aI
aN:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto M
	}
	dF = m.G11
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bf, dG)
	a = m.M
	if dH != 0 {
		goto aO
	}
	d = 748
	goto a
M:
	bg = Fn2385(m, aq)
	a = m.M
	if bg != 0 {
		u = bg
		goto s
	}
	d = 748
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aL:
	dL = m.Env.PyObject_GetAttr(m, u, bj)
	a = m.M
	f = dL
	goto aM
aB:
	dP = m.Env.PyObject_GetAttr(m, as, br)
	a = m.M
	v = dP
	goto aC
aD:
	dQ = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[24])))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bu == 0 {
		goto aP
	}
	dS = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, v, bt)
	a = m.M
	w = dS
aQ:
	if w != 0 {
		goto aR
	}
	cS = v
	cT = 749
	cU = f
	cV = 0
	goto y
aP:
	dT = m.Env.PyObject_GetAttr(m, v, bt)
	a = m.M
	w = dT
	goto aQ
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	dU = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[22])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(at)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if by == 0 {
		goto aS
	}
	dW = m.T0[by].(func(*base.Module, int32, int32) int32)(m, at, bx)
	a = m.M
	x = dW
aT:
	if x != 0 {
		goto aU
	}
	l = 749
	n = f
	o = w
	goto c
aS:
	dX = m.Env.PyObject_GetAttr(m, at, bx)
	a = m.M
	x = dX
	goto aT
aU:
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dZ = m.G43
	if dY == dZ {
		goto aV
	}
	D = f
	y = 0
	bD = b + 32 | 4
	bE = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	d0 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	d1 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[27])))
	if z == 0 {
		al = x
		aa = bl
		ab = D
		ac = w
		ad = y
		goto w
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bF {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bF + 1
aX:
	P = m.Env.PyObject_Vectorcall(m, D, bD, bE, z)
	a = m.M
	if y == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	bQ = 748
	if P == 0 {
		d = bQ
		goto a
	}
	bR = Fn2889(m, l0, P, b+60)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if bR == 1 {
		goto aY
	}
	if bR != 0 {
		d = bQ
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	af = d2
	goto j
aV:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bz + 1
aZ:
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bA {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bA + 1
a0:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto T
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	D = au
	y = av
	bD = b + 32
	bE = 2
	goto aW
aY:
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
al:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto U
	}
	d5 = m.G11
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bY, d6)
	a = m.M
	if d7 != 0 {
		goto a1
	}
	d = 752
	goto a
U:
	bZ = Fn2385(m, aw)
	a = m.M
	if bZ != 0 {
		p = bZ
		goto C
	}
	d = 752
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
am:
	eb = m.Env.PyObject_GetAttr(m, ax, b0)
	a = m.M
	E = eb
	goto an
ao:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+8))
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b2 + 1
a2:
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3 + 1
a3:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	F = az
	R = ay
	b6 = b + 32
	b7 = 4
	goto ap
aq:
	eh = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[18])))
	if aA != ei {
		goto a4
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if ce <= 1073741823 {
		goto a5
	}
	c = g
	goto f
W:
	if 1073741823 < aB {
		c = ag
		goto f
	}
	cj = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj != 0 {
		c = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = ag
	goto f
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(aA)+40))
	if cg == 0 {
		goto a6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch != 0 {
		goto a7
	}
a6:
	ej = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ej
	ek = m.G1
	el = m.G10
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+30653, b+16)
	a = m.M
	X = 752
	Y = g
	goto l
a5:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	aB = cf
	ag = g
	goto W
a7:
	ci = m.T0[ch].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ci == 0 {
		X = 752
		Y = g
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = eo
	ag = ci
	goto W
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	if cq == 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if cr != 0 {
		goto a9
	}
a8:
	ew = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	ex = m.G1
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, ex+30588, b)
	a = m.M
	Z = c
	goto e
ag:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[28])))
	co = m.Env.X_PyObject_GC_New(m, ev)
	a = m.M
	if co == 0 {
		Z = c
		goto e
	}
	S = co
	goto ah
a9:
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cs == 0 {
		Z = c
		goto e
	}
	T = cs
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
}
func Fn8416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, c2, b, an, ao, ap, aF, aq, aG, c3, c4, aH, c5, aI, c6, aJ int32
	var S, aK, c7, aL, c8, aM, T, aN, c9, aO, da, aP, U, db, ar, dc int32
	var as, aQ, at, aR, dd, V, de, aS, df, dg, dh, aT, di, aU, aV, W int32
	var dj, dk, dl, f, z, A, dm, aW, aX, c, dn, aY, do, dp, aZ, a0 int32
	var dq, dr, ds, dt, a1, a2, a3, a4, du, au, dv, B, a5, a6, dw, dx int32
	var dy, a7, i, dz, a8, dA, a9, dB, dC, g, ba, bb, bc, dD, av, dE int32
	var C, bd, be, dF, dG, dH, bf, j, dI, bg, dJ, bh, dK, dL, k, bi int32
	var bj, dM, bk, dN, bl, dO, dP, u, bm, bn, dQ, dR, aw, ax, bo, bp int32
	var bq, br, bs, D, v, bt, l, bu, bv, bw, bx, by, bz, E, h, dS int32
	var bA, dT, bB, dU, dV, bC, ay, bD, bE, dW, bF, dX, bG, dY, dZ, n int32
	var bH, d0, az, d1, F, bI, bJ, d2, d3, d4, bK, o, d5, bL, d6, bM int32
	var d7, d8, q, bN, bO, bP, bQ, bR, bS, bT, bU, bV, d9, bW, bX, ea int32
	var eb, r, ec, bY, aA, ed, bZ, ee, ef, e, b0, b1, b2, aB, eg, b3 int32
	var b4, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, X, es, Y, aC int32
	var b5, p, et, eu, G, b6, b7, ev, ew, H, b8, b9, ca, aD, cb, cc int32
	var cd, ex, ce, cf, ey, ez, cg, eA, ch, eB, ci, eC, eD, cj, ck, cl int32
	var cm, cn, co, Z, I, aa, ab, cp, cq, J, K, L, cr, cs, N, O int32
	var P, ct, cu, cv, cw, cx, s, t, w, Q, x, cy, cz, cA, cB, cC int32
	var cD, d, cE, y, ac, cF, cG, ad, cH, cI, ae, cJ, cK, af, cL, cM int32
	var ag, cN, cO, cP, ah, eE, eF, eG, ai, cQ, cR, aj, cS, cT, ak, cU int32
	var cV, al, cW, cX, am, cY, cZ, c0, R int32
	var c1, eH, eI, eJ int64
	_, _ = dl, eG
	aE = 0
	c2 = m.G0
	b = c2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	an = m.G1
	eH = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	if l3 == aE {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto g
	}
	if ao == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 30796
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, W+124823, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == 0 {
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cS {
		goto h
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT
	if cT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cU {
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cV
	if cV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cW {
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cX
	if cX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	c0 = m.G1
	Fn8198(m, c0+104046, 418, c0+1478)
	a = m.M
	R = 0
e:
	m.G0 = b + 128
	return R
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ai == 0 {
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto d
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 30796
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, ah+124823, b+32)
	a = m.M
	goto g
f:
	dm = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[32])))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if aY == 0 {
		goto ab
	}
	do = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aX)
	a = m.M
	aZ = do
ac:
	a0 = 0
	if a0 <= aZ {
		goto ad
	}
	d = 426
a:
	cE = m.G1
	Fn8198(m, cE+104046, d, cE+1478)
	a = m.M
	y = a0
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cF {
		goto l
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG
	if cG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI
	if cI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ag == 0 {
		R = y
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cN {
		R = y
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cO
	if cO != 0 {
		R = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	R = y
	goto e
s:
	if l2 != 2 {
		goto aa
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aQ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	dd = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(dd)))
	if V < 1073741824 {
		goto ag
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = de
x:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dg
	dh = m.G31
	aT = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aT {
		goto ah
	}
	di = m.G31
	*(*int32)(unsafe.Add(a, uint32(di))) = aT + 1
ah:
	aU = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = m.G5
	f = aV
	z = aV
	A = aU
	goto f
t:
	c3 = m.G1
	c4 = Fn8368(m, l3, l1+l2<<2, b+64, b+96, l2, ao, c3+104311)
	a = m.M
	if c4 < 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH != 0 {
		S = aH
		goto ai
	}
	c5 = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aI {
		goto aj
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aI + 1
aj:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	S = aJ
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK != 0 {
		T = aK
		goto ak
	}
	c7 = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aL {
		goto al
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aL + 1
al:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	T = aM
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN != 0 {
		U = aN
		goto am
	}
	c9 = m.G31
	aO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aO {
		goto an
	}
	da = m.G31
	*(*int32)(unsafe.Add(a, uint32(da))) = aO + 1
an:
	aP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	U = aP
am:
	if 1 < uint32(l2) {
		f = T
		z = S
		A = U
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if db == 0 {
		cP = l2
		goto v
	}
	ar = l2 + 1
	if ar == 2 {
		f = T
		z = S
		A = U
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b+96+ar<<2)))
	if dc == 0 {
		cP = ar
		goto v
	}
	f = T
	z = S
	A = U
	goto f
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aG + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	goto t
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	goto u
ag:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	if V == 1073741823 {
		goto x
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = V + 2
	goto x
ab:
	dp = m.Env.PyObject_SetAttr(m, c, aW, aX)
	a = m.M
	aZ = dp
	goto ac
ad:
	dq = m.G31
	if f == dq {
		goto y
	}
	dr = m.G30
	if f == dr {
		goto y
	}
	ds = m.G5
	if f != ds {
		goto aq
	}
y:
	dt = m.G31
	a2 = base.B2i32(f == dt)
ar:
	if a2 == 0 {
		goto as
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a3 + 1
	h = f
b:
	dS = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[38])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bB == 0 {
		goto at
	}
	dU = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, h)
	a = m.M
	bC = dU
au:
	ay = 0
	if ay <= bC {
		goto av
	}
	cn = h
	co = 427
aw:
	Z = 0
	I = cn
	aa = ay
	ab = co
z:
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if Z == 0 {
		s = aa
		t = ab
		goto c
	}
	J = Z
	K = aa
	L = ab
B:
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		s = K
		t = L
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cs
	if cs != 0 {
		s = K
		t = L
		goto c
	}
	cv = J
	cw = K
	cx = L
ax:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	s = cw
	t = cx
c:
	if s == 0 {
		d = t
		goto a
	}
	w = 0
	Q = s
	x = t
C:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if w == 0 {
		d = x
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		d = x
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		d = x
		goto a
	}
	cC = w
	cD = x
ay:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	d = cD
	goto a
aq:
	a1 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto ar
	}
	d = 427
	goto a
p:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		s = O
		t = P
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		s = O
		t = P
		goto c
	}
	cv = N
	cw = O
	cx = P
	goto ax
E:
	w = 0
	Q = g
	x = 428
	goto C
as:
	a4 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[33])))
	au = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[34])))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, du, au, dv)
	a = m.M
	if B == 0 {
		goto az
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		i = B
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a5 + 1
	i = B
F:
	dz = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[35])))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if a9 == 0 {
		goto aA
	}
	dB = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, i, a8)
	a = m.M
	g = dB
aB:
	if g != 0 {
		goto aC
	}
	N = i
	O = 0
	P = 427
	goto p
az:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto G
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, a6, dx)
	a = m.M
	if dy != 0 {
		goto aD
	}
	d = 427
	goto a
G:
	a7 = Fn8201(m, au)
	a = m.M
	if a7 != 0 {
		i = a7
		goto F
	}
	d = 427
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aA:
	dC = m.Env.PyObject_GetAttr(m, i, a8)
	a = m.M
	g = dC
	goto aB
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bc = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[33])))
	av = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[34])))
	dE = *(*int32)(unsafe.Add(a, uint32(av)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dD, av, dE)
	a = m.M
	if C == 0 {
		goto aE
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		j = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bd + 1
	j = C
I:
	dI = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[36])))
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bh == 0 {
		goto aF
	}
	dK = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, j, bg)
	a = m.M
	k = dK
aG:
	if k != 0 {
		goto aH
	}
	N = j
	O = g
	P = 428
	goto p
aE:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aI
	}
	dF = m.G11
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, be, dG)
	a = m.M
	if dH == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bf = Fn8201(m, av)
	a = m.M
	if bf == 0 {
		goto E
	}
	j = bf
	goto I
aF:
	dL = m.Env.PyObject_GetAttr(m, j, bg)
	a = m.M
	k = dL
	goto aG
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dM = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[37])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bl == 0 {
		goto aJ
	}
	dO = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, k, bk)
	a = m.M
	u = dO
aK:
	if u != 0 {
		goto aL
	}
	w = k
	Q = g
	x = 428
	goto C
aJ:
	dP = m.Env.PyObject_GetAttr(m, k, bk)
	a = m.M
	u = dP
	goto aK
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dR = m.G43
	if dQ == dR {
		goto aM
	}
	bs = b + 68
	D = g
	v = 0
	bt = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	l = Fn8190(m, D, bs, bt)
	a = m.M
	if v == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if l != 0 {
		goto aO
	}
	d = 427
	goto a
aM:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo + 1
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp + 1
aQ:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bs = b + 64
	D = aw
	v = ax
	bt = 2
	goto aN
aO:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
	if E == 1073741823 {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = l
	goto b
at:
	dV = m.Env.PyObject_SetAttr(m, c, bA, h)
	a = m.M
	bC = dV
	goto au
av:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dW = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[38])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bG == 0 {
		goto aR
	}
	dY = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	n = dY
aS:
	if n != 0 {
		goto aT
	}
	d = 430
	goto a
aR:
	dZ = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	n = dZ
	goto aS
aT:
	bH = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[33])))
	az = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[34])))
	d1 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, d0, az, d1)
	a = m.M
	if F == 0 {
		goto aU
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		o = F
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bI + 1
	o = F
P:
	d5 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[39])))
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bM == 0 {
		goto aV
	}
	d7 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, o, bL)
	a = m.M
	q = d7
aW:
	bN = 430
	if q == 0 {
		Z = o
		I = n
		aa = ay
		ab = bN
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	bQ = m.Env.PyObject_IsInstance(m, n, q)
	a = m.M
	if bQ != -1 {
		goto aX
	}
	Z = 0
	I = n
	aa = q
	ab = bN
	goto z
R:
	cn = n
	co = 430
	goto aw
aU:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aY
	}
	d2 = m.G11
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bJ, d3)
	a = m.M
	if d4 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bK = Fn8201(m, az)
	a = m.M
	if bK == 0 {
		goto R
	}
	o = bK
	goto P
aV:
	d8 = m.Env.PyObject_GetAttr(m, o, bL)
	a = m.M
	q = d8
	goto aW
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bQ != 0 {
		goto aZ
	}
	d9 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[38])))
	bX = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if bX == 0 {
		goto a0
	}
	ea = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	r = ea
a1:
	if r != 0 {
		goto a2
	}
	d = 433
	goto a
aZ:
	ex = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[40])))
	cf = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if cf == 0 {
		goto a3
	}
	ey = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, c, ce, z)
	a = m.M
	cg = ey
a4:
	if 0 <= cg {
		goto a5
	}
	d = 435
	goto a
a0:
	eb = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	r = eb
	goto a1
a2:
	ec = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[41])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bZ == 0 {
		goto a6
	}
	ee = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, aA, bY)
	a = m.M
	e = ee
a7:
	b0 = 0
	if e != 0 {
		goto a8
	}
	J = r
	K = b0
	L = 433
	goto B
a6:
	ef = m.Env.PyObject_GetAttr(m, aA, bY)
	a = m.M
	e = ef
	goto a7
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = m.G17
	if aB != eg {
		goto a9
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3 <= 1073741823 {
		goto ba
	}
	p = e
r:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[42])))
	G = m.Env.PyUnicode_Concat(m, eu, p)
	a = m.M
	if G != 0 {
		goto bb
	}
	J = p
	K = b0
	L = 432
	goto B
V:
	if 1073741823 < aC {
		p = Y
		goto r
	}
	b5 = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		p = Y
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = Y
	goto r
a9:
	eh = m.G36
	if aB != eh {
		goto bc
	}
	ei = m.G36
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+44))
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = ek
W:
	if X != 0 {
		goto bd
	}
	N = e
	O = 0
	P = 433
	goto p
ba:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	Y = e
	aC = b4
	goto V
bc:
	el = m.G35
	if aB == el {
		em = m.G35
		en = *(*int32)(unsafe.Add(a, uint32(em)+44))
		eo = m.T0[en].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		X = eo
		goto W
	}
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[43])))
	er = m.Env.PyObject_Format(m, e, eq)
	a = m.M
	X = er
	goto W
bd:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	aC = es
	goto V
bb:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ev = m.G10
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	H = Fn8190(m, ew, b+68, -2147483647)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	ca = 431
	if H == 0 {
		d = ca
		goto a
	}
	aD = 0
	Fn8233(m, H, aD, aD, aD)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		d = ca
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	cd = 431
	if cc != 0 {
		d = cd
		goto a
	}
	cC = H
	cD = cd
	goto ay
a3:
	ez = m.Env.PyObject_SetAttr(m, c, ce, z)
	a = m.M
	cg = ez
	goto a4
a5:
	eA = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[44])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if ci == 0 {
		goto be
	}
	eC = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, ch, A)
	a = m.M
	cj = eC
bf:
	if 0 <= cj {
		goto bg
	}
	d = 436
	goto a
be:
	eD = m.Env.PyObject_SetAttr(m, c, ch, A)
	a = m.M
	cj = eD
	goto bf
bg:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		y = ck
		goto w
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	y = cm
	goto w
}
func Fn8892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G25
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+62585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn8905(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G29
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn8889(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+12016)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G29
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G22
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G14
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G14
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G14
	c = base.B2i32(d == aq)
	goto a
}
func Fn8905(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn8892(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn8871(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn9603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ef = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 42712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 125401
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, U+124823, b)
	a = m.M
b:
	cX = m.G1
	Fn9193(m, cX+42678, 641, cX+967)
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
	Fn9193(m, cU+42678, d, cU+967)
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[49])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[48])))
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
	c1 = Fn9492(m, l3, l1+l2<<2, b+64, ak, b+60, l2, ai, c0+42712, ak)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 42712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 125401
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, R+124823, b+32)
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
	aX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[50])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[51])))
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
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[52])))
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[53])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[54])))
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
	a8 = Fn9213(m, al)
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
	q = Fn9203(m, E, bh, bi, ao)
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
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[55])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[52])))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[56])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[57])))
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
	bv = Fn9213(m, ap)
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
	r = Fn9203(m, G, bF, bG, as)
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
	bL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[58])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[52])))
	at = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[53])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[59])))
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
	bT = Fn9213(m, at)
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
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[60])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[61])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[62])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[62])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[63])))
	n = Fn9197(m, d8)
	a = m.M
	if n == 0 {
		d = av
		goto a
	}
	d9 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[64])))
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
	aa = Fn9203(m, L, cv, cw, 0)
	a = m.M
	Fn9145(m, ay)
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
func Fn10853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10719(m, l0)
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
	Fn10848(m)
	a = m.M
	Fn10708(m, cN+18358, F, cN+1833)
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
	Fn10685(m, R)
	a = m.M
	Fn10685(m, R)
	a = m.M
	Fn10685(m, R)
	a = m.M
	bX = m.G1
	Fn10708(m, bX+18337, 186, bX+1833)
	a = m.M
	Fn10844(m, l1, b+32, b+24, b+28)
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[65])))
	T = m.Env.PyObject_VectorcallMethod(m, dE, b+40, int32(-2147483647), bZ)
	a = m.M
	Fn10685(m, S)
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
	Fn10847(m, l1, bU, bV, bW)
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
	Fn10685(m, aT)
	a = m.M
	Fn10685(m, aU)
	a = m.M
	Fn10685(m, aV)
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
	m.Env.PyErr_SetString(m, cV, cT+79133)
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[66])))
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
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[67])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[68])))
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[67])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[69])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[70])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[71])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[72])))
	y = Fn10702(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	bl = 182
	if y == 0 {
		o = at
		p = bl
		goto a
	}
	au = 0
	Fn10740(m, y, au, au)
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
	bM = Fn10843(m, l0, dz, b+36)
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
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[73])))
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
	Fn10685(m, dC)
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
	Fn10845(m, l1, b+20, b+16, b+12)
	a = m.M
	dF = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[71])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[74])))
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
	Fn10685(m, dM)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10685(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10685(m, dO)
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[67])))
	l = m.Env.PyObject_VectorcallMethod(m, dW, b+40, int32(-2147483647), aJ)
	a = m.M
	Fn10685(m, X)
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
	Fn10735(m, eh, ei, ej, ek)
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
	cr = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[71])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	cu = 0
	ab = m.Env.PyObject_VectorcallMethod(m, eg, b+40, int32(-2147483646), cu)
	a = m.M
	Fn10685(m, A)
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
	Fn10847(m, l1, d7, d8, d9)
	a = m.M
	ad = V
	ae = 191
	goto l
O:
	V = 0
	Fn10685(m, V)
	a = m.M
	Fn10685(m, V)
	a = m.M
	dP = m.G25
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = Fn10846(m, l1, dQ)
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
	Fn10847(m, l1, dS, dT, dU)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[76])))
	n = m.Env.PyObject_VectorcallMethod(m, d2, b+40, int32(-2147483647), H)
	a = m.M
	Fn10685(m, Z)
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
func Fn11236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	ew = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 7994
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 30796
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ad+124823, b)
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
	Fn11032(m, c5+7948, 267, c5+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 7994
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 30796
	et = m.G10
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, ap+124823, b+32)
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[79])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[80])))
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
	Fn11032(m, cS+7948, X, cS+933)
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
	de = Fn11199(m, l3, aY, b+80, b+64, l2, ac, dd+7994)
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
	c9 = Fn11199(m, l3, aY, b+80, b+64, l2, ac, c8+7994)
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
	Fn11032(m, aV+7948, 271, aV+933)
	a = m.M
	Fn11033(m, H, b+104, b+108, b+100)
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
	el = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81])))
	em = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	en = m.G17
	if em == en {
		K = ai
		goto ax
	}
	cs = Fn11237(m, ai, el)
	a = m.M
	if cs == 0 {
		t = aW
		u = D
		goto b
	}
	K = cs
ax:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[82])))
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
	dy = Fn11051(m, A, q)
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
	dJ = Fn11051(m, B, r)
	a = m.M
	aN = dJ
L:
	if aN != 0 {
		goto a
	}
m:
	dR = m.G25
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = Fn11031(m, H, dS)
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[83])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[84])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[81])))
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ea = m.G17
	if d9 == ea {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
		C = O
		goto R
	}
	aR = Fn11237(m, O, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	if aR != 0 {
		C = aR
		goto R
	}
	b8 = 0
	goto a1
a2:
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[81])))
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ee = m.G17
	if ed == ee {
		s = ah
		goto S
	}
	ca = Fn11237(m, ah, ec)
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
	ef = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[86])))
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
	P = Fn11238(m, b+80, 4, eh+ei+38, cd<<(uint(ce)%32)>>(uint(cf)%32)+int32(uint32(cd)>>(uint(cg)%32))&ch|(cc<<(uint(ce)%32)>>(uint(cf)%32)+int32(uint32(cc)>>(uint(cg)%32))&ch))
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
	J = Fn11037(m, ek, b+76, -2147483647)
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
	Fn11082(m, J, aU, aU, aU)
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
	T = Fn11037(m, er, b+84, -2147483647)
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
	Fn11082(m, T, U, U, es)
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
func Fn11251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	do = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	eB = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 4986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 30796
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, W+124823, b)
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
	Fn11032(m, dl+4940, 397, dl+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 4986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 30796
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, as+124823, b+32)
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[90])))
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
	Fn11032(m, cZ+4940, F, cZ+933)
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
	dv = Fn11199(m, l3, a9, b+64, b+96, l2, V, du+4986)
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
	dq = Fn11199(m, l3, a9, b+64, b+96, l2, V, dp+4986)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[91])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[92])))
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
	dQ = m.G80
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = m.G79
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
	d9 = m.G75
	y = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = m.G76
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
	Fn11032(m, cq+4940, 403, cq+933)
	a = m.M
	Fn11033(m, l, b+156, b+152, b+148)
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
	el = m.G70
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = Fn11031(m, l, em)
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
	Fn11032(m, cy+4940, 403, cy+933)
	a = m.M
	Fn11033(m, l, b+148, b+152, b+156)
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[93])))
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
	Fn11010(m, eq)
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
	Fn11010(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cJ
	Fn11034(m, l, f, s, g)
	a = m.M
	goto f
bi:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn11228(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn11033(m, ak, b+144, b+140, b+136)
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
	Fn11034(m, ak, es, et, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11078(m, ak, ev, ew, ex)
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
func Fn11254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	do = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	eB = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 46387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 30796
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, W+124823, b)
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
	Fn11032(m, dl+46341, 434, dl+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 46387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 30796
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, as+124823, b+32)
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[90])))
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
	Fn11032(m, cZ+46341, F, cZ+933)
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
	dv = Fn11199(m, l3, a9, b+64, b+96, l2, V, du+46387)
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
	dq = Fn11199(m, l3, a9, b+64, b+96, l2, V, dp+46387)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[97])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[92])))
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
	dQ = m.G80
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = m.G79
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
	d9 = m.G75
	y = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = m.G76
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
	Fn11032(m, cq+46341, 441, cq+933)
	a = m.M
	Fn11033(m, l, b+156, b+152, b+148)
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
	el = m.G70
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = Fn11031(m, l, em)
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
	Fn11032(m, cy+46341, 441, cy+933)
	a = m.M
	Fn11033(m, l, b+148, b+152, b+156)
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[93])))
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
	Fn11010(m, eq)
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
	Fn11010(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cJ
	Fn11034(m, l, f, s, g)
	a = m.M
	goto f
bi:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn11228(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn11033(m, ak, b+144, b+140, b+136)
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
	Fn11034(m, ak, es, et, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11078(m, ak, ev, ew, ex)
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
func Fn11257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	do = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	eB = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 53069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 30796
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, W+124823, b)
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
	Fn11032(m, dl+53023, 474, dl+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 53069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 30796
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, as+124823, b+32)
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[90])))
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
	bu = 478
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
	Fn11032(m, cZ+53023, F, cZ+933)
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
	dv = Fn11199(m, l3, a9, b+64, b+96, l2, V, du+53069)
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
	dq = Fn11199(m, l3, a9, b+64, b+96, l2, V, dp+53069)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[101])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[92])))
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
	D = 489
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
	dQ = m.G80
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = m.G79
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
	d9 = m.G75
	y = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = m.G76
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
	Fn11032(m, cq+53023, 481, cq+933)
	a = m.M
	Fn11033(m, l, b+156, b+152, b+148)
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
	af = 485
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
	el = m.G70
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = Fn11031(m, l, em)
	a = m.M
	if en != 0 {
		goto a7
	}
	C = 0
	D = 481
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
	Fn11032(m, cy+53023, 481, cy+933)
	a = m.M
	Fn11033(m, l, b+148, b+152, b+156)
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[93])))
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
	Fn11010(m, eq)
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
	Fn11010(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cJ
	Fn11034(m, l, f, s, g)
	a = m.M
	goto f
bi:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn11228(m, ak, b+132, b+128, b+124)
	a = m.M
	Fn11033(m, ak, b+144, b+140, b+136)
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
	Fn11034(m, ak, es, et, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11078(m, ak, ev, ew, ex)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	O = h
	P = b + 124
	Q = 487
	R = b + 128
	S = b + 132
	goto k
}
func Fn12854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12713(m, l0)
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
	Fn12859(m)
	a = m.M
	Fn12702(m, cZ+7873, ab, cZ+903)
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
	Fn12674(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	Fn12674(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	Fn12674(m, i)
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
	dV = m.G76
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.G75
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = Fn12738(m, bH, dY, dW)
	a = m.M
	if dZ == 0 {
		goto ae
	}
	bI = m.G1
	Fn12702(m, bI+7769, 210, bI+903)
	a = m.M
	bJ = b + 56
	bK = b + 48
	Fn12840(m, l1, bJ, b+52, bK)
	a = m.M
	d0 = m.Env.PyThreadState_Get(m)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12730(m, d0, d1, d2, d3)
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
	m.Env.PyErr_SetString(m, c6, c4+79133)
	a = m.M
	aw = aX
	ax = aB
	goto f
af:
	c7 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[102])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[103])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[104])))
	aG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[105])))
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
	a6 = Fn12705(m, aG)
	a = m.M
	if a6 == 0 {
		goto y
	}
	d = a6
	goto H
al:
	a7 = 0
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[106])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[107])))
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
	du = Fn12856(m, f, aI)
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
	dv = Fn12857(m, f, aI)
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
	dC = Fn12691(m, E, bg, bh, f)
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[108])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[109])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	F = m.Env.PyObject_VectorcallMethod(m, dM, b, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	Fn12674(m, x)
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
	Fn12830(m, l1, b+44, b+40, b+36)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bC = Fn12858(m, l0, dN, b+60)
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
	Fn12723(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
ae:
	d4 = m.G70
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = Fn12831(m, l1, d5)
	a = m.M
	if d6 == 0 {
		bL = 0
		A = 210
		B = bL
		C = bL
		goto a
	}
	bM = m.G1
	Fn12702(m, bM+7769, 210, bM+903)
	a = m.M
	Fn12840(m, l1, b+48, b+52, b+56)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[111])))
	ai = m.Env.PyObject_VectorcallMethod(m, d8, b, int32(-2147483647), ah)
	a = m.M
	Fn12674(m, ag)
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[112])))
	j = Fn12689(m, ea)
	a = m.M
	if j == 0 {
		cp = G
		goto C
	}
	eb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[113])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[114])))
	H = m.Env.PyObject_VectorcallMethod(m, eg, b, bV, aP)
	a = m.M
	Fn12674(m, aj)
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
	J = Fn12691(m, I, b0, b1, 0)
	a = m.M
	Fn12674(m, aS)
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
	b6 = Fn12858(m, l0, J, b+60)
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
func Fn13076(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, ce, d, cf, aD, cg, ch, ci, aE, aF, P, aa, aG, aH, aI, aJ int32
	var aK, aL, ab, cj, ck, cl, cm, ac, aM, ad, aN, cn, aO, ae, co, aP int32
	var cp, aQ, aR, aS, aT, aU, aV, aW, af, e, B, aX, aY, ag, cq, cr int32
	var v, Q, u, cs, ct, aZ, a0, cu, a1, a2, ah, C, cv, cw, ai, R int32
	var aj, ak, S, T, al, U, am, an, cx, cy, a3, a4, V, cz, W, a5 int32
	var a6, cA, a7, a8, cB, X, a9, cC, ba, cD, bb, cE, bc, bd, be, ao int32
	var bf, cF, cG, cH, bg, D, cI, bh, ap, cJ, bi, cK, bj, cL, cM, bk int32
	var E, bl, bm, bn, bo, cN, cO, bp, cP, cQ, cR, cS, aq, cT, cU, cV int32
	var cW, ar, cX, cY, bq, cZ, c0, i, as, c1, c2, f, c3, j, br, c4 int32
	var c5, c6, c7, F, c8, c9, da, db, k, dc, dd, at, bs, G, bt, de int32
	var df, dg, bu, bv, l, bw, dh, di, dj, dk, H, dl, dm, dn, do, n int32
	var dp, dq, au, bx, I, by, dr, ds, dt, bz, bA, o, bB, du, dv, dw int32
	var dx, J, dy, dz, dA, dB, p, dC, dD, av, bC, K, bD, dE, dF, dG int32
	var bE, bF, q, bG, dH, dI, dJ, dK, L, dL, dM, dN, dO, r, dP, dQ int32
	var aw, bH, N, bI, dR, dS, dT, bJ, bK, w, bL, dU, dV, x, dW, bM int32
	var bN, dX, dY, dZ, d0, d1, d2, Y, bO, bP, bQ, d3, d4, d5, d6, d7 int32
	var y, bR, d8, d9, ea, bS, bT, eb, ec, z, bU, ed, ee, ef, bV, bW int32
	var A, bX, eg, eh, ei, bY, bZ, ej, ek, el, g, h, b0, b1, s, t int32
	var b2, b3, b4, ax, ay, b5, b6, em, en, eo, az, aA, b7, b8, b, c int32
	var ep, b9, eq, er, aB, ca, Z, es, cb, cc, et, eu, ev, ew, ex, ey int32
	var cd, aC int32
	_, _, _, _, _ = cn, dc, dp, dC, dP
	O = 0
	ce = m.G0
	d = ce - 272
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = O
	cf = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[115])))
	if aD == O {
		goto z
	}
	if aD == l0 {
		aC = O
		goto l
	}
	cg = m.G1
	ch = m.G6
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetString(m, ci, cg+119011)
	a = m.M
	aC = -1
l:
	m.G0 = d + 272
	return aC
z:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aE {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE + 1
A:
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[115]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[116]))) = P
	aa = 0
	if P != 0 {
		goto B
	}
	b = aa
	c = 1
a:
	ep = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[115])))
	if b9 == 0 {
		goto C
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[116])))
	if b^1|base.B2i32(er == 0) != 0 {
		Z = b9
		goto D
	}
	aB = m.G1
	Fn13088(m, aB+18574, c, aB+811)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[115])))
	if ca == 0 {
		goto c
	}
	Z = ca
D:
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[115]))) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[115])))
	if ey != 0 {
		goto E
	}
	cd = -1
F:
	aC = cd
	goto l
B:
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
G:
	aH = m.G1
	aI = m.Env.PyImport_AddModuleRef(m, aH+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[117]))) = aI
	if aI == 0 {
		b = aa
		c = 1
		goto a
	}
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[118]))) = aK
	if aK == 0 {
		b = aa
		c = 1
		goto a
	}
	aL = 0
	ab = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	cl = m.Env.PyObject_SetAttrString(m, cj, ab+106005, ck)
	a = m.M
	if !(aL <= cl) {
		b = aL
		c = 1
		goto a
	}
	cm = m.G7
	ac = *(*int32)(unsafe.Add(a, uint32(cm)))
	if ac&-65536 == 51314688 {
		goto H
	}
	aM = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ac) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ac)>>(uint(aM)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad + 18579
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ad + 61814
	aN = d + 64
	cn = m.Env.PyOS_snprintf(m, aN, int32(200), ad+92658, d+aM)
	a = m.M
	aO = 1
	ae = 0
	co = m.Env.PyErr_WarnEx(m, ae, aN, aO)
	a = m.M
	if co < ae {
		b = ae
		c = aO
		goto a
	}
H:
	aP = 0
	cp = m.G1
	aQ = m.Env.PyTuple_New(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[119]))) = aQ
	if aQ == 0 {
		b = aP
		c = 1
		goto a
	}
	aR = 0
	aS = m.G1
	aT = m.Env.PyBytes_FromStringAndSize(m, aS+125401, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[120]))) = aT
	if aT == 0 {
		b = aR
		c = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, aV+125401, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[121]))) = aW
	if aW == 0 {
		b = aU
		c = 1
		goto a
	}
	af = 0
	e = m.Env.PyBytes_FromStringAndSize(m, af, int32(768))
	a = m.M
	if e == af {
		b = af
		c = 1
		goto a
	}
	B = e + 16
	aX = 0
	aY = aX
	ag = aX
I:
	cq = m.G1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+601200+ag))))
	v = aY
	Q = cr | 65280
	u = ag + 1
J:
	if Q&1 == 0 {
		goto K
	}
	cs = m.G1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+601200+u))))
	*(*uint8)(unsafe.Add(a, uint32(B+v))) = uint8(ct)
	aZ = 1
	S = v + aZ
	T = u + aZ
L:
	if 768 <= uint32(S) {
		goto M
	}
	if Q&512 == 0 {
		aY = S
		ag = T
		goto I
	}
	v = S
	Q = int32(uint32(Q) >> 1)
	u = T
	goto J
M:
	if T != 528 {
		goto N
	}
	al = 0
	U = al
	am = al
	an = al
O:
	cx = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+601056+U))))
	a3 = cy & 31
	a4 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, B+am, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = V
	if V == a4 {
		W = V
		goto m
	}
	if uint32(an) < 3 {
		W = V
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, d+64)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(d)+64))
	W = cz
m:
	if W != 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	b = 0
	c = 1
	goto a
K:
	a0 = u + 2
	cu = m.G1
	a1 = cu + 601200 + u
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	ah = a2 & 255
	C = int32(*(*uint8)(unsafe.Add(a, uint32(a1+1))))
	if a2 <= -1 {
		goto Q
	}
	ai = a0
	R = C
	aj = ah
o:
	ak = R + 3
	if ak == 0 {
		goto R
	}
	base.MemoryCopy(m, B+v, B+(v-(aj+R))+-3, ak)
R:
	S = ak + v
	T = ai
	goto L
Q:
	if !(base.I32_extend8_s(C) < 0) {
		ai = a0
		R = C & 31
		aj = C<<2&384 + ah
		goto o
	}
	cv = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+601200+u+2))))
	ai = u + 3
	R = cw
	aj = C<<7&16256 + ah
	goto o
N:
	em = m.G1
	en = m.G6
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+90949)
	a = m.M
	az = 0
	aA = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		b = az
		c = aA
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		b = az
		c = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = az
	c = aA
	goto a
S:
	cB = m.G1
	X = B + a7
	a9 = m.Env.PyBytes_FromStringAndSize(m, X, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[122]))) = a9
	if a9 == 0 {
		goto f
	}
	cC = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, X+69, int32(165))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[123]))) = ba
	if ba == 0 {
		goto f
	}
	cD = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, X+234, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[124]))) = bb
	if bb == 0 {
		goto f
	}
	cE = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, X+303, int32(165))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[125]))) = bc
	if bc == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ao = 108
T:
	bf = 1
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF+1012964+ao)))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		goto U
	}
	bg = ao + 4
	if bg != 260 {
		ao = bg
		goto T
	}
	D = 0
	cI = m.G1
	bh = m.Env.PyLong_FromLong(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[126]))) = bh
	if bh == D {
		b = D
		c = bf
		goto a
	}
	ap = 1
	cJ = m.G1
	bi = m.Env.PyLong_FromLong(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[127]))) = bi
	if bi == 0 {
		b = D
		c = ap
		goto a
	}
	cK = m.G1
	bj = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[128]))) = bj
	if bj == 0 {
		b = D
		c = ap
		goto a
	}
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL != 0 {
		goto d
	}
	cM = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	bk = 1
	E = m.Env.PyTuple_Pack(m, bk, d)
	a = m.M
	if E == 0 {
		goto V
	}
	bl = m.G1
	bm = Fn13077(m, 0, bl+887552, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[129]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		bp = bm
		goto W
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[129])))
	bp = cO
W:
	if bp != 0 {
		goto q
	}
V:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto q
	}
	b = 1
	c = bk
	goto a
P:
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA+1012964+U+108))) = W
	a7 = am + a3
	a8 = an + 1
	if a8 != 34 {
		U = U + 4
		am = a7
		an = a8
		goto O
	}
	goto S
f:
	ax = 0
	ay = 1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		b = ax
		c = ay
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		b = ax
		c = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = ax
	c = ay
	goto a
d:
	b4 = 1
	b = b4
	c = b4
	goto a
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		b = f
		c = s
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		b = f
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = f
	c = s
	goto a
b:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		b = f
		c = g
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		b = f
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = f
	c = g
	goto a
Y:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+56))
	el = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn13086(m, w, ej, ek, el)
	a = m.M
	b = f
	c = 112
	goto a
U:
	b = 0
	c = bf
	goto a
q:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ != 0 {
		goto d
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[130])))
	if cS == 0 {
		goto Z
	}
	aq = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[115])))
	cU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[131])))
	cV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[132])))
	cW = m.Env.PyObject_SetAttr(m, cT, cU, cV)
	a = m.M
	if cW < 0 {
		goto d
	}
Z:
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		goto d
	}
	cX = m.G1
	cY = m.Env.PyDict_GetItemString(m, ar, cX+18579)
	a = m.M
	if cY != 0 {
		goto aa
	}
	bq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[115])))
	c0 = m.Env.PyDict_SetItemString(m, ar, bq+18579, cZ)
	a = m.M
	if c0 < 0 {
		goto d
	}
aa:
	i = m.G1
	as = m.G9
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133]))) = as
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134]))) = as
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135]))) = as
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136]))) = i + 1013200
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137]))) = i + 1013192
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138]))) = i + 1013176
	c1 = Fn13078(m)
	a = m.M
	if c1 < 0 {
		goto d
	}
	c2 = Fn13079(m)
	a = m.M
	if c2 < 0 {
		goto d
	}
	f = 1
	c3 = Fn13080(m)
	a = m.M
	if !(0 <= c3) {
		b = f
		c = 1
		goto a
	}
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		b = f
		c = 4
		goto a
	}
	br = 4
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[139])))
	c6 = m.G5
	c7 = m.Env.PyDict_SetItem(m, j, c5, c6)
	a = m.M
	if c7 < 0 {
		g = br
		h = j
		goto b
	}
	F = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	c9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[141])))
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[116])))
	db = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[142])))
	k = Fn13081(m, F+887488, c8, c9, da, db)
	a = m.M
	if k == 0 {
		g = br
		h = j
		goto b
	}
	dc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	dd = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = at
	bs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bs {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bs + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = j
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	if G == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	bt = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[116])))
	df = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[140])))
	dg = m.Env.PyDict_SetItem(m, de, df, k)
	a = m.M
	if !(0 <= dg) {
		s = 4
		t = k
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = f
		c = 21
		goto a
	}
	bw = 21
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[139])))
	dj = m.G5
	dk = m.Env.PyDict_SetItem(m, l, di, dj)
	a = m.M
	if dk < 0 {
		s = bw
		t = l
		goto e
	}
	H = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	dm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[141])))
	dn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	do = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	n = Fn13081(m, H+887504, dl, dm, dn, do)
	a = m.M
	if n == 0 {
		s = bw
		t = l
		goto e
	}
	dp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = au
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bx {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bx + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	if I == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	by = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[116])))
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[144])))
	dt = m.Env.PyDict_SetItem(m, dr, ds, n)
	a = m.M
	if !(0 <= dt) {
		g = 21
		h = n
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = f
		c = 57
		goto a
	}
	bB = 57
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[139])))
	dw = m.G5
	dx = m.Env.PyDict_SetItem(m, o, dv, dw)
	a = m.M
	if dx < 0 {
		g = bB
		h = o
		goto b
	}
	J = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146])))
	dz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[141])))
	dA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[116])))
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[147])))
	p = Fn13081(m, J+887520, dy, dz, dA, dB)
	a = m.M
	if p == 0 {
		g = bB
		h = o
		goto b
	}
	dC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	dD = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = av
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bC + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = o
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	if K == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	bD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[116])))
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[146])))
	dG = m.Env.PyDict_SetItem(m, dE, dF, p)
	a = m.M
	if !(0 <= dG) {
		s = 57
		t = p
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = f
		c = 74
		goto a
	}
	bG = 74
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[139])))
	dJ = m.G5
	dK = m.Env.PyDict_SetItem(m, q, dI, dJ)
	a = m.M
	if dK < 0 {
		s = bG
		t = q
		goto e
	}
	L = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148])))
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[141])))
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[116])))
	dO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[149])))
	r = Fn13081(m, L+887536, dL, dM, dN, dO)
	a = m.M
	if r == 0 {
		s = bG
		t = q
		goto e
	}
	dP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	dQ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = aw
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = q
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	if N == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bI = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[116])))
	dS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[148])))
	dT = m.Env.PyDict_SetItem(m, dR, dS, r)
	a = m.M
	if !(0 <= dT) {
		g = 74
		h = r
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn13082(m, w, d+60, d+56, d+52)
	a = m.M
	bL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[151])))
	x = Fn13083(m, dV, d+64)
	a = m.M
	if x == 0 {
		goto v
	}
	dW = Fn13084(m, x)
	a = m.M
	if dW < 0 {
		goto v
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Fn13075(m, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Fn13075(m, dY)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn13075(m, dZ)
	a = m.M
af:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[144])))
	y = Fn13087(m, d7)
	a = m.M
	if y != 0 {
		goto ag
	}
	b = f
	c = 117
	goto a
v:
	Fn13075(m, x)
	a = m.M
	d0 = m.G3
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = Fn13085(m, w, d1)
	a = m.M
	if d2 == 0 {
		goto Y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)+88))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = bO
	if Y == bO {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn13086(m, w, d3, d4, d5)
	a = m.M
	goto af
ag:
	bR = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[116])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[141])))
	ea = m.Env.PyDict_SetItem(m, d8, d9, y)
	a = m.M
	if !(0 <= ea) {
		g = 117
		h = y
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto x
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[140])))
	z = Fn13087(m, ec)
	a = m.M
	if z == 0 {
		b = f
		c = 118
		goto a
	}
	bU = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[116])))
	ee = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[152])))
	ef = m.Env.PyDict_SetItem(m, ed, ee, z)
	a = m.M
	if !(0 <= ef) {
		g = 118
		h = z
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		goto d
	}
	bX = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[116])))
	eh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[153])))
	ei = m.Env.PyDict_SetItem(m, eg, eh, A)
	a = m.M
	if !(0 <= ei) {
		g = 1
		h = A
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	if bZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
C:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et != 0 {
		goto c
	}
	eu = m.G1
	ev = m.G3
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	m.Env.PyErr_SetString(m, ew, eu+18574)
	a = m.M
	goto c
E:
	cd = 0
	goto F
}
func Fn13240(m *base.Module, l0 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[154])))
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
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[154]))) = l0
	N = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[155]))) = N
	W = 0
	if N != 0 {
		goto A
	}
	b = W
	c = 1
a:
	ex = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[154])))
	if cd == 0 {
		goto B
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[155])))
	if b^1|base.B2i32(ez == 0) != 0 {
		V = cd
		goto C
	}
	av = m.G1
	Fn13246(m, av+20517, c, av+828)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[154])))
	if ce == 0 {
		goto c
	}
	V = ce
C:
	eA = m.G1
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[154]))) = 0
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
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[154])))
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
	m.Env.PyErr_SetString(m, cm, ck+119090)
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
	aC = m.Env.PyImport_AddModuleRef(m, aB+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[156]))) = aC
	if aC == 0 {
		b = W
		c = 1
		goto a
	}
	aD = m.G1
	aE = m.Env.PyImport_AddModuleRef(m, aD+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[157]))) = aE
	if aE == 0 {
		b = W
		c = 1
		goto a
	}
	aF = 0
	X = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[154])))
	co = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[156])))
	cp = m.Env.PyObject_SetAttrString(m, cn, X+106005, co)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z + 20522
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z + 61814
	aH = d + 48
	cr = m.Env.PyOS_snprintf(m, aH, int32(200), Z+92658, d+aG)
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
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[158]))) = aK
	if aK == 0 {
		b = aJ
		c = 1
		goto a
	}
	aL = 0
	aM = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, aM+125401, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[159]))) = aN
	if aN == 0 {
		b = aL
		c = 1
		goto a
	}
	aO = 0
	aP = m.G1
	aQ = m.Env.PyUnicode_FromStringAndSize(m, aP+125401, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[160]))) = aQ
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
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+608144+ac))))
	v = aS
	O = cv | 65280
	k = ac + 1
I:
	if O&1 == 0 {
		goto J
	}
	cw = m.G1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+608144+k))))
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
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+607936+S))))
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
	aV = cy + 608144 + k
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
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+608144+k+2))))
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
	m.Env.PyErr_SetString(m, ew, eu+90949)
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
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[161]))) = a3
	if a3 == 0 {
		goto d
	}
	cG = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, l+113, int32(214))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[162]))) = a4
	if a4 == 0 {
		goto d
	}
	cH = m.G1
	a5 = m.Env.PyBytes_FromStringAndSize(m, l+327, int32(86))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[163]))) = a5
	if a5 == 0 {
		goto d
	}
	cI = m.G1
	a6 = m.Env.PyBytes_FromStringAndSize(m, l+413, int32(94))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[164]))) = a6
	if a6 == 0 {
		goto d
	}
	cJ = m.G1
	a7 = m.Env.PyBytes_FromStringAndSize(m, l+507, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[165]))) = a7
	if a7 == 0 {
		goto d
	}
	cK = m.G1
	a8 = m.Env.PyBytes_FromStringAndSize(m, l+723, int32(177))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[166]))) = a8
	if a8 == 0 {
		goto d
	}
	cL = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, l+900, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[167]))) = a9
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM+1013828+ak)))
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
	am = cP + 1014176
	an = -152
T:
	cQ = m.G1
	eH = *(*float64)(unsafe.Add(a, uint32(cQ+608912+an+152)))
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
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[168]))) = bg
	if bg == i {
		b = i
		c = al
		goto a
	}
	n = 1
	cS = m.G1
	bh = m.Env.PyLong_FromLong(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[169]))) = bh
	if bh == 0 {
		b = i
		c = n
		goto a
	}
	cT = m.G1
	bi = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[170]))) = bi
	if bi == 0 {
		b = i
		c = n
		goto a
	}
	cU = m.G1
	bj = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[171]))) = bj
	if bj == 0 {
		b = i
		c = n
		goto a
	}
	cV = m.G1
	bk = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[172]))) = bk
	if bk == 0 {
		b = i
		c = n
		goto a
	}
	cW = m.G1
	bl = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[173]))) = bl
	if bl == 0 {
		b = i
		c = n
		goto a
	}
	cX = m.G1
	bm = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[174]))) = bm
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
	bp = Fn13241(m, 0, bo+889552, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[175]))) = bp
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[175])))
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
	*(*int32)(unsafe.Add(a, uint32(cE+1013828+S+112))) = U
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[176])))
	if c4 == 0 {
		goto X
	}
	ao = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[177])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[178])))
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
	da = m.Env.PyDict_GetItemString(m, ap, c9+20522)
	a = m.M
	if da != 0 {
		goto Y
	}
	bt = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[154])))
	dc = m.Env.PyDict_SetItemString(m, ap, bt+20522, db)
	a = m.M
	if dc < 0 {
		goto e
	}
Y:
	j = m.G1
	aq = m.G9
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179]))) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180]))) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181]))) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182]))) = j + 1014136
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183]))) = j + 1014084
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184]))) = j + 1014056
	dd = Fn13242(m)
	a = m.M
	if dd < 0 {
		goto e
	}
	de = Fn13243(m)
	a = m.M
	if de < 0 {
		goto e
	}
	w = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dk
	e = 1
	x = Fn13244(m, d+48)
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
	dl = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[155])))
	dm = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[191])))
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
	do = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[155])))
	dp = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[192])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[155])))
	ds = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[193])))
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
	du = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[155])))
	dv = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[194])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[185])))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195])))
	dz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	dA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
	o = Fn13245(m, F+889440, dx, dy, dz, dA)
	a = m.M
	if o == 0 {
		b = e
		c = 40
		goto a
	}
	dB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	bG = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[155])))
	dD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[185])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[186])))
	dG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[195])))
	dH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	dI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[197])))
	p = Fn13245(m, G+889456, dF, dG, dH, dI)
	a = m.M
	if p == 0 {
		b = e
		c = 46
		goto a
	}
	dJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	bJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[155])))
	dL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[186])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[187])))
	dO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
	dP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[155])))
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[198])))
	q = Fn13245(m, H+889472, dN, dO, dP, dQ)
	a = m.M
	if q == 0 {
		b = e
		c = 75
		goto a
	}
	dR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	bM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[155])))
	dT = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[187])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[188])))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[195])))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
	r = Fn13245(m, I+889488, dV, dW, dX, dY)
	a = m.M
	if r == 0 {
		b = e
		c = 99
		goto a
	}
	dZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	bP = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[155])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[188])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[200])))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[195])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[155])))
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[201])))
	s = Fn13245(m, J+889504, d3, d4, d5, d6)
	a = m.M
	if s == 0 {
		b = e
		c = 109
		goto a
	}
	d7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bS = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[155])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[200])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[189])))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[195])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[202])))
	t = Fn13245(m, K+889520, eb, ec, ed, ee)
	a = m.M
	if t == 0 {
		b = e
		c = 125
		goto a
	}
	ef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	bV = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[155])))
	eh = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[189])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[190])))
	ek = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[195])))
	el = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[203])))
	u = Fn13245(m, L+889536, ej, ek, el, em)
	a = m.M
	if u == 0 {
		b = e
		c = 145
		goto a
	}
	en = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	bY = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[155])))
	ep = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[190])))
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
	er = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[155])))
	es = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[204])))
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
	m.Env.PyErr_SetString(m, eE, eC+20517)
	a = m.M
	goto c
D:
	ch = 0
	goto E
}
func Fn13595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	dY = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[206])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 50240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 30796
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, N+124823, b)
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
	Fn13461(m, cK+50090, 80, cK+2597)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 50240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 30796
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, Z+124823, b+32)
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
	aH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[207])))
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
	Fn13461(m, cy+50090, 81, cy+2597)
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
	cT = Fn13583(m, l3, av, b+72, b+64, l2, L, cS+50240, aB)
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
	cO = Fn13583(m, l3, av, b+72, b+64, l2, L, cN+50240, ay)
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
	aK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[208])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[209])))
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
	E = Fn13451(m, D, aY, aZ)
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
	dc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[210])))
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[211])))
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
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[212])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[213])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[214])))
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
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[215])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[216])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[217])))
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
	Fn13461(m, bY+50090, I, bY+2597)
	a = m.M
	Fn13593(m, Q, b+92, b+88, b+84)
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
	Fn13485(m, dU, z, A, k)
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
	bg = Fn13464(m, ao)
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
	dC = m.Env.Py_EnterRecursiveCall(m, dB+19531)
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
	m.Env.PyErr_SetString(m, dG, dE+56327)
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
	dK = m.Env.Py_EnterRecursiveCall(m, dJ+19531)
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
	m.Env.PyErr_SetString(m, dO, dM+56327)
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
func Fn13596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	dY = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[206])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 90848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 30796
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, N+124823, b)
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
	Fn13461(m, cK+90698, 85, cK+2597)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 90848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 30796
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, Z+124823, b+32)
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
	aH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[207])))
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
	Fn13461(m, cy+90698, 86, cy+2597)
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
	cT = Fn13583(m, l3, av, b+72, b+64, l2, L, cS+90848, aB)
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
	cO = Fn13583(m, l3, av, b+72, b+64, l2, L, cN+90848, ay)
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
	aK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[208])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[209])))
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
	E = Fn13451(m, D, aY, aZ)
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
	dc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[210])))
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[211])))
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
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[212])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[213])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[218])))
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
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[215])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[216])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[217])))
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
	Fn13461(m, bY+90698, I, bY+2597)
	a = m.M
	Fn13593(m, Q, b+92, b+88, b+84)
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
	Fn13485(m, dU, z, A, k)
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
	bg = Fn13464(m, ao)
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
	dC = m.Env.Py_EnterRecursiveCall(m, dB+19531)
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
	m.Env.PyErr_SetString(m, dG, dE+56327)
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
	dK = m.Env.Py_EnterRecursiveCall(m, dJ+19531)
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
	m.Env.PyErr_SetString(m, dO, dM+56327)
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
