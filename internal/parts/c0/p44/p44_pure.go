//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p43"
	"unsafe"
)

func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 90386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 98896
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, an+98279, b+32)
	a = m.M
a:
	cX = m.G1
	Fn393(m, cX+90069, 4059, cX+1936)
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
	Fn393(m, cQ+90069, aD, cQ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 20833
	dd = m.G4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, bb+98539, b)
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
	c1 = Fn529(m, l3, l1+l2<<2, b+96, aM, b+108, l2, aK, c0+90386, aM)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 90386
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 98896
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, ak+98279, b+64)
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
	do = Fn557(m, x, dn, b+124, b+112, b+116, aQ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE + 20833
	dy = m.G4
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, bE+98539, b+16)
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
	dJ = Fn557(m, y, dI, b+120, b+112, b+116, aU)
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
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, jr, b, d9, cK, cL, ea, cM, eb, cN, ec, cO, js, jt, ed, ju int32
	var bi, ee, bj, jv, cP, jw, bk, ef, cQ, cR, eg, cS, eh, jx, bl, ei int32
	var aB, jy, ej, ek, jz, jA, jB, e, g, jC, cT, cU, jD, cV, el, jE int32
	var jF, bm, em, en, eo, w, c, ep, d, jG, jH, jI, eq, jJ, jK, cW int32
	var x, bn, er, R, S, es, et, eu, ev, ew, ex, ey, ez, cX, eA, jL int32
	var jM, jN, eB, jO, jP, cY, y, jQ, jR, jS, eC, eD, jT, eE, eF, jU int32
	var jV, jW, eG, jX, eH, eI, jY, jZ, j0, j1, j, T, aC, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, j2, cZ, j3, aD, eS, eT, j4, j5, j6, eU int32
	var i, eV, aE, h, j7, j8, j9, eW, c0, eX, eY, eZ, e0, ka, kb, kc int32
	var kd, e1, aF, ke, kf, kg, kh, e2, e3, ki, C, e4, e5, e6, D, e7 int32
	var kj, kk, e8, c1, e9, fa, fb, kl, km, kn, ko, kp, kq, kr, ks, aG int32
	var E, k, fc, fd, fe, ff, kt, ku, fg, fh, fi, kv, bo, c2, fj, z int32
	var fk, bp, fl, fm, kw, kx, fn, ky, kz, f, fo, fp, kA, c3, kB, aH int32
	var fq, fr, kC, kD, kE, fs, r, kF, kG, c4, c5, ft, fu, fv, fw, aI int32
	var U, fx, fy, kH, fz, fA, fB, fC, n, fD, fE, kI, c6, kJ, aJ, fF int32
	var fG, kK, kL, kM, fH, s, kN, kO, c7, c8, fI, fJ, fK, fL, aK, V int32
	var fM, fN, kP, fO, fP, fQ, fR, W, fS, kQ, kR, fT, c9, kS, fU, fV int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, fW, fX, k1, o, fY, fZ, f0, f1 int32
	var k2, k3, da, k4, k5, f2, k6, f3, k7, k8, k9, la, F, f4, f5, f6 int32
	var A, db, lb, dc, bq, f7, f8, dd, br, X, B, f9, lc, ld, ga, le int32
	var gb, lf, G, gc, gd, ge, gf, lg, de, lh, aL, gg, gh, li, lj, lk int32
	var gi, t, ll, lm, df, dg, gj, gk, gl, gm, aM, Y, gn, gp, ln, gq int32
	var gr, gs, gt, bs, lo, gu, lp, dh, lq, aN, gv, gw, lr, ls, lt, gx int32
	var p, gy, aO, lu, lv, di, dj, gz, gA, gB, gC, Z, aP, gD, gE, aa int32
	var gF, gG, gH, gI, gJ, gK, gL, bt, dk, gM, gN, gO, gP, gQ, gR, dl int32
	var bu, gS, gT, gU, ab, H, gV, lw, lx, ly, dm, gW, gX, lz, lA, u int32
	var gY, ac, lB, lC, dn, do, gZ, g0, g1, g2, g3, aQ, dp, g4, g5, g6 int32
	var g7, g8, g9, ha, aR, aS, aT, aU, aV, aW, dq, hb, hc, aX, dr, lD int32
	var bv, ds, hd, l, he, lE, dt, lF, bw, hf, hg, lG, lH, lI, hh, hi int32
	var hj, lJ, du, lK, aY, hk, hl, lL, lM, lN, hm, v, lO, lP, dv, dw int32
	var hn, ho, hp, hq, aZ, ad, hr, hs, ae, ht, hu, hv, hw, a0, dx, af int32
	var a1, hx, hy, hz, a2, a3, hA, hB, I, lQ, lR, bx, dy, hC, hD, hE int32
	var hF, hG, ag, hH, a4, ah, hI, hJ, hK, hL, hM, hN, dz, hO, dA, dB int32
	var hP, hQ, lS, lT, dC, dD, hR, hS, hT, hU, a5, ai, hV, hW, by, hX int32
	var hY, hZ, h0, dE, h1, h2, h3, h4, h5, h6, h7, h8, lU, lV, aj, dF int32
	var h9, ia, ib, lW, lX, lY, lZ, l4, l5, l6, l7, ic, id, l8, ak, a6 int32
	var ie, ig, ih, ii, bz, bA, bB, bC, bD, bE, bF, ij, ik, il, im, in int32
	var io, ip, dG, dH, dI, dJ, dK, dL, dM, dN, iq, a7, bG, bH, bI, dO int32
	var dP, dQ, ir, is, it, iu, iv, iw, ix, iy, iz, bJ, dR, dS, dT, dU int32
	var dV, dW, bK, dX, dY, iA, iB, bL, bM, bN, bO, bP, bQ, bR, bS, iC int32
	var iD, a8, a9, ba, bb, bc, bd, be, al, am, J, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, iE, iF, iG, iH, dZ, d0, d1, d2, d3, d4, d5, d6, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, iI, iJ, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, iK, iL, iM, an, ao, ap, aq, cm, ar, as int32
	var at, au, av, aw, ax, ay, cn, az, bf, co, cp, d7, cq, cr, aA, cs int32
	var ct, iN, iO, iP, iQ, iR, iS, iT, d8, cu, cv, cw, cx, cy, cz, cA int32
	var cB, iU, iV, K, q, L, N, O, P, Q, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, cC, i6, i7, cD, i8, i9, cE, ja, jb, jc, cF, l9 int32
	var ma, mb, cG, jd, je, cH, jf, jg, cI, jh, ji, jj, bg, bh int32
	var mc, md, me, mf, jk, jl, jm, mg, mh, jn, jo, mi, mj, mk, jp, jq int64
	var ml, mm, mn float64
	_, _, _ = jy, jB, mb
	cJ = 0
	jr = m.G0
	b = jr - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	d9 = m.G1
	mc = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = md
	if l3 == cJ {
		goto aa
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cK < 0 {
		goto s
	}
	if cK == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 51257
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB + 24710
	jy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bC
	}
	ej = aB + 5792
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej
	if l2 < 2 {
		goto bE
	}
	ek = 3
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek
	jz = m.G10
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_Format(m, jA, aB+98279, b)
	a = m.M
g:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cH == 0 {
		goto t
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jf {
		goto t
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jg
	if jg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
t:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cI == 0 {
		goto u
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jh {
		goto u
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ji
	if ji != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
u:
	jj = m.G1
	Fn393(m, jj+51246, 5807, jj+1936)
	a = m.M
	bg = 0
	bh = b
h:
	m.G0 = bh + 112
	return bg
s:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cG == 0 {
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jd {
		goto g
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = je
	if je != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF + 51257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cF + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cF + 24710
	l9 = m.G10
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_Format(m, ma, cF+98279, b+32)
	a = m.M
	goto s
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT
	cU = Fn399(m, jC, g, cT)
	a = m.M
	if cU != 0 {
		goto bG
	}
	bG = cT
	bH = 0
	bI = 5837
v:
	an = bG
	ao = bH
	ap = bI
	aq = 0
c:
	cm = 0
	ar = an
	as = cm
	at = ao
	au = ap
	av = aq
	aw = cm
	ax = cm
	ay = cm
d:
	cn = ar
	az = 0
	bf = b
	co = as
	cp = at
	d7 = au
	cq = av
	cr = aw
	aA = ax
	cs = ay
af:
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+108))
	if ct == 0 {
		goto w
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iN {
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iO
	if iO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iP {
		goto x
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iQ
	if iQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if az == 0 {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iR {
		goto y
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iS
	if iS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	iT = m.G1
	Fn393(m, iT+51246, d7, iT+1936)
	a = m.M
	d8 = 0
	if cn == d8 {
		K = d8
		q = bf
		L = co
		N = cp
		O = cq
		P = cr
		Q = cs
		goto z
	}
	cu = d8
	cv = cn
	cw = bf
	cx = co
	cy = cp
	cz = cq
	cA = cr
	cB = cs
bH:
	iU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iU {
		K = cu
		q = cw
		L = cx
		N = cy
		O = cz
		P = cA
		Q = cB
		goto z
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iV
	if iV != 0 {
		K = cu
		q = cw
		L = cx
		N = cy
		O = cz
		P = cA
		Q = cB
		goto z
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	K = cu
	q = cw
	L = cx
	N = cy
	O = cz
	P = cA
	Q = cB
z:
	if N == 0 {
		goto A
	}
	iW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iW {
		goto A
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iX
	if iX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	if O == 0 {
		goto B
	}
	iY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iY {
		goto B
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iZ
	if iZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i0 {
		goto C
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i1
	if i1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if Q == 0 {
		goto D
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i2 {
		goto D
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i3
	if i3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if L == 0 {
		goto E
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i4 {
		goto E
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i5
	if i5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	cC = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if cC == 0 {
		goto F
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i6 {
		goto F
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i7
	if i7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if cD == 0 {
		goto G
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < i8 {
		goto G
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = i9
	if i9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
G:
	cE = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if cE == 0 {
		bg = K
		bh = q
		goto h
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ja {
		bg = K
		bh = q
		goto h
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jb
	if jb != 0 {
		bg = K
		bh = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	bg = K
	bh = q
	goto h
aa:
	switch l2 + -2 {
	case 0:
		cQ = cJ
		goto ag
	case 1:
		goto bI
	default:
		goto bB
	}
ab:
	cO = 0
	js = m.G1
	jt = Fn529(m, l3, l1+l2<<2, b+80, cO, b+64, l2, cK, js+51257, cO)
	a = m.M
	if jt < cO {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ed != 0 {
		bj = ed
		goto bJ
	}
	ju = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[13])))
	ee = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ee {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ee + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = bi
bJ:
	if 1 < uint32(l2) {
		e = bj
		goto b
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if jv == 0 {
		jc = l2
		goto ae
	}
	cP = l2 + 1
	if cP == 2 {
		e = bj
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b+64+cP<<2)))
	if jw == 0 {
		jc = cP
		goto ae
	}
	e = bj
	goto b
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ec {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ec + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cN
	goto ab
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eb {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eb + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	goto ac
bA:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ea {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ea + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	goto ad
ag:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eg {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eg + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eh + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	if cQ != 0 {
		e = cQ
		goto b
	}
	jx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[13])))
	ei = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ei {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ei + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	e = bl
	goto b
bI:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ef {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ef + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	cQ = bk
	goto ag
bC:
	ej = aB + 6863
	goto bD
bE:
	ek = 2
	goto bF
ah:
	an = iL
	ao = iK
	ap = en
	aq = iM
	goto c
i:
	cn = cc
	az = cd
	bf = ce
	co = cf
	cp = cg
	d7 = ck
	cq = ch
	cr = ci
	aA = cj
	cs = cl
	goto af
ai:
	iI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iI {
		cc = b1
		cd = b2
		ce = b3
		cf = b4
		cg = b5
		ch = b7
		ci = b8
		cj = b9
		ck = ca
		cl = cb
		goto i
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iJ
	if iJ != 0 {
		cc = b1
		cd = b2
		ce = b3
		cf = b4
		cg = b5
		ch = b7
		ci = b8
		cj = b9
		ck = ca
		cl = cb
		goto i
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	cc = b1
	cd = b2
	ce = b3
	cf = b4
	cg = b5
	ch = b7
	ci = b8
	cj = b9
	ck = ca
	cl = cb
	goto i
aj:
	if d1 == 0 {
		cc = d
		cd = dZ
		ce = b
		cf = d0
		cg = c
		ch = d2
		ci = d3
		cj = d4
		ck = d5
		cl = d6
		goto i
	}
	b1 = d
	b2 = dZ
	b3 = b
	b4 = d0
	b5 = c
	b6 = d1
	b7 = d2
	b8 = d3
	b9 = d4
	ca = d5
	cb = d6
	goto ai
j:
	iE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iE {
		goto ak
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iF
	if iF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ak:
	if J == 0 {
		goto H
	}
	iG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iG {
		goto H
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iH
	if iH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	dZ = bW
	d0 = bT
	d1 = bU
	d2 = bV
	d3 = bX
	d4 = bY
	d5 = bZ
	d6 = b0
	goto aj
k:
	al = 0
	if a8 == al {
		dZ = al
		d0 = a9
		d1 = ba
		d2 = bb
		d3 = bc
		d4 = al
		d5 = bd
		d6 = be
		goto aj
	}
	am = a8
	J = al
	bT = a9
	bU = ba
	bV = bb
	bW = al
	bX = bc
	bY = al
	bZ = bd
	b0 = be
	goto j
al:
	iC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iC {
		a8 = bL
		a9 = bN
		ba = bO
		bb = bP
		bc = bQ
		bd = bR
		be = bS
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iD
	if iD != 0 {
		a8 = bL
		a9 = bN
		ba = bO
		bb = bP
		bc = bQ
		bd = bR
		be = bS
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	a8 = bL
	a9 = bN
	ba = bO
	bb = bP
	bc = bQ
	bd = bR
	be = bS
	goto k
am:
	iA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iA {
		goto an
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iB
	if iB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
an:
	if dS == 0 {
		a8 = dR
		a9 = dT
		ba = dU
		bb = dV
		bc = dW
		bd = dX
		be = dY
		goto k
	}
	bL = dR
	bM = dS
	bN = dT
	bO = dU
	bP = dV
	bQ = dW
	bR = dX
	bS = dY
	goto al
ao:
	bJ = 0
	dR = iv
	dS = iw
	dT = bJ
	dU = ix
	dV = bJ
	dW = bJ
	bK = iy
	dX = iz
	dY = bJ
	goto am
ap:
	iv = ir
	iw = 0
	ix = is
	iy = it
	iz = iu
	goto ao
I:
	ir = 0
	is = dO
	it = dP
	iu = dQ
	goto ap
bG:
	jD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[14])))
	el = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < el {
		bm = cV
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = el + 1
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[14])))
	bm = jF
bS:
	em = 0
	en = 5840
	eo = Fn603(m, bm, e)
	a = m.M
	if eo < em {
		iK = bm
		iL = cU
		iM = em
		goto ah
	}
	w = b + 84
	c = bm
	ep = eo
	d = cU
bT:
	if ep == 0 {
		goto aq
	}
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jH = m.G36
	if jG != jH {
		goto bU
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if jI&2 != 0 {
		goto bV
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		x = d
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eq + 1
	x = d
ar:
	bn = 0
	er = 5840
	R = Fn631(m, e, c, bn)
	a = m.M
	if R == bn {
		dO = bn
		dP = x
		dQ = er
		goto I
	}
	S = m.Env.PyNumber_Lshift(m, x, R)
	a = m.M
	if S != 0 {
		goto bW
	}
	iv = 0
	iw = R
	ix = bn
	iy = x
	iz = er
	goto ao
as:
	a7 = 0
	cn = d
	az = a7
	bf = b
	co = a7
	cp = c
	d7 = 5841
	cq = cX
	cr = a7
	aA = a7
	cs = a7
	goto af
at:
	bG = d
	bH = c
	bI = 5842
	goto v
J:
	iq = 0
	am = dG
	J = dH
	bT = dI
	bU = dJ
	bV = dK
	bW = iq
	bX = dL
	bY = iq
	bZ = dM
	b0 = dN
	goto j
au:
	dG = ij
	dH = ik
	dI = il
	dJ = 0
	dK = im
	dL = in
	dM = io
	dN = ip
	goto J
l:
	bF = 0
	ij = bC
	ik = bF
	il = bF
	im = bD
	in = bF
	io = bE
	ip = bF
	goto au
m:
	bB = 0
	dG = i
	dH = bB
	dI = bB
	dJ = l
	dK = bz
	dL = bB
	dM = bA
	dN = bB
	goto J
bX:
	bz = aE
	bA = 5843
	goto m
n:
	he = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[15])))
	dt = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[16])))
	lF = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, lE, dt, lF)
	a = m.M
	if bw == 0 {
		goto bY
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hf {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
b0:
	hj = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[15])))
	du = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[17])))
	lK = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lJ, du, lK)
	a = m.M
	if aY == 0 {
		goto b1
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hk {
		v = aY
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hk + 1
	v = aY
av:
	lO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = m.G43
	if lO == lP {
		goto b2
	}
	aZ = v
	ad = 0
	hr = w
	hs = -2147483646
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = Fn404(m, aZ, hr, hs)
	a = m.M
	if ad == 0 {
		goto K
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ht {
		goto K
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hu
	if hu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
K:
	hv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hv {
		goto aw
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hw
	if hw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aw:
	a0 = 5843
	dx = 0
	if ae == dx {
		bz = dx
		bA = a0
		goto m
	}
	af = Fn595(m, g, ae, 0)
	a = m.M
	if af != 0 {
		goto b4
	}
	a1 = 0
	am = i
	J = a1
	bT = a1
	bU = l
	bV = dx
	bW = a1
	bX = a1
	bY = ae
	bZ = a0
	b0 = a1
	goto j
ax:
	if 1073741823 < ds {
		l = bv
		goto n
	}
	hd = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hd
	if hd != 0 {
		l = bv
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = bv
	goto n
o:
	if aX != 0 {
		goto b5
	}
	dr = 0
	ij = i
	ik = h
	il = dr
	im = aE
	in = dr
	io = eV
	ip = dr
	goto au
ay:
	dO = 0
	dP = hc
	dQ = 5847
	goto I
az:
	an = d
	ao = c
	ap = 5847
	aq = hb
	goto c
L:
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if e4 == -1 {
		hc = C
		goto ay
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto aA
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e6
	if e6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	D = m.Env.PyLong_FromSsize_t(m, e4*-10)
	a = m.M
	if D == 0 {
		goto aB
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kj = m.G36
	kk = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[18])))
	if e7 != kj {
		goto b6
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c1&1 == 0 {
		goto b7
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e9 {
		E = e
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e9 + 1
	E = e
aC:
	k = m.Env.PyNumber_FloorDivide(m, D, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto b8
	}
	ir = E
	is = 0
	it = D
	iu = 5847
	goto ap
b9:
	ki = m.Env.PyLong_FromLong(m, aF<<1)
	a = m.M
	aX = ki
	goto o
aD:
	kg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kh = m.G17
	if kg != kh {
		goto ca
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		C = g
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e2 + 1
	C = g
	goto L
aE:
	eR = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[15])))
	cZ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[19])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cZ, j3)
	a = m.M
	if aD == 0 {
		goto cb
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eS {
		i = aD
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eS + 1
	i = aD
aF:
	eV = 5842
	aE = 0
	h = Fn577(m, g, d, aE)
	a = m.M
	if h == aE {
		bC = i
		bD = aE
		bE = eV
		goto l
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j8 = m.G36
	j9 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[20])))
	if j7 != j8 {
		goto aG
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c0&1 == 0 {
		goto cc
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if eX <= 1073741823 {
		goto cd
	}
	l = h
	goto n
aq:
	cX = 0
	eA = Fn680(m, c, e)
	a = m.M
	if eA < cX {
		goto as
	}
	if eA == 0 {
		goto aD
	}
	jL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jM = m.G36
	if jL != jM {
		goto ce
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if jN&2 != 0 {
		goto cf
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		y = d
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
	y = d
aH:
	jQ = m.G5
	if c == jQ {
		goto cg
	}
	jR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jS = m.G36
	if jR != jS {
		goto M
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eC) {
		goto ch
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eD) {
		goto aI
	}
	jT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eE = jT * (1 - eD&3)
	if eE != 0 {
		goto ci
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eF {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eF + 1
	j = c
a:
	if j != 0 {
		goto cj
	}
	bC = y
	bD = 0
	bE = 5841
	goto l
aJ:
	if cW == 0 {
		bG = d
		bH = c
		bI = en
		goto v
	}
	x = cW
	goto ar
bU:
	jK = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	cW = jK
	goto aJ
bV:
	jJ = Fn601(m, d)
	a = m.M
	cW = jJ
	goto aJ
bW:
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	eu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eu {
		goto aL
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ev
	if ev != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	ew = 0
	ex = Fn579(m, S, g)
	a = m.M
	if !(ew <= ex) {
		bC = S
		bD = ew
		bE = 5840
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	if ex != 0 {
		goto aE
	}
	goto aq
aN:
	if cY == 0 {
		goto as
	}
	y = cY
	goto aH
ce:
	jP = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	cY = jP
	goto aN
cf:
	jO = Fn601(m, d)
	a = m.M
	cY = jO
	goto aN
cg:
	j0 = m.G5
	j1 = m.Env.PyNumber_Subtract(m, j0, e)
	a = m.M
	j = j1
	goto a
M:
	jZ = Fn426(m, c, e, 0)
	a = m.M
	j = jZ
	goto a
aI:
	jX = m.G36
	eH = *(*int32)(unsafe.Add(a, uint32(jX)+48))
	if eH == 0 {
		goto M
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto M
	}
	jY = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	j = jY
	goto a
ch:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if jW&1 == 0 {
		goto aI
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eG + 1
	j = c
	goto a
ci:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jV = m.Env.PyLong_FromSsize_t(m, jU*(1-eC&3)-eE)
	a = m.M
	j = jV
	goto a
cj:
	T = m.Env.PyNumber_Rshift(m, y, j)
	a = m.M
	if T == 0 {
		aC = 0
		bL = y
		bM = j
		bN = aC
		bO = aC
		bP = aC
		bQ = aC
		bR = 5841
		bS = aC
		goto al
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aP
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	eN = 0
	eO = Fn579(m, T, g)
	a = m.M
	if !(eN <= eO) {
		dO = eN
		dP = T
		dQ = 5841
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	if eO == 0 {
		goto aD
	}
	goto aE
cb:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto ck
	}
	j4 = m.G11
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, eT, j5)
	a = m.M
	if j6 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eU = Fn415(m, cZ)
	a = m.M
	if eU == 0 {
		goto at
	}
	i = eU
	goto aF
aG:
	kf = m.Env.PyNumber_Lshift(m, h, eW)
	a = m.M
	aX = kf
	goto o
cc:
	eZ = c0 & 2
	e0 = int32(uint32(c0) >> 3)
	if e0 == 1 {
		goto cl
	}
	if e0 != 2 {
		goto cm
	}
	me = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	mf = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	jk = me<<30 | mf
	if eZ != 0 {
		goto cn
	}
	jl = jk
co:
	jm = jl
cp:
	ke = m.Env.PyLong_FromLongLong(m, jm<<1)
	a = m.M
	aX = ke
	goto o
cd:
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	bv = h
	ds = eY
	goto ax
cl:
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eZ != 0 {
		goto cq
	}
	aF = e1
cr:
	if aF < 0 {
		goto aG
	}
	if uint32(aF) < 1073741824 {
		goto b9
	}
	jm = base.I64_extend_i32_u(aF)
	goto cp
cm:
	ka = m.G36
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+44))
	kd = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, h, eW)
	a = m.M
	aX = kd
	goto o
cn:
	jl = 0 - jk
	goto co
cq:
	aF = 0 - e1
	goto cr
ca:
	e3 = m.Env.PyObject_Str(m, g)
	a = m.M
	if e3 != 0 {
		C = e3
		goto L
	}
	hb = cX
	goto az
aB:
	bG = d
	bH = c
	bI = 5847
	goto v
p:
	if aG == 0 {
		hc = D
		goto ay
	}
	E = aG
	goto aC
b6:
	kq = m.G35
	if e7 != kq {
		goto cs
	}
	ml = *(*float64)(unsafe.Add(a, uint32(e)+8))
	kr = m.Env.PyFloat_FromDouble(m, base.F64_mul(ml, float64(3)))
	a = m.M
	aG = kr
	goto p
b7:
	if c1&-8 != 8 {
		goto ct
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c1&2 != 0 {
		goto cu
	}
	fb = fa
cv:
	kl = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(fb)*3)
	a = m.M
	aG = kl
	goto p
ct:
	km = m.G36
	kn = *(*int32)(unsafe.Add(a, uint32(km)+48))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+8))
	kp = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, e8, e)
	a = m.M
	aG = kp
	goto p
cu:
	fb = 0 - fa
	goto cv
cs:
	ks = m.Env.PyNumber_Multiply(m, e8, e)
	a = m.M
	aG = ks
	goto p
b8:
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		goto aR
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aR:
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto aS
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ff
	if ff != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	kt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ku = m.G36
	if kt != ku {
		goto cw
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)))
	if fg <= 1073741823 {
		goto cx
	}
	z = k
N:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fk
	bp = m.Env.PyNumber_Negative(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bp != 0 {
		goto cy
	}
	bC = z
	bD = fk
	bE = 5847
	goto l
aT:
	if 1073741823 < c2 {
		z = bo
		goto N
	}
	fj = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fj
	if fj != 0 {
		z = bo
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = bo
	goto N
cw:
	fi = m.Env.PyNumber_Long(m, k)
	a = m.M
	if fi == 0 {
		goto aB
	}
	kv = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = fi
	c2 = kv
	goto aT
cx:
	fh = fg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fh
	bo = k
	c2 = fh
	goto aT
cy:
	fl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fl {
		goto aU
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fm
	if fm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	kw = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kx = m.G36
	if kw == kx {
		f = bp
		goto cz
	}
	fn = 0
	ky = Fn712(m, b+108)
	a = m.M
	if ky < fn {
		hb = fn
		goto az
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = kz
cz:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fo
	fp = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[15])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[17])))
	kB = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, kA, c3, kB)
	a = m.M
	if aH == fo {
		goto cA
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fq {
		r = aH
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fq + 1
	r = aH
aV:
	kF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kG = m.G43
	if kF == kG {
		goto cB
	}
	aI = r
	U = 0
	fx = -2147483646
	fy = w
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	kH = Fn404(m, aI, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kH
	if U == 0 {
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fz {
		goto O
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fA
	if fA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	fB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fB {
		goto aW
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fC
	if fC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto P
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fD
	fE = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[15])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[19])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, kI, c6, kJ)
	a = m.M
	if aJ == fD {
		goto cD
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fF {
		s = aJ
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fF + 1
	s = aJ
aX:
	kN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kO = m.G43
	if kN == kO {
		goto cE
	}
	aK = s
	V = 0
	fM = -2147483646
	fN = w
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	kP = Fn404(m, aK, fN, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kP
	if V == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fO {
		goto Q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	if fP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	fQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fQ {
		goto aY
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fR
	if fR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aY:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kQ = m.G36
	kR = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[20])))
	if fS != kQ {
		goto cG
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c9&1 == 0 {
		goto cH
	}
	kS = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = kS
e:
	fY = 5850
	if o != 0 {
		goto cI
	}
	fZ = 0
	ar = d
	as = fZ
	at = c
	au = fY
	av = f
	aw = n
	ax = fZ
	ay = W
	goto d
P:
	an = d
	ao = c
	ap = 5848
	aq = f
	goto c
cA:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto cJ
	}
	kC = m.G11
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, fr, kD)
	a = m.M
	if kE == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fs = Fn415(m, c3)
	a = m.M
	if fs == 0 {
		goto P
	}
	r = fs
	goto aV
cB:
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ft {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ft + 1
cK:
	fu = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fu {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fu + 1
cL:
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fv {
		goto aZ
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	if fw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	aI = c4
	U = c5
	fx = 3
	fy = b + 80
	goto cC
R:
	dq = 0
	ar = d
	as = dq
	at = c
	au = 5849
	av = f
	aw = n
	ax = dq
	ay = dq
	goto d
cD:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cM
	}
	kK = m.G11
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_GivenExceptionMatches(m, fG, kL)
	a = m.M
	if kM == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fH = Fn415(m, c6)
	a = m.M
	if fH == 0 {
		goto R
	}
	s = fH
	goto aX
cE:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fI {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fI + 1
cN:
	fJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fJ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fJ + 1
cO:
	fK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fK {
		goto a0
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fL
	if fL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	aK = c7
	V = c8
	fM = 3
	fN = b + 80
	goto cF
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fU != 0 {
		goto cQ
	}
	fX = fW
cR:
	k1 = m.Env.PyLong_FromLong(m, fX+-1)
	a = m.M
	o = k1
	goto e
cG:
	kY = m.G35
	if fS != kY {
		goto cS
	}
	mm = *(*float64)(unsafe.Add(a, uint32(f)+8))
	kZ = m.Env.PyFloat_FromDouble(m, base.F64_add(mm, float64(-1)))
	a = m.M
	o = kZ
	goto e
cH:
	fU = c9 & 2
	fV = int32(uint32(c9) >> 3)
	if fV == 1 {
		goto cP
	}
	if fV != 2 {
		goto cT
	}
	mg = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	mh = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	jn = mg<<30 | mh
	if fU != 0 {
		goto cU
	}
	jo = jn
cV:
	kT = m.Env.PyLong_FromLongLong(m, jo+-1)
	a = m.M
	o = kT
	goto e
cT:
	kU = m.G36
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	kX = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, f, fT)
	a = m.M
	o = kX
	goto e
cU:
	jo = 0 - jn
	goto cV
cS:
	k0 = m.Env.PyNumber_Subtract(m, f, fT)
	a = m.M
	o = k0
	goto e
cQ:
	fX = 0 - fW
	goto cR
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	f0 = m.G1
	mi = *(*int64)(unsafe.Add(a, uint32(f0)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mi
	f1 = b + 80 | 4
	k2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[21])))
	k3 = m.G53
	da = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	if k2 != da {
		goto cW
	}
	f2 = 24
cX:
	k6 = m.G53
	f3 = *(*int32)(unsafe.Add(a, uint32(k6+f2)))
	if f3 == 0 {
		goto a1
	}
	k7 = m.G53
	k8 = m.T0[f3].(func(*base.Module, int32, int32, int32, int32) int32)(m, k7, f1, -2147483645, 0)
	a = m.M
	F = k8
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto a2
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	if f5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a2:
	f6 = 0
	if F == f6 {
		goto a3
	}
	A = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if A == 0 {
		goto a3
	}
	db = 5850
	lb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(lb)+112))
	if dc != 0 {
		goto cZ
	}
	bq = 0
	aR = bq
	aS = bq
	aT = bq
	aU = bq
	aV = db
	aW = W
q:
	dR = aR
	dS = aS
	dT = aT
	dU = aU
	dV = f
	dW = n
	bK = A
	dX = aV
	dY = aW
	goto am
a1:
	k9 = m.G53
	la = m.Env.PyObject_VectorcallDict(m, k9, f1, int32(-2147483645), int32(0))
	a = m.M
	F = la
	goto cY
cW:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+85)))
	if k4&8 == 0 {
		goto a1
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(da)+28))
	f2 = k5
	goto cX
a3:
	ar = d
	as = f6
	at = c
	au = fY
	av = f
	aw = n
	ax = 0
	ay = W
	goto d
cZ:
	f7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f7 {
		goto a4
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f8
	if f8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a4:
	dd = m.T0[dc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	if dd != 0 {
		goto c0
	}
	ab = 0
	H = W
c1:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto a5
	}
	lw = m.G22
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = Fn445(m, gV, lx)
	a = m.M
	if ly != 0 {
		goto c2
	}
	dm = 0
	aR = dm
	aS = dm
	aT = ab
	aU = dm
	aV = db
	aW = H
	goto q
c0:
	br = dd
	X = 0
	B = W
c3:
	f9 = m.G5
	if br == f9 {
		G = f9
		goto S
	}
	lc = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ld = m.G36
	if lc == ld {
		G = br
		goto S
	}
	ga = 0
	le = Fn712(m, b+108)
	a = m.M
	if ga <= le {
		goto c4
	}
	gb = 0
	aR = gb
	aS = gb
	aT = X
	aU = ga
	aV = db
	aW = B
	goto q
a6:
	aR = gS
	aS = 0
	aT = G
	aU = gT
	aV = gU
	aW = B
	goto q
r:
	gS = 0
	gT = bu
	gU = 5851
	goto a6
c5:
	bu = 0
	goto r
S:
	if X == 0 {
		goto T
	}
	gc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gc {
		goto T
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gd
	if gd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ge
	gf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[15])))
	de = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[19])))
	lh = *(*int32)(unsafe.Add(a, uint32(de)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, lg, de, lh)
	a = m.M
	if aL == ge {
		goto c6
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gg {
		t = aL
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gg + 1
	t = aL
a7:
	ll = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lm = m.G43
	if ll == lm {
		goto c7
	}
	aM = t
	Y = 0
	gn = -2147483646
	gp = w
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	ln = Fn404(m, aM, gp, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ln
	if Y == 0 {
		goto U
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gq {
		goto U
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gr
	if gr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	gs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gs {
		goto a8
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gt
	if gt != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a8:
	bs = 0
	lo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if lo == bs {
		bu = bs
		goto r
	}
	gu = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[15])))
	dh = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[19])))
	lq = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, lp, dh, lq)
	a = m.M
	if aN == 0 {
		goto c9
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gv {
		p = aN
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gv + 1
	p = aN
a9:
	gy = 0
	aO = Fn577(m, n, B, gy)
	a = m.M
	if aO != 0 {
		goto da
	}
	aR = 0
	aS = p
	aT = G
	aU = gy
	aV = 5851
	aW = B
	goto q
c4:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = lf
	goto S
V:
	goto c5
c6:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto db
	}
	li = m.G11
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, gh, lj)
	a = m.M
	if lk == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	gi = Fn415(m, de)
	a = m.M
	if gi == 0 {
		goto V
	}
	t = gi
	goto a7
c7:
	df = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gj {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gj + 1
dc:
	gk = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gk {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gk + 1
dd:
	gl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gl {
		goto ba
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gm
	if gm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	aM = df
	Y = dg
	gn = 3
	gp = b + 80
	goto c8
c9:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto de
	}
	lr = m.G11
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_GivenExceptionMatches(m, gw, ls)
	a = m.M
	if lt == 0 {
		bu = bs
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	gx = Fn415(m, dh)
	a = m.M
	if gx == 0 {
		bu = bs
		goto r
	}
	p = gx
	goto a9
da:
	lu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lv = m.G43
	if lu == lv {
		goto df
	}
	Z = 0
	aP = p
	gD = -2147483646
	gE = w
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = Fn404(m, aP, gE, gD)
	a = m.M
	if Z == 0 {
		goto W
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gF {
		goto W
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gG
	if gG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	gH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bb:
	gJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gJ {
		goto bc
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gK
	if gK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bc:
	if aa == 0 {
		goto V
	}
	gL = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dk = Fn399(m, bt, aa, gL)
	a = m.M
	if dk != 0 {
		goto dh
	}
	gS = gL
	gT = aa
	gU = 5851
	goto a6
df:
	di = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gz {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gz + 1
di:
	gA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gA {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gA + 1
dj:
	gB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gB {
		goto bd
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gC
	if gC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	Z = dj
	aP = di
	gD = 3
	gE = b + 80
	goto dg
dh:
	gM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gM {
		goto be
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gN
	if gN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
be:
	gO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gO {
		goto bf
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gP
	if gP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bg:
	dl = m.T0[dc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	if dl == 0 {
		ab = G
		H = dk
		goto c1
	}
	br = dl
	X = G
	B = dk
	goto c3
a5:
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gW {
		goto bh
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gX
	if gX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bh:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[19])))
	u = Fn387(m, lA)
	a = m.M
	if u != 0 {
		goto dk
	}
	ar = d
	as = ab
	at = c
	au = 5853
	av = f
	aw = n
	ax = 0
	ay = H
	goto d
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
dk:
	gY = 0
	ac = Fn577(m, H, d, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	if ac == 0 {
		b1 = d
		b2 = 0
		b3 = b
		b4 = ab
		b5 = c
		b6 = u
		b7 = f
		b8 = n
		b9 = gY
		ca = 5853
		cb = H
		goto ai
	}
	lB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lC = m.G43
	if lB == lC {
		goto dl
	}
	g3 = -2147483646
	aQ = u
	dp = 0
	g4 = w
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	g5 = Fn404(m, aQ, g4, g3)
	a = m.M
	Fn373(m, dp)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g6 {
		goto bi
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g7
	if g7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	if g5 != 0 {
		cu = g5
		cv = d
		cw = b
		cx = ab
		cy = c
		cz = f
		cA = n
		cB = H
		goto bH
	}
	ar = d
	as = ab
	at = c
	au = 5853
	av = f
	aw = n
	ax = g8
	ay = H
	goto d
dl:
	dn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	do = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gZ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = gZ + 1
dn:
	g0 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < g0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = g0 + 1
do:
	g1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g1 {
		goto bk
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g2
	if g2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bk:
	g3 = 3
	aQ = dn
	dp = do
	g4 = b + 80
	goto dm
b5:
	lD = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = aX
	ds = lD
	goto ax
X:
	goto bX
bY:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto bl
	}
	lG = m.G11
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, hg, lH)
	a = m.M
	if lI != 0 {
		goto dp
	}
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hh
	bz = hh
	bA = 5843
	goto m
bl:
	hi = Fn415(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hi
	if hi == 0 {
		goto X
	}
	goto b0
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
b1:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto dq
	}
	lL = m.G11
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_GivenExceptionMatches(m, hl, lM)
	a = m.M
	if lN == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	hm = Fn415(m, du)
	a = m.M
	if hm == 0 {
		goto X
	}
	v = hm
	goto av
b2:
	dv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hn {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hn + 1
dr:
	ho = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ho {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = ho + 1
ds:
	hp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hp {
		goto bm
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hq
	if hq != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bm:
	aZ = dv
	ad = dw
	hr = b + 80
	hs = 3
	goto b3
b4:
	hx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hx {
		goto bn
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hy
	if hy != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bn:
	hz = 0
	a2 = Fn577(m, g, af, hz)
	a = m.M
	if a2 == 0 {
		a3 = 0
		am = i
		J = a3
		bT = a3
		bU = l
		bV = hz
		bW = af
		bX = a3
		bY = a3
		bZ = a0
		b0 = a3
		goto j
	}
	hA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hA {
		goto bo
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hB
	if hB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lR = m.G43
	if lQ == lR {
		goto dt
	}
	hG = -2147483646
	ag = 0
	hH = w
	a4 = I
du:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = Fn404(m, a4, hH, hG)
	a = m.M
	if ag == 0 {
		goto Y
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hI {
		goto Y
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hJ
	if hJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Y:
	hK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hK {
		goto bp
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hL
	if hL != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	hM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hM {
		goto bq
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hN
	if hN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	if ah == dz {
		bz = dz
		bA = a0
		goto m
	}
	hO = 0
	dA = Fn595(m, g, ah, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	if dA != 0 {
		goto dv
	}
	dB = 0
	dG = i
	dH = ah
	dI = dB
	dJ = l
	dK = hO
	dL = dB
	dM = a0
	dN = dB
	goto J
dt:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hC {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hC + 1
dw:
	hD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hD + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	hE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hE {
		goto br
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hF
	if hF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
br:
	hG = 3
	ag = dy
	hH = b + 80
	a4 = bx
	goto du
dv:
	hP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hP {
		goto bs
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hQ
	if hQ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bs:
	lS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lT = m.G43
	if lS == lT {
		goto dy
	}
	a5 = i
	ai = 0
	hV = -2147483646
	hW = w
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	by = Fn404(m, a5, hW, hV)
	a = m.M
	if ai == 0 {
		goto Z
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hX {
		goto Z
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hY
	if hY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	hZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hZ {
		goto bt
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h0
	if h0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bt:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h1 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < h1 {
		goto bu
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = h2
	if h2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h3 {
		goto bv
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h4
	if h4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bv:
	h5 = 0
	if by != 0 {
		goto dA
	}
	an = d
	ao = c
	ap = 5842
	aq = h5
	goto c
dy:
	dC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hR + 1
dB:
	hS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hS {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hS + 1
dC:
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hT {
		goto bw
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hU
	if hU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bw:
	a5 = dC
	ai = dD
	hV = 3
	hW = b + 80
	goto dz
dA:
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h6 {
		goto bx
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h7
	if h7 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bx:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lU = m.G36
	lV = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[20])))
	if h8 != lU {
		goto dD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dF&1 == 0 {
		goto dE
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h9 {
		a6 = aj
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = h9 + 1
	a6 = aj
by:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ie {
		goto bz
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ig
	if ig != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bz:
	ih = 0
	ii = Fn603(m, a6, e)
	a = m.M
	if ii < ih {
		iK = a6
		iL = by
		iM = ih
		goto ah
	}
	c = a6
	ep = ii
	d = by
	goto bT
f:
	if ak != 0 {
		a6 = ak
		goto by
	}
	an = by
	ao = c
	ap = 5844
	aq = h5
	goto c
dF:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ia != 0 {
		goto dG
	}
	id = ic
dH:
	l8 = m.Env.PyLong_FromLong(m, id+1)
	a = m.M
	ak = l8
	goto f
dD:
	l5 = m.G35
	if h8 != l5 {
		goto dI
	}
	mn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l6 = m.Env.PyFloat_FromDouble(m, base.F64_add(mn, float64(1)))
	a = m.M
	ak = l6
	goto f
dE:
	ia = dF & 2
	ib = int32(uint32(dF) >> 3)
	if ib == 1 {
		goto dF
	}
	if ib != 2 {
		goto dJ
	}
	mj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	jp = mj<<30 | mk
	if ia != 0 {
		goto dK
	}
	jq = jp
dL:
	lW = m.Env.PyLong_FromLongLong(m, jq+1)
	a = m.M
	ak = lW
	goto f
dJ:
	lX = m.G36
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	ak = l4
	goto f
dK:
	jq = 0 - jp
	goto dL
dI:
	l7 = m.Env.PyNumber_InPlaceAdd(m, c, aj)
	a = m.M
	ak = l7
	goto f
dG:
	id = 0 - ic
	goto dH
}
func Fn5089(m *base.Module, l0 int32) int32 {
	a := m.M
	var gm, n, gn, bU, gp, gq, gr, bV, bW, aV, bd, bX, bY, bZ, b0, b1 int32
	var b2, be, gs, gt, gu, gv, bf, b3, bg, b4, gw, b5, bh, gx, b6, gy int32
	var b7, b8, b9, ca, cb, cc, cd, bi, s, ao, ce, cf, bj, gz, gA, ah int32
	var aW, V, gB, gC, cg, ch, gD, ci, cj, bk, ap, gE, gF, bl, aX, bm int32
	var bn, aY, aZ, bo, a0, bp, bq, gG, gH, ck, cl, a1, gI, a2, cm, cn int32
	var gJ, co, cp, gK, x, cq, gL, cr, gM, cs, gN, ct, gO, cu, gP, cv int32
	var gQ, cw, gR, cx, gS, cy, gT, cz, gU, cA, cB, cC, br, cD, cE, gV int32
	var gW, gX, cF, gY, cG, cH, gZ, aq, ar, cI, cJ, cK, cL, cM, g0, cN int32
	var g1, g2, g3, cO, as, cP, cQ, cR, cS, g4, g5, cT, g6, g7, bs, g8 int32
	var cU, cV, cW, cX, cY, g9, ha, hb, bt, hc, hd, he, hf, bu, hg, hh int32
	var cZ, hi, hj, hk, hl, hm, hn, ho, hp, ai, hq, hr, aj, c0, hs, ht int32
	var hu, c1, c2, c3, hv, bv, c4, hw, W, c5, hx, c6, ak, c7, hy, hz int32
	var hA, c8, c9, da, db, bw, hB, bx, hC, hD, X, dc, hE, dd, al, de int32
	var hF, hG, hH, df, dg, dh, di, by, hI, bz, hJ, hK, Y, dj, hL, dk int32
	var am, dl, hM, hN, hO, dm, dn, do, dp, bA, hP, at, hQ, hR, Z, dq int32
	var hS, dr, an, ds, hT, hU, hV, dt, du, dv, dw, bB, hW, hX, hY, hZ int32
	var h0, h1, S, h2, dx, h3, dy, h4, h5, aa, dz, dA, p, dB, dC, dD int32
	var dE, a3, o, dF, dG, q, dH, dI, dJ, dK, dL, h6, dM, l, h7, h8 int32
	var dN, dO, h9, ia, dP, dQ, dR, ib, ic, dS, id, ie, dT, dU, dV, ig int32
	var ih, dW, ii, ij, dX, dY, dZ, ik, il, d0, im, in, d1, d2, d3, io int32
	var ip, d4, iq, ir, d5, d6, d7, is, it, d8, iu, iv, ab, iw, d9, ix int32
	var iy, iz, ea, eb, ec, ed, ee, ef, eg, eh, ei, a4, iA, ej, iB, iC int32
	var b, y, ek, bC, el, iD, iE, iF, em, en, iG, iH, iI, au, iJ, iK int32
	var iL, iM, E, iN, av, iO, iP, iQ, eo, iR, iS, ep, eq, er, bD, F int32
	var es, iT, iU, iV, aw, et, iW, iX, iY, iZ, G, i0, ax, i1, i2, i3 int32
	var eu, i4, i5, ev, ew, ex, ey, z, ez, bE, eA, i6, i7, i8, eB, eC int32
	var i9, ja, jb, ay, jc, jd, je, jf, H, jg, az, jh, ji, jj, eD, jk int32
	var jl, eE, eF, eG, bF, I, eH, jm, jn, jo, aA, eI, jp, jq, jr, js int32
	var J, jt, aB, ju, jv, jw, eJ, jx, jy, eK, eL, eM, eN, K, eO, eP int32
	var eQ, jz, jA, jB, aC, jC, jD, jE, jF, L, jG, aD, jH, jI, jJ, eR int32
	var jK, jL, eS, eT, eU, bG, N, eV, jM, jN, jO, aE, jP, jQ, jR, jS int32
	var O, jT, aF, jU, jV, jW, eW, jX, jY, eX, eY, eZ, e0, r, e1, aG int32
	var e2, jZ, j0, j1, e3, e4, j2, j3, j4, e5, e6, j5, j6, j7, e7, j8 int32
	var j9, ka, aH, kb, kc, kd, ke, P, kf, aI, kg, kh, ki, e8, kj, kk int32
	var e9, fa, fb, bH, Q, fc, kl, km, kn, aJ, fd, ko, kp, kq, kr, R int32
	var ks, aK, kt, ku, kv, fe, kw, kx, ff, fg, fh, fi, A, fj, bI, fk int32
	var ky, kz, kA, bJ, fl, kB, kC, kD, aL, kE, kF, kG, kH, ac, kI, aM int32
	var fm, kJ, kK, ad, fn, fo, kL, kM, kN, fp, kO, kP, fq, fr, fs, ft int32
	var fu, kQ, kR, kS, ae, kT, fv, fw, kU, kV, kW, fx, fy, fz, fA, fB int32
	var B, fC, bK, fD, kX, kY, kZ, fE, fF, k0, k1, k2, bL, aN, k3, k4 int32
	var k5, k6, T, k7, aO, fG, fH, k8, k9, la, fI, fJ, C, fK, bM, fL int32
	var lb, lc, ld, fM, fN, le, lf, lg, fO, aP, lh, li, lj, lk, U, ll int32
	var aQ, fP, fQ, lm, ln, lo, fR, fS, D, fT, bN, fU, lp, lq, lr, fV int32
	var fW, ls, lt, lu, fX, fY, lv, lw, lx, fZ, f0, a5, a6, f1, t, u int32
	var v, w, aR, a7, a8, a9, ba, f2, f3, c, d, e, f, f4, f5, aS int32
	var aT, aU, g, h, i, f6, f7, af, ag, bb, f8, f9, ga, bO, bP, gb int32
	var gc, ly, lz, lA, bQ, bR, gd, ge, gf, gg, j, k, lB, gh, lC, lD int32
	var bS, gi, bc, lE, gj, gk, lF, lG, lH, lI, lJ, lK, gl, bT int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, iw, iN, i0, jg, jt, jG, jT, kf, ks, kI, kT, k7, ll
	gm = m.G0
	n = gm - 256
	m.G0 = n
	gn = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[22])))
	if bU == 0 {
		goto an
	}
	if bU != l0 {
		goto ao
	}
	bT = 0
w:
	m.G0 = n + 256
	return bT
an:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV + 1
ap:
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[22]))) = l0
	aV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[23]))) = aV
	bd = 0
	if aV != 0 {
		goto aq
	}
	j = bd
	k = 1
a:
	lB = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[22])))
	if gh == 0 {
		goto ar
	}
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[23])))
	if j^1|base.B2i32(lD == 0) != 0 {
		bc = gh
		goto as
	}
	bS = m.G1
	Fn5106(m, bS+16511, k, bS+883)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[22])))
	if gi == 0 {
		goto g
	}
	bc = gi
as:
	lE = m.G1
	*(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[22]))) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gj {
		goto g
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gk
	if gk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
g:
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[22])))
	if lK != 0 {
		goto at
	}
	gl = -1
au:
	bT = gl
	goto w
ao:
	gp = m.G1
	gq = m.G6
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetString(m, gr, gp+93543)
	a = m.M
	bT = -1
	goto w
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bX + 1
av:
	bY = m.G1
	bZ = m.Env.PyImport_AddModuleRef(m, bY+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[24]))) = bZ
	if bZ == 0 {
		j = bd
		k = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[25]))) = b1
	if b1 == 0 {
		j = bd
		k = 1
		goto a
	}
	b2 = 0
	be = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[22])))
	gt = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	gu = m.Env.PyObject_SetAttrString(m, gs, be+83040, gt)
	a = m.M
	if !(b2 <= gu) {
		j = b2
		k = 1
		goto a
	}
	gv = m.G7
	bf = *(*int32)(unsafe.Add(a, uint32(gv)))
	if bf&-65536 == 51314688 {
		goto aw
	}
	b3 = 16
	*(*int32)(unsafe.Add(a, uint32(n+32))) = int32(uint32(bf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(n+36))) = int32(uint32(bf)>>(uint(b3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 64424509443
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bg + 16516
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bg + 50801
	b4 = n + 48
	gw = m.Env.PyOS_snprintf(m, b4, int32(200), bg+74492, n+b3)
	a = m.M
	b5 = 1
	bh = 0
	gx = m.Env.PyErr_WarnEx(m, bh, b4, b5)
	a = m.M
	if gx < bh {
		j = bh
		k = b5
		goto a
	}
aw:
	b6 = 0
	gy = m.G1
	b7 = m.Env.PyTuple_New(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[26]))) = b7
	if b7 == 0 {
		j = b6
		k = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+98896, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[27]))) = ca
	if ca == 0 {
		j = b8
		k = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+98896, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[28]))) = cd
	if cd == 0 {
		j = cb
		k = 1
		goto a
	}
	bi = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bi, int32(3068))
	a = m.M
	if s == bi {
		j = bi
		k = 1
		goto a
	}
	ao = s + 16
	ce = 0
	cf = ce
	bj = ce
ax:
	gz = m.G1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+378000+bj))))
	ah = cf
	aW = gA | 65280
	V = bj + 1
ay:
	if aW&1 == 0 {
		goto az
	}
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+378000+V))))
	*(*uint8)(unsafe.Add(a, uint32(ao+ah))) = uint8(gC)
	cg = 1
	aY = ah + cg
	aZ = V + cg
aA:
	if 3068 <= uint32(aY) {
		goto aB
	}
	if aW&512 == 0 {
		cf = aY
		bj = aZ
		goto ax
	}
	ah = aY
	aW = int32(uint32(aW) >> 1)
	V = aZ
	goto ay
aB:
	if aZ != 2049 {
		goto aC
	}
	bo = 0
	a0 = bo
	bp = bo
	bq = bo
aD:
	gG = m.G1
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+377472+a0))))
	ck = gH & 1023
	cl = 0
	a1 = m.Env.PyUnicode_DecodeUTF8(m, ao+bp, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = a1
	if a1 == cl {
		a2 = a1
		goto x
	}
	if uint32(bq) < 31 {
		a2 = a1
		goto x
	}
	m.Env.PyUnicode_InternInPlace(m, n+48)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(n)+48))
	a2 = gI
x:
	if a2 != 0 {
		goto aE
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	j = 0
	k = 1
	goto a
az:
	ch = V + 2
	gD = m.G1
	ci = gD + 378000 + V
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bk = cj & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aF
	}
	bl = ch
	aX = ap
	bm = bk
z:
	bn = aX + 3
	if bn == 0 {
		goto aG
	}
	base.MemoryCopy(m, ao+ah, ao+(ah-(bm+aX))+-3, bn)
aG:
	aY = bn + ah
	aZ = bl
	goto aA
aF:
	if !(base.I32_extend8_s(ap) < 0) {
		bl = ch
		aX = ap & 31
		bm = ap<<2&384 + bk
		goto z
	}
	gE = m.G1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+378000+V+2))))
	bl = V + 3
	aX = gF
	bm = ap<<7&16256 + bk
	goto z
A:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = gf
	k = gg
	goto a
aC:
	ly = m.G1
	lz = m.G6
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.Env.PyErr_SetString(m, lA, ly+73750)
	a = m.M
	bQ = 0
	bR = 1
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		j = bQ
		k = bR
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		j = bQ
		k = bR
		goto a
	}
	gf = bQ
	gg = bR
	goto A
aH:
	gK = m.G1
	x = ao + co
	cq = m.Env.PyBytes_FromStringAndSize(m, x, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[29]))) = cq
	if cq == 0 {
		goto e
	}
	gL = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, x+70, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[30]))) = cr
	if cr == 0 {
		goto e
	}
	gM = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, x+84, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[31]))) = cs
	if cs == 0 {
		goto e
	}
	gN = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, x+129, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[32]))) = ct
	if ct == 0 {
		goto e
	}
	gO = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, x+148, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[33]))) = cu
	if cu == 0 {
		goto e
	}
	gP = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, x+160, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[34]))) = cv
	if cv == 0 {
		goto e
	}
	gQ = m.G1
	cw = m.Env.PyBytes_FromStringAndSize(m, x+182, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[35]))) = cw
	if cw == 0 {
		goto e
	}
	gR = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, x+271, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[36]))) = cx
	if cx == 0 {
		goto e
	}
	gS = m.G1
	cy = m.Env.PyBytes_FromStringAndSize(m, x+315, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[37]))) = cy
	if cy == 0 {
		goto e
	}
	gT = m.G1
	cz = m.Env.PyBytes_FromStringAndSize(m, x+357, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[38]))) = cz
	if cz == 0 {
		goto e
	}
	gU = m.G1
	cA = m.Env.PyBytes_FromStringAndSize(m, x+523, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[39]))) = cA
	if cA == 0 {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	br = 148
aI:
	cD = 0
	cE = 1
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV+813124+br)))
	gX = m.Env.PyObject_Hash(m, gW)
	a = m.M
	if gX == -1 {
		j = cD
		k = cE
		goto a
	}
	cF = br + 4
	if cF != 716 {
		br = cF
		goto aI
	}
	gY = m.G1
	cG = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[40]))) = cG
	if cG == 0 {
		j = cD
		k = cE
		goto a
	}
	cH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if cH == 0 {
		goto h
	}
	gZ = m.G1
	aq = m.Env.PyUnicode_FromStringAndSize(m, gZ+89535, int32(9))
	a = m.M
	if aq == 0 {
		goto h
	}
	ar = m.Env.PyObject_GetItem(m, cH, aq)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	if ar == 0 {
		goto h
	}
	cK = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if cK == -1 {
		goto h
	}
	g0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[41]))) = cK
aJ:
	g3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(n))) = g3
	cO = 1
	as = m.Env.PyTuple_Pack(m, cO, n)
	a = m.M
	if as == 0 {
		goto aK
	}
	cP = m.G1
	cQ = Fn5090(m, 0, cP+695232, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[42]))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cR {
		cT = cQ
		goto aL
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cS
	if cS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[42])))
	cT = g5
aL:
	if cT != 0 {
		goto E
	}
aK:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto E
	}
	j = 1
	k = cO
	goto a
aE:
	gJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(gJ+813124+a0+148))) = a2
	co = bp + ck
	cp = bq + 1
	if cp != 131 {
		a0 = a0 + 4
		bp = co
		bq = cp
		goto aD
	}
	goto aH
e:
	bO = 0
	bP = 1
	gb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gb {
		j = bO
		k = bP
		goto a
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gc
	if gc == 0 {
		gf = bO
		gg = bP
		goto A
	}
	j = bO
	k = bP
	goto a
h:
	cN = 1
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[41]))) = cN
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto aJ
	}
	j = 1
	k = cN
	goto a
E:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 != 0 {
		goto d
	}
	bs = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[42])))
	cU = 0
	cV = Fn5090(m, g8, bs+695320, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[43]))) = cV
	if cV == cU {
		goto aN
	}
	cW = m.G1
	cX = 0
	cY = Fn5090(m, cX, cW+695340, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[44]))) = cY
	if cY != 0 {
		goto aO
	}
aN:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		goto d
	}
aO:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[45])))
	if hb == 0 {
		goto aP
	}
	bt = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[22])))
	hd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[46])))
	he = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[47])))
	hf = m.Env.PyObject_SetAttr(m, hc, hd, he)
	a = m.M
	if hf < 0 {
		goto d
	}
aP:
	bu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bu == 0 {
		goto d
	}
	hg = m.G1
	hh = m.Env.PyDict_GetItemString(m, bu, hg+16516)
	a = m.M
	if hh != 0 {
		goto aQ
	}
	cZ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[22])))
	hj = m.Env.PyDict_SetItemString(m, bu, cZ+16516, hi)
	a = m.M
	if hj < 0 {
		goto d
	}
aQ:
	hk = Fn5091(m)
	a = m.M
	if hk < 0 {
		goto d
	}
	hl = Fn5092(m)
	a = m.M
	if hl < 0 {
		goto d
	}
	hm = Fn5093(m)
	a = m.M
	if hm < 0 {
		goto d
	}
	hn = Fn5094(m)
	a = m.M
	if hn < 0 {
		goto d
	}
	ho = Fn5095(m)
	a = m.M
	if ho < 0 {
		goto d
	}
	hp = Fn5096(m)
	a = m.M
	if hp < 0 {
		goto d
	}
	ai = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[48])))
	aj = Fn5097(m, hr, ai, ai, ai, ai)
	a = m.M
	if aj == ai {
		goto d
	}
	c0 = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[23])))
	ht = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[48])))
	hu = m.Env.PyDict_SetItem(m, hs, ht, aj)
	a = m.M
	if 0 <= hu {
		goto aR
	}
	t = aj
	u = 1
	v = 0
	w = ai
f:
	aR = t
	a7 = u
	a8 = v
	a9 = w
	ba = 0
F:
	f2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f2 {
		goto G
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f3
	if f3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	if a9 == 0 {
		aS = a7
		aT = a8
		aU = ba
		goto j
	}
	c = a7
	d = a8
	e = a9
	f = ba
b:
	f4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f4 {
		aS = c
		aT = d
		aU = f
		goto j
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f5
	if f5 != 0 {
		aS = c
		aT = d
		aU = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aS = c
	aT = d
	aU = f
j:
	if aT == 0 {
		af = aS
		ag = aU
		goto k
	}
	g = aS
	h = aT
	i = aU
c:
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f6 {
		af = g
		ag = i
		goto k
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f7
	if f7 != 0 {
		af = g
		ag = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	af = g
	ag = i
k:
	bb = 1
	if ag == 0 {
		j = bb
		k = af
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f8 {
		j = bb
		k = af
		goto a
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		j = bb
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	j = bb
	k = af
	goto a
d:
	ga = 1
	j = ga
	k = ga
	goto a
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	c3 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hv
	bv = 0
	c4 = 1
	hw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[50])))
	W = Fn5097(m, hw, n+48, c4, bv, bv)
	a = m.M
	if W == 0 {
		j = c4
		k = 3
		goto a
	}
	c5 = 3
	hx = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[49])))
	ak = Fn5098(m, W, c6)
	a = m.M
	if ak == 0 {
		dH = W
		dI = c5
		dJ = bv
		goto I
	}
	c7 = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[23])))
	hA = m.Env.PyDict_SetItem(m, hz, c6, ak)
	a = m.M
	if hA < c7 {
		t = W
		u = c5
		v = c7
		w = ak
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto J
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c9
	if c9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	da = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	bw = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hB
	bx = 1
	hC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[52])))
	hD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[53])))
	X = Fn5097(m, hC, n+48, bx, hD, bx)
	a = m.M
	if X != 0 {
		goto aS
	}
	j = bx
	k = 5
	goto a
i:
	f1 = 0
	t = a5
	u = a6
	v = f1
	w = f1
	goto f
aT:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[54])))
	h6 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[55])))
	dM = 0
	l = Fn5102(m, q, o, dL, dL, h6, dM)
	a = m.M
	if l == dM {
		t = p
		u = a3
		v = o
		w = q
		goto f
	}
	if o == p {
		goto aU
	}
	h7 = m.G1
	h8 = m.Env.PyDict_SetItemString(m, l, h7+83216, p)
	a = m.M
	if h8 < 0 {
		aR = p
		a7 = a3
		a8 = o
		a9 = q
		ba = l
		goto F
	}
aU:
	dN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dN {
		goto L
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dO
	if dO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	h9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ia = m.G9
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[56])))
	dR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[57])))
	if h9 != ia {
		goto aV
	}
	ib = m.Env.PyDict_SetItem(m, l, dR, dQ)
	a = m.M
	dS = ib
aW:
	if 0 <= dS {
		goto aX
	}
	c = 18
	d = o
	e = q
	f = l
	goto b
I:
	t = dH
	u = dI
	v = dJ
	w = 0
	goto f
aS:
	dc = 5
	hE = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[51])))
	al = Fn5098(m, X, dd)
	a = m.M
	if al == 0 {
		a5 = X
		a6 = dc
		goto i
	}
	de = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[23])))
	hH = m.Env.PyDict_SetItem(m, hG, dd, al)
	a = m.M
	if hH < de {
		t = X
		u = dc
		v = de
		w = al
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto M
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dg
	if dg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	dh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dh {
		goto N
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = di
	if di != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	by = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hI
	bz = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[52])))
	hK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[53])))
	Y = Fn5097(m, hJ, n+48, bz, hK, bz)
	a = m.M
	if Y == 0 {
		j = bz
		k = 6
		goto a
	}
	dj = 6
	hL = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[58])))
	am = Fn5098(m, Y, dk)
	a = m.M
	if am == 0 {
		a5 = Y
		a6 = dj
		goto i
	}
	dl = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[23])))
	hO = m.Env.PyDict_SetItem(m, hN, dk, am)
	a = m.M
	if hO < dl {
		t = Y
		u = dj
		v = dl
		w = am
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		goto O
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < do {
		goto P
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dp
	if dp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	bA = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = hP
	at = 1
	hQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[52])))
	hR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[53])))
	Z = Fn5097(m, hQ, n+48, at, hR, at)
	a = m.M
	if Z == 0 {
		j = at
		k = 7
		goto a
	}
	dq = 7
	hS = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[59])))
	an = Fn5098(m, Z, dr)
	a = m.M
	if an == 0 {
		a5 = Z
		a6 = dq
		goto i
	}
	ds = 0
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[23])))
	hV = m.Env.PyDict_SetItem(m, hU, dr, an)
	a = m.M
	if hV < ds {
		t = Z
		u = dq
		v = ds
		w = an
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		goto Q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = du
	if du != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Q:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dv {
		goto R
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw
	if dw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	bB = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[23])))
	hX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[60])))
	hY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[61])))
	hZ = m.Env.PyDict_SetItem(m, hW, hX, hY)
	a = m.M
	if !(0 <= hZ) {
		j = at
		k = 10
		goto a
	}
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[48])))
	S = Fn5099(m, h1)
	a = m.M
	if S == 0 {
		j = at
		k = 17
		goto a
	}
	h2 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[62])))
	h3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dy == 0 {
		goto aY
	}
	h4 = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, S, dx)
	a = m.M
	aa = h4
aZ:
	if aa != 0 {
		goto a0
	}
	a5 = S
	a6 = 17
	goto i
aY:
	h5 = m.Env.PyObject_GetAttr(m, S, dx)
	a = m.M
	aa = h5
	goto aZ
a0:
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aa
	p = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if p == 0 {
		dB = 0
		c = 17
		d = dB
		e = aa
		f = dB
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto T
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dE + 1
a1:
	a3 = 17
	o = Fn5100(m, p)
	a = m.M
	if o == 0 {
		t = p
		u = a3
		v = 0
		w = p
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto U
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	q = Fn5101(m, o)
	a = m.M
	if q != 0 {
		goto aT
	}
	dH = p
	dI = a3
	dJ = o
	goto I
aV:
	ic = m.Env.PyObject_SetItem(m, l, dR, dQ)
	a = m.M
	dS = ic
	goto aW
aX:
	id = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ie = m.G9
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[63])))
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[64])))
	if id != ie {
		goto a2
	}
	ig = m.Env.PyDict_SetItem(m, l, dV, dU)
	a = m.M
	dW = ig
a3:
	if 0 <= dW {
		goto a4
	}
	c = 19
	d = o
	e = q
	f = l
	goto b
a2:
	ih = m.Env.PyObject_SetItem(m, l, dV, dU)
	a = m.M
	dW = ih
	goto a3
a4:
	ii = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ij = m.G9
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[65])))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[66])))
	if ii != ij {
		goto a5
	}
	ik = m.Env.PyDict_SetItem(m, l, dZ, dY)
	a = m.M
	d0 = ik
a6:
	if 0 <= d0 {
		goto a7
	}
	c = 20
	d = o
	e = q
	f = l
	goto b
a5:
	il = m.Env.PyObject_SetItem(m, l, dZ, dY)
	a = m.M
	d0 = il
	goto a6
a7:
	im = *(*int32)(unsafe.Add(a, uint32(l)+4))
	in = m.G9
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[67])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[68])))
	if im != in {
		goto a8
	}
	io = m.Env.PyDict_SetItem(m, l, d3, d2)
	a = m.M
	d4 = io
a9:
	if 0 <= d4 {
		goto ba
	}
	c = 21
	d = o
	e = q
	f = l
	goto b
a8:
	ip = m.Env.PyObject_SetItem(m, l, d3, d2)
	a = m.M
	d4 = ip
	goto a9
ba:
	iq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ir = m.G9
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[69])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[70])))
	if iq != ir {
		goto bb
	}
	is = m.Env.PyDict_SetItem(m, l, d7, d6)
	a = m.M
	d8 = is
bc:
	if 0 <= d8 {
		goto bd
	}
	c = 22
	d = o
	e = q
	f = l
	goto b
bb:
	it = m.Env.PyObject_SetItem(m, l, d7, d6)
	a = m.M
	d8 = it
	goto bc
bd:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[54])))
	ab = Fn5103(m, q, iv, o, l)
	a = m.M
	if ab == 0 {
		c = 17
		d = o
		e = q
		f = l
		goto b
	}
	iw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	d9 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[23])))
	iy = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[54])))
	iz = m.Env.PyDict_SetItem(m, ix, iy, ab)
	a = m.M
	if !(0 <= iz) {
		aR = ab
		a7 = 17
		a8 = o
		a9 = q
		ba = l
		goto F
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
V:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ed
	if ed != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ee = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ef
	if ef != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	eg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eg {
		goto Y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	if eh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ei = 0
	a4 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
	ej = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[71])))
	iB = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[55])))
	iC = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[72])))
	b = Fn5102(m, ei, iA, ej, ej, iB, iC)
	a = m.M
	if b == 0 {
		j = 1
		k = 25
		goto a
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		g = 32
		h = b
		i = ei
		goto c
	}
	ek = 0
	bC = 32
	el = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[73])))
	iE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[74])))
	iF = m.Env.PyDict_SetItem(m, y, iD, iE)
	a = m.M
	if iF < ek {
		c = bC
		d = b
		e = y
		f = ek
		goto b
	}
	em = 0
	en = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[75])))
	iH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[76])))
	iI = m.Env.PyDict_SetItem(m, y, iG, iH)
	a = m.M
	if iI < em {
		c = bC
		d = b
		e = y
		f = em
		goto b
	}
	au = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[77])))
	iK = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[55])))
	iL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23])))
	iM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[78])))
	E = Fn5104(m, au+695056, 0, iJ, iK, iL, iM)
	a = m.M
	if E == 0 {
		c = bC
		d = b
		e = y
		f = 0
		goto b
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = y
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 1
	if av == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = m.G9
	iQ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[79])))
	if iO != iP {
		goto be
	}
	iR = m.Env.PyDict_SetItem(m, b, eo, E)
	a = m.M
	ep = iR
bf:
	if 0 <= ep {
		goto bg
	}
	g = 32
	h = b
	i = E
	goto c
be:
	iS = m.Env.PyObject_SetItem(m, b, eo, E)
	a = m.M
	ep = iS
	goto bf
bg:
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	bD = 45
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g = bD
		h = b
		i = 0
		goto c
	}
	es = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[75])))
	iU = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[74])))
	iV = m.Env.PyDict_SetItem(m, F, iT, iU)
	a = m.M
	if iV < 0 {
		g = bD
		h = b
		i = F
		goto c
	}
	aw = m.G1
	et = 0
	iW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[80])))
	iX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[55])))
	iY = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[23])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[81])))
	G = Fn5104(m, aw+695072, et, iW, iX, iY, iZ)
	a = m.M
	if G == et {
		g = bD
		h = b
		i = F
		goto c
	}
	i0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = F
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ax {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ax + 1
	if ax == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = m.G9
	i3 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[73])))
	if i1 != i2 {
		goto bh
	}
	i4 = m.Env.PyDict_SetItem(m, b, eu, G)
	a = m.M
	ev = i4
bi:
	ew = 0
	if ew <= ev {
		goto bj
	}
	c = 45
	d = b
	e = G
	f = ew
	goto b
bh:
	i5 = m.Env.PyObject_SetItem(m, b, eu, G)
	a = m.M
	ev = i5
	goto bi
bj:
	ex = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ex {
		goto aa
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ey
	if ey != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		g = 49
		h = b
		i = 0
		goto c
	}
	ez = 0
	bE = 49
	eA = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[73])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[74])))
	i8 = m.Env.PyDict_SetItem(m, z, i6, i7)
	a = m.M
	if i8 < ez {
		c = bE
		d = b
		e = z
		f = ez
		goto b
	}
	eB = 0
	eC = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[75])))
	ja = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[76])))
	jb = m.Env.PyDict_SetItem(m, z, i9, ja)
	a = m.M
	if jb < eB {
		c = bE
		d = b
		e = z
		f = eB
		goto b
	}
	ay = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[82])))
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[55])))
	je = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23])))
	jf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[83])))
	H = Fn5104(m, ay+695088, 0, jc, jd, je, jf)
	a = m.M
	if H == 0 {
		c = bE
		d = b
		e = z
		f = 0
		goto b
	}
	jg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = z
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
	if az == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ji = m.G9
	jj = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[84])))
	if jh != ji {
		goto bk
	}
	jk = m.Env.PyDict_SetItem(m, b, eD, H)
	a = m.M
	eE = jk
bl:
	if 0 <= eE {
		goto bm
	}
	g = 49
	h = b
	i = H
	goto c
bk:
	jl = m.Env.PyObject_SetItem(m, b, eD, H)
	a = m.M
	eE = jl
	goto bl
bm:
	eF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eF {
		goto ab
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eG
	if eG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	bF = 72
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		g = bF
		h = b
		i = 0
		goto c
	}
	eH = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[75])))
	jn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[85])))
	jo = m.Env.PyDict_SetItem(m, I, jm, jn)
	a = m.M
	if jo < 0 {
		g = bF
		h = b
		i = I
		goto c
	}
	aA = m.G1
	eI = 0
	jp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[86])))
	jq = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55])))
	jr = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	js = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[87])))
	J = Fn5104(m, aA+695104, eI, jp, jq, jr, js)
	a = m.M
	if J == eI {
		g = bF
		h = b
		i = I
		goto c
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = I
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
	if aB == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jv = m.G9
	jw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[67])))
	if ju != jv {
		goto bn
	}
	jx = m.Env.PyDict_SetItem(m, b, eJ, J)
	a = m.M
	eK = jx
bo:
	eL = 0
	if eL <= eK {
		goto bp
	}
	c = 72
	d = b
	e = J
	f = eL
	goto b
bn:
	jy = m.Env.PyObject_SetItem(m, b, eJ, J)
	a = m.M
	eK = jy
	goto bo
bp:
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eM {
		goto ac
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eN
	if eN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		g = 76
		h = b
		i = 0
		goto c
	}
	eO = 0
	eP = 76
	eQ = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[75])))
	jA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[88])))
	jB = m.Env.PyDict_SetItem(m, K, jz, jA)
	a = m.M
	if jB < eO {
		c = eP
		d = b
		e = K
		f = eO
		goto b
	}
	aC = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[89])))
	jD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[55])))
	jE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[23])))
	jF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[90])))
	L = Fn5104(m, aC+695120, 0, jC, jD, jE, jF)
	a = m.M
	if L == 0 {
		c = eP
		d = b
		e = K
		f = 0
		goto b
	}
	jG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = K
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aD {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aD + 1
	if aD == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jI = m.G9
	jJ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[91])))
	if jH != jI {
		goto bq
	}
	jK = m.Env.PyDict_SetItem(m, b, eR, L)
	a = m.M
	eS = jK
br:
	if 0 <= eS {
		goto bs
	}
	g = 76
	h = b
	i = L
	goto c
bq:
	jL = m.Env.PyObject_SetItem(m, b, eR, L)
	a = m.M
	eS = jL
	goto br
bs:
	eT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	bG = 84
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		g = bG
		h = b
		i = 0
		goto c
	}
	eV = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[75])))
	jN = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[92])))
	jO = m.Env.PyDict_SetItem(m, N, jM, jN)
	a = m.M
	if jO < 0 {
		g = bG
		h = b
		i = N
		goto c
	}
	aE = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[93])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[55])))
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	jS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[94])))
	O = Fn5104(m, aE+695136, 8, jP, jQ, jR, jS)
	a = m.M
	if O == 0 {
		g = bG
		h = b
		i = N
		goto c
	}
	jT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = N
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
	if aF == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = m.G9
	jW = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[95])))
	if jU != jV {
		goto bt
	}
	jX = m.Env.PyDict_SetItem(m, b, eW, O)
	a = m.M
	eX = jX
bu:
	eY = 0
	if eY <= eX {
		goto bv
	}
	c = 84
	d = b
	e = O
	f = eY
	goto b
bt:
	jY = m.Env.PyObject_SetItem(m, b, eW, O)
	a = m.M
	eX = jY
	goto bu
bv:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eZ {
		goto ae
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e0
	if e0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		g = 96
		h = b
		i = 0
		goto c
	}
	e1 = 0
	aG = 96
	e2 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[96])))
	j0 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[97])))
	j1 = m.Env.PyDict_SetItem(m, r, jZ, j0)
	a = m.M
	if j1 < e1 {
		c = aG
		d = b
		e = r
		f = e1
		goto b
	}
	e3 = 0
	e4 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[98])))
	j3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[99])))
	j4 = m.Env.PyDict_SetItem(m, r, j2, j3)
	a = m.M
	if j4 < e3 {
		c = aG
		d = b
		e = r
		f = e3
		goto b
	}
	e5 = 0
	e6 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[100])))
	j6 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[101])))
	j7 = m.Env.PyDict_SetItem(m, r, j5, j6)
	a = m.M
	if j7 < e5 {
		c = aG
		d = b
		e = r
		f = e5
		goto b
	}
	e7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[75])))
	j9 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[102])))
	ka = m.Env.PyDict_SetItem(m, r, j8, j9)
	a = m.M
	if !(0 <= ka) {
		c = aG
		d = b
		e = r
		f = 0
		goto b
	}
	aH = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[103])))
	kc = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[55])))
	kd = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[23])))
	ke = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[104])))
	P = Fn5104(m, aH+695152, 8, kb, kc, kd, ke)
	a = m.M
	if P == 0 {
		c = aG
		d = b
		e = r
		f = 0
		goto b
	}
	kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = r
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aI + 1
	if aI == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kh = m.G9
	ki = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[105])))
	if kg != kh {
		goto bw
	}
	kj = m.Env.PyDict_SetItem(m, b, e8, P)
	a = m.M
	e9 = kj
bx:
	if 0 <= e9 {
		goto by
	}
	g = 96
	h = b
	i = P
	goto c
bw:
	kk = m.Env.PyObject_SetItem(m, b, e8, P)
	a = m.M
	e9 = kk
	goto bx
by:
	fa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fa {
		goto af
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fb
	if fb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	bH = 126
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		g = bH
		h = b
		i = 0
		goto c
	}
	fc = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[75])))
	km = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[76])))
	kn = m.Env.PyDict_SetItem(m, Q, kl, km)
	a = m.M
	if kn < 0 {
		g = bH
		h = b
		i = Q
		goto c
	}
	aJ = m.G1
	fd = 0
	ko = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106])))
	kp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[55])))
	kq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	kr = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107])))
	R = Fn5104(m, aJ+695168, fd, ko, kp, kq, kr)
	a = m.M
	if R == fd {
		g = bH
		h = b
		i = Q
		goto c
	}
	ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = Q
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
	if aK == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ku = m.G9
	kv = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[108])))
	if kt != ku {
		goto bz
	}
	kw = m.Env.PyDict_SetItem(m, b, fe, R)
	a = m.M
	ff = kw
bA:
	fg = 0
	if fg <= ff {
		goto bB
	}
	c = 126
	d = b
	e = R
	f = fg
	goto b
bz:
	kx = m.Env.PyObject_SetItem(m, b, fe, R)
	a = m.M
	ff = kx
	goto bA
bB:
	fh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fh {
		goto ag
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fi
	if fi != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		g = 133
		h = b
		i = 0
		goto c
	}
	fj = 0
	bI = 133
	fk = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[98])))
	kz = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[109])))
	kA = m.Env.PyDict_SetItem(m, A, ky, kz)
	a = m.M
	if kA < fj {
		t = A
		u = bI
		v = b
		w = fj
		goto f
	}
	bJ = 0
	fl = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[75])))
	kC = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[76])))
	kD = m.Env.PyDict_SetItem(m, A, kB, kC)
	a = m.M
	if kD < bJ {
		t = A
		u = bI
		v = b
		w = bJ
		goto f
	}
	aL = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[110])))
	kF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[55])))
	kG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[23])))
	kH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[111])))
	ac = Fn5104(m, aL+695184, 1, kE, kF, kG, kH)
	a = m.M
	if ac == 0 {
		t = A
		u = bI
		v = b
		w = bJ
		goto f
	}
	kI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = A
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 1
	if aM == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = fm
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = ac
	ad = Fn5105(m, kK, n+52, -2147483647)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fn {
		goto ah
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fo
	if fo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	if ad == 0 {
		g = 133
		h = b
		i = fm
		goto c
	}
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = m.G9
	kN = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[113])))
	if kL != kM {
		goto bC
	}
	kO = m.Env.PyDict_SetItem(m, b, fp, ad)
	a = m.M
	fq = kO
bD:
	fr = 0
	if fr <= fq {
		goto bE
	}
	c = 133
	d = b
	e = ad
	f = fr
	goto b
bC:
	kP = m.Env.PyObject_SetItem(m, b, fp, ad)
	a = m.M
	fq = kP
	goto bD
bE:
	fs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fs {
		goto ai
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ft
	if ft != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	fu = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[26])))
	kR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[71])))
	kS = m.G8
	ae = Fn5103(m, kS, kR, kQ, b)
	a = m.M
	if ae == 0 {
		g = 25
		h = b
		i = 0
		goto c
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	fv = 0
	fw = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[23])))
	kV = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[71])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, ae)
	a = m.M
	if !(fv <= kW) {
		c = 25
		d = b
		e = ae
		f = fv
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto aj
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fy
	if fy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fz {
		goto ak
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	if fA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ak:
	fB = 1
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		j = fB
		k = 144
		goto a
	}
	fC = 0
	bK = 144
	fD = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[114])))
	kY = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[74])))
	kZ = m.Env.PyDict_SetItem(m, B, kX, kY)
	a = m.M
	if kZ < fC {
		g = bK
		h = B
		i = fC
		goto c
	}
	fE = 0
	fF = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[75])))
	k1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[71])))
	k2 = m.Env.PyDict_SetItem(m, B, k0, k1)
	a = m.M
	if k2 < fE {
		g = bK
		h = B
		i = fE
		goto c
	}
	bL = 0
	aN = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[115])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[55])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[23])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[116])))
	T = Fn5104(m, aN+695200, bL, k3, k4, k5, k6)
	a = m.M
	if T == bL {
		g = bK
		h = B
		i = bL
		goto c
	}
	k7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = B
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	if aO == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	fG = 0
	fH = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[23])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[115])))
	la = m.Env.PyDict_SetItem(m, k8, k9, T)
	a = m.M
	if !(fG <= la) {
		c = 144
		d = fG
		e = T
		f = 0
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fI {
		goto al
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fJ
	if fJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		j = fB
		k = 164
		goto a
	}
	fK = 0
	bM = 164
	fL = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[73])))
	lc = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[74])))
	ld = m.Env.PyDict_SetItem(m, C, lb, lc)
	a = m.M
	if !(fK <= ld) {
		c = bM
		d = fK
		e = C
		f = 0
		goto b
	}
	fM = 0
	fN = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[75])))
	lf = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[71])))
	lg = m.Env.PyDict_SetItem(m, C, le, lf)
	a = m.M
	if !(fM <= lg) {
		c = bM
		d = fM
		e = C
		f = 0
		goto b
	}
	fO = 0
	aP = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[117])))
	li = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[55])))
	lj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[23])))
	lk = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[118])))
	U = Fn5104(m, aP+695216, fO, lh, li, lj, lk)
	a = m.M
	if U == 0 {
		c = bM
		d = 0
		e = C
		f = fO
		goto b
	}
	ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = C
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	if aQ == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	fP = 0
	fQ = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[23])))
	ln = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[117])))
	lo = m.Env.PyDict_SetItem(m, lm, ln, U)
	a = m.M
	if !(fP <= lo) {
		g = 164
		h = U
		i = fP
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fR {
		goto am
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	if fS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		goto d
	}
	fT = 0
	bN = 1
	fU = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[119])))
	lq = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[120])))
	lr = m.Env.PyDict_SetItem(m, D, lp, lq)
	a = m.M
	if lr < fT {
		g = bN
		h = D
		i = fT
		goto c
	}
	fV = 0
	fW = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[121])))
	lt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[122])))
	lu = m.Env.PyDict_SetItem(m, D, ls, lt)
	a = m.M
	if lu < fV {
		g = bN
		h = D
		i = fV
		goto c
	}
	fX = 0
	fY = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[23])))
	lw = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[123])))
	lx = m.Env.PyDict_SetItem(m, lv, lw, D)
	a = m.M
	if lx < fX {
		g = bN
		h = D
		i = fX
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fZ {
		goto g
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	if f0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto g
ar:
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF != 0 {
		goto g
	}
	lG = m.G1
	lH = m.G3
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	m.Env.PyErr_SetString(m, lI, lG+16511)
	a = m.M
	goto g
at:
	gl = 0
	goto au
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, h3, b, h4, bM, bN, cS, bO, h5, h6, S, a4, h7, h8, h9, a5 int32
	var cT, j, aw, cU, cV, ia, bP, ib, ax, cW, a6, ic, id, ie, cX, cY int32
	var cZ, ig, ih, ii, c0, bQ, c1, L, ij, ik, a7, bR, c2, c3, c4, c5 int32
	var aa, ay, c6, c7, c8, c, c9, da, db, dc, dd, bS, de, az, N, il int32
	var bT, T, im, df, bU, dg, bV, dh, in, U, q, r, di, dj, io, bW int32
	var ip, aA, dk, dl, iq, ir, is, dm, z, it, iu, a8, bX, dn, do, dp int32
	var dq, aB, dr, ds, dt, iv, a9, du, dv, dw, dx, dy, f, dz, iw, ix int32
	var dA, dB, bY, dC, iy, dD, ba, dE, dF, aC, iz, iA, iB, iC, bZ, dG int32
	var dH, dI, iD, iE, iF, bb, dJ, aD, dK, b0, b1, dL, dM, s, dN, dO int32
	var b2, iG, b3, A, aE, dP, dQ, dR, iH, dS, dT, iI, iJ, iK, bc, iL int32
	var iM, bd, b4, dU, dV, dW, dX, d, e, dY, dZ, iN, iO, d0, be, d1 int32
	var iP, iQ, iR, bf, d2, d3, iS, d4, d5, ab, ac, ad, ae, d6, d7, iT int32
	var iU, iV, iW, d8, d9, ea, iX, eb, iY, ec, iZ, i0, u, b5, ed, i1 int32
	var b6, i2, aF, ee, ef, i3, i4, i5, eg, B, i6, eh, i7, ei, i8, i9 int32
	var v, ej, ek, ja, af, el, jb, jc, O, em, en, eo, ep, jd, je, eq int32
	var jf, jg, jh, ji, jj, jk, bg, b7, er, es, et, eu, ev, ag, ew, aG int32
	var w, ex, ey, ez, eA, eB, eC, eD, jl, jm, eE, bh, eF, jn, eG, jo int32
	var jp, jq, eH, bi, eI, eJ, b8, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, bj, bk, ah, ai, aj, eV, C, D, b9, aH, bl, eW, eX, eY int32
	var eZ, e0, P, ca, e1, ak, e2, al, e3, E, g, e4, jr, cb, js, aI int32
	var e5, e6, jt, ju, jv, e7, F, jw, e8, jx, e9, jy, jz, h, fa, fb int32
	var jA, jB, jC, jD, fc, jE, fd, cc, fe, cd, ce, ff, fg, cf, fh, jF int32
	var aJ, fi, cg, ch, fj, jG, fk, ci, am, jH, jI, jJ, bm, cj, fl, ck int32
	var fm, jK, fn, cl, fo, jL, fp, aK, cm, jM, bn, fq, fr, jN, jO, bo int32
	var fs, ft, fu, fv, fw, fx, aL, fy, G, fz, fA, jP, cn, jQ, aM, fB int32
	var fC, jR, jS, jT, fD, H, jU, jV, co, cp, fE, fF, fG, fH, an, aN int32
	var fI, fJ, V, fK, fL, fM, fN, bp, fO, fP, fQ, jW, cq, jX, aO, fR int32
	var fS, jY, jZ, j0, fT, I, j1, j2, cr, cs, fU, fV, fW, fX, ao, aP int32
	var fY, fZ, Q, f0, f1, f2, f3, aQ, f4, f5, j3, f6, j4, f7, j5, j6 int32
	var i, ct, f8, j7, cu, j8, aR, f9, ga, j9, ka, kb, gb, J, kc, gc int32
	var kd, gd, ke, kf, t, bq, ge, gf, kg, ap, gg, kh, ki, cv, R, gh int32
	var gi, gj, kj, kk, gk, kl, km, kn, ko, kp, kq, cw, cx, gl, gm, gn int32
	var gp, aS, aq, gq, gr, x, gs, gt, gu, gv, gw, gx, gy, kr, ks, gz int32
	var br, gA, kt, gB, ku, kv, kw, gC, bs, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, bt, gM, gN, gO, bu, gP, gQ, gR, bv, gS, gT, gU, bw, gV int32
	var gW, gX, gY, gZ, g0, g1, cy, cz, cA, aT, aU, aV, aW, aX, cB, cC int32
	var g2, cD, ar, cE, cF, cG, as, at, au, aY, bx, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, K, cH, kx, hc, hd, cI, he, aZ, hf, cJ, hg, hh int32
	var a0, a1, hi, hj, hk, by, hl, hm, hn, ho, hp, hq, av, bz, bA, ky int32
	var kz, bB, hr, hs, ht, hu, hv, hw, bC, k, l, n, o, p, hx, bD int32
	var hy, hz, hA, hB, hC, hD, cK, a2, bE, cL, hE, bF, hF, hG, bG, hH int32
	var hI, hJ, hK, bH, hL, hM, hN, kA, hO, hP, hQ, y, W, X, hR, hS int32
	var cM, hT, cN, hU, hV, hW, cO, cP, cQ, bI, bJ, bK, hX, hY, Y, Z int32
	var hZ, h0, bL, h1, h2, a3 int32
	var kB int64
	_, _, _, _, _, _, _, _, _ = h9, ie, iC, iF, iK, ji, jO, ko, kz
	cR = 0
	h3 = m.G0
	b = h3 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	h4 = m.G1
	kB = *(*int64)(unsafe.Add(a, uint32(h4)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kB
	if l3 == cR {
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM < 0 {
		goto b
	}
	if bM == 0 {
		goto aj
	}
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6 + 71227
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6 + 98896
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, a6+98279, b+80)
	a = m.M
b:
	c1 = m.G1
	Fn7966(m, c1+71200, 2178, c1+1698)
	a = m.M
	a3 = 0
h:
	m.G0 = b + 176
	return a3
i:
	if Y == 0 {
		goto p
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto p
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bL == 0 {
		a3 = Z
		goto h
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h1 {
		a3 = Z
		goto h
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h2
	if h2 != 0 {
		a3 = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	a3 = Z
	goto h
al:
	hX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hX {
		Y = bI
		Z = bJ
		goto i
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hY
	if hY != 0 {
		Y = bI
		Z = bJ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	Y = bI
	Z = bJ
	goto i
am:
	if cQ == 0 {
		Y = cO
		Z = cP
		goto i
	}
	bI = cO
	bJ = cP
	bK = cQ
	goto al
an:
	if 1073741823 < cM {
		goto ao
	}
	hW = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = hW
	if hW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ao:
	cO = hU
	cP = hT
	cQ = hV
	goto am
c:
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if hR <= 1073741823 {
		goto bu
	}
	bI = W
	bJ = y
	bK = X
	goto al
ap:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = hO
	W = hP
	X = hQ
	goto c
aq:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bF == 0 {
		goto q
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		goto q
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bG == 0 {
		goto r
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hH {
		goto r
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hI
	if hI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
r:
	if a2 == 0 {
		goto s
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hJ {
		goto s
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hK
	if hK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bH == 0 {
		goto t
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hL {
		goto t
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hM
	if hM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
t:
	hN = m.G1
	Fn7966(m, hN+71200, hE, hN+1698)
	a = m.M
	if bE != 0 {
		goto bv
	}
	cO = cK
	cP = 0
	cQ = cL
	goto am
bw:
	az = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bT = il
bx:
	T = *(*int32)(unsafe.Add(a, uint32(bT)))
	if T == 0 {
		goto by
	}
	im = m.G5
	if T != im {
		goto bz
	}
by:
	df = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if df != 0 {
		bT = df
		goto bx
	}
	bU = 0
	U = bU
	q = bU
	r = bU
bA:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	dj = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[125])))
	bW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[126])))
	ip = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, io, bW, ip)
	a = m.M
	if aA == di {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		z = aA
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk + 1
	z = aA
ar:
	it = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iu = m.G43
	if it == iu {
		goto bC
	}
	aB = z
	dr = 0
	ds = az
	dt = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dr
	iv = Fn7958(m, aB, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iv
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
u:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dx {
		goto as
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dy
	if dy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
as:
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if f == 0 {
		eU = dw
		goto at
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iw = m.G21
	if dz == iw {
		goto bE
	}
	ix = m.G20
	if dz != ix {
		goto bF
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dA != 2 {
		aC = dA
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dC {
		dD = dB
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dC + 1
	iy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dD = iy
bG:
	ba = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dE {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dE + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	b0 = ba
	b1 = bY
av:
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto aw
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d = b0
	e = b1
v:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto ax
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iO = m.G20
	if iN != iO {
		goto bI
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d0 <= be {
		goto ay
	}
	if be <= d0>>1 {
		goto ay
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be + 1
	iP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iP+be<<2))) = e
j:
	iT = m.G31
	if d == iT {
		goto az
	}
	iU = m.G30
	if d == iU {
		goto az
	}
	iV = m.G5
	if d != iV {
		goto bK
	}
az:
	iW = m.G31
	ea = base.B2i32(d == iW)
bL:
	if ea == 0 {
		goto aA
	}
	iX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[127])))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if ec == 0 {
		goto bM
	}
	iZ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, c, eb)
	a = m.M
	u = iZ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u
	b5 = 0
	if u != 0 {
		goto bO
	}
	k = b5
	l = c
	n = d
	o = e
	p = 2193
a:
	hx = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = U
	if bD == 0 {
		goto w
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hy {
		goto w
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hz
	if hz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	hA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hA {
		goto x
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hB
	if hB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	hC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hC {
		goto y
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hD
	if hD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cK = n
	a2 = k
	bE = l
	cL = o
	hE = p
	goto aq
z:
	de = 0
	cK = j
	a2 = bS
	bE = de
	cL = de
	hE = 2181
	goto aq
aB:
	ij = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ik = m.G43
	if ij == ik {
		goto bP
	}
	aa = 0
	ay = L
	c6 = b + 172
	c7 = -2147483648
bQ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	c = Fn7958(m, ay, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	if aa == c8 {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	db = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < db {
		goto aC
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dc
	if dc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aC:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dd
	if c != 0 {
		goto bw
	}
	bS = dd
	goto z
bR:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto aD
	}
	ig = m.G11
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, cZ, ih)
	a = m.M
	if ii != 0 {
		goto bS
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	bS = c0
	goto z
bT:
	if S == 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cX {
		goto b
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cY
	if cY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
B:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aw
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cU + 1
bU:
	cV = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[125])))
	bP = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[128])))
	ib = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bP, ib)
	a = m.M
	if ax == 0 {
		goto bR
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cW {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	L = ax
	goto aB
aj:
	if l2 != 1 {
		goto bt
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cT + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	j = a5
	goto B
ak:
	bO = 0
	h5 = m.G1
	h6 = Fn8112(m, l3, l1+l2<<2, b+168, bO, b+140, l2, bM, h5+71227, bO)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if h6 < bO {
		goto bT
	}
	if l2 != 0 {
		j = S
		goto B
	}
	if S != 0 {
		j = S
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4 + 71227
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4 + 98896
	h7 = m.G10
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, a4+98279, b+112)
	a = m.M
	goto b
bs:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cS + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	goto ak
aD:
	bQ = Fn7969(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	if bQ != 0 {
		L = bQ
		goto aB
	}
	bS = 0
	goto z
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bP:
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c2 + 1
bY:
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c3 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	c4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c4 {
		goto aE
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c5
	if c5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aE:
	aa = bR
	ay = a7
	c6 = b + 168
	c7 = 1
	goto bQ
bz:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dg + 1
b0:
	bV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dh {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dh + 1
b1:
	in = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	q = bV
	r = in
	goto bA
aF:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bl == 0 {
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eW {
		goto C
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eX
	if eX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eY
	if aH == eY {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
D:
	P = *(*int32)(unsafe.Add(a, uint32(N)+88))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = P
	if P != 0 {
		goto b2
	}
	e1 = 0
	E = e1
	g = e1
E:
	e4 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[125])))
	cb = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[129])))
	js = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jr, cb, js)
	a = m.M
	if aI == 0 {
		goto b3
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e5 {
		F = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e5 + 1
	F = aI
aG:
	jw = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[130])))
	jx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if e9 == 0 {
		goto b4
	}
	jy = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, F, e8)
	a = m.M
	h = jy
b5:
	if h != 0 {
		goto b6
	}
	k = F
	l = c
	n = C
	o = D
	p = 2185
	goto a
d:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eV
	C = ah
	D = ai
	b9 = aj
	aH = eV
	goto aF
aH:
	ah = j
	ai = 0
	aj = 2183
	goto d
bB:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto b7
	}
	iq = m.G11
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_GivenExceptionMatches(m, dl, ir)
	a = m.M
	if is == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dm = Fn7969(m, bW)
	a = m.M
	if dm == 0 {
		goto aH
	}
	z = dm
	goto ar
bC:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a8
	bX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dn {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dn + 1
b8:
	do = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < do {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = do + 1
b9:
	dp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dp {
		goto aI
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dq
	if dq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	aB = bX
	dr = a8
	ds = b + 168
	dt = 2
	goto bD
k:
	C = j
	D = 0
	b9 = bj
	aH = bk
	goto aF
at:
	bj = 2183
	bk = eU
	goto k
l:
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d6 {
		ah = ac
		ai = ad
		aj = ae
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d7
	if d7 != 0 {
		ah = ac
		ai = ad
		aj = ae
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ah = ac
	ai = ad
	aj = ae
	goto d
ca:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto aJ
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b2
	iG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	A = m.T0[b3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if A == b2 {
		dP = b2
		goto cb
	}
	aE = m.T0[b3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	if aE != 0 {
		goto cc
	}
	dP = 1
cb:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		goto aK
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	iH = Fn8220(m)
	a = m.M
	if iH != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dP
	dS = m.G1
	if A != 0 {
		goto ce
	}
	dT = 24710
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS + dT
	iI = m.G25
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, dS+49421, b+64)
	a = m.M
cd:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	if A == bc {
		eU = bc
		goto at
	}
	bd = bc
cg:
	b4 = 2183
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		bj = b4
		bk = bd
		goto k
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		bj = b4
		bk = bd
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bj = b4
	bk = bd
	goto k
aL:
	ab = f
	ac = j
	ad = 0
	ae = 2183
	goto l
bF:
	s = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if s != 0 {
		goto ca
	}
	goto aL
ch:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dJ + 1
ci:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dK {
		b0 = aD
		b1 = bb
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
	b0 = aD
	b1 = bb
	goto av
au:
	if aC < 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iz = m.G1
	iA = m.G25
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+98363, b+32)
	a = m.M
	goto aL
bE:
	dF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dF == 2 {
		goto ch
	}
	aC = dF
	goto au
cj:
	bZ = 0
	dG = 2183
	if !(bZ <= aC) {
		ab = f
		ac = j
		ad = bZ
		ae = dG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	dH = m.G1
	if aC == 1 {
		goto ck
	}
	dI = 24710
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH + dI
	iD = m.G25
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, dH+49421, b+48)
	a = m.M
	ab = f
	ac = j
	ad = bZ
	ae = dG
	goto l
ck:
	dI = 98896
	goto cl
cm:
	dW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dW {
		d = aE
		e = A
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dX
	if dX != 0 {
		d = aE
		e = A
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = aE
	e = A
	goto v
cc:
	iL = m.T0[b3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iM = Fn8223(m, iL, 2)
	a = m.M
	if -1 < iM {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	bd = s
	goto cg
ce:
	dT = 98896
	goto cf
ay:
	iS = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= iS {
		goto j
	}
	d4 = 2184
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d5 == 0 {
		ah = d
		ai = e
		aj = d4
		goto d
	}
	ab = d5
	ac = d
	ad = e
	ae = d4
	goto l
bI:
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bf = m.Env.PyObject_VectorcallMethod(m, iR, b+168, int32(-2147483646), int32(0))
	a = m.M
	if bf == 0 {
		ah = d
		ai = e
		aj = 2184
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d2 {
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d3
	if d3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto j
bK:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bL
	}
	k = d8
	l = c
	n = d
	o = e
	p = 2192
	goto a
aA:
	if q == 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eO {
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eP
	if eP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if U == 0 {
		goto G
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eQ {
		goto G
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eR
	if eR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	if r == 0 {
		y = c
		W = d
		X = e
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eS {
		y = c
		W = d
		X = e
		goto c
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eT
	if eT != 0 {
		y = c
		W = d
		X = e
		goto c
	}
	hO = c
	hP = d
	hQ = e
	goto ap
bM:
	i0 = m.Env.PyObject_GetAttr(m, c, eb)
	a = m.M
	u = i0
	goto bN
bO:
	ed = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[125])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[129])))
	i2 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, i1, b6, i2)
	a = m.M
	if aF == 0 {
		goto cn
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		B = aF
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee + 1
	B = aF
aM:
	i6 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[132])))
	i7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if ei == 0 {
		goto co
	}
	i8 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, B, eh)
	a = m.M
	v = i8
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	if v != 0 {
		goto cq
	}
	k = B
	l = c
	n = d
	o = e
	p = 2193
	goto a
cn:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aN
	}
	i3 = m.G11
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, ef, i4)
	a = m.M
	if i5 != 0 {
		goto cr
	}
	k = b5
	l = c
	n = d
	o = e
	p = 2193
	goto a
aN:
	eg = Fn7969(m, b6)
	a = m.M
	if eg != 0 {
		B = eg
		goto aM
	}
	k = b5
	l = c
	n = d
	o = e
	p = 2193
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
co:
	i9 = m.Env.PyObject_GetAttr(m, B, eh)
	a = m.M
	v = i9
	goto cp
cq:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto aO
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	ja = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[133])))
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = el + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = af
	O = m.Env.PyObject_VectorcallMethod(m, jc, b+168, int32(-2147483646), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < em {
		goto aP
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = en
	if en != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aP:
	eo = 2194
	if O == 0 {
		k = 0
		l = c
		n = d
		o = e
		p = eo
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jd = m.G17
	if ep == jd {
		goto ct
	}
	je = m.G5
	if O != je {
		eq = m.G1
		jf = *(*int32)(unsafe.Add(a, uint32(ep)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = eq + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf
		jg = m.G10
		jh = *(*int32)(unsafe.Add(a, uint32(jg)))
		ji = m.Env.PyErr_Format(m, jh, eq+24481, b+16)
		a = m.M
		k = O
		l = c
		n = d
		o = e
		p = eo
		goto a
	}
ct:
	jj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jk = m.G43
	if jj == jk {
		goto cu
	}
	ev = -2147483647
	ag = 0
	ew = az
	aG = v
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	w = Fn7958(m, aG, ew, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	if ag == 0 {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
H:
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto aQ
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto aR
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eD
	if w != 0 {
		goto cw
	}
	k = eD
	l = c
	n = d
	o = e
	p = 2193
	goto a
cu:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < er {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = er + 1
cx:
	es = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < es {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = es + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	ev = 2
	ag = b7
	ew = b + 168
	aG = bg
	goto cv
cw:
	jl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jm = m.G20
	if jl != jm {
		goto cz
	}
	eE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if eE <= bh {
		goto aT
	}
	if bh <= eE>>1 {
		goto aT
	}
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eF + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bh + 1
	jn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(jn+bh<<2))) = w
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eK {
		goto aU
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eL
	if eL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eM {
		goto aV
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eN
	if eN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	goto aA
cz:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	eH = 0
	bi = m.Env.PyObject_VectorcallMethod(m, jq, b+168, int32(-2147483646), eH)
	a = m.M
	if bi != 0 {
		goto cB
	}
	k = eH
	l = c
	n = d
	o = e
	p = 2193
	goto a
aT:
	eG = 0
	jo = m.Env.PyList_Append(m, u, w)
	a = m.M
	if eG <= jo {
		goto m
	}
	k = eG
	l = c
	n = d
	o = e
	p = 2193
	goto a
cB:
	eI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eI {
		goto m
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eJ
	if eJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto m
b2:
	ak = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ak
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e2 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e2 + 1
cC:
	al = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	if al == 0 {
		E = 0
		g = ak
		goto E
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		E = al
		g = ak
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = e3 + 1
	E = al
	g = ak
	goto E
aW:
	k = 0
	l = c
	n = C
	o = D
	p = 2185
	goto a
b3:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cD
	}
	jt = m.G11
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, e6, ju)
	a = m.M
	if jv == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	e7 = Fn7969(m, cb)
	a = m.M
	if e7 == 0 {
		goto aW
	}
	F = e7
	goto aG
b4:
	jz = m.Env.PyObject_GetAttr(m, F, e8)
	a = m.M
	h = jz
	goto b5
b6:
	fa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fa {
		goto aX
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fb
	if fb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	if g == h {
		bn = 1
		goto I
	}
	jA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+84))
	if -1 < jB {
		goto J
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if jC&64 == 0 {
		goto J
	}
	jD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(jD)+84))
	if -1 < fc {
		goto aY
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if jE&64 == 0 {
		goto aY
	}
	fd = 1
	if g == h {
		aJ = fd
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cc == 0 {
		goto cE
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if 1 <= fe {
		goto cF
	}
	fi = 0
cG:
	bn = fi
I:
	fq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fq {
		goto aZ
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fr
	if fr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aZ:
	if P == 0 {
		goto a0
	}
	jN = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if jN == E {
		goto a0
	}
	jO = m.Env.PyException_SetTraceback(m, P, E)
	a = m.M
a0:
	bo = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = P
	if bo == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
K:
	if g == 0 {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if E == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fw {
		goto M
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	if bn == aL {
		k = aL
		l = c
		n = C
		o = D
		p = b9
		goto a
	}
	fy = m.G1
	Fn7966(m, fy+71200, b9, fy+1698)
	a = m.M
	Fn8126(m, N, b+156, b+164, b+160)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fz {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fz + 1
cH:
	fA = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[125])))
	cn = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[135])))
	jQ = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jP, cn, jQ)
	a = m.M
	if aM == 0 {
		goto cI
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fB {
		H = aM
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fB + 1
	H = aM
a1:
	jU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jV = m.G43
	if jU == jV {
		goto cJ
	}
	an = 0
	aN = H
	fI = -2147483647
	fJ = az
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	V = Fn7958(m, aN, fJ, fI)
	a = m.M
	if an == 0 {
		goto N
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		goto N
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fL
	if fL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	fM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fM {
		goto a2
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fN
	if fN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	bp = 0
	if V == bp {
		g2 = bp
		goto a3
	}
	if D == 0 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fP
	if fP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	fQ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[125])))
	cq = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[136])))
	jX = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jW, cq, jX)
	a = m.M
	if aO == 0 {
		goto cL
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fR {
		I = aO
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fR + 1
	I = aO
a4:
	j1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j2 = m.G43
	if j1 == j2 {
		goto cM
	}
	ao = 0
	aP = I
	fY = -2147483647
	fZ = az
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	Q = Fn7958(m, aP, fZ, fY)
	a = m.M
	if ao == 0 {
		goto P
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f0 {
		goto P
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = f1
	if f1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f2 {
		goto a5
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f3
	if f3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a5:
	aQ = 0
	if Q == aQ {
		cB = aQ
		goto Q
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto a6
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	j3 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[127])))
	j4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if f7 == 0 {
		goto cO
	}
	j5 = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, Q, f6)
	a = m.M
	i = j5
cP:
	if i != 0 {
		goto cQ
	}
	ct = 0
	aT = ct
	aU = 2188
	aV = aQ
	aW = ct
	aX = ct
n:
	ar = aT
	cE = Q
	cF = V
	cG = aU
	as = aV
	at = aW
	au = aX
a7:
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bx
	if ar == bx {
		goto R
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g3 {
		goto R
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g4
	if g4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	if as == 0 {
		goto S
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g5 {
		goto S
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g6
	if g6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	if at == 0 {
		goto T
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g7 {
		goto T
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g8
	if g8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	if au == 0 {
		goto U
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g9 {
		goto U
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ha
	if ha != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	hb = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	K = *(*int32)(unsafe.Add(a, uint32(hb)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(hb))) = cH
	if K == cH {
		goto cR
	}
	kx = m.G5
	if K != kx {
		goto cS
	}
cR:
	if K == 0 {
		goto V
	}
	hc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hc {
		goto V
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hd
	if hd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	hg = 0
	hh = cH
	a0 = hg
	a1 = hg
cT:
	Fn8126(m, aY, b+152, b+148, b+144)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hi {
		goto a8
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hj
	if hj != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a8:
	hk = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	by = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hh
	if by == 0 {
		goto W
	}
	hl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hl {
		goto W
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hm
	if hm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
W:
	if a1 == 0 {
		goto X
	}
	hn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hn {
		goto X
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ho
	if ho != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
X:
	if a0 == 0 {
		goto Y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hp {
		goto Y
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hq
	if hq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bA == 0 {
		goto a9
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if ky == av {
		goto a9
	}
	kz = m.Env.PyException_SetTraceback(m, bA, av)
	a = m.M
a9:
	bB = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	*(*int32)(unsafe.Add(a, uint32(aY)+88)) = bA
	if bB == 0 {
		goto Z
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hr {
		goto Z
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hs
	if hs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
Z:
	if bz == 0 {
		goto aa
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ht {
		goto aa
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hu
	if hu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aa:
	if av == 0 {
		goto ab
	}
	hv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hv {
		goto ab
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hw
	if hw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bC
	k = bC
	l = cE
	n = C
	o = cF
	p = cG
	goto a
J:
	jM = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bn = jM
	goto I
aY:
	if fc&67108864 == 0 {
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cg {
		goto cU
	}
	cm = 0
ba:
	bn = cm
	goto I
e:
	fi = aJ
	goto cG
cE:
	cf = g
cV:
	if cf == 0 {
		goto cW
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if fh != h {
		cf = fh
		goto cV
	}
	aJ = fd
	goto e
cF:
	cd = cc + 16
	ce = fe + -1
cX:
	ff = *(*int32)(unsafe.Add(a, uint32(cd)))
	fg = base.B2i32(ff == h)
	if ff == h {
		aJ = fg
		goto e
	}
	if ce != 0 {
		cd = cd + 4
		ce = ce + -1
		goto cX
	}
	aJ = fg
	goto e
cW:
	jF = m.G14
	aJ = base.B2i32(h == jF)
	goto e
cU:
	ch = h + 16
	fj = cg
cY:
	jG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if g == jG {
		goto cZ
	}
	fk = fj + -1
	if fk != 0 {
		ch = ch + 4
		fj = fk
		goto cY
	}
	ci = 0
c0:
	am = *(*int32)(unsafe.Add(a, uint32(h+16+ci<<2)))
	jH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+84))
	if -1 < jI {
		goto f
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if jJ&64 == 0 {
		goto f
	}
	bm = 1
	if g == am {
		aK = bm
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cj == 0 {
		goto c1
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if fl < 1 {
		goto f
	}
	ck = cj + 16
	fm = fl
c2:
	jK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if jK == am {
		aK = bm
		goto g
	}
	fn = fm + -1
	if fn == 0 {
		goto f
	}
	ck = ck + 4
	fm = fn
	goto c2
cZ:
	cm = 1
	goto ba
g:
	cm = aK
	goto ba
c3:
	aK = 0
	goto g
f:
	fp = ci + 1
	if fp != cg {
		ci = fp
		goto c0
	}
	goto c3
c1:
	cl = g
c4:
	if cl == 0 {
		goto c5
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if fo != am {
		cl = fo
		goto c4
	}
	aK = bm
	goto g
c5:
	jL = m.G14
	if am == jL {
		aK = bm
		goto g
	}
	goto f
a3:
	cD = 0
	ar = cD
	cE = c
	cF = D
	cG = 2186
	as = g2
	at = cD
	au = cD
	goto a7
bb:
	g2 = 0
	goto a3
cI:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto c6
	}
	jR = m.G11
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_GivenExceptionMatches(m, fC, jS)
	a = m.M
	if jT == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	fD = Fn7969(m, cn)
	a = m.M
	if fD == 0 {
		goto bb
	}
	H = fD
	goto a1
cJ:
	co = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fE {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fE + 1
c7:
	fF = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fF + 1
c8:
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		goto bc
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bc:
	an = cp
	aN = co
	fI = 2
	fJ = b + 168
	goto cK
Q:
	cC = 0
	ar = cC
	cE = c
	cF = V
	cG = 2187
	as = cB
	at = cC
	au = cC
	goto a7
cL:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto c9
	}
	jY = m.G11
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_GivenExceptionMatches(m, fS, jZ)
	a = m.M
	if j0 == 0 {
		cB = bp
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	fT = Fn7969(m, cq)
	a = m.M
	if fT == 0 {
		cB = bp
		goto Q
	}
	I = fT
	goto a4
cM:
	cr = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fU {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fU + 1
da:
	fV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fV {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fV + 1
db:
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fW {
		goto bd
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fX
	if fX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	ao = cs
	aP = cr
	fY = 2
	fZ = b + 168
	goto cN
cO:
	j6 = m.Env.PyObject_GetAttr(m, Q, f6)
	a = m.M
	i = j6
	goto cP
cQ:
	f8 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[125])))
	cu = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[129])))
	j8 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, j7, cu, j8)
	a = m.M
	if aR == 0 {
		goto dc
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f9 {
		J = aR
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f9 + 1
	J = aR
be:
	kc = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[132])))
	kd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if gd == 0 {
		goto dd
	}
	ke = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, J, gc)
	a = m.M
	t = ke
de:
	bq = 2189
	if t == 0 {
		cy = J
		cz = bq
		cA = aQ
		goto ac
	}
	ge = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ge {
		goto bf
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gf
	if gf != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	kg = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[137])))
	gg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gg {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gg + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	cv = 0
	R = m.Env.PyObject_VectorcallMethod(m, ki, b+168, int32(-2147483646), cv)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gh {
		goto bg
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gi
	if gi != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bg:
	if R != 0 {
		goto dg
	}
	aT = 0
	aU = bq
	aV = t
	aW = i
	aX = cv
	goto n
ac:
	aT = cy
	aU = cz
	aV = cA
	aW = i
	aX = 0
	goto n
bh:
	cy = 0
	cz = 2189
	cA = aQ
	goto ac
dc:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto dh
	}
	j9 = m.G11
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_GivenExceptionMatches(m, ga, ka)
	a = m.M
	if kb == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	gb = Fn7969(m, cu)
	a = m.M
	if gb == 0 {
		goto bh
	}
	J = gb
	goto be
dd:
	kf = m.Env.PyObject_GetAttr(m, J, gc)
	a = m.M
	t = kf
	goto de
dg:
	gj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kj = m.G17
	if gj == kj {
		goto di
	}
	kk = m.G5
	if R != kk {
		gk = m.G1
		kl = *(*int32)(unsafe.Add(a, uint32(gj)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gk + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kl
		km = m.G10
		kn = *(*int32)(unsafe.Add(a, uint32(km)))
		ko = m.Env.PyErr_Format(m, kn, gk+24481, b)
		a = m.M
		aT = R
		aU = bq
		aV = t
		aW = i
		aX = cv
		goto n
	}
di:
	kp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kq = m.G43
	if kp == kq {
		goto dj
	}
	aS = t
	aq = 0
	gq = -2147483647
	gr = az
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	x = Fn7958(m, aS, gr, gq)
	a = m.M
	if aq == 0 {
		goto ad
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gs {
		goto ad
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gt
	if gt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ad:
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gu {
		goto bi
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gv
	if gv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bi:
	gw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gw {
		goto bj
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gx
	if gx != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bj:
	if x != 0 {
		goto dl
	}
	gy = 0
	cy = gy
	cz = bq
	cA = gy
	goto ac
dj:
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gl {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gl + 1
dm:
	gm = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gm {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gm + 1
dn:
	gn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gn {
		goto bk
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gp
	if gp != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bk:
	aS = cw
	aq = cx
	gq = 2
	gr = b + 168
	goto dk
dl:
	kr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ks = m.G20
	if kr != ks {
		goto do
	}
	gz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gz <= br {
		goto bl
	}
	if br <= gz>>1 {
		goto bl
	}
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gA + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = br + 1
	kt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(kt+br<<2))) = x
o:
	gG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gG {
		goto bm
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gH
	if gH != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bm:
	gI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gI {
		goto bn
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gJ
	if gJ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bn:
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bo:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bt == 0 {
		goto ae
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gM {
		goto ae
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gN
	if gN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ae:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gO
	bu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bu == gO {
		goto af
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gP {
		goto af
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gQ
	if gQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
af:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gR
	bv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bv == gR {
		goto ag
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gS {
		goto ag
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gT
	if gT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ag:
	gU = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = U
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gV
	if bw == gV {
		goto ah
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gW {
		goto ah
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gX
	if gX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ah:
	if q == 0 {
		goto ai
	}
	gY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gY {
		goto ai
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ
	if gZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	if r == 0 {
		goto bp
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g0 {
		goto bp
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g1
	if g1 == 0 {
		hO = Q
		hP = C
		hQ = V
		goto ap
	}
	y = Q
	W = C
	X = V
	goto c
dq:
	gE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gE {
		goto o
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gF
	if gF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto o
bq:
	aT = 0
	aU = 2188
	aV = gD
	aW = i
	aX = x
	goto n
do:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	gC = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kw, b+168, int32(-2147483646), gC)
	a = m.M
	if bs != 0 {
		goto dq
	}
	gD = gC
	goto bq
bl:
	gB = 0
	ku = m.Env.PyList_Append(m, i, x)
	a = m.M
	if ku < gB {
		gD = gB
		goto bq
	}
	goto o
bp:
	y = Q
	W = C
	X = V
	goto c
cS:
	cI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	he = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < he {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = he + 1
dr:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aZ != 0 {
		goto ds
	}
	cJ = 0
br:
	hh = K
	a0 = cJ
	a1 = cI
	goto cT
ds:
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		cJ = aZ
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hf + 1
	cJ = aZ
	goto br
bv:
	kA = *(*int32)(unsafe.Add(a, uint32(bE)))
	cM = kA
	hT = 0
	cN = bE
	hU = cK
	hV = cL
	goto an
bu:
	hS = hR + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	cM = hS
	hT = y
	cN = y
	hU = W
	hV = X
	goto an
}
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, g4, c, g5, bn, bo, bU, g6, g7, af, aW, g8, g9, ha, aX, bV int32
	var b, bW, d, bX, aY, hb, hc, hd, bY, bZ, b0, bp, he, hf, aZ, b1 int32
	var b2, b3, b4, bq, e, hg, b5, hh, b6, hi, hj, v, hk, b7, hl, b8 int32
	var hm, hn, ag, a0, a1, b9, ca, cb, am, cc, cd, ce, cf, cg, ch, ho int32
	var ci, hp, cj, hq, hr, q, hs, ck, ht, cl, hu, hv, D, cm, cn, co int32
	var cp, hw, hx, hy, hz, i, cq, cr, cs, ct, cu, hA, cv, hB, hC, hD int32
	var hE, aB, br, cw, cx, hF, cy, hG, hH, hI, hJ, hK, cz, hL, cA, hM int32
	var aC, cB, hN, cC, aD, cD, cE, cF, hO, w, a2, cG, hP, hQ, x, cH int32
	var bs, cI, cJ, cK, cL, hR, hS, hT, hU, cM, cN, hV, cO, hW, cP, hX int32
	var hY, r, hZ, cQ, h0, cR, h1, h2, E, cS, a3, cT, cU, cV, cW, h3 int32
	var h4, h5, h6, j, cX, cY, cZ, c0, c1, h7, c2, h8, h9, ia, ib, aE int32
	var bt, c3, c4, ic, c5, id, ie, ig, ih, ii, c6, ij, c7, ik, aF, c8 int32
	var il, c9, a4, da, db, dc, im, bu, in, aG, dd, de, io, ip, iq, df int32
	var y, dg, dh, ir, is, aH, di, dj, it, iu, bv, bw, dk, dl, dm, dn int32
	var do, aI, an, dp, U, dq, dr, ds, dt, du, dv, iv, bx, iw, dw, ix int32
	var iy, iz, iA, z, dx, dy, dz, a5, dA, iB, iC, iD, dB, iE, dC, iF int32
	var iG, s, iH, dD, iI, dE, iJ, iK, F, dF, dG, dH, dI, iL, iM, iN int32
	var iO, G, dJ, dK, dL, dM, iP, dN, iQ, dO, iR, iS, ah, dP, dQ, dR int32
	var dS, dT, dU, iT, dV, dW, dX, dY, iU, a6, dZ, iV, d0, t, d1, a7 int32
	var iW, iX, A, d2, by, d3, d4, d5, iY, iZ, i0, i1, d6, d7, d8, d9 int32
	var i2, i3, H, ea, eb, ec, a8, ed, i4, i5, ee, ef, eg, eh, ei, ej int32
	var i6, ek, i7, i8, i9, aJ, el, em, ja, en, jb, eo, jc, jd, B, je int32
	var ep, jf, eq, jg, jh, ai, a9, ba, er, es, et, ao, eu, ev, ew, ex int32
	var ey, ez, ji, eA, jj, eB, jk, jl, u, jm, eC, jn, eD, jo, jp, I int32
	var eE, eF, eG, eH, jq, jr, js, jt, k, eI, eJ, eK, eL, eM, ju, eN int32
	var jv, jw, jx, jy, aK, bz, eO, eP, jz, eQ, jA, jB, jC, jD, jE, eR int32
	var jF, eS, jG, aL, eT, jH, eU, aM, eV, eW, eX, jI, bA, jJ, aN, eY int32
	var eZ, jK, jL, jM, e0, J, jN, e1, jO, e2, jP, jQ, K, e3, e4, jR int32
	var jS, bB, bC, e5, e6, e7, e8, aO, e9, ap, fa, fb, fc, fd, fe, ff int32
	var fg, fh, bb, jT, bc, fi, jU, jV, jW, fj, jX, fk, jY, jZ, n, fl int32
	var j0, j1, aq, bD, fm, fn, fo, j2, j3, j4, j5, j6, j7, j8, j9, fp int32
	var fq, ka, ar, V, fr, fs, kb, ft, kc, fu, kd, ke, fv, fw, fx, fy int32
	var fz, bE, kf, kg, bd, fA, fB, fC, fD, fE, bF, kh, ki, o, fF, fG int32
	var kj, kk, kl, km, fH, fI, kn, ko, C, kp, fJ, kq, fK, kr, ks, L int32
	var fL, fM, kt, ku, bG, bH, fN, fO, fP, fQ, bI, fR, aP, fS, as, fT int32
	var fU, fV, be, fW, fX, bJ, fY, fZ, f0, f1, f2, f3, kv, f4, kw, kx int32
	var ky, aQ, f5, f6, f7, bf, kz, bg, f8, kA, kB, kC, f9, kD, ga, kE int32
	var kF, p, gb, kG, kH, at, bK, gc, gd, ge, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, gf, gg, kQ, au, gh, W, gi, gj, kR, gk, kS, gl, kT, kU int32
	var gm, gn, gp, gq, bL, X, Y, Z, gr, gs, gt, kV, kW, l, gu, gv int32
	var gw, gx, gy, kX, kY, kZ, k0, gz, gA, gB, bh, gC, k1, k2, f, g int32
	var h, gD, bM, bN, bO, gE, N, O, P, gF, Q, aa, ab, ac, ad, gG int32
	var gH, aR, bP, bQ, bR, bS, gI, gJ, bi, bj, bk, bl, av, aw, ax, ay int32
	var gK, gL, aj, ak, al, aS, aT, aU, gM, gN, az, aA, gO, gP, gQ, R int32
	var S, T, gR, gS, gT, gU, gV, gW, ae, bm, gX, gY, gZ, aV int32
	var k3, k4, k5, g0, g1, k6, k7, g2, g3 int64
	var k8, k9 float64
	_, _ = ha, hd
	bT = 0
	g4 = m.G0
	c = g4 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bT
	g5 = m.G1
	k3 = *(*int64)(unsafe.Add(a, uint32(g5)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = k3
	if l3 == bT {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto f
	}
	if bn == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 74988
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + 98896
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, aY+98279, c)
	a = m.M
f:
	gZ = m.G1
	Fn8378(m, gZ+74957, 365, gZ+1789)
	a = m.M
	aV = 0
o:
	m.G0 = c + 64
	return aV
j:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bm == 0 {
		aV = ae
		goto o
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gX {
		aV = ae
		goto o
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gY
	if gY != 0 {
		aV = ae
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aV = ae
	goto o
bf:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b0 + 1
bg:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bp
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aZ = m.Env.PyObject_VectorcallMethod(m, hf, c+56, int32(-2147483647), bp)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	if aZ != 0 {
		goto bh
	}
	f = 369
	g = 0
	h = bp
a:
	gD = m.G1
	Fn8378(m, gD+74957, f, gD+1789)
	a = m.M
	gP = g
	gQ = h
bi:
	R = 0
	S = gP
	T = gQ
k:
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto O
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gS
	if gS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if S == 0 {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gT {
		goto v
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gU
	if gU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if T == 0 {
		ae = R
		goto j
	}
	gV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gV {
		ae = R
		goto j
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gW
	if gW != 0 {
		ae = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ae = R
	goto j
bj:
	if af == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
w:
	bW = 0
	d = m.Env.PyList_New(m, bW)
	a = m.M
	if d != 0 {
		goto bf
	}
	bX = m.G1
	Fn8378(m, bX+74957, 367, bX+1789)
	a = m.M
	ae = bW
	goto j
L:
	if l2 != 1 {
		goto be
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	b = aX
	goto w
M:
	g6 = m.G1
	g7 = Fn8419(m, l3, l1+l2<<2, c+56, c+52, l2, bn, g6+74988)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if g7 < 0 {
		goto bj
	}
	if l2 != 0 {
		b = af
		goto w
	}
	if af != 0 {
		b = af
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aW + 74988
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aW + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW + 98896
	g8 = m.G10
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, aW+98279, c+32)
	a = m.M
	goto f
bd:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bU + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bo
	goto M
g:
	gO = m.G1
	Fn8378(m, gO+74957, aA, gO+1789)
	a = m.M
	gP = e
	gQ = az
	goto bi
x:
	gM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gM {
		az = aS
		aA = aT
		goto g
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gN
	if gN != 0 {
		az = aS
		aA = aT
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	az = aS
	aA = aT
	goto g
h:
	if al == 0 {
		az = aj
		aA = ak
		goto g
	}
	aS = aj
	aT = ak
	aU = al
	goto x
p:
	gK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gK {
		aj = aw
		ak = ax
		al = ay
		goto h
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gL
	if gL != 0 {
		aj = aw
		ak = ax
		al = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	aj = aw
	ak = ax
	al = ay
	goto h
y:
	if bi == 0 {
		aj = bj
		ak = bk
		al = bl
		goto h
	}
	av = bi
	aw = bj
	ax = bk
	ay = bl
	goto p
z:
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gI {
		goto P
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gJ
	if gJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	bi = bP
	bj = bR
	bk = bQ
	bl = bS
	goto y
d:
	gG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gG {
		goto Q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gH
	if gH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if aa != 0 {
		goto bm
	}
	aj = ac
	ak = ab
	al = ad
	goto h
b:
	gF = 0
	Q = N
	aa = gF
	ab = O
	ac = P
	ad = gF
	goto d
A:
	gE = 0
	Q = bM
	aa = bN
	ab = bO
	ac = gE
	ad = gE
	goto d
bh:
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	bq = c + 60
	e = 0
q:
	hg = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[140])))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if b6 == 0 {
		goto bn
	}
	hi = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	v = hi
bo:
	if v != 0 {
		goto bp
	}
	f = 370
	g = e
	h = 0
	goto a
bq:
	f = 388
	g = l
	h = gw
	goto a
bn:
	hj = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	v = hj
	goto bo
bp:
	hk = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[141])))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if b8 == 0 {
		goto br
	}
	hm = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, b, b7)
	a = m.M
	ag = hm
bs:
	a0 = 370
	a1 = 0
	if ag == a1 {
		N = v
		O = a0
		P = a1
		goto b
	}
	b9 = m.Env.PyObject_Size(m, ag)
	a = m.M
	if b9 != -1 {
		goto bt
	}
	Q = v
	aa = ag
	ab = a0
	ac = a1
	ad = 0
	goto d
br:
	hn = m.Env.PyObject_GetAttr(m, b, b7)
	a = m.M
	ag = hn
	goto bs
bt:
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	am = m.Env.PyLong_FromSsize_t(m, b9)
	a = m.M
	if am == 0 {
		N = v
		O = a0
		P = a1
		goto b
	}
	cc = 0
	cd = Fn8448(m, v, am)
	a = m.M
	if !(cc <= cd) {
		Q = v
		aa = am
		ab = a0
		ac = cc
		ad = 0
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	if cd == 0 {
		goto i
	}
	ho = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[141])))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if cj == 0 {
		goto bu
	}
	hq = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, b, ci)
	a = m.M
	q = hq
bv:
	if q != 0 {
		goto bw
	}
	f = 372
	g = e
	h = 0
	goto a
e:
	gs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gs {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = gs + 1
bx:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gt
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	l = m.Env.PyObject_VectorcallMethod(m, kW, c+56, int32(-2147483647), gt)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gu {
		goto V
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gv
	if gv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
V:
	gw = 0
	if l != 0 {
		goto by
	}
	f = 386
	g = e
	h = gw
	goto a
c:
	gr = 0
	aR = X
	bP = gr
	bQ = Y
	bR = gr
	bS = Z
	goto z
B:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto e
l:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kz = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[142])))
	if f7 <= bf {
		goto W
	}
	if bf <= f7>>1 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf + 1
	kA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kA+bf<<2))) = bg
bA:
	kC = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[140])))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if ga == 0 {
		goto bB
	}
	kE = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, b, f9)
	a = m.M
	p = kE
bC:
	if p != 0 {
		goto bD
	}
	f = 376
	g = e
	h = 0
	goto a
X:
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f1 {
		goto Y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if f0 != 0 {
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f3 <= kv>>1 {
		goto bE
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f4
	kw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+f4<<2)))
	aQ = kx
bF:
	if aQ != 0 {
		goto bG
	}
	f = 374
	g = e
	h = cL
	goto a
C:
	az = 0
	aA = 379
	goto g
Z:
	fY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fY {
		goto e
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fZ
	if fZ == 0 {
		bL = z
		goto B
	}
	goto e
i:
	ja = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[140])))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eo == 0 {
		goto bH
	}
	jc = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, b, en)
	a = m.M
	B = jc
bI:
	if B == 0 {
		goto aa
	}
	je = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[141])))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eq == 0 {
		goto bJ
	}
	jg = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, b, ep)
	a = m.M
	ai = jg
bK:
	a9 = 390
	ba = 0
	if ai == ba {
		N = B
		O = a9
		P = ba
		goto b
	}
	er = m.Env.PyObject_Size(m, ai)
	a = m.M
	if er != -1 {
		goto bL
	}
	Q = B
	aa = ai
	ab = a9
	ac = ba
	ad = 0
	goto d
bu:
	hr = m.Env.PyObject_GetAttr(m, b, ci)
	a = m.M
	q = hr
	goto bv
bw:
	hs = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[140])))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if cl == 0 {
		goto bM
	}
	hu = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	D = hu
bN:
	if D != 0 {
		goto bO
	}
	X = q
	Y = 372
	Z = 0
	goto c
bM:
	hv = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	D = hv
	goto bN
bO:
	cm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+52))
	co = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	if co == 0 {
		goto ab
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto ab
	}
	hw = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, q, D)
	a = m.M
	i = hw
ac:
	if i != 0 {
		goto bP
	}
	bM = D
	bN = q
	bO = 372
	goto A
ab:
	if cn == 0 {
		goto bQ
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if hx != 0 {
		hy = Fn8460(m, q, D)
		a = m.M
		i = hy
		goto ac
	}
bQ:
	hz = Fn8461(m, q, D)
	a = m.M
	i = hz
	goto ac
bP:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto ae
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cu = 1
	hA = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[142])))
	if i == cv {
		aD = cu
		goto D
	}
	hB = m.G5
	if i == hB {
		goto af
	}
	hC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G17
	if hC != hD {
		goto bR
	}
	hE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hE != 1 {
		goto af
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	br = aB & 32
	cw = int32(uint32(aB)>>2) & 7
	if cw == 1 {
		goto bS
	}
	if cw != 2 {
		goto bT
	}
	if br == 0 {
		goto bU
	}
	if aB&64 != 0 {
		goto bV
	}
	cx = 28
bW:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(i+cx))))
	aC = hF
r:
	if aC == 46 {
		aD = cu
		goto D
	}
af:
	aD = 0
D:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	if aD == 0 {
		goto bX
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF == 0 {
		goto l
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(hO+cF<<2+-4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 1
	if a2 == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 2
ah:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cG
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	x = m.Env.PyObject_VectorcallMethod(m, hQ, c+56, int32(-2147483647), cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto E
	}
	bs = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		cJ = bs
		goto bY
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI
bY:
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	cL = 0
	if x != 0 {
		goto bZ
	}
	f = 373
	g = e
	h = cL
	goto a
bR:
	cB = 0
	hN = m.Env.PyObject_RichCompare(m, i, cv, int32(2))
	a = m.M
	cC = Fn8437(m, hN)
	a = m.M
	if cB <= cC {
		aD = cC
		goto D
	}
	bi = i
	bj = 0
	bk = 372
	bl = cB
	goto y
bT:
	if br == 0 {
		goto b0
	}
	if aB&64 != 0 {
		goto b1
	}
	cz = 28
b2:
	cA = i + cz
b3:
	hM = *(*int32)(unsafe.Add(a, uint32(cA)))
	aC = hM
	goto r
bU:
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	aC = hK
	goto r
bS:
	if br == 0 {
		goto b4
	}
	if aB&64 != 0 {
		goto b5
	}
	cy = 28
b6:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(i+cy))))
	aC = hG
	goto r
bV:
	cx = 20
	goto bW
b4:
	hH = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	aC = hI
	goto r
b5:
	cy = 20
	goto b6
b0:
	hL = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cA = hL
	goto b3
b1:
	cz = 20
	goto b2
bX:
	hV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[141])))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if cP == 0 {
		goto b7
	}
	hX = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b, cO)
	a = m.M
	r = hX
b8:
	if r != 0 {
		goto b9
	}
	f = 378
	g = e
	h = 0
	goto a
bZ:
	hR = m.G31
	if x == hR {
		goto ai
	}
	hS = m.G30
	if x == hS {
		goto ai
	}
	hT = m.G5
	if x != hT {
		goto ca
	}
ai:
	hU = m.G31
	f0 = base.B2i32(x == hU)
	goto X
ca:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if cM <= cN {
		f0 = cN
		goto X
	}
	bi = x
	bj = 0
	bk = 373
	bl = cM
	goto y
b7:
	hY = m.Env.PyObject_GetAttr(m, b, cO)
	a = m.M
	r = hY
	goto b8
b9:
	hZ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[140])))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if cR == 0 {
		goto cb
	}
	h1 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, b, cQ)
	a = m.M
	E = h1
cc:
	cS = 378
	a3 = 0
	if E == a3 {
		X = r
		Y = cS
		Z = a3
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+52))
	cV = *(*int32)(unsafe.Add(a, uint32(cT)+56))
	if cV == 0 {
		goto aj
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if cW == 0 {
		goto aj
	}
	h3 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, r, E)
	a = m.M
	j = h3
ak:
	if j != 0 {
		goto cd
	}
	aR = r
	bP = E
	bQ = cS
	bR = 0
	bS = a3
	goto z
cb:
	h2 = m.Env.PyObject_GetAttr(m, b, cQ)
	a = m.M
	E = h2
	goto cc
aj:
	if cU == 0 {
		goto ce
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if h4 != 0 {
		h5 = Fn8460(m, r, E)
		a = m.M
		j = h5
		goto ak
	}
ce:
	h6 = Fn8461(m, r, E)
	a = m.M
	j = h6
	goto ak
cd:
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cX {
		goto al
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cY
	if cY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	c1 = 1
	h7 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[144])))
	if j == c2 {
		a4 = c1
		goto F
	}
	h8 = m.G5
	if j == h8 {
		goto an
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ia = m.G17
	if h9 != ia {
		goto cf
	}
	ib = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ib != 1 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bt = aE & 32
	c3 = int32(uint32(aE)>>2) & 7
	if c3 == 1 {
		goto cg
	}
	if c3 != 2 {
		goto ch
	}
	if bt == 0 {
		goto ci
	}
	if aE&64 != 0 {
		goto cj
	}
	c4 = 28
ck:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(j+c4))))
	aF = ic
s:
	if aF == 34 {
		a4 = c1
		goto F
	}
an:
	a4 = 0
F:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if a4 == 0 {
		goto cl
	}
	dc = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[145])))
	bu = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[146])))
	in = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, im, bu, in)
	a = m.M
	if aG == 0 {
		goto cm
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dd {
		y = aG
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dd + 1
	y = aG
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dg {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dg + 1
cn:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dh
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aH = m.Env.PyObject_VectorcallMethod(m, is, c+56, int32(-2147483647), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < di {
		goto aq
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	if dj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aq:
	if aH != 0 {
		goto co
	}
	X = y
	Y = 379
	Z = a3
	goto c
cf:
	c8 = 0
	il = m.Env.PyObject_RichCompare(m, j, c2, int32(2))
	a = m.M
	c9 = Fn8437(m, il)
	a = m.M
	if c8 <= c9 {
		a4 = c9
		goto F
	}
	N = j
	O = 378
	P = c8
	goto b
ch:
	if bt == 0 {
		goto cp
	}
	if aE&64 != 0 {
		goto cq
	}
	c6 = 28
cr:
	c7 = j + c6
cs:
	ik = *(*int32)(unsafe.Add(a, uint32(c7)))
	aF = ik
	goto s
ci:
	ih = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(ih))))
	aF = ii
	goto s
cg:
	if bt == 0 {
		goto ct
	}
	if aE&64 != 0 {
		goto cu
	}
	c5 = 28
cv:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(j+c5))))
	aF = id
	goto s
cj:
	c4 = 20
	goto ck
ct:
	ie = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	aF = ig
	goto s
cu:
	c5 = 20
	goto cv
cp:
	ij = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c7 = ij
	goto cs
cq:
	c6 = 20
	goto cr
cl:
	iD = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[141])))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dC == 0 {
		goto cw
	}
	iF = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, b, dB)
	a = m.M
	s = iF
cx:
	if s != 0 {
		goto cy
	}
	f = 380
	g = e
	h = 0
	goto a
cm:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto cz
	}
	io = m.G11
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, de, ip)
	a = m.M
	if iq == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	df = Fn8384(m, bu)
	a = m.M
	if df == 0 {
		goto C
	}
	y = df
	goto ap
co:
	it = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iu = m.G43
	if it == iu {
		goto cA
	}
	do = -2147483647
	aI = y
	an = 0
	dp = bq
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = an
	U = Fn8385(m, aI, dp, do)
	a = m.M
	if an == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ar:
	du = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
as:
	if U == 0 {
		goto C
	}
	iv = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[148])))
	iw = m.G5
	if bx == iw {
		goto cC
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(dw)+84))
	iy = m.G17
	if dw == iy {
		goto at
	}
	if ix&268435456 == 0 {
		goto at
	}
cC:
	iz = m.Env.PyNumber_Remainder(m, bx, U)
	a = m.M
	z = iz
cD:
	if z != 0 {
		goto cE
	}
	N = U
	O = 379
	P = 0
	goto b
cA:
	bv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dk {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dk + 1
cF:
	dl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dl {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dl + 1
cG:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto au
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	do = 2
	aI = bv
	an = bw
	dp = c + 56
	goto cB
at:
	iA = m.Env.PyUnicode_Format(m, bx, U)
	a = m.M
	z = iA
	goto cD
cE:
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto av
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dz <= a5 {
		goto aw
	}
	if a5 <= dz>>1 {
		goto aw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dA + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	iB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iB+a5<<2))) = z
	goto Z
aw:
	iC = m.Env.PyList_Append(m, d, z)
	a = m.M
	if iC != -1 {
		goto Z
	}
	X = z
	Y = 379
	Z = 0
	goto c
cw:
	iG = m.Env.PyObject_GetAttr(m, b, dB)
	a = m.M
	s = iG
	goto cx
cy:
	iH = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[140])))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if dE == 0 {
		goto cI
	}
	iJ = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, b, dD)
	a = m.M
	F = iJ
cJ:
	if F != 0 {
		goto cK
	}
	X = s
	Y = 380
	Z = 0
	goto c
cI:
	iK = m.Env.PyObject_GetAttr(m, b, dD)
	a = m.M
	F = iK
	goto cJ
cK:
	dF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+56))
	if dH == 0 {
		goto ax
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if dI == 0 {
		goto ax
	}
	iL = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, s, F)
	a = m.M
	G = iL
ay:
	if G != 0 {
		goto cL
	}
	bM = F
	bN = s
	bO = 380
	goto A
ax:
	if dG == 0 {
		goto cM
	}
	iM = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	if iM != 0 {
		iN = Fn8460(m, s, F)
		a = m.M
		G = iN
		goto ay
	}
cM:
	iO = Fn8461(m, s, F)
	a = m.M
	G = iO
	goto ay
cL:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dL {
		goto aA
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	if dM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	iP = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[149])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dO == 0 {
		goto cN
	}
	iR = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, b, dN)
	a = m.M
	ah = iR
cO:
	if ah != 0 {
		goto cP
	}
	aS = 0
	aT = 380
	aU = G
	goto x
cN:
	iS = m.Env.PyObject_GetAttr(m, b, dN)
	a = m.M
	ah = iS
	goto cO
cP:
	dP = 0
	dQ = m.Env.PySequence_Contains(m, ah, G)
	a = m.M
	if !(dP <= dQ) {
		Q = ah
		aa = 0
		ab = 380
		ac = dP
		ad = G
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto aB
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dS
	if dS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dT {
		goto aC
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dU
	if dU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	if dQ != 1 {
		goto cQ
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iT == 0 {
		goto i
	}
	dV = 381
	dW = -1
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = dX + dW
	if uint32(dX) <= uint32(dY) {
		goto cR
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(iU+dY<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dZ {
		d0 = a6
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dZ + 1
	t = a6
cS:
	if t != 0 {
		goto cT
	}
	f = dV
	g = e
	h = 0
	goto a
aE:
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	if eg != 0 {
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ej <= i6>>1 {
		goto cU
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ek
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+ek<<2)))
	aJ = i8
cV:
	if aJ != 0 {
		goto cW
	}
	f = 382
	g = e
	h = a7
	goto a
cQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d8 + 1
cX:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d9
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	H = m.Env.PyObject_VectorcallMethod(m, i3, c+56, int32(-2147483647), d9)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ea {
		goto aG
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	if eb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aG:
	if H != 0 {
		goto cY
	}
	az = 0
	aA = 385
	goto g
cT:
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d1 + 1
cZ:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a7
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	A = m.Env.PyObject_VectorcallMethod(m, iX, c+56, int32(-2147483647), a7)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto H
	}
	by = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		d4 = by
		goto c0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto H
	}
	d4 = d3
c0:
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if A == 0 {
		f = dV
		g = e
		h = a7
		goto a
	}
	iY = m.G31
	if A == iY {
		goto aH
	}
	iZ = m.G30
	if A == iZ {
		goto aH
	}
	i0 = m.G5
	if A != i0 {
		goto c1
	}
aH:
	i1 = m.G31
	eg = base.B2i32(A == i1)
	goto aE
aD:
	t = d0
	goto cS
cR:
	iV = Fn8428(m, d, dW)
	a = m.M
	d0 = iV
	goto aD
c1:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if d6 <= d7 {
		eg = d7
		goto aE
	}
	N = A
	O = 381
	P = d6
	goto b
cY:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ec <= a8 {
		goto aI
	}
	if a8 <= ec>>1 {
		goto aI
	}
	ed = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ed {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ed + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8 + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+a8<<2))) = H
c3:
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto e
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef == 0 {
		bL = H
		goto B
	}
	goto e
aI:
	i5 = m.Env.PyList_Append(m, d, H)
	a = m.M
	if i5 != -1 {
		goto c3
	}
	N = H
	O = 385
	P = 0
	goto b
cW:
	el = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < el {
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = em
	if em != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto i
cU:
	i9 = Fn8476(m, d)
	a = m.M
	aJ = i9
	goto cV
bH:
	jd = m.Env.PyObject_GetAttr(m, b, en)
	a = m.M
	B = jd
	goto bI
aa:
	f = 390
	g = e
	h = 0
	goto a
bJ:
	jh = m.Env.PyObject_GetAttr(m, b, ep)
	a = m.M
	ai = jh
	goto bK
bL:
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aJ:
	ao = m.Env.PyLong_FromSsize_t(m, er)
	a = m.M
	if ao == 0 {
		N = B
		O = a9
		P = ba
		goto b
	}
	eu = 0
	ev = Fn8435(m, B, ao)
	a = m.M
	if !(eu <= ev) {
		Q = B
		aa = ao
		ab = a9
		ac = eu
		ad = 0
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto aK
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	ey = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ey {
		goto aL
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ez
	if ez != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aL:
	if ev != 0 {
		goto aM
	}
	ji = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[141])))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if eB == 0 {
		goto c4
	}
	jk = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, b, eA)
	a = m.M
	u = jk
c5:
	if u == 0 {
		goto aa
	}
	jm = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[140])))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if eD == 0 {
		goto c6
	}
	jo = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, b, eC)
	a = m.M
	I = jo
c7:
	if I != 0 {
		goto c8
	}
	X = u
	Y = 390
	Z = 0
	goto c
aN:
	f = 391
	g = e
	h = 0
	goto a
c9:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jT = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[151])))
	if fh <= bb {
		goto aO
	}
	if bb <= fh>>1 {
		goto aO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fi {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fi + 1
da:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	jU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jU+bb<<2))) = bc
db:
	jW = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[140])))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if fk == 0 {
		goto dc
	}
	jY = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, b, fj)
	a = m.M
	n = jY
dd:
	if n != 0 {
		goto de
	}
	f = 394
	g = e
	h = 0
	goto a
aM:
	eX = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[145])))
	bA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[152])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jI, bA, jJ)
	a = m.M
	if aN == 0 {
		goto df
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eY {
		J = aN
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY + 1
	J = aN
aP:
	jN = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[153])))
	jO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if e2 == 0 {
		goto dg
	}
	jP = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, J, e1)
	a = m.M
	K = jP
dh:
	if K != 0 {
		goto di
	}
	X = J
	Y = 391
	Z = 0
	goto c
c4:
	jl = m.Env.PyObject_GetAttr(m, b, eA)
	a = m.M
	u = jl
	goto c5
c6:
	jp = m.Env.PyObject_GetAttr(m, b, eC)
	a = m.M
	I = jp
	goto c7
c8:
	eE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+52))
	eG = *(*int32)(unsafe.Add(a, uint32(eE)+56))
	if eG == 0 {
		goto aQ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if eH == 0 {
		goto aQ
	}
	jq = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, u, I)
	a = m.M
	k = jq
aR:
	if k != 0 {
		goto dj
	}
	bM = I
	bN = u
	bO = 390
	goto A
aQ:
	if eF == 0 {
		goto dk
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	if jr != 0 {
		js = Fn8460(m, u, I)
		a = m.M
		k = js
		goto aR
	}
dk:
	jt = Fn8461(m, u, I)
	a = m.M
	k = jt
	goto aR
dj:
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		goto aS
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aS:
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto aT
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aT:
	eM = 0
	ju = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[151])))
	if k == eN {
		aM = eM
		goto t
	}
	jv = m.G5
	if k != jv {
		goto dl
	}
	aM = 1
t:
	eV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eV {
		goto aU
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eW
	if eW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	if aM == 0 {
		goto c9
	}
	goto aM
dl:
	jw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jx = m.G17
	if jw != jx {
		goto dm
	}
	jy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jy != 1 {
		goto dn
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bz = aK & 32
	eO = int32(uint32(aK)>>2) & 7
	if eO == 1 {
		goto do
	}
	if eO != 2 {
		goto dp
	}
	if bz == 0 {
		goto dq
	}
	if aK&64 != 0 {
		goto dr
	}
	eP = 28
ds:
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(k+eP))))
	aL = jz
u:
	if aL == 64 {
		aM = eM
		goto t
	}
dn:
	aM = 1
	goto t
dm:
	eT = 0
	jH = m.Env.PyObject_RichCompare(m, k, eN, int32(3))
	a = m.M
	eU = Fn8437(m, jH)
	a = m.M
	if eU < eT {
		aj = eT
		ak = 390
		al = k
		goto h
	}
	aM = eU
	goto t
dp:
	if bz == 0 {
		goto dt
	}
	if aK&64 != 0 {
		goto du
	}
	eR = 28
dv:
	eS = k + eR
dw:
	jG = *(*int32)(unsafe.Add(a, uint32(eS)))
	aL = jG
	goto u
dq:
	jD = *(*int32)(unsafe.Add(a, uint32(k)+28))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(jD))))
	aL = jE
	goto u
do:
	if bz == 0 {
		goto dx
	}
	if aK&64 != 0 {
		goto dy
	}
	eQ = 28
dz:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(k+eQ))))
	aL = jA
	goto u
dr:
	eP = 20
	goto ds
dx:
	jB = *(*int32)(unsafe.Add(a, uint32(k)+28))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	aL = jC
	goto u
dy:
	eQ = 20
	goto dz
dt:
	jF = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eS = jF
	goto dw
du:
	eR = 20
	goto dv
df:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto dA
	}
	jK = m.G11
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, eZ, jL)
	a = m.M
	if jM == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	e0 = Fn8384(m, bA)
	a = m.M
	if e0 == 0 {
		goto aN
	}
	J = e0
	goto aP
dg:
	jQ = m.Env.PyObject_GetAttr(m, J, e1)
	a = m.M
	K = jQ
	goto dh
di:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e3 {
		goto aV
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e4
	if e4 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aV:
	jR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jS = m.G43
	if jR == jS {
		goto dB
	}
	aO = K
	e9 = -2147483647
	ap = 0
	fa = bq
dC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ap
	fb = Fn8385(m, aO, fa, e9)
	a = m.M
	if ap == 0 {
		goto I
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fc {
		goto I
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fd
	if fd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	fe = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fe {
		goto aW
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ff
	if ff != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aW:
	fg = 0
	if fb != 0 {
		R = fb
		S = e
		T = fg
		goto k
	}
	f = 391
	g = e
	h = fg
	goto a
dB:
	bB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < e5 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = e5 + 1
dD:
	e6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < e6 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = e6 + 1
dE:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto aX
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aX:
	aO = bB
	e9 = 2
	ap = bC
	fa = c + 56
	goto dC
aO:
	jV = m.Env.PyList_Append(m, d, bc)
	a = m.M
	if jV != -1 {
		goto db
	}
	f = 393
	g = e
	h = 0
	goto a
dc:
	jZ = m.Env.PyObject_GetAttr(m, b, fj)
	a = m.M
	n = jZ
	goto dd
de:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j0 = m.G36
	j1 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[154])))
	if fl != j0 {
		goto dF
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bD&1 == 0 {
		goto dG
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fm {
		V = aq
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fm + 1
	V = aq
aY:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto aZ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aZ:
	kb = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[140])))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if fu == 0 {
		goto dH
	}
	kd = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, b, ft, V)
	a = m.M
	fv = kd
dI:
	fw = 0
	if fw <= fv {
		goto dJ
	}
	av = V
	aw = fw
	ax = 394
	ay = 0
	goto p
m:
	if ar != 0 {
		V = ar
		goto aY
	}
	aS = 0
	aT = 394
	aU = n
	goto x
dK:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if fn != 0 {
		goto dL
	}
	fq = fp
dM:
	ka = m.Env.PyLong_FromLong(m, fq+1)
	a = m.M
	ar = ka
	goto m
dF:
	j7 = m.G35
	if fl != j7 {
		goto dN
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	j8 = m.Env.PyFloat_FromDouble(m, base.F64_add(k8, float64(1)))
	a = m.M
	ar = j8
	goto m
dG:
	fn = bD & 2
	fo = int32(uint32(bD) >> 3)
	if fo == 1 {
		goto dK
	}
	if fo != 2 {
		goto dO
	}
	k4 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	k5 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	g0 = k4<<30 | k5
	if fn != 0 {
		goto dP
	}
	g1 = g0
dQ:
	j2 = m.Env.PyLong_FromLongLong(m, g1+1)
	a = m.M
	ar = j2
	goto m
dO:
	j3 = m.G36
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+48))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, n, aq)
	a = m.M
	ar = j6
	goto m
dP:
	g1 = 0 - g0
	goto dQ
dN:
	j9 = m.Env.PyNumber_InPlaceAdd(m, n, aq)
	a = m.M
	ar = j9
	goto m
dL:
	fq = 0 - fp
	goto dM
dH:
	ke = m.Env.PyObject_SetAttr(m, b, ft, V)
	a = m.M
	fv = ke
	goto dI
dJ:
	fx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fx {
		goto a0
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fy
	if fy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fz {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fz + 1
dR:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bE
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	bd = m.Env.PyObject_VectorcallMethod(m, kg, c+56, int32(-2147483647), bE)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fA {
		goto a1
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	if fB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a1:
	if bd == 0 {
		f = 395
		g = e
		h = bE
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fC {
		goto a2
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fD
	if fD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a2:
	fE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fE {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fE + 1
dS:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bF
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	o = m.Env.PyObject_VectorcallMethod(m, ki, c+56, int32(-2147483647), bF)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fF {
		goto a3
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	if fG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a3:
	if o == 0 {
		f = 396
		g = e
		h = bF
		goto a
	}
	kj = m.G31
	if o == kj {
		goto a4
	}
	kk = m.G30
	if o == kk {
		goto a4
	}
	kl = m.G5
	if o != kl {
		goto dT
	}
a4:
	km = m.G31
	fI = base.B2i32(o == km)
dU:
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[152])))
	C = Fn8375(m, ko)
	a = m.M
	if fI != 0 {
		goto dV
	}
	if C == 0 {
		goto dW
	}
	R = C
	S = e
	T = o
	goto k
J:
	f = bJ
	g = e
	h = o
	goto a
dT:
	fH = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= fH {
		fI = fH
		goto dU
	}
	bJ = 397
	goto J
a5:
	bJ = 401
	goto J
dW:
	bJ = 400
	goto J
dV:
	if C == 0 {
		goto a5
	}
	kp = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[153])))
	kq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fK == 0 {
		goto dX
	}
	kr = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, C, fJ)
	a = m.M
	L = kr
dY:
	if L != 0 {
		goto dZ
	}
	N = C
	O = 401
	P = o
	goto b
dX:
	ks = m.Env.PyObject_GetAttr(m, C, fJ)
	a = m.M
	L = ks
	goto dY
dZ:
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		goto a6
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	kt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ku = m.G43
	if kt == ku {
		goto d0
	}
	bI = 0
	fR = -2147483647
	aP = L
	fS = bq
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bI
	as = Fn8385(m, aP, fS, fR)
	a = m.M
	Fn8364(m, bI)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		goto a7
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fU
	if fU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a7:
	if as == 0 {
		goto a5
	}
	fV = 0
	be = Fn8436(m, as, o, fV)
	a = m.M
	if be != 0 {
		goto d2
	}
	av = as
	aw = o
	ax = 401
	ay = fV
	goto p
d0:
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fN {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fN + 1
d3:
	fO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fO {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fO + 1
d4:
	fP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fP {
		goto a8
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fQ
	if fQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a8:
	bI = bH
	fR = 2
	aP = bG
	fS = c + 56
	goto d1
d2:
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if !(fW <= 1073741823) {
		R = be
		S = e
		T = o
		goto k
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		R = be
		S = e
		T = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	R = be
	S = e
	T = o
	goto k
bE:
	ky = Fn8476(m, d)
	a = m.M
	aQ = ky
	goto bF
bG:
	f5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f5 {
		goto l
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f6
	if f6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto l
W:
	kB = m.Env.PyList_Append(m, d, bg)
	a = m.M
	if kB != -1 {
		goto bA
	}
	f = 375
	g = e
	h = 0
	goto a
bB:
	kF = m.Env.PyObject_GetAttr(m, b, f9)
	a = m.M
	p = kF
	goto bC
bD:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kG = m.G36
	kH = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[154])))
	if gb != kG {
		goto d5
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bK&1 == 0 {
		goto d6
	}
	gc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gc {
		W = at
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gc + 1
	W = at
a9:
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gi {
		goto ba
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gj
	if gj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ba:
	kR = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[140])))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(kS)+76))
	if gl == 0 {
		goto d7
	}
	kT = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, b, gk, W)
	a = m.M
	gm = kT
d8:
	gn = 0
	if gn <= gm {
		goto d9
	}
	X = W
	Y = 376
	Z = gn
	goto c
n:
	if au != 0 {
		W = au
		goto a9
	}
	gh = 0
	av = p
	aw = gh
	ax = 376
	ay = gh
	goto p
ea:
	gf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gd != 0 {
		goto eb
	}
	gg = gf
ec:
	kQ = m.Env.PyLong_FromLong(m, gg+1)
	a = m.M
	au = kQ
	goto n
d5:
	kN = m.G35
	if gb != kN {
		goto ed
	}
	k9 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	kO = m.Env.PyFloat_FromDouble(m, base.F64_add(k9, float64(1)))
	a = m.M
	au = kO
	goto n
d6:
	gd = bK & 2
	ge = int32(uint32(bK) >> 3)
	if ge == 1 {
		goto ea
	}
	if ge != 2 {
		goto ee
	}
	k6 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	k7 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	g2 = k6<<30 | k7
	if gd != 0 {
		goto ef
	}
	g3 = g2
eg:
	kI = m.Env.PyLong_FromLongLong(m, g3+1)
	a = m.M
	au = kI
	goto n
ee:
	kJ = m.G36
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+48))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, p, at)
	a = m.M
	au = kM
	goto n
ef:
	g3 = 0 - g2
	goto eg
ed:
	kP = m.Env.PyNumber_InPlaceAdd(m, p, at)
	a = m.M
	au = kP
	goto n
eb:
	gg = 0 - gf
	goto ec
d7:
	kU = m.Env.PyObject_SetAttr(m, b, gk, W)
	a = m.M
	gm = kU
	goto d8
d9:
	gp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gp {
		goto e
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gq
	if gq != 0 {
		goto e
	}
	bL = W
	goto B
by:
	if e == 0 {
		goto K
	}
	gx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gx {
		goto K
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gy
	if gy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if aD != 0 {
		e = l
		goto q
	}
	kX = m.G31
	if l == kX {
		goto bb
	}
	kY = m.G30
	if l == kY {
		goto bb
	}
	kZ = m.G5
	if l != kZ {
		goto eh
	}
bb:
	k0 = m.G31
	gA = base.B2i32(l == k0)
ei:
	if gA == 0 {
		e = l
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gB <= bh {
		goto bc
	}
	if bh <= gB>>1 {
		goto bc
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gC + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh + 1
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(k1+bh<<2))) = l
	e = l
	goto q
eh:
	gz = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= gz {
		gA = gz
		goto ei
	}
	f = 387
	g = l
	h = 0
	goto a
bc:
	k2 = m.Env.PyList_Append(m, d, l)
	a = m.M
	if k2 != -1 {
		e = l
		goto q
	}
	goto bq
bm:
	aR = aa
	bP = 0
	bQ = ab
	bR = ac
	bS = ad
	goto z
}
func Fn9410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, ka, b, es, cn, et, c9, eu, da, ev, db, ew, kb, kc, dc, ex int32
	var dd, ey, de, ez, co, kd, ke, kf, kg, kh, eA, eB, df, dg, ki, dh int32
	var di, av, aw, kj, kk, kl, km, eC, c, U, eD, kn, ko, eE, kp, eF int32
	var kq, kr, N, eG, k, eH, ks, kt, dj, cp, eI, dk, eJ, eK, eL, eM int32
	var eN, ku, eO, kv, eP, kw, kx, aj, eQ, eR, eS, r, ky, eT, kz, eU int32
	var kA, kB, s, kC, dl, eV, kD, aQ, dm, eW, dn, eX, eY, eZ, e0, aR int32
	var e1, do, dp, dq, kE, kF, dr, e2, kG, kH, kI, kJ, ds, e3, aS, kK int32
	var kL, aT, e4, cq, aU, e5, e6, e7, e8, cr, kM, e9, kN, fa, kO, kP int32
	var t, fb, kQ, kR, fc, fd, fe, cs, ak, kS, ff, ct, kT, dt, cu, cv int32
	var cw, fg, i, cx, aV, fh, du, f, l, h, g, Z, kU, kV, fi, kW int32
	var dv, fj, dw, fk, fl, dx, dy, fm, fn, kX, kY, kZ, fo, fp, k0, fq int32
	var k1, fr, k2, k3, u, k4, k5, fs, k6, ft, k7, k8, k9, fu, la, n int32
	var fv, fw, fx, lb, lc, fy, fz, cy, fA, ld, fB, dz, fC, fD, aW, le int32
	var lf, lg, lh, dA, fE, fF, fG, li, lj, lk, cz, fH, dB, fI, fJ, fK int32
	var dC, aX, aY, fL, fM, y, fN, fO, ll, dD, al, aZ, fP, lm, ln, fQ int32
	var fR, fS, fT, fU, j, o, fV, fW, lo, fX, lp, fY, lq, lr, aa, ls int32
	var fZ, lt, f0, lu, lv, am, f1, f2, f3, lw, lx, f4, dE, f5, f6, f7 int32
	var dF, ly, lz, cA, f8, f9, ga, gb, lA, lB, lC, lD, gc, gd, ge, lE int32
	var dG, gf, lF, lG, cB, gg, gh, ab, lH, gi, lI, gj, lJ, lK, O, gk int32
	var gl, lL, lM, gm, cC, gn, dH, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, lN, gB, gC, lO, lP, lQ, dI, dJ, dK, e, cD, gD, gE int32
	var lR, gF, lS, gG, lT, lU, P, cE, a0, gH, gI, lV, lW, v, gJ, dL int32
	var gK, gL, gM, gN, lX, lY, gO, dM, lZ, gP, gQ, l4, l5, l6, l7, l8 int32
	var l9, ma, mb, gR, gS, mc, V, gT, gU, gV, md, me, dN, mf, mg, gW int32
	var mh, gX, mi, mj, mk, ml, ad, gY, gZ, w, mm, dO, g0, g1, g2, g3 int32
	var a1, dP, d, dQ, ac, dR, p, dS, g4, g5, g6, g7, mn, mo, W, g8 int32
	var g9, ha, a2, mp, mq, mr, ms, hb, hc, hd, he, hf, mt, hg, mu, hh int32
	var mv, mw, X, dT, hi, hj, hk, hl, mx, my, mz, mA, ae, hm, hn, dU int32
	var z, ho, hp, hq, hr, mB, mC, mD, mE, hs, ht, hu, hv, cF, ax, hw int32
	var hx, hy, hz, hA, hB, Q, mF, hC, mG, hD, mH, mI, R, cG, hE, hF int32
	var mJ, mK, hG, dV, mL, hH, hI, mM, mN, mO, mP, mQ, mR, mS, mT, hJ int32
	var hK, mU, x, hL, hM, hN, hO, mV, mW, mX, mY, af, hP, hQ, hR, hS int32
	var dW, A, hT, hU, hV, hW, mZ, m0, m1, m2, hX, hY, hZ, h0, ay, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, dX, dY int32
	var dZ, d0, az, aA, aB, aC, aD, aE, ag, ah, ih, ii, ij, ik, m3, il int32
	var m4, im, m5, m6, S, in, m7, m8, d1, ai, io, d2, ip, iq, ir, is int32
	var m9, it, na, iu, nb, nc, q, nd, iv, ne, iw, nf, ng, B, nh, ni int32
	var ix, iy, iz, iA, iB, nj, d3, cH, iC, C, nk, nl, iD, cI, iE, nm int32
	var iF, nn, no, np, d4, cJ, iG, iH, iI, iJ, iK, iL, nq, iM, nr, iN int32
	var ns, nt, T, iO, iP, nu, nv, iQ, cK, iR, d5, iS, iT, iU, d6, d7 int32
	var iV, iW, iX, iY, iZ, a3, a4, a5, i0, nw, nx, ny, d8, a6, a7, a8 int32
	var a9, ba, bb, bc, i1, i2, cL, cM, cN, cO, cP, i3, i4, i5, i6, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, d9, i7, i8, i9, ja, jb, jc int32
	var jd, je, jf, ea, eb, ec, ed, ee, ef, eg, jg, jh, ji, jj, jk, jl int32
	var jm, jn, eh, ei, ej, ek, el, em, en, eo, ep, jo, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, jp, jq, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, eq, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, jr, js, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, jt, ju, bY int32
	var an, bZ, b0, b1, b2, b3, b4, b5, b6, b7, jv, jw, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, jx, jy, ci, cj, jz, jA, jB, jC, jD, jE int32
	var jF, D, E, F, G, H, I, J, K, L, jG, ao, Y, ap, aq, ar int32
	var as, at, au, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, c2 int32
	var jT, jU, c3, jV, jW, c4, jX, jY, ck, c5, nz, nA, nB, c6, jZ, j0 int32
	var c7, j1, j2, c8, j3, j4, j5, cl, cm int32
	var nC, nD, nE, nF, j6, j7, nG, nH, nI, j8, j9 int64
	var nJ, nK float64
	_, _, _, _, _ = kf, lh, lk, lQ, nB
	er = 0
	ka = m.G0
	b = ka - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	es = m.G1
	nC = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nD
	if l3 == er {
		goto ab
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn < 0 {
		goto g
	}
	if cn == 0 {
		goto ab
	}
	et = l1 + l2<<2
	switch l2 {
	case 0:
		goto bk
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co + 48773
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co + 24710
	kd = m.G10
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, co+98279, b+48)
	a = m.M
h:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c7 == 0 {
		goto w
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < j1 {
		goto w
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = j2
	if j2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c8 == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
x:
	j5 = m.G1
	Fn9254(m, j5+48744, 512, j5+1766)
	a = m.M
	cl = b
	cm = 0
i:
	m.G0 = cl + 144
	return cm
g:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c6 == 0 {
		goto h
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jZ {
		goto h
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = j0
	if j0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5 + 48773
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c5 + 24710
	nz = m.G10
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, c5+98279, b+80)
	a = m.M
	goto g
bn:
	ck = aw + 2
	goto c
bo:
	ck = aw + 3
	goto c
bp:
	ck = l2 + dg
	goto c
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eD + 1
bq:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ko = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[158])))
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if eF == 0 {
		goto br
	}
	kq = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	N = kq
bs:
	eG = 513
	k = 0
	if N != 0 {
		goto bt
	}
	ci = eG
	cj = 0
k:
	jz = 0
	jA = jz
	jB = U
	jC = ci
	jD = cj
	jE = jz
bu:
	jF = 0
	D = jA
	E = b
	F = jF
	G = jB
	H = jC
	I = k
	J = jD
	K = jE
	L = jF
a:
	jG = m.G1
	Fn9254(m, jG+48744, H, jG+1766)
	a = m.M
	ao = D
	Y = E
	ap = F
	aq = G
	ar = I
	as = J
	at = K
	au = L
y:
	if as == 0 {
		goto z
	}
	jH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jH {
		goto z
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jI
	if jI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if ao == 0 {
		goto A
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jJ {
		goto A
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jK
	if jK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	if at == 0 {
		goto B
	}
	jL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jL {
		goto B
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jM
	if jM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	if au == 0 {
		goto C
	}
	jN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jN {
		goto C
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jO
	if jO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jP {
		goto D
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jQ
	if jQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if aq == 0 {
		goto E
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jR {
		goto E
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jS
	if jS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	if c2 == 0 {
		goto F
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jT {
		goto F
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jU
	if jU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
F:
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)+116))
	if c3 == 0 {
		goto G
	}
	jV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jV {
		goto G
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jW
	if jW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+120))
	if c4 == 0 {
		cl = Y
		cm = ar
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jX {
		cl = Y
		cm = ar
		goto i
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jY
	if jY != 0 {
		cl = Y
		cm = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	cl = Y
	cm = ar
	goto i
ae:
	eA = 3
	eB = l2 & eA
	if eB == eA {
		di = l2
		goto bv
	}
	df = b + 112 + l2<<2
	dg = 0
bw:
	ki = *(*int32)(unsafe.Add(a, uint32(df)))
	if ki == 0 {
		goto bp
	}
	dh = dg + 1
	if eB^dh != 3 {
		df = df + 4
		dg = dh
		goto bw
	}
	di = l2 + dh
bv:
	if uint32(l2) < 3 {
		goto j
	}
	av = b + 112 + di<<2
	aw = di
bx:
	kj = *(*int32)(unsafe.Add(a, uint32(av)))
	if kj == 0 {
		ck = aw
		goto c
	}
	kk = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if kk != 0 {
		goto by
	}
	ck = aw + 1
	goto c
bk:
	kg = m.G1
	kh = Fn9343(m, l3, et, b+128, b+112, l2, cn, kg+48773)
	a = m.M
	if kh < 0 {
		goto g
	}
	goto ae
ab:
	if l2 != 3 {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ex = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ex {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ex + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ey {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ey + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ez {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ez + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = de
	goto j
ac:
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	ew = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ew {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ew + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = db
	kb = m.G1
	kc = Fn9343(m, l3, et, b+128, b+112, l2, cn, kb+48773)
	a = m.M
	if kc < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto ae
ad:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ev {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = ev + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	goto ac
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eu + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c9
	goto ad
by:
	kl = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if kl == 0 {
		goto bn
	}
	km = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if km == 0 {
		goto bo
	}
	eC = aw + 4
	if eC != 3 {
		av = av + 16
		aw = eC
		goto bx
	}
	goto j
br:
	kr = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	N = kr
	goto bs
bt:
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eH + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	dj = 0
	cp = m.Env.PyObject_VectorcallMethod(m, kt, b+128, int32(-2147483645), dj)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto H
	}
	dk = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		eK = dk
		goto bG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		goto H
	}
	eK = eJ
bG:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eL
	if eL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if cp == 0 {
		ci = eG
		cj = dj
		goto k
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
af:
	ku = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[158])))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if eP == 0 {
		goto bH
	}
	kw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	aj = kw
bI:
	if aj != 0 {
		goto bJ
	}
	ci = 514
	cj = dj
	goto k
bH:
	kx = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	aj = kx
	goto bI
bJ:
	eQ = m.Env.PyObject_Size(m, aj)
	a = m.M
	if eQ == -1 {
		jf = aj
		goto ag
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eR {
		goto ah
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eS
	if eS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	r = m.Env.PyLong_FromSsize_t(m, eQ)
	a = m.M
	if r != 0 {
		goto bK
	}
	ci = 514
	cj = 0
	goto k
I:
	jx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jx {
		D = b8
		E = b9
		F = ca
		G = cb
		H = cc
		I = cd
		J = ce
		K = cg
		L = ch
		goto a
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jy
	if jy != 0 {
		D = b8
		E = b9
		F = ca
		G = cb
		H = cc
		I = cd
		J = ce
		K = cg
		L = ch
		goto a
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	D = b8
	E = b9
	F = ca
	G = cb
	H = cc
	I = cd
	J = ce
	K = cg
	L = ch
	goto a
l:
	if an == 0 {
		goto J
	}
	jv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jv {
		goto J
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jw
	if jw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if b5 == 0 {
		D = bY
		E = bZ
		F = b0
		G = b1
		H = b2
		I = b3
		J = b4
		K = b6
		L = b7
		goto a
	}
	b8 = bY
	b9 = bZ
	ca = b0
	cb = b1
	cc = b2
	cd = b3
	ce = b4
	cf = b5
	cg = b6
	ch = b7
	goto I
ai:
	jt = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jt {
		bY = cR
		an = cS
		bZ = cT
		b0 = cU
		b1 = cV
		b2 = cW
		b3 = cX
		b4 = cY
		b5 = cZ
		b6 = c0
		b7 = c1
		goto l
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ju
	if ju != 0 {
		bY = cR
		an = cS
		bZ = cT
		b0 = cU
		b1 = cV
		b2 = cW
		b3 = cX
		b4 = cY
		b5 = cZ
		b6 = c0
		b7 = c1
		goto l
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	bY = cR
	an = cS
	bZ = cT
	b0 = cU
	b1 = cV
	b2 = cW
	b3 = cX
	b4 = cY
	b5 = cZ
	b6 = c0
	b7 = c1
	goto l
m:
	if bM == 0 {
		bY = bN
		an = bO
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		b6 = bW
		b7 = bX
		goto l
	}
	cQ = bM
	cR = bN
	cS = bO
	cT = bP
	cU = bQ
	cV = bR
	cW = bS
	cX = bT
	cY = bU
	cZ = bV
	c0 = bW
	c1 = bX
	goto ai
K:
	jr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jr {
		bM = bz
		bN = bA
		bO = bB
		bP = bC
		bQ = bD
		bR = bE
		bS = bF
		bT = bG
		bU = bH
		bV = bI
		bW = bK
		bX = bL
		goto m
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = js
	if js != 0 {
		bM = bz
		bN = bA
		bO = bB
		bP = bC
		bQ = bD
		bR = bE
		bS = bF
		bT = bG
		bU = bH
		bV = bI
		bW = bK
		bX = bL
		goto m
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	bM = bz
	bN = bA
	bO = bB
	bP = bC
	bQ = bD
	bR = bE
	bS = bF
	bT = bG
	bU = bH
	bV = bI
	bW = bK
	bX = bL
	goto m
n:
	eq = 0
	if bx == eq {
		bM = bn
		bN = bo
		bO = bp
		bP = bq
		bQ = br
		bR = bs
		bS = bt
		bT = bu
		bU = bv
		bV = bw
		bW = by
		bX = eq
		goto m
	}
	bz = bn
	bA = bo
	bB = bp
	bC = bq
	bD = br
	bE = bs
	bF = bt
	bG = bu
	bH = bv
	bI = bw
	bJ = bx
	bK = by
	bL = eq
	goto K
o:
	jp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jp {
		bn = aF
		bo = aG
		bp = aH
		bq = b
		br = aI
		bs = aJ
		bt = aK
		bu = k
		bv = aL
		bw = aN
		bx = aO
		by = aP
		goto n
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jq
	if jq != 0 {
		bn = aF
		bo = aG
		bp = aH
		bq = b
		br = aI
		bs = aJ
		bt = aK
		bu = k
		bv = aL
		bw = aN
		bx = aO
		by = aP
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bn = aF
	bo = aG
	bp = aH
	bq = b
	br = aI
	bs = aJ
	bt = aK
	bu = k
	bv = aL
	bw = aN
	bx = aO
	by = aP
	goto n
L:
	jo = 0
	aF = eh
	aG = ei
	aH = jo
	aI = ej
	aJ = ek
	aK = el
	aL = em
	aM = en
	aN = jo
	aO = eo
	aP = ep
	goto o
aj:
	jn = 0
	eh = jn
	ei = jg
	ej = jh
	ek = ji
	el = jj
	em = jk
	en = jl
	eo = jn
	ep = jm
	goto L
M:
	jg = eb
	jh = 0
	ji = ec
	jj = ed
	jk = ee
	jl = ef
	jm = eg
	goto aj
ag:
	ea = 0
	eb = ea
	ec = U
	ed = 514
	ee = ea
	ef = jf
	eg = ea
	goto M
bK:
	ky = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[160])))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if eU == 0 {
		goto bL
	}
	kA = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	s = kA
bM:
	if s == 0 {
		jf = r
		goto ag
	}
	kC = m.G5
	if r == kC {
		goto ak
	}
	dl = 0
	if r == s {
		aU = dl
		goto p
	}
	eV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kD = m.G36
	if eV != kD {
		goto bN
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aQ != dm {
		goto bO
	}
	aR = int32(uint32(aQ) >> 3)
bP:
	if aR == 0 {
		aU = dl
		goto p
	}
	if aR == 1 {
		goto bQ
	}
	e1 = aR<<2 + 8
	do = r + e1
	dp = aR
	dq = s + e1
bR:
	kE = *(*int32)(unsafe.Add(a, uint32(do)))
	kF = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = kE - kF
	if uint32(dp) < 2 {
		aT = dr
		goto al
	}
	e2 = -4
	if dr == 0 {
		do = do + e2
		dp = dp + -1
		dq = dq + e2
		goto bR
	}
	aT = dr
al:
	if aT == 0 {
		aU = dl
		goto p
	}
	if aQ&2 != 0 {
		goto bS
	}
	e4 = aT
bT:
	cq = e4
N:
	aU = base.B2i32(0 < cq)
p:
	e5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	if aU != 0 {
		goto bU
	}
	cr = 0
	cL = cr
	cM = cr
	cN = cr
	cO = U
	cP = cr
O:
	i3 = m.G5
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < i4 {
		i6 = i3
		goto bV
	}
	i5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i5))) = i4 + 1
	i6 = i5
bV:
	ao = cL
	Y = b
	ap = cN
	aq = cO
	ar = i6
	as = cM
	at = cP
	au = 0
	goto y
bL:
	kB = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	s = kB
	goto bM
P:
	jg = f
	jh = a0
	ji = l
	jj = cE
	jk = e
	jl = i
	jm = g
	goto aj
ao:
	eh = i7
	ei = i8
	ej = i9
	ek = ja
	el = jb
	em = jc
	en = jd
	eo = 0
	ep = je
	goto L
q:
	d9 = 0
	if bj == d9 {
		bn = bd
		bo = be
		bp = bf
		bq = b
		br = d9
		bs = bg
		bt = bh
		bu = k
		bv = bi
		bw = bk
		bx = bl
		by = bm
		goto n
	}
	aF = bd
	aG = be
	aH = bf
	aI = d9
	aJ = bg
	aK = bh
	aL = bi
	aM = bj
	aN = bk
	aO = bl
	aP = bm
	goto o
bQ:
	kK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aT = kK - kL
	goto al
ap:
	e3 = 0
	if e3 <= ds {
		aU = ds
		goto p
	}
	aS = 0
	bd = s
	be = aS
	bf = aS
	bg = U
	bh = 514
	bi = aS
	bj = r
	bk = e3
	bl = aS
	bm = aS
	goto q
ak:
	kI = m.Env.PyObject_RichCompare(m, r, s, int32(4))
	a = m.M
	kJ = Fn9355(m, kI)
	a = m.M
	ds = kJ
	goto ap
bN:
	kG = m.G35
	if eV != kG {
		goto ak
	}
	kH = Fn9411(m, r, s)
	a = m.M
	ds = kH
	goto ap
bO:
	eW = 3
	dn = aQ & eW
	eX = dm & eW
	if !(uint32(dn) <= uint32(eX)) {
		cq = -1
		goto N
	}
	if !(uint32(eX) <= uint32(dn)) {
		cq = 1
		goto N
	}
	eY = 3
	eZ = int32(uint32(aQ) >> (uint(eY) % 32))
	e0 = (eZ - int32(uint32(dm)>>(uint(eY)%32))) * (1 - dn)
	if e0 != 0 {
		cq = e0
		goto N
	}
	aR = eZ
	goto bP
bS:
	e4 = 0 - aT
	goto bT
bU:
	kM = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[161])))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if fa == 0 {
		goto bW
	}
	kO = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	t = kO
bX:
	if t != 0 {
		goto bY
	}
	ci = 517
	cj = 0
	goto k
bW:
	kP = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	t = kP
	goto bX
bY:
	fb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kQ = m.G20
	if fb == kQ {
		goto bZ
	}
	kR = m.G21
	if fb != kR {
		goto b0
	}
bZ:
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if fc <= 1073741823 {
		goto b1
	}
	i = t
	cx = 0
	aV = 0
Q:
	fh = b + 128 | 4
	du = 0
	f = du
	l = U
	h = du
	g = du
	Z = cx
R:
	if aV != 0 {
		goto b2
	}
	kU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kV = m.G20
	fi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kU != kV {
		goto b3
	}
	if fi <= Z {
		goto r
	}
	kW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(kW+Z<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(dv)))
	if fj < 1073741824 {
		fl = fj
		dx = dv
		goto aq
	}
	dy = dv
ar:
	e = dy
	cD = Z + 1
b4:
	if h == 0 {
		goto S
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gD {
		goto S
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gE
	if gE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	lR = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[158])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if gG == 0 {
		goto b5
	}
	lT = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, c, gF)
	a = m.M
	P = lT
b6:
	cE = 518
	a0 = 0
	if P == a0 {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gH {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gH + 1
b7:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gI
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	v = m.Env.PyObject_VectorcallMethod(m, lW, b+128, int32(-2147483647), gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		goto T
	}
	dL = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		gL = dL
		goto b8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK
b8:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if v == 0 {
		goto P
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lX = m.G36
	lY = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[163])))
	if gN != lX {
		goto b9
	}
	dM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if dM&1 == 0 {
		goto ca
	}
	lZ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	V = lZ
d:
	if V != 0 {
		goto cb
	}
	h9 = v
	ia = a0
	ib = cE
	ic = e
	id = i
	ie = 0
cc:
	ig = 0
	aF = ig
	aG = f
	aH = h9
	aI = ia
	aJ = l
	aK = ib
	aL = ic
	aM = id
	aN = ig
	aO = ie
	aP = g
	goto o
as:
	if 1073741823 < dt {
		i = cu
		cx = cv
		aV = cw
		goto Q
	}
	fg = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fg
	if fg != 0 {
		i = cu
		cx = cv
		aV = cw
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = cu
	cx = cv
	aV = cw
	goto Q
b0:
	cs = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if cs != 0 {
		goto cd
	}
	ak = 0
	cQ = t
	cR = ak
	cS = ak
	cT = b
	cU = ak
	cV = U
	cW = 517
	cX = k
	cY = ak
	cZ = ak
	c0 = ak
	c1 = ak
	goto ai
b1:
	fd = fc + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	fe = 0
	dt = fd
	cu = t
	cv = fe
	cw = fe
	goto as
cd:
	kS = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(kS)+112))
	if ff == 0 {
		ct = 0
		i7 = t
		i8 = ct
		i9 = ct
		ja = U
		jb = 517
		jc = ct
		jd = cs
		je = ct
		goto ao
	}
	kT = *(*int32)(unsafe.Add(a, uint32(t)))
	dt = kT
	cu = cs
	cv = -1
	cw = ff
	goto as
at:
	i1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i1 {
		f = a3
		l = a4
		h = e
		g = a5
		Z = cD
		goto R
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = i2
	if i2 != 0 {
		f = a3
		l = a4
		h = e
		g = a5
		Z = cD
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = a3
	l = a4
	h = e
	g = a5
	Z = cD
	goto R
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
e:
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = e
	bj = i
	bk = w
	bl = bb
	bm = bc
	goto q
au:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto at
	}
	nw = m.G22
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = Fn9276(m, i0, nx)
	a = m.M
	if ny != 0 {
		goto ce
	}
	d8 = 0
	a6 = d8
	a7 = a3
	a8 = d8
	a9 = a4
	ba = 518
	bb = d8
	bc = a5
	goto e
av:
	iZ = 0
	a6 = iZ
	a7 = d
	a8 = iZ
	a9 = ac
	ba = iY
	bb = a2
	bc = p
	goto e
aw:
	ih = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ih {
		goto ax
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ii
	if ii != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	ij = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ij {
		goto ay
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ik
	if ik != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	m3 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[158])))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if im == 0 {
		goto cf
	}
	m5 = m.T0[im].(func(*base.Module, int32, int32) int32)(m, c, il)
	a = m.M
	S = m5
cg:
	if S != 0 {
		goto ch
	}
	is = 0
ci:
	D = d
	E = b
	F = 0
	G = ag
	H = 540
	I = k
	J = e
	K = ah
	L = is
	goto a
b:
	bd = az
	be = d
	bf = aA
	bg = aB
	bh = aC
	bi = e
	bj = i
	bk = w
	bl = aD
	bm = aE
	goto q
U:
	az = dX
	aA = dY
	aB = dZ
	aC = d0
	aD = 0
	aE = p
	goto b
r:
	fo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fo {
		goto az
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fp
	if fp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	k0 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[158])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fr == 0 {
		goto cj
	}
	k2 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, fq)
	a = m.M
	u = k2
ck:
	if u != 0 {
		goto cl
	}
	jA = f
	jB = l
	jC = 530
	jD = h
	jE = g
	goto bu
b2:
	fm = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if fm != 0 {
		e = fm
		cD = Z
		goto b4
	}
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto r
	}
	kX = m.G22
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = Fn9276(m, fn, kY)
	a = m.M
	if kZ != 0 {
		goto cm
	}
	eb = f
	ec = l
	ed = 517
	ee = h
	ef = i
	eg = g
	goto M
aq:
	*(*int32)(unsafe.Add(a, uint32(dx))) = fl + 1
	dy = dx
	goto ar
b3:
	if fi <= Z {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i+16+Z<<2)))
	fk = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < fk {
		dy = dw
		goto ar
	}
	fl = fk
	dx = dw
	goto aq
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
cj:
	k3 = m.Env.PyObject_GetAttr(m, c, fq)
	a = m.M
	u = k3
	goto ck
cl:
	k4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k5 = m.G20
	if k4 != k5 {
		goto cn
	}
	fs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if fs <= k6>>1 {
		goto co
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ft
	k7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+ft<<2)))
	fu = k8
cp:
	n = fu
cq:
	if n != 0 {
		goto cr
	}
	eb = f
	ec = l
	ed = 530
	ee = h
	ef = u
	eg = g
	goto M
cn:
	la = Fn9397(m, u)
	a = m.M
	n = la
	goto cq
co:
	k9 = Fn9396(m, u)
	a = m.M
	fu = k9
	goto cp
cr:
	fv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fv {
		goto aA
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fw
	if fw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	fx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lb = m.G21
	if fx == lb {
		goto cs
	}
	lc = m.G20
	if fx != lc {
		goto ct
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fy != 2 {
		aW = fy
		goto aB
	}
	fz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fA {
		fB = fz
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fA + 1
	ld = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fB = ld
cu:
	dz = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fC <= 1073741823 {
		fJ = fC
		fK = cy
		dC = dz
		goto aC
	}
	aX = cy
	aY = dz
aD:
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		j = aX
		o = aY
		goto s
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM == 0 {
		fS = aX
		fT = n
		fU = aY
		goto aE
	}
	j = aX
	o = aY
s:
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aF:
	lo = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[158])))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if fY == 0 {
		goto cv
	}
	lq = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, c, fX)
	a = m.M
	aa = lq
cw:
	if aa != 0 {
		goto cx
	}
	D = f
	E = b
	F = 0
	G = j
	H = 531
	I = k
	J = h
	K = g
	L = o
	goto a
V:
	b8 = f
	b9 = b
	ca = 0
	cb = l
	cc = dJ
	cd = k
	ce = h
	cf = n
	cg = g
	ch = dK
	goto I
aG:
	gz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gz {
		goto aH
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gA
	if gA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	lN = Fn9347(m)
	a = m.M
	if lN != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gy
	gB = m.G1
	if al != 0 {
		goto cz
	}
	gC = 24710
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gB + gC
	lO = m.G25
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, gB+49421, b+32)
	a = m.M
cy:
	dI = 0
	bd = dI
	be = f
	bf = dI
	bg = l
	bh = 530
	bi = h
	bj = al
	bk = 0
	bl = dI
	bm = g
	goto q
aE:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	j = fS
	o = fU
	goto s
cB:
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto aI
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fO
	if fO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	ll = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ll)+112))
	al = m.T0[dD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if al != 0 {
		goto cC
	}
	gy = 0
	goto aG
aJ:
	dJ = 530
	dK = 0
	goto V
ct:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto cB
	}
	goto aJ
aC:
	*(*int32)(unsafe.Add(a, uint32(dC))) = fJ + 1
	aX = fK
	aY = dC
	goto aD
cD:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fH {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fH + 1
cE:
	dB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741824 <= fI {
		aX = cz
		aY = dB
		goto aD
	}
	fJ = fI
	fK = cz
	dC = dB
	goto aC
aB:
	if aW < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	le = m.G1
	lf = m.G25
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, le+98363, b)
	a = m.M
	goto aJ
cs:
	fD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fD == 2 {
		goto cD
	}
	aW = fD
	goto aB
cF:
	dA = 0
	fE = 530
	if aW < dA {
		dJ = fE
		dK = dA
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	fF = m.G1
	if aW == 1 {
		goto cG
	}
	fG = 24710
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fF + fG
	li = m.G25
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, fF+49421, b+16)
	a = m.M
	dJ = fE
	dK = dA
	goto V
cG:
	fG = 98896
	goto cH
cC:
	aZ = m.T0[dD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aZ == 0 {
		gy = 1
		goto aG
	}
	fP = 0
	lm = m.T0[dD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ln = Fn9348(m, lm, 2)
	a = m.M
	if !(fP <= ln) {
		h9 = y
		ia = fP
		ib = 530
		ic = h
		id = al
		ie = aZ
		goto cc
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fQ {
		j = al
		o = aZ
		goto s
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fR
	if fR != 0 {
		j = al
		o = aZ
		goto s
	}
	fS = al
	fT = y
	fU = aZ
	goto aE
cv:
	lr = m.Env.PyObject_GetAttr(m, c, fX)
	a = m.M
	aa = lr
	goto cw
cx:
	ls = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[164])))
	lt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if f0 == 0 {
		goto cI
	}
	lu = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, aa, fZ)
	a = m.M
	am = lu
cJ:
	if am != 0 {
		goto cK
	}
	b8 = f
	b9 = b
	ca = 0
	cb = j
	cc = 531
	cd = k
	ce = h
	cf = aa
	cg = g
	ch = o
	goto I
cI:
	lv = m.Env.PyObject_GetAttr(m, aa, fZ)
	a = m.M
	am = lv
	goto cJ
cK:
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto aK
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f2
	if f2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	f3 = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[165])))
	f4 = Fn9349(m, am, lx)
	a = m.M
	if !(f3 <= f4) {
		dE = 0
		bz = dE
		bA = f
		bB = dE
		bC = b
		bD = dE
		bE = j
		bF = 531
		bG = k
		bH = h
		bI = f3
		bJ = am
		bK = g
		bL = o
		goto K
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f5 {
		goto aL
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f6
	if f6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	if f4 != 0 {
		goto cL
	}
	ab = j
t:
	lH = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[158])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if gj == 0 {
		goto cM
	}
	lJ = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, c, gi)
	a = m.M
	O = lJ
cN:
	gk = 538
	if O != 0 {
		goto cO
	}
	D = f
	E = b
	F = 0
	G = ab
	H = gk
	I = k
	J = h
	K = g
	L = o
	goto a
cL:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f7 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f7 + 1
cP:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dF
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	cA = m.Env.PyObject_VectorcallMethod(m, lz, b+128, int32(-2147483647), dF)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f8 {
		goto aM
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f9
	if f9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	if cA == 0 {
		D = f
		E = b
		F = dF
		G = j
		H = 533
		I = k
		J = h
		K = g
		L = o
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto aN
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gb
	if gb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aN:
	lA = m.G31
	if j == lA {
		goto aO
	}
	lB = m.G30
	if j == lB {
		goto aO
	}
	lC = m.G5
	if j != lC {
		goto cQ
	}
aO:
	lD = m.G31
	ge = base.B2i32(j == lD)
cR:
	if ge == 0 {
		goto cS
	}
	ab = j
	goto t
cQ:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gc <= gd {
		ge = gd
		goto cR
	}
	D = f
	E = b
	F = gc
	G = j
	H = 534
	I = k
	J = h
	K = g
	L = o
	goto a
cS:
	lE = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[167])))
	gf = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gf {
		cB = dG
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gf + 1
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[167])))
	cB = lG
cT:
	gg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gg {
		ab = cB
		goto t
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gh
	if gh != 0 {
		ab = cB
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ab = cB
	goto t
cM:
	lK = m.Env.PyObject_GetAttr(m, c, gi)
	a = m.M
	O = lK
	goto cN
cO:
	gl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gl {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gl + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	gm = 0
	cC = m.Env.PyObject_VectorcallMethod(m, lM, b+128, int32(-2147483645), gm)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gn {
		goto W
	}
	dH = gn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		gq = dH
		goto cV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gp {
		goto W
	}
	gq = gp
cV:
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	if gr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	if cC == 0 {
		D = f
		E = b
		F = gm
		G = ab
		H = gk
		I = k
		J = h
		K = g
		L = o
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gs {
		goto aP
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gt
	if gt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aP:
	gu = 0
	gv = m.G5
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < gw {
		ao = f
		Y = b
		ap = gu
		aq = ab
		ar = gv
		as = h
		at = g
		au = o
		goto y
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = gw + 1
	ao = f
	Y = b
	ap = gu
	aq = ab
	ar = gx
	as = h
	at = g
	au = o
	goto y
cz:
	gC = 98896
	goto cA
b5:
	lU = m.Env.PyObject_GetAttr(m, c, gF)
	a = m.M
	P = lU
	goto b6
cW:
	gR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if gP != 0 {
		goto cX
	}
	gS = gR
cY:
	mc = m.Env.PyLong_FromLong(m, gS+-1)
	a = m.M
	V = mc
	goto d
b9:
	l9 = m.G35
	if gN != l9 {
		goto cZ
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(v)+8))
	ma = m.Env.PyFloat_FromDouble(m, base.F64_add(nJ, float64(-1)))
	a = m.M
	V = ma
	goto d
ca:
	gP = dM & 2
	gQ = int32(uint32(dM) >> 3)
	if gQ == 1 {
		goto cW
	}
	if gQ != 2 {
		goto c0
	}
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	nF = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	j6 = nE<<30 | nF
	if gP != 0 {
		goto c1
	}
	j7 = j6
c2:
	l4 = m.Env.PyLong_FromLongLong(m, j7+-1)
	a = m.M
	V = l4
	goto d
c0:
	l5 = m.G36
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	l8 = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, v, gO)
	a = m.M
	V = l8
	goto d
c1:
	j7 = 0 - j6
	goto c2
cZ:
	mb = m.Env.PyNumber_Subtract(m, v, gO)
	a = m.M
	V = mb
	goto d
cX:
	gS = 0 - gR
	goto cY
cb:
	gT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gT {
		goto aQ
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gU
	if gU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gV = m.G1
	nG = *(*int64)(unsafe.Add(a, uint32(gV)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nG
	md = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[168])))
	me = m.G53
	dN = *(*int32)(unsafe.Add(a, uint32(me)+4))
	if md != dN {
		goto c3
	}
	gW = 24
c4:
	mh = m.G53
	gX = *(*int32)(unsafe.Add(a, uint32(mh+gW)))
	if gX == 0 {
		goto aR
	}
	mi = m.G53
	mj = m.T0[gX].(func(*base.Module, int32, int32, int32, int32) int32)(m, mi, fh, -2147483645, 0)
	a = m.M
	ad = mj
c5:
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto aS
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	if ad == 0 {
		goto P
	}
	w = m.Env.PyObject_GetIter(m, ad)
	a = m.M
	if w != 0 {
		goto c6
	}
	i7 = ad
	i8 = f
	i9 = a0
	ja = l
	jb = cE
	jc = e
	jd = i
	je = g
	goto ao
aR:
	mk = m.G53
	ml = m.Env.PyObject_VectorcallDict(m, mk, fh, int32(-2147483645), int32(0))
	a = m.M
	ad = ml
	goto c5
c3:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+85)))
	if mf&8 == 0 {
		goto aR
	}
	mg = *(*int32)(unsafe.Add(a, uint32(dN)+28))
	gW = mg
	goto c4
c6:
	mm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(mm)+112))
	if dO == 0 {
		g0 = 0
		aF = ad
		aG = f
		aH = g0
		aI = a0
		aJ = l
		aK = cE
		aL = e
		aM = i
		aN = w
		aO = g0
		aP = g
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g1 {
		goto aT
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g2
	if g2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	g3 = m.T0[dO].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if g3 == 0 {
		a3 = f
		a4 = l
		a5 = g
		goto au
	}
	dP = f
	dQ = g3
	dR = l
	dS = g
	a1 = dP
	d = dQ
	ac = dR
	p = dS
c7:
	if a1 == 0 {
		goto X
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g4 {
		goto X
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g5
	if g5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
X:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g6 + 1
c8:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g7
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	W = m.Env.PyObject_VectorcallMethod(m, mo, b+128, int32(-2147483647), g7)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g8 {
		goto aU
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g9
	if g9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	ha = 519
	a2 = 0
	if W == a2 {
		iY = ha
		goto av
	}
	mp = m.G31
	if W == mp {
		goto aV
	}
	mq = m.G30
	if W == mq {
		goto aV
	}
	mr = m.G5
	if W != mr {
		goto c9
	}
aV:
	ms = m.G31
	hd = base.B2i32(W == ms)
da:
	he = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < he {
		goto aW
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hf
	if hf != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aW:
	if hd != 0 {
		goto db
	}
	Q = ac
aX:
	mF = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[158])))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hD == 0 {
		goto dc
	}
	mH = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, c, hC)
	a = m.M
	R = mH
dd:
	cG = 523
	if R != 0 {
		goto de
	}
	hE = 0
	az = hE
	aA = hE
	aB = Q
	aC = cG
	aD = a2
	aE = p
	goto b
df:
	ag = Q
	ah = A
	goto aw
c9:
	hb = 0
	hc = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if hb <= hc {
		hd = hc
		goto da
	}
	a6 = W
	a7 = d
	a8 = hb
	a9 = ac
	ba = ha
	bb = 0
	bc = p
	goto e
db:
	mt = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[158])))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if hh == 0 {
		goto dg
	}
	mv = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, hg)
	a = m.M
	X = mv
dh:
	dT = 520
	if X == 0 {
		iY = dT
		goto av
	}
	hi = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+52))
	hk = *(*int32)(unsafe.Add(a, uint32(hi)+56))
	if hk == 0 {
		goto aY
	}
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if hl == 0 {
		goto aY
	}
	mx = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, X, d)
	a = m.M
	ae = mx
aZ:
	if ae != 0 {
		goto di
	}
	a6 = X
	a7 = d
	a8 = 0
	a9 = ac
	ba = dT
	bb = a2
	bc = p
	goto e
dg:
	mw = m.Env.PyObject_GetAttr(m, c, hg)
	a = m.M
	X = mw
	goto dh
aY:
	if hj == 0 {
		goto dj
	}
	my = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	if my != 0 {
		mz = Fn9351(m, X, d)
		a = m.M
		ae = mz
		goto aZ
	}
dj:
	mA = Fn9352(m, X, d)
	a = m.M
	ae = mA
	goto aZ
di:
	hm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hm {
		goto a0
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hn
	if hn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	dU = 0
	z = Fn9350(m, ae, dU, dU)
	a = m.M
	if z == 0 {
		a6 = 0
		a7 = d
		a8 = dU
		a9 = ac
		ba = dT
		bb = ae
		bc = p
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ho {
		goto a1
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hp
	if hp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	hq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a2:
	mB = m.G31
	if z == mB {
		goto a3
	}
	mC = m.G30
	if z == mC {
		goto a3
	}
	mD = m.G5
	if z != mD {
		goto dk
	}
a3:
	mE = m.G31
	hu = base.B2i32(z == mE)
dl:
	if hu == 0 {
		Q = z
		goto aX
	}
	hv = 521
	cF = 0
	ax = Fn9350(m, z, cF, cF)
	a = m.M
	if ax == cF {
		hA = cF
		hB = hv
		goto a4
	}
	hw = 0
	hx = Fn9380(m, ax, e)
	a = m.M
	if hx < hw {
		dX = ax
		dY = hw
		dZ = z
		d0 = hv
		goto U
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hy {
		goto a5
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz
	if hz != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a5:
	if hx == 0 {
		Q = z
		goto aX
	}
	ag = z
	ah = p
	goto aw
a4:
	dX = 0
	dY = hA
	dZ = z
	d0 = hB
	goto U
dk:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if hs <= ht {
		hu = ht
		goto dl
	}
	hA = hs
	hB = 521
	goto a4
dc:
	mI = m.Env.PyObject_GetAttr(m, c, hC)
	a = m.M
	R = mI
	goto dd
de:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mJ = m.G36
	mK = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[163])))
	if hF != mJ {
		goto dm
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dV&1 == 0 {
		goto dn
	}
	mL = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = mL
f:
	if x != 0 {
		goto do
	}
	az = R
	aA = 0
	aB = Q
	aC = cG
	aD = a2
	aE = p
	goto b
dp:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hH != 0 {
		goto dq
	}
	hK = hJ
dr:
	mU = m.Env.PyLong_FromLong(m, hK+-1)
	a = m.M
	x = mU
	goto f
dm:
	mR = m.G35
	if hF != mR {
		goto ds
	}
	nK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	mS = m.Env.PyFloat_FromDouble(m, base.F64_add(nK, float64(-1)))
	a = m.M
	x = mS
	goto f
dn:
	hH = dV & 2
	hI = int32(uint32(dV) >> 3)
	if hI == 1 {
		goto dp
	}
	if hI != 2 {
		goto dt
	}
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	j8 = nH<<30 | nI
	if hH != 0 {
		goto du
	}
	j9 = j8
dv:
	mM = m.Env.PyLong_FromLongLong(m, j9+-1)
	a = m.M
	x = mM
	goto f
dt:
	mN = m.G36
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+48))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	mQ = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, d, hG)
	a = m.M
	x = mQ
	goto f
du:
	j9 = 0 - j8
	goto dv
ds:
	mT = m.Env.PyNumber_Subtract(m, d, hG)
	a = m.M
	x = mT
	goto f
dq:
	hK = 0 - hJ
	goto dr
do:
	hL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+52))
	hN = *(*int32)(unsafe.Add(a, uint32(hL)+56))
	if hN == 0 {
		goto a6
	}
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	if hO == 0 {
		goto a6
	}
	mV = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, R, x)
	a = m.M
	af = mV
a7:
	if af != 0 {
		goto dw
	}
	az = R
	aA = 0
	aB = Q
	aC = cG
	aD = x
	aE = p
	goto b
a6:
	if hM == 0 {
		goto dx
	}
	mW = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	if mW != 0 {
		mX = Fn9351(m, R, x)
		a = m.M
		af = mX
		goto a7
	}
dx:
	mY = Fn9352(m, R, x)
	a = m.M
	af = mY
	goto a7
dw:
	hP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hP {
		goto a8
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hQ
	if hQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a8:
	hR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hR {
		goto a9
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hS
	if hS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a9:
	dW = 0
	A = Fn9350(m, af, 1, dW)
	a = m.M
	if A == dW {
		dX = dW
		dY = af
		dZ = Q
		d0 = cG
		goto U
	}
	hT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hT {
		goto ba
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hU
	if hU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	if p == 0 {
		goto Y
	}
	hV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hV {
		goto Y
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hW
	if hW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	mZ = m.G31
	if A == mZ {
		goto bb
	}
	m0 = m.G30
	if A == m0 {
		goto bb
	}
	m1 = m.G5
	if A != m1 {
		goto dy
	}
bb:
	m2 = m.G31
	hZ = base.B2i32(A == m2)
dz:
	if hZ == 0 {
		goto bc
	}
	h0 = 524
	ay = Fn9350(m, A, -1, 1)
	a = m.M
	if ay != 0 {
		goto dA
	}
	h1 = 0
	h2 = h0
dB:
	h3 = 0
	az = h3
	aA = h1
	aB = Q
	aC = h2
	aD = h3
	aE = A
	goto b
bc:
	h8 = m.T0[dO].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if h8 == 0 {
		a3 = d
		a4 = Q
		a5 = A
		goto au
	}
	dP = d
	dQ = h8
	dR = Q
	dS = A
	a1 = dP
	d = dQ
	ac = dR
	p = dS
	goto c7
dA:
	h4 = 0
	h5 = Fn9380(m, ay, e)
	a = m.M
	if h4 <= h5 {
		goto dC
	}
	az = 0
	aA = h4
	aB = Q
	aC = h0
	aD = ay
	aE = A
	goto b
dy:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto dz
	}
	h1 = hX
	h2 = 524
	goto dB
dC:
	h6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h6 {
		goto bd
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h7
	if h7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bd:
	if h5 != 0 {
		goto df
	}
	goto bc
cf:
	m6 = m.Env.PyObject_GetAttr(m, c, il)
	a = m.M
	S = m6
	goto cg
dD:
	m9 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[170])))
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if iu == 0 {
		goto dE
	}
	nb = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, c, it)
	a = m.M
	q = nb
dF:
	if q != 0 {
		goto dG
	}
	d6 = 541
	d7 = d1
be:
	D = d
	E = b
	F = ai
	G = ag
	H = d6
	I = k
	J = e
	K = ah
	L = d7
	goto a
ch:
	in = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < in {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = in + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	d1 = 0
	ai = m.Env.PyObject_VectorcallMethod(m, m8, b+128, int32(-2147483646), d1)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < io {
		goto Z
	}
	d2 = io + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d2
	if d2 != 0 {
		iq = d2
		goto dI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ip {
		goto Z
	}
	iq = ip
dI:
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ir
	if ir != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if ai != 0 {
		goto dD
	}
	is = d1
	goto ci
dE:
	nc = m.Env.PyObject_GetAttr(m, c, it)
	a = m.M
	q = nc
	goto dF
bf:
	eh = iX
	ei = d
	ej = ai
	ek = ag
	el = 541
	em = e
	en = C
	eo = q
	ep = ah
	goto L
dJ:
	iV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iV {
		cL = d
		cM = e
		cN = ai
		cO = ag
		cP = ah
		goto O
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iW
	if iW != 0 {
		cL = d
		cM = e
		cN = ai
		cO = ag
		cP = ah
		goto O
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	cL = d
	cM = e
	cN = ai
	cO = ag
	cP = ah
	goto O
dG:
	nd = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[158])))
	ne = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if iw == 0 {
		goto dK
	}
	nf = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, c, iv)
	a = m.M
	B = nf
dL:
	if B != 0 {
		goto dM
	}
	iA = 0
dN:
	iB = 0
	bz = iB
	bA = d
	bB = 0
	bC = b
	bD = ai
	bE = ag
	bF = 541
	bG = k
	bH = e
	bI = iA
	bJ = q
	bK = ah
	bL = iB
	goto K
dK:
	ng = m.Env.PyObject_GetAttr(m, c, iv)
	a = m.M
	B = ng
	goto dL
u:
	nk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nl = m.G20
	if nk != nl {
		goto dO
	}
	iD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if iD <= cI {
		goto bg
	}
	if cI <= iD>>1 {
		goto bg
	}
	iE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = iE + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cI + 1
	nm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(nm+cI<<2))) = C
v:
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iI {
		goto bh
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iJ
	if iJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bh:
	iK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iK {
		goto bi
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iL
	if iL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bi:
	nq = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[158])))
	nr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if iN == 0 {
		goto dQ
	}
	ns = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, c, iM)
	a = m.M
	T = ns
dR:
	iO = 542
	if T != 0 {
		goto dS
	}
	d6 = iO
	d7 = 0
	goto be
bj:
	if 1073741823 < d3 {
		C = cH
		goto u
	}
	iC = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iC
	if iC != 0 {
		C = cH
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = cH
	goto u
dT:
	nj = *(*int32)(unsafe.Add(a, uint32(B)))
	d3 = nj
	cH = iz
	goto bj
dM:
	nh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ni = m.G17
	if nh != ni {
		goto dU
	}
	ix = *(*int32)(unsafe.Add(a, uint32(B)))
	if ix <= 1073741823 {
		goto dV
	}
	C = B
	goto u
dU:
	iz = m.Env.PyObject_Str(m, B)
	a = m.M
	if iz != 0 {
		goto dT
	}
	iA = B
	goto dN
dV:
	iy = ix + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = iy
	d3 = iy
	cH = B
	goto bj
dO:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	d4 = 0
	cJ = m.Env.PyObject_VectorcallMethod(m, np, b+128, int32(-2147483646), d4)
	a = m.M
	if cJ == d4 {
		iX = d4
		goto bf
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iG {
		goto v
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iH
	if iH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	goto v
bg:
	iF = 0
	nn = m.Env.PyList_Append(m, q, C)
	a = m.M
	if iF <= nn {
		goto v
	}
	iX = iF
	goto bf
dQ:
	nt = m.Env.PyObject_GetAttr(m, c, iM)
	a = m.M
	T = nt
	goto dR
dS:
	iP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iP {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = iP + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	iQ = 0
	cK = m.Env.PyObject_VectorcallMethod(m, nv, b+128, int32(-2147483646), iQ)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iR {
		goto aa
	}
	d5 = iR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d5
	if d5 != 0 {
		iT = d5
		goto dX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iS {
		goto aa
	}
	iT = iS
dX:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iU
	if iU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if cK != 0 {
		goto dJ
	}
	d6 = iO
	d7 = iQ
	goto be
}
func Fn9587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, kb, b, eA, cA, eB, do, eC, dp, eD, dq, eE, dr, kc, kd, ds int32
	var eF, dt, eG, du, eH, cB, ke, kf, kg, dv, kh, ki, eI, eJ, dw, dx int32
	var kj, dy, dz, aQ, aR, kk, kl, km, kn, eK, d, eL, ak, D, ko, kp int32
	var eM, kq, kr, eN, e, eO, eP, eQ, ks, kt, ku, dA, b8, dB, f, eR int32
	var kv, eS, kw, eT, kx, ky, E, eU, kz, kA, eV, eW, eX, eY, eZ, cC int32
	var kB, e0, kC, dC, cD, cE, cF, e1, cG, g, b9, af, al, kD, kE, e2 int32
	var kF, dD, e3, dE, e4, e5, dF, dG, e6, e7, kG, kH, kI, e8, e9, kJ int32
	var fa, kK, fb, kL, kM, F, kN, kO, kP, fc, fd, fe, kQ, dH, cH, ff int32
	var cI, fg, fh, I, p, cJ, fi, fj, fk, kR, dI, kS, ca, fl, fm, kT int32
	var kU, kV, fn, i, kW, fo, kX, fp, kY, kZ, A, am, cb, q, ax, k0 int32
	var fq, k1, fr, k2, k3, G, dJ, aS, fs, k4, k5, ft, fu, fv, cK, cc int32
	var k6, fw, cL, k7, dK, cM, cN, cO, fx, cP, cd, x, J, ay, k8, k9 int32
	var fy, la, dL, fz, dM, fA, dN, fB, dO, fC, fD, lb, lc, ld, fE, fF int32
	var fG, fH, le, lf, fI, az, fJ, dP, dQ, fK, fL, fM, fN, fO, fP, aT int32
	var ce, fQ, an, fR, fS, fT, fU, fV, fW, fX, fY, aU, fZ, cQ, f0, lg int32
	var lh, f1, f2, h, f3, f4, f5, f6, li, dR, lj, cf, f7, f8, lk, ll int32
	var lm, f9, y, ln, ga, lo, gb, lp, lq, j, cR, dS, cS, lr, ls, lt int32
	var lu, gc, gd, dT, ge, aA, gf, lv, dU, gg, lw, lx, H, ly, gh, lz int32
	var gi, lA, lB, k, dV, lC, lD, lE, lF, gj, gk, gl, gm, aB, gn, lG int32
	var dW, gp, lH, lI, K, lJ, gq, lK, gr, lL, lM, l, gs, lN, lO, lP int32
	var lQ, gt, gu, gv, aC, gw, lR, dX, gx, lS, lT, ao, lU, lV, dY, dZ int32
	var gy, gz, gA, gB, cg, aV, gC, gD, gE, aD, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, lW, d0, lX, d1, gQ, gR, cT, ch, ci, lY, lZ int32
	var l4, d2, gS, l5, gT, gU, v, gV, B, gW, l6, l7, gX, gY, gZ, g0 int32
	var g1, cU, d3, l8, g2, d4, d5, C, cV, aE, L, l9, ma, g3, mb, d6 int32
	var g4, d7, g5, d8, g6, d9, g7, g8, mc, md, me, g9, ha, hb, hc, cW int32
	var hd, he, ea, cj, hf, w, hg, hh, aW, ck, mf, mg, mh, hi, mi, eb int32
	var mj, cl, hj, hk, mk, ml, mm, hl, hm, ag, aX, hn, mn, mo, mp, ec int32
	var ed, ho, hp, hq, hr, hs, aY, cm, ht, mq, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, aw, mr, ee, ms, ef, hD, hE, cX, hF, ap, aq, ar, as int32
	var hG, cY, hH, at, r, s, c, t, n, mt, mu, mv, mw, mx, my, u int32
	var hI, hJ, au, eg, hK, hL, mz, mA, z, hM, hN, hO, mB, mC, hP, hQ int32
	var ah, mD, eh, mE, ei, hR, hS, cZ, hT, hU, hV, ej, hW, hX, hY, hZ int32
	var mF, mG, aZ, c0, c1, c2, c3, c4, c5, c6, h0, h1, h2, mH, mI, mJ int32
	var h3, h4, mK, mL, h5, h6, h7, mM, mN, h8, mO, mP, mQ, a0, mR, mS int32
	var a1, h9, ia, ib, ic, id, mT, mU, mV, ie, ig, ih, ii, ij, ik, il int32
	var im, in, c7, ek, el, em, en, eo, ep, eq, er, es, et, eu, io, ip int32
	var iq, ai, cn, co, cp, cq, cr, cs, ct, cu, ir, N, O, P, Q, R int32
	var S, T, U, V, W, is, ev, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var cv, iS, o, iT, iU, iV, iW, c8, X, Y, Z, aa, ab, ac, ad, ae int32
	var iX, iY, iZ, c9, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, ji, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, aj, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, jj, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, jk, jl, aF, aG, da, aH int32
	var aI, aJ, db, dc, dd, de, df, dg, aK, aL, aM, aN, aO, aP, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, bP, bQ, bR, bS, bT, bU, bV, ew, ex, ey, jI, jJ int32
	var jK, jL, jM, bW, bX, bY, bZ, b0, b1, b2, jN, b3, av, b4, cw, b5 int32
	var b6, b7, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, dh, jY, jZ, di int32
	var j0, j1, dj, j2, j3, cx, dk, mW, mX, mY, dl, j4, j5, dm, j6, j7 int32
	var dn, j8, j9, ka, cy, cz int32
	var mZ, m0 int64
	_, _ = kg, mY
	ez = 0
	kb = m.G0
	b = kb - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	eA = m.G1
	mZ = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = m0
	if l3 == ez {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA < 0 {
		goto m
	}
	if cA == 0 {
		goto ak
	}
	eB = l1 + l2<<2
	switch l2 {
	case 0:
		goto bk
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cB + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB + 24710
	ke = m.G10
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, cB+98279, b)
	a = m.M
n:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dm == 0 {
		goto x
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < j6 {
		goto x
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = j7
	if j7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
x:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dn == 0 {
		goto y
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < j8 {
		goto y
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = j9
	if j9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
y:
	ka = m.G1
	Fn9448(m, ka+60166, 335, ka+741)
	a = m.M
	cy = 0
	cz = b
o:
	m.G0 = cz + 96
	return cy
m:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl == 0 {
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < j4 {
		goto n
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = j5
	if j5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dk + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk + 24710
	mW = m.G10
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.Env.PyErr_Format(m, mX, dk+98279, b+32)
	a = m.M
	goto m
bn:
	cx = aR + 2
	goto f
bo:
	cx = aR + 3
	goto f
bp:
	cx = l2 + dx
	goto f
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
bq:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko)+87)))
	if kp&16 == 0 {
		goto br
	}
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eM + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	eN = 0
	e = m.Env.PyObject_VectorcallMethod(m, kr, b+80, int32(-2147483646), eN)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		goto an
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eP
	if eP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	if e != 0 {
		goto bt
	}
	ew = d
	ex = eN
	ey = 340
ao:
	jI = ew
	jJ = ex
	jK = ey
	jL = 0
bu:
	jM = 0
	bW = b
	bX = jM
	bY = jI
	bZ = jJ
	b0 = jK
	b1 = jL
	b2 = jM
g:
	jN = m.G1
	Fn9448(m, jN+60166, b0, jN+741)
	a = m.M
	b3 = 0
	av = bW
	b4 = bX
	cw = bY
	b5 = bZ
	b6 = b1
	b7 = b2
ap:
	if b5 == 0 {
		goto z
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jO {
		goto z
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jP
	if jP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
z:
	if b6 == 0 {
		goto A
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jQ {
		goto A
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jR
	if jR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
A:
	if b4 == 0 {
		goto B
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jS {
		goto B
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jT
	if jT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
B:
	if b7 == 0 {
		goto C
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jU {
		goto C
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jV
	if jV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	jW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jW {
		goto aq
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jX
	if jX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if dh == 0 {
		goto D
	}
	jY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jY {
		goto D
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jZ
	if jZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
D:
	di = *(*int32)(unsafe.Add(a, uint32(av)+68))
	if di == 0 {
		goto E
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < j0 {
		goto E
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = j1
	if j1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if dj == 0 {
		cy = b3
		cz = av
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < j2 {
		cy = b3
		cz = av
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = j3
	if j3 != 0 {
		cy = b3
		cz = av
		goto o
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	cy = b3
	cz = av
	goto o
ar:
	eI = 3
	eJ = l2 & eI
	if eJ == eI {
		dz = l2
		goto bv
	}
	dw = b + 64 + l2<<2
	dx = 0
bw:
	kj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if kj == 0 {
		goto bp
	}
	dy = dx + 1
	if eJ^dy != 3 {
		dw = dw + 4
		dx = dy
		goto bw
	}
	dz = l2 + dy
bv:
	if uint32(l2) < 3 {
		goto p
	}
	aQ = b + 64 + dz<<2
	aR = dz
bx:
	kk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if kk == 0 {
		cx = aR
		goto f
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if kl != 0 {
		goto by
	}
	cx = aR + 1
	goto f
bk:
	dv = 0
	kh = m.G1
	ki = Fn9537(m, l3, eB, b+80, dv, b+64, l2, cA, kh+60525, dv)
	a = m.M
	if ki < dv {
		goto m
	}
	goto ar
ak:
	if l2 != 3 {
		goto bm
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	eF = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eF + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eG + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eH + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
	goto p
al:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < eE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = eE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = 0
	kc = m.G1
	kd = Fn9537(m, l3, eB, b+80, dr, b+64, l2, cA, kc+60525, dr)
	a = m.M
	if kd < dr {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto ar
am:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < eD {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = eD + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	goto al
bl:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < eC {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = eC + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	goto am
by:
	km = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if km == 0 {
		goto bn
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	if kn == 0 {
		goto bo
	}
	eK = aR + 4
	if eK != 3 {
		aQ = aQ + 16
		aR = eK
		goto bx
	}
	goto p
c:
	bW = bP
	bX = bU
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	b2 = bV
	goto g
q:
	if aK == 0 {
		goto F
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jm {
		goto F
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jn
	if jn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
F:
	if aI == 0 {
		goto G
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jo {
		goto G
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jp
	if jp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if aP == 0 {
		goto H
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jq {
		goto H
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jr
	if jr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	if aO == 0 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < js {
		goto I
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jt
	if jt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if aN == 0 {
		goto J
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ju {
		goto J
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jv
	if jv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jw {
		goto K
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jx
	if jx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jy {
		goto L
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jz
	if jz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aF == 0 {
		goto M
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jA {
		goto M
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jB
	if jB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
M:
	if aH == 0 {
		goto N
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jC {
		goto N
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jD
	if jD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	if aL == 0 {
		goto O
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jE {
		goto O
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jF
	if jF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
O:
	if aG == 0 {
		goto P
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jG {
		goto P
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jH
	if jH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	bP = da
	bQ = db
	bR = dc
	bS = dd
	bT = de
	bU = df
	bV = dg
	goto c
r:
	jk = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jk {
		aF = bw
		aG = bx
		da = by
		aH = bz
		aI = bA
		aJ = bB
		db = bC
		dc = bD
		dd = bE
		de = bF
		df = bG
		dg = bH
		aK = bJ
		aL = bK
		aM = bL
		aN = bM
		aO = bN
		aP = bO
		goto q
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jl
	if jl != 0 {
		aF = bw
		aG = bx
		da = by
		aH = bz
		aI = bA
		aJ = bB
		db = bC
		dc = bD
		dd = bE
		de = bF
		df = bG
		dg = bH
		aK = bJ
		aL = bK
		aM = bL
		aN = bM
		aO = bN
		aP = bO
		goto q
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	aF = bw
	aG = bx
	da = by
	aH = bz
	aI = bA
	aJ = bB
	db = bC
	dc = bD
	dd = bE
	de = bF
	df = bG
	dg = bH
	aK = bJ
	aL = bK
	aM = bL
	aN = bM
	aO = bN
	aP = bO
	goto q
d:
	jj = 0
	bw = bl
	bx = bm
	by = b
	bz = bn
	bA = bo
	bB = bp
	bC = d
	bD = e
	bE = bq
	bF = f
	bG = p
	bH = jj
	bI = g
	bJ = jj
	bK = br
	bL = bs
	bM = bt
	bN = bu
	bO = bv
	goto r
as:
	aj = 0
	bl = aj
	bm = aj
	bn = aj
	bo = aj
	bp = aj
	bq = 343
	br = aj
	bs = aj
	bt = aj
	bu = aj
	bv = aj
	goto d
h:
	if be == 0 {
		aF = a2
		aG = a3
		da = a4
		aH = a5
		aI = a6
		aJ = a7
		db = a8
		dc = a9
		dd = ba
		de = bb
		df = bc
		dg = bd
		aK = bf
		aL = bg
		aM = bh
		aN = bi
		aO = bj
		aP = bk
		goto q
	}
	bw = a2
	bx = a3
	by = a4
	bz = a5
	bA = a6
	bB = a7
	bC = a8
	bD = a9
	bE = ba
	bF = bb
	bG = bc
	bH = bd
	bI = be
	bJ = bf
	bK = bg
	bL = bh
	bM = bi
	bN = bj
	bO = bk
	goto r
at:
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
	a2 = i1
	a3 = i2
	a4 = b
	a5 = i3
	a6 = i4
	a7 = i5
	a8 = i7
	a9 = i8
	ba = i9
	bb = ja
	bc = jb
	bd = jc
	be = jd
	bf = i6
	bg = je
	bh = jf
	bi = jg
	bj = jh
	bk = ji
	goto h
a:
	iX = *(*int32)(unsafe.Add(a, uint32(X)))
	if iX <= 1073741823 {
		goto bF
	}
	iY = 0
	a2 = Y
	a3 = Z
	a4 = b
	a5 = aa
	a6 = i
	a7 = ab
	a8 = d
	a9 = e
	ba = ac
	bb = f
	bc = p
	bd = iY
	be = g
	bf = iY
	bg = ad
	bh = x
	bi = ae
	bj = q
	bk = A
	goto h
au:
	c8 = 0
	X = h
	Y = c8
	Z = iU
	aa = c8
	ab = c8
	ac = iV
	ad = c8
	ae = iW
	goto a
av:
	iT = 0
	iU = iT
	iV = 344
	iW = iT
	goto au
bG:
	iS = is + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iS
	o = 0
	if iS != 0 {
		a2 = o
		a3 = o
		a4 = b
		a5 = o
		a6 = O
		a7 = o
		a8 = Q
		a9 = R
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = P
		bg = o
		bh = o
		bi = o
		bj = o
		bk = o
		goto h
	}
	i0 = N
	i1 = o
	i2 = o
	i3 = o
	i4 = O
	i5 = o
	i6 = P
	i7 = Q
	i8 = R
	i9 = S
	ja = T
	jb = U
	jc = V
	jd = W
	je = o
	jf = o
	jg = o
	jh = o
	ji = o
	goto at
aw:
	cv = 0
	a2 = cv
	a3 = cv
	a4 = b
	a5 = cv
	a6 = iF
	a7 = cv
	a8 = iG
	a9 = iH
	ba = iI
	bb = iJ
	bc = iK
	bd = iL
	be = iM
	bf = iN
	bg = cv
	bh = iO
	bi = iP
	bj = iQ
	bk = iR
	goto h
ax:
	iF = it
	iG = iu
	iH = iv
	iI = iw
	iJ = ix
	iK = iy
	iL = iz
	iM = iA
	iN = iB
	iO = 0
	iP = iC
	iQ = iD
	iR = iE
	goto aw
b:
	is = *(*int32)(unsafe.Add(a, uint32(N)))
	if is <= 1073741823 {
		goto bG
	}
	ev = 0
	it = O
	iu = Q
	iv = R
	iw = S
	ix = T
	iy = U
	iz = V
	iA = W
	iB = P
	iC = ev
	iD = ev
	iE = ev
	goto ax
i:
	ir = 0
	N = cn
	O = ir
	P = ir
	Q = co
	R = cp
	S = cq
	T = cr
	U = cs
	V = ct
	W = cu
	goto b
ay:
	ai = 0
	bw = ai
	bx = ai
	by = b
	bz = ai
	bA = ai
	bB = io
	bC = r
	bD = s
	bE = ip
	bF = c
	bG = t
	bH = n
	bI = iq
	bJ = ai
	bK = ai
	bL = ai
	bM = ai
	bN = ai
	bO = ai
	goto r
Q:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	N = ek
	O = em
	P = en
	Q = eo
	R = ep
	S = eq
	T = er
	U = es
	V = et
	W = eu
	goto b
bH:
	ik = *(*int32)(unsafe.Add(a, uint32(z)))
	if ik <= 1073741823 {
		goto bI
	}
	il = 0
	N = u
	O = il
	P = il
	Q = r
	R = s
	S = 359
	T = c
	U = t
	V = n
	W = c
	goto b
bJ:
	h0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < h0 {
		goto az
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = h1
	if h1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	h2 = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[177])))
	mJ = m.Env.PyObject_SetItem(m, ak, mI, aZ)
	a = m.M
	if h2 <= mJ {
		goto bK
	}
	io = h2
	ip = 359
	iq = aZ
	goto ay
s:
	cn = c0
	co = c1
	cp = c2
	cq = c3
	cr = c4
	cs = c5
	ct = c6
	cu = 0
	goto i
aA:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[178])))
	mv = m.Env.PyObject_SetItem(m, ak, mu, c)
	a = m.M
	if 0 <= mv {
		goto bL
	}
	bP = b
	bQ = r
	bR = s
	bS = 357
	bT = c
	bU = t
	bV = n
	goto c
br:
	ci = 0
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[179])))
	l4 = m.Env.PyObject_HasAttrWithError(m, d, lZ)
	a = m.M
	switch l4 + 1 {
	case 0:
		bW = b
		bX = ci
		bY = d
		bZ = ci
		b0 = 351
		b1 = ci
		b2 = ci
		goto g
	case 1:
		goto bM
	default:
		v = d
	}
bN:
	gV = 0
	B = m.Env.PyList_New(m, gV)
	a = m.M
	if B != 0 {
		goto bO
	}
	ew = v
	ex = gV
	ey = 353
	goto ao
bt:
	eQ = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[180])))
	ku = m.Env.PyObject_SetItem(m, ak, kt, e)
	a = m.M
	if !(eQ <= ku) {
		dA = 0
		c0 = e
		c1 = d
		c2 = eQ
		c3 = 340
		c4 = dA
		c5 = dA
		c6 = dA
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
	if b8 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	dB = 0
	f = m.Env.PyList_New(m, dB)
	a = m.M
	if f == 0 {
		eR = 0
		bW = b
		bX = dB
		bY = d
		bZ = e
		b0 = 341
		b1 = eR
		b2 = eR
		goto g
	}
	kv = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[181])))
	kw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if eT == 0 {
		goto bP
	}
	kx = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, eS)
	a = m.M
	E = kx
bQ:
	if E != 0 {
		goto bR
	}
	bW = b
	bX = dB
	bY = d
	bZ = e
	b0 = 342
	b1 = f
	b2 = 0
	goto g
bP:
	ky = m.Env.PyObject_GetAttr(m, e, eS)
	a = m.M
	E = ky
	goto bQ
bR:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kz = m.G20
	if eU == kz {
		goto bS
	}
	kA = m.G21
	if eU != kA {
		goto bT
	}
bS:
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	if eV <= 1073741823 {
		goto bU
	}
	cG = 0
	g = E
	b9 = 0
S:
	af = 0
	al = cG
T:
	if b9 != 0 {
		goto bV
	}
	kD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kE = m.G20
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kD != kE {
		goto bW
	}
	if e2 <= al {
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(kF+al<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if e3 < 1073741824 {
		e5 = e3
		dF = dD
		goto aB
	}
	dG = dD
aC:
	p = dG
	cJ = al + 1
bX:
	if af == 0 {
		goto U
	}
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fi {
		goto U
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fj
	if fj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	fk = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[182])))
	dI = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[183])))
	kS = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, kR, dI, kS)
	a = m.M
	if ca == 0 {
		goto bY
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		i = ca
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
	i = ca
aD:
	kW = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[184])))
	kX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fp == 0 {
		goto bZ
	}
	kY = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, p, fo)
	a = m.M
	A = kY
b0:
	if A != 0 {
		goto b1
	}
	am = 0
	bl = am
	bm = am
	bn = am
	bo = i
	bp = am
	bq = 343
	br = am
	bs = am
	bt = am
	bu = am
	bv = am
	goto d
aE:
	if 1073741823 < dC {
		cG = cD
		g = cE
		b9 = cF
		goto S
	}
	e1 = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e1
	if e1 != 0 {
		cG = cD
		g = cE
		b9 = cF
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	cG = cD
	g = cE
	b9 = cF
	goto S
bT:
	eY = 342
	eZ = 0
	cC = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cC != 0 {
		goto b2
	}
	c0 = E
	c1 = d
	c2 = e
	c3 = eY
	c4 = f
	c5 = eZ
	c6 = 0
	goto s
bU:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = eW
	eX = 0
	dC = eW
	cD = eX
	cE = E
	cF = eX
	goto aE
b2:
	kB = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	if e0 == 0 {
		cn = E
		co = d
		cp = e
		cq = eY
		cr = f
		cs = eZ
		ct = 0
		cu = cC
		goto i
	}
	kC = *(*int32)(unsafe.Add(a, uint32(E)))
	dC = kC
	cD = -1
	cE = cC
	cF = e0
	goto aE
aF:
	I = 0
	bw = I
	bx = I
	by = b
	bz = I
	bA = I
	bB = I
	bC = d
	bD = e
	bE = fg
	bF = f
	bG = af
	bH = I
	bI = fh
	bJ = I
	bK = I
	bL = I
	bM = I
	bN = I
	bO = I
	goto r
t:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	kJ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[185])))
	kK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fb == 0 {
		goto b3
	}
	kL = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, e, fa)
	a = m.M
	F = kL
b4:
	if F != 0 {
		goto b5
	}
	bW = b
	bX = af
	bY = d
	bZ = e
	b0 = 348
	b1 = f
	b2 = 0
	goto g
bV:
	e6 = m.T0[b9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if e6 != 0 {
		p = e6
		cJ = al
		goto bX
	}
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto t
	}
	kG = m.G22
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn9470(m, e7, kH)
	a = m.M
	if kI != 0 {
		goto b6
	}
	fg = 342
	fh = g
	goto aF
aB:
	*(*int32)(unsafe.Add(a, uint32(dF))) = e5 + 1
	dG = dF
	goto aC
bW:
	if e2 <= al {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g+16+al<<2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < e4 {
		dG = dE
		goto aC
	}
	e5 = e4
	dF = dE
	goto aB
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
b3:
	kM = m.Env.PyObject_GetAttr(m, e, fa)
	a = m.M
	F = kM
	goto b4
b5:
	kN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kO = m.G20
	if kN != kO {
		goto aH
	}
	kP = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, F)
	a = m.M
	if kP == 0 {
		goto aH
	}
	fc = *(*int32)(unsafe.Add(a, uint32(F)))
	if fc <= 1073741823 {
		goto b7
	}
	cI = F
V:
	r = d
	s = e
	c = f
	t = af
	n = cI
	goto aA
aI:
	if 1073741823 < dH {
		cI = cH
		goto V
	}
	ff = dH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		cI = cH
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	cI = cH
	goto V
aH:
	fe = m.Env.PySequence_List(m, F)
	a = m.M
	if fe != 0 {
		goto b8
	}
	fg = 348
	fh = F
	goto aF
b7:
	fd = fc + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = fd
	dH = fd
	cH = F
	goto aI
b8:
	kQ = *(*int32)(unsafe.Add(a, uint32(F)))
	dH = kQ
	cH = fe
	goto aI
bY:
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto b9
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fm, kU)
	a = m.M
	if kV == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fn = Fn9455(m, dI)
	a = m.M
	if fn == 0 {
		goto as
	}
	i = fn
	goto aD
bZ:
	kZ = m.Env.PyObject_GetAttr(m, p, fo)
	a = m.M
	A = kZ
	goto b0
b1:
	cb = 0
	q = m.Env.PyList_New(m, cb)
	a = m.M
	if q == 0 {
		ax = 0
		bl = ax
		bm = ax
		bn = ax
		bo = i
		bp = cb
		bq = 344
		br = ax
		bs = ax
		bt = ax
		bu = ax
		bv = A
		goto d
	}
	k0 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[186])))
	k1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fr == 0 {
		goto ca
	}
	k2 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, p, fq)
	a = m.M
	G = k2
cb:
	dJ = 347
	if G != 0 {
		goto cc
	}
	aS = 0
	bl = aS
	bm = aS
	bn = aS
	bo = i
	bp = cb
	bq = dJ
	br = aS
	bs = aS
	bt = aS
	bu = q
	bv = A
	goto d
ca:
	k3 = m.Env.PyObject_GetAttr(m, p, fq)
	a = m.M
	G = k3
	goto cb
cc:
	fs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k4 = m.G20
	if fs == k4 {
		goto cd
	}
	k5 = m.G21
	if fs != k5 {
		goto ce
	}
cd:
	ft = *(*int32)(unsafe.Add(a, uint32(G)))
	if ft <= 1073741823 {
		goto cf
	}
	cP = 0
	cd = 0
	x = G
W:
	J = 0
	ay = cP
cg:
	if cd != 0 {
		goto ch
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k9 = m.G20
	fy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if k8 != k9 {
		goto ci
	}
	if fy <= ay {
		goto u
	}
	la = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(la+ay<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(dL)))
	if fz < 1073741824 {
		dN = dL
		fB = fz
		goto aJ
	}
	dO = dL
aK:
	h = dO
	f3 = ay + 1
cj:
	if J == 0 {
		goto X
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f4 {
		goto X
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f5
	if f5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	f6 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[182])))
	dR = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[187])))
	lj = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, li, dR, lj)
	a = m.M
	if cf == 0 {
		goto ck
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f7 {
		y = cf
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = f7 + 1
	y = cf
aL:
	ln = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[184])))
	lo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if gb == 0 {
		goto cl
	}
	lp = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, h, ga)
	a = m.M
	j = lp
cm:
	cR = 344
	dS = 0
	if j != 0 {
		goto cn
	}
	cS = 0
	X = h
	Y = cS
	Z = cS
	aa = cS
	ab = y
	ac = cR
	ad = cS
	ae = dS
	goto a
aM:
	if 1073741823 < dK {
		cP = cM
		cd = cN
		x = cO
		goto W
	}
	fx = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fx
	if fx != 0 {
		cP = cM
		cd = cN
		x = cO
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	cP = cM
	cd = cN
	x = cO
	goto W
ce:
	cK = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if cK != 0 {
		goto co
	}
	cc = 0
	bl = cc
	bm = cc
	bn = cc
	bo = i
	bp = cb
	bq = dJ
	br = cc
	bs = cc
	bt = G
	bu = q
	bv = A
	goto d
cf:
	fu = ft + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = fu
	fv = 0
	dK = fu
	cM = fv
	cN = fv
	cO = G
	goto aM
co:
	k6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if fw == 0 {
		cL = 0
		bl = cL
		bm = cL
		bn = cL
		bo = i
		bp = cb
		bq = dJ
		br = cL
		bs = cK
		bt = G
		bu = q
		bv = A
		goto d
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(G)))
	dK = k7
	cM = -1
	cN = fw
	cO = cK
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	fQ = 0
	an = Fn9439(m, ce, fP, fO, fQ)
	a = m.M
	if aT == fQ {
		goto Y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fR {
		goto Y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fS
	if fS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Y:
	fT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	fV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fV {
		goto aP
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fW
	if fW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fX {
		goto aQ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fY
	if fY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aQ:
	if an != 0 {
		goto cp
	}
	aU = 0
	it = aU
	iu = d
	iv = e
	iw = 343
	ix = f
	iy = p
	iz = aU
	iA = g
	iB = aU
	iC = aU
	iD = aU
	iE = aU
	goto ax
cq:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < fK {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = fK + 1
cr:
	fL = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < fL {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = fL + 1
cs:
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto aR
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aR:
	fO = 3
	fP = b + 80
	aT = dQ
	ce = dP
	goto aN
ct:
	fI = 347
	az = 0
	if J != 0 {
		X = J
		Y = az
		Z = az
		aa = az
		ab = az
		ac = fI
		ad = az
		ae = az
		goto a
	}
	fJ = 0
	iF = i
	iG = d
	iH = e
	iI = fI
	iJ = f
	iK = p
	iL = fJ
	iM = g
	iN = fJ
	iO = x
	iP = az
	iQ = q
	iR = A
	goto aw
u:
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fE {
		goto aS
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fF
	if fF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	if J == 0 {
		goto Z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fG {
		goto Z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fH
	if fH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	le = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lf = m.G43
	if le == lf {
		goto cq
	}
	fO = -2147483646
	fP = b + 84
	aT = 0
	ce = i
	goto aN
ch:
	fC = m.T0[cd].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if fC != 0 {
		h = fC
		f3 = ay
		goto cj
	}
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto u
	}
	lb = m.G22
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = Fn9470(m, fD, lc)
	a = m.M
	if ld == 0 {
		goto ct
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aJ:
	*(*int32)(unsafe.Add(a, uint32(dN))) = fB + 1
	dO = dN
	goto aK
ci:
	if fy <= ay {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(x+16+ay<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < fA {
		dO = dM
		goto aK
	}
	dN = dM
	fB = fA
	goto aJ
cp:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fZ <= cQ {
		goto aT
	}
	if cQ <= fZ>>1 {
		goto aT
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f0 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cQ + 1
	lg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(lg+cQ<<2))) = an
cv:
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		af = p
		al = cJ
		goto T
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		af = p
		al = cJ
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	af = p
	al = cJ
	goto T
aT:
	lh = m.Env.PyList_Append(m, f, an)
	a = m.M
	if lh != -1 {
		goto cv
	}
	cn = an
	co = d
	cp = e
	cq = 343
	cr = f
	cs = p
	ct = 0
	cu = g
	goto i
ck:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto cw
	}
	lk = m.G11
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, f8, ll)
	a = m.M
	if lm == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	f9 = Fn9455(m, dR)
	a = m.M
	if f9 == 0 {
		goto av
	}
	y = f9
	goto aL
cl:
	lq = m.Env.PyObject_GetAttr(m, h, ga)
	a = m.M
	j = lq
	goto cm
cn:
	lr = m.G31
	if j == lr {
		goto aU
	}
	ls = m.G30
	if j == ls {
		goto aU
	}
	lt = m.G5
	if j != lt {
		goto cx
	}
aU:
	lu = m.G31
	ge = base.B2i32(j == lu)
cy:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if ge != 0 {
		goto cz
	}
	if 1073741823 < aA {
		goto aV
	}
	gf = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aV:
	lv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[188])))
	gg = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gg {
		H = dU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gg + 1
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[188])))
	H = lx
j:
	ly = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[189])))
	lz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gi == 0 {
		goto cA
	}
	lA = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, h, gh)
	a = m.M
	k = lA
cB:
	if k != 0 {
		goto cC
	}
	dV = 0
	X = h
	Y = H
	Z = dV
	aa = dV
	ab = y
	ac = 345
	ad = dV
	ae = dS
	goto a
cx:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gc <= gd {
		ge = gd
		goto cy
	}
	dT = 0
	X = h
	Y = dT
	Z = gc
	aa = j
	ab = y
	ac = cR
	ad = dT
	ae = dT
	goto a
cz:
	if 1073741823 < aA {
		H = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
	if aA == 1073741823 {
		H = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		H = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	H = j
	goto j
cA:
	lB = m.Env.PyObject_GetAttr(m, h, gh)
	a = m.M
	k = lB
	goto cB
cC:
	lC = m.G31
	if k == lC {
		goto aW
	}
	lD = m.G30
	if k == lD {
		goto aW
	}
	lE = m.G5
	if k != lE {
		goto cD
	}
aW:
	lF = m.G31
	gm = base.B2i32(k == lF)
cE:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if gm != 0 {
		goto cF
	}
	if 1073741823 < aB {
		goto aX
	}
	gn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gn
	if gn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	lG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[188])))
	gp = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gp {
		K = dW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = gp + 1
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[188])))
	K = lI
k:
	lJ = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[190])))
	lK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if gr == 0 {
		goto cG
	}
	lL = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, h, gq)
	a = m.M
	l = lL
cH:
	if l != 0 {
		goto cI
	}
	gs = 0
	X = h
	Y = H
	Z = gs
	aa = K
	ab = y
	ac = 346
	ad = gs
	ae = dS
	goto a
cD:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gj <= gk {
		gm = gk
		goto cE
	}
	gl = 0
	X = h
	Y = H
	Z = gj
	aa = gl
	ab = y
	ac = 345
	ad = k
	ae = gl
	goto a
cF:
	if 1073741823 < aB {
		K = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	if aB == 1073741823 {
		K = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		K = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	K = k
	goto k
cG:
	lM = m.Env.PyObject_GetAttr(m, h, gq)
	a = m.M
	l = lM
	goto cH
cI:
	lN = m.G31
	if l == lN {
		goto aY
	}
	lO = m.G30
	if l == lO {
		goto aY
	}
	lP = m.G5
	if l != lP {
		goto cJ
	}
aY:
	lQ = m.G31
	gv = base.B2i32(l == lQ)
cK:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if gv != 0 {
		goto cL
	}
	if 1073741823 < aC {
		goto aZ
	}
	gw = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	lR = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[188])))
	gx = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gx {
		ao = dX
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gx + 1
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[188])))
	ao = lT
l:
	lU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lV = m.G43
	if lU == lV {
		goto cM
	}
	cg = y
	aV = 0
	gC = b + 80 | 4
	gD = -2147483645
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	gE = 0
	aD = Fn9439(m, cg, gC, gD, gE)
	a = m.M
	if aV == gE {
		goto aa
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gF {
		goto aa
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gG
	if gG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aa:
	gH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gH {
		goto a0
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gI
	if gI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	gJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gJ {
		goto a1
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gK
	if gK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gL {
		goto a2
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gM
	if gM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a2:
	gN = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gN {
		goto a3
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gO
	if gO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a3:
	gP = 0
	if aD != 0 {
		goto cO
	}
	iU = gP
	iV = cR
	iW = 0
	goto au
cJ:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if gt <= gu {
		gv = gu
		goto cK
	}
	X = h
	Y = H
	Z = l
	aa = K
	ab = y
	ac = 346
	ad = 0
	ae = gt
	goto a
cL:
	if 1073741823 < aC {
		ao = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
	if aC == 1073741823 {
		ao = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		ao = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ao = l
	goto l
cM:
	dY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gy {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gy + 1
cP:
	gz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gz {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gz + 1
cQ:
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gA {
		goto a4
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gB
	if gB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a4:
	cg = dY
	aV = dZ
	gC = b + 80
	gD = 4
	goto cN
cO:
	lW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lW <= d0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d0 + 1
	lX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(lX+d0<<2))) = aD
	cT = 0
ab:
	ch = 0
	if cT == ch {
		J = h
		ay = f3
		goto cg
	}
	X = h
	Y = ch
	Z = gP
	aa = ch
	ab = ch
	ac = cR
	ad = ch
	ae = aD
	goto a
cR:
	d1 = m.Env.PyList_Append(m, q, aD)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gQ {
		cT = d1
		goto ab
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gR
	if gR != 0 {
		cT = d1
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	cT = d1
	goto ab
bM:
	d2 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d2 == 0 {
		ew = d
		ex = ci
		ey = 352
		goto ao
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gS {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gS + 1
cS:
	l5 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	v = d2
	goto bN
bO:
	gW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l6 = m.G20
	if gW == l6 {
		goto cT
	}
	l7 = m.G21
	if gW != l7 {
		goto cU
	}
cT:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gY {
		d5 = gX
		C = v
		cV = gX
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gY + 1
	gZ = 0
	d5 = gZ
	C = v
	cV = gZ
a6:
	aE = d5
	L = 0
cV:
	if cV != 0 {
		goto cW
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ma = m.G20
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if l9 != ma {
		goto cX
	}
	if g3 <= aE {
		goto v
	}
	mb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(mb+aE<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if g4 < 1073741824 {
		d8 = d6
		g6 = g4
		goto a7
	}
	d9 = d6
a8:
	hf = aE + 1
	w = d9
cY:
	if L == 0 {
		goto ac
	}
	hg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hg {
		goto ac
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hh
	if hh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	aW = 353
	ck = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[181])))
	mh = m.Env.PyObject_HasAttrWithError(m, w, mg)
	a = m.M
	switch mh + 1 {
	case 0:
		ap = w
		aq = ck
		ar = ck
		as = aW
		goto e
	case 1:
		goto cZ
	default:
	}
	hm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hm {
		aw = w
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hm + 1
	aw = w
a9:
	mr = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if mr <= ee {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ee + 1
	ms = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(ms+ee<<2))) = aw
	cX = 0
ad:
	hF = 0
	if cX == hF {
		aE = hf
		L = w
		goto cV
	}
	ap = w
	aq = aw
	ar = hF
	as = aW
e:
	hG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hG <= 1073741823 {
		goto c1
	}
	cY = 0
	N = B
	O = aq
	P = ar
	Q = v
	R = cY
	S = as
	T = cY
	U = cY
	V = cY
	W = C
	goto b
cU:
	g0 = 355
	g1 = 0
	cU = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if cU == 0 {
		d3 = 0
		c0 = B
		c1 = v
		c2 = g1
		c3 = g0
		c4 = d3
		c5 = d3
		c6 = d3
		goto s
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(l8)+112))
	if g2 != 0 {
		d5 = -1
		C = cU
		cV = g2
		goto a6
	}
	d4 = 0
	cn = B
	co = v
	cp = g1
	cq = g0
	cr = d4
	cs = d4
	ct = d4
	cu = cU
	goto i
c2:
	he = 355
	ea = 0
	if L != 0 {
		ap = L
		aq = ea
		ar = ea
		as = he
		goto e
	}
	cj = 0
	N = B
	O = cj
	P = ea
	Q = v
	R = cj
	S = he
	T = cj
	U = cj
	V = cj
	W = C
	goto b
v:
	g9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g9 {
		goto ba
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ha
	if ha != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ba:
	if L == 0 {
		goto ae
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hb {
		goto ae
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hc
	if hc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	cW = 0
	hd = m.Env.PyList_New(m, cW)
	a = m.M
	if hd == cW {
		goto c3
	}
	r = v
	s = cW
	c = B
	t = 0
	n = hd
	goto aA
cW:
	g7 = m.T0[cV].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if g7 != 0 {
		hf = aE
		w = g7
		goto cY
	}
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto v
	}
	mc = m.G22
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = Fn9470(m, g8, md)
	a = m.M
	if me == 0 {
		goto c2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
a7:
	*(*int32)(unsafe.Add(a, uint32(d8))) = g6 + 1
	d9 = d8
	goto a8
cX:
	if g3 <= aE {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(C+16+aE<<2)))
	g5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g5 {
		d9 = d7
		goto a8
	}
	d8 = d7
	g6 = g5
	goto a7
c3:
	jI = v
	jJ = cW
	jK = 356
	jL = B
	goto bu
af:
	aX = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aX == 0 {
		ap = w
		aq = ck
		ar = ag
		as = aW
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hn {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hn + 1
c4:
	mn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(mn))) = w
	mo = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mp = m.G43
	if mo == mp {
		goto c5
	}
	hs = -2147483646
	aY = 0
	cm = ag
	ht = b + 84
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	hu = 0
	hv = Fn9439(m, cm, ht, hs, hu)
	a = m.M
	if aY == hu {
		goto ag
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hw {
		goto ag
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hx
	if hx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ag:
	hy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hy {
		goto bb
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hz
	if hz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bb:
	hA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hA {
		goto bc
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hB
	if hB != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bc:
	if hv != 0 {
		aw = hv
		goto a9
	}
	hC = 0
	ap = w
	aq = hC
	ar = hC
	as = aW
	goto e
cZ:
	hi = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[182])))
	eb = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[183])))
	mj = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, mi, eb, mj)
	a = m.M
	if cl == 0 {
		goto c7
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hj {
		ag = cl
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hj + 1
	ag = cl
	goto af
c7:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto bd
	}
	mk = m.G11
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, hk, ml)
	a = m.M
	if mm != 0 {
		goto c8
	}
	ap = w
	aq = ck
	ar = 0
	as = aW
	goto e
bd:
	hl = Fn9455(m, eb)
	a = m.M
	if hl != 0 {
		ag = hl
		goto af
	}
	ap = w
	aq = ck
	ar = 0
	as = aW
	goto e
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
c5:
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ho {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = ho + 1
c9:
	hp = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hp {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hp + 1
da:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto be
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	hs = 3
	aY = ed
	cm = ec
	ht = b + 80
	goto c6
c0:
	ef = m.Env.PyList_Append(m, B, aw)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		cX = ef
		goto ad
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		cX = ef
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	cX = ef
	goto ad
c1:
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hH
	at = 0
	if hH == at {
		ek = B
		el = ap
		em = aq
		en = ar
		eo = v
		ep = at
		eq = as
		er = at
		es = at
		et = at
		eu = C
		goto Q
	}
	N = B
	O = aq
	P = ar
	Q = v
	R = at
	S = as
	T = at
	U = at
	V = at
	W = C
	goto b
bL:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[191])))
	my = m.Env.PyObject_SetItem(m, ak, mx, n)
	a = m.M
	if !(0 <= my) {
		bP = b
		bQ = r
		bR = s
		bS = 358
		bT = c
		bU = t
		bV = n
		goto c
	}
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		bP = b
		bQ = r
		bR = s
		bS = 359
		bT = c
		bU = t
		bV = n
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hI + 1
db:
	hJ = 0
	au = hJ
	eg = hJ
	hK = -1
dc:
	hL = hK + 1
	mz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mz <= hL {
		goto dd
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(mA+eg)))
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hM + 1
de:
	if au == 0 {
		goto ah
	}
	hN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hN {
		goto ah
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hO
	if hO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	mB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mC = m.G17
	if mB != mC {
		goto df
	}
	hP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hP {
		ah = z
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hP + 1
	ah = z
bf:
	mD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if mD <= eh {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eh + 1
	mE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(mE+eh<<2))) = ah
	cZ = 0
ai:
	if cZ == 0 {
		au = z
		eg = eg + 4
		hK = hL
		goto dc
	}
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if hT <= 1073741823 {
		goto dh
	}
	N = u
	O = ah
	P = 0
	Q = r
	R = s
	S = 359
	T = c
	U = t
	V = n
	W = c
	goto b
dd:
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hW {
		goto bg
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	if hX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	if au == 0 {
		goto aj
	}
	hY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hY {
		goto aj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hZ
	if hZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aj:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[192])))
	aZ = m.Env.PyUnicode_Join(m, mG, u)
	a = m.M
	if aZ != 0 {
		goto bJ
	}
	c0 = u
	c1 = r
	c2 = s
	c3 = 359
	c4 = c
	c5 = t
	c6 = n
	goto s
df:
	hQ = m.Env.PyObject_Str(m, z)
	a = m.M
	if hQ == 0 {
		goto bH
	}
	ah = hQ
	goto bf
dg:
	ei = m.Env.PyList_Append(m, u, ah)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hR {
		cZ = ei
		goto ai
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hS
	if hS != 0 {
		cZ = ei
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	cZ = ei
	goto ai
dh:
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	hV = 359
	ej = 0
	if hU == ej {
		ek = u
		el = z
		em = ah
		en = ej
		eo = r
		ep = s
		eq = hV
		er = c
		es = t
		et = n
		eu = c
		goto Q
	}
	N = u
	O = ah
	P = ej
	Q = r
	R = s
	S = hV
	T = c
	U = t
	V = n
	W = c
	goto b
bK:
	h3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h3 {
		goto bh
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h4
	if h4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[180])))
	h5 = m.Env.PySequence_Contains(m, ak, mL)
	a = m.M
	if !(0 <= h5) {
		bP = b
		bQ = r
		bR = s
		bS = 360
		bT = c
		bU = t
		bV = n
		goto c
	}
	if h5 != 0 {
		goto w
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h6 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = h6 + 1
di:
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mM = m.G9
	mN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[177])))
	if h7 == mM {
		goto dj
	}
	mO = m.G28
	if h7 != mO {
		goto dk
	}
dj:
	mP = Fn9573(m, ak, h8)
	a = m.M
	a0 = mP
dl:
	if a0 != 0 {
		goto dm
	}
	cn = D
	co = r
	cp = s
	cq = 361
	cr = c
	cs = t
	ct = n
	cu = 0
	goto i
w:
	ih = m.G5
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	if ii <= 1073741823 {
		goto dn
	}
	b3 = ih
	av = b
	b4 = t
	cw = r
	b5 = s
	b6 = c
	b7 = n
	goto ap
dk:
	mQ = m.Env.PyObject_GetItem(m, ak, h8)
	a = m.M
	a0 = mQ
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a1 = m.Env.PyObject_VectorcallMethod(m, mS, b+80, int32(-2147483646), int32(0))
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h9 {
		goto bi
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ia
	if ia != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bi:
	ib = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ib {
		goto bj
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ic
	if ic != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bj:
	if a1 == 0 {
		bP = b
		bQ = r
		bR = s
		bS = 361
		bT = c
		bU = t
		bV = n
		goto c
	}
	id = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[180])))
	mV = m.Env.PyObject_SetItem(m, ak, mU, a1)
	a = m.M
	if !(id <= mV) {
		io = id
		ip = 361
		iq = a1
		goto ay
	}
	ie = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ie {
		goto w
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ig
	if ig != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto w
dn:
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(ij))) = ii + 1
	b3 = ij
	av = b
	b4 = t
	cw = r
	b5 = s
	b6 = c
	b7 = n
	goto ap
bI:
	im = ik + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = im
	in = 359
	c7 = 0
	if im != 0 {
		N = u
		O = c7
		P = c7
		Q = r
		R = s
		S = in
		T = c
		U = t
		V = n
		W = c
		goto b
	}
	ek = u
	el = z
	em = c7
	en = c7
	eo = r
	ep = s
	eq = in
	er = c
	es = t
	et = n
	eu = c
	goto Q
bF:
	iZ = iX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iZ
	c9 = 0
	if iZ != 0 {
		a2 = Y
		a3 = Z
		a4 = b
		a5 = aa
		a6 = i
		a7 = ab
		a8 = d
		a9 = e
		ba = ac
		bb = f
		bc = p
		bd = c9
		be = g
		bf = c9
		bg = ad
		bh = x
		bi = ae
		bj = q
		bk = A
		goto h
	}
	i0 = X
	i1 = Y
	i2 = Z
	i3 = aa
	i4 = i
	i5 = ab
	i6 = c9
	i7 = d
	i8 = e
	i9 = ac
	ja = f
	jb = p
	jc = c9
	jd = g
	je = ad
	jf = x
	jg = ae
	jh = q
	ji = A
	goto at
}
