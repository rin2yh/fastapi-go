//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p91"
	"unsafe"
)

func Fn2769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eF = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 44169
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 29040
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, X+106331, b)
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
	Fn2591(m, dk+44147, 559, dk+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 44169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 29040
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, ap+106331, b+32)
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
	Fn2591(m, a8+44147, 579, a8+2886)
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
	ds = Fn2694(m, l3, aW, b+64, c, b+88, l2, W, dr+44169, 1)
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
	dn = Fn2694(m, l3, aW, b+64, c, b+88, l2, W, dm+44169, 1)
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
	bj = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[2])))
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
	Fn2591(m, cX+44147, al, cX+2886)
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
	m.Env.PyErr_SetString(m, eB, ez+49159)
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
	Fn2591(m, cm+44147, ac, cm+2886)
	a = m.M
	u = h
	v = i
	w = b
	x = 0
	y = c
	goto u
aF:
	bv = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	aG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[2])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[5])))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dL)+64))
	if bn == 0 {
		goto aQ
	}
	dM = m.G1
	dN = m.G5
	dO = m.Env.Py_EnterRecursiveCall(m, dM+14034)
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
	dS = m.G24
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+53150)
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
	d1 = m.G20
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bx, d2)
	a = m.M
	if d3 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	by = Fn2594(m, aG)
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
	bB = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[5])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+64))
	if bC == 0 {
		goto aT
	}
	ea = m.G1
	eb = m.Env.Py_EnterRecursiveCall(m, ea+14034)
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
	ee = m.G24
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+53150)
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
	eh = m.G32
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
	o = Fn2583(m, J, bM, bL)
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
	em = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[3])))
	aK = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[6])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[7])))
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
	eo = m.G20
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b0, ep)
	a = m.M
	if eq != 0 {
		goto a4
	}
	ac = 587
	goto x
ae:
	b1 = Fn2594(m, aK)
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
	ew = m.G32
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
	F = Fn2583(m, L, cb, ca)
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
func Fn6060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, y, z, G, at, au, i, q, av, aw, ax, r, H int32
	var h, ay, I, az, J, aA, s, aB, aC, aD, K, L, aE, g, j, aF int32
	var N, aG, O, aH, aI, c, P, Q, R, A, aJ, S, T, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, t, U, aV, u, B, V, e, aW int32
	var W, aX, X, aY, aZ, d, C, a0, Y, Z, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, v, bc, D, w, aa, f, ab, bd, be, ac, bf int32
	var bg, E, ad, ae, af, ag, ah, ai, k, l, n, aj, ak, al, am, an int32
	var o, x, ao, ap, aq, p int32
	var bh int64
	_, _ = ax, aD
	F = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	as = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == F {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+106331, b)
	a = m.M
a:
	aq = m.G1
	Fn5981(m, aq+89891, 139, aq+1665)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if g == j {
		k = j
		l = j
		n = j
		goto c
	}
	aF = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[10])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if O == 0 {
		goto s
	}
	aH = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = aH
t:
	if c != 0 {
		goto u
	}
	P = 0
	k = g
	l = P
	n = P
c:
	Fn5952(m, k)
	a = m.M
	Fn5952(m, l)
	a = m.M
	Fn5952(m, n)
	a = m.M
	aj = m.G1
	Fn5981(m, aj+89891, 140, aj+1665)
	a = m.M
	o = j
v:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		p = o
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = o
	goto b
w:
	aE = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	g = aE
	goto i
x:
	if i == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	ay = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[9])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if J == 0 {
		goto w
	}
	aA = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	g = aA
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	h = r
	goto d
h:
	at = m.G1
	au = Fn6038(m, l3, l1+l2<<2, b+64, b+60, l2, y, at+90286)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		h = i
		goto d
	}
	if i != 0 {
		h = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+106331, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
A:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	o = ah
	goto v
s:
	aI = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aI
	goto t
u:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G33
	if A != aJ {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto C
	}
	e = c
e:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[12])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto D
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	d = aY
E:
	if d != 0 {
		goto F
	}
	ai = 0
G:
	k = e
	l = 0
	n = ai
	goto c
m:
	if 1073741823 < B {
		e = u
		goto e
	}
	V = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		e = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto e
B:
	aK = m.G27
	if A != aK {
		goto H
	}
	aL = m.G27
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aN
n:
	if t != 0 {
		goto I
	}
	U = 0
	k = U
	l = c
	n = U
	goto c
C:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	u = c
	B = T
	goto m
H:
	aO = m.G25
	if A == aO {
		aP = m.G25
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aR
		goto n
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[11])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	t = aU
	goto n
I:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	B = aV
	goto m
D:
	aZ = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	d = aZ
	goto E
F:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G33
	if C != a0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto K
	}
	f = d
f:
	ab = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 2
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = 25
	af = 31
	ag = 7
	ah = Fn6061(m, b+64, bf+bg+E, ad<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ad)>>(uint(E)%32))&ag|(ac<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ac)>>(uint(E)%32))&ag))
	a = m.M
	if ah != 0 {
		goto A
	}
	ai = f
	goto G
o:
	if 1073741823 < D {
		f = w
		goto f
	}
	aa = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		f = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = w
	goto f
J:
	a1 = m.G27
	if C != a1 {
		goto L
	}
	a2 = m.G27
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = a4
p:
	if v != 0 {
		goto M
	}
	k = e
	l = d
	n = 0
	goto c
K:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	D = Z
	w = d
	goto o
L:
	a5 = m.G25
	if C == a5 {
		a6 = m.G25
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a8
		goto p
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[11])))
	bb = m.Env.PyObject_Format(m, d, ba)
	a = m.M
	v = bb
	goto p
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bc
	w = v
	goto o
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
	ei = Fn6687(m, l3, l1+l2<<2, b+36, c, b+24, bJ, a4, eh+39737, 1)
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[15])))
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
	Fn6255(m, bQ+39612, 2144, bQ+2714)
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
	Fn6255(m, ef+39612, 2143, ef+2714)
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
	cC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 39737
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 29040
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, at+106331, b)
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
	Fn6255(m, d5+39612, w, d5+2714)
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
	ez = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[17])))
	bf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[18])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[19])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[17])))
	bo = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[18])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[19])))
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
func Fn6879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, el, d, b, em, en, bu, eo, ep, eq, P, bv, er, es, bw, bx int32
	var am, et, by, Q, bz, aX, eu, ev, bA, an, bB, bC, ao, bD, bE, bF int32
	var ew, ex, ey, ez, aY, aZ, a0, bG, bH, c, J, bI, bJ, bK, f, a1 int32
	var o, ap, K, eA, eB, bL, eC, a2, bM, a3, bN, bO, a4, a5, bP, aq int32
	var bQ, ar, bR, bS, bT, eD, a6, eE, R, bU, bV, eF, eG, eH, bW, eI int32
	var eJ, eK, bX, t, eL, bY, bZ, b0, a7, b1, eM, b2, as, b3, b4, b5 int32
	var eN, a8, eO, S, b6, b7, eP, eQ, eR, b8, j, at, L, b9, a9, ca int32
	var eS, cb, eT, eU, eV, T, U, cc, cd, ba, bb, ce, cf, au, u, av int32
	var p, cg, g, ch, ci, cj, ck, cl, cm, aw, cn, eW, eX, co, cp, cq int32
	var ax, cr, cs, ct, cu, eY, cv, eZ, cw, bc, cx, cy, cz, ay, q, r int32
	var e0, e1, cA, e2, bd, cB, be, cC, bf, cD, bg, cE, cF, e3, e4, e5 int32
	var cG, az, v, aA, cH, cI, cJ, cK, cL, cM, cN, bh, e, h, bi, bj int32
	var cO, e6, e7, cP, cQ, aB, cR, e8, cS, bk, cT, cU, V, e9, fa, fb int32
	var fc, cV, bl, cW, cX, cY, cZ, c0, c1, c2, fd, fe, ff, aC, c3, bm int32
	var c4, bn, c5, c6, W, X, c7, c8, aD, i, c9, da, db, fg, bo, s int32
	var Y, dc, fh, fi, dd, de, df, dg, dh, w, Z, aE, di, dj, aF, dk int32
	var dl, fj, bp, fk, dm, fl, aG, fm, k, dn, do, fn, fo, fp, dp, l int32
	var fq, fr, bq, br, dq, dr, ds, dt, du, N, dv, aa, fs, dw, dx, dy int32
	var dz, dA, dB, dC, dD, ft, fu, fv, dE, n, fw, fx, bs, bt, dF, dG int32
	var dH, dI, dJ, O, dK, ab, fy, fz, dL, dM, dN, dO, dP, dQ, aH, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, fA, d3, d4, fB, fC int32
	var fD, ac, ad, ae, af, ag, ah, ai, aj, d5, x, y, z, A, B, d6 int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, d7, d8 int32
	var C, D, E, F, G, H, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var I, fE, ej, ek, aW, ak int32
	_, _, _ = fc, ff, fD
	al = 0
	el = m.G0
	d = el - 64
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch em {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	default:
		ak = al
	}
e:
	m.G0 = d + 64
	return ak
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	ak = aW
	goto e
a:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fE != 0 {
		goto ao
	}
	aW = 0
	goto f
g:
	if C == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		goto k
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto l
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if F == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if G == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if H == 0 {
		I = D
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eh {
		I = D
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ei
	if ei != 0 {
		I = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = D
	goto a
B:
	d7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d7 {
		C = aP
		D = aQ
		E = aS
		F = aT
		G = aU
		H = aV
		goto g
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d8
	if d8 != 0 {
		C = aP
		D = aQ
		E = aS
		F = aT
		G = aU
		H = aV
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	C = aP
	D = aQ
	E = aS
	F = aT
	G = aU
	H = aV
	goto g
o:
	if aK == 0 {
		C = aI
		D = aJ
		E = aL
		F = aM
		G = aN
		H = aO
		goto g
	}
	aP = aI
	aQ = aJ
	aR = aK
	aS = aL
	aT = aM
	aU = aN
	aV = aO
	goto B
b:
	d6 = 0
	aI = d6
	aJ = x
	aK = y
	aL = d6
	aM = z
	aN = A
	aO = B
	goto o
c:
	d5 = 0
	x = ah
	y = ai
	z = d5
	A = d5
	B = aj
	goto b
C:
	ah = 2205
	ai = c
	aj = 0
	goto c
D:
	ah = 2208
	ai = c
	aj = 0
	goto c
d:
	aI = ac
	aJ = ad
	aK = c
	aL = 0
	aM = ae
	aN = af
	aO = ag
	goto o
E:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto F
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	d2 = 0
	fA = Fn6738(m)
	a = m.M
	if fA != 0 {
		x = aD
		y = c
		z = h
		A = s
		B = d2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dZ
	d3 = m.G1
	if s != 0 {
		goto ap
	}
	d4 = 29040
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d3 + d4
	fB = m.G34
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, d3+55460, d+32)
	a = m.M
	x = aD
	y = c
	z = h
	A = s
	B = d2
	goto b
G:
	x = 2210
	y = dW
	z = dX
	A = 0
	B = dY
	goto b
p:
	dW = c
	dX = h
	dY = 0
	goto G
H:
	x = 2212
	y = dT
	z = dU
	A = 0
	B = dV
	goto b
I:
	f = bG
	a1 = bH
	o = bI
	ap = bJ
	K = bK
J:
	switch a1 {
	case 0:
		goto ar
	default:
	}
	if ap != 0 {
		goto as
	}
	ay = f
	q = o
	r = K
at:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e1 = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e0 != e1 {
		goto au
	}
	if cA <= r {
		az = ay
		v = q
		aA = r
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(e2+r<<2)))
	cB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cB < 1073741824 {
		bf = bd
		cD = cB
		goto K
	}
	bg = bd
L:
	bh = ay
	e = bg
	h = q
	bi = 0
	bj = r + 1
av:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e6 = m.G13
	if cO == e6 {
		goto aw
	}
	e7 = m.G11
	if cO != e7 {
		goto ax
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cP != 2 {
		V = cP
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cR {
		cS = cQ
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cR + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = e8
ay:
	bk = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cT <= 1073741823 {
		bn = bk
		c5 = aB
		c6 = cT
		goto N
	}
	W = bk
	X = aB
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		w = W
		Z = X
		goto i
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 == 0 {
		df = e
		dg = W
		dh = X
		goto P
	}
	w = W
	Z = X
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if aE == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	if dj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if aF == 0 {
		bp = w
		goto Q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dk {
		bp = w
		goto Q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dl
	if dl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
az:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = fj
Q:
	fk = m.G5
	dm = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[17])))
	aG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[20])))
	fm = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aG, fm)
	a = m.M
	if bp != fk {
		goto aA
	}
	if k == 0 {
		goto aB
	}
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		l = k
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dn + 1
	l = k
R:
	fq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fr = m.G32
	if fq == fr {
		goto aC
	}
	du = d + 56
	N = 0
	dv = -2147483647
	aa = l
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = N
	fs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fs
	dw = 0
	dx = Fn6235(m, aa, du, dv, dw)
	a = m.M
	if N == dw {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dy {
		goto r
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dz
	if dz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	dA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dA {
		goto S
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dB
	if dB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if dx == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ak = dx
	goto e
s:
	bG = aY
	bH = 0
	c = aZ
	J = a0
	bI = al
	bJ = al
	bK = al
	goto I
T:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = ez
	bH = 1
	c = bE
	J = ey
	bI = bF
	bJ = ew
	bK = ex
	goto I
an:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if l2 == ao {
		dT = bC
		dU = bD
		dV = ao
		goto H
	}
	bE = bC
	bF = bD
	goto T
am:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	if l2 == an {
		dW = bA
		dX = bB
		dY = an
		goto G
	}
	bE = bA
	bF = bB
	goto T
al:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	if l2 == aX {
		goto aE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aY = ev
	aZ = bz
	a0 = eu
	goto s
ak:
	en = m.G5
	if l2 == en {
		goto aF
	}
	bu = 2201
	if l2 == 0 {
		I = bu
		goto a
	}
	eo = m.G1
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.Env.PyErr_SetString(m, eq, eo+38697)
	a = m.M
	I = bu
	goto a
aF:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	er = m.G11
	if bv == er {
		goto aG
	}
	es = m.G13
	if bv != es {
		goto aH
	}
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		bx = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bw + 1
	bx = 0
aI:
	aY = 0
	aZ = P
	a0 = bx
	goto s
aH:
	am = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if am == 0 {
		I = 2204
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(am)+4))
	by = *(*int32)(unsafe.Add(a, uint32(et)+112))
	if by != 0 {
		aY = -1
		aZ = am
		a0 = by
		goto s
	}
	Q = 0
	aP = Q
	aQ = 2204
	aR = am
	aS = Q
	aT = Q
	aU = Q
	aV = Q
	goto B
aE:
	ah = 2206
	ai = bz
	aj = aX
	goto c
P:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	w = dg
	Z = dh
	goto i
ax:
	aD = 2208
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto aJ
	}
	c9 = 0
	ac = e
	ad = aD
	ae = h
	af = c9
	ag = c9
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(bn))) = c6 + 1
	W = bn
	X = c5
	goto O
aK:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3 + 1
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= c4 {
		W = bm
		X = aC
		goto O
	}
	bn = bm
	c5 = aC
	c6 = c4
	goto N
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	c1 = m.G1
	if V == 1 {
		goto aN
	}
	c2 = 29040
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c1 + c2
	fd = m.G34
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, c1+55460, d+16)
	a = m.M
	ac = e
	ad = cW
	ae = h
	af = 0
	ag = bl
	goto d
U:
	ac = cX
	ad = cY
	ae = cZ
	af = 0
	ag = c0
	goto d
t:
	f = az
	a1 = 0
	o = v
	K = aA
	goto J
j:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		aW = cL
		goto f
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	aW = cN
	goto f
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
h:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto t
as:
	cE = m.T0[ap].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if cE != 0 {
		bh = f
		e = cE
		h = o
		bi = ap
		bj = K
		goto av
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		az = f
		v = o
		aA = K
		goto h
	}
	e3 = m.G15
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = Fn6292(m, cF, e4)
	a = m.M
	if e5 != 0 {
		goto aQ
	}
	cG = 0
	x = 2208
	y = c
	z = o
	A = cG
	B = cG
	goto b
ar:
	if J != 0 {
		goto aR
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eA != eB {
		goto aS
	}
	if bL <= f {
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(eC+f<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if bM < 1073741824 {
		bO = bM
		a4 = a2
		goto W
	}
	a5 = a2
X:
	aq = f + 1
	bQ = a5
aT:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	if ar == 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	bT = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[20])))
	eE = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eD, a6, eE)
	a = m.M
	if R == 0 {
		goto aU
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		t = R
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bU + 1
	t = R
Y:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bY = m.Env.PyObject_IsInstance(m, eL, t)
	a = m.M
	if bY != -1 {
		goto aV
	}
	cr = t
	cs = 2205
	ct = 0
aW:
	cu = 0
	ac = cr
	ad = cs
	ae = cu
	af = cu
	ag = ct
	goto d
aU:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto aX
	}
	eI = m.G20
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, bW, eJ)
	a = m.M
	if eK == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bX = Fn6258(m, a6)
	a = m.M
	if bX == 0 {
		goto C
	}
	t = bX
	goto Y
aY:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto j
	}
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = Fn6292(m, bV, eG)
	a = m.M
	if eH != 0 {
		goto aP
	}
	ah = 2204
	ai = c
	aj = 0
	goto c
aR:
	bP = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bP == 0 {
		goto aY
	}
	aq = f
	bQ = bP
	goto aT
W:
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
	a5 = a4
	goto X
aS:
	if bL <= f {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bN {
		a5 = a3
		goto X
	}
	bO = bN
	a4 = a3
	goto W
Z:
	if 1073741823 < bc {
		goto aa
	}
	cz = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	f = aq
	a1 = 1
	o = cw
	ap = cx
	K = cy
	goto J
aZ:
	eY = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eY)+112))
	if cv == 0 {
		cX = g
		cY = at
		cZ = ax
		c0 = aw
		goto U
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)))
	cw = ax
	bc = eZ
	cx = cv
	cy = -1
	goto Z
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto ab
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if bY == 0 {
		goto a0
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b1 {
		b2 = a7
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b1 + 1
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b2 = eM
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ak = b2
	goto e
a0:
	b5 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[17])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[21])))
	eO = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eN, a8, eO)
	a = m.M
	if S == 0 {
		goto a2
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		j = S
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b6 + 1
	j = S
ac:
	at = 2208
	L = m.Env.PyList_New(m, int32(1))
	a = m.M
	if L != 0 {
		goto a3
	}
	b9 = 0
	x = at
	y = c
	z = j
	A = b9
	B = b9
	goto b
a2:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto a4
	}
	eP = m.G20
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, b7, eQ)
	a = m.M
	if eR == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	b8 = Fn6258(m, a8)
	a = m.M
	if b8 == 0 {
		goto D
	}
	j = b8
	goto ac
a3:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ca {
		cb = a9
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ca + 1
	eS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cb = eS
a5:
	eT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cb
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eV = m.G32
	if eU == eV {
		goto a6
	}
	au = -2147483647
	u = j
	av = d + 56
	p = 0
w:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = p
	cg = 0
	g = Fn6235(m, u, av, au, cg)
	a = m.M
	if p == cg {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto x
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ae:
	aw = 0
	if g == aw {
		ah = at
		ai = c
		aj = aw
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eW = m.G11
	if cn == eW {
		goto a7
	}
	eX = m.G13
	if cn != eX {
		goto a8
	}
a7:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if co <= 1073741823 {
		goto a9
	}
	ay = aq
	q = g
	r = 0
	goto at
a6:
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cc + 1
ba:
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cd + 1
bb:
	ba = 2
	bb = d + 52
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		au = ba
		u = T
		av = bb
		p = U
		goto w
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		au = ba
		u = T
		av = bb
		p = U
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	au = ba
	u = T
	av = bb
	p = U
	goto w
a8:
	ax = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if ax != 0 {
		goto aZ
	}
	cr = g
	cs = at
	ct = aw
	goto aW
a9:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	cq = 0
	cw = g
	bc = cp
	cx = cq
	cy = cq
	goto Z
K:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cD + 1
	bg = bf
	goto L
au:
	if cA <= r {
		az = ay
		v = q
		aA = r
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(q+r<<2+16)))
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cC {
		bg = be
		goto L
	}
	bf = be
	cD = cC
	goto K
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	az = f
	v = o
	aA = K
	goto h
M:
	if V < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	e9 = m.G1
	fa = m.G34
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+106415, d)
	a = m.M
	cV = 0
	ac = e
	ad = 2208
	ae = h
	af = cV
	ag = cV
	goto d
aw:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU == 2 {
		goto aK
	}
	V = cU
	goto M
bc:
	bl = 0
	cW = 2208
	if bl <= V {
		goto aM
	}
	cX = e
	cY = cW
	cZ = h
	c0 = bl
	goto U
aN:
	c2 = 106951
	goto aO
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	fg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	s = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if s == 0 {
		dZ = 0
		goto E
	}
	Y = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y == 0 {
		dZ = 1
		goto E
	}
	dc = 0
	fh = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fi = Fn6741(m, fh, 2)
	a = m.M
	if fi < dc {
		aI = dc
		aJ = aD
		aK = c
		aL = Y
		aM = h
		aN = s
		aO = i
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		w = Y
		Z = s
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		w = Y
		Z = s
		goto i
	}
	df = i
	dg = Y
	dh = s
	goto P
aA:
	if k == 0 {
		goto bd
	}
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		n = k
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dC + 1
	n = k
ag:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fx = m.G32
	if fw == fx {
		goto be
	}
	dJ = d + 56
	O = 0
	dK = -2147483646
	ab = n
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = O
	fy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = fz
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fy
	dL = 0
	dM = Fn6235(m, ab, dJ, dK, dL)
	a = m.M
	if O == dL {
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	dP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	if dM == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS
	if dS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ak = dM
	goto e
aB:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bg
	}
	fn = m.G20
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, do, fo)
	a = m.M
	if fp == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dp = Fn6258(m, aG)
	a = m.M
	if dp == 0 {
		goto p
	}
	l = dp
	goto R
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dq + 1
bh:
	dr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dr {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dr + 1
bi:
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	du = d + 52
	N = br
	dv = 2
	aa = bq
	goto aD
z:
	dT = c
	dU = h
	dV = 0
	goto H
bd:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto bj
	}
	ft = m.G20
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, dD, fu)
	a = m.M
	if fv == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	dE = Fn6258(m, aG)
	a = m.M
	if dE == 0 {
		goto z
	}
	n = dE
	goto ag
be:
	bs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dF {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dF + 1
bk:
	dG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dG + 1
bl:
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		goto aj
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dI
	if dI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	dJ = d + 52
	O = bt
	dK = 3
	ab = bs
	goto bf
ap:
	d4 = 106951
	goto aq
ao:
	ej = 0
	Fn6696(m, ej)
	a = m.M
	ek = m.G1
	Fn6255(m, ek+15129, I, ek+2714)
	a = m.M
	aW = ej
	goto f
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
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cv
	ej = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 106951
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, F+106331, b+16)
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
	Fn6255(m, cs+83598, 2273, cs+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ef
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, cj+96443, b+48)
	a = m.M
	goto b
W:
	ag = 0
	cF = m.G1
	cG = Fn6687(m, l3, aH, b+144, ag, b+96, l2, E, cF+86808, ag)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G + 106951
	cI = m.G16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, G+106331, b+64)
	a = m.M
	goto b
t:
	if l2 != 1 {
		goto Y
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 86808
	cy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, af+96443, b)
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
	cx = Fn6687(m, l3, aH, b+144, ae, b+96, l2, E, cw+86808, ae)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[26])))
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
	Fn6255(m, b9+83598, c, b9+2714)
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
	cT = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[17])))
	ai = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[27])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[28])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[29])))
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
	m.Env.PyErr_SetString(m, dm, dk+52997)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[30])))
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[31])))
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
	I = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[32])))
	al = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[33])))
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
	r = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[34])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[35])))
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
	x = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[36])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[37])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[38])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[41])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[31])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[42]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[43]))) = P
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
	aU = m.Env.PyImport_AddModuleRef(m, aT+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[44]))) = aU
	if aU == 0 {
		v = Q
		goto e
	}
	aV = m.G1
	aW = m.Env.PyImport_AddModuleRef(m, aV+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[45]))) = aW
	if aW == 0 {
		v = Q
		goto e
	}
	aX = 0
	ag = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[42])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
	cR = m.Env.PyObject_SetAttrString(m, cP, ag+88099, cQ)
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
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai + 65706
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai + 57703
	aZ = i + 32
	cT = m.Env.PyOS_snprintf(m, aZ, int32(200), ai+79118, i)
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
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[46]))) = a1
	if a1 == ak {
		v = ak
		goto e
	}
	al = 0
	a2 = m.G1
	a3 = m.Env.PyBytes_FromStringAndSize(m, a2+106951, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[47]))) = a3
	if a3 == al {
		v = al
		goto e
	}
	am = 0
	a4 = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, a4+106951, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[48]))) = a5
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
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a6+420976+R))))
	a7 = cW & 31
	a8 = 0
	S = m.Env.PyUnicode_DecodeUTF8(m, a6+421056+ao, a7, a8)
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
	*(*int32)(unsafe.Add(a, uint32(cY+969236+R+24))) = T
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[49])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = d
		b = e
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[50])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = d
		b = e
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[51])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = d
		b = e
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[52])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = d
		b = e
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[53])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = d
		b = e
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[54])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = d
		b = e
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[55])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = d
		b = e
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[56])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = d
		b = e
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[57])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = d
		b = e
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[58])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = d
		b = e
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[59])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = d
		b = e
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[60])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = d
		b = e
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[61])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = d
		b = e
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[62])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = d
		b = e
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[63])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = d
		b = e
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[64])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = d
		b = e
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[65])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = d
		b = e
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[66])))
	dQ = m.Env.PyObject_Hash(m, dP)
	a = m.M
	if dQ == -1 {
		c = d
		b = e
		goto a
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[67])))
	dT = m.Env.PyObject_Hash(m, dS)
	a = m.M
	if dT == -1 {
		c = d
		b = e
		goto a
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[68])))
	dW = m.Env.PyObject_Hash(m, dV)
	a = m.M
	if dW == -1 {
		c = d
		b = e
		goto a
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[69])))
	if dY == 0 {
		goto N
	}
	aq = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[42])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[58])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[55])))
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
	d4 = m.Env.PyDict_GetItemString(m, ar, d3+65706)
	a = m.M
	if d4 != 0 {
		goto O
	}
	ba = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[42])))
	d6 = m.Env.PyDict_SetItemString(m, ar, ba+65706, d5)
	a = m.M
	if d6 < 0 {
		goto g
	}
O:
	as = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	U = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[51])))
	bb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[51])))
	D = Fn7132(m, t, eb)
	a = m.M
	if D == 0 {
		av = bt
		aw = t
		goto j
	}
	bu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[43])))
	ed = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[52])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[51])))
	eg = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[64])))
	g = Fn7133(m, ef, eg)
	a = m.M
	if g != 0 {
		goto Y
	}
	c = 1
	b = 4
a:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[42])))
	if eC == 0 {
		goto Z
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[43])))
	if c^1|base.B2i32(eE == 0) != 0 {
		goto c
	}
	eF = m.G1
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[70])))
	if K == 0 {
		goto h
	}
	eG = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[71])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[43])))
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
	af = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[42])))
	if af == 0 {
		goto d
	}
	e5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[42]))) = 0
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[42])))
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
	m.Env.PyErr_SetString(m, cO, cM+104896)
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
	eh = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[65])))
	ei = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[52])))
	ej = m.Env.PyDict_SetItem(m, j, eh, ei)
	a = m.M
	if ej < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	bB = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	el = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[68])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[53])))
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
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[51])))
	et = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	ew = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[51])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[43])))
	ez = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[61])))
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
	aD = m.Env.PyCode_NewEmpty(m, b2+2827, b2+65701, b)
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
	m.Env.PyErr_SetString(m, eL, eJ+65701)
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
	x = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[70]))) = ab
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[71]))) = 274877906945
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
	cb = m.Env.PyCode_NewEmpty(m, ca+2827, ca+65701, b)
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
	r = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[71])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[72]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70]))) = aK
	eX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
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
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[71])))
	cy = eZ
aw:
	e0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[71]))) = cy + 1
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
func Fn7995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dj, b, dk, aR, aS, a6, dl, dm, p, an, dn, do, dp, ao, a7 int32
	var c, dq, a8, dr, a9, ds, ap, dt, du, dv, ba, bb, dw, g, bc, dx int32
	var dy, bd, dz, dA, dB, f, Q, be, bf, dC, dD, dE, dF, bg, bh, aT int32
	var bi, q, bj, bk, dG, aU, dH, R, bl, bm, dI, dJ, dK, bn, h, dL int32
	var bo, dM, bp, dN, dO, i, aV, bq, br, dP, dQ, aW, aX, bs, bt, bu int32
	var bv, bw, S, A, bx, by, j, bz, bA, bB, bC, T, aY, d, dR, bD int32
	var dS, bE, dT, dU, B, bF, bG, bH, bI, dV, aZ, dW, U, bJ, bK, dX int32
	var dY, dZ, bL, k, bM, d0, a0, d1, V, bN, bO, d2, d3, d4, bP, r int32
	var bQ, d5, s, bR, d6, d7, e, bS, bT, bU, bV, bW, bX, bY, bZ, a1 int32
	var b0, b1, b2, b3, b4, b5, d8, a2, d9, W, b6, b7, ea, eb, ec, b8 int32
	var t, aq, ed, ee, ef, u, b9, eg, eh, v, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ei, ck, ej, cl, ek, el, cm, cn, co, cp, cq, ar int32
	var em, en, eo, w, cr, ep, eq, x, cs, ct, cu, cv, cw, er, cx, es int32
	var cy, et, eu, cz, cA, cB, cC, ev, cD, ew, cE, ex, ey, cF, cG, cH int32
	var cI, cJ, l, ez, eA, eB, cK, eC, cL, eD, eE, C, a3, cM, cN, eF int32
	var eG, cO, eH, cP, eI, eJ, D, cQ, cR, eK, eL, eM, cS, eN, cT, eO int32
	var cU, eP, eQ, X, eR, cV, eS, cW, eT, eU, as, cX, at, E, F, cY int32
	var au, av, aw, G, cZ, c0, c1, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, c2, c3, H, I, J, K, L, N, aK, aL, aM, aN int32
	var aO, aP, c4, c5, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c6, c7 int32
	var ai, O, P, n, c8, c9, da, a4, aj, ak, al, db, dc, y, z, dd int32
	var de, df, o, aQ, dg, dh, di, am int32
	var eV int64
	_, _ = dp, dv
	a5 = 0
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	dk = m.G1
	eV = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	if l3 == a5 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto b
	}
	if aR == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 16410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 106951
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ap+106331, b)
	a = m.M
b:
	di = m.G1
	Fn7830(m, di+16370, 213, di+2662)
	a = m.M
	am = 0
d:
	m.G0 = b + 96
	return am
r:
	if g == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dx = m.G9
	dy = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[75])))
	if bc == dx {
		goto ab
	}
	dz = m.G10
	if bc != dz {
		goto ac
	}
ab:
	dA = Fn7973(m, g, bd)
	a = m.M
	f = dA
ad:
	if f != 0 {
		goto ae
	}
	Q = 0
	aD = 214
	aE = Q
	aF = g
	aG = Q
	aH = Q
	aI = Q
	aJ = Q
af:
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c2 {
		H = aD
		I = aE
		J = aG
		K = aH
		L = aI
		N = aJ
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c3
	if c3 != 0 {
		H = aD
		I = aE
		J = aG
		K = aH
		L = aI
		N = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	H = aD
	I = aE
	J = aG
	K = aH
	L = aI
	N = aJ
f:
	if L == 0 {
		Y = H
		Z = I
		aa = J
		ab = K
		ac = N
		goto j
	}
	aK = H
	aL = I
	aM = J
	aN = K
	aO = L
	aP = N
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c4 {
		Y = aK
		Z = aL
		aa = aM
		ab = aN
		ac = aP
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c5
	if c5 != 0 {
		Y = aK
		Z = aL
		aa = aM
		ab = aN
		ac = aP
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	Y = aK
	Z = aL
	aa = aM
	ab = aN
	ac = aP
j:
	if ab == 0 {
		ai = Y
		O = Z
		P = aa
		n = ac
		goto g
	}
	ad = Y
	ae = Z
	af = aa
	ag = ab
	ah = ac
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		ai = ad
		O = ae
		P = af
		n = ah
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		ai = ad
		O = ae
		P = af
		n = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = ad
	O = ae
	P = af
	n = ah
g:
	if n == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	da = m.G1
	Fn7830(m, da+16370, ai, da+2662)
	a = m.M
	a4 = 0
	if O == a4 {
		y = P
		z = a4
		goto l
	}
	aj = O
	ak = P
	al = a4
t:
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < db {
		y = ak
		z = al
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dc
	if dc != 0 {
		y = ak
		z = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	y = ak
	z = al
l:
	if y == 0 {
		o = z
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dd {
		o = z
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = de
	if de != 0 {
		o = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = z
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		am = o
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dg {
		am = o
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dh
	if dh != 0 {
		am = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	am = o
	goto d
ah:
	dw = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	g = dw
	goto r
ai:
	if p == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	dq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[74])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if a9 == 0 {
		goto ah
	}
	ds = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	g = ds
	goto r
p:
	if l2 != 1 {
		goto aa
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	c = ao
	goto m
q:
	dl = m.G1
	dm = Fn7962(m, l3, l1+l2<<2, b+64, b+60, l2, aR, dl+16410)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dm < 0 {
		goto ai
	}
	if l2 != 0 {
		c = p
		goto m
	}
	if p != 0 {
		c = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 16410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 106951
	dn = m.G16
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, an+106331, b+32)
	a = m.M
	goto b
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < a6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = a6 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto q
e:
	df = m.G1
	Fn7830(m, df+16370, 214, df+2662)
	a = m.M
	o = 0
	goto h
ac:
	dB = m.Env.PyObject_GetItem(m, g, bd)
	a = m.M
	f = dB
	goto ad
ae:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	dC = m.G26
	if f == dC {
		goto v
	}
	dD = m.G14
	if f == dD {
		goto v
	}
	dE = m.G5
	if f != dE {
		goto al
	}
v:
	dF = m.G26
	bi = base.B2i32(f == dF)
am:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi != 0 {
		goto an
	}
	if 1073741823 < q {
		goto w
	}
	bj = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bk = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[76])))
	aU = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[77])))
	dH = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aU, dH)
	a = m.M
	if R == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		h = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bl + 1
	h = R
x:
	dL = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[78])))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bp == 0 {
		goto ap
	}
	dN = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, h, bo)
	a = m.M
	i = dN
aq:
	if i != 0 {
		goto ar
	}
	aV = 0
	ad = 214
	ae = aV
	af = aV
	ag = h
	ah = aV
	goto s
al:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bg <= bh {
		bi = bh
		goto am
	}
	aT = 0
	H = 214
	I = aT
	J = aT
	K = bg
	L = f
	N = aT
	goto f
a:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[79])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto as
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	B = dT
at:
	if B != 0 {
		goto au
	}
	E = 215
	F = 0
c:
	cY = m.G1
	Fn7830(m, cY+16370, E, cY+2662)
	a = m.M
	aj = d
	ak = F
	al = 0
	goto t
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aY
	goto a
an:
	if 1073741823 < q {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q == 0 {
		aY = f
		goto y
	}
	d = f
	goto a
ao:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto av
	}
	dI = m.G20
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bm, dJ)
	a = m.M
	if dK == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bn = Fn7833(m, aU)
	a = m.M
	if bn != 0 {
		h = bn
		goto x
	}
	goto e
ap:
	dO = m.Env.PyObject_GetAttr(m, h, bo)
	a = m.M
	i = dO
	goto aq
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dQ = m.G32
	if dP == dQ {
		goto aw
	}
	bw = b + 68
	S = i
	A = 0
	bx = -2147483648
ax:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	j = Fn7829(m, S, bw, bx)
	a = m.M
	if A == by {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if j == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	if T == 1073741823 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		d = j
		goto a
	}
	aY = j
	goto y
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bs + 1
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bt + 1
az:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto B
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bw = b + 64
	S = aW
	A = aX
	bx = 1
	goto ax
as:
	dU = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	B = dU
	goto at
o:
	if ay == 0 {
		H = ax
		I = d
		J = az
		K = aA
		L = aB
		N = aC
		goto f
	}
	aD = ax
	aE = d
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	goto af
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	c1 = 0
	ax = au
	ay = av
	az = aw
	aA = c1
	aB = c1
	aC = 0
	goto o
au:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if d != B {
		goto aA
	}
	l = 0
aB:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[80])))
	if eA == 0 {
		goto E
	}
	eB = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[81])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cL == 0 {
		goto aC
	}
	eD = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	C = eD
aD:
	a3 = 229
	if C == 0 {
		E = a3
		F = l
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	eF = m.G5
	if C == eF {
		goto aE
	}
	eG = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[82])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cP == 0 {
		goto aF
	}
	eI = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	D = eI
aG:
	if D == 0 {
		E = a3
		F = l
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	eK = m.G5
	if D != eK {
		goto E
	}
aE:
	eL = m.G12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	cS = 0
	Fn7865(m, eM, cS, cS)
	a = m.M
	E = a3
	F = l
	goto c
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aH:
	bI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[76])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[83])))
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aZ, dW)
	a = m.M
	if U == 0 {
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		k = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ + 1
	k = U
H:
	bM = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[76])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[84])))
	d1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d0, a0, d1)
	a = m.M
	if V == 0 {
		goto aJ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		r = V
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bN + 1
	r = V
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	bQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[86])))
	if s != 0 {
		goto aK
	}
	b0 = r
	b1 = d
	b2 = k
aL:
	b3 = 0
	ax = 216
	ay = b0
	az = b3
	aA = b3
	aB = b1
	aC = b2
	goto o
J:
	aK = cH
	aL = d
	aM = cI
	aN = 0
	aO = d
	aP = cJ
	goto ag
K:
	cG = 0
	cH = 216
	cI = cG
	cJ = cG
	goto J
aI:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	dX = m.G20
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bK, dY)
	a = m.M
	if dZ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn7833(m, aZ)
	a = m.M
	if bL == 0 {
		goto K
	}
	k = bL
	goto H
L:
	cH = 216
	cI = 0
	cJ = k
	goto J
aJ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aN
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bO, d3)
	a = m.M
	if d4 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bP = Fn7833(m, a0)
	a = m.M
	if bP == 0 {
		goto L
	}
	r = bP
	goto I
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
aP:
	b5 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[76])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[87])))
	d9 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d8, a2, d9)
	a = m.M
	if W == 0 {
		goto aQ
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		t = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	t = W
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aq = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ef
	u = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[91])))
	if u != 0 {
		goto aR
	}
	ch = t
	ci = e
aS:
	cj = 0
	ax = 217
	ay = ch
	az = e
	aA = ci
	aB = cj
	aC = cj
	goto o
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bR + 1
aT:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[92])))
	e = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483645), s)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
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
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if e != 0 {
		goto aO
	}
	a1 = 0
	b0 = a1
	b1 = a1
	b2 = a1
	goto aL
R:
	ad = 221
	ae = d
	af = e
	ag = e
	ah = 0
	goto s
aQ:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aU
	}
	ea = m.G20
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b7, eb)
	a = m.M
	if ec == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b8 = Fn7833(m, a2)
	a = m.M
	if b8 == 0 {
		goto R
	}
	t = b8
	goto M
aV:
	ei = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[81])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if cl == 0 {
		goto aW
	}
	ek = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, v)
	a = m.M
	cm = ek
aX:
	cn = 0
	if cn <= cm {
		goto aY
	}
	au = 217
	av = cn
	aw = e
	G = v
	goto i
aR:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b9 + 1
aZ:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[93])))
	v = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483646), u)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v != 0 {
		goto aV
	}
	cg = 0
	ch = cg
	ci = cg
	goto aS
aW:
	el = m.Env.PyObject_SetAttr(m, c, ck, v)
	a = m.M
	cm = el
	goto aX
aY:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ar = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	w = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[97])))
	if w == 0 {
		cw = e
		goto a1
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cr + 1
a2:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[98])))
	x = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483646), w)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if x != 0 {
		goto a3
	}
	cw = 0
a1:
	ai = 223
	O = d
	P = e
	n = cw
	goto g
a3:
	er = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[82])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(es)+76))
	if cy == 0 {
		goto a4
	}
	et = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, c, cx, x)
	a = m.M
	cz = et
a5:
	cA = 0
	if cA <= cz {
		goto a6
	}
	au = 223
	av = cA
	aw = e
	G = x
	goto i
a4:
	eu = m.Env.PyObject_SetAttr(m, c, cx, x)
	a = m.M
	cz = eu
	goto a5
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	ev = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[79])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ew)+76))
	if cE == 0 {
		goto a7
	}
	ex = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, d)
	a = m.M
	cF = ex
a8:
	if 0 <= cF {
		l = e
		goto aB
	}
	E = 228
	F = e
	goto c
a7:
	ey = m.Env.PyObject_SetAttr(m, c, cD, d)
	a = m.M
	cF = ey
	goto a8
E:
	eN = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[81])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cU == 0 {
		goto a9
	}
	eP = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, cT)
	a = m.M
	X = eP
ba:
	if X != 0 {
		goto bb
	}
	E = 230
	F = l
	goto c
aC:
	eE = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	C = eE
	goto aD
aF:
	eJ = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	D = eJ
	goto aG
a9:
	eQ = m.Env.PyObject_GetAttr(m, c, cT)
	a = m.M
	X = eQ
	goto ba
bb:
	eR = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[82])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cW == 0 {
		goto bc
	}
	eT = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	as = eT
bd:
	cX = 230
	if as != 0 {
		goto be
	}
	au = cX
	av = 0
	aw = l
	G = X
	goto i
bc:
	eU = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	as = eU
	goto bd
be:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		au = cX
		av = as
		aw = l
		G = X
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = X
	aj = d
	ak = l
	al = at
	goto t
}
func Fn8009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, cb, c, d, cc, cd, ap, ce, cf, cg, S, aq, ch, ci, ar, cj int32
	var ck, cl, e, cm, C, cn, co, T, cp, cq, cr, as, s, cs, ct, cu int32
	var cv, cw, U, at, au, cx, D, av, aw, V, ax, cy, cz, ay, cA, cB int32
	var cC, t, cD, N, az, cE, cF, cG, cH, aA, cI, aB, cJ, cK, aC, aD int32
	var aE, cL, aF, W, cM, aG, cN, cO, i, cP, aH, cQ, aI, X, cR, cS int32
	var aJ, cT, cU, cV, cW, aK, aL, aM, aN, aO, O, aP, aQ, cX, P, aR int32
	var cY, cZ, c0, aS, c1, c2, z, c3, c4, Y, Z, aT, aU, aV, aW, A int32
	var E, aX, aY, c5, F, aZ, a0, a1, a2, a3, a4, a5, a6, aa, a7, a8 int32
	var Q, a9, ba, ab, bb, c6, c7, bc, c8, c9, da, f, db, G, dc, dd int32
	var ac, de, df, dg, bd, u, dh, di, dj, dk, dl, ad, be, bf, dm, H int32
	var bg, bh, dn, bi, ae, do, bj, dp, dq, j, dr, bk, ds, bl, af, dt int32
	var du, bm, dv, dw, dx, dy, bn, o, bo, bp, dz, dA, dB, dC, bq, br int32
	var bs, bt, dD, B, bu, dE, dF, dG, dH, dI, dJ, dK, bv, bw, ag, bx int32
	var dL, dM, by, dN, dO, dP, g, dQ, I, dR, dS, ah, dT, dU, dV, bz int32
	var v, dW, dX, dY, dZ, d0, ai, bA, bB, d1, J, bC, bD, d2, bE, aj int32
	var d3, bF, d4, d5, k, d6, bG, d7, bH, ak, d8, d9, bI, ea, eb, ec int32
	var ed, bJ, p, bK, bL, ee, ef, eg, eh, bM, bN, bO, bP, al, bQ, ei int32
	var ej, bR, ek, el, em, h, en, K, eo, ep, am, eq, er, es, bS, w int32
	var et, eu, ev, ew, ex, an, bT, bU, ey, L, bV, bW, ez, bX, bY, eA int32
	var eB, eC, R, bZ, b0, b1, b2, eD, x, y, b3, b4, l, n, b5, b6 int32
	var q, r, b7, b8, b, eE, b9, eF, ca int32
	_, _, _, _ = cG, c0, dG, eC
	ao = 0
	cb = m.G0
	c = cb - 64
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cc {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		ca = ao
	}
aa:
	m.G0 = c + 64
	return ca
t:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ca = eF
	goto aa
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7843(m, l0)
	a = m.M
	goto t
a:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eE == 0 {
		goto f
	}
	b9 = m.G1
	Fn7976(m)
	a = m.M
	Fn7830(m, b9+75017, b, b9+2662)
	a = m.M
	goto f
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		b = r
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	b = r
	goto a
u:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c6 = m.G9
	c7 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[99])))
	if bb == c6 {
		goto ab
	}
	c8 = m.G10
	if bb != c8 {
		goto ac
	}
ab:
	c9 = Fn7973(m, ab, bc)
	a = m.M
	f = c9
ad:
	if f != 0 {
		goto ae
	}
	b = 409
	goto a
Z:
	if l2 != 0 {
		goto u
	}
	b = 406
	goto a
Y:
	cd = m.G5
	if l2 == cd {
		goto af
	}
	ap = 401
	if l2 == 0 {
		b = ap
		goto a
	}
	ce = m.G1
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+67988)
	a = m.M
	b = ap
	goto a
af:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ch = m.G9
	ci = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[99])))
	if aq == ch {
		goto ag
	}
	cj = m.G10
	if aq != cj {
		goto ah
	}
ag:
	ck = Fn7973(m, S, ar)
	a = m.M
	e = ck
ai:
	if e != 0 {
		goto aj
	}
	b = 403
	goto a
ah:
	cl = m.Env.PyObject_GetItem(m, S, ar)
	a = m.M
	e = cl
	goto ai
aj:
	cm = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[100])))
	cn = m.G5
	if C != cn {
		goto ak
	}
	co = m.G5
	if e != co {
		goto g
	}
	D = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if D == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cy = m.G9
	cz = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[101])))
	if ax == cy {
		goto al
	}
	cA = m.G10
	if ax != cA {
		goto am
	}
al:
	cB = Fn7973(m, V, ay)
	a = m.M
	t = cB
an:
	if t != 0 {
		goto ao
	}
	b = 404
	goto a
ap:
	cx = m.Env.PyUnicode_Equal(m, e, C)
	a = m.M
	D = base.B2i32(cx != 0)
	goto h
g:
	as = 403
	s = m.Env.PyObject_RichCompare(m, e, C, int32(2))
	a = m.M
	if s == 0 {
		q = e
		r = as
		goto c
	}
	cs = m.G26
	if s == cs {
		goto w
	}
	ct = m.G14
	if s == ct {
		goto w
	}
	cu = m.G5
	if s != cu {
		goto aq
	}
w:
	cv = m.G26
	U = base.B2i32(s == cv)
ar:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if 0 <= U {
		D = U
		goto h
	}
	q = e
	r = as
	goto c
ak:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = m.G25
	if T == cp {
		goto g
	}
	cq = m.G27
	if T != cq {
		goto as
	}
	if e != C {
		goto g
	}
	D = 1
	goto h
as:
	cr = m.G33
	if T != cr {
		goto g
	}
	if e != C {
		goto ap
	}
	D = 1
	goto h
aq:
	cw = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	U = cw
	goto ar
e:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(cX)+116))
	if P != 0 {
		goto at
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 75213
	cY = m.G17
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, aR+67398, c)
	a = m.M
	b = 406
	goto a
am:
	cC = m.Env.PyObject_GetItem(m, V, ay)
	a = m.M
	t = cC
	goto an
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(cD)+104))
	if N == 0 {
		az = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = az + 330
		cE = m.G17
		cF = *(*int32)(unsafe.Add(a, uint32(cE)))
		cG = m.Env.PyErr_Format(m, cF, az+67398, c+48)
		a = m.M
		q = t
		r = 404
		goto c
	}
	cH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[102])))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aB == 0 {
		goto au
	}
	cJ = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, N, aA, t)
	a = m.M
	aC = cJ
av:
	if 0 <= aC {
		goto aw
	}
	q = t
	r = 404
	goto c
au:
	cK = m.Env.PyObject_SetAttr(m, N, aA, t)
	a = m.M
	aC = cK
	goto av
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	cL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[103])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aG == 0 {
		goto ax
	}
	cN = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, W, aF)
	a = m.M
	i = cN
ay:
	if i != 0 {
		goto az
	}
	b = 405
	goto a
ax:
	cO = m.Env.PyObject_GetAttr(m, W, aF)
	a = m.M
	i = cO
	goto ay
az:
	cP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[104])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	if aI == 0 {
		goto aA
	}
	X = 405
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+14034)
	a = m.M
	if cS != 0 {
		q = i
		r = X
		goto c
	}
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, i, aH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aJ != 0 {
		aL = aJ
		goto z
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		q = i
		r = X
		goto c
	}
	cU = m.G1
	cV = m.G24
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+53150)
	a = m.M
	q = i
	r = X
	goto c
z:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(aO)+148))
	*(*int32)(unsafe.Add(a, uint32(aO)+148)) = aL
	if O == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
aA:
	aK = m.Env.PyObject_Call(m, i, aH, int32(0))
	a = m.M
	if aK != 0 {
		aL = aK
		goto z
	}
	q = i
	r = 405
	goto c
at:
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		z = P
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+116))
	z = c2
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c4 = m.G32
	if c3 == c4 {
		goto aC
	}
	A = 0
	E = z
	aX = c + 60
	aY = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c5
	F = Fn7829(m, E, aX, aY)
	a = m.M
	if A == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	a3 = 406
	if F == 0 {
		b = a3
		goto a
	}
	a4 = Fn7989(m, l0, F, c+52)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	if a4 == 1 {
		goto aE
	}
	if a4 != 0 {
		b = a3
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto u
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	A = Z
	E = Y
	aX = c + 56
	aY = 2
	goto aD
aE:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto t
ac:
	da = m.Env.PyObject_GetItem(m, ab, bc)
	a = m.M
	f = da
	goto ad
ae:
	db = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[105])))
	dc = m.G5
	if G != dc {
		goto aH
	}
	dd = m.G5
	if f != dd {
		goto i
	}
	H = 1
j:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if H == 0 {
		goto r
	}
	dn = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[103])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bj == 0 {
		goto aI
	}
	dp = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ae, bi)
	a = m.M
	j = dp
aJ:
	if j != 0 {
		goto aK
	}
	b = 410
	goto a
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		b = n
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = n
	goto a
aL:
	dm = m.Env.PyUnicode_Equal(m, f, G)
	a = m.M
	H = base.B2i32(dm != 0)
	goto j
i:
	bd = 409
	u = m.Env.PyObject_RichCompare(m, f, G, int32(2))
	a = m.M
	if u == 0 {
		l = f
		n = bd
		goto b
	}
	dh = m.G26
	if u == dh {
		goto G
	}
	di = m.G14
	if u == di {
		goto G
	}
	dj = m.G5
	if u != dj {
		goto aM
	}
G:
	dk = m.G26
	ad = base.B2i32(u == dk)
aN:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if 0 <= ad {
		H = ad
		goto j
	}
	l = f
	n = bd
	goto b
aH:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	de = m.G25
	if ac == de {
		goto i
	}
	df = m.G27
	if ac != df {
		goto aO
	}
	if f != G {
		goto i
	}
	H = 1
	goto j
aO:
	dg = m.G33
	if ac != dg {
		goto i
	}
	if f != G {
		goto aL
	}
	H = 1
	goto j
aM:
	dl = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	ad = dl
	goto aN
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		b = y
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		b = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = y
	goto a
k:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		goto f
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = b2 + 1
	goto f
s:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ez)+44))
	if bX != 0 {
		goto aP
	}
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bY + 57134
	eA = m.G17
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, bY+67398, c+16)
	a = m.M
	b = 419
	goto a
r:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dL = m.G9
	dM = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[99])))
	if bx == dL {
		goto aQ
	}
	dN = m.G10
	if bx != dN {
		goto aR
	}
aQ:
	dO = Fn7973(m, ag, by)
	a = m.M
	g = dO
aS:
	if g != 0 {
		goto aT
	}
	b = 414
	goto a
aI:
	dq = m.Env.PyObject_GetAttr(m, ae, bi)
	a = m.M
	j = dq
	goto aJ
aK:
	dr = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[106])))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	if bl == 0 {
		goto aU
	}
	af = 410
	dt = m.G1
	du = m.Env.Py_EnterRecursiveCall(m, dt+14034)
	a = m.M
	if du != 0 {
		l = j
		n = af
		goto b
	}
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, j, bk, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bm != 0 {
		o = bm
		goto I
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		l = j
		n = af
		goto b
	}
	dw = m.G1
	dx = m.G24
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+53150)
	a = m.M
	l = j
	n = af
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dz = m.G26
	if o == dz {
		goto K
	}
	dA = m.G14
	if o == dA {
		goto K
	}
	dB = m.G5
	if o != dB {
		goto aV
	}
K:
	dC = m.G26
	br = base.B2i32(o == dC)
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if br != 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(dD)+148))
	if B != 0 {
		goto aX
	}
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bu + 19246
	dE = m.G17
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, bu+67398, c+32)
	a = m.M
	b = 411
	goto a
aU:
	bn = m.Env.PyObject_Call(m, j, bk, int32(0))
	a = m.M
	if bn != 0 {
		o = bn
		goto I
	}
	l = j
	n = 410
	goto b
aV:
	bq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aW
	}
	x = o
	y = 410
	goto d
aX:
	dH = m.G26
	if B == dH {
		goto M
	}
	dI = m.G14
	if B == dI {
		goto M
	}
	dJ = m.G5
	if B != dJ {
		goto aY
	}
M:
	dK = m.G26
	bw = base.B2i32(B == dK)
aZ:
	if bw == 0 {
		goto s
	}
	goto r
aY:
	bv = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= bv {
		bw = bv
		goto aZ
	}
	b = 411
	goto a
aR:
	dP = m.Env.PyObject_GetItem(m, ag, by)
	a = m.M
	g = dP
	goto aS
aT:
	dQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[107])))
	dR = m.G5
	if I != dR {
		goto a0
	}
	dS = m.G5
	if g != dS {
		goto l
	}
	J = 1
m:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if J == 0 {
		goto O
	}
	d2 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[103])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bF == 0 {
		goto a1
	}
	d4 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, aj, bE)
	a = m.M
	k = d4
a2:
	if k != 0 {
		goto a3
	}
	b = 415
	goto a
a4:
	d1 = m.Env.PyUnicode_Equal(m, g, I)
	a = m.M
	J = base.B2i32(d1 != 0)
	goto m
l:
	bz = 414
	v = m.Env.PyObject_RichCompare(m, g, I, int32(2))
	a = m.M
	if v == 0 {
		x = g
		y = bz
		goto d
	}
	dW = m.G26
	if v == dW {
		goto P
	}
	dX = m.G14
	if v == dX {
		goto P
	}
	dY = m.G5
	if v != dY {
		goto a5
	}
P:
	dZ = m.G26
	ai = base.B2i32(v == dZ)
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto Q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if 0 <= ai {
		J = ai
		goto m
	}
	x = g
	y = bz
	goto d
a0:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dT = m.G25
	if ah == dT {
		goto l
	}
	dU = m.G27
	if ah != dU {
		goto a7
	}
	if g != I {
		goto l
	}
	J = 1
	goto m
a7:
	dV = m.G33
	if ah != dV {
		goto l
	}
	if g != I {
		goto a4
	}
	J = 1
	goto m
a5:
	d0 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ai = d0
	goto a6
O:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ei = m.G9
	ej = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[99])))
	if bQ == ei {
		goto a8
	}
	ek = m.G10
	if bQ != ek {
		goto a9
	}
a8:
	el = Fn7973(m, al, bR)
	a = m.M
	h = el
ba:
	if h != 0 {
		goto bb
	}
	b = 417
	goto a
a1:
	d5 = m.Env.PyObject_GetAttr(m, aj, bE)
	a = m.M
	k = d5
	goto a2
a3:
	d6 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[108])))
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d7)+64))
	if bH == 0 {
		goto bc
	}
	ak = 415
	d8 = m.G1
	d9 = m.Env.Py_EnterRecursiveCall(m, d8+14034)
	a = m.M
	if d9 != 0 {
		x = k
		y = ak
		goto d
	}
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, k, bG, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bI != 0 {
		p = bI
		goto R
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea != 0 {
		x = k
		y = ak
		goto d
	}
	eb = m.G1
	ec = m.G24
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.Env.PyErr_SetString(m, ed, eb+53150)
	a = m.M
	x = k
	y = ak
	goto d
R:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	ee = m.G26
	if p == ee {
		goto T
	}
	ef = m.G14
	if p == ef {
		goto T
	}
	eg = m.G5
	if p != eg {
		goto bd
	}
T:
	eh = m.G26
	bN = base.B2i32(p == eh)
be:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	if bN == 0 {
		goto s
	}
	goto O
bc:
	bJ = m.Env.PyObject_Call(m, k, bG, int32(0))
	a = m.M
	if bJ != 0 {
		p = bJ
		goto R
	}
	x = k
	y = 415
	goto d
bd:
	bM = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bM {
		bN = bM
		goto be
	}
	l = p
	n = 415
	goto b
a9:
	em = m.Env.PyObject_GetItem(m, al, bR)
	a = m.M
	h = em
	goto ba
bb:
	en = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[109])))
	eo = m.G5
	if K != eo {
		goto bf
	}
	ep = m.G5
	if h != ep {
		goto n
	}
	L = 1
o:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if L == 0 {
		goto k
	}
	goto s
bg:
	ey = m.Env.PyUnicode_Equal(m, h, K)
	a = m.M
	L = base.B2i32(ey != 0)
	goto o
n:
	bS = 417
	w = m.Env.PyObject_RichCompare(m, h, K, int32(2))
	a = m.M
	if w == 0 {
		l = h
		n = bS
		goto b
	}
	et = m.G26
	if w == et {
		goto W
	}
	eu = m.G14
	if w == eu {
		goto W
	}
	ev = m.G5
	if w != ev {
		goto bh
	}
W:
	ew = m.G26
	an = base.B2i32(w == ew)
bi:
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if an < 0 {
		l = h
		n = bS
		goto b
	}
	L = an
	goto o
bf:
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = m.G25
	if am == eq {
		goto n
	}
	er = m.G27
	if am != er {
		goto bj
	}
	if h != K {
		goto n
	}
	L = 1
	goto o
bj:
	es = m.G33
	if am != es {
		goto n
	}
	if h != K {
		goto bg
	}
	L = 1
	goto o
bh:
	ex = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	an = ex
	goto bi
aP:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	R = Fn7829(m, bX, c+56|4, -2147483648)
	a = m.M
	if R == 0 {
		b = 419
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto k
}
func Fn8708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	df = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	eH = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 54092
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 29040
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, al+106331, b+16)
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
	Fn8569(m, dd+54073, 349, dd+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG + 54092
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG + 29040
	eE = m.G16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, aG+106331, b+48)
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
	ds = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[113])))
	p = Fn8552(m, dt, b+96, 1)
	a = m.M
	if p != 0 {
		goto aj
	}
	bp = m.G1
	Fn8569(m, bp+54073, 352, bp+1614)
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
	dm = Fn8670(m, l3, bd, b+96, b+80, l2, ak, dl+54092)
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
	dh = Fn8670(m, l3, bd, b+96, b+80, l2, ak, dg+54092)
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
	am = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[112])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[114])))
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
	Fn8540(m, aV)
	a = m.M
	Fn8540(m, aU)
	a = m.M
	Fn8540(m, aT)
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
	dE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[115])))
	aW = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[116])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[117])))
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
	Fn8569(m, c0+54073, G, c0+1614)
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
	Fn8569(m, cM+54073, l, cM+1614)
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
	cu = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[118])))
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
	cl = Fn8555(m, F, av, aw)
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
	dM = m.Env.PyErr_Format(m, dL, dJ+96479, b)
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
	bz = Fn8565(m, aW)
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
	bL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[119])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[120])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d1 = m.G33
	if d0 == d1 {
		g = aq
		goto P
	}
	bP = Fn8706(m, aq, dZ)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[120])))
	d4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	d5 = m.G33
	if d4 == d5 {
		i = as
		goto aP
	}
	bS = Fn8706(m, as, d3)
	a = m.M
	if bS == 0 {
		goto R
	}
	i = bS
aP:
	d6 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[119])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[120])))
	ec = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ed = m.G33
	if ec == ed {
		u = at
		goto S
	}
	bV = Fn8706(m, at, eb)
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
	ee = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[123])))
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
	Z = Fn8707(m, b+96, 6, eh+ei+ej+44, bZ<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(bZ)>>(uint(a1)%32))&a2|(bY<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(bY)>>(uint(a1)%32))&a2)|(b0<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(b0)>>(uint(a1)%32))&a2))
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
	aa = Fn8555(m, el, b+92, -2147483647)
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
	Fn8601(m, aa, b9, b9)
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
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[124])))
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
	ez = m.Env.Py_EnterRecursiveCall(m, ey+14034)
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
	m.Env.PyErr_SetString(m, eD, eB+53150)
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
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	dO = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[126])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 74337
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 29040
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, J+106331, b+80)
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
	Fn8569(m, cw+74298, 697, cw+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad + 74337
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad + 29040
	dL = m.G16
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ad+106331, b+112)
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
	cL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[115])))
	ao = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[127])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS + 38458
	cQ = m.G17
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, aS+67398, b+64)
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
	Fn8569(m, cn+74298, x, cn+1614)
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
	cF = Fn8670(m, l3, aB, b+152, b+144, l2, I, cE+74337)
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
	cA = Fn8670(m, l3, aB, b+152, b+144, l2, I, cz+74337)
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
	aO = Fn8565(m, ao)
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
	ca = Fn8555(m, F, b8, b9)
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
	T = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[128])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7 + 38458
	cX = m.G17
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, a7+67398, b+48)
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
	a0 = Fn8555(m, z, aZ, aY)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + 38440
	de = m.G17
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, bD+67398, b)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[115])))
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[127])))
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
	C = Fn8555(m, B, bj, bi)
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
	bu = Fn8555(m, D, bt, bs)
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
	bd = Fn8565(m, aq)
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
	dp = m.Env.PyErr_Format(m, do, bH+67398, b+16)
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
	at = Fn8756(m, e)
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
	dm = Fn8757(m, b+168)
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO + 38440
		dy = m.G17
		dz = *(*int32)(unsafe.Add(a, uint32(dy)))
		dA = m.Env.PyErr_Format(m, dz, bO+67398, b+32)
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
	bY = Fn8555(m, E, bW, bX)
	a = m.M
	Fn8540(m, ay)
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
	aw = Fn8756(m, e)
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
	dG = Fn8757(m, b+172)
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
func Fn9064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ez = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 43338
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 106951
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, ad+106331, b+16)
	a = m.M
c:
	aZ = m.G1
	Fn8845(m, aZ+43328, 297, aZ+1770)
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
	Fn8845(m, cz+43328, r, cz+1770)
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
	as = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[130])))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a1 {
		B = as
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a1 + 1
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[130])))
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
	cX = Fn9006(m, l3, l1+l2<<2, b+80, ar, b+88, l2, ap, cW+43338, ar)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 43338
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 106951
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, ab+106331, b+48)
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
	dd = Fn9065(m, b+92)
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
	av = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[131])))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		a6 = av
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[131])))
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
	H = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[132])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[133])))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[134])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[133])))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[135])))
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
	dq = Fn8869(m, bj, dp)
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
	dL = m.Env.PyErr_Format(m, dK, dI+106731, b)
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
	bK = Fn8843(m, aC)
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
	dW = m.Env.Py_EnterRecursiveCall(m, dV+14034)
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
	m.Env.PyErr_SetString(m, d0, dY+53150)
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
	J = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[132])))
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
	aM = Fn8843(m, aL)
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
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, cL, b, aQ, Y, aR, ao, aS, ap, aT, aq, aU, cM, cN, ar, aV int32
	var as, aW, at, aX, Z, cO, cP, cQ, cR, cS, aY, aZ, au, av, cT, aw int32
	var ax, A, B, cU, cV, cW, cX, a0, a1, aa, d, j, ay, a2, cY, a3 int32
	var a4, x, cZ, c0, a5, a6, a7, a8, a9, c, ba, bb, c1, c2, c3, ab int32
	var az, bc, bd, k, c4, I, c5, c6, aA, c7, c8, c9, be, l, da, db int32
	var dc, dd, de, aB, bf, bg, bh, df, J, bi, bj, dg, dh, bk, di, bl int32
	var dj, dk, dl, dm, C, bm, bn, dn, bo, aC, do, bp, dp, dq, n, bq int32
	var dr, aD, ds, K, br, bs, dt, du, dv, bt, s, bu, bv, bw, bx, dw int32
	var dx, dy, ac, by, e, bz, bA, t, bB, dz, aE, dA, L, bC, bD, dB int32
	var dC, dD, bE, y, bF, bG, bH, bI, bJ, dE, bK, aF, dF, bL, dG, dH int32
	var u, dI, dJ, bM, dK, bN, dL, dM, dN, dO, v, bO, z, bP, bQ, bR int32
	var bS, ad, ae, bT, bU, bV, f, dP, N, dQ, dR, aG, dS, dT, dU, dV int32
	var bW, bX, bY, o, dW, dX, dY, dZ, d0, aH, bZ, b0, b1, b2, b3, b4 int32
	var D, b5, d1, d2, b6, b7, b8, aI, b9, ca, E, cb, d3, d4, cc, cd int32
	var ce, O, d5, d6, d7, d8, p, d9, aJ, cf, aK, P, ea, eb, ec, ed int32
	var cg, ch, ci, cj, ee, af, aL, ck, aM, aN, aO, F, Q, R, S, cl int32
	var cm, T, U, V, cn, co, cp, cq, cr, G, H, cs, g, h, i, ct int32
	var q, r, w, cu, cv, cw, cx, ag, cy, cz, ah, cA, cB, ai, cC, cD int32
	var W, aj, ef, eg, eh, ak, cE, cF, al, cG, cH, am, cI, cJ, cK, X int32
	var ei, ej, an int64
	_, _, _, _ = cQ, cZ, dy, eh
	aP = 0
	cL = m.G0
	b = cL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aQ = m.G1
	ei = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	if l3 == aP {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto y
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 37600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 29040
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, Z+106331, b)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto o
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	cK = m.G1
	Fn9189(m, cK+37582, 463, cK+3054)
	a = m.M
	X = 0
g:
	m.G0 = b + 96
	return X
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 37600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 29040
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, aj+106331, b+32)
	a = m.M
	goto e
aj:
	W = B + 2
	goto c
ak:
	W = B + 3
	goto c
al:
	W = l2 + av
	goto c
h:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[138])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[139])))
	if a2 < 1 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if cY != 32 {
		goto B
	}
	a3 = m.G1
	a4 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[139]))) = a4
	x = *(*int32)(unsafe.Add(a, uint32(a3+985844+a4<<2)+1844))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(x))) = an
	cZ = m.Env.PyObject_Init(m, x, aa)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	c = x
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ay
	ba = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ba + 1
an:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
ao:
	c1 = m.G5
	c2 = m.G14
	c3 = m.G26
	ab = base.B2i32(d == c3)
	az = ab | (base.B2i32(d == c2) | base.B2i32(d == c1))
p:
	if az != 0 {
		bd = ab
		goto C
	}
	bc = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bc {
		bd = bc
		goto C
	}
	g = 468
	h = j
	i = c
a:
	ct = m.G1
	Fn9189(m, ct+37582, g, ct+3054)
	a = m.M
	q = 0
	r = h
	w = i
d:
	if r == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		X = q
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		X = q
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		X = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	X = q
	goto g
E:
	aY = 3
	aZ = l2 & aY
	if aZ == aY {
		ax = l2
		goto ap
	}
	au = b + 80 + l2<<2
	av = 0
aq:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if cT == 0 {
		goto al
	}
	aw = av + 1
	if aZ^aw != 3 {
		au = au + 4
		av = aw
		goto aq
	}
	ax = l2 + aw
ap:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 80 + ax<<2
	B = ax
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if cU == 0 {
		W = B
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cV != 0 {
		goto as
	}
	W = B + 1
	goto c
ag:
	cR = m.G1
	cS = Fn9340(m, l3, aR, b+64, b+80, l2, Y, cR+37600)
	a = m.M
	if cS < 0 {
		goto e
	}
	goto E
y:
	if l2 != 3 {
		goto ai
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	goto h
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	cM = m.G1
	cN = Fn9340(m, l3, aR, b+64, b+80, l2, Y, cM+37600)
	a = m.M
	if cN < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto E
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	goto z
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	goto A
as:
	cW = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cW == 0 {
		goto aj
	}
	cX = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cX == 0 {
		goto ak
	}
	a0 = B + 4
	if a0 != 3 {
		A = A + 16
		B = a0
		goto ar
	}
	goto h
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+152))
	a5 = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, aa, 0)
	a = m.M
	if a5 != 0 {
		c = a5
		goto am
	}
	a6 = 463
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		g = a6
		h = j
		i = a7
		goto a
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	g = a6
	h = j
	i = a9
	goto a
b:
	cs = m.G1
	Fn9189(m, cs+37582, H, cs+3054)
	a = m.M
	q = 0
	r = G
	w = c
	goto d
F:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	G = cq
	H = cr
	goto b
t:
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		G = U
		H = V
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		G = U
		H = V
		goto b
	}
	cp = T
	cq = U
	cr = V
	goto F
i:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if Q == 0 {
		G = R
		H = S
		goto b
	}
	T = Q
	U = R
	V = S
	goto t
u:
	F = aM
	Q = 0
	R = aN
	S = aO
	goto i
az:
	dn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[140])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	do = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bp == 0 {
		goto aA
	}
	dp = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aC, bo)
	a = m.M
	n = dp
aB:
	if n != 0 {
		goto aC
	}
	g = 477
	h = j
	i = c
	goto a
C:
	if bd == 0 {
		goto H
	}
	k = Fn9380(m, d, -1, 1)
	a = m.M
	if k != 0 {
		goto aD
	}
	g = 468
	h = j
	i = c
	goto a
H:
	goto az
aD:
	c4 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[141])))
	c5 = m.G5
	if I != c5 {
		goto aE
	}
	c6 = m.G5
	if k != c6 {
		goto j
	}
	J = 1
k:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if J == 0 {
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G11
	if dg != dh {
		goto aF
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	di = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bk <= di>>1 {
		goto aG
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl
	dj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+bl<<2)))
	C = dk
J:
	if C != 0 {
		goto aH
	}
	g = 469
	h = j
	i = c
	goto a
aI:
	df = m.Env.PyUnicode_Equal(m, k, I)
	a = m.M
	J = base.B2i32(df != 0)
	goto k
j:
	be = 468
	l = m.Env.PyObject_RichCompare(m, k, I, int32(2))
	a = m.M
	if l == 0 {
		aM = k
		aN = j
		aO = be
		goto u
	}
	da = m.G26
	if l == da {
		goto K
	}
	db = m.G14
	if l == db {
		goto K
	}
	dc = m.G5
	if l != dc {
		goto aJ
	}
K:
	dd = m.G26
	aB = base.B2i32(l == dd)
aK:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bh = 0
	if aB < bh {
		F = k
		Q = bh
		R = j
		S = be
		goto i
	}
	J = aB
	goto k
aE:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c7 = m.G25
	if aA == c7 {
		goto j
	}
	c8 = m.G27
	if aA != c8 {
		goto aL
	}
	if k != I {
		goto j
	}
	J = 1
	goto k
aL:
	c9 = m.G33
	if aA != c9 {
		goto j
	}
	if k != I {
		goto aI
	}
	J = 1
	goto k
aJ:
	de = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aB = de
	goto aK
aF:
	dm = Fn9402(m, d)
	a = m.M
	C = dm
	goto J
aG:
	dl = Fn9401(m, d)
	a = m.M
	C = dl
	goto J
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto p
aA:
	dq = m.Env.PyObject_GetAttr(m, aC, bo)
	a = m.M
	n = dq
	goto aB
aC:
	bq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[142])))
	aD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[143])))
	ds = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aD, ds)
	a = m.M
	if K == 0 {
		goto aM
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		s = K
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = br + 1
	s = K
M:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dw = m.G26
	dx = m.G14
	dy = base.B2i32(n == s)
	if n == s {
		goto aN
	}
	ac = dw
aO:
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	if n == s {
		f = j
		goto v
	}
	e = j
w:
	if az != 0 {
		bA = ab
		goto P
	}
	bz = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bz {
		bA = bz
		goto P
	}
	g = 479
	h = e
	i = c
	goto a
Q:
	aM = n
	aN = j
	aO = 477
	goto u
aM:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aQ
	}
	dt = m.G20
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bs, du)
	a = m.M
	if dv == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bt = Fn9196(m, aD)
	a = m.M
	if bt == 0 {
		goto Q
	}
	s = bt
	goto M
aN:
	ac = dx
	goto aO
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	if az != 0 {
		ca = ab
		goto R
	}
	b9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto R
	}
	g = 483
	h = f
	i = c
	goto a
aR:
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b5 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	b6 = m.Env.PyObject_VectorcallMethod(m, d2, b+64, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	if b6 != 0 {
		aI = b6
		goto x
	}
	g = 482
	h = f
	i = c
	goto a
l:
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		aI = b2
		goto x
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	aI = b4
	goto x
T:
	if b1 == 0 {
		goto aR
	}
	goto l
m:
	bY = 482
	o = m.Env.PyObject_RichCompare(m, f, N, int32(2))
	a = m.M
	if o == 0 {
		g = bY
		h = f
		i = c
		goto a
	}
	dW = m.G26
	if o == dW {
		goto U
	}
	dX = m.G14
	if o == dX {
		goto U
	}
	dY = m.G5
	if o != dY {
		goto aT
	}
U:
	dZ = m.G26
	aH = base.B2i32(o == dZ)
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	if aH < 0 {
		g = bY
		h = f
		i = c
		goto a
	}
	b1 = aH
	goto T
aV:
	if 1073741823 < ae {
		G = e
		H = 480
		goto b
	}
	bW = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	bX = 480
	if bW != 0 {
		G = e
		H = bX
		goto b
	}
	cp = z
	cq = e
	cr = bX
	goto F
v:
	dP = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[141])))
	dQ = m.G5
	if N != dQ {
		goto aW
	}
	dR = m.G5
	if f != dR {
		goto m
	}
	goto l
P:
	if bA == 0 {
		f = e
		goto v
	}
	t = Fn9380(m, d, -1, 1)
	a = m.M
	if t == 0 {
		g = 479
		h = e
		i = c
		goto a
	}
	bB = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[142])))
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[145])))
	dA = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aE, dA)
	a = m.M
	if L == 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		y = L
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bC + 1
	y = L
W:
	bF = m.Env.PySequence_Contains(m, y, t)
	a = m.M
	if 0 <= bF {
		goto aY
	}
	F = y
	Q = t
	R = e
	S = 479
	goto i
aX:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto X
	}
	dB = m.G20
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bD, dC)
	a = m.M
	if dD != 0 {
		goto aZ
	}
	T = t
	U = e
	V = 479
	goto t
X:
	bE = Fn9196(m, aE)
	a = m.M
	if bE != 0 {
		y = bE
		goto W
	}
	T = t
	U = e
	V = 479
	goto t
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto Y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto Z
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	if bF != 0 {
		f = e
		goto v
	}
	dE = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[146])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bL == 0 {
		goto a0
	}
	dG = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, aF, bK)
	a = m.M
	u = dG
a1:
	if u != 0 {
		goto a2
	}
	g = 480
	h = e
	i = c
	goto a
a0:
	dH = m.Env.PyObject_GetAttr(m, aF, bK)
	a = m.M
	u = dH
	goto a1
a2:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = m.G11
	if dI != dJ {
		goto a3
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bM <= dK>>1 {
		goto a4
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN
	dL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+bN<<2)))
	v = dM
aa:
	bO = 480
	if v == 0 {
		aM = u
		aN = e
		aO = bO
		goto u
	}
	z = Fn9386(m, u, v, 0)
	a = m.M
	if z != 0 {
		goto a5
	}
	F = u
	Q = v
	R = e
	S = bO
	goto i
a3:
	dO = Fn9402(m, d)
	a = m.M
	v = dO
	goto aa
a4:
	dN = Fn9401(m, d)
	a = m.M
	v = dN
	goto aa
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto ab
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto ac
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	ad = Fn9386(m, e, z, 1)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad == 0 {
		goto aV
	}
	if 1073741823 < ae {
		goto ad
	}
	bT = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		e = ad
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		e = ad
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = ad
	goto w
aW:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G25
	if aG == dS {
		goto m
	}
	dT = m.G27
	if aG != dT {
		goto a6
	}
	if f == N {
		goto l
	}
	goto m
a6:
	dU = m.G33
	if aG != dU {
		goto m
	}
	if f == N {
		goto l
	}
	dV = m.Env.PyUnicode_Equal(m, f, N)
	a = m.M
	b1 = base.B2i32(dV != 0)
	goto T
aT:
	d0 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aH = d0
	goto aU
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(ca != 0)
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cb + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	cc = m.Env.PyObject_VectorcallMethod(m, d4, b+64, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	if cc == 0 {
		g = 484
		h = f
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cc
	O = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[148])))
	d6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[149])))
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[142])))
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[150])))
	p = Fn9180(m, O+858784, 0, d5, c, d6, d7, d8)
	a = m.M
	if p == 0 {
		g = 486
		h = f
		i = c
		goto a
	}
	d9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aJ
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cf + 1
a8:
	aK = 0
	P = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[152])))
	eb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[149])))
	ec = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[142])))
	ed = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[153])))
	cg = Fn9180(m, P+858800, aK, ea, c, eb, ec, ed)
	a = m.M
	if cg == aK {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if ch <= 1073741823 {
		goto ba
	}
	q = p
	r = f
	w = c
	goto d
af:
	if 1073741823 < aL {
		q = af
		r = f
		w = c
		goto d
	}
	ck = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		q = af
		r = f
		w = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = af
	r = f
	w = c
	goto d
a9:
	cj = m.G1
	Fn9189(m, cj+37582, 495, cj+3054)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(p)))
	af = aK
	aL = ee
	goto af
ba:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	af = p
	aL = ci
	goto af
}
func Fn9504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, c5, b, c6, at, au, aO, av, aP, X, c7, c8, aQ, c9, Y, aR int32
	var aw, aS, ax, aT, da, Z, aU, aa, db, dc, dd, ab, aV, aW, ac, aX int32
	var aY, ad, aZ, a0, a1, C, a2, e, n, a3, de, a4, df, ay, dg, D int32
	var a5, a6, dh, di, dj, a7, a8, dk, az, aA, a9, ba, bb, bc, bd, z int32
	var E, be, bf, bg, bh, bi, bj, bk, o, dl, dm, aB, aC, bl, bm, bn int32
	var bo, bp, F, A, bq, br, bs, bt, bu, bv, d, ae, dn, do, dp, bw int32
	var bx, by, dq, dr, G, bz, bA, ds, dt, af, bB, bC, bD, bE, bF, bG int32
	var bH, bI, aD, aE, du, dv, dw, aF, dx, dy, dz, bJ, aG, dA, dB, l int32
	var bK, bL, bM, dC, dD, dE, dF, bN, bO, bP, bQ, bR, dG, bS, ag, dH int32
	var dI, dJ, ah, bT, q, bU, dK, dL, dM, bV, H, bW, bX, bY, dN, dO int32
	var I, bZ, b0, b1, ai, b2, b3, s, b4, aH, dP, j, b5, k, r, b6 int32
	var dQ, dR, c, b7, b8, b9, ca, dS, cb, dT, dU, dV, dW, J, dX, cc int32
	var cd, dY, ce, cf, cg, dZ, ch, ci, d0, d1, d2, d3, cj, aI, ck, aJ int32
	var cl, cm, d4, d5, cn, co, cp, cq, d6, K, aK, cr, cs, B, d7, d8 int32
	var aL, aj, aM, ct, cu, L, d9, ea, ak, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, t, cK, al, am, cL, cM, u, cN int32
	var N, O, P, Q, R, an, ao, cO, f, g, h, i, cP, eb, ap, S int32
	var T, U, V, cQ, v, w, x, y, cR, cS, cT, cU, cV, cW, cX, cY int32
	var p, aq, cZ, c0, ar, c1, c2, as, c3, c4, W int32
	var ec int64
	var ed float64
	_ = dd
	aN = 0
	c5 = m.G0
	b = c5 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c6 = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	if l3 == aN {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at <= -1 {
		goto b
	}
	if at == 0 {
		goto v
	}
	if l2 != 2 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aO + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aP + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	X = 0
	c7 = m.G1
	c8 = Fn9491(m, l3, l1+l2<<2, b+48, X, b+32, X, at, c7+8336, X)
	a = m.M
	if c8 < X {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 0 {
		a2 = aQ
		goto aa
	}
	c9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[155])))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aR {
		C = Y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	C = Y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	a2 = C
aa:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if de&16 == 0 {
		goto ab
	}
	a4 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[156])))
	ay = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[157])))
	dg = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, df, ay, dg)
	a = m.M
	if D == 0 {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		o = D
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	o = D
x:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G32
	if dl == dm {
		goto ad
	}
	bp = b + 52
	F = o
	A = 0
	bq = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	br = Fn9437(m, F, bp, bq)
	a = m.M
	if A == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	if br == 0 {
		goto k
	}
	d = br
af:
	ae = 0
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[158])))
	dp = m.Env.PyObject_HasAttrWithError(m, e, do)
	a = m.M
	switch dp + 1 {
	case 0:
		f = ae
		g = ae
		h = ae
		i = 234
		goto a
	case 1:
		goto ag
	default:
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bw + 1
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
ai:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	G = m.Env.PyObject_VectorcallMethod(m, dr, b+48, int32(-2147483647), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if G != 0 {
		goto aj
	}
	al = d
	am = 236
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		cN = am
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	u = 0
	if cM == u {
		N = al
		O = u
		P = u
		Q = u
		R = am
		goto c
	}
	f = u
	g = u
	h = u
	i = am
a:
	cP = m.G1
	Fn9439(m, cP+8328, i, cP+3069)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = eb
	S = f
	T = g
	U = h
	V = ae
B:
	if 1073741823 < ap {
		v = S
		w = T
		x = U
		y = V
		goto l
	}
	cQ = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		v = S
		w = T
		x = U
		y = V
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = S
	w = T
	x = U
	y = V
l:
	if w == 0 {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		goto m
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if v == 0 {
		p = y
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cV {
		p = y
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cW
	if cW != 0 {
		p = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = y
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if as == 0 {
		W = p
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		W = p
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		W = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	W = p
e:
	m.G0 = b + 64
	return W
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ad == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	a1 = m.G1
	Fn9439(m, a1+8328, 216, a1+3069)
	a = m.M
	W = 0
	goto e
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ab == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 8336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 29040
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, aa+106331, b)
	a = m.M
	goto b
v:
	if l2 != 2 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	da = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[155])))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		C = Z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
	C = Z
	goto i
C:
	cY = m.G1
	Fn9439(m, cY+8328, cX, cY+3069)
	a = m.M
	p = 0
	goto d
k:
	cX = 230
	goto C
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a8 + 1
an:
	dk = m.G32
	if a3 == dk {
		goto ao
	}
	bd = b + 52
	z = 0
	E = n
	be = -2147483648
ap:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	bg = Fn9437(m, E, bd, be)
	a = m.M
	if z == bf {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	if bg != 0 {
		d = bg
		goto af
	}
	cX = 232
	goto C
ac:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aq
	}
	dh = m.G20
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a6, di)
	a = m.M
	if dj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a7 = Fn9448(m, ay)
	a = m.M
	if a7 != 0 {
		o = a7
		goto x
	}
	goto k
ao:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
as:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bd = b + 48
	z = aA
	E = az
	be = 1
	goto ap
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bl {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl + 1
at:
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bm + 1
au:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bp = b + 48
	F = aB
	A = aC
	bq = 2
	goto ae
f:
	cO = 0
	f = cO
	g = an
	h = cO
	i = ao
	goto a
c:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	f = O
	g = P
	h = Q
	i = R
	goto a
A:
	an = 0
	ao = cN
	goto f
ag:
	aE = 0
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[159])))
	dw = m.Env.PyObject_HasAttrWithError(m, e, dv)
	a = m.M
	switch dw + 1 {
	case 0:
		f = aE
		g = aE
		h = aE
		i = 241
		goto a
	case 1:
		goto G
	default:
	}
	aF = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[160])))
	dz = m.Env.PyObject_HasAttrWithError(m, e, dy)
	a = m.M
	switch dz + 1 {
	case 0:
		f = aF
		g = aF
		h = aF
		i = 242
		goto a
	case 1:
		goto G
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ + 1
av:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	l = m.Env.PyObject_VectorcallMethod(m, dB, b+48, int32(-2147483647), aG)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bM = 243
	if l == 0 {
		an = aG
		ao = bM
		goto f
	}
	dC = m.G26
	if l == dC {
		goto I
	}
	dD = m.G14
	if l == dD {
		goto I
	}
	dE = m.G5
	if l != dE {
		goto aw
	}
I:
	dF = m.G26
	bP = base.B2i32(l == dF)
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if bP != 0 {
		goto ay
	}
G:
	dG = m.G1
	bS = 246
	ag = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ag == 0 {
		cN = bS
		goto A
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[161])))
	dI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dJ = m.G33
	if dI == dJ {
		q = ag
		goto az
	}
	ah = 0
	bT = Fn9505(m, ag, dH)
	a = m.M
	if bT == ah {
		f = ah
		g = ah
		h = ah
		i = bS
		goto a
	}
	q = bT
az:
	bU = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	dM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	H = Fn9444(m, b+48, 3, dM+52, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if H != 0 {
		goto aA
	}
	al = q
	am = 246
	goto ak
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	af = m.Env.PyObject_VectorcallMethod(m, dt, b+48, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if af == 0 {
		an = 0
		ao = 236
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bH <= 1073741823) {
		p = d
		goto d
	}
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	aD = 0
	ap = bI
	S = aD
	T = aD
	U = aD
	V = d
	goto B
aB:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		f = cH
		g = bN
		h = cH
		i = bM
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	t = 0
	cK = 243
	if cJ == t {
		N = l
		O = t
		P = t
		Q = t
		R = cK
		goto c
	}
	f = t
	g = t
	h = t
	i = cK
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	dP = m.G38
	j = Fn9437(m, dP, b+52, -2147483647)
	a = m.M
	if j != 0 {
		goto aC
	}
	b5 = 0
	f = aH
	g = b5
	h = b5
	i = 251
	goto a
aw:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bO < bN {
		goto aB
	}
	bP = bO
	goto ax
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	dN = m.G34
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	I = Fn9437(m, dO, b+44, -2147483647)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	b1 = 245
	if I == 0 {
		an = bY
		ao = b1
		goto f
	}
	ai = 0
	Fn9492(m, I, ai)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b2 {
		f = ai
		g = ai
		h = ai
		i = b1
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b3
	s = 0
	b4 = 245
	if b3 == s {
		N = I
		O = s
		P = s
		Q = s
		R = b4
		goto c
	}
	f = s
	g = s
	h = s
	i = b4
	goto a
aC:
	k = m.Env.PyMemoryView_FromObject(m, j)
	a = m.M
	if k == 0 {
		f = aH
		g = j
		h = 0
		i = 252
		goto a
	}
	r = 0
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	c = m.Env.PyObject_VectorcallMethod(m, dR, b+48, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto P
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if c != 0 {
		goto aE
	}
	f = r
	g = j
	h = k
	i = 254
	goto a
g:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if cE <= 1073741823 {
		goto aF
	}
	f = c
	g = j
	h = k
	i = 259
	goto a
aG:
	if 1073741823 < aL {
		goto g
	}
	cD = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if cB <= 1073741823 {
		goto aI
	}
	v = c
	w = j
	x = k
	y = d
	goto l
aE:
	if r == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	dS = m.G5
	if c != dS {
		goto aJ
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	dV = m.G77
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	J = Fn9437(m, dW, b+52, -2147483647)
	a = m.M
	dX = m.G5
	cc = 256
	if J == cb {
		f = dX
		g = j
		h = k
		i = cc
		goto a
	}
	Fn9492(m, J, 0)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	dY = m.G5
	if 1073741823 < cd {
		f = dY
		g = j
		h = k
		i = cc
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	cf = m.G5
	cg = 256
	if ce == 0 {
		N = J
		O = cf
		P = j
		Q = k
		R = cg
		goto c
	}
	f = cf
	g = j
	h = k
	i = cg
	goto a
aJ:
	dZ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[166])))
	if c == ch {
		goto Q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = m.G27
	if ci != d0 {
		goto aK
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = d1 & 1
R:
	if aI != 0 {
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
aL:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		cm = aJ
		goto aM
	}
	cl = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	cm = cl
aM:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+87)))
	if d5&1 == 0 {
		goto aN
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(uint32(cn) >> 3)
	switch co {
	case 0:
		aj = cm
		aM = co
		goto S
	case 1:
		goto aO
	default:
	}
	d6 = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	B = d6
h:
	if B == -1 {
		goto T
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = d7
	aM = B
S:
	if 1073741823 < aj {
		goto U
	}
	ct = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	cu = 0
	L = m.Env.PySequence_GetSlice(m, k, cu, aM)
	a = m.M
	if L == cu {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, ea, b+48, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	if ak != 0 {
		goto aP
	}
	f = c
	g = j
	h = k
	i = 259
	goto a
Q:
	goto aH
aK:
	d2 = m.G25
	if ci == d2 {
		ed = *(*float64)(unsafe.Add(a, uint32(c)+8))
		aI = base.F64_eq(ed, float64(0))
		goto R
	}
	d3 = m.Env.PyObject_RichCompare(m, c, ch, int32(2))
	a = m.M
	cj = Fn9499(m, d3)
	a = m.M
	if 0 <= cj {
		aI = cj
		goto R
	}
	f = c
	g = j
	h = k
	i = 257
	goto a
T:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if d8 != 0 {
		goto aG
	}
	aj = aL
	aM = -1
	goto S
aN:
	K = m.Env.PyNumber_Index(m, c)
	a = m.M
	if K == 0 {
		goto T
	}
	aK = Fn9506(m, K)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		B = aK
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		B = aK
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = aK
	goto h
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cn&2 != 0 {
		goto aQ
	}
	cq = cp
aR:
	B = cq
	goto h
aQ:
	cq = 0 - cp
	goto aR
aP:
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		r = c
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		r = c
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	r = c
	goto t
aI:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	ap = cC
	S = c
	T = j
	U = k
	V = d
	goto B
aF:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	cG = 259
	if cF != 0 {
		f = c
		g = j
		h = k
		i = cG
		goto a
	}
	N = d
	O = c
	P = j
	Q = k
	R = cG
	goto c
}
func Fn11065(m *base.Module, l0 int32, l1 int32) int32 {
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
	ef = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[167])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[168])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[169])))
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
	Fn10725(m, d5+20372, B, d5+3421)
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
	bH = Fn10732(m, a6)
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
	i = Fn10717(m, ag, bQ, bR, bS)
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
	er = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[167])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[170])))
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
	j = Fn10717(m, ai, b7, b8, bc)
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
	b2 = Fn10732(m, a9)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[167])))
	bk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[171])))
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
	e = Fn10717(m, al, cL, cK, cM)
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
	eU = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[167])))
	bn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[172])))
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
	y = Fn10717(m, ao, c4, c3, c5)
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
	cz = Fn10717(m, eI, b+12, -2147483647, cy)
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
	eH = Fn10748(m, cv, eG)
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
	cF = Fn10732(m, bk)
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
	cY = Fn10732(m, bn)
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
	fa = Fn10748(m, do, e9)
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
		fd = Fn11038(m, i, w)
		a = m.M
		h = fd
		goto Z
	}
bb:
	fe = Fn11039(m, i, w)
	a = m.M
	h = fe
	goto Z
a5:
	ff = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[173])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[174])))
	if dC == fj {
		goto bf
	}
	fl = m.G10
	if dC != fl {
		goto bg
	}
bf:
	fm = Fn10995(m, x, dD)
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
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[175])))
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
func Fn11560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11450(m, l0)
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
	Fn11544(m)
	a = m.M
	Fn11440(m, cq+23944, c, cq+1690)
	a = m.M
	ay = ax
	goto i
j:
	cx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[176])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[177])))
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
	Fn11555(m)
	a = m.M
A:
	Fn11425(m, r)
	a = m.M
	a8 = 0
	Fn11425(m, a8)
	a = m.M
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn11547(m, l1, cZ)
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
	Fn11548(m, l1, w, u, v)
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
	m.Env.PyErr_SetString(m, cw, cu+38697)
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
		cD = Fn11553(m, j, ac)
		a = m.M
		h = cD
		goto w
	}
al:
	cE = Fn11554(m, j, ac)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[176])))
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
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[178])))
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
	cX = m.Env.PyErr_Format(m, cW, cU+38407, f)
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[179])))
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
	Fn11548(m, l1, w, u, v)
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
	bR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[176])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[180])))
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
		d9 = Fn11553(m, n, at)
		a = m.M
		g = d9
		goto P
	}
a7:
	ea = Fn11554(m, n, at)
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[181])))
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
		en = Fn11553(m, k, av)
		a = m.M
		i = en
		goto C
	}
bb:
	eo = Fn11554(m, k, av)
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
