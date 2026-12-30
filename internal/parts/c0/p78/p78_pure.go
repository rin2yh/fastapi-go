//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p77"
	"unsafe"
)

func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn352(m, a+39, l0, l1, l2)
	return b
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eX = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 89526
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 98896
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ak+98279, b)
	a = m.M
c:
	dd = m.G1
	Fn393(m, dd+89394, 988, dd+1936)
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
	Fn393(m, cV+89394, d, cV+1936)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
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
	dh = Fn529(m, l3, l1+l2<<2, b+56, aH, b+52, l2, aF, dg+89526, aH)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 89526
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 98896
	di = m.G10
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, ai+98279, b+32)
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
	Fn393(m, c4+89394, aD, c4+1936)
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[10])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ev
	ar = 997
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	T = Fn404(m, ex, b+60, -2147483647)
	a = m.M
	if T == co {
		d = ar
		goto a
	}
	cp = 0
	Fn406(m, T, cp, cp)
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
	be = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[3])))
	bg = Fn600(m, x, dH)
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
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[2])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[7])))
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
	Fn393(m, cj+89394, aq, cj+1936)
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
	dT = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	aL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[2])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[6])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[12])))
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
	bo = Fn415(m, aJ)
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
	bw = Fn415(m, aL)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	aN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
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
	bH = Fn415(m, aN)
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
	s = Fn625(m, r, f)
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
	ee = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[4])))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[6])))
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
	b5 = Fn415(m, aP)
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[3])))
	cb = Fn600(m, c, ek)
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
	ce = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[8])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[9])))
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
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[9])))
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
	cg = Fn428(m, eq)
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
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[13])))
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
	K = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[14])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cB + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[15])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[16])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[4])))
	as = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[17])))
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
	cP = Fn415(m, as)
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
	cS = Fn415(m, as)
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
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b9, b, au, C, av, P, aw, Q, ax, R, ay, S, ca, cb, T int32
	var az, U, aA, V, aB, D, cc, cd, ce, W, cf, cg, aC, aD, X, Y int32
	var ch, Z, aa, o, p, ci, cj, ck, cl, aE, cm, u, cn, f, c, d int32
	var aF, ab, co, cp, cq, cr, aG, g, cs, ct, cu, cv, cw, ac, aH, aI int32
	var aJ, E, aK, ad, cx, cy, cz, aL, aM, aN, cA, v, cB, aO, ae, cC int32
	var cD, cE, cF, aP, h, cG, cH, cI, cJ, cK, af, aQ, aR, aS, F, aT int32
	var ag, cL, cM, cN, aU, aV, aW, cO, w, cP, aX, ah, cQ, cR, cS, cT int32
	var aY, i, cU, cV, cW, cX, cY, ai, aZ, a0, a1, G, a2, aj, cZ, c0 int32
	var c1, a3, a4, a5, c2, x, c3, a6, ak, c4, c5, c6, c7, a7, j, c8 int32
	var c9, da, db, dc, al, a8, a9, ba, H, bb, am, dd, de, df, bc, bd int32
	var be, dg, dh, bf, bg, an, di, dj, dk, bh, bi, bj, dl, dm, bk, bl int32
	var dn, do, l, bm, I, bn, dp, ao, dq, bo, dr, ds, dt, du, q, ap int32
	var dv, dw, y, bp, bq, br, bs, bt, bu, dx, r, bv, dy, dz, bw, bx int32
	var by, bz, dA, dB, bA, dC, dD, bB, bC, dE, dF, bD, bE, bF, dG, dH int32
	var bG, dI, s, bH, dJ, dK, bI, bJ, bK, dL, aq, dM, bL, dN, dO, dP int32
	var dQ, t, dR, dS, z, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ar, as int32
	var e, bV, J, k, bW, bX, n, bY, bZ, b0, b1, A, K, dT, dU, dV int32
	var L, b2, b3, N, b4, b5, O, b6, b7, b8, B int32
	var dW, dX int64
	_, _ = ce, dV
	at = 0
	b9 = m.G0
	b = b9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	dW = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dX
	if l3 == at {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto u
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 83319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24710
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, D+98279, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	b8 = m.G1
	Fn393(m, b8+83258, 4030, b8+1936)
	a = m.M
	B = 0
f:
	m.G0 = b + 112
	return B
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 83319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24710
	dT = m.G10
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, K+98279, b+32)
	a = m.M
	goto d
ab:
	A = p + 2
	goto c
ac:
	A = p + 3
	goto c
ad:
	A = l2 + Y
	goto c
g:
	cm = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[20])))
	cn = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u != cn {
		goto ae
	}
	aF = m.G5
	if c != aF {
		goto h
	}
	E = aF
n:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	ad = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aL = m.Env.PyObject_VectorcallMethod(m, cz, b+80, int32(-2147483643), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if aL != 0 {
		k = aL
		goto b
	}
	e = 4032
a:
	bV = m.G1
	Fn393(m, bV+83258, e, bV+1936)
	a = m.M
	J = 0
y:
	if d == 0 {
		n = J
		goto o
	}
	k = J
b:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		n = k
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		n = k
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = k
o:
	if c == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if f == 0 {
		B = n
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		B = n
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		B = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	B = n
	goto f
z:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		aa = l2
		goto ag
	}
	X = b + 64 + l2<<2
	Y = 0
ah:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if ch == 0 {
		goto ad
	}
	Z = Y + 1
	if aD^Z != 3 {
		X = X + 4
		Y = Z
		goto ah
	}
	aa = l2 + Z
ag:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 64 + aa<<2
	p = aa
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if ci == 0 {
		A = p
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cj != 0 {
		goto aj
	}
	A = p + 1
	goto c
Y:
	W = 0
	cf = m.G1
	cg = Fn529(m, l3, av, b+80, W, b+64, l2, C, cf+83319, W)
	a = m.M
	if cg < W {
		goto d
	}
	goto z
u:
	if l2 != 3 {
		goto aa
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto g
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = 0
	ca = m.G1
	cb = Fn529(m, l3, av, b+80, S, b+64, l2, C, ca+83319, S)
	a = m.M
	if cb < S {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto z
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto v
Z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto w
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ck == 0 {
		goto ab
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cl == 0 {
		goto ac
	}
	aE = p + 4
	if aE != 3 {
		o = o + 16
		p = aE
		goto ai
	}
	goto g
aq:
	cA = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[24])))
	cB = m.G5
	if v != cB {
		goto ar
	}
	aO = m.G5
	if c != aO {
		goto i
	}
	F = aO
q:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	ag = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aU = m.Env.PyObject_VectorcallMethod(m, cN, b+80, int32(-2147483643), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if aU != 0 {
		k = aU
		goto b
	}
	e = 4034
	goto a
B:
	if aJ == 0 {
		goto aq
	}
	E = c
	goto n
h:
	aG = 4031
	g = m.Env.PyObject_RichCompare(m, c, u, int32(2))
	a = m.M
	if g == 0 {
		e = aG
		goto a
	}
	cs = m.G31
	if g == cs {
		goto C
	}
	ct = m.G30
	if g == ct {
		goto C
	}
	cu = m.G5
	if g != cu {
		goto at
	}
C:
	cv = m.G31
	ac = base.B2i32(g == cv)
au:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if ac < 0 {
		e = aG
		goto a
	}
	aJ = ac
	goto B
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G35
	if ab == co {
		goto h
	}
	cp = m.G36
	if ab != cp {
		goto av
	}
	if c == u {
		E = c
		goto n
	}
	goto h
av:
	cq = m.G17
	if ab != cq {
		goto h
	}
	if c == u {
		E = c
		goto n
	}
	cr = m.Env.PyUnicode_Equal(m, c, u)
	a = m.M
	aJ = base.B2i32(cr != 0)
	goto B
at:
	cw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ac = cw
	goto au
aw:
	cO = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[26])))
	cP = m.G5
	if w != cP {
		goto ax
	}
	aX = m.G5
	if c != aX {
		goto j
	}
	G = aX
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	aj = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	a3 = m.Env.PyObject_VectorcallMethod(m, c1, b+80, int32(-2147483643), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if a3 != 0 {
		k = a3
		goto b
	}
	e = 4036
	goto a
F:
	if aS == 0 {
		goto aw
	}
	F = c
	goto q
i:
	aP = 4033
	h = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	if h == 0 {
		e = aP
		goto a
	}
	cG = m.G31
	if h == cG {
		goto G
	}
	cH = m.G30
	if h == cH {
		goto G
	}
	cI = m.G5
	if h != cI {
		goto az
	}
G:
	cJ = m.G31
	af = base.B2i32(h == cJ)
aA:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto H
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if af < 0 {
		e = aP
		goto a
	}
	aS = af
	goto F
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G35
	if ae == cC {
		goto i
	}
	cD = m.G36
	if ae != cD {
		goto aB
	}
	if c == v {
		F = c
		goto q
	}
	goto i
aB:
	cE = m.G17
	if ae != cE {
		goto i
	}
	if c == v {
		F = c
		goto q
	}
	cF = m.Env.PyUnicode_Equal(m, c, v)
	a = m.M
	aS = base.B2i32(cF != 0)
	goto F
az:
	cK = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	af = cK
	goto aA
aC:
	c2 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[27])))
	c3 = m.G5
	if x != c3 {
		goto aD
	}
	a6 = m.G5
	if c != a6 {
		goto k
	}
	H = a6
s:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	am = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bc = m.Env.PyObject_VectorcallMethod(m, df, b+80, int32(-2147483643), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if bc != 0 {
		k = bc
		goto b
	}
	e = 4038
	goto a
J:
	if a1 == 0 {
		goto aC
	}
	G = c
	goto r
j:
	aY = 4035
	i = m.Env.PyObject_RichCompare(m, c, w, int32(2))
	a = m.M
	if i == 0 {
		e = aY
		goto a
	}
	cU = m.G31
	if i == cU {
		goto K
	}
	cV = m.G30
	if i == cV {
		goto K
	}
	cW = m.G5
	if i != cW {
		goto aF
	}
K:
	cX = m.G31
	ai = base.B2i32(i == cX)
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto L
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if ai < 0 {
		e = aY
		goto a
	}
	a1 = ai
	goto J
ax:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G35
	if ah == cQ {
		goto j
	}
	cR = m.G36
	if ah != cR {
		goto aH
	}
	if c == w {
		G = c
		goto r
	}
	goto j
aH:
	cS = m.G17
	if ah != cS {
		goto j
	}
	if c == w {
		G = c
		goto r
	}
	cT = m.Env.PyUnicode_Equal(m, c, w)
	a = m.M
	a1 = base.B2i32(cT != 0)
	goto J
aF:
	cY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ai = cY
	goto aG
aI:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[28])))
	bf = Fn760(m, c, dh)
	a = m.M
	if 0 <= bf {
		goto aJ
	}
	e = 4039
	goto a
M:
	if ba == 0 {
		goto aI
	}
	H = c
	goto s
k:
	a7 = 4037
	j = m.Env.PyObject_RichCompare(m, c, x, int32(2))
	a = m.M
	if j == 0 {
		e = a7
		goto a
	}
	c8 = m.G31
	if j == c8 {
		goto N
	}
	c9 = m.G30
	if j == c9 {
		goto N
	}
	da = m.G5
	if j != da {
		goto aK
	}
N:
	db = m.G31
	al = base.B2i32(j == db)
aL:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto O
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if al < 0 {
		e = a7
		goto a
	}
	ba = al
	goto M
aD:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = m.G35
	if ak == c4 {
		goto k
	}
	c5 = m.G36
	if ak != c5 {
		goto aM
	}
	if c == x {
		H = c
		goto s
	}
	goto k
aM:
	c6 = m.G17
	if ak != c6 {
		goto k
	}
	if c == x {
		H = c
		goto s
	}
	c7 = m.Env.PyUnicode_Equal(m, c, x)
	a = m.M
	ba = base.B2i32(c7 != 0)
	goto M
aK:
	dc = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	al = dc
	goto aL
aJ:
	if bf == 0 {
		goto aN
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	an = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bh = m.Env.PyObject_VectorcallMethod(m, dk, b+80, int32(-2147483643), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto P
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if bh != 0 {
		k = bh
		goto b
	}
	e = 4040
	goto a
aN:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[29])))
	bk = Fn760(m, c, dm)
	a = m.M
	if !(0 <= bk) {
		e = 4041
		goto a
	}
	if bk == 0 {
		goto aP
	}
	bl = 4042
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[30])))
	l = Fn387(m, do)
	a = m.M
	if l == 0 {
		e = bl
		goto a
	}
	bm = m.Env.PySequence_Contains(m, l, f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if bm < 0 {
		goto aQ
	}
	if 1073741823 < I {
		goto Q
	}
	bn = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if bm != 0 {
		goto aR
	}
	dp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[31])))
	dq = m.G5
	if ao == dq {
		goto aS
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	ds = m.G17
	if bo == ds {
		goto R
	}
	if dr&268435456 == 0 {
		goto R
	}
aS:
	dt = m.Env.PyNumber_Remainder(m, ao, f)
	a = m.M
	q = dt
aT:
	ap = 4045
	if q == 0 {
		e = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	y = Fn404(m, dw, b+84, -2147483647)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto S
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if y == 0 {
		e = ap
		goto a
	}
	br = 0
	Fn406(m, y, br, br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		e = ap
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	bu = 4045
	if bt == 0 {
		ar = y
		as = bu
		goto t
	}
	e = bu
	goto a
t:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto a
aQ:
	if 1073741823 < I {
		e = bl
		goto a
	}
	bT = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	bU = 4042
	if bT != 0 {
		e = bU
		goto a
	}
	ar = l
	as = bU
	goto t
aP:
	bz = 4047
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[32])))
	bA = Fn760(m, c, dB)
	a = m.M
	if bA < 0 {
		e = bz
		goto a
	}
	if bA != 0 {
		goto aU
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[33])))
	bB = Fn760(m, c, dD)
	a = m.M
	if bB < 0 {
		e = bz
		goto a
	}
	if bB == 0 {
		goto aV
	}
aU:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bD = m.Env.PyObject_VectorcallMethod(m, dF, b+80, int32(-2147483645), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto T
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	if bD != 0 {
		k = bD
		goto b
	}
	e = 4048
	goto a
aR:
	dx = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[14])))
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bw = m.Env.PyObject_VectorcallMethod(m, dz, b+80, int32(-2147483644), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto U
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bw != 0 {
		J = bw
		goto y
	}
	e = 4046
	goto a
R:
	du = m.Env.PyUnicode_Format(m, ao, f)
	a = m.M
	q = du
	goto aT
aV:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[36])))
	bG = Fn760(m, c, dH)
	a = m.M
	if !(0 <= bG) {
		e = 4049
		goto a
	}
	if bG == 0 {
		goto aY
	}
	dI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[14])))
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bH + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bI = m.Env.PyObject_VectorcallMethod(m, dK, b+80, int32(-2147483644), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if bI != 0 {
		J = bI
		goto y
	}
	e = 4050
	goto a
aY:
	dL = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[37])))
	dM = m.G5
	if aq == dM {
		goto a0
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	dO = m.G17
	if bL == dO {
		goto W
	}
	if dN&268435456 == 0 {
		goto W
	}
a0:
	dP = m.Env.PyNumber_Remainder(m, aq, c)
	a = m.M
	t = dP
a1:
	if t != 0 {
		goto a2
	}
	e = 4053
	goto a
W:
	dQ = m.Env.PyUnicode_Format(m, aq, c)
	a = m.M
	t = dQ
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	dR = m.G4
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	z = Fn404(m, dS, b+84, -2147483647)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto X
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	bO = 4052
	if z == 0 {
		e = bO
		goto a
	}
	bP = 0
	Fn406(m, z, bP, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		e = bO
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	bS = 4052
	if bR == 0 {
		ar = z
		as = bS
		goto t
	}
	e = bS
	goto a
}
func Fn1838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dT, b, bs, dU, ap, bt, aN, bu, aO, bv, aP, dV, dW, aQ, bw, aR int32
	var bx, aq, dX, dY, dZ, aS, d0, d1, by, aT, aU, bz, d2, bA, bB, aV int32
	var S, T, d3, d4, d5, d6, bC, bD, d7, j, d8, aW, d9, Z, bE, bF int32
	var ea, eb, ec, bG, q, ed, ee, aX, aY, bH, bI, bJ, bK, aa, bL, U int32
	var bM, bN, k, bO, bP, bQ, bR, bS, ef, eg, bT, bU, bV, bW, bX, ar int32
	var as, eh, bY, aZ, ei, a0, at, au, av, bZ, aw, d, ab, a1, ax, ay int32
	var az, h, f, g, r, ej, ek, b0, el, a2, b1, a3, b2, b3, a4, a5 int32
	var b4, b5, em, en, eo, b6, b7, b8, b9, ca, e, B, cb, ep, eq, cc int32
	var cd, aA, ce, er, cf, a6, cg, ch, ac, es, et, eu, ev, a7, ci, cj int32
	var ck, ew, ex, ey, aB, cl, a8, cm, a9, cn, co, ad, ae, cp, cq, l int32
	var cr, cs, ez, ba, s, af, eA, eB, ct, cu, cv, cw, cx, c, i, cy int32
	var cz, cA, cB, bb, eC, eD, eE, cC, cD, cE, aC, eF, cF, cG, eG, bc int32
	var eH, ag, cH, cI, eI, eJ, eK, cJ, C, cK, cL, cM, cN, eL, eM, aD int32
	var cO, cP, cQ, cR, bd, n, be, aE, p, o, eN, eO, cS, eP, bf, cT int32
	var bg, cU, cV, bh, bi, cW, cX, eQ, eR, eS, cY, cZ, ah, u, c0, c1 int32
	var c2, eT, bj, eU, ai, c3, c4, eV, eW, eX, c5, D, c6, c7, c8, c9 int32
	var eY, eZ, aF, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, e0, dr, ds, e1, e2, e3, bk, aG, aH, bl, dt, du int32
	var bm, bn, bo, bp, v, t, w, x, y, z, A, dv, dw, bq, E, F int32
	var G, H, I, J, K, dx, dy, L, N, O, P, Q, R, dz, dA, dB int32
	var dC, br, aj, ak, al, am, dD, V, W, X, Y, dE, dF, dG, dH, dI int32
	var dJ, aI, dK, dL, aJ, dM, dN, an, aK, e4, e5, e6, aL, dO, dP, aM int32
	var dQ, dR, dS, ao int32
	var e7 int64
	_, _, _, _, _ = dZ, ev, ey, e3, e6
	dT = m.G0
	b = dT - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bs = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dU
	e7 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e7
	if l3 == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto c
	}
	if ap == 0 {
		goto D
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto E
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 12008
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 24710
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, aq+98279, b+48)
	a = m.M
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	dS = m.G1
	Fn1639(m, dS+11958, 544, dS+787)
	a = m.M
	ao = 0
e:
	m.G0 = b + 128
	return ao
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dO {
		goto d
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dP
	if dP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 12008
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 24710
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aK+98279, b+80)
	a = m.M
	goto c
aq:
	an = S + 2
	goto b
ar:
	an = S + 3
	goto b
f:
	bD = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d8 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[40])))
	aW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[41])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aW, d9)
	a = m.M
	if Z == 0 {
		goto as
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bE {
		q = Z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bE + 1
	q = Z
F:
	ed = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ee = m.G43
	if ed == ee {
		goto at
	}
	aa = q
	bL = b + 108
	U = 0
	bM = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bN = 0
	k = Fn1637(m, aa, bL, bM, bN)
	a = m.M
	if U == bN {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	if k == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ef = m.G20
	if bS == ef {
		goto av
	}
	eg = m.G21
	if bS != eg {
		goto aw
	}
av:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if bT <= 1073741823 {
		goto ax
	}
	aw = 0
	d = k
	ab = 0
p:
	a1 = 0
	ax = a1
	ay = aw
	az = a1
	h = a1
q:
	f = ax
	g = az
	r = ay
r:
	if ab != 0 {
		goto ay
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = m.G20
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ej != ek {
		goto az
	}
	if b0 <= r {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(el+r<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if b1 < 1073741824 {
		b3 = b1
		a4 = a2
		goto H
	}
	a5 = a2
I:
	e = a5
	B = r + 1
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ep = m.G21
	if cb == ep {
		goto aB
	}
	eq = m.G20
	if cb != eq {
		goto aC
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cc != 2 {
		ac = cc
		goto J
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ce {
		cf = cd
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce + 1
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = er
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cg <= 1073741823 {
		a9 = a6
		cn = aA
		co = cg
		goto K
	}
	ad = a6
	ae = aA
L:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		c = ad
		i = ae
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq == 0 {
		cv = ad
		cw = e
		cx = ae
		goto M
	}
	c = ad
	i = ae
h:
	if g == 0 {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if eC&2 == 0 {
		goto aE
	}
	eD = m.G20
	if bb == eD {
		goto aF
	}
	eE = m.G21
	if bb != eE {
		goto aG
	}
aF:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		n = c
		be = cC
		aE = cC
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
	cE = 0
	n = c
	be = cE
	aE = cE
N:
	p = be
	o = h
i:
	if aE != 0 {
		goto aH
	}
	eN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eO = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eN != eO {
		goto aI
	}
	if cS <= p {
		goto j
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(eP+p<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cT < 1073741824 {
		cV = cT
		bh = bf
		goto O
	}
	bi = bf
P:
	ah = p + 1
	u = bi
aJ:
	if o == 0 {
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c0 {
		goto u
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	c2 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[40])))
	bj = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[42])))
	eU = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eT, bj, eU)
	a = m.M
	if ai == 0 {
		goto aK
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c3 {
		D = ai
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3 + 1
	D = ai
Q:
	c6 = m.Env.PyObject_IsInstance(m, u, D)
	a = m.M
	if c6 != -1 {
		goto aL
	}
	dh = 549
	di = D
aM:
	v = c
	t = n
	w = i
	x = dh
	y = d
	z = u
	A = di
a:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto R
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bq = 0
	if y == bq {
		L = v
		N = w
		O = x
		P = z
		Q = A
		R = bq
		goto v
	}
	E = v
	F = w
	G = x
	H = y
	I = z
	J = A
	K = bq
k:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		L = E
		N = F
		O = G
		P = I
		Q = J
		R = K
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		L = E
		N = F
		O = G
		P = I
		Q = J
		R = K
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	L = E
	N = F
	O = G
	P = I
	Q = J
	R = K
v:
	if Q == 0 {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto w
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if R == 0 {
		aj = L
		ak = N
		al = O
		am = P
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dB {
		aj = L
		ak = N
		al = O
		am = P
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dC
	if dC != 0 {
		aj = L
		ak = N
		al = O
		am = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aj = L
	ak = N
	al = O
	am = P
l:
	dD = m.G1
	Fn1639(m, dD+11958, al, dD+787)
	a = m.M
	V = aj
	W = 0
	X = ak
	Y = am
S:
	if X == 0 {
		goto x
	}
	dE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dE {
		goto x
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dF
	if dF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if V == 0 {
		goto y
	}
	dG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dG {
		goto y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dH
	if dH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if Y == 0 {
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dI {
		goto z
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dJ
	if dJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 0 {
		goto A
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dK {
		goto A
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dL
	if dL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		ao = W
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dM {
		ao = W
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dN
	if dN != 0 {
		ao = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ao = W
	goto e
T:
	by = (2 - l2) & 3
	if by == 0 {
		aV = l2
		goto aN
	}
	aT = l2
	aU = b + 120 + l2<<2
	bz = by
aO:
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d2 == 0 {
		an = aT
		goto b
	}
	bA = aT + 1
	bB = bz + -1
	if bB != 0 {
		aT = bA
		aU = aU + 4
		bz = bB
		goto aO
	}
	aV = bA
aN:
	if uint32(l2+1) < 3 {
		goto f
	}
	S = aV
	T = b + 120 + aV<<2
aP:
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d3 == 0 {
		an = S
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if d4 != 0 {
		goto aQ
	}
	an = S + 1
	goto b
an:
	aS = 0
	d0 = m.G1
	d1 = Fn1757(m, l3, bt, b+104, aS, b+120, l2, ap, d0+12008, aS)
	a = m.M
	if d1 < aS {
		goto c
	}
	goto T
D:
	if l2 != 2 {
		goto ap
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bw {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bw + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	goto f
E:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bv {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bv + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = 0
	dV = m.G1
	dW = Fn1757(m, l3, bt, b+104, aP, b+120, l2, ap, dV+12008, aP)
	a = m.M
	if dW < aP {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto T
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bu {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bu + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	goto E
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if d5 == 0 {
		goto aq
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if d6 == 0 {
		goto ar
	}
	bC = S + 4
	if bC != 2 {
		S = bC
		T = T + 16
		goto aP
	}
	goto f
o:
	br = 0
	aj = br
	ak = br
	al = 546
	am = br
	goto l
as:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aV
	}
	ea = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bF, eb)
	a = m.M
	if ec == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bG = Fn1646(m, aW)
	a = m.M
	if bG == 0 {
		goto o
	}
	q = bG
	goto F
at:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bH {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bH + 1
aW:
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bI {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI + 1
aX:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	aa = aX
	bL = b + 104
	U = aY
	bM = 2
	goto au
V:
	if 1073741823 < a0 {
		aw = at
		d = au
		ab = av
		goto p
	}
	bZ = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		aw = at
		d = au
		ab = av
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aw = at
	d = au
	ab = av
	goto p
aw:
	bW = 546
	bX = 0
	ar = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if ar != 0 {
		goto aY
	}
	as = 0
	v = as
	t = k
	w = bX
	x = bW
	y = as
	z = as
	A = as
	goto a
ax:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	bV = 0
	a0 = bU
	at = bV
	au = k
	av = bV
	goto V
aY:
	eh = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+112))
	if bY == 0 {
		aZ = 0
		v = aZ
		t = k
		w = bX
		x = bW
		y = ar
		z = aZ
		A = aZ
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	a0 = ei
	at = -1
	au = ar
	av = bY
	goto V
B:
	E = bm
	F = bn
	G = bo
	H = d
	I = h
	J = bp
	K = 0
	goto k
aZ:
	bm = f
	bn = g
	bo = 546
	bp = bk
	goto B
W:
	bl = 546
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		E = f
		F = g
		G = bl
		H = d
		I = h
		J = aG
		K = aH
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = du
	if du != 0 {
		E = f
		F = g
		G = bl
		H = d
		I = h
		J = aG
		K = aH
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	E = f
	F = g
	G = bl
	H = d
	I = h
	J = aG
	K = aH
	goto k
X:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto Y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	e0 = Fn1762(m)
	a = m.M
	if e0 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do
	dr = m.G1
	if s != 0 {
		goto a1
	}
	ds = 24710
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dr + ds
	e1 = m.G25
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, dr+49421, b+32)
	a = m.M
a0:
	bk = 0
	if s == bk {
		goto aZ
	}
	aG = bk
	aH = 0
	goto W
Z:
	v = c
	t = dl
	w = i
	x = dm
	y = d
	z = dn
	A = 0
	goto a
aa:
	dl = dj
	dm = 548
	dn = dk
	goto Z
ab:
	dh = dg
	di = 0
	goto aM
a3:
	dg = 549
	goto ab
ac:
	goto a3
ad:
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	ax = c
	ay = B
	az = i
	h = df
	goto q
C:
	bm = c
	bn = i
	bo = bd
	bp = 0
	goto B
a4:
	bd = 551
	goto C
g:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		V = f
		W = b8
		X = g
		Y = h
		goto S
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9 + 1
	V = f
	W = ca
	X = g
	Y = h
	goto S
ay:
	b4 = m.T0[ab].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b4 != 0 {
		e = b4
		B = r
		goto aA
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto g
	}
	em = m.G22
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = Fn1661(m, b5, en)
	a = m.M
	if eo != 0 {
		goto a5
	}
	bm = f
	bn = g
	bo = 546
	bp = 0
	goto B
H:
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 + 1
	a5 = a4
	goto I
az:
	if b0 <= r {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b2 {
		a5 = a3
		goto I
	}
	b3 = b2
	a4 = a3
	goto H
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
M:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	c = cv
	i = cx
	goto h
a6:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	ez = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ez)+112))
	s = m.T0[ba].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if s != 0 {
		goto a7
	}
	do = 0
	goto X
ag:
	v = f
	t = e
	w = g
	x = 546
	y = d
	z = h
	A = 0
	goto a
aC:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto a6
	}
	goto ag
K:
	*(*int32)(unsafe.Add(a, uint32(a9))) = co + 1
	ad = a9
	ae = cn
	goto L
a8:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cl + 1
a9:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741824 <= cm {
		ad = a8
		ae = aB
		goto L
	}
	a9 = a8
	cn = aB
	co = cm
	goto K
J:
	if ac < 3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	es = m.G1
	et = m.G25
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, es+98363, b)
	a = m.M
	goto ag
aB:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ch == 2 {
		goto a8
	}
	ac = ch
	goto J
ba:
	a7 = 0
	ci = 546
	if ac < a7 {
		v = f
		t = e
		w = g
		x = ci
		y = d
		z = h
		A = a7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	cj = m.G1
	if ac != 0 {
		goto bb
	}
	ck = 24710
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + ck
	ew = m.G25
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cj+49421, b+16)
	a = m.M
	v = f
	t = e
	w = g
	x = ci
	y = d
	z = h
	A = a7
	goto a
bb:
	ck = 98896
	goto bc
a7:
	af = m.T0[ba].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if af == 0 {
		do = 1
		goto X
	}
	eA = m.T0[ba].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	eB = Fn1761(m, eA)
	a = m.M
	if !(0 <= eB) {
		aG = af
		aH = l
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		c = af
		i = s
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		c = af
		i = s
		goto h
	}
	cv = af
	cw = l
	cx = s
	goto M
aE:
	cG = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[40])))
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[42])))
	eH = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eG, bc, eH)
	a = m.M
	if ag == 0 {
		goto bd
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		C = ag
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH + 1
	C = ag
ah:
	cK = m.Env.PyObject_IsInstance(m, c, C)
	a = m.M
	if cK != -1 {
		goto be
	}
	dl = C
	dm = 551
	dn = h
	goto Z
aG:
	aC = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aC == 0 {
		bd = 548
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eF)+112))
	if cF != 0 {
		n = aC
		be = -1
		aE = cF
		goto N
	}
	dj = aC
	dk = h
	goto aa
ai:
	goto a4
bd:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bf
	}
	eI = m.G11
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cI, eJ)
	a = m.M
	if eK == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cJ = Fn1646(m, bc)
	a = m.M
	if cJ == 0 {
		goto ai
	}
	C = cJ
	goto ah
be:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cL {
		goto aj
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cM
	if cM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	if cK == 0 {
		f = c
		g = i
		r = B
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	aD = m.Env.PyObject_VectorcallMethod(m, eM, b+104, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if aD == 0 {
		bd = 552
		goto C
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cQ {
		f = c
		g = i
		r = B
		goto r
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	if cR != 0 {
		f = c
		g = i
		r = B
		goto r
	}
	de = aD
	df = h
	goto ad
j:
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		ax = c
		ay = B
		az = i
		h = o
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		ax = c
		ay = B
		az = i
		h = o
		goto q
	}
	de = n
	df = o
	goto ad
aH:
	cW = m.T0[aE].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cW != 0 {
		ah = p
		u = cW
		goto aJ
	}
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto j
	}
	eQ = m.G22
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = Fn1661(m, cX, eR)
	a = m.M
	if eS == 0 {
		dj = n
		dk = o
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
	bi = bh
	goto P
aI:
	if cS <= p {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n+16+p<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cU {
		bi = bg
		goto P
	}
	cV = cU
	bh = bg
	goto O
aK:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bh
	}
	eV = m.G11
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, c4, eW)
	a = m.M
	if eX == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c5 = Fn1646(m, bj)
	a = m.M
	if c5 == 0 {
		goto ac
	}
	D = c5
	goto Q
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	if c6 == 0 {
		p = ah
		o = u
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c9 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	aF = m.Env.PyObject_VectorcallMethod(m, eZ, b+104, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if aF == 0 {
		dg = 550
		goto ab
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		p = ah
		o = u
		goto i
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dd
	if dd != 0 {
		p = ah
		o = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	p = ah
	o = u
	goto i
a1:
	ds = 98896
	goto a2
}
func Fn2380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cT, b, aD, aE, n, ae, cU, af, ag, aF, ah, aG, ai, aH, aI int32
	var aJ, cV, aK, cW, aL, cX, aM, cY, aN, H, aO, aP, aj, ak, cZ, al int32
	var am, q, r, c0, c1, c2, c3, aQ, an, aR, ao, aS, ap, aT, c4, aU int32
	var c5, aV, I, c6, aW, aq, c7, c8, J, c9, da, w, ar, aX, aY, K int32
	var db, dc, dd, c, aZ, a0, a1, de, df, L, a2, a3, a4, a5, dg, a6 int32
	var dh, a7, di, dj, e, dk, dl, dm, dn, a8, a9, ba, bb, bc, bd, be int32
	var do, dp, N, bf, bg, bh, bi, bj, bk, dq, dr, O, bl, bm, bn, bo int32
	var bp, ds, as, dt, x, bq, br, du, dv, dw, bs, j, dx, bt, dy, bu int32
	var dz, dA, k, bv, bw, dB, dC, at, au, bx, by, bz, bA, s, bB, y int32
	var bC, bD, d, bE, bF, bG, bH, dD, bI, dE, bJ, dF, dG, f, dH, dI int32
	var dJ, dK, bK, bL, bM, bN, dL, bO, dM, bP, dN, dO, p, dP, bQ, bR int32
	var bS, dQ, av, dR, z, bT, bU, dS, dT, dU, bV, h, dV, bW, dW, bX int32
	var dX, dY, i, P, bY, dZ, bZ, d0, b0, d1, d2, t, d3, d4, aw, ax int32
	var b1, b2, b3, b4, A, b5, u, b6, b7, Q, b8, b9, ca, cb, cc, cd int32
	var ce, cf, d5, cg, d6, ch, d7, d8, d9, ea, ci, cj, ck, ay, cl, l int32
	var cm, R, S, T, cn, co, B, C, D, cp, cq, cr, cs, ct, E, v int32
	var cu, az, eb, aA, aB, U, cv, g, cw, o, V, cx, cy, W, cz, cA int32
	var X, cB, cC, Y, cD, cE, cF, cG, F, Z, ec, ed, ee, aa, cH, cI int32
	var ab, cJ, cK, ac, cL, cM, ad, cN, cO, cP, cQ, cR, G int32
	var cS, ef, eg int64
	_, _ = dd, ee
	aC = 0
	cT = m.G0
	b = cT - 112
	m.G0 = b
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	aD = 3
	if aD < l2 {
		goto V
	}
	aE = aD
W:
	n = m.Env.PyTuple_FromArray(m, l1+12, aE+-3)
	a = m.M
	if n == 0 {
		G = aC
		goto e
	}
	ae = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	ef = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eg
	if l3 == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto v
	}
	if af == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
X:
	aI = 3
	if l2 < aI {
		goto ad
	}
	aJ = aI
ae:
	cV = m.G1
	aK = 0
	cW = Fn2256(m, l3, l1+l2<<2, b+80, 0, b+64, aJ, af, cV+15967, aK)
	a = m.M
	if cW < aK {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL != 0 {
		H = aL
		goto af
	}
	cX = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aM {
		goto ag
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM + 1
ag:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	H = aN
af:
	if 2 < l2 {
		I = H
		goto f
	}
	aO = 3
	aP = l2 & aO
	if aP == aO {
		am = l2
		goto ah
	}
	aj = b + 64 + l2<<2
	ak = 0
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cZ == 0 {
		goto aj
	}
	al = ak + 1
	if aP^al != 3 {
		aj = aj + 4
		ak = al
		goto ai
	}
	am = l2 + al
ah:
	if uint32(l2) < 3 {
		I = H
		goto f
	}
	q = am
	r = b + 64 + am<<2
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c0 == 0 {
		F = q
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if c1 != 0 {
		goto al
	}
	F = q + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 15967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24710
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, Z+98279, b+32)
	a = m.M
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cH {
		goto h
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	cR = m.G1
	Fn1958(m, cR+15933, 804, cR+1003)
	a = m.M
	G = aC
e:
	m.G0 = b + 112
	return G
V:
	aE = l2
	goto W
am:
	F = q + 2
	goto g
an:
	F = q + 3
	goto g
aj:
	F = l2 + ak
	goto g
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto p
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		goto q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= cF {
		G = o
		goto e
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		G = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	G = o
	goto e
a:
	cw = m.G1
	Fn1958(m, cw+15933, g, cw+1003)
	a = m.M
	o = 0
	goto c
ao:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	L = m.Env.PyObject_VectorcallMethod(m, df, b+80, int32(-2147483647), a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if L != 0 {
		goto aq
	}
	g = 811
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 15967
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 24710
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, K+98279, b)
	a = m.M
	goto h
f:
	c6 = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c6 != aW {
		goto ao
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	J = 810
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	w = Fn1968(m, da, b+84, -2147483647, aq)
	a = m.M
	if w == aq {
		g = J
		goto a
	}
	ar = 0
	Fn2007(m, w, ar, ar, ar)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		g = J
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		g = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = J
	goto a
u:
	if l2 < 3 {
		goto ar
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	c4 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aU {
		goto av
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aU + 1
av:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	I = aV
	goto f
ad:
	aJ = l2
	goto ae
al:
	c2 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if c2 == 0 {
		goto am
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if c3 == 0 {
		goto an
	}
	aQ = q + 4
	if aQ != 3 {
		q = aQ
		r = r + 16
		goto ak
	}
	I = H
	goto f
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	dg = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[49])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if a7 == 0 {
		goto aw
	}
	di = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	e = di
ax:
	if e != 0 {
		goto ay
	}
	g = 812
	goto a
aw:
	dj = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	e = dj
	goto ax
ay:
	dk = m.G31
	if e == dk {
		goto z
	}
	dl = m.G30
	if e == dl {
		goto z
	}
	dm = m.G5
	if e != dm {
		goto az
	}
z:
	dn = m.G31
	ba = base.B2i32(e == dn)
aA:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if ba == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
aB:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	N = m.Env.PyObject_VectorcallMethod(m, dp, b+80, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if N != 0 {
		goto aC
	}
	g = 813
	goto a
C:
	if 1073741823 < aA {
		o = U
		goto c
	}
	cv = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cv
	if cv != 0 {
		o = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	o = U
	goto c
D:
	eb = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = eb
	aB = az
	U = 0
	goto C
d:
	cu = m.G1
	Fn1958(m, cu+15933, E, cu+1003)
	a = m.M
	if v != 0 {
		az = v
		goto D
	}
	o = 0
	goto c
E:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	E = cr
	v = ct
	goto d
r:
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cp {
		E = B
		v = D
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cq
	if cq != 0 {
		E = B
		v = D
		goto d
	}
	cr = B
	cs = C
	ct = D
	goto E
az:
	a8 = 0
	a9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a8 <= a9 {
		ba = a9
		goto aA
	}
	B = 812
	C = e
	D = a8
	goto r
i:
	bp = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[51])))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[52])))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ds, as, dt)
	a = m.M
	if x == 0 {
		goto aD
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		j = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
	j = x
F:
	dx = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[53])))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bu == 0 {
		goto aE
	}
	dz = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, j, bt)
	a = m.M
	k = dz
aF:
	if k != 0 {
		goto aG
	}
	R = 815
	S = j
	T = 0
aH:
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		E = R
		v = T
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co == 0 {
		cr = R
		cs = S
		ct = T
		goto E
	}
	E = R
	v = T
	goto d
aC:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	bk = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	O = m.Env.PyObject_VectorcallMethod(m, dr, b+80, int32(-2147483645), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if O == 0 {
		g = 814
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto i
aD:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto I
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, br, dv)
	a = m.M
	if dw != 0 {
		goto aJ
	}
	g = 815
	goto a
I:
	bs = Fn1978(m, as)
	a = m.M
	if bs != 0 {
		j = bs
		goto F
	}
	g = 815
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aE:
	dA = m.Env.PyObject_GetAttr(m, j, bt)
	a = m.M
	k = dA
	goto aF
aG:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = m.G43
	if dB == dC {
		goto aK
	}
	s = 0
	bB = b + 80 | 4
	y = k
	bC = -2147483643
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bD = 0
	d = Fn1968(m, y, bB, bC, bD)
	a = m.M
	if s == bD {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if d != 0 {
		goto aM
	}
	g = 815
	goto a
aK:
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bx + 1
aN:
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < by {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = by + 1
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	s = au
	bB = b + 80
	y = at
	bC = 6
	goto aL
aM:
	dD = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[56])))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bJ == 0 {
		goto aP
	}
	dF = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	f = dF
aQ:
	if f != 0 {
		goto aR
	}
	l = 816
b:
	cm = m.G1
	Fn1958(m, cm+15933, l, cm+1003)
	a = m.M
	az = d
	goto D
aP:
	dG = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	f = dG
	goto aQ
aR:
	dH = m.G31
	if f == dH {
		goto M
	}
	dI = m.G30
	if f == dI {
		goto M
	}
	dJ = m.G5
	if f != dJ {
		goto aS
	}
M:
	dK = m.G31
	bL = base.B2i32(f == dK)
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if bL == 0 {
		goto j
	}
	dL = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[56])))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bP == 0 {
		goto aU
	}
	dN = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	p = dN
aV:
	if p != 0 {
		goto aW
	}
	l = 817
	goto b
aS:
	bK = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bK {
		bL = bK
		goto aT
	}
	B = 816
	C = f
	D = d
	goto r
j:
	bS = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[51])))
	av = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[57])))
	dR = *(*int32)(unsafe.Add(a, uint32(av)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, av, dR)
	a = m.M
	if z == 0 {
		goto aX
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		h = z
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bT + 1
	h = z
O:
	dV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[58])))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bX == 0 {
		goto aY
	}
	dX = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, h, bW)
	a = m.M
	i = dX
aZ:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto a0
	}
	if 1073741823 < P {
		goto P
	}
	bY = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	dZ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[59])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if b0 == 0 {
		goto a1
	}
	d1 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	t = d1
a2:
	if t != 0 {
		goto a3
	}
	R = 818
	S = i
	T = d
	goto aH
aU:
	dO = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	p = dO
	goto aV
aW:
	dP = Fn2336(m, p)
	a = m.M
	if !(0 <= dP) {
		B = 817
		C = p
		D = d
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto j
aX:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto Q
	}
	dS = m.G11
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bU, dT)
	a = m.M
	if dU != 0 {
		goto a4
	}
	l = 818
	goto b
Q:
	bV = Fn1978(m, av)
	a = m.M
	if bV != 0 {
		h = bV
		goto O
	}
	l = 818
	goto b
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aY:
	dY = m.Env.PyObject_GetAttr(m, h, bW)
	a = m.M
	i = dY
	goto aZ
a0:
	ay = 818
	if 1073741823 < P {
		l = ay
		goto b
	}
	cl = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		l = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = ay
	goto b
a1:
	d2 = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	t = d2
	goto a2
a3:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d4 = m.G43
	if d3 == d4 {
		goto a5
	}
	A = i
	b5 = b + 84
	u = 0
	b6 = -2147483646
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	b7 = 0
	Q = Fn1968(m, A, b5, b6, b7)
	a = m.M
	if u == b7 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto S
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if Q != 0 {
		goto a7
	}
	l = 818
	goto b
a5:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b1 + 1
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b2 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b2 + 1
a9:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	A = aw
	b5 = b + 80
	u = ax
	b6 = 3
	goto a6
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	d5 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[59])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d6)+76))
	if ch == 0 {
		goto ba
	}
	d7 = m.G31
	d8 = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, d, cg, d7)
	a = m.M
	ci = d8
bb:
	if 0 <= ci {
		goto bc
	}
	l = 819
	goto b
ba:
	d9 = m.G31
	ea = m.Env.PyObject_SetAttr(m, d, cg, d9)
	a = m.M
	ci = ea
	goto bb
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cj <= 1073741823) {
		o = d
		goto c
	}
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	aA = ck
	aB = d
	U = d
	goto C
}
func Fn2386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eA = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[61])))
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
	dg = Fn2256(m, l3, l1+l2<<2, b+64, 0, b+80, a1, as, df+29845, a2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 29845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 24710
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, an+98279, b+32)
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
	Fn1958(m, dd+29811, 889, dd+1003)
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[47])))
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
	Fn1958(m, b4+29811, j, b4+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 29845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 24710
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, X+98279, b)
	a = m.M
	goto h
b:
	cU = m.G1
	Fn1958(m, cU+29811, L, cU+1003)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[62])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[49])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[55])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[51])))
	aF = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[64])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[64])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[65])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[66])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[51])))
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[67])))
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
	bF = Fn1978(m, aD)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	w = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[69])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[70])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[65])))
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
	b3 = Fn1978(m, aF)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[71])))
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
	ep = m.Env.Py_EnterRecursiveCall(m, eo+15237)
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
	z = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[72])))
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
	m.Env.PyErr_SetString(m, et, er+46857)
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
func Fn2415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, cN, b, at, T, aU, au, aV, av, aW, aw, aX, ax, aY, ay, aZ int32
	var az, cO, cP, aA, a0, aB, a1, aC, a2, aD, a3, aE, a4, U, cQ, cR int32
	var cS, aF, cT, cU, a5, aG, a6, aH, cV, a7, a8, aI, q, r, cW, cX int32
	var cY, cZ, a9, ba, V, H, W, aJ, c0, c1, c2, bb, bc, bd, o, be int32
	var c3, c4, bf, bg, bh, X, c5, c6, Y, c7, c8, I, s, bi, bj, c9 int32
	var bk, da, bl, db, dc, h, J, Z, bm, bn, bo, bp, dd, aK, de, K int32
	var bq, br, df, dg, dh, bs, i, di, bt, dj, bu, dk, dl, p, bv, bw int32
	var bx, by, bz, bA, bB, bC, aa, dm, dn, ab, do, dp, L, t, bD, bE int32
	var dq, dr, ds, dt, u, bF, du, dv, aL, j, bG, bH, bI, bJ, dw, dx int32
	var bK, dy, dz, dA, dB, aM, dC, dD, N, bL, bM, ac, v, bN, bO, bP int32
	var dE, dF, bQ, dG, w, bR, dH, dI, aN, k, bS, bT, bU, bV, dJ, dK int32
	var bW, dL, dM, dN, dO, aO, dP, dQ, O, bX, bY, ad, x, bZ, b0, dR int32
	var dS, dT, y, b1, dU, dV, aP, l, b2, b3, b4, b5, dW, dX, b6, dY int32
	var dZ, d0, d1, aQ, d2, d3, P, b7, b8, ae, z, b9, ca, cb, d4, d5 int32
	var cc, d6, A, cd, d7, d8, aR, n, ce, cf, cg, ch, d9, ea, ci, eb int32
	var ec, ed, ee, aS, ef, eg, Q, cj, ck, af, B, cl, cm, cn, co, cp int32
	var c, d, ag, ah, e, f, g, C, D, E, F, cq, G, ai, cr, cs int32
	var aj, ct, cu, ak, cv, cw, al, cx, cy, am, cz, cA, R, an, eh, ei int32
	var ej, ao, cB, cC, ap, cD, cE, aq, cF, cG, ar, cH, cI, as, cJ, cK int32
	var cL, S int32
	var cM, ek, el, em int64
	_, _, _, _, _, _ = cS, dB, dO, d1, ee, ej
	aT = 0
	cN = m.G0
	b = cN - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	at = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = el
	em = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = em
	if l3 == aT {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto r
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 5
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 20906
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 24710
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, U+98279, b+64)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ap == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aq == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cG
	if cG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ar == 0 {
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cH {
		goto l
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cI
	if cI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if as == 0 {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto m
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	cL = m.G1
	Fn1958(m, cL+20872, 996, cL+1003)
	a = m.M
	S = 0
g:
	m.G0 = b + 192
	return S
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao == 0 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cC
	if cC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 5
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an + 20906
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an + 24710
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, an+98279, b+96)
	a = m.M
	goto e
V:
	R = r + 2
	goto c
W:
	R = r + 3
	goto c
h:
	ba = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[76])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[77])))
	c2 = m.Env.PyObject_GetOptionalAttr(m, c0, c1, b+128)
	a = m.M
	if c2 != 0 {
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bb {
		o = V
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bb + 1
	o = V
w:
	be = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[76])))
	bf = m.Env.PySequence_Contains(m, o, c4)
	a = m.M
	if be <= bf {
		goto Y
	}
	e = o
	f = be
	g = 997
b:
	C = e
	D = f
	E = g
	F = 0
d:
	Fn1910(m, C)
	a = m.M
	Fn1910(m, D)
	a = m.M
	Fn1910(m, F)
	a = m.M
	cq = m.G1
	Fn1958(m, cq+20872, E, cq+1003)
	a = m.M
	G = 0
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ai == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aj == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ak == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if al == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if am == 0 {
		S = G
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		S = G
		goto g
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cA
	if cA != 0 {
		S = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = G
	goto g
y:
	a5 = (1 - l2) & 3
	if a5 == 0 {
		aI = l2
		goto Z
	}
	aG = b + 160 + l2<<2
	a6 = a5
	aH = l2
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cV == 0 {
		R = aH
		goto c
	}
	a7 = aH + 1
	a8 = a6 + -1
	if a8 != 0 {
		aG = aG + 4
		a6 = a8
		aH = a7
		goto aa
	}
	aI = a7
Z:
	if uint32(l2+-2) < 3 {
		goto h
	}
	q = b + 160 + aI<<2
	r = aI
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if cW == 0 {
		R = r
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cX != 0 {
		goto ac
	}
	R = r + 1
	goto c
S:
	aF = 0
	cT = m.G1
	cU = Fn2256(m, l3, aU, b+128, aF, b+160, l2, T, cT+20906, aF)
	a = m.M
	if cU < aF {
		goto e
	}
	goto y
r:
	if l2 != 5 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aE
	goto h
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay
	az = 0
	cO = m.G1
	cP = Fn2256(m, l3, aU, b+128, az, b+160, l2, T, cO+20906, az)
	a = m.M
	if cP < az {
		goto e
	}
	if 4 < uint32(l2) {
		goto h
	}
	goto y
t:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ax
	goto s
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	goto t
v:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	goto u
T:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	goto v
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cY == 0 {
		goto V
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cZ == 0 {
		goto W
	}
	a9 = r + 4
	if a9 != 5 {
		q = q + 16
		r = a9
		goto ab
	}
	goto h
X:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bc != 0 {
		o = bc
		goto w
	}
	bd = 0
	e = bd
	f = bd
	g = 997
	goto b
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto z
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if bf != 0 {
		goto an
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	Y = 998
	c7 = m.G25
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	I = Fn1968(m, c8, b+132, -2147483647, X)
	a = m.M
	if I == X {
		bm = Y
		bn = X
		goto A
	}
	s = 0
	Fn2007(m, I, s, s, s)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		c = s
		d = Y
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		c = s
		d = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = s
	f = 0
	g = Y
	goto b
i:
	e = 0
	f = ag
	g = ah
	goto b
a:
	e = c
	f = 0
	g = d
	goto b
ao:
	bp = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[51])))
	aK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[79])))
	de = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aK, de)
	a = m.M
	if K == 0 {
		goto ap
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		i = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bq + 1
	i = K
B:
	di = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[80])))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bu == 0 {
		goto aq
	}
	dk = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, i, bt)
	a = m.M
	p = dk
ar:
	if p == 0 {
		C = h
		D = i
		E = J
		F = Z
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bx = 0
	by = Fn2264(m, h, p)
	a = m.M
	if bx <= by {
		goto as
	}
	C = h
	D = bx
	E = J
	F = p
	goto d
A:
	bo = 0
	C = bo
	D = bo
	E = bm
	F = bn
	goto d
an:
	c9 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[81])))
	da = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bl == 0 {
		goto at
	}
	db = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, aJ, bk)
	a = m.M
	h = db
au:
	J = 999
	Z = 0
	if h != 0 {
		goto ao
	}
	bm = J
	bn = Z
	goto A
at:
	dc = m.Env.PyObject_GetAttr(m, aJ, bk)
	a = m.M
	h = dc
	goto au
ap:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto D
	}
	df = m.G11
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, br, dg)
	a = m.M
	if dh != 0 {
		goto av
	}
	C = h
	D = 0
	E = J
	F = Z
	goto d
D:
	bs = Fn1978(m, aK)
	a = m.M
	if bs != 0 {
		i = bs
		goto B
	}
	C = h
	D = 0
	E = J
	F = Z
	goto d
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aq:
	dl = m.Env.PyObject_GetAttr(m, i, bt)
	a = m.M
	p = dl
	goto ar
as:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if by != 0 {
		goto aw
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	ab = 1000
	do = m.G25
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	L = Fn1968(m, dp, b+132, -2147483647, aa)
	a = m.M
	if L == aa {
		c = aa
		d = ab
		goto a
	}
	t = 0
	Fn2007(m, L, t, t, t)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		c = t
		d = ab
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		c = t
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	e = t
	f = 0
	g = ab
	goto b
aw:
	dq = m.G5
	if H == dq {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+87)))
	if ds&1 != 0 {
		goto ax
	}
	dt = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[83])))
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	aL = 0
	j = m.Env.PyObject_VectorcallMethod(m, dv, b+128, int32(-2147483646), aL)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bI = 1004
	if j == 0 {
		c = aL
		d = bI
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dw = m.G17
	if bJ == dw {
		goto I
	}
	dx = m.G5
	if j == dx {
		goto I
	}
	bK = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, bK+24481, b+32)
	a = m.M
	e = aL
	f = j
	g = bI
	goto b
G:
	dR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+87)))
	if dS&1 != 0 {
		goto az
	}
	dT = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[85])))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	aP = 0
	l = m.Env.PyObject_VectorcallMethod(m, dV, b+128, int32(-2147483646), aP)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	b4 = 1010
	if l == 0 {
		c = aP
		d = b4
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G17
	if b5 == dW {
		goto K
	}
	dX = m.G5
	if l == dX {
		goto K
	}
	b6 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6 + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, b6+24481, b)
	a = m.M
	e = aP
	f = l
	g = b4
	goto b
ax:
	bP = 0
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[86])))
	bQ = Fn2408(m, H, dF)
	a = m.M
	if bP <= bQ {
		goto aB
	}
	e = bP
	f = 0
	g = 1005
	goto b
I:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	N = Fn1968(m, dD, b+132, -2147483647, aM)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	ac = 1003
	if N == 0 {
		c = aM
		d = ac
		goto a
	}
	v = 0
	Fn2007(m, N, v, v, v)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		c = v
		d = ac
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		c = v
		d = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = v
	f = 0
	g = ac
	goto b
aB:
	if bQ == 0 {
		goto G
	}
	dG = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[83])))
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bR + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	aN = 0
	k = m.Env.PyObject_VectorcallMethod(m, dI, b+128, int32(-2147483646), aN)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	bU = 1007
	if k == 0 {
		ag = aN
		ah = bU
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = m.G17
	if bV == dJ {
		goto aD
	}
	dK = m.G5
	if k != dK {
		bW = m.G1
		dL = *(*int32)(unsafe.Add(a, uint32(bV)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = dL
		dM = m.G10
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, bW+24481, b+48)
		a = m.M
		e = k
		f = aN
		g = bU
		goto b
	}
aD:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	dP = m.G25
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	O = Fn1968(m, dQ, b+132, -2147483647, aO)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	ad = 1006
	if O == 0 {
		ag = aO
		ah = ad
		goto i
	}
	x = 0
	Fn2007(m, O, x, x, x)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		c = x
		d = ad
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		c = x
		d = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	e = x
	f = 0
	g = ad
	goto b
az:
	cb = 0
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[86])))
	cc = Fn2416(m, W, d5)
	a = m.M
	if cb <= cc {
		goto aE
	}
	e = cb
	f = 0
	g = 1012
	goto b
K:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	P = Fn1968(m, d3, b+132, -2147483647, aQ)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	ae = 1009
	if P == 0 {
		c = aQ
		d = ae
		goto a
	}
	z = 0
	Fn2007(m, P, z, z, z)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		c = z
		d = ae
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		c = z
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	e = z
	f = 0
	g = ae
	goto b
aE:
	if cc == 0 {
		goto aF
	}
	d6 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[85])))
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	aR = 0
	n = m.Env.PyObject_VectorcallMethod(m, d8, b+128, int32(-2147483646), aR)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto P
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	cg = 1014
	if n == 0 {
		ag = aR
		ah = cg
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d9 = m.G17
	if ch == d9 {
		goto Q
	}
	ea = m.G5
	if n == ea {
		goto Q
	}
	ci = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ci+24481, b+16)
	a = m.M
	e = n
	f = aR
	g = cg
	goto b
aF:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		G = cn
		goto x
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	G = cp
	goto x
Q:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	ef = m.G25
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	Q = Fn1968(m, eg, b+132, -2147483647, aS)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	af = 1013
	if Q == 0 {
		ag = aS
		ah = af
		goto i
	}
	B = 0
	Fn2007(m, Q, B, B, B)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		c = B
		d = af
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		c = B
		d = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = B
	f = 0
	g = af
	goto b
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, dm, b, d, dn, do, aP, dp, dq, dr, ds, aQ, ao, dt, aR, du int32
	var dv, h, aS, dw, ap, dx, D, aT, aU, dy, dz, dA, aV, i, dB, aW int32
	var dC, aX, dD, dE, o, aY, aZ, a0, a1, a2, a3, a4, a5, a6, dF, a7 int32
	var dG, W, dH, dI, dJ, a8, t, dK, dL, E, a9, ba, bb, bc, dM, dN int32
	var F, bd, be, X, aq, bf, bg, dO, dP, G, dQ, dR, dS, dT, bh, bi int32
	var bj, ar, dU, dV, Y, dW, dX, H, as, bk, bl, dY, dZ, I, d0, d1 int32
	var d2, d3, bm, bn, at, d4, d5, Z, d6, d7, J, au, bo, bp, bq, d8 int32
	var av, d9, K, br, bs, ea, eb, ec, bt, j, ed, ee, aw, ax, bu, bv int32
	var bw, bx, L, u, by, bz, ef, bA, aa, bB, bC, bD, bE, bF, bG, p int32
	var bH, eg, eh, ei, ej, ek, el, bI, em, q, bJ, en, eo, N, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, ep, ab, bS, bT, e, bU, eq, er, bV, bW int32
	var ac, bX, es, bY, ay, bZ, b0, O, et, eu, ev, ew, az, b1, b2, b3 int32
	var ex, ey, ez, ad, b4, aA, b5, aB, b6, b7, P, Q, b8, b9, f, ca int32
	var cb, eA, aC, n, R, cc, eB, eC, cd, ce, cf, cg, ch, S, T, eD int32
	var ci, aD, eE, cj, eF, eG, g, eH, eI, eJ, eK, ck, cl, cm, cn, co int32
	var v, cp, cq, eL, eM, cr, cs, ct, aE, cu, cv, cw, eN, aF, eO, U int32
	var cx, cy, eP, eQ, eR, cz, k, eS, cA, eT, cB, eU, eV, l, cC, cD int32
	var eW, eX, aG, aH, cE, cF, cG, cH, V, w, cI, cJ, eY, eZ, e0, e1 int32
	var e2, cK, ae, cL, cM, cN, cO, cP, cQ, af, aI, cR, e3, cS, aJ, cT int32
	var e4, cU, ag, cV, cW, cX, cY, cZ, c0, e5, c1, c2, e6, e7, e8, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, aK, ah, aL, aM, aN, dc, dd, ai int32
	var aj, ak, al, de, df, x, y, z, A, B, C, dg, dh, r, s, am int32
	var an, di, dj, c, e9, dk, fa, dl int32
	_, _, _ = ew, ez, e8
	aO = 0
	dm = m.G0
	b = dm - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dn {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		dl = aO
	}
ah:
	m.G0 = b + 96
	return dl
l:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dl = fa
	goto ah
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	goto l
a:
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e9 == 0 {
		goto b
	}
	dk = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, dk+14416, c, dk+1003)
	a = m.M
	goto b
m:
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		c = am
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dj
	if dj != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	c = am
	goto a
c:
	if s == 0 {
		c = r
		goto a
	}
	am = r
	an = s
	goto m
e:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		r = B
		s = C
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	if dh != 0 {
		r = B
		s = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = B
	s = C
	goto c
d:
	if x == 0 {
		r = y
		s = z
		goto c
	}
	A = x
	B = y
	C = z
	goto e
n:
	de = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < de {
		x = ai
		y = aj
		z = al
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = df
	if df != 0 {
		x = ai
		y = aj
		z = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	x = ai
	y = aj
	z = al
	goto d
o:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if aM == 0 {
		x = aK
		y = aL
		z = aN
		goto d
	}
	ai = aK
	aj = aL
	ak = aM
	al = aN
	goto n
q:
	aK = c8
	ah = c9
	aL = da
	aM = db
	aN = 0
	goto o
r:
	c8 = 0
	c9 = c5
	da = c6
	db = c7
	goto q
s:
	c5 = c3
	c6 = c4
	c7 = 0
	goto r
t:
	c3 = h
	c4 = 1690
	goto s
u:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto v
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	c0 = 1703
	e5 = Fn2340(m)
	a = m.M
	if e5 != 0 {
		r = c0
		s = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cX
	c1 = m.G1
	if n != 0 {
		goto ai
	}
	c2 = 24710
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c1 + c2
	e6 = m.G25
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, c1+49421, b+32)
	a = m.M
	r = c0
	s = n
	goto c
w:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if cm == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cp {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cp + 1
ak:
	cq = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	cr = m.Env.PyObject_VectorcallMethod(m, eM, b+48, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if cr != 0 {
		goto al
	}
	c = 1710
	goto a
am:
	c3 = p
	c4 = 1703
	goto s
h:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = m.G21
	if bU == eq {
		goto an
	}
	er = m.G20
	if bU != er {
		goto ao
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bV != 2 {
		O = bV
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bX {
		bY = bW
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bX + 1
	es = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = es
ap:
	ay = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bZ <= 1073741823 {
		aB = ay
		b6 = bZ
		b7 = ac
		goto A
	}
	P = ay
	Q = ac
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		S = P
		T = Q
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 == 0 {
		cf = e
		cg = P
		ch = Q
		goto C
	}
	S = P
	T = Q
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	eD = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[49])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if cj == 0 {
		goto aq
	}
	eF = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, aD, ci)
	a = m.M
	g = eF
ar:
	if g != 0 {
		goto as
	}
	c = 1707
	goto a
D:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dZ = m.G5
	if dY == dZ {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d0 = m.G31
	if I == d0 {
		goto F
	}
	d1 = m.G30
	if I == d1 {
		goto F
	}
	d2 = m.G5
	if I != d2 {
		goto at
	}
F:
	d3 = m.G31
	bn = base.B2i32(I == d3)
au:
	if bn != 0 {
		goto E
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	Z = 1698
	d6 = m.G25
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	J = Fn1968(m, d7, b+52, -2147483647, at)
	a = m.M
	if J == at {
		c = Z
		goto a
	}
	au = 0
	Fn2007(m, J, au, au, au)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		c = Z
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		c = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = Z
	goto a
G:
	if bj != 0 {
		goto D
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	Y = 1694
	dW = m.G25
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	H = Fn1968(m, dX, b+52, -2147483647, ar)
	a = m.M
	if H == ar {
		c = Y
		goto a
	}
	as = 0
	Fn2007(m, H, as, as, as)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		c = Y
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		c = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = Y
	goto a
ag:
	if l2 != 0 {
		goto av
	}
	c = 1703
	goto a
af:
	do = m.G5
	if l2 == do {
		goto aw
	}
	aP = 1685
	if l2 == 0 {
		c = aP
		goto a
	}
	dp = m.G1
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+64609)
	a = m.M
	c = aP
	goto a
aw:
	ds = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[81])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aR == 0 {
		goto ax
	}
	du = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, ao, aQ)
	a = m.M
	h = du
ay:
	if h != 0 {
		goto az
	}
	c = 1690
	goto a
ax:
	dv = m.Env.PyObject_GetAttr(m, ao, aQ)
	a = m.M
	h = dv
	goto ay
az:
	aS = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[51])))
	ap = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[79])))
	dx = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dw, ap, dx)
	a = m.M
	if D == 0 {
		goto aA
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		i = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aT + 1
	i = D
H:
	dB = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[80])))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if aX == 0 {
		goto aB
	}
	dD = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	o = dD
aC:
	aY = 1690
	if o == 0 {
		c5 = h
		c6 = aY
		c7 = i
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	a1 = 0
	a2 = Fn2272(m, h, o)
	a = m.M
	if a2 < a1 {
		c8 = o
		c9 = h
		da = aY
		db = a1
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if a2 == 0 {
		goto aD
	}
	dF = m.G1
	a7 = 1691
	dG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = m.Env.PyObject_Repr(m, dG)
	a = m.M
	if W == 0 {
		c = a7
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[90])))
	dI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dJ = m.G17
	if dI == dJ {
		t = W
		goto aE
	}
	a8 = Fn2310(m, W, dH)
	a = m.M
	if a8 == 0 {
		c = a7
		goto a
	}
	t = a8
aE:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[91])))
	E = m.Env.PyUnicode_Concat(m, dL, t)
	a = m.M
	if E != 0 {
		goto aF
	}
	a9 = 0
	ai = a9
	aj = 1691
	ak = t
	al = a9
	goto n
aA:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aG
	}
	dy = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, aU, dz)
	a = m.M
	if dA == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	aV = Fn1978(m, ap)
	a = m.M
	if aV == 0 {
		goto t
	}
	i = aV
	goto H
aB:
	dE = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	o = dE
	goto aC
aD:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dP = m.G5
	if dO == dP {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dQ = m.G31
	if G == dQ {
		goto L
	}
	dR = m.G30
	if G == dR {
		goto L
	}
	dS = m.G5
	if G != dS {
		goto aH
	}
L:
	dT = m.G31
	bj = base.B2i32(G == dT)
	goto G
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	dM = m.G25
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	F = Fn1968(m, dN, b+52, -2147483647, bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto N
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	X = 1691
	if F == 0 {
		c = X
		goto a
	}
	aq = 0
	Fn2007(m, F, aq, aq, aq)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		c = X
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = X
	goto a
aH:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bj = bh
		goto G
	}
	c = 1693
	goto a
av:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bi {
		e = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi + 1
	e = l2
	goto h
E:
	bq = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[51])))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[92])))
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d8, av, d9)
	a = m.M
	if K == 0 {
		goto aI
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		j = K
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = br + 1
	j = K
O:
	ed = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ee = m.G43
	if ed == ee {
		goto aJ
	}
	L = j
	u = 0
	by = b + 52
	bz = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	ef = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ef
	bA = 0
	aa = Fn1968(m, L, by, bz, bA)
	a = m.M
	if u == bA {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	if aa != 0 {
		goto aL
	}
	c = 1701
	goto a
at:
	bm = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto au
	}
	c = 1697
	goto a
aI:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto Q
	}
	ea = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bs, eb)
	a = m.M
	if ec != 0 {
		goto aM
	}
	c = 1701
	goto a
Q:
	bt = Fn1978(m, av)
	a = m.M
	if bt != 0 {
		j = bt
		goto O
	}
	c = 1701
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aJ:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto R
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	L = aw
	u = ax
	by = b + 48
	bz = 2
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		goto S
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG
	if bG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bH + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ek
	el = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	bI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	q = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[94])))
	if q == 0 {
		goto am
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ + 1
aQ:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[95])))
	N = m.Env.PyObject_VectorcallMethod(m, eo, b+48, int32(-2147483643), q)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	bO = 1703
	if N == 0 {
		c = bO
		goto a
	}
	bP = Fn2298(m, l0, N, b+92)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	if bP == 1 {
		goto aR
	}
	if bP != 0 {
		c = bO
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = ep
	goto h
aR:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
C:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	S = cg
	T = ch
	goto g
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	n = m.T0[aC].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n != 0 {
		goto aT
	}
	cX = 0
	goto u
X:
	A = e
	B = 1703
	C = 0
	goto e
ao:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aS
	}
	goto X
A:
	*(*int32)(unsafe.Add(a, uint32(aB))) = b6 + 1
	P = aB
	Q = b7
	goto B
aU:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b4 + 1
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= b5 {
		P = aA
		Q = ad
		goto B
	}
	aB = aA
	b6 = b5
	b7 = ad
	goto A
z:
	if O < 3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	et = m.G1
	eu = m.G25
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, et+98363, b)
	a = m.M
	goto X
an:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b0 == 2 {
		goto aU
	}
	O = b0
	goto z
aW:
	az = 0
	b1 = 1703
	if O < az {
		A = e
		B = b1
		C = az
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	b2 = m.G1
	if O == 1 {
		goto aX
	}
	b3 = 24710
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2 + b3
	ex = m.G25
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, b2+49421, b+16)
	a = m.M
	A = e
	B = b1
	C = az
	goto e
aX:
	b3 = 98896
	goto aY
aT:
	R = m.T0[aC].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if R == 0 {
		cX = 1
		goto u
	}
	cc = 0
	eB = m.T0[aC].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eC = Fn2343(m, eB, 2)
	a = m.M
	if !(cc <= eC) {
		aK = cc
		ah = R
		aL = 1703
		aM = f
		aN = n
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		S = R
		T = n
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		S = R
		T = n
		goto g
	}
	cf = f
	cg = R
	ch = n
	goto C
aq:
	eG = m.Env.PyObject_GetAttr(m, aD, ci)
	a = m.M
	g = eG
	goto ar
as:
	eH = m.G31
	if g == eH {
		goto Y
	}
	eI = m.G30
	if g == eI {
		goto Y
	}
	eJ = m.G5
	if g != eJ {
		goto aZ
	}
Y:
	eK = m.G31
	cm = base.B2i32(g == eK)
	goto w
aZ:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ck <= cl {
		cm = cl
		goto w
	}
	x = g
	y = 1707
	z = ck
	goto d
f:
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af != 0 {
		goto a0
	}
	c = 1712
	goto a
al:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cr
	cu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	cw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[51])))
	aF = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[96])))
	eO = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aF, eO)
	a = m.M
	if U == 0 {
		goto a1
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		k = U
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cx + 1
	k = U
aa:
	eS = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[97])))
	eT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cB == 0 {
		goto a2
	}
	eU = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, k, cA)
	a = m.M
	l = eU
a3:
	if l != 0 {
		goto a4
	}
	am = 1711
	an = k
	goto m
a1:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ab
	}
	eP = m.G11
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, cy, eQ)
	a = m.M
	if eR != 0 {
		goto a5
	}
	c = 1711
	goto a
ab:
	cz = Fn1978(m, aF)
	a = m.M
	if cz != 0 {
		k = cz
		goto aa
	}
	c = 1711
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
a2:
	eV = m.Env.PyObject_GetAttr(m, k, cA)
	a = m.M
	l = eV
	goto a3
a4:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eX = m.G43
	if eW == eX {
		goto a6
	}
	V = l
	w = 0
	cI = b + 48 | 4
	cJ = -2147483644
a7:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e2
	cK = 0
	ae = Fn1968(m, V, cI, cJ, cK)
	a = m.M
	if w == cK {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cN {
		goto ad
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cO
	if cO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	if ae != 0 {
		goto a8
	}
	c = 1711
	goto a
a6:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cE + 1
a9:
	cF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cF + 1
ba:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	V = aG
	w = aH
	cI = b + 48
	cJ = 5
	goto a7
a8:
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto f
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto f
a0:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cR {
		cS = aI
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cR + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cS = e3
bb:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cS
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cT {
		cU = aJ
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cT + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cU = e4
bc:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = cU
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	if ag == 0 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto b
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto b
ai:
	c2 = 98896
	goto aj
}
func Fn4018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3821(m, l0)
	a = m.M
	goto v
a:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eO == 0 {
		goto c
	}
	dd = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, dd+38838, c, dd+969)
	a = m.M
	goto c
e:
	dq = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[99])))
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
	m.Env.PyErr_SetString(m, dk, di+64609)
	a = m.M
	c = aM
	goto a
ag:
	aN = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[100])))
	am = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[101])))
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
	aQ = Fn3813(m, am)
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
	R = Fn3797(m, H, a1, a2)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[102])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[103])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[104])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	T = 499
	dO = m.G25
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	J = Fn3797(m, dP, b+4, -2147483647)
	a = m.M
	if J == bo {
		c = T
		goto a
	}
	aq = 0
	Fn3842(m, J, aq, aq, aq)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[106])))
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
	bl = Fn3988(m, dL)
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
	d3 = m.G77
	s = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = m.G76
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[107])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[108])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[109])))
	ae = m.Env.PyObject_VectorcallMethod(m, ej, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, ad)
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
	cw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[110])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[111])))
	cy = m.Env.PyObject_VectorcallMethod(m, ev, b, int32(-2147483641), int32(0))
	a = m.M
	Fn3770(m, p)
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[112])))
	q = Fn3796(m, ex)
	a = m.M
	if q == 0 {
		c3 = 0
		goto Q
	}
	ey = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[113])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[114])))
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
	v = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[115])))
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
	Fn3770(m, ag)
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	ah = m.Env.PyObject_VectorcallMethod(m, eM, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, t)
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
	c0 = Fn3992(m, l0, eN, b+28)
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
	Fn3831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
}
func Fn4078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, c, aM, cH, U, aN, ai, aO, aj, aP, cI, cJ, ak, aQ, al, aR int32
	var V, cK, cL, cM, cN, cO, aS, am, an, aT, cP, aU, aV, ao, q, r int32
	var cQ, cR, cS, cT, aW, j, n, aX, cU, aY, cV, aZ, cW, cX, o, p int32
	var ap, a0, a1, cY, a2, cZ, a3, c0, c1, a4, a5, a6, a7, a8, a9, ba int32
	var c2, bb, c3, bc, c4, c5, W, aq, bd, i, h, d, b, f, c6, c7 int32
	var c8, c9, be, bf, bg, bh, da, db, g, bi, bj, bk, bl, bm, bn, X int32
	var dc, dd, de, df, e, bo, bp, dg, ar, Y, dh, D, as, bq, at, br int32
	var bs, bt, bu, E, bv, bw, au, av, aw, di, dj, ax, bx, dk, dl, dm int32
	var dn, ay, do, dp, dq, dr, F, by, Z, bz, bA, ds, dt, bB, du, bC int32
	var bD, dv, dw, dx, dy, bE, bF, dz, dA, bG, dB, bH, dC, bI, dD, dE int32
	var dF, dG, dH, bJ, bK, az, dI, bL, bM, G, dJ, H, bN, bO, dK, dL int32
	var I, bP, bQ, bR, bS, bT, bU, aA, aB, bV, bW, bX, dM, dN, dO, dP int32
	var dQ, aC, bY, dR, J, bZ, b0, dS, b1, b2, dT, b3, dU, b4, b5, dV int32
	var aD, dW, b6, b7, dX, b8, dY, b9, dZ, ca, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, k, aE, aa, cb, cc, cd, ce, cf, cg, ch, ab int32
	var ci, cj, ck, aF, aG, aH, aI, aJ, aK, K, L, N, s, O, P, ac int32
	var cl, cm, t, u, v, w, x, y, cn, z, Q, l, A, B, C, co int32
	var cp, cq, cr, cs, ct, cu, cv, ad, cw, cx, ae, cy, cz, R, af, eb int32
	var ec, ed, ag, cA, cB, ah, cC, cD, cE, S, T int32
	var ee int64
	var cF, aL, ef float64
	_, _, _, _ = cM, dQ, d8, ed
	cG = m.G0
	c = cG - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	aM = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cH
	ee = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ee
	if l3 == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto C
	}
	aN = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto D
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V + 35035
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V + 24710
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, V+98279, c+32)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ah == 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto m
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	cE = m.G1
	Fn3792(m, cE+34986, 1134, cE+969)
	a = m.M
	S = 0
	T = c
g:
	m.G0 = T + 128
	return S
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ag == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB
	if cB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af + 35035
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af + 24710
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, af+98279, c+64)
	a = m.M
	goto e
ac:
	R = q + 2
	goto b
ad:
	R = q + 3
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+112))
	n = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aX + 1
ae:
	cU = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[119])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aZ == 0 {
		goto af
	}
	cW = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, j, aY)
	a = m.M
	o = cW
ag:
	if o != 0 {
		goto ah
	}
	a6 = 1135
	a7 = 0
ai:
	a8 = 0
	K = a8
	L = a8
	N = n
	s = c
	O = a6
	P = a7
i:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+124))
	if ac == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	t = N
	u = s
	v = L
	w = O
	x = P
	y = K
c:
	cn = m.G1
	Fn3792(m, cn+34986, w, cn+969)
	a = m.M
	z = 0
	Q = t
	l = u
	A = v
	B = x
	C = y
E:
	if B == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cu {
		goto F
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cv
	if cv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+112))
	if ad == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+116))
	if ae == 0 {
		S = z
		T = l
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		S = z
		T = l
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		S = z
		T = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = z
	T = l
	goto g
G:
	aS = (2 - l2) & 3
	if aS == 0 {
		ao = l2
		goto aj
	}
	am = l2
	an = c + 112 + l2<<2
	aT = aS
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if cP == 0 {
		R = am
		goto b
	}
	aU = am + 1
	aV = aT + -1
	if aV != 0 {
		am = aU
		an = an + 4
		aT = aV
		goto ak
	}
	ao = aU
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = ao
	r = c + 112 + ao<<2
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if cQ == 0 {
		R = q
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cR != 0 {
		goto am
	}
	R = q + 1
	goto b
Z:
	cN = m.G1
	cO = Fn3958(m, l3, aN, c+96, c+112, l2, U, cN+35035)
	a = m.M
	if cO < 0 {
		goto e
	}
	goto G
C:
	if l2 != 2 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = al
	goto h
D:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aj
	cI = m.G1
	cJ = Fn3958(m, l3, aN, c+96, c+112, l2, U, cI+35035)
	a = m.M
	if cJ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ai
	goto D
am:
	cS = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cS == 0 {
		goto ac
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cT == 0 {
		goto ad
	}
	aW = q + 4
	if aW != 2 {
		q = aW
		r = r + 16
		goto al
	}
	goto h
af:
	cX = m.Env.PyObject_GetAttr(m, j, aY)
	a = m.M
	o = cX
	goto ag
s:
	K = aK
	L = aH
	N = aF
	s = aG
	O = aI
	P = aJ
	goto i
H:
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto I
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	aF = ce
	aG = cf
	aH = cg
	aI = ch
	aJ = cd
	aK = ci
	goto s
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	c2 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[120])))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bc == 0 {
		goto as
	}
	c4 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, j, bb)
	a = m.M
	W = c4
at:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = W
	if W != 0 {
		goto au
	}
	aq = 0
	t = n
	u = c
	v = aq
	w = 1136
	x = aq
	y = aq
	goto c
ah:
	p = Fn4079(m, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = p
	if p == 0 {
		ap = 0
		cd = ap
		ce = n
		cf = c
		cg = ap
		ch = 1135
		ab = o
		ci = ap
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	cY = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[119])))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if a3 == 0 {
		goto av
	}
	c0 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, j, a2, p)
	a = m.M
	a4 = c0
aw:
	a5 = 0
	if a5 <= a4 {
		goto ar
	}
	a6 = 1135
	a7 = a5
	goto ai
av:
	c1 = m.Env.PyObject_SetAttr(m, j, a2, p)
	a = m.M
	a4 = c1
	goto aw
as:
	c5 = m.Env.PyObject_GetAttr(m, j, bb)
	a = m.M
	W = c5
	goto at
au:
	bd = 0
	i = bd
	h = bd
	d = c
	b = n
	f = W
t:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	c6 = m.G31
	if b == c6 {
		goto L
	}
	c7 = m.G30
	if b == c7 {
		goto L
	}
	c8 = m.G5
	if b != c8 {
		goto ax
	}
L:
	c9 = m.G31
	bf = base.B2i32(b == c9)
ay:
	if bf != 0 {
		goto az
	}
	aA = h
	aB = i
aA:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		z = bV
		Q = b
		l = d
		A = aA
		B = f
		C = aB
		goto E
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	z = bX
	Q = b
	l = d
	A = aA
	B = f
	C = aB
	goto E
ax:
	be = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= be {
		bf = be
		goto ay
	}
	K = i
	L = h
	N = b
	s = d
	O = 1137
	P = f
	goto i
M:
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cb {
		i = g
		h = e
		b = aa
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	if cc != 0 {
		i = g
		h = e
		b = aa
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	i = g
	h = e
	b = aa
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = b
	aa = b
	goto M
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 1
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = k
	if k != 0 {
		aa = k
		goto M
	}
	t = b
	u = d
	v = e
	w = 1141
	x = f
	y = g
	goto c
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ea = m.Env.PyLong_FromSsize_t(m, d9*(1-bZ&3)-b1)
	a = m.M
	k = ea
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	t = b
	u = d
	v = e
	w = 1141
	x = f
	y = g
	goto c
w:
	dW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dW)+48))
	if b6 == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b7 == 0 {
		goto j
	}
	dX = m.G41
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, b, e)
	a = m.M
	if dX != b8 {
		k = b8
		goto a
	}
	dY = m.G41
	b9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < b9 {
		goto j
	}
	dZ = m.G41
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ca
	if ca != 0 {
		goto j
	}
	d0 = m.G41
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 15661
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d2
	d5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 96
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, d5+98679, d+16)
	a = m.M
	goto v
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bZ) {
		goto aC
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(b0) {
		goto N
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = dS * (1 - b0&3)
	if b1 != 0 {
		goto aB
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= b2 {
		goto d
	}
	aE = b2
	goto u
aD:
	bY = b + 4
	dR = m.G5
	if e == dR {
		aD = bY
		goto w
	}
	J = bY
	goto k
x:
	cd = f
	ce = b
	cf = d
	cg = e
	ch = aC
	ab = f
	ci = g
	goto H
O:
	dM = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	dN = m.G1
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, dN+67404, d)
	a = m.M
	aC = 1143
	goto x
az:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
aE:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bh
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = f
	g = m.Env.PyObject_VectorcallMethod(m, db, d+96, int32(-2147483647), bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = g
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto P
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	if g == 0 {
		K = i
		L = h
		N = b
		s = d
		O = 1138
		P = f
		goto i
	}
	if i == 0 {
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	bm = 1139
	bn = m.Env.PyObject_Size(m, g)
	a = m.M
	if bn == -1 {
		t = b
		u = d
		v = h
		w = bm
		x = f
		y = g
		goto c
	}
	X = m.Env.PyLong_FromSsize_t(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = X
	if X == 0 {
		t = b
		u = d
		v = h
		w = bm
		x = f
		y = g
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dd = m.G36
	if dc == dd {
		e = X
		goto Q
	}
	de = Fn4080(m, d+124)
	a = m.M
	if 0 <= de {
		goto aF
	}
	K = g
	L = h
	N = b
	s = d
	O = 1139
	P = f
	goto i
Q:
	if h == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	dg = m.G5
	if e == dg {
		goto R
	}
	ar = b + 4
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == b {
		goto aG
	}
	dh = m.G36
	if Y != dh {
		goto aH
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != as {
		goto aI
	}
	E = int32(uint32(D) >> 3)
aJ:
	if E == 0 {
		J = ar
		goto k
	}
	if E == 1 {
		goto aK
	}
	bv = E << 2
	bw = 8
	au = E
	av = e + bv + bw
	aw = b + bv + bw
aL:
	di = *(*int32)(unsafe.Add(a, uint32(av)))
	dj = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = di - dj
	if uint32(au) < 2 {
		F = ax
		goto S
	}
	bx = -4
	if ax == 0 {
		au = au + -1
		av = av + bx
		aw = aw + bx
		goto aL
	}
	F = ax
S:
	if F == 0 {
		J = ar
		goto k
	}
	if D&2 != 0 {
		goto aM
	}
	by = F
aN:
	Z = by
A:
	bz = base.B2i32(Z < 1)
aO:
	if bz == 0 {
		goto aP
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ds = m.G35
	if bA != ds {
		goto aQ
	}
	dt = m.G5
	if e == dt {
		goto aR
	}
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bB) {
		goto aT
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = du * (1 - bB&3)
	if bC != 0 {
		goto aU
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	if bD < 1073741824 {
		aE = bD
		goto u
	}
	goto d
aF:
	df = *(*int32)(unsafe.Add(a, uint32(d)+124))
	e = df
	goto Q
aP:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ + 1
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	if az == 0 {
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if dI == 0 {
		goto O
	}
	bL = 1143
	bM = m.G5
	G = m.Env.PySlice_New(m, b, bM, bM)
	a = m.M
	if G == 0 {
		aC = bL
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	H = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto T
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bO
	if bO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	if H == 0 {
		aC = bL
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = H
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = f
	I = m.Env.PyObject_VectorcallMethod(m, dL, d+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = I
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	if I != 0 {
		goto aW
	}
	aF = b
	aG = d
	aH = e
	aI = 1143
	aJ = f
	aK = g
	goto s
W:
	dH = m.Env.PyNumber_InPlaceSubtract(m, b, e)
	a = m.M
	k = dH
	goto a
aQ:
	dG = m.G36
	if bA == dG {
		goto aD
	}
	goto W
aR:
	dx = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dy)+48))
	if bE == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if bF == 0 {
		goto l
	}
	dz = m.G41
	dA = m.G5
	bG = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, b, dA)
	a = m.M
	if dz != bG {
		k = bG
		goto a
	}
	dB = m.G41
	bH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < bH {
		goto l
	}
	dC = m.G41
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = bI
	if bI != 0 {
		goto l
	}
	dD = m.G41
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
l:
	dE = m.G1
	dF = m.G5
	Fn3964(m, b, dF, dE+98234, 1)
	a = m.M
	goto v
aK:
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = dq - dr
	goto S
aG:
	do = m.G35
	if Y == do {
		goto aS
	}
	dp = m.G36
	if Y == dp {
		J = ar
		goto k
	}
	goto W
X:
	if 0 <= ay {
		bz = ay
		goto aO
	}
	aF = b
	aG = d
	aH = e
	aI = 1140
	aJ = f
	aK = g
	goto s
R:
	dm = m.Env.PyObject_RichCompare(m, e, b, int32(1))
	a = m.M
	dn = Fn3988(m, dm)
	a = m.M
	ay = dn
	goto X
aH:
	dk = m.G35
	if Y != dk {
		goto R
	}
	dl = Fn4081(m, e, b)
	a = m.M
	ay = dl
	goto X
aI:
	bq = 3
	at = D & bq
	br = as & bq
	if !(uint32(at) <= uint32(br)) {
		Z = -1
		goto A
	}
	if !(uint32(br) <= uint32(at)) {
		Z = 1
		goto A
	}
	bs = 3
	bt = int32(uint32(D) >> (uint(bs) % 32))
	bu = (bt - int32(uint32(as)>>(uint(bs)%32))) * (1 - at)
	if bu != 0 {
		Z = bu
		goto A
	}
	E = bt
	goto aJ
aM:
	by = 0 - F
	goto aN
B:
	ef = *(*float64)(unsafe.Add(a, uint32(b)+8))
	dw = m.Env.PyFloat_FromDouble(m, base.F64_sub(ef, aL))
	a = m.M
	k = dw
	goto a
aT:
	cF = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(cF, float64(-1)) != 0 {
		aL = cF
		goto B
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		goto v
	}
	aL = float64(-1)
	goto B
aU:
	aL = base.F64_convert_i32_s(bC)
	goto B
aW:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	aA = e
	aB = g
	goto aA
N:
	dU = m.G36
	b4 = *(*int32)(unsafe.Add(a, uint32(dU)+48))
	if b4 == 0 {
		aD = J
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b5 == 0 {
		aD = J
		goto w
	}
	dV = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, b, e)
	a = m.M
	k = dV
	goto a
aC:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dT&1 == 0 {
		goto N
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b3 < 1073741824 {
		aE = b3
		goto u
	}
	goto d
	goto d
}
func Fn4256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cZ, b, aG, c0, W, aH, ai, aI, aj, aJ, c1, c2, ak, aK, al, aL int32
	var X, c3, c4, c5, c6, c7, aM, am, an, aN, c8, aO, aP, ao, B, C int32
	var c9, da, db, dc, aQ, dd, aR, de, c, df, aS, dg, dh, d, aT, aU int32
	var di, aV, dj, aW, dk, dl, f, aX, ap, dm, aY, J, dn, K, aZ, a0 int32
	var a1, a2, do, dp, Y, a3, a4, a5, a6, a7, a8, a9, ba, dq, bb, dr int32
	var bc, ds, dt, h, bd, du, aq, dv, L, be, bf, dw, dx, dy, bg, i int32
	var dz, bh, dA, bi, dB, dC, q, bj, bk, bl, ar, bm, bn, bo, bp, bq int32
	var br, bs, dD, dE, Z, bt, bu, bv, bw, dF, bx, dG, by, dH, dI, g int32
	var bz, dJ, as, dK, N, bA, bB, dL, dM, dN, bC, dO, dP, dQ, dR, dS int32
	var bD, at, j, dT, bE, dU, bF, dV, dW, r, bG, bH, au, bI, bJ, bK int32
	var bL, bM, bN, bO, dX, dY, aa, bP, bQ, bR, bS, dZ, bT, d0, bU, d1 int32
	var d2, k, bV, d3, av, d4, O, bW, bX, d5, d6, d7, bY, l, d8, bZ int32
	var d9, b0, ea, eb, s, b1, b2, aw, b3, b4, b5, b6, b7, b8, b9, ec int32
	var ed, ab, ca, cb, cc, cd, ee, ce, ef, cf, eg, eh, n, cg, ei, ax int32
	var ej, P, ch, ci, ek, el, em, cj, o, en, ck, eo, cl, ep, eq, t int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, er, es, ac, cx, cy int32
	var cz, cA, ad, cB, cC, cD, cE, ay, az, aA, u, p, v, w, cF, cG int32
	var D, E, F, G, cH, aB, aC, cI, aD, aE, cJ, x, y, z, cK, cL int32
	var H, I, Q, R, cM, cN, e, cO, aF, cP, S, T, cQ, cR, A, ae int32
	var cS, cT, U, af, et, eu, ev, ag, cU, cV, ah, cW, cX, cY, V int32
	var ew int64
	_, _, _ = c5, dS, ev
	cZ = m.G0
	b = cZ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aG = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	ew = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	if l3 == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto s
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto t
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 72856
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 24710
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, X+98279, b+16)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto n
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	cY = m.G1
	Fn4117(m, cY+72827, 438, cY+1880)
	a = m.M
	V = 0
i:
	m.G0 = b + 96
	return V
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cU {
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cV
	if cV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 72856
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 24710
	et = m.G10
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, af+98279, b+48)
	a = m.M
	goto g
af:
	U = B + 2
	goto d
ag:
	U = B + 3
	goto d
j:
	dd = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[125])))
	de = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if aS == 0 {
		goto ah
	}
	dg = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	d = dg
ai:
	aT = 439
	if d == 0 {
		e = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
aj:
	di = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[126])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if aW == 0 {
		goto ak
	}
	dk = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	f = dk
al:
	if f == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if ap == 0 {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if dm == 0 {
		goto u
	}
	aY = m.G5
	J = m.Env.PySlice_New(m, aY, de, aY)
	a = m.M
	if J == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	K = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if K == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	Y = m.Env.PyObject_VectorcallMethod(m, dp, b+72, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if Y == 0 {
		e = aT
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	dq = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[128])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bc == 0 {
		goto am
	}
	ds = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	h = ds
an:
	if h != 0 {
		goto ao
	}
	e = 441
a:
	cO = m.G1
	Fn4117(m, cO+72827, e, cO+1880)
	a = m.M
	aF = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cP == aF {
		A = aF
		goto o
	}
	S = aF
	T = cP
B:
	cQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cQ {
		A = S
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cR
	if cR != 0 {
		A = S
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = S
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		V = A
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		V = A
		goto i
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		V = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	V = A
	goto i
C:
	aM = (2 - l2) & 3
	if aM == 0 {
		ao = l2
		goto ap
	}
	am = l2
	an = b + 88 + l2<<2
	aN = aM
aq:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if c8 == 0 {
		U = am
		goto d
	}
	aO = am + 1
	aP = aN + -1
	if aP != 0 {
		am = aO
		an = an + 4
		aN = aP
		goto aq
	}
	ao = aO
ap:
	if uint32(l2+1) < 3 {
		goto j
	}
	B = ao
	C = b + 88 + ao<<2
ar:
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c9 == 0 {
		U = B
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if da != 0 {
		goto as
	}
	U = B + 1
	goto d
ac:
	c6 = m.G1
	c7 = Fn4188(m, l3, aH, b+72, b+88, l2, W, c6+72856)
	a = m.M
	if c7 < 0 {
		goto g
	}
	goto C
s:
	if l2 != 2 {
		goto ae
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	c1 = m.G1
	c2 = Fn4188(m, l3, aH, b+72, b+88, l2, W, c1+72856)
	a = m.M
	if c2 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto C
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	goto t
as:
	db = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if db == 0 {
		goto af
	}
	dc = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dc == 0 {
		goto ag
	}
	aQ = B + 4
	if aQ != 2 {
		B = aQ
		C = C + 16
		goto ar
	}
	goto j
ah:
	dh = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	d = dh
	goto ai
ak:
	dl = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	f = dl
	goto al
p:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		e = R
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cN
	if cN != 0 {
		e = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = R
	goto a
e:
	if H == 0 {
		e = I
		goto a
	}
	Q = H
	R = I
	goto p
l:
	if y == 0 {
		H = x
		I = z
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cK {
		H = x
		I = z
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cL
	if cL != 0 {
		H = x
		I = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	H = x
	I = z
	goto e
D:
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cJ
	if cJ != 0 {
		x = aC
		y = aD
		z = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	x = aC
	y = aD
	z = aE
	goto l
f:
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		x = E
		y = F
		z = G
		goto l
	}
	aB = D
	aC = E
	cI = cH
	aD = F
	aE = G
	goto D
c:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if v == 0 {
		H = u
		I = w
		goto e
	}
	D = v
	E = u
	F = 0
	G = w
	goto f
q:
	u = 0
	p = ay
	v = az
	w = aA
	goto c
F:
	ay = h
	az = 0
	aA = 441
	goto q
G:
	cE = 0
	D = k
	E = cE
	F = cE
	G = 447
	goto f
H:
	ay = n
	az = 0
	aA = 450
	goto q
b:
	cB = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < cC {
		S = cB
		T = c
		goto B
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = cC + 1
	S = cD
	T = c
	goto B
m:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto b
r:
	dT = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[129])))
	dU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bF == 0 {
		goto ax
	}
	dV = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, j, bE)
	a = m.M
	r = dV
ay:
	if r != 0 {
		goto az
	}
	u = g
	p = j
	v = ar
	w = 444
	goto c
k:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= 1073741823 {
		goto aA
	}
	x = 0
	y = f
	z = 439
	goto l
u:
	dO = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	dP = m.G1
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, dP+67404, b)
	a = m.M
	goto k
am:
	dt = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	h = dt
	goto an
ao:
	bd = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[130])))
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[131])))
	dv = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, du, aq, dv)
	a = m.M
	if L == 0 {
		goto aB
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		i = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = be + 1
	i = L
I:
	dz = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[132])))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bi == 0 {
		goto aC
	}
	dB = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	q = dB
aD:
	bj = 441
	if q == 0 {
		ay = h
		az = i
		aA = bj
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	ar = 0
	bm = Fn4240(m, h, q)
	a = m.M
	if bm < ar {
		u = q
		p = h
		v = ar
		w = bj
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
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
	if bm == 0 {
		goto aE
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aF:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, dE, b+72, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if Z != 0 {
		goto aG
	}
	e = 442
	goto a
aB:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aH
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bf, dx)
	a = m.M
	if dy == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bg = Fn4133(m, aq)
	a = m.M
	if bg == 0 {
		goto F
	}
	i = bg
	goto I
aC:
	dC = m.Env.PyObject_GetAttr(m, i, bh)
	a = m.M
	q = dC
	goto aD
aE:
	dF = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[128])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if by == 0 {
		goto aI
	}
	dH = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	g = dH
aJ:
	if g != 0 {
		goto aK
	}
	e = 444
	goto a
aG:
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bv {
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw
	if bw == 0 {
		ad = Z
		goto m
	}
	goto b
aI:
	dI = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	g = dI
	goto aJ
aK:
	bz = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[130])))
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[131])))
	dK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, as, dK)
	a = m.M
	if N == 0 {
		goto aL
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		j = N
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bA + 1
	j = N
	goto r
aL:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto N
	}
	dL = m.G11
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bB, dM)
	a = m.M
	if dN != 0 {
		goto aM
	}
	Q = g
	R = 444
	goto p
N:
	bC = Fn4133(m, as)
	a = m.M
	if bC != 0 {
		j = bC
		goto r
	}
	Q = g
	R = 444
	goto p
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aA:
	at = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		aB = d
		aC = 0
		cI = at
		aD = f
		aE = 439
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = d
	E = 0
	F = f
	G = 439
	goto f
ax:
	dW = m.Env.PyObject_GetAttr(m, j, bE)
	a = m.M
	r = dW
	goto ay
az:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	au = 0
	bI = Fn4240(m, g, r)
	a = m.M
	if !(au <= bI) {
		D = r
		E = g
		F = au
		G = 444
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if bI == 0 {
		goto aN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
aO:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, dY, b+72, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if aa != 0 {
		goto aP
	}
	e = 445
	goto a
aN:
	dZ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[128])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bU == 0 {
		goto aQ
	}
	d1 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	k = d1
aR:
	if k != 0 {
		goto aS
	}
	e = 447
	goto a
aP:
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS
	if bS == 0 {
		ad = aa
		goto m
	}
	goto b
aQ:
	d2 = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	k = d2
	goto aR
aS:
	bV = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[130])))
	av = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[131])))
	d4 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d3, av, d4)
	a = m.M
	if O == 0 {
		goto aT
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bW {
		l = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bW + 1
	l = O
S:
	d8 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[135])))
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b0 == 0 {
		goto aU
	}
	ea = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, l, bZ)
	a = m.M
	s = ea
aV:
	if s != 0 {
		goto aW
	}
	D = k
	E = l
	F = au
	G = 447
	goto f
aT:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aX
	}
	d5 = m.G11
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bX, d6)
	a = m.M
	if d7 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bY = Fn4133(m, av)
	a = m.M
	if bY == 0 {
		goto G
	}
	l = bY
	goto S
aU:
	eb = m.Env.PyObject_GetAttr(m, l, bZ)
	a = m.M
	s = eb
	goto aV
aW:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	aw = 0
	b3 = Fn4240(m, k, s)
	a = m.M
	if !(aw <= b3) {
		u = aw
		p = s
		v = k
		w = 447
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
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
	if b3 == 0 {
		goto aY
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
aZ:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b9
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, ed, b+72, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if ab != 0 {
		goto a0
	}
	e = 448
	goto a
aY:
	ee = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[128])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if cf == 0 {
		goto a1
	}
	eg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	n = eg
a2:
	if n != 0 {
		goto a3
	}
	e = 450
	goto a
a0:
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd == 0 {
		ad = ab
		goto m
	}
	goto b
a1:
	eh = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	n = eh
	goto a2
a3:
	cg = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[130])))
	ax = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[131])))
	ej = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ei, ax, ej)
	a = m.M
	if P == 0 {
		goto a4
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		o = P
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ch + 1
	o = P
X:
	en = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[137])))
	eo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cl == 0 {
		goto a5
	}
	ep = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, o, ck)
	a = m.M
	t = ep
a6:
	cm = 450
	if t == 0 {
		u = aw
		p = n
		v = o
		w = cm
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	cp = 0
	cq = Fn4240(m, n, t)
	a = m.M
	if cp <= cq {
		goto a7
	}
	u = t
	p = n
	v = cp
	w = cm
	goto c
a4:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a8
	}
	ek = m.G11
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, ci, el)
	a = m.M
	if em == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cj = Fn4133(m, ax)
	a = m.M
	if cj == 0 {
		goto H
	}
	o = cj
	goto X
a5:
	eq = m.Env.PyObject_GetAttr(m, o, ck)
	a = m.M
	t = eq
	goto a6
a7:
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto Z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if cq == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
a9:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, es, b+72, int32(-2147483647), cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if ac == 0 {
		e = 451
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto b
	}
	ad = ac
	goto m
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eZ = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 75406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 24710
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, ac+98279, b)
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
	Fn5999(m, cO+75397, 46, cO+864)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 75406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 24710
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, au+98279, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[141])))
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
	Fn5992(m, D)
	a = m.M
	Fn5992(m, F)
	a = m.M
	Fn5992(m, E)
	a = m.M
	cv = m.G1
	Fn5999(m, cv+75397, G, cv+864)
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
	cW = Fn6039(m, l3, a7, b+64, b+80, l2, ab, cV+75406)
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
	cR = Fn6039(m, l3, a7, b+64, b+80, l2, ab, cQ+75406)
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
	c7 = Fn6040(m, aI, j)
	a = m.M
	l = c7
	goto y
aC:
	d = Fn6041(m, w, n)
	a = m.M
	if d != 0 {
		goto aD
	}
	a1 = n
	a2 = 0
	a3 = w
	goto z
ap:
	w = Fn6041(m, aJ, l)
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
	aK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[142])))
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
	df = Fn6040(m, aK, i)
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
	aL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[143])))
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
	dn = Fn6040(m, aL, j)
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
	aN = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[144])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[145])))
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
	N = Fn6042(m, aJ, o)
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
	dv = Fn6040(m, aM, i)
	a = m.M
	p = dv
	goto K
aS:
	e = Fn6042(m, N, p)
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
	dD = Fn6040(m, aN, j)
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
	O = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[146])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[146])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[146])))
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
	P = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[147])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[147])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[147])))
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
	x = Fn6042(m, aJ, q)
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
	aO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[148])))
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
	dL = Fn6040(m, aO, i)
	a = m.M
	r = dL
	goto aa
a9:
	f = Fn6041(m, x, r)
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[146])))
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
	dU = Fn6050(m, dT)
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
	dS = Fn6049(m, d, O)
	a = m.M
	aP = dS
	goto ab
bc:
	if aP == 0 {
		R = d
		goto i
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[146])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[146])))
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
	d6 = Fn6050(m, d5)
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
	d4 = Fn6049(m, e, y)
	a = m.M
	aQ = d4
	goto ac
bf:
	if aQ == 0 {
		T = e
		goto j
	}
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[146])))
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
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[146])))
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
	ei = Fn6050(m, eh)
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
	eg = Fn6049(m, f, z)
	a = m.M
	aR = eg
	goto ad
bh:
	if aR == 0 {
		c = f
		goto c
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[146])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[147])))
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
	et = Fn6050(m, es)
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
	er = Fn6051(m, h, P)
	a = m.M
	aS = er
	goto ae
bk:
	if aS == 0 {
		V = h
		goto k
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[147])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[147])))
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
	eF = Fn6050(m, eE)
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
	eD = Fn6051(m, g, A)
	a = m.M
	aT = eD
	goto af
bn:
	if aT == 0 {
		X = g
		goto l
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[147])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[147])))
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
	eR = Fn6050(m, eQ)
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
	eP = Fn6051(m, c, C)
	a = m.M
	aU = eP
	goto ag
bp:
	if aU == 0 {
		k = c
		goto d
	}
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[147])))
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
func Fn7109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6828(m, l0)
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
	Fn7084(m, 0)
	a = m.M
	c9 = m.G1
	Fn6817(m, c9+33568, d, c9+2180)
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
	cO = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[149])))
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
	cU = Fn7094(m, l0, F, b+44)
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
	Fn6845(m, eg, eh, ei, ej)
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
	Fn6772(m, v)
	a = m.M
	aK = 0
	Fn6772(m, aK)
	a = m.M
	Fn6772(m, aK)
	a = m.M
	cf = m.G1
	Fn6817(m, cf+33477, 146, cf+2180)
	a = m.M
	Fn7085(m, l1, b+36, b+40, b+32)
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
	R = Fn6854(m, i, Q, 0)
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
	ck = Fn7094(m, l0, R, b+44)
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
	b3 = Fn7094(m, l0, D, b+44)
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
	dU = m.Env.Py_EnterRecursiveCall(m, dT+15237)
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
	m.Env.PyErr_SetString(m, dY, dW+46857)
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
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[149])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx + 74698
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, bx+63452, b+16)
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
	m.Env.PyErr_SetString(m, dh, df+64609)
	a = m.M
	d = aP
	goto a
aB:
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if t == 0 {
		aQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 55428
		dj = m.G15
		dk = *(*int32)(unsafe.Add(a, uint32(dj)))
		dl = m.Env.PyErr_Format(m, dk, aQ+63452, b)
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[150])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[151])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[152])))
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
	H = Fn6815(m, N, bb, bc)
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
	bj = Fn7094(m, l0, H, b+44)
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
	dH = m.Env.Py_EnterRecursiveCall(m, dG+15237)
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
	bE = Fn7094(m, l0, O, b+44)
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
	m.Env.PyErr_SetString(m, dL, dJ+46857)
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
	eo = m.Env.Py_EnterRecursiveCall(m, en+15237)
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
	m.Env.PyErr_SetString(m, es, eq+46857)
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
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, d9, b, ea, a9, ba, bB, bb, eb, ec, aG, aH, ed, ee, ef, eg int32
	var aa, bC, bD, aI, bE, d, eh, bF, ei, bG, ej, aJ, ek, el, em, bH int32
	var en, c, eo, bI, ep, bJ, eq, er, o, bK, es, bc, et, ab, bL, bM int32
	var eu, ev, ew, bN, i, ex, bO, ey, bP, ez, eA, G, H, eB, eC, bd int32
	var be, bQ, bR, bS, bT, ac, I, bU, bV, bW, f, bX, bY, bZ, b0, b1 int32
	var b2, bf, b3, eD, bg, eE, ad, b4, b5, eF, eG, eH, b6, b7, h, eI int32
	var b8, eJ, b9, eK, eL, k, aK, eM, ca, eN, cb, eO, eP, p, cc, cd int32
	var eQ, ce, eR, cf, eS, eT, s, bh, eU, eV, bi, bj, cg, ch, ci, cj int32
	var t, J, ck, cl, eW, u, cm, g, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, ae, cz, cA, cB, cC, cD, cE, cF, eX, bk, eY, af int32
	var cG, cH, eZ, e0, e1, cI, e, cJ, e2, bl, e3, ag, cK, cL, e4, e5 int32
	var e6, cM, j, e7, cN, e8, cO, e9, fa, K, cP, fb, fc, bm, bn, cQ int32
	var cR, cS, cT, ah, L, cU, cV, cW, l, cX, cY, cZ, c0, c1, c2, fd int32
	var c3, fe, c4, ff, fg, n, fh, c5, fi, c6, fj, fk, q, bo, c7, bp int32
	var fl, fm, N, c8, c9, fn, fo, bq, br, da, db, dc, dd, v, de, O int32
	var df, fp, w, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, P, dw, dx, dy, dz, dA, dB, bs, bt, bu, bv, bw, bx int32
	var by, bz, dC, dD, dE, dF, dG, dH, dI, x, y, z, A, B, C, D int32
	var E, dJ, dK, ai, aj, ak, al, am, an, ao, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, dL, dM, ap, aq, ar, as, at, au, av, aT, aU, aV, aW, aX int32
	var aY, aZ, dN, dO, aw, F, ax, ay, az, aA, dP, dQ, a0, a1, a2, a3 int32
	var a4, dR, dS, aB, aC, aD, aE, Q, R, S, T, dT, dU, a5, a6, a7 int32
	var dV, dW, dX, U, V, W, dY, X, Y, Z, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, r, a8, d7, d8, aF int32
	var fq int64
	_, _ = ef, em
	bA = 0
	d9 = m.G0
	b = d9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	ea = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fq
	if l3 == bA {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 <= -1 {
		goto a
	}
	if a9 == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 87610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 98896
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, aJ+98279, b)
	a = m.M
a:
	bH = m.G1
	Fn7465(m, bH+87556, 1074, bH+1473)
	a = m.M
	aF = 0
c:
	m.G0 = b + 96
	return aF
w:
	if c == 0 {
		goto af
	}
	eo = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[155])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bJ == 0 {
		goto ag
	}
	eq = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	o = eq
ah:
	if o != 0 {
		goto ai
	}
	dW = 1076
aj:
	dX = 0
	U = dW
	V = dX
	W = dX
b:
	dY = m.G1
	Fn7465(m, dY+87556, U, dY+1473)
	a = m.M
	X = 0
	Y = V
	Z = W
x:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if o == 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto k
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if Z == 0 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d3 {
		goto l
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d4
	if d4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if Y == 0 {
		r = X
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		r = X
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d6
	if d6 != 0 {
		r = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	r = X
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a8 == 0 {
		aF = r
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d7 {
		aF = r
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d8
	if d8 != 0 {
		aF = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aF = r
	goto c
ak:
	en = m.Env.PyObject_GetAttr(m, d, bF)
	a = m.M
	c = en
	goto w
m:
	eh = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[154])))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bG == 0 {
		goto ak
	}
	ej = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, d, bF)
	a = m.M
	c = ej
	goto w
u:
	if l2 != 1 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	d = aI
	goto m
v:
	bb = 0
	eb = m.G1
	ec = Fn7598(m, l3, l1+l2<<2, b+64, bb, b+60, l2, a9, eb+87610, bb)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ec < bb {
		aa = aG
		goto am
	}
	if l2 != 0 {
		d = aG
		goto m
	}
	if aG != 0 {
		d = aG
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 87610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 98896
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, aH+98279, b+32)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = eg
am:
	if aa == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
ad:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	goto v
z:
	dW = 1077
	goto aj
e:
	dV = m.G1
	Fn7465(m, dV+87556, a5, dV+1473)
	a = m.M
	X = 0
	Y = a6
	Z = a7
	goto x
f:
	dT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dT {
		a5 = Q
		a6 = S
		a7 = T
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dU
	if dU != 0 {
		a5 = Q
		a6 = S
		a7 = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	a5 = Q
	a6 = S
	a7 = T
	goto e
g:
	if aC == 0 {
		a5 = aB
		a6 = aD
		a7 = aE
		goto e
	}
	Q = aB
	R = aC
	S = aD
	T = aE
	goto f
A:
	dR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dR {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		goto g
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dS
	if dS != 0 {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		goto g
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aB = a0
	aC = a2
	aD = a3
	aE = a4
	goto g
h:
	if F == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if ax == 0 {
		aB = aw
		aC = ay
		aD = az
		aE = aA
		goto g
	}
	a0 = aw
	a1 = ax
	a2 = ay
	a3 = az
	a4 = aA
	goto A
B:
	dN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dN {
		aw = aT
		F = aV
		ax = aW
		ay = aX
		az = aY
		aA = aZ
		goto h
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO
	if dO != 0 {
		aw = aT
		F = aV
		ax = aW
		ay = aX
		az = aY
		aA = aZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aw = aT
	F = aV
	ax = aW
	ay = aX
	az = aY
	aA = aZ
	goto h
i:
	if aq == 0 {
		aw = ap
		F = ar
		ax = as
		ay = at
		az = au
		aA = av
		goto h
	}
	aT = ap
	aU = aq
	aV = ar
	aW = as
	aX = at
	aY = au
	aZ = av
	goto B
C:
	dL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dL {
		ap = aL
		aq = aN
		ar = aO
		as = aP
		at = aQ
		au = aR
		av = aS
		goto i
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dM
	if dM != 0 {
		ap = aL
		aq = aN
		ar = aO
		as = aP
		at = aQ
		au = aR
		av = aS
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ap = aL
	aq = aN
	ar = aO
	as = aP
	at = aQ
	au = aR
	av = aS
	goto i
o:
	eI = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[160])))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b9 == 0 {
		goto ao
	}
	eK = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	k = eK
ap:
	if k != 0 {
		goto aq
	}
	aK = 0
	aT = 1078
	aU = h
	aV = aK
	aW = aK
	aX = aK
	aY = aK
	aZ = f
	goto B
af:
	b7 = m.G1
	Fn7465(m, b7+87556, 1075, b7+1473)
	a = m.M
	r = 0
	goto d
ag:
	er = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	o = er
	goto ah
ai:
	bK = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[156])))
	bc = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[157])))
	et = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, es, bc, et)
	a = m.M
	if ab == 0 {
		goto ar
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bL {
		i = ab
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bL + 1
	i = ab
D:
	ex = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[158])))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bP == 0 {
		goto as
	}
	ez = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	G = ez
at:
	if G != 0 {
		goto au
	}
	H = 0
	aL = 1077
	aM = i
	aN = H
	aO = H
	aP = H
	aQ = H
	aR = H
	aS = H
	goto C
ar:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto av
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bM, ev)
	a = m.M
	if ew == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bN = Fn7466(m, bc)
	a = m.M
	if bN == 0 {
		goto z
	}
	i = bN
	goto D
as:
	eA = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	G = eA
	goto at
au:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eC = m.G43
	if eB == eC {
		goto aw
	}
	ac = i
	I = 0
	bU = -2147483646
	bV = b + 68
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bW = 0
	f = Fn7449(m, ac, bV, bU, bW)
	a = m.M
	if I == bW {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto p
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bZ {
		goto E
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	if b0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b1 {
		goto F
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b2
	if b2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	bf = 0
	if f != 0 {
		goto ay
	}
	U = 1077
	V = bf
	W = 0
	goto b
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bQ + 1
az:
	bR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bR + 1
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	ac = bd
	I = be
	bU = 3
	bV = b + 64
	goto ax
ay:
	b3 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[156])))
	bg = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[159])))
	eE = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eD, bg, eE)
	a = m.M
	if ad == 0 {
		goto aB
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		h = ad
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b4 + 1
	h = ad
	goto o
aB:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto H
	}
	eF = m.G11
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, b5, eG)
	a = m.M
	if eH != 0 {
		goto aC
	}
	U = 1078
	V = bf
	W = f
	goto b
H:
	b6 = Fn7466(m, bg)
	a = m.M
	if b6 != 0 {
		h = b6
		goto o
	}
	U = 1078
	V = bf
	W = f
	goto b
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ao:
	eL = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	k = eL
	goto ap
aq:
	eM = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[161])))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cb == 0 {
		goto aD
	}
	eO = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	p = eO
aE:
	cc = 0
	if p != 0 {
		goto aF
	}
	cd = 0
	dC = 1079
	dD = cd
	dE = k
	dF = h
	dG = cd
	dH = cc
aG:
	dI = 0
	x = dC
	y = dD
	z = dE
	A = dF
	B = dI
	C = dI
	D = dG
	E = dH
j:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		ai = x
		aj = y
		ak = A
		al = B
		am = C
		an = D
		ao = E
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dK
	if dK != 0 {
		ai = x
		aj = y
		ak = A
		al = B
		am = C
		an = D
		ao = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ai = x
	aj = y
	ak = A
	al = B
	am = C
	an = D
	ao = E
q:
	if aj == 0 {
		ap = ai
		aq = ak
		ar = al
		as = am
		at = an
		au = ao
		av = f
		goto i
	}
	aL = ai
	aM = aj
	aN = ak
	aO = al
	aP = am
	aQ = an
	aR = ao
	aS = f
	goto C
aD:
	eP = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	p = eP
	goto aE
aF:
	eQ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[162])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cf == 0 {
		goto aH
	}
	eS = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	s = eS
aI:
	if s != 0 {
		goto aJ
	}
	bh = 0
	x = 1080
	y = bh
	z = k
	A = h
	B = p
	C = bh
	D = bh
	E = cc
	goto j
aH:
	eT = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	s = eT
	goto aI
aJ:
	eU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eV = m.G43
	if eU == eV {
		goto aK
	}
	t = 0
	J = h
	ck = b + 64 | 4
	cl = -2147483648
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	eW = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[163])))
	if u == 0 {
		cz = t
		cA = k
		cB = J
		cC = p
		cD = s
		goto aM
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cm + 1
aN:
	g = m.Env.PyObject_Vectorcall(m, J, ck, cl, u)
	a = m.M
	if t == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto I
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		goto J
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cx {
		goto M
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if g != 0 {
		goto aO
	}
	ae = 0
	cz = ae
	cA = ae
	cB = ae
	cC = ae
	cD = ae
aM:
	cE = 0
	bs = 1078
	bt = cz
	bu = cA
	bv = cB
	bw = cC
	bx = cD
	by = cE
	bz = cE
aP:
	if bu == 0 {
		ai = bs
		aj = bt
		ak = bv
		al = bw
		am = bx
		an = by
		ao = bz
		goto q
	}
	x = bs
	y = bt
	z = bu
	A = bv
	B = bw
	C = bx
	D = by
	E = bz
	goto j
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cg + 1
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ch {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ch + 1
aR:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	t = bj
	J = bi
	ck = b + 64
	cl = 1
	goto aL
aO:
	cF = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[156])))
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[164])))
	eY = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eX, bk, eY)
	a = m.M
	if af == 0 {
		goto aS
	}
	cG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cG {
		e = af
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cG + 1
	e = af
O:
	cJ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[156])))
	bl = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[165])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bl, e3)
	a = m.M
	if ag == 0 {
		goto aT
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		j = ag
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK + 1
	j = ag
P:
	e7 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[166])))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cO == 0 {
		goto aU
	}
	e9 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, d, cN)
	a = m.M
	K = e9
aV:
	if K != 0 {
		goto aW
	}
	cP = 0
	dC = 1082
	dD = cP
	dE = j
	dF = cP
	dG = e
	dH = g
	goto aG
aS:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto Q
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cH, e0)
	a = m.M
	if e1 != 0 {
		goto aX
	}
	U = 1082
	V = g
	W = f
	goto b
Q:
	cI = Fn7466(m, bk)
	a = m.M
	if cI != 0 {
		e = cI
		goto O
	}
	U = 1082
	V = g
	W = f
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aT:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto R
	}
	e4 = m.G11
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cL, e5)
	a = m.M
	if e6 != 0 {
		goto aY
	}
	Q = 1082
	R = e
	S = g
	T = f
	goto f
R:
	cM = Fn7466(m, bl)
	a = m.M
	if cM != 0 {
		j = cM
		goto P
	}
	Q = 1082
	R = e
	S = g
	T = f
	goto f
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aU:
	fa = m.Env.PyObject_GetAttr(m, d, cN)
	a = m.M
	K = fa
	goto aV
aW:
	fb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fc = m.G43
	if fb == fc {
		goto aZ
	}
	ah = j
	L = 0
	cU = -2147483646
	cV = b + 68
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	cW = 0
	l = Fn7449(m, ah, cV, cU, cW)
	a = m.M
	if L == cW {
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto s
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	cZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cZ {
		goto S
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c0
	if c0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c1 {
		goto T
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2
	if c2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
T:
	if l != 0 {
		goto a1
	}
	Q = 1082
	R = e
	S = g
	T = f
	goto f
aZ:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cQ + 1
a2:
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cR {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cR + 1
a3:
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cS {
		goto U
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cT
	if cT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	ah = bm
	L = bn
	cU = 3
	cV = b + 64
	goto a0
a1:
	fd = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[167])))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if c4 == 0 {
		goto a4
	}
	ff = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	n = ff
a5:
	if n != 0 {
		goto a6
	}
	a0 = 1083
	a1 = l
	a2 = e
	a3 = g
	a4 = f
	goto A
a4:
	fg = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	n = fg
	goto a5
a6:
	fh = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[168])))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if c6 == 0 {
		goto a7
	}
	fj = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	q = fj
a8:
	if q != 0 {
		goto a9
	}
	bo = 0
	x = 1084
	y = bo
	z = n
	A = bo
	B = bo
	C = l
	D = e
	E = g
	goto j
a7:
	fk = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	q = fk
	goto a8
a9:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c7 + 1
ba:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, fm, b+64, int32(-2147483647), bp)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto V
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if N == 0 {
		x = 1085
		y = q
		z = n
		A = bp
		B = 0
		C = l
		D = e
		E = g
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = m.G43
	if fn == fo {
		goto bb
	}
	v = 0
	de = b + 64 | 4
	O = e
	df = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	fp = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[170])))
	if w == 0 {
		dw = q
		dx = n
		dy = v
		dz = N
		dA = l
		dB = O
		goto bd
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dg + 1
be:
	dh = m.Env.PyObject_Vectorcall(m, O, de, df, w)
	a = m.M
	if v == 0 {
		goto t
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto t
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dk {
		goto W
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dl
	if dl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dm {
		goto X
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dn
	if dn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dq {
		goto Z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dr
	if dr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto aa
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	du = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < du {
		goto ab
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dv
	if dv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	if dh != 0 {
		X = dh
		Y = g
		Z = f
		goto x
	}
	P = 0
	dw = P
	dx = P
	dy = P
	dz = P
	dA = P
	dB = P
bd:
	bs = 1082
	bt = dw
	bu = dx
	bv = dy
	bw = dz
	bx = dA
	by = dB
	bz = g
	goto aP
bb:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	da = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < da {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = da + 1
bf:
	db = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < db {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = db + 1
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto ac
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	v = br
	de = b + 64
	O = bq
	df = 2
	goto bc
}
func Fn8896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, dt, b, h, a3, a4, k, a5, a6, a7, du, aI, aJ, a8, aK, a9 int32
	var ba, bb, dv, dw, bc, aL, aM, bd, dx, be, bf, aN, T, U, dy, dz int32
	var dA, dB, bg, aO, bh, aP, bi, an, dC, dD, dE, d, bj, e, bk, dF int32
	var dG, s, bl, bm, dH, bn, dI, bo, dJ, dK, D, bp, bq, br, bs, dL int32
	var bt, dM, bu, dN, dO, l, bv, bw, bx, by, dP, dQ, dR, dS, g, bz int32
	var bA, E, bB, n, bC, bD, t, bE, bF, bG, dT, bH, dU, dV, bI, bJ int32
	var Y, dW, bK, ao, bL, bM, bN, bO, aQ, bP, bQ, bR, aR, dX, dY, c int32
	var bS, bT, dZ, bU, d0, bV, d1, d2, F, bW, bX, bY, d3, ap, d4, aq int32
	var d5, d6, o, bZ, b0, b1, b2, d7, d8, d9, ea, f, b3, b4, Z, aa int32
	var G, b5, b6, j, b7, b8, p, eb, b9, ec, ed, ca, cb, cc, ee, cd int32
	var ce, cf, cg, ch, ci, ef, eg, eh, cj, ar, ck, cl, cm, cn, co, cp int32
	var ei, ej, H, aS, ek, el, cq, cr, cs, em, ct, en, cu, eo, ep, u int32
	var cv, eq, er, ab, es, et, eu, ev, ac, ew, ex, cw, cx, ey, ez, eA int32
	var eB, eC, i, cy, cz, I, cA, w, cB, cC, J, eD, cD, aT, eE, eF int32
	var cE, eG, eH, eI, eJ, cF, as, cG, cH, cI, cJ, cK, cL, cM, at, eK int32
	var eL, ad, cN, cO, x, au, av, cP, cQ, aw, cR, cS, ae, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, cT, cU, cV, cW, cX, v, y, z, A, B int32
	var C, cY, cZ, K, L, N, O, P, c0, c1, af, ag, ah, ai, ax, ay int32
	var az, aA, c2, c3, aj, ak, al, V, W, X, c4, c5, aB, aC, c6, q int32
	var r, c7, c8, c9, da, Q, aD, db, dc, aE, dd, de, df, dg, dh, di int32
	var dj, am, aF, eM, eN, eO, aG, dk, dl, aH, dm, dn, do, dp, dq, dr int32
	var ds, R int32
	var eP int64
	_, _ = dE, eO
	S = 0
	dt = m.G0
	b = dt - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == S {
		R = S
		goto c
	}
	a3 = 2
	if a3 < l2 {
		goto ai
	}
	a4 = a3
aj:
	k = m.Env.PyTuple_FromArray(m, l1+8, a4+-2)
	a = m.M
	if k != 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		R = S
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 == 0 {
		dj = S
		goto x
	}
	R = S
c:
	m.G0 = b + 96
	return R
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ds = m.G1
	Fn8843(m, ds+10513, 17, ds+1735)
	a = m.M
	R = S
	goto c
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dk {
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dl
	if dl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 10549
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 24710
	eM = m.G10
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aF+98279, b+48)
	a = m.M
	goto r
al:
	am = U + 2
	goto f
am:
	am = U + 3
	goto f
x:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	R = dj
	goto c
ak:
	a7 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = du
	eP = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	if l3 == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto r
	}
	if aI == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a8 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a8 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
an:
	ba = 2
	if l2 < ba {
		goto ar
	}
	bb = ba
as:
	dv = m.G1
	dw = Fn8889(m, l3, l1+l2<<2, b+72, h, b+88, bb, aI, dv+10549, 1)
	a = m.M
	if dw < 0 {
		goto r
	}
	if 1 < l2 {
		goto j
	}
	bc = (2 - l2) & 3
	if bc == 0 {
		aN = l2
		goto at
	}
	aL = b + 88 + l2<<2
	aM = l2
	bd = bc
au:
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dx == 0 {
		am = aM
		goto f
	}
	be = aM + 1
	bf = bd + -1
	if bf != 0 {
		aL = aL + 4
		aM = be
		bd = bf
		goto au
	}
	aN = be
at:
	if uint32(l2+1) < 3 {
		goto j
	}
	T = b + 88 + aN<<2
	U = aN
av:
	dy = *(*int32)(unsafe.Add(a, uint32(T)))
	if dy == 0 {
		am = U
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if dz != 0 {
		goto aw
	}
	am = U + 1
	goto f
ai:
	a4 = l2
	goto aj
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
ax:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	s = m.Env.PyObject_VectorcallMethod(m, dG, b+72, int32(-2147483647), bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if s == 0 {
		goto ay
	}
	dH = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[174])))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bo == 0 {
		goto az
	}
	dJ = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	D = dJ
aA:
	if D != 0 {
		goto aB
	}
	au = 19
	av = 0
s:
	cP = m.G1
	Fn8843(m, cP+10513, au, cP+1735)
	a = m.M
	q = 0
	r = av
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if r == 0 {
		Q = q
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		Q = q
		goto k
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		Q = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	Q = q
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aD == 0 {
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < db {
		goto t
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dc
	if dc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == 0 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dd {
		goto u
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = de
	if de != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		R = Q
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		R = Q
		goto c
	}
	dj = Q
	goto x
A:
	if l2 < 2 {
		goto aC
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	goto j
ar:
	bb = l2
	goto as
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if dA == 0 {
		goto al
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if dB == 0 {
		goto am
	}
	bg = U + 4
	if bg != 2 {
		T = T + 16
		U = bg
		goto av
	}
	goto j
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 10549
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 24710
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, an+98279, b)
	a = m.M
	goto e
l:
	c6 = m.G1
	Fn8843(m, c6+10513, aB, c6+1735)
	a = m.M
	q = 0
	r = aC
	goto d
m:
	c4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c4 {
		aB = V
		aC = X
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c5
	if c5 != 0 {
		aB = V
		aC = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aB = V
	aC = X
	goto l
n:
	if ak == 0 {
		aB = aj
		aC = al
		goto l
	}
	V = aj
	W = ak
	X = al
	goto m
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c2 {
		aj = ax
		ak = ay
		al = az
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c3
	if c3 != 0 {
		aj = ax
		ak = ay
		al = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aj = ax
	ak = ay
	al = az
	goto n
o:
	if ai == 0 {
		aj = af
		ak = ag
		al = ah
		goto n
	}
	ax = af
	ay = ag
	az = ah
	aA = ai
	goto E
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		af = K
		ag = N
		ah = O
		ai = P
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c1
	if c1 != 0 {
		af = K
		ag = N
		ah = O
		ai = P
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	af = K
	ag = N
	ah = O
	ai = P
	goto o
b:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if z == 0 {
		af = y
		ag = A
		ah = B
		ai = C
		goto o
	}
	K = y
	L = z
	N = A
	O = B
	P = C
	goto g
G:
	cX = 0
	v = cT
	y = cU
	z = cV
	A = cX
	B = cX
	C = cW
	goto b
v:
	cT = a0
	cU = a1
	cV = a2
	cW = 0
	goto G
H:
	cT = t
	cU = 20
	cV = g
	cW = n
	goto G
w:
	v = aU
	y = aV
	z = aW
	A = aX
	B = aZ
	C = aY
	goto b
h:
	q = ae
	r = c
	goto d
I:
	K = cR
	L = cS
	N = 0
	O = c
	P = aS
	goto g
p:
	K = aw
	L = J
	N = i
	O = c
	P = w
	goto g
ay:
	cQ = m.G1
	Fn8843(m, cQ+10513, 18, cQ+1735)
	a = m.M
	Q = 0
	goto k
az:
	dK = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	D = dK
	goto aA
aB:
	bp = 0
	bq = m.Env.PySequence_Contains(m, D, s)
	a = m.M
	if !(bp <= bq) {
		a0 = D
		a1 = 19
		a2 = bp
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if bq != 1 {
		goto aF
	}
	dL = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[174])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bu == 0 {
		goto aG
	}
	dN = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, e, bt)
	a = m.M
	l = dN
aH:
	if l != 0 {
		goto aI
	}
	au = 20
	av = 0
	goto s
a:
	au = x
	av = c
	goto s
aJ:
	if aq == 0 {
		goto aK
	}
	ei = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	H = ei
aL:
	if H != 0 {
		goto aM
	}
	x = 24
	goto a
K:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto M
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		ae = ar
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		ae = ar
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ae = ar
	goto h
aN:
	cj = m.Env.PyObject_Call(m, f, j, p)
	a = m.M
	if cj == 0 {
		aU = f
		aV = Z
		aW = aa
		aX = p
		aY = j
		aZ = c
		goto w
	}
	ar = cj
	goto K
N:
	ef = m.G1
	eg = m.G12
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+46857)
	a = m.M
	aU = cd
	aV = ce
	aW = cf
	aX = cg
	aY = ch
	aZ = ci
	goto w
aF:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
aO:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dY, b+72, int32(-2147483647), aR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if c != 0 {
		goto aP
	}
	au = 21
	av = aR
	goto s
aG:
	dO = m.Env.PyObject_GetAttr(m, e, bt)
	a = m.M
	l = dO
	goto aH
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	if bx == 0 {
		goto P
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto P
	}
	dP = m.T0[by].(func(*base.Module, int32, int32) int32)(m, l, s)
	a = m.M
	g = dP
Q:
	if g != 0 {
		goto aQ
	}
	a0 = l
	a1 = 20
	a2 = 0
	goto v
P:
	if bw == 0 {
		goto aR
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if dQ != 0 {
		dR = Fn8897(m, l, s)
		a = m.M
		g = dR
		goto Q
	}
aR:
	dS = Fn8898(m, l, s)
	a = m.M
	g = dS
	goto Q
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	E = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto aS
	}
	bE = 20
	bF = 0
aT:
	bG = 0
	K = bE
	L = g
	N = bG
	O = bG
	P = bF
	goto g
aU:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dT)+64))
	if bH == 0 {
		goto aV
	}
	dU = m.G1
	dV = m.Env.Py_EnterRecursiveCall(m, dU+15237)
	a = m.M
	if dV != 0 {
		goto H
	}
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, g, n, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bI != 0 {
		ao = bI
		goto S
	}
	bJ = 20
	Y = 0
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == Y {
		cd = t
		ce = bJ
		cf = g
		cg = Y
		ch = n
		ci = Y
		goto N
	}
	v = t
	y = bJ
	z = g
	A = Y
	B = Y
	C = n
	goto b
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = d
	n = m.Env.PyNumber_Add(m, E, k)
	a = m.M
	if n == 0 {
		a0 = E
		a1 = 20
		a2 = g
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	t = m.Env.PyDict_Copy(m, h)
	a = m.M
	if t != 0 {
		goto aU
	}
	bE = 20
	bF = n
	goto aT
S:
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	aQ = 0
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bP {
		q = ao
		r = aQ
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bQ
	if bQ != 0 {
		q = ao
		r = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	q = ao
	r = aQ
	goto d
aV:
	bK = m.Env.PyObject_Call(m, g, n, t)
	a = m.M
	if bK == 0 {
		goto H
	}
	ao = bK
	goto S
aP:
	dZ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[174])))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bV == 0 {
		goto aX
	}
	d1 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, e, bU)
	a = m.M
	F = d1
aY:
	if F != 0 {
		goto aZ
	}
	x = 22
	goto a
aX:
	d2 = m.Env.PyObject_GetAttr(m, e, bU)
	a = m.M
	F = d2
	goto aY
aZ:
	bW = m.Env.PySequence_Contains(m, F, c)
	a = m.M
	if !(0 <= bW) {
		V = 22
		W = F
		X = c
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	d3 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[174])))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bW != 1 {
		goto aJ
	}
	if aq == 0 {
		goto a0
	}
	d5 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	o = d5
a1:
	if o != 0 {
		goto a2
	}
	x = 23
	goto a
a0:
	d6 = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	o = d6
	goto a1
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	if b1 == 0 {
		goto X
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if b2 == 0 {
		goto X
	}
	d7 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	f = d7
Y:
	if f != 0 {
		goto a3
	}
	V = 23
	W = o
	X = c
	goto m
X:
	if b0 == 0 {
		goto a4
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if d8 != 0 {
		d9 = Fn8897(m, o, c)
		a = m.M
		f = d9
		goto Y
	}
a4:
	ea = Fn8898(m, o, c)
	a = m.M
	f = ea
	goto Y
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	Z = 23
	aa = 0
	G = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if G == 0 {
		b5 = 0
		v = f
		y = Z
		z = aa
		A = b5
		B = c
		C = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = d
	j = m.Env.PyNumber_Add(m, G, k)
	a = m.M
	if j == 0 {
		v = f
		y = Z
		z = aa
		A = G
		B = c
		C = 0
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto aa
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	p = m.Env.PyDict_Copy(m, h)
	a = m.M
	if p == 0 {
		v = f
		y = Z
		z = aa
		A = 0
		B = c
		C = j
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eb)+64))
	if b9 == 0 {
		goto aN
	}
	ec = m.G1
	ed = m.Env.Py_EnterRecursiveCall(m, ec+15237)
	a = m.M
	if ed != 0 {
		aU = f
		aV = Z
		aW = aa
		aX = p
		aY = j
		aZ = c
		goto w
	}
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, f, j, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ca != 0 {
		ar = ca
		goto K
	}
	cb = 23
	cc = 0
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		v = f
		y = cb
		z = cc
		A = p
		B = c
		C = j
		goto b
	}
	cd = f
	ce = cb
	cf = cc
	cg = p
	ch = j
	ci = c
	goto N
aK:
	ej = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	H = ej
	goto aL
aM:
	aS = 0
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[176])))
	cq = m.Env.PySequence_Contains(m, H, el)
	a = m.M
	if !(aS <= cq) {
		cR = 24
		cS = H
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	if cq != 1 {
		goto a6
	}
	em = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[174])))
	en = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cu == 0 {
		goto a7
	}
	eo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	u = eo
a8:
	if u != 0 {
		goto a9
	}
	x = 25
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	at = 26
	eK = m.G54
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ad = Fn8842(m, eL, b+76, -2147483647)
	a = m.M
	if ad == cM {
		x = at
		goto a
	}
	Fn8899(m, ad, 0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		x = at
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		x = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	x = at
	goto a
a7:
	ep = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	u = ep
	goto a8
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eq = m.G9
	er = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[176])))
	if cv == eq {
		goto ba
	}
	es = m.G28
	if cv != es {
		goto bb
	}
ba:
	et = m.Env.PyDict_GetItemRef(m, u, ab, b+72)
	a = m.M
	if et != 0 {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+87)))
	if ev&4 == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if ac == 0 {
		goto i
	}
	ew = m.G54
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetObject(m, ex, ac)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = ey
ac:
	if i != 0 {
		goto bd
	}
	cR = 25
	cS = u
	goto I
bb:
	eC = m.Env.PyObject_GetItem(m, u, ab)
	a = m.M
	i = eC
	goto ac
i:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = eB
	goto ac
bc:
	ez = m.G54
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetObject(m, eA, ab)
	a = m.M
	goto i
bd:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	I = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if I == 0 {
		V = 25
		W = i
		X = c
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = d
	w = m.Env.PyNumber_Add(m, I, k)
	a = m.M
	if w == 0 {
		K = 25
		L = I
		N = i
		O = c
		P = aS
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		goto ae
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	J = m.Env.PyDict_Copy(m, h)
	a = m.M
	if J == 0 {
		ax = 25
		ay = i
		az = c
		aA = w
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if cD == 0 {
		goto bf
	}
	aT = 25
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+15237)
	a = m.M
	if eF != 0 {
		aw = aT
		goto p
	}
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, i, w, J)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE != 0 {
		as = cE
		goto af
	}
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		aw = aT
		goto p
	}
	eH = m.G1
	eI = m.G12
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+46857)
	a = m.M
	aw = aT
	goto p
af:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	cK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cK {
		ae = as
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cL
	if cL != 0 {
		ae = as
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = as
	r = c
	goto d
bf:
	cF = m.Env.PyObject_Call(m, i, w, J)
	a = m.M
	if cF != 0 {
		as = cF
		goto af
	}
	aw = 25
	goto p
}
