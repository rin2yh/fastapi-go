//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p66"
	"unsafe"
)

func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dd, b, de, as, at, aX, au, df, dg, E, W, dh, di, dj, X int32
	var aY, o, Q, e, Y, dk, dl, dm, aZ, a0, av, dn, do, R, dp, aw int32
	var dq, a1, dr, ds, dt, du, i, ax, a2, a3, a4, a5, Z, a6, dv, dw int32
	var a7, a8, ay, a9, p, ba, dx, bb, dy, bc, dz, dA, g, aa, dB, bd int32
	var dC, dD, dE, be, dF, dG, bf, dH, dI, bg, bh, az, t, bi, bj, bk int32
	var dJ, dK, aA, aB, bl, bm, dL, u, J, ab, aC, bn, bo, bp, ac, bq int32
	var br, aD, j, k, bs, dM, dN, K, bt, bu, bv, v, bw, bx, dO, dP int32
	var dQ, dR, by, aE, aF, aG, bz, bA, bB, bC, bD, bE, bF, dS, dT, f int32
	var L, dU, dV, bG, bH, bI, dW, dX, q, bJ, aH, bK, bL, bM, ad, bN int32
	var dY, dZ, bO, bP, bQ, bR, r, bS, d0, bT, d1, bU, d2, d3, h, d4 int32
	var bV, d5, d6, d7, bW, d8, d9, bX, ea, eb, bY, bZ, aI, w, b0, b1 int32
	var ec, ed, aJ, aK, b2, b3, ee, x, N, ae, aL, b4, b5, b6, af, b7 int32
	var b8, aM, b9, l, n, ef, eg, O, ca, cb, cc, y, cd, ce, eh, ei int32
	var ej, ek, cf, aN, aO, aP, cg, ch, ci, cj, ck, cl, cm, z, cn, co int32
	var el, em, P, en, eo, cp, cq, cr, ep, eq, s, cs, aQ, ct, cu, cv int32
	var ag, cw, er, es, cx, cy, et, eu, cz, ev, ew, cA, aR, cB, cC, cD int32
	var ex, cE, ey, cF, ez, cG, eA, eB, A, S, eC, aS, eD, eE, cH, cI int32
	var eF, ah, ai, cJ, cK, F, cL, cM, cN, eG, cO, eH, cP, eI, eJ, B int32
	var T, eK, aT, eL, eM, cQ, cR, eN, aj, ak, cS, cT, G, U, cU, cV int32
	var c, d, al, cW, cX, C, D, am, cY, cZ, aU, c0, an, c1, c2, ao int32
	var c3, c4, c5, aV, ap, aq, c6, c7, H, I, c8, c9, ar, da, db, dc int32
	var V int32
	var eO int64
	_, _, _, _ = dj, dm, dE, d7
	aW = 0
	dd = m.G0
	b = dd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	de = m.G1
	eO = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eO
	if l3 == aW {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto c
	}
	if as == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 125401
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Y+124823, b+32)
	a = m.M
c:
	dc = m.G1
	Fn389(m, dc+106561, 4066, dc+2451)
	a = m.M
	V = 0
f:
	m.G0 = b + 128
	return V
g:
	if I == 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c8 {
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c9
	if c9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ar == 0 {
		V = H
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		V = H
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		V = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	V = H
	goto f
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		H = ap
		I = aq
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		H = ap
		I = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	H = ap
	I = aq
	goto g
B:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an == 0 {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	c5 = m.G1
	Fn389(m, c5+106561, c0, c5+2451)
	a = m.M
	aV = 0
	if e == aV {
		H = aV
		I = aU
		goto g
	}
	ap = aV
	aq = aU
	goto A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am == 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	aU = C
	c0 = D
	goto B
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	R = Fn400(m, do, b+100, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	if R != 0 {
		goto ak
	}
	aU = av
	c0 = 4072
	goto B
al:
	if E == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
n:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	e = m.Env.PyList_New(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if e != 0 {
		goto aj
	}
	C = Q
	D = 4068
	goto b
y:
	if l2 != 1 {
		goto ai
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	o = X
	goto n
z:
	au = 0
	df = m.G1
	dg = Fn526(m, l3, l1+l2<<2, b+96, au, b+92, l2, as, df+108023, au)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dg < au {
		goto al
	}
	if l2 != 0 {
		o = E
		goto n
	}
	if E != 0 {
		o = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W + 125401
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, W+124823, b+64)
	a = m.M
	goto c
ah:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	goto z
ak:
	dp = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[2])))
	dq = m.G5
	if aw == dq {
		goto ao
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	ds = m.G17
	if a1 == ds {
		goto C
	}
	if dr&268435456 == 0 {
		goto C
	}
ao:
	dt = m.Env.PyNumber_Remainder(m, aw, R)
	a = m.M
	i = dt
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	if i != 0 {
		goto aq
	}
	c = 0
	d = 4072
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if al == 0 {
		C = c
		D = d
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cW {
		C = c
		D = d
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cX
	if cX != 0 {
		C = c
		D = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	C = c
	D = d
	goto b
C:
	du = m.Env.PyUnicode_Format(m, aw, R)
	a = m.M
	i = du
	goto ap
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 <= Z {
		goto E
	}
	if Z <= a5>>1 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z + 1
	dv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dv+Z<<2))) = i
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	ay = 0
	a9 = m.Env.PyList_New(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	p = 4073
	if a9 == ay {
		c = ay
		d = p
		goto a
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	dx = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[3])))
	dy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bc == ba {
		goto at
	}
	dz = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, o, bb)
	a = m.M
	g = dz
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	aa = 0
	if g == aa {
		c = aa
		d = p
		goto a
	}
	dB = m.G5
	if g != dB {
		goto av
	}
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 25667
	dC = m.G4
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, bd+125044, b)
	a = m.M
	c = aa
	d = p
	goto a
E:
	dw = m.Env.PyList_Append(m, e, i)
	a = m.M
	if dw != -1 {
		goto as
	}
	c = a4
	d = 4069
	goto a
at:
	dA = m.Env.PyObject_GetAttr(m, o, bb)
	a = m.M
	g = dA
	goto au
av:
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dF = m.G9
	dG = m.G1
	if be == dF {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[4])))
	dH = m.G28
	if be != dH {
		goto ax
	}
aw:
	dI = m.Env.PyDict_Size(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dI
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		u = g
		J = 1
		goto d
	}
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg + bh
	u = g
	J = bh
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	if u == 0 {
		c = aa
		d = p
		goto a
	}
	ab = u
	aC = J
G:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	ac = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ac == bp {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	j = aD
	k = aD
	bs = ab
ay:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dN = Fn554(m, bs, dM, b+116, b+104, b+108, aC)
	a = m.M
	switch dN + 1 {
	case 0:
		aE = j
		aF = k
		goto I
	case 1:
		goto az
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == bv {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dO = m.G31
	if v == dO {
		goto J
	}
	dP = m.G30
	if v == dP {
		goto J
	}
	dQ = m.G5
	if v != dQ {
		goto aA
	}
J:
	dR = m.G31
	cN = base.B2i32(v == dR)
aB:
	if cN == 0 {
		goto aC
	}
	eG = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[5])))
	eH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cP == 0 {
		goto aD
	}
	eI = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, K, cO)
	a = m.M
	B = eI
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	if B == 0 {
		goto K
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eK = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if eK <= aT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aT + 1
	eL = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(eL+aT<<2))) = B
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
aC:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	j = v
	k = K
	bs = eN
	goto ay
ax:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	if bf == az {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	t = m.Env.PyObject_VectorcallMethod(m, bf, b+96, int32(-2147483647), int32(0))
	a = m.M
	if t != 0 {
		goto aH
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	c = bi
	d = p
	goto a
aG:
	dL = m.Env.PyObject_GetIter(m, g)
	a = m.M
	u = dL
	J = az
	goto d
aH:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dJ = m.G21
	if bk == dJ {
		ab = t
		aC = bj
		goto G
	}
	dK = m.G20
	if bk == dK {
		ab = t
		aC = bj
		goto G
	}
	aA = m.Env.PyObject_GetIter(m, t)
	a = m.M
	aB = 0
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		u = aA
		J = aB
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		u = aA
		J = aB
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = aA
	J = aB
	goto d
h:
	U = 0
	if G == U {
		c = U
		d = p
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cU {
		c = U
		d = p
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cV
	if cV != 0 {
		c = U
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = U
	d = p
	goto a
M:
	cS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cS {
		G = aj
		goto h
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT
	if cT != 0 {
		G = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	G = aj
	goto h
aI:
	aj = v
	ak = K
	goto M
az:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bz {
		goto N
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bA
	if bA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if k == bB {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[6])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	L = m.Env.PyUnicode_Join(m, dT, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	if L != 0 {
		goto aJ
	}
	c = f
	d = 4074
	goto a
I:
	if aF == 0 {
		G = aE
		goto h
	}
	aj = aE
	ak = aF
	goto M
aA:
	by = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= by {
		cN = by
		goto aB
	}
	aE = v
	aF = K
	goto I
aJ:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[7])))
	bG = m.Env.PyUnicode_Concat(m, dV, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	if bG == 0 {
		C = f
		D = 4074
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[8])))
	q = Fn785(m, b+124, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	bJ = 4074
	if q == 0 {
		c = f
		d = bJ
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bM <= ad {
		goto Q
	}
	if ad <= bM>>1 {
		goto Q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bN + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad + 1
	dY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dY+ad<<2))) = q
aL:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	bQ = 0
	bR = m.Env.PyList_New(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	r = 4075
	if bR == bQ {
		c = f
		d = r
		goto a
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	d0 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[9])))
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bU == bS {
		goto aM
	}
	d2 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, o, bT)
	a = m.M
	h = d2
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if h == 0 {
		c = f
		d = r
		goto a
	}
	d4 = m.G5
	if h != d4 {
		goto aO
	}
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV + 25667
	d5 = m.G4
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, bV+125044, b+16)
	a = m.M
	c = f
	d = r
	goto a
Q:
	dZ = m.Env.PyList_Append(m, e, q)
	a = m.M
	if dZ == -1 {
		c = f
		d = bJ
		goto a
	}
	goto aL
aM:
	d3 = m.Env.PyObject_GetAttr(m, o, bT)
	a = m.M
	h = d3
	goto aN
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d8 = m.G9
	d9 = m.G1
	if bW == d8 {
		goto aP
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[4])))
	ea = m.G28
	if bW != ea {
		goto aQ
	}
aP:
	eb = m.Env.PyDict_Size(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		x = h
		N = 1
		goto e
	}
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY + bZ
	x = h
	N = bZ
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x == 0 {
		c = f
		d = r
		goto a
	}
	ae = x
	aL = N
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b6
	af = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if af == b6 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b8
	if b8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	b9 = ae
	l = aM
	n = aM
aR:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = Fn554(m, b9, ef, b+112, b+104, b+108, aL)
	a = m.M
	switch eg + 1 {
	case 0:
		aN = l
		aO = n
		goto U
	case 1:
		goto aS
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto u
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == cc {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eh = m.G31
	if y == eh {
		goto V
	}
	ei = m.G30
	if y == ei {
		goto V
	}
	ej = m.G5
	if y != ej {
		goto aT
	}
V:
	ek = m.G31
	cE = base.B2i32(y == ek)
aU:
	if cE == 0 {
		goto aV
	}
	ey = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[5])))
	ez = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cG == 0 {
		goto aW
	}
	eA = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, O, cF)
	a = m.M
	A = eA
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	if A == 0 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if eC <= aS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aS + 1
	eD = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(eD+aS<<2))) = A
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
aV:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b9 = eF
	l = y
	n = O
	goto aR
aQ:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	if bX == aI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	w = m.Env.PyObject_VectorcallMethod(m, bX, b+96, int32(-2147483647), int32(0))
	a = m.M
	if w != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c = f
	d = r
	goto a
a0:
	ee = m.Env.PyObject_GetIter(m, h)
	a = m.M
	x = ee
	N = aI
	goto e
a1:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ec = m.G21
	if b1 == ec {
		ae = w
		aL = b0
		goto S
	}
	ed = m.G20
	if b1 == ed {
		ae = w
		aL = b0
		goto S
	}
	aJ = m.Env.PyObject_GetIter(m, w)
	a = m.M
	aK = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		x = aJ
		N = aK
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		x = aJ
		N = aK
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = aJ
	N = aK
	goto e
i:
	if F == 0 {
		c = f
		d = r
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		c = f
		d = r
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		c = f
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = f
	d = r
	goto a
X:
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cJ {
		F = ah
		goto i
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK
	if cK != 0 {
		F = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	F = ah
	goto i
a2:
	ah = y
	ai = O
	goto X
aS:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Y:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	if n == ci {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if l == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[6])))
	P = m.Env.PyUnicode_Join(m, em, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	if P != 0 {
		goto a3
	}
	c = z
	d = 4076
	goto a
U:
	if aO == 0 {
		F = aN
		goto i
	}
	ah = aN
	ai = aO
	goto X
aT:
	cf = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= cf {
		cE = cf
		goto aU
	}
	aN = y
	aO = O
	goto U
a3:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[10])))
	cp = m.Env.PyUnicode_Concat(m, eo, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	if cp == 0 {
		C = z
		D = 4076
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto aa
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[8])))
	s = Fn785(m, b+124, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	cs = 4076
	if s == 0 {
		c = z
		d = cs
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ct = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ct {
		goto ab
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cu
	if cu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cv <= ag {
		goto ac
	}
	if ag <= cv>>1 {
		goto ac
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cw + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag + 1
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(er+ag<<2))) = s
a5:
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[6])))
	cz = m.Env.PyUnicode_Join(m, eu, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	if cz != 0 {
		goto a6
	}
	c = z
	d = 4077
	goto a
ac:
	es = m.Env.PyList_Append(m, e, s)
	a = m.M
	if es != -1 {
		goto a5
	}
	c = z
	d = cs
	goto a
a6:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[11])))
	cA = Fn785(m, b+120, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	if cA == 0 {
		C = z
		D = 4077
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cB {
		goto ae
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cC
	if cC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ae:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cD
	ex = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	ap = ex
	aq = z
	goto A
W:
	goto a2
aW:
	eB = m.Env.PyObject_GetAttr(m, O, cF)
	a = m.M
	A = eB
	goto aX
aY:
	eE = m.Env.PyList_Append(m, S, A)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto af
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	if eE != 0 {
		goto W
	}
	goto aZ
K:
	goto aI
aD:
	eJ = m.Env.PyObject_GetAttr(m, K, cO)
	a = m.M
	B = eJ
	goto aE
aF:
	eM = m.Env.PyList_Append(m, T, B)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	if eM != 0 {
		goto K
	}
	goto L
	goto L
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, do, b, aS, aT, s, aU, aw, ax, aV, ay, aW, az, aX, aY, aZ int32
	var dp, a0, dq, a1, dr, a2, ds, a3, aa, a4, aA, aB, a5, dt, a6, a7 int32
	var aC, H, I, du, dv, dw, dx, a8, ab, a9, aD, aE, ba, aF, bb, dy int32
	var bc, dz, bd, N, be, h, d, dA, aG, dB, O, bf, ac, dC, dD, dE int32
	var bg, dF, dG, dH, bh, j, dI, bi, dJ, bj, dK, dL, t, ad, bk, dM int32
	var dN, aH, aI, bl, bm, bn, bo, J, P, bp, bq, c, br, bs, bt, bu int32
	var dO, bv, dP, bw, dQ, dR, B, bx, by, bz, bA, bB, dS, dT, Q, R int32
	var bC, bD, aJ, aK, bE, bF, ae, x, C, af, bG, y, bH, bI, bJ, bK int32
	var dU, bL, dV, bM, dW, dX, e, bN, bO, D, bP, k, bQ, bR, dY, bS int32
	var aL, dZ, d0, bT, d1, d2, d3, d4, bU, ag, bV, bW, bX, bY, d5, bZ int32
	var d6, b0, d7, d8, E, aM, d9, ea, eb, b1, b2, ec, b3, ed, b4, ee int32
	var ef, l, b5, b6, b7, b8, eg, eh, ei, ej, g, b9, ca, ek, el, em int32
	var en, cb, cc, cd, ce, cf, cg, ch, ci, eo, ep, aN, aO, cj, ck, cl int32
	var cm, K, cn, S, co, cp, z, cq, cr, cs, ct, eq, cu, er, cv, es int32
	var et, f, cw, cx, cy, F, cz, n, cA, cB, eu, cC, aP, ev, ew, cD int32
	var ex, ey, ez, eA, cE, ah, cF, cG, cH, cI, cJ, eB, eC, T, U, cK int32
	var cL, aQ, aR, cM, cN, A, G, ai, aj, V, cO, cP, cQ, cR, ak, cS int32
	var cT, cU, i, o, p, cV, cW, cX, cY, q, cZ, u, v, w, c0, c1 int32
	var W, X, al, am, c2, c3, an, c4, r, c5, c6, L, ao, c7, c8, ap int32
	var c9, da, aq, db, dc, dd, de, Y, ar, eD, eE, eF, as, df, dg, at int32
	var dh, di, au, dj, dk, dl, dm, dn, Z int32
	var eG, eH int64
	_, _ = dE, eF
	av = 0
	do = m.G0
	b = do - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aS = 3
	if aS < l2 {
		goto ad
	}
	aT = aS
ae:
	s = m.Env.PyTuple_FromArray(m, l1+12, aT+-3)
	a = m.M
	if s == 0 {
		Z = av
		goto f
	}
	aU = m.G1
	eG = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	if l3 == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto z
	}
	if aw == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aW + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
ag:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
af:
	aY = 3
	if l2 < aY {
		goto al
	}
	aZ = aY
am:
	dp = m.G1
	a0 = 0
	dq = Fn526(m, l3, l1+l2<<2, b+64, 0, b+80, aZ, aw, dp+35161, a0)
	a = m.M
	if dq < a0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 != 0 {
		aa = a1
		goto an
	}
	dr = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < a2 {
		goto ao
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = a2 + 1
ao:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	aa = a3
an:
	if 1 < l2 {
		N = aa
		goto e
	}
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aC = l2
		goto ap
	}
	aA = b + 80 + l2<<2
	aB = l2
	a5 = a4
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dt == 0 {
		Y = aB
		goto g
	}
	a6 = aB + 1
	a7 = a5 + -1
	if a7 != 0 {
		aA = aA + 4
		aB = a6
		a5 = a7
		goto aq
	}
	aC = a6
ap:
	if uint32(l2+1) < 3 {
		N = aa
		goto e
	}
	H = b + 80 + aC<<2
	I = aC
ar:
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	if du == 0 {
		Y = I
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if dv != 0 {
		goto as
	}
	Y = I + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 35161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 30796
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ar+124823, b+32)
	a = m.M
z:
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if as == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < df {
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dg
	if dg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = di
	if di != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dj {
		goto m
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dk
	if dk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	dn = m.G1
	Fn389(m, dn+35142, 4105, dn+2451)
	a = m.M
	Z = av
f:
	m.G0 = b + 96
	return Z
ad:
	aT = l2
	goto ae
at:
	Y = I + 2
	goto g
au:
	Y = I + 3
	goto g
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		goto n
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	if c8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c9 {
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = da
	if da != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= dd {
		Z = L
		goto f
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		Z = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Z = L
	goto f
c:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		L = r
		goto i
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		L = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = r
	goto i
j:
	c4 = m.G1
	Fn389(m, c4+35142, an, c4+2451)
	a = m.M
	r = 0
	goto c
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		an = am
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c3
	if c3 != 0 {
		an = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	an = am
	goto j
k:
	if W == 0 {
		an = X
		goto j
	}
	al = W
	am = X
	goto B
d:
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		W = u
		X = v
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		W = u
		X = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	W = u
	X = v
	goto k
a:
	cZ = m.G1
	Fn389(m, cZ+35142, q, cZ+2451)
	a = m.M
	r = 0
	goto c
C:
	u = 0
	v = cX
	w = cY
	goto d
b:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if p == 0 {
		q = o
		goto a
	}
	cX = o
	cY = p
	goto C
E:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto F
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if cf != 0 {
		goto av
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ci + 1
aw:
	eo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ep = m.G43
	if eo == ep {
		goto ax
	}
	K = 0
	cn = b + 68
	S = h
	co = -2147483648
ay:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	z = Fn400(m, S, cn, co)
	a = m.M
	if K == cp {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	if z != 0 {
		goto az
	}
	q = 4121
	goto a
H:
	L = 0
	goto i
r:
	ce = m.G1
	Fn389(m, ce+35142, 4113, ce+2451)
	a = m.M
	goto H
s:
	dI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[14])))
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bj == 0 {
		goto aA
	}
	dK = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, bi)
	a = m.M
	t = dK
aB:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if t == 0 {
		goto aC
	}
	if 1073741823 < ad {
		goto I
	}
	bk = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	dM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dN = m.G43
	if dM == dN {
		goto aD
	}
	J = 0
	P = t
	bp = b + 68
	bq = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	c = Fn400(m, P, bp, bq)
	a = m.M
	if J == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if c == 0 {
		goto r
	}
	dO = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[15])))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bw == 0 {
		goto aF
	}
	dQ = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, d, bv)
	a = m.M
	B = dQ
aG:
	if B != 0 {
		goto aH
	}
	q = 4114
	goto a
aI:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aJ
	}
	dF = m.G11
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bg, dG)
	a = m.M
	if dH == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bh = Fn411(m, aG)
	a = m.M
	if bh == 0 {
		goto r
	}
	j = bh
	goto s
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 35161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 30796
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ac+124823, b)
	a = m.M
	goto h
e:
	be = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dA = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[16])))
	aG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[17])))
	dB = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aG, dB)
	a = m.M
	if O == 0 {
		goto aI
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		j = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bf + 1
	j = O
	goto s
y:
	switch l2 {
	case 0, 1:
		goto aK
	case 2:
		aD = 0
		goto aL
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aD = ab
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ba {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ba + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bb + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	if aD != 0 {
		N = aD
		goto e
	}
	dy = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bc {
		goto aP
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bc + 1
aP:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	N = bd
	goto e
al:
	aZ = l2
	goto am
as:
	dw = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if dw == 0 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if dx == 0 {
		goto au
	}
	a8 = I + 4
	if a8 != 2 {
		H = H + 16
		I = a8
		goto ar
	}
	N = aa
	goto e
aA:
	dL = m.Env.PyObject_GetAttr(m, j, bi)
	a = m.M
	t = dL
	goto aB
aC:
	if 1073741823 < ad {
		goto K
	}
	cc = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	cd = m.G1
	Fn389(m, cd+35142, 4113, cd+2451)
	a = m.M
	goto H
aD:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bm {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm + 1
aR:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	J = aI
	P = aH
	bp = b + 64
	bq = 3
	goto aE
aF:
	dR = m.Env.PyObject_GetAttr(m, d, bv)
	a = m.M
	B = dR
	goto aG
aH:
	bx = 0
	by = m.Env.PySequence_Contains(m, B, c)
	a = m.M
	if !(bx <= by) {
		i = B
		o = 4114
		p = bx
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if by != 1 {
		goto aS
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aT:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = m.G43
	if dS == dT {
		goto aU
	}
	ae = b + 68
	x = 0
	C = c
	af = -2147483648
u:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = Fn400(m, C, ae, af)
	a = m.M
	if x == bG {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if y != 0 {
		goto aV
	}
	q = 4116
	goto a
aS:
	d5 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[3])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if b0 == 0 {
		goto aW
	}
	d7 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, d, bZ)
	a = m.M
	E = d7
aX:
	if E != 0 {
		goto aY
	}
	q = 4118
	goto a
aU:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bC + 1
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD + 1
a0:
	aJ = 1
	aK = b + 64
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		ae = aK
		x = R
		C = Q
		af = aJ
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		ae = aK
		x = R
		C = Q
		af = aJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = aK
	x = R
	C = Q
	af = aJ
	goto u
aV:
	dU = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[18])))
	dV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bM == 0 {
		goto a1
	}
	dW = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, y, bL)
	a = m.M
	e = dW
a2:
	if e != 0 {
		goto a3
	}
	i = y
	o = 4116
	p = 0
	goto b
a1:
	dX = m.Env.PyObject_GetAttr(m, y, bL)
	a = m.M
	e = dX
	goto a2
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	D = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if D == 0 {
		u = 0
		v = 4116
		w = e
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = d
	k = m.Env.PyNumber_Add(m, D, s)
	a = m.M
	if k == 0 {
		i = D
		o = 4116
		p = e
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dY)+64))
	if bS == 0 {
		goto a5
	}
	aL = 4116
	dZ = m.G1
	d0 = m.Env.Py_EnterRecursiveCall(m, dZ+19531)
	a = m.M
	if d0 != 0 {
		u = k
		v = aL
		w = e
		goto d
	}
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, e, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bT != 0 {
		ag = bT
		goto Q
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		u = k
		v = aL
		w = e
		goto d
	}
	d2 = m.G1
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	m.Env.PyErr_SetString(m, d4, d2+56327)
	a = m.M
	u = k
	v = aL
	w = e
	goto d
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		r = ag
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		r = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = ag
	goto c
a5:
	bU = m.Env.PyObject_Call(m, e, k, int32(0))
	a = m.M
	if bU != 0 {
		ag = bU
		goto Q
	}
	u = k
	v = 4116
	w = e
	goto d
aW:
	d8 = m.Env.PyObject_GetAttr(m, d, bZ)
	a = m.M
	E = d8
	goto aX
aY:
	aM = 0
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[19])))
	eb = m.Env.PyObject_SetItem(m, E, c, ea)
	a = m.M
	if !(aM <= eb) {
		i = E
		o = 4118
		p = aM
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	ec = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[9])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if b4 == 0 {
		goto a6
	}
	ee = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, d, b3)
	a = m.M
	l = ee
a7:
	if l != 0 {
		goto a8
	}
	q = 4119
	goto a
a6:
	ef = m.Env.PyObject_GetAttr(m, d, b3)
	a = m.M
	l = ef
	goto a7
a8:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)+56))
	if b7 == 0 {
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		goto T
	}
	eg = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, l, c)
	a = m.M
	g = eg
U:
	if g != 0 {
		goto a9
	}
	i = l
	o = 4119
	p = aM
	goto b
T:
	if b6 == 0 {
		goto ba
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if eh != 0 {
		ei = Fn536(m, l, c)
		a = m.M
		g = ei
		goto U
	}
ba:
	ej = Fn537(m, l, c)
	a = m.M
	g = ej
	goto U
a9:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	ek = m.G31
	if g == ek {
		goto W
	}
	el = m.G30
	if g == el {
		goto W
	}
	em = m.G5
	if g != em {
		goto bb
	}
W:
	en = m.G31
	cf = base.B2i32(g == en)
	goto E
bb:
	cb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cb {
		cf = cb
		goto E
	}
	W = g
	X = 4119
	goto k
av:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
bc:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = m.G43
	if eB == eC {
		goto bd
	}
	A = 0
	G = c
	ai = -2147483647
	aj = b + 68
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	V = Fn400(m, G, aj, ai)
	a = m.M
	if A == 0 {
		goto x
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto x
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	ak = 4125
	if V == 0 {
		q = ak
		goto a
	}
	cS = 0
	Fn402(m, V, cS, cS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cT {
		q = ak
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cU
	if cU != 0 {
		q = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = ak
	goto a
ax:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ck {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ck + 1
bf:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	K = aO
	cn = b + 64
	S = aN
	co = 1
	goto ay
az:
	eq = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[18])))
	er = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cv == 0 {
		goto bg
	}
	es = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, z, cu)
	a = m.M
	f = es
bh:
	if f != 0 {
		goto bi
	}
	al = z
	am = 4121
	goto B
bg:
	et = m.Env.PyObject_GetAttr(m, z, cu)
	a = m.M
	f = et
	goto bh
bi:
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	cy = 4121
	F = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if F == 0 {
		cX = cy
		cY = f
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = d
	n = m.Env.PyNumber_Add(m, F, s)
	a = m.M
	if n == 0 {
		u = F
		v = cy
		w = f
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cA {
		goto aa
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cB
	if cB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(eu)+64))
	if cC == 0 {
		goto bk
	}
	aP = 4121
	ev = m.G1
	ew = m.Env.Py_EnterRecursiveCall(m, ev+19531)
	a = m.M
	if ew != 0 {
		i = n
		o = aP
		p = f
		goto b
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, f, n, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		ah = cD
		goto ab
	}
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex != 0 {
		i = n
		o = aP
		p = f
		goto b
	}
	ey = m.G1
	ez = m.G12
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+56327)
	a = m.M
	i = n
	o = aP
	p = f
	goto b
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		goto ac
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		r = ah
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		r = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = ah
	goto c
bk:
	cE = m.Env.PyObject_Call(m, f, n, int32(0))
	a = m.M
	if cE != 0 {
		ah = cE
		goto ab
	}
	i = n
	o = 4121
	p = f
	goto b
bd:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cK + 1
bl:
	cL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cL {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cL + 1
bm:
	aQ = 2
	aR = b + 64
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		A = U
		G = T
		ai = aQ
		aj = aR
		goto w
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		A = U
		G = T
		ai = aQ
		aj = aR
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = U
	G = T
	ai = aQ
	aj = aR
	goto w
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, c0, b, d, c1, c2, aC, c3, c4, c5, c6, c7, c8, c9, t, da int32
	var aD, aE, aF, db, dc, aG, dd, aH, ag, de, aI, df, dg, u, aJ, aK int32
	var dh, h, di, aL, dj, aM, dk, dl, l, dm, aN, dn, aO, do, dp, e int32
	var aP, aQ, aR, ah, dq, aS, aT, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, O, dC, ai, P, aU, i, aV, dD, dE, dF, aW, aX, aY, aZ int32
	var Q, dG, dH, B, a0, a1, a2, aj, a3, a4, a5, a6, dI, dJ, a7, a8 int32
	var a9, ba, dK, ak, dL, C, bb, bc, dM, dN, dO, bd, be, r, dP, bf int32
	var bg, bh, bi, bj, dQ, al, dR, D, bk, bl, dS, dT, dU, bm, s, R int32
	var dV, bn, dW, bo, dX, dY, n, dZ, bp, d0, bq, d1, d2, f, br, bs int32
	var bt, am, d3, an, bu, bv, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, S, ef, ao, bw, eg, eh, E, ap, bx, by, bz, ei, ej, F, bA int32
	var bB, T, bC, bD, bE, bF, bG, ek, el, G, bH, bI, bJ, bK, bL, bM int32
	var em, U, bN, bO, aq, en, bP, bQ, ar, eo, bR, ep, eq, bS, as, bT int32
	var er, bU, o, es, et, V, at, bV, bW, bX, bY, H, bZ, b0, b1, eu int32
	var j, W, b2, b3, b4, b5, ev, ew, ex, ey, b6, b7, b8, b9, ca, ez int32
	var eA, X, eB, eC, I, cb, cc, cd, ce, eD, au, eE, J, cf, cg, eF int32
	var eG, eH, av, q, eI, eJ, Y, aw, ch, ci, cj, ck, v, cl, cm, cn int32
	var eK, k, co, cp, ax, cq, cr, eL, eM, eN, eO, cs, ct, cu, cv, Z int32
	var cw, ay, eP, eQ, aa, cx, cy, az, eR, eS, eT, eU, K, cz, aA, cA int32
	var cB, cC, eV, cD, aB, eW, cE, eX, eY, p, ab, eZ, ac, e0, e1, e2 int32
	var cF, w, cG, cH, e3, e4, L, x, y, cI, cJ, cK, cL, cM, e5, e6 int32
	var N, cN, cO, ad, cP, cQ, cR, cS, cT, z, A, cU, cV, c, ae, cW int32
	var cX, g, e7, cY, e8, cZ int32
	af = 0
	c0 = m.G0
	b = c0 - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
		cZ = af
	}
W:
	m.G0 = b + 32
	return cZ
m:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cZ = e8
	goto W
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1897(m, l0)
	a = m.M
	goto m
b:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e7 == 0 {
		goto e
	}
	cY = m.G1
	Fn2001(m)
	a = m.M
	Fn1884(m, cY+110382, g, cY+1201)
	a = m.M
	goto e
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae == 0 {
		g = c
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cW {
		g = c
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cX
	if cX != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	g = c
	goto b
c:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		c = A
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cV
	if cV != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = A
	goto a
n:
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		c = ab
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		c = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = ab
	goto a
X:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto o
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	N = Fn1883(m, e6, b+16, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cO
	if cO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	ad = 151
	if N == 0 {
		c = ad
		goto a
	}
	cP = 0
	Fn1918(m, N, cP, cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cQ {
		c = ad
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cR
	if cR != 0 {
		c = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = ad
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		c = y
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
f:
	es = *(*int32)(unsafe.Add(a, uint32(o)+4))
	et = m.G43
	if es == et {
		goto Y
	}
	H = o
	bZ = 0
	b0 = b + 16
	b1 = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bZ
	eu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eu
	j = Fn1883(m, H, b0, b1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W == 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b2 {
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b3
	if b3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if j != 0 {
		goto aa
	}
	c = 137
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	en = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[21])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eo)+76))
	if bR == 0 {
		goto ab
	}
	ep = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, ar, bP, bQ)
	a = m.M
	bS = ep
ac:
	if 0 <= bS {
		goto ad
	}
	c = 164
	goto a
i:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = m.Env.PyObject_IsInstance(m, dP, r)
	a = m.M
	if bf != -1 {
		goto ae
	}
	z = r
	A = 136
	goto c
V:
	if l2 != 0 {
		goto af
	}
	c = 163
	goto a
U:
	c2 = m.G5
	if l2 == c2 {
		goto ag
	}
	aC = 126
	if l2 == 0 {
		c = aC
		goto a
	}
	c3 = m.G1
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetString(m, c5, c3+79133)
	a = m.M
	c = aC
	goto a
ag:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[20])))
	if c7 == 0 {
		goto r
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[26])))
	t = Fn1876(m, c9)
	a = m.M
	if t != 0 {
		goto ah
	}
	c = 129
	goto a
r:
	dd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[21])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aI == 0 {
		goto ai
	}
	df = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ag, aH)
	a = m.M
	u = df
aj:
	if u != 0 {
		goto ak
	}
	c = 130
	goto a
ah:
	da = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = m.Env.PyObject_IsInstance(m, da, t)
	a = m.M
	if aD == -1 {
		z = t
		A = 129
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if aD != 0 {
		goto r
	}
	db = m.G23
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aG = 0
	Fn1918(m, dc, aG, aG)
	a = m.M
	c = 129
	goto a
ai:
	dg = m.Env.PyObject_GetAttr(m, ag, aH)
	a = m.M
	u = dg
	goto aj
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	dh = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == dh {
		goto al
	}
	di = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[27])))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if aM == 0 {
		goto am
	}
	dk = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, h, aL)
	a = m.M
	l = dk
an:
	if l != 0 {
		goto ao
	}
	c = 132
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a5 + 1
ap:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	a7 = m.Env.PyObject_VectorcallMethod(m, dJ, b+12, int32(-2147483647), a6)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if a7 != 0 {
		goto aq
	}
	g = 135
	goto b
am:
	dl = m.Env.PyObject_GetAttr(m, h, aL)
	a = m.M
	l = dl
	goto an
ao:
	dm = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[28])))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aO == 0 {
		goto ar
	}
	do = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, l, aN)
	a = m.M
	e = do
as:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	aP = 132
	if e == 0 {
		x = l
		y = aP
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = m.G17
	if ah != dq {
		goto at
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS <= 1073741823 {
		goto au
	}
	i = e
j:
	aV = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	dF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = Fn1992(m, b+12, dF+30, aW<<25>>31+int32(uint32(aW)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	if aX == 0 {
		x = i
		y = aP
		goto d
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	dG = m.G6
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	B = Fn1883(m, dH, b+8, -2147483647)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if B != 0 {
		goto av
	}
	g = 131
	goto b
ar:
	dp = m.Env.PyObject_GetAttr(m, l, aN)
	a = m.M
	e = dp
	goto as
y:
	if 1073741823 < ai {
		i = P
		goto j
	}
	aU = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		i = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = P
	goto j
at:
	dr = m.G36
	if ah != dr {
		goto aw
	}
	ds = m.G36
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	O = du
z:
	if O != 0 {
		goto ax
	}
	c = 132
	goto a
au:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	ai = aT
	P = e
	goto y
aw:
	dv = m.G35
	if ah == dv {
		dw = m.G35
		dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
		dy = m.T0[dx].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		O = dy
		goto z
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[31])))
	dB = m.Env.PyObject_Format(m, e, dA)
	a = m.M
	O = dB
	goto z
ax:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = dC
	P = O
	goto y
av:
	a2 = 0
	Fn1918(m, B, a2, a2)
	a = m.M
	aj = 131
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		c = aj
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		c = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = aj
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	ba = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[23])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[24])))
	dL = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ak, dL)
	a = m.M
	if C == 0 {
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		r = C
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bb + 1
	r = C
	goto i
ay:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto A
	}
	dM = m.G11
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bc, dN)
	a = m.M
	if dO != 0 {
		goto az
	}
	c = 136
	goto a
A:
	bd = Fn1887(m, ak)
	a = m.M
	if bd != 0 {
		r = bd
		goto i
	}
	c = 136
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
af:
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < be {
		aq = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = be + 1
	aq = l2
	goto h
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if bf != 0 {
		goto aA
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[23])))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[32])))
	dR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, al, dR)
	a = m.M
	if D == bi {
		goto aB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		o = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bk + 1
	o = D
	goto f
aA:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != R {
		goto aC
	}
	dV = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[27])))
	dW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bo == 0 {
		goto aD
	}
	dX = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, R, bn)
	a = m.M
	n = dX
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n != 0 {
		goto aF
	}
	g = 158
	goto b
aB:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto C
	}
	dS = m.G11
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bl, dT)
	a = m.M
	if dU != 0 {
		goto aG
	}
	c = 137
	goto a
C:
	bm = Fn1887(m, al)
	a = m.M
	if bm != 0 {
		o = bm
		goto f
	}
	c = 137
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bF + 1
aH:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	G = m.Env.PyObject_VectorcallMethod(m, el, b+12, int32(-2147483647), bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	bJ = 163
	if G == 0 {
		c = bJ
		goto a
	}
	bK = Fn2000(m, l0, G, b+28)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		goto E
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if bK == 1 {
		goto aI
	}
	if bK != 0 {
		c = bJ
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aq = em
	goto h
aD:
	dY = m.Env.PyObject_GetAttr(m, R, bn)
	a = m.M
	n = dY
	goto aE
aF:
	dZ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[28])))
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bq == 0 {
		goto aJ
	}
	d1 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	f = d1
aK:
	br = 158
	if f == 0 {
		c = br
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto F
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d3 = m.G17
	if am != d3 {
		goto aL
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		bv = an
		goto aM
	}
	bu = an + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	bv = bu
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	ao = bv
aN:
	if 1073741823 < ao {
		goto G
	}
	bw = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[33])))
	E = Fn1993(m, b+24, eh)
	a = m.M
	if E == 0 {
		c = br
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	ei = m.G10
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	F = Fn1883(m, ej, b+16, -2147483647)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	T = 157
	if F == 0 {
		c = T
		goto a
	}
	bC = 0
	Fn1918(m, F, bC, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		c = T
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		c = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = T
	goto a
aJ:
	d2 = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	f = d2
	goto aK
aL:
	d4 = m.G36
	if am != d4 {
		goto aO
	}
	d5 = m.G36
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
	d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	S = d7
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	if S != 0 {
		goto aP
	}
	x = f
	y = 158
	goto d
aO:
	d8 = m.G35
	if am == d8 {
		d9 = m.G35
		ea = *(*int32)(unsafe.Add(a, uint32(d9)+44))
		eb = m.T0[ea].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		S = eb
		goto J
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[31])))
	ee = m.Env.PyObject_Format(m, f, ed)
	a = m.M
	S = ee
	goto J
aP:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = ef
	goto aN
aI:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ab:
	eq = m.Env.PyObject_SetAttr(m, ar, bP, bQ)
	a = m.M
	bS = eq
	goto ac
ad:
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bT {
		bU = as
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bT + 1
	er = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = er
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bU
	goto e
Y:
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
aR:
	bW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bW + 1
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	H = at
	bZ = V
	b0 = b + 12
	b1 = 2
	goto Z
aa:
	ev = m.G31
	if j == ev {
		goto L
	}
	ew = m.G30
	if j == ew {
		goto L
	}
	ex = m.G5
	if j != ex {
		goto aT
	}
L:
	ey = m.G31
	b7 = base.B2i32(j == ey)
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto M
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if b7 == 0 {
		goto aV
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ca
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eA
	X = 138
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	I = Fn1883(m, eC, b+16, -2147483647)
	a = m.M
	if I == ca {
		c = X
		goto a
	}
	cb = 0
	Fn1918(m, I, cb, cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		c = X
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = X
	goto a
aT:
	b6 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto aU
	}
	z = j
	A = 137
	goto c
aV:
	ce = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[23])))
	au = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[35])))
	eE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, eD, au, eE)
	a = m.M
	if J == 0 {
		goto aW
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cf {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cf + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	q = J
aY:
	eI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eJ = m.G43
	if eI == eJ {
		goto aZ
	}
	v = 0
	cl = q
	cm = b + 16
	cn = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	eK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eK
	k = Fn1883(m, cl, cm, cn)
	a = m.M
	if v == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cq {
		goto N
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cr
	if cr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if k != 0 {
		goto a1
	}
	g = 143
	goto b
aW:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto O
	}
	eF = m.G11
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, cg, eG)
	a = m.M
	if eH != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = 143
	goto b
O:
	av = Fn1887(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	if av != 0 {
		q = av
		goto aY
	}
	g = 143
	goto b
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aZ:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ch + 1
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto P
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	v = aw
	cl = Y
	cm = b + 12
	cn = 2
	goto a0
a1:
	eL = m.G31
	if k == eL {
		goto Q
	}
	eM = m.G30
	if k == eM {
		goto Q
	}
	eN = m.G5
	if k != eN {
		goto a5
	}
Q:
	eO = m.G31
	ct = base.B2i32(k == eO)
a6:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto R
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if ct == 0 {
		goto a7
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
a8:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[36])))
	aa = m.Env.PyObject_VectorcallMethod(m, eQ, b+12, int32(-2147483647), ay)
	a = m.M
	Fn1866(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	if aa != 0 {
		goto a9
	}
	g = 144
	goto b
a5:
	cs = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cs {
		ct = cs
		goto a6
	}
	z = k
	A = 143
	goto c
a7:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	eV = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[27])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cE == cC {
		goto ba
	}
	eX = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, aB, cD)
	a = m.M
	p = eX
bb:
	ab = 153
	if p == 0 {
		c = ab
		goto a
	}
	eZ = m.G1
	ac = m.Env.PyObject_Repr(m, p)
	a = m.M
	if ac == 0 {
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[31])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e2 = m.G17
	if e1 == e2 {
		w = ac
		goto bc
	}
	cF = Fn1994(m, ac, e0)
	a = m.M
	if cF == 0 {
		goto n
	}
	w = cF
bc:
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto S
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[37])))
	L = m.Env.PyUnicode_Concat(m, e4, w)
	a = m.M
	if L != 0 {
		goto X
	}
	x = w
	y = 152
	goto d
a9:
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto T
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eS
	eT = m.G10
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	K = Fn1883(m, eU, b+16, -2147483647)
	a = m.M
	Fn1866(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	if K == 0 {
		g = 145
		goto b
	}
	cz = 0
	Fn1918(m, K, cz, cz)
	a = m.M
	aA = 145
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		c = aA
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		c = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = aA
	goto a
ba:
	eY = m.Env.PyObject_GetAttr(m, aB, cD)
	a = m.M
	p = eY
	goto bb
}
func Fn4569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, du, b, dv, al, am, aW, dw, dx, C, ac, dy, dz, dA, ad, aX int32
	var c, dB, aY, dC, aZ, dD, ae, dE, dF, dG, a0, a1, dH, h, a2, a3 int32
	var dI, an, dJ, N, a4, a5, dK, dL, dM, a6, k, dN, a7, dO, a8, dP int32
	var dQ, l, ao, a9, ba, dR, bb, dS, bc, dT, dU, D, bd, be, ap, bf int32
	var bg, bh, aq, dV, dW, w, dX, dY, ar, as, bi, bj, bk, bl, bm, at int32
	var O, bn, dZ, d0, P, bo, bp, Q, bq, br, bs, bt, bu, d1, au, d2 int32
	var R, bv, bw, d3, d4, d5, bx, n, d6, by, d7, bz, d8, d9, o, av int32
	var bA, bB, ea, bC, eb, bD, ec, ed, E, bE, bF, aw, bG, bH, bI, ee int32
	var bJ, ef, bK, eg, eh, S, bL, bM, bN, ei, ax, ej, T, bO, bP, ek int32
	var el, em, bQ, p, en, bR, eo, bS, ep, eq, q, ay, bT, bU, er, bV int32
	var es, bW, et, eu, F, bX, bY, az, bZ, b0, b1, aA, ev, ew, x, ex int32
	var ey, aB, aC, b2, b3, b4, b5, b6, aD, U, b7, ez, eA, V, b8, b9 int32
	var W, ca, cb, cc, aE, cd, eB, aF, eC, X, ce, cf, eD, eE, eF, cg int32
	var r, eG, ch, eH, ci, eI, eJ, s, aG, cj, ck, eK, cl, eL, cm, eM int32
	var eN, G, cn, co, cp, cq, cr, cs, af, eO, eP, y, eQ, eR, aH, aI int32
	var ct, cu, cv, cw, aJ, Y, cx, cy, eS, eT, I, cz, cA, aK, eU, cB int32
	var eV, cC, eW, eX, J, ag, cD, cE, cF, cG, cH, aL, cI, eY, aM, eZ int32
	var Z, cJ, cK, e0, e1, e2, cL, t, e3, cM, e4, cN, e5, e6, u, aN int32
	var cO, cP, e7, cQ, e8, cR, e9, fa, H, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, ah, fb, fc, z, fd, fe, aO, aP, c1, c2, c3, c4, c5, aQ int32
	var aa, c6, ff, fg, K, c7, c8, aR, fh, c9, fi, da, fj, fk, L, ai int32
	var db, dc, dd, de, df, aS, dg, dh, di, dj, dk, aT, aU, dl, aj, ak int32
	var v, i, j, dm, dn, do, d, e, f, g, dp, dq, A, B, dr, ds int32
	var dt, ab int32
	var fl int64
	_, _ = dA, dG
	aV = 0
	du = m.G0
	b = du - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	dv = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	if l3 == aV {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto d
	}
	if al == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 70354
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 125401
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ae+124823, b)
	a = m.M
d:
	dt = m.G1
	Fn4395(m, dt+70324, 410, dt+1687)
	a = m.M
	ab = 0
f:
	m.G0 = b + 64
	return ab
l:
	a2 = 0
	if h != 0 {
		goto Z
	}
	v = 420
c:
	i = 0
	j = v
b:
	dm = 0
	dn = i
	do = j
aa:
	d = dm
	e = dn
	f = 0
	g = do
a:
	Fn4369(m, h)
	a = m.M
	Fn4369(m, f)
	a = m.M
	Fn4369(m, d)
	a = m.M
	Fn4369(m, e)
	a = m.M
	dp = m.G1
	Fn4395(m, dp+70324, g, dp+1687)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dq == 0 {
		ab = a2
		goto f
	}
	A = dq
	B = a2
e:
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dr {
		ab = B
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ds
	if ds != 0 {
		ab = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ab = B
	goto f
ab:
	dH = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	h = dH
	goto l
ac:
	if C == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
h:
	dB = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[40])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if aZ == 0 {
		goto ab
	}
	dD = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	h = dD
	goto l
j:
	if l2 != 1 {
		goto Y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	c = ad
	goto h
k:
	dw = m.G1
	dx = Fn4519(m, l3, l1+l2<<2, b+56, b+52, l2, al, dw+70354)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dx < 0 {
		goto ac
	}
	if l2 != 0 {
		c = C
		goto h
	}
	if C != 0 {
		c = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 70354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 125401
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, ac+124823, b+32)
	a = m.M
	goto d
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	goto k
Z:
	a3 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[41])))
	an = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[42])))
	dJ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dI, an, dJ)
	a = m.M
	if N == 0 {
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		k = N
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a4 + 1
	k = N
m:
	dN = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[43])))
	dO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if a8 == 0 {
		goto ag
	}
	dP = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	l = dP
ah:
	ao = 421
	if l == 0 {
		cS = k
		cT = ao
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	dR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[44])))
	dS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bc == 0 {
		goto ai
	}
	dT = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, bb)
	a = m.M
	D = dT
aj:
	if D == 0 {
		aT = l
		aU = ao
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = 0
	bf = Fn4564(m, h, D)
	a = m.M
	if ap <= bf {
		goto ak
	}
	d = ap
	e = 0
	f = D
	g = ao
	goto a
q:
	v = 421
	goto c
af:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto al
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, a5, dL)
	a = m.M
	if dM == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	a6 = Fn4398(m, an)
	a = m.M
	if a6 == 0 {
		goto q
	}
	k = a6
	goto m
ag:
	dQ = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	l = dQ
	goto ah
g:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	v = ak
	goto c
r:
	i = 0
	j = 423
	goto b
s:
	i = 0
	j = 425
	goto b
t:
	i = 0
	j = 427
	goto b
i:
	dl = 0
	d = aT
	e = dl
	f = dl
	g = aU
	goto a
u:
	i = 0
	j = 429
	goto b
am:
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		goto v
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cX = 0
	cY = Fn4564(m, h, H)
	a = m.M
	if cY < cX {
		dm = cX
		dn = H
		do = aN
		goto aa
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if cY == 0 {
		goto an
	}
	ah = 430
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[45])))
	z = Fn4384(m, fc)
	a = m.M
	if z == 0 {
		v = ah
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fe = m.G43
	if fd == fe {
		goto ao
	}
	c5 = b + 60
	aQ = 0
	aa = z
	c6 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fg
	K = Fn4386(m, aa, c5, c6)
	a = m.M
	Fn4369(m, aQ)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c7 {
		goto x
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c8
	if c8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	aR = 0
	if K == aR {
		aT = aR
		aU = ah
		goto i
	}
	fh = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[47])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if da == 0 {
		goto aq
	}
	fj = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	L = fj
ar:
	if L != 0 {
		goto as
	}
	d = aR
	e = K
	f = 0
	g = ah
	goto a
n:
	cU = 0
	d = cU
	e = cU
	f = cS
	g = cT
	goto a
ai:
	dU = m.Env.PyObject_GetAttr(m, l, bb)
	a = m.M
	D = dU
	goto aj
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto y
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if bf == 0 {
		goto at
	}
	aq = 422
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[48])))
	w = Fn4384(m, dW)
	a = m.M
	if w == 0 {
		v = aq
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dY = m.G43
	if dX == dY {
		goto au
	}
	bm = b + 60
	at = 0
	O = w
	bn = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d0
	P = Fn4386(m, O, bm, bn)
	a = m.M
	Fn4369(m, at)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if P == 0 {
		v = aq
		goto c
	}
	Q = 0
	Fn4429(m, P, Q, Q, Q)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		i = Q
		j = aq
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	bs = 422
	bt = 0
	if br != 0 {
		d = bt
		e = Q
		f = bt
		g = bs
		goto a
	}
	aj = P
	ak = bs
	goto g
at:
	bu = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[41])))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[42])))
	d2 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d1, au, d2)
	a = m.M
	if R == 0 {
		goto aw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bv {
		n = R
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bv + 1
	n = R
A:
	d6 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[43])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bz == 0 {
		goto ax
	}
	d8 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	o = d8
ay:
	av = 423
	if o != 0 {
		goto az
	}
	d = ap
	e = 0
	f = n
	g = av
	goto a
au:
	ar = *(*int32)(unsafe.Add(a, uint32(w)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bi {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bi + 1
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bj {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bj + 1
aB:
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	bm = b + 56
	at = as
	O = ar
	bn = 2
	goto av
aw:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aC
	}
	d3 = m.G11
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bw, d4)
	a = m.M
	if d5 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bx = Fn4398(m, au)
	a = m.M
	if bx == 0 {
		goto r
	}
	n = bx
	goto A
ax:
	d9 = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	o = d9
	goto ay
az:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	ea = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[50])))
	eb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bD == 0 {
		goto aD
	}
	ec = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, o, bC)
	a = m.M
	E = ec
aE:
	if E == 0 {
		i = o
		j = av
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	aw = 0
	bG = Fn4564(m, h, E)
	a = m.M
	if aw <= bG {
		goto aF
	}
	d = aw
	e = 0
	f = E
	g = av
	goto a
aD:
	ed = m.Env.PyObject_GetAttr(m, o, bC)
	a = m.M
	E = ed
	goto aE
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto E
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	if bG == 0 {
		goto aG
	}
	ee = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[51])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bK == 0 {
		goto aH
	}
	eg = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	S = eg
aI:
	if S != 0 {
		goto aJ
	}
	i = 0
	j = 424
	goto b
aG:
	bN = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[41])))
	ax = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[42])))
	ej = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ei, ax, ej)
	a = m.M
	if T == 0 {
		goto aK
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		p = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bO + 1
	p = T
F:
	en = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[43])))
	eo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bS == 0 {
		goto aL
	}
	ep = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, p, bR)
	a = m.M
	q = ep
aM:
	ay = 425
	if q != 0 {
		goto aN
	}
	d = aw
	e = 0
	f = p
	g = ay
	goto a
aH:
	eh = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	S = eh
	goto aI
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bL <= 1073741823) {
		A = c
		B = S
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		A = c
		B = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = c
	B = S
	goto e
aK:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aO
	}
	ek = m.G11
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bP, el)
	a = m.M
	if em == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bQ = Fn4398(m, ax)
	a = m.M
	if bQ == 0 {
		goto s
	}
	p = bQ
	goto F
aL:
	eq = m.Env.PyObject_GetAttr(m, p, bR)
	a = m.M
	q = eq
	goto aM
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	er = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[52])))
	es = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if bW == 0 {
		goto aP
	}
	et = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, q, bV)
	a = m.M
	F = et
aQ:
	if F == 0 {
		i = q
		j = ay
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto H
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	az = 0
	bZ = Fn4564(m, h, F)
	a = m.M
	if az <= bZ {
		goto aR
	}
	d = 0
	e = az
	f = F
	g = ay
	goto a
aP:
	eu = m.Env.PyObject_GetAttr(m, q, bV)
	a = m.M
	F = eu
	goto aQ
aR:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto I
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if bZ == 0 {
		goto aS
	}
	aA = 426
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[53])))
	x = Fn4384(m, ew)
	a = m.M
	if x == 0 {
		v = aA
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ey = m.G43
	if ex == ey {
		goto aT
	}
	b6 = b + 60
	aD = 0
	U = x
	b7 = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eA
	V = Fn4386(m, U, b6, b7)
	a = m.M
	Fn4369(m, aD)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b8 {
		goto J
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b9
	if b9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	if V == 0 {
		v = aA
		goto c
	}
	W = 0
	Fn4429(m, V, W, W, W)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		i = W
		j = aA
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	cc = 426
	aE = 0
	if cb == aE {
		aj = V
		ak = cc
		goto g
	}
	d = aE
	e = W
	f = aE
	g = cc
	goto a
aS:
	cd = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[41])))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[42])))
	eC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aF, eC)
	a = m.M
	if X == 0 {
		goto aV
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		r = X
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ce + 1
	r = X
K:
	eG = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[43])))
	eH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if ci == 0 {
		goto aW
	}
	eI = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, r, ch)
	a = m.M
	s = eI
aX:
	aG = 427
	if s != 0 {
		goto aY
	}
	d = 0
	e = az
	f = r
	g = aG
	goto a
aT:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b2 + 1
aZ:
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3 + 1
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	b6 = b + 56
	aD = aC
	U = aB
	b7 = 2
	goto aU
aV:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a1
	}
	eD = m.G11
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cf, eE)
	a = m.M
	if eF == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cg = Fn4398(m, aF)
	a = m.M
	if cg == 0 {
		goto t
	}
	r = cg
	goto K
aW:
	eJ = m.Env.PyObject_GetAttr(m, r, ch)
	a = m.M
	s = eJ
	goto aX
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	eK = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[55])))
	eL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cm == 0 {
		goto a2
	}
	eM = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, s, cl)
	a = m.M
	G = eM
a3:
	if G == 0 {
		aT = s
		aU = aG
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	cp = 0
	cq = Fn4564(m, h, G)
	a = m.M
	if cp <= cq {
		goto a4
	}
	d = 0
	e = cp
	f = G
	g = aG
	goto a
a2:
	eN = m.Env.PyObject_GetAttr(m, s, cl)
	a = m.M
	G = eN
	goto a3
a4:
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cr {
		goto O
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cs
	if cs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if cq == 0 {
		goto a5
	}
	af = 428
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[53])))
	y = Fn4384(m, eP)
	a = m.M
	if y == 0 {
		v = af
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eR = m.G43
	if eQ == eR {
		goto a6
	}
	aJ = 0
	Y = y
	cx = b + 60
	cy = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eT
	I = Fn4386(m, Y, cx, cy)
	a = m.M
	Fn4369(m, aJ)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto P
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	aK = 0
	if I == aK {
		i = aK
		j = af
		goto b
	}
	eU = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[47])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if cC == 0 {
		goto a8
	}
	eW = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, c, cB)
	a = m.M
	J = eW
a9:
	if J != 0 {
		goto ba
	}
	d = 0
	e = aK
	f = I
	g = af
	goto a
a5:
	cI = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[41])))
	aM = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[42])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aM, eZ)
	a = m.M
	if Z == 0 {
		goto bb
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		t = Z
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ + 1
	t = Z
Q:
	e3 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[43])))
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cN == 0 {
		goto bc
	}
	e5 = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, t, cM)
	a = m.M
	u = e5
bd:
	aN = 429
	if u == 0 {
		i = t
		j = aN
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto R
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	e7 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[56])))
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cR == 0 {
		goto be
	}
	e9 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, u, cQ)
	a = m.M
	H = e9
bf:
	if H != 0 {
		goto am
	}
	cS = u
	cT = aN
	goto n
a6:
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ct {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ct + 1
bg:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cu {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cu + 1
bh:
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	aJ = aI
	Y = aH
	cx = b + 56
	cy = 2
	goto a7
a8:
	eX = m.Env.PyObject_GetAttr(m, c, cB)
	a = m.M
	J = eX
	goto a9
ba:
	ag = 0
	Fn4429(m, I, ag, ag, J)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cD {
		goto T
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cF {
		i = ag
		j = af
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cG
	cH = 428
	aL = 0
	if cG == aL {
		aj = J
		ak = cH
		goto g
	}
	d = aL
	e = ag
	f = aL
	g = cH
	goto a
bb:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bi
	}
	e0 = m.G11
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cK, e1)
	a = m.M
	if e2 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cL = Fn4398(m, aM)
	a = m.M
	if cL == 0 {
		goto u
	}
	t = cL
	goto Q
bc:
	e6 = m.Env.PyObject_GetAttr(m, t, cM)
	a = m.M
	u = e6
	goto bd
be:
	fa = m.Env.PyObject_GetAttr(m, u, cQ)
	a = m.M
	H = fa
	goto bf
an:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto U
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	di = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < dj {
		A = c
		B = di
		goto e
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj + 1
	A = c
	B = dk
	goto e
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c1 + 1
bj:
	c2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c2 + 1
bk:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto V
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	c5 = b + 56
	aQ = aP
	aa = aO
	c6 = 2
	goto ap
aq:
	fk = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	L = fk
	goto ar
as:
	ai = 0
	Fn4429(m, K, ai, ai, L)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto W
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dc
	if dc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		i = ai
		j = ah
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	df = 430
	aS = 0
	if de == aS {
		aj = L
		ak = df
		goto g
	}
	d = aS
	e = ai
	f = aS
	g = df
	goto a
}
func Fn7404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, dC, b, c, dD, dE, a9, dF, dG, dH, ba, bb, dI, ay, dJ, Q int32
	var bc, bd, dK, dL, dM, az, aA, aB, aC, be, bf, dN, dO, bg, dP, bh int32
	var bi, R, S, bj, T, dQ, bk, dR, dS, dT, dU, dV, bl, bm, n, dW int32
	var dX, af, ag, bn, bo, bp, bq, U, B, br, bs, dY, aD, bt, bu, bv int32
	var bw, dZ, aE, s, d0, bx, aF, by, aG, bz, d1, t, u, v, bA, d2 int32
	var aH, d3, V, bB, bC, d4, d5, d6, bD, W, bE, d7, C, bF, bG, bH int32
	var bI, bJ, bK, d8, ah, bL, bM, aI, D, E, F, bN, bO, bP, bQ, bR int32
	var bS, bT, d9, G, aJ, ea, bU, bV, bW, eb, ec, ed, ee, ef, aK, e int32
	var f, g, ai, bX, eg, aj, w, o, eh, bY, ei, ej, ek, el, em, aL int32
	var bZ, aM, b0, en, b1, aN, b2, eo, ep, aO, ak, eq, aP, er, X, b3 int32
	var b4, es, et, eu, b5, aQ, aR, aS, k, ev, ew, aT, aU, b6, b7, b8 int32
	var b9, Y, H, ca, cb, cc, Z, cd, ce, cf, cg, ch, ci, cj, ck, aV int32
	var cl, cm, al, x, y, cn, co, ex, aW, cp, cq, aX, cr, cs, aY, ct int32
	var cu, cv, am, cw, cx, cy, cz, cA, cB, cC, ey, ez, eA, h, z, i int32
	var j, cD, an, cE, cF, cG, cH, cI, cJ, A, I, J, cK, cL, cM, eB int32
	var ao, cN, cO, aZ, a0, ap, cP, cQ, aa, cR, ab, eC, cS, eD, eE, eF int32
	var eG, eH, a1, cT, eI, cU, a2, cV, eJ, cW, aq, cX, cY, a3, cZ, eK int32
	var c0, a4, c1, c2, a5, c3, eL, ac, ar, c4, c5, eM, c6, c7, c8, c9 int32
	var eN, eO, da, db, dc, as, K, dd, de, eP, eQ, eR, p, eS, eT, at int32
	var au, df, dg, dh, di, dj, ad, dk, a6, dl, L, dm, dn, do, dp, dq int32
	var a7, dr, ds, dt, du, eU, d, av, dv, dw, q, aw, dx, dy, ae, ax int32
	var dz, dA, eV, dB, r, N, eW, O, P int32
	var a8 int64
	_ = ef
	l = 0
	dC = m.G0
	b = dC - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dD {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	default:
		O = b
		P = l
	}
d:
	m.G0 = O + 32
	return P
e:
	eW = *(*int32)(unsafe.Add(a, uint32(N)+28))
	O = N
	P = eW
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	N = r
	goto e
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ax == 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dA
	if dA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
m:
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eV == 0 {
		r = b
		goto b
	}
	Fn7332(m, 1)
	a = m.M
	dB = m.G1
	Fn7068(m, dB+75118, ae, dB+1506)
	a = m.M
	r = b
	goto b
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aw == 0 {
		ae = q
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dx {
		ae = q
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dy
	if dy != 0 {
		ae = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ae = q
	goto f
a:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if av == 0 {
		q = d
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dv {
		q = d
		goto g
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dw
	if dw != 0 {
		q = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	q = d
	goto g
h:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		r = b
		goto b
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = du + 1
	r = b
	goto b
j:
	m.Env.PyErr_Clear(m)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eP != 0 {
		goto h
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[57])))
	p = Fn7058(m, eR)
	a = m.M
	if p != 0 {
		goto ag
	}
	ae = 487
	goto f
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cT {
		cU = a1
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cT + 1
	eI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cU = eI
ai:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cU
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cV {
		cW = a2
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cV + 1
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cW = eJ
aj:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = cW
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	if aq == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cZ {
		c0 = a3
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cZ + 1
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = eK
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c1 {
		goto I
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = c2
	if c2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c3 {
		ac = a5
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = c3 + 1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = eL
al:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	eM = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[58])))
	if c6 == 0 {
		goto am
	}
	c7 = m.G1
	c8 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[58]))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c7+966500+c8<<2+2488)))
	m.Env.X_Py_NewReference(m, c9)
	a = m.M
	as = c9
an:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ac
	m.Env.PyObject_GC_Track(m, as)
	a = m.M
	O = b
	P = as
	goto d
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == 0 {
		d = J
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if ab == 0 {
		d = J
		goto a
	}
	eC = m.G63
	cS = *(*int32)(unsafe.Add(a, uint32(eC)))
	if ab == cS {
		K = A
		goto j
	}
	eD = m.G22
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.G29
	if ab == eE {
		d = J
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if ab == eG {
		d = J
		goto a
	}
	eH = Fn7105(m, ab, cS)
	a = m.M
	if eH == 0 {
		d = J
		goto a
	}
	K = A
	goto j
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	if ap == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	aa = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if aa != 0 {
		goto ah
	}
	d = 482
	goto a
r:
	I = Fn7349(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	J = 480
	if I == 0 {
		d = J
		goto a
	}
	cK = Fn7328(m, l0, I, b+28)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto J
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if cK == 1 {
		goto ap
	}
	if cK != 0 {
		goto ao
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aZ = eB
	a0 = A
	goto p
c:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = z
	if an == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if j == 0 {
		d = h
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		d = h
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = h
	goto a
aq:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ez
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eA
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	N = b
	goto e
k:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		goto ar
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = co + 1
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = al
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	if am == cw {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cx {
		goto u
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cy
	if cy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto v
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if y == 0 {
		r = b
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cB {
		r = b
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	if cC != 0 {
		r = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = b
	goto b
w:
	ev = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ew = m.G43
	if ev == ew {
		goto as
	}
	Y = k
	H = 0
	ca = b + 12
	cb = -2147483648
at:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	Z = Fn7060(m, Y, ca, cb)
	a = m.M
	if H == cc {
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cd {
		goto x
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ce
	if ce != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		goto N
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg
	if cg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
N:
	ch = 476
	if Z == 0 {
		h = ch
		z = e
		i = f
		j = g
		goto c
	}
	ci = Fn7328(m, l0, Z, b+28)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if ci == 1 {
		goto aq
	}
	if ci != 0 {
		h = ch
		z = e
		i = f
		j = g
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cl {
		al = e
		x = f
		y = g
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cm
	if cm != 0 {
		al = e
		x = f
		y = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	al = e
	x = f
	y = g
	goto k
y:
	h = 476
	z = aQ
	i = aR
	j = aS
	goto c
i:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	eg = m.G63
	aj = 474
	if bX == ai {
		h = aj
		z = e
		i = f
		j = g
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	o = *(*int32)(unsafe.Add(a, uint32(eg)))
	if w == o {
		goto z
	}
	eh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+84))
	if bY&67108864 == 0 {
		goto au
	}
	ei = Fn7335(m, w, o)
	a = m.M
	aO = ei
P:
	if aO == 0 {
		h = aj
		z = e
		i = f
		j = g
		goto c
	}
z:
	ak = m.G1
	Fn7068(m, ak+75102, 474, ak+1506)
	a = m.M
	Fn7331(m, l1, b+24, b+20, b+16)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[59])))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[57])))
	er = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aP, er)
	a = m.M
	if X == 0 {
		goto av
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		k = X
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b3 + 1
	k = X
	goto w
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aI
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bN
	if E == bN {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if D == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	if F == 0 {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d9 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[60])))
	if aJ != ea {
		goto aw
	}
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bU + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	A = G
	goto r
Q:
	dW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dX = m.G43
	if dW == dX {
		goto ay
	}
	U = n
	B = 0
	br = b + 12
	bs = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	dY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY
	aD = Fn7060(m, U, br, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	if B == 0 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if aD != 0 {
		goto aA
	}
	d = 472
	goto a
af:
	if l2 != 0 {
		goto h
	}
	d = 487
	goto a
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	if l2 != 0 {
		A = bm
		goto r
	}
	d = 484
	goto a
ad:
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	if l2 != 0 {
		goto aB
	}
	S = 480
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == 0 {
		d = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if T == 0 {
		d = S
		goto a
	}
	dQ = m.G63
	bk = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if T == bk {
		K = R
		goto j
	}
	dR = m.G22
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.G29
	if T == dS {
		d = S
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if T == dU {
		d = S
		goto a
	}
	dV = Fn7105(m, T, bk)
	a = m.M
	if dV == 0 {
		d = S
		goto a
	}
	K = R
	goto j
ac:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a8
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a8
	bh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dP
	if l2 != 0 {
		al = bi
		x = bg
		y = bh
		goto k
	}
	aQ = bi
	aR = bg
	aS = bh
	goto y
ab:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = be
	if l2 == be {
		e = aA
		f = aB
		g = aC
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bf {
		aI = l2
		D = aA
		E = aB
		F = aC
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bf + 1
	aI = l2
	D = aA
	E = aB
	F = aC
	goto A
aa:
	dE = m.G5
	if l2 == dE {
		goto aC
	}
	a9 = 469
	if l2 == 0 {
		d = a9
		goto a
	}
	dF = m.G1
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+34790)
	a = m.M
	d = a9
	goto a
aC:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	bb = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[59])))
	ay = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[61])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dI, ay, dJ)
	a = m.M
	if Q == ba {
		goto aD
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	n = Q
	goto Q
aD:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto S
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bd, dL)
	a = m.M
	if dM != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = 472
	goto a
S:
	az = Fn7071(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	if az != 0 {
		n = az
		goto Q
	}
	d = 472
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aB:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bl {
		aZ = l2
		a0 = R
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bl + 1
	aZ = l2
	a0 = R
	goto p
ay:
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 1
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bo + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	U = ag
	B = af
	br = b + 8
	bs = 2
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aE = dZ
aI:
	s = *(*int32)(unsafe.Add(a, uint32(aE)))
	if s == 0 {
		goto aJ
	}
	d0 = m.G5
	if s != d0 {
		goto aK
	}
aJ:
	bx = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bx != 0 {
		aE = bx
		goto aI
	}
	aF = 0
	t = aF
	u = aF
	v = aF
aL:
	bA = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	aH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[62])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aH, d3)
	a = m.M
	if V == 0 {
		goto aM
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bB + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = V
aO:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d7
	C = Fn7060(m, W, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		goto U
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	if bG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH
	if C == bH {
		e = t
		f = u
		g = v
		goto i
	}
	bI = Fn7328(m, l0, C, b+28)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	if bI == 1 {
		goto aP
	}
	if bI != 0 {
		e = t
		f = u
		g = v
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = d8
	D = t
	E = u
	F = v
	goto A
aK:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = by + 1
aQ:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz + 1
aR:
	d1 = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	u = aG
	v = d1
	goto aL
aM:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aS
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bC, d5)
	a = m.M
	if d6 == 0 {
		e = t
		f = u
		g = v
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bD = Fn7071(m, aH)
	a = m.M
	if bD == 0 {
		e = t
		f = u
		g = v
		goto i
	}
	W = bD
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bL {
		goto F
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bM
	if bM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = b
	goto e
aw:
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	if bV == 0 {
		goto aT
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW != 0 {
		goto aU
	}
aT:
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	ec = m.G1
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ec+30653, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = 480
	goto a
aU:
	aK = m.T0[bW].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	if aK != 0 {
		A = aK
		goto r
	}
	d = 480
	goto a
au:
	ej = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+84))
	if -1 < ek {
		goto l
	}
	if -1 < bY {
		goto l
	}
	el = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if el&1073741824 == 0 {
		goto l
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if em&64 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if aL == 0 {
		goto aV
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if bZ < 1 {
		h = aj
		z = e
		i = f
		j = g
		goto c
	}
	aM = aL + 16
	b0 = bZ
aW:
	en = *(*int32)(unsafe.Add(a, uint32(aM)))
	if en == o {
		goto z
	}
	b1 = b0 + -1
	if b1 == 0 {
		h = aj
		z = e
		i = f
		j = g
		goto c
	}
	aM = aM + 4
	b0 = b1
	goto aW
l:
	ep = m.Env.PyErr_GivenExceptionMatches(m, w, o)
	a = m.M
	aO = ep
	goto P
aV:
	aN = w
aX:
	if aN == 0 {
		goto aY
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)+128))
	if b2 != o {
		aN = b2
		goto aX
	}
	goto z
aY:
	eo = m.G14
	aO = base.B2i32(o == eo)
	goto P
av:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aZ
	}
	es = m.G11
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, b4, et)
	a = m.M
	if eu == 0 {
		aQ = e
		aR = f
		aS = g
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b5 = Fn7071(m, aP)
	a = m.M
	if b5 != 0 {
		k = b5
		goto w
	}
	aQ = e
	aR = f
	aS = g
	goto y
as:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b6 + 1
a0:
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b7 + 1
a1:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	Y = aT
	H = aU
	ca = b + 8
	cb = 1
	goto at
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	N = b
	goto e
am:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[63])))
	da = m.Env.X_PyObject_GC_New(m, eO)
	a = m.M
	if da != 0 {
		as = da
		goto an
	}
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		O = b
		P = l
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dc
	if dc != 0 {
		O = b
		P = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	O = b
	P = l
	goto d
ag:
	eS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eT = m.G43
	if eS == eT {
		goto a2
	}
	dj = b + 12
	ad = p
	dk = -2147483648
	a6 = 0
a3:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	L = Fn7060(m, ad, dj, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	Fn7023(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		goto X
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dn
	if dn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if L != 0 {
		goto a4
	}
	q = 487
	goto g
a2:
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < df {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = df + 1
a5:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dg + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	dj = b + 8
	ad = au
	dk = 1
	a6 = at
	goto a3
a4:
	do = Fn7328(m, l0, L, b+28)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dp {
		goto Z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dq
	if dq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if do == 1 {
		goto a7
	}
	if do != 0 {
		d = 487
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dr {
		goto h
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ds
	if ds != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto h
a7:
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	N = b
	goto e
}
func Fn7408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, ei, b, c, bQ, ej, ek, bR, el, em, en, bS, eo, bm, ep, au int32
	var bT, bU, eq, er, es, bV, R, S, T, bW, av, bX, aw, et, bY, eu int32
	var ev, ew, ex, ey, bZ, y, af, ax, b0, ay, ez, b1, eA, eB, eC, eD int32
	var eE, b2, b3, b4, z, eF, b5, eG, b6, eH, eI, A, bn, b7, b8, eJ int32
	var eK, bo, bp, b9, ca, cb, cc, az, cd, ag, ce, eL, cf, cg, ch, ci int32
	var cj, bq, ck, cl, eM, eN, eO, cm, cn, eP, eQ, aU, eR, eS, aA, br int32
	var co, cp, eT, aB, cq, cr, eU, eV, eW, eX, cs, bs, eY, bt, ct, eZ int32
	var e0, cu, bu, cv, cw, cx, cy, bv, cz, bw, bx, by, d, bz, cA, aV int32
	var ah, U, V, e1, bA, cB, aW, aX, cC, cD, ai, aC, v, cE, e2, bB int32
	var e3, aD, cF, cG, e4, e5, e6, cH, B, e7, e8, aE, aF, cI, cJ, bC int32
	var bD, cK, cL, aY, H, W, aZ, e9, q, cM, cN, cO, cP, bE, fa, bF int32
	var fb, cQ, cR, cS, cT, fc, fd, fe, ff, fg, cU, fh, bG, a0, cV, fi int32
	var fj, fk, X, p, l, aj, aG, cW, cX, cY, fl, a1, cZ, c0, c1, aH int32
	var fm, c2, fn, fo, fp, fq, fr, c3, c4, a2, c5, c6, c7, c8, fs, w int32
	var aI, c9, a3, da, ft, fu, db, dc, dd, de, fv, fw, n, fx, fy, I int32
	var fz, df, fA, dg, fB, fC, x, bH, dh, di, fD, J, dj, bI, K, dk int32
	var bJ, fE, fF, fG, fH, aJ, dl, dm, dn, do, dp, dq, fI, fJ, bK, bL int32
	var dr, ds, dt, du, bM, dv, aK, dw, ak, dx, dy, dz, dA, a4, dB, dC int32
	var o, Y, al, aL, dD, dE, dF, fK, a5, dG, dH, bN, bO, a6, dI, dJ int32
	var bP, dK, fL, aM, a7, dL, dM, fM, dN, dO, dP, dQ, dR, aN, fN, dS int32
	var fO, fP, fQ, fR, fS, fT, fU, dT, dU, dV, a8, am, dW, dX, dY, dZ int32
	var fV, r, s, t, u, a9, ba, bb, bc, d0, d1, d2, d3, d4, L, N int32
	var O, P, C, d5, d6, bd, Z, an, ao, ap, aq, ar, d7, d8, aO, aP int32
	var aQ, aR, aS, d9, ea, D, E, F, G, eb, ec, i, j, k, be, bf int32
	var bg, bh, bi, bj, ed, ee, aa, ab, ac, ad, ae, ef, eg, e, g, f int32
	var h, fW, eh, aT, bk, bl, fX, as, at int32
	var fY float64
	_ = fg
	Q = 0
	ei = m.G0
	b = ei - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	bQ = b + 8
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ej {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	default:
		as = b
		at = Q
	}
f:
	m.G0 = as + 16
	return at
m:
	fX = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	as = bl
	at = fX
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(aT)+56)) = -1
	Fn7081(m, aT)
	a = m.M
	bl = bk
	goto m
a:
	fW = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if fW == 0 {
		aT = e
		bk = f
		goto i
	}
	Fn7332(m, 1)
	a = m.M
	eh = m.G1
	Fn7068(m, eh+18442, h, eh+1506)
	a = m.M
	aT = e
	bk = f
	goto i
j:
	if ae == 0 {
		e = aa
		g = ab
		f = ac
		h = ad
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ef {
		e = aa
		g = ab
		f = ac
		h = ad
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eg
	if eg != 0 {
		e = aa
		g = ab
		f = ac
		h = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	e = aa
	g = ab
	f = ac
	h = ad
	goto a
E:
	ed = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ed {
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ee
	if ee != 0 {
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto j
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aa = be
	ab = bf
	ac = bg
	ad = bh
	ae = bi
	goto j
b:
	if k == 0 {
		aa = l0
		ab = l1
		ac = b
		ad = i
		ae = j
		goto j
	}
	be = l0
	bf = l1
	bg = b
	bh = i
	bi = j
	bj = k
	goto E
e:
	if G == 0 {
		i = D
		j = E
		k = F
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eb {
		i = D
		j = E
		k = F
		goto b
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ec
	if ec != 0 {
		i = D
		j = E
		k = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = D
	j = E
	k = F
	goto b
n:
	d9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d9 {
		D = aO
		E = aP
		F = aR
		G = aS
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ea
	if ea != 0 {
		D = aO
		E = aP
		F = aR
		G = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	D = aO
	E = aP
	F = aR
	G = aS
	goto e
g:
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto F
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	if ap == 0 {
		D = an
		E = ao
		F = aq
		G = ar
		goto e
	}
	aO = an
	aP = ao
	aQ = ap
	aR = aq
	aS = ar
	goto n
d:
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		goto G
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	bd = 0
	if N == bd {
		D = L
		E = bd
		F = O
		G = P
		goto e
	}
	Z = N
	an = L
	ao = bd
	ap = bd
	aq = O
	ar = P
	goto g
H:
	d4 = 0
	L = d1
	N = d2
	O = d4
	P = d4
	C = d3
	goto d
o:
	d0 = 0
	if bc != 0 {
		L = a9
		N = d0
		O = ba
		P = bb
		C = bc
		goto d
	}
	D = a9
	E = d0
	F = ba
	G = bb
	goto e
c:
	a9 = r
	ba = u
	bb = s
	bc = t
	goto o
k:
	m.Env.PyErr_Clear(m)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		aT = l0
		bk = b
		goto i
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = dZ + 1
	aT = l0
	bk = b
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = aM
	m.Env.PyObject_GC_Track(m, a8)
	a = m.M
	as = b
	at = a8
	goto f
al:
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[63])))
	dT = m.Env.X_PyObject_GC_New(m, fU)
	a = m.M
	if dT != 0 {
		a8 = dT
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dU {
		as = b
		at = Q
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dV
	if dV != 0 {
		as = b
		at = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	as = b
	at = Q
	goto f
am:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dR == 0 {
		i = al
		j = Y
		k = o
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if aN == 0 {
		i = al
		j = Y
		k = o
		goto b
	}
	fN = m.G63
	dS = *(*int32)(unsafe.Add(a, uint32(fN)))
	if aN == dS {
		am = o
		goto k
	}
	fO = m.G22
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.G29
	if aN == fP {
		i = al
		j = Y
		k = o
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if aN == fR {
		i = al
		j = Y
		k = o
		goto b
	}
	fS = Fn7105(m, aN, dS)
	a = m.M
	if fS != 0 {
		am = o
		goto k
	}
	i = al
	j = Y
	k = o
	goto b
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bN
	if a6 == 0 {
		goto q
	}
	dI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dI {
		goto q
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dJ
	if dJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dK {
		aM = bP
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dK + 1
	fL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aM = fL
an:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bO
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a7 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dL {
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dM
	if dM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	fM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[58])))
	if dN == 0 {
		goto al
	}
	dO = m.G1
	dP = dN + -1
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[58]))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(dO+966500+dP<<2+2488)))
	m.Env.X_Py_NewReference(m, dQ)
	a = m.M
	a8 = dQ
	goto J
l:
	Y = 0
	al = 521
	aL = Fn7349(m, o)
	a = m.M
	if aL == Y {
		i = al
		j = Y
		k = o
		goto b
	}
	dD = Fn7328(m, l0, aL, b+12)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dE {
		goto K
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dF
	if dF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	if dD == 1 {
		goto ao
	}
	if dD != 0 {
		goto am
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = fK
	bO = o
	goto p
s:
	cA = l2
	aV = bw
	ah = bx
	U = by
	V = bz
t:
	switch aV {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c3 {
		goto L
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c4
	if c4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	if a2 == 0 {
		goto u
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c5 {
		goto u
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = c6
	if c6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	c7 = 0
	c8 = 519
	fs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = m.Env.PyList_AsTuple(m, fs)
	a = m.M
	if w != 0 {
		goto ar
	}
	a9 = c8
	ba = c7
	bb = 0
	bc = d
	goto o
v:
	eF = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[64])))
	eG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b6 == 0 {
		goto as
	}
	eH = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, z, b5)
	a = m.M
	A = eH
at:
	if A != 0 {
		goto au
	}
	bn = 0
	aO = 509
	aP = bn
	aQ = z
	aR = bn
	aS = bn
	goto n
M:
	bw = 2
	bx = bW
	by = R
	d = S
	bz = T
	goto s
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b4
	if l2 != 0 {
		o = b3
		goto l
	}
	i = 522
	j = b4
	k = b3
	goto b
aj:
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	if l2 != 0 {
		goto av
	}
	ax = 521
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b0 == 0 {
		i = ax
		j = af
		k = y
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if ay == 0 {
		i = ax
		j = af
		k = y
		goto b
	}
	ez = m.G63
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if ay == b1 {
		am = y
		goto k
	}
	eA = m.G22
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.G29
	if ay == eB {
		i = ax
		j = af
		k = y
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if ay == eD {
		i = ax
		j = af
		k = y
		goto b
	}
	eE = Fn7105(m, ay, b1)
	a = m.M
	if eE == 0 {
		i = ax
		j = af
		k = y
		goto b
	}
	am = y
	goto k
ai:
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l2 != 0 {
		goto aw
	}
	av = 518
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bX == 0 {
		r = av
		s = R
		t = S
		u = T
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if aw == 0 {
		r = av
		s = R
		t = S
		u = T
		goto c
	}
	et = m.G63
	bY = *(*int32)(unsafe.Add(a, uint32(et)))
	if aw == bY {
		goto M
	}
	eu = m.G22
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.G29
	if aw == ev {
		r = av
		s = R
		t = S
		u = T
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if aw == ex {
		r = av
		s = R
		t = S
		u = T
		goto c
	}
	ey = Fn7105(m, aw, bY)
	a = m.M
	if ey == 0 {
		r = av
		s = R
		t = S
		u = T
		goto c
	}
	goto M
ah:
	ek = m.G5
	if l2 == ek {
		goto ax
	}
	bR = 506
	if l2 == 0 {
		e = l0
		g = l1
		f = b
		h = bR
		goto a
	}
	el = m.G1
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	m.Env.PyErr_SetString(m, en, el+34790)
	a = m.M
	e = l0
	g = l1
	f = b
	h = bR
	goto a
ax:
	bS = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[59])))
	bm = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[65])))
	ep = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, eo, bm, ep)
	a = m.M
	if au == 0 {
		goto ay
	}
	bT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bT {
		z = au
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bT + 1
	z = au
	goto v
ay:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto N
	}
	eq = m.G11
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bU, er)
	a = m.M
	if es != 0 {
		goto az
	}
	e = l0
	g = l1
	f = b
	h = 509
	goto a
N:
	bV = Fn7071(m, bm)
	a = m.M
	if bV != 0 {
		z = bV
		goto v
	}
	e = l0
	g = l1
	f = b
	h = 509
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aw:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ + 1
aA:
	bw = 1
	bx = bW
	by = R
	d = S
	bz = T
	goto s
av:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b2 {
		bN = l2
		bO = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b2 + 1
	bN = l2
	bO = y
	goto p
as:
	eI = m.Env.PyObject_GetAttr(m, z, b5)
	a = m.M
	A = eI
	goto at
au:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	eJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eK = m.G43
	if eJ == eK {
		goto aB
	}
	az = A
	cd = b + 8
	ag = 0
	ce = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	eL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	cf = Fn7060(m, az, cd, ce)
	a = m.M
	if ag == 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	if cf != 0 {
		goto aD
	}
	e = l0
	g = l1
	f = b
	h = 509
	goto a
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b9 + 1
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ca + 1
aF:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto Q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	az = bo
	cd = b + 4
	ag = bp
	ce = 2
	goto aC
aD:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf
	ck = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
R:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eO = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[66])))
	cm = Fn7354(m, eN, eO)
	a = m.M
	if !(0 <= cm) {
		e = l0
		g = l1
		f = b
		h = 510
		goto a
	}
	if cm == 0 {
		goto aG
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eQ
	aU = 511
	eR = m.G25
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aA = Fn7060(m, eS, b+8, -2147483647)
	a = m.M
	if aA == cn {
		e = l0
		g = l1
		f = b
		h = aU
		goto a
	}
	br = 0
	Fn7104(m, aA, br, br, br)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < co {
		e = l0
		g = l1
		f = b
		h = aU
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp
	if cp != 0 {
		e = l0
		g = l1
		f = b
		h = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = l0
	g = l1
	f = b
	h = aU
	goto a
aG:
	eT = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[66])))
	if aB == cq {
		goto aH
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eU = m.G36
	if cr != eU {
		goto aI
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	bs = eV & 1
S:
	if bs == 0 {
		goto x
	}
aH:
	eY = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[68])))
	ct = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ct {
		cu = bt
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ct + 1
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[68])))
	cu = e0
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	cx = 0
	cy = m.Env.PyList_New(m, cx)
	a = m.M
	if cy != 0 {
		goto aK
	}
	e = l0
	g = l1
	f = b
	h = 516
	goto a
aI:
	eW = m.G35
	if cr == eW {
		fY = *(*float64)(unsafe.Add(a, uint32(aB)+8))
		bs = base.F64_eq(fY, float64(0))
		goto S
	}
	eX = m.Env.PyObject_RichCompare(m, aB, cq, int32(2))
	a = m.M
	cs = Fn7059(m, eX)
	a = m.M
	if 0 <= cs {
		bs = cs
		goto S
	}
	e = l0
	g = l1
	f = b
	h = 513
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cy
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cz + 1
aL:
	bw = 0
	bx = cx
	by = Q
	d = bv
	bz = Q
	goto s
aM:
	cA = fl
	aV = 1
	ah = X
	U = p
	V = l
	goto t
y:
	aV = 0
	U = w
	goto t
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto T
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[61])))
	n = Fn7058(m, fw)
	a = m.M
	if n != 0 {
		goto aO
	}
	e = l0
	g = l1
	f = b
	h = 521
	goto a
aP:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c1 == 0 {
		r = aj
		s = p
		t = d
		u = l
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if aH == 0 {
		r = aj
		s = p
		t = d
		u = l
		goto c
	}
	fm = m.G63
	c2 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if aH == c2 {
		goto aQ
	}
	fn = m.G22
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.G29
	if aH == fo {
		r = aj
		s = p
		t = d
		u = l
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if aH == fq {
		r = aj
		s = p
		t = d
		u = l
		goto c
	}
	fr = Fn7105(m, aH, c2)
	a = m.M
	if fr == 0 {
		r = aj
		s = p
		t = d
		u = l
		goto c
	}
aQ:
	aV = 2
	ah = X
	U = p
	V = l
	goto t
aR:
	r = 518
	s = U
	t = d
	u = V
	goto c
h:
	aj = 518
	aG = Fn7349(m, l)
	a = m.M
	if aG == 0 {
		r = aj
		s = p
		t = d
		u = l
		goto c
	}
	cW = Fn7328(m, l0, aG, b+12)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		goto U
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cY
	if cY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	if cW == 1 {
		goto aS
	}
	if cW != 0 {
		goto aP
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto aM
aq:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cA
	Fn7023(m, fi)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fk = Fn7363(m, U, fj)
	a = m.M
	if fk != 0 {
		goto aR
	}
	X = ah
	p = U
	l = V
	goto h
ap:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e1 <= ah {
		goto aN
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d+ah<<2+16)))
	cB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cB + 1
aT:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	aX = ah + 1
	if aW == 0 {
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
z:
	ai = 518
	aC = 0
	v = m.Env.PyList_New(m, aC)
	a = m.M
	if v == aC {
		d1 = ai
		d2 = aC
		d3 = d
		goto H
	}
	cE = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[59])))
	bB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[61])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bB, e3)
	a = m.M
	if aD == 0 {
		goto aU
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cF {
		B = aD
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cF + 1
	B = aD
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e8 = m.G43
	if e7 == e8 {
		goto aV
	}
	aY = -2147483647
	H = 0
	W = B
	aZ = bQ
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e9
	q = Fn7060(m, W, aZ, aY)
	a = m.M
	if H == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto W
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	bE = 0
	if q != 0 {
		goto aW
	}
	L = ai
	N = 0
	O = bE
	P = v
	C = d
	goto d
aV:
	aE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cI {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cI + 1
aX:
	cJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cJ + 1
aY:
	bC = 2
	bD = b + 4
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		aY = bC
		H = aF
		W = aE
		aZ = bD
		goto A
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		aY = bC
		H = aF
		W = aE
		aZ = bD
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aY = bC
	H = aF
	W = aE
	aZ = bD
	goto A
aZ:
	L = ai
	N = aC
	O = 0
	P = v
	C = d
	goto d
aU:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto X
	}
	e4 = m.G11
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cG, e5)
	a = m.M
	if e6 != 0 {
		goto a0
	}
	L = ai
	N = aC
	O = 0
	P = v
	C = d
	goto d
X:
	cH = Fn7071(m, bB)
	a = m.M
	if cH == 0 {
		goto aZ
	}
	B = cH
	goto V
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aW:
	fa = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[60])))
	if bF != fb {
		goto a1
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if cQ <= 1073741823 {
		goto a2
	}
	X = aX
	p = v
	l = q
	goto h
Y:
	if 1073741823 < bG {
		X = aX
		p = v
		l = a0
		goto h
	}
	cV = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		X = aX
		p = v
		l = a0
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	X = aX
	p = v
	l = a0
	goto h
a1:
	cS = *(*int32)(unsafe.Add(a, uint32(bF)+40))
	if cS == 0 {
		goto a3
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if cT != 0 {
		goto a4
	}
a3:
	fc = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	fd = m.G1
	fe = m.G10
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, fd+30653, b)
	a = m.M
	L = ai
	N = q
	O = bE
	P = v
	C = d
	goto d
a2:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	bG = cR
	a0 = q
	goto Y
a4:
	cU = m.T0[cT].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if cU == 0 {
		L = ai
		N = q
		O = bE
		P = v
		C = d
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = fh
	a0 = cU
	goto Y
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a1 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bl = b
	goto m
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if c9 <= a3 {
		goto Z
	}
	if a3 <= c9>>1 {
		goto Z
	}
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = da + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = a3 + 1
	ft = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(ft+a3<<2))) = w
a6:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto y
Z:
	fu = m.Env.PyList_Append(m, aI, w)
	a = m.M
	if fu == -1 {
		a9 = c8
		ba = c7
		bb = w
		bc = d
		goto o
	}
	goto a6
aO:
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[69])))
	I = Fn7058(m, fy)
	a = m.M
	if I == 0 {
		be = l0
		bf = l1
		bg = b
		bh = 521
		bi = 0
		bj = n
		goto E
	}
	fz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[70])))
	fA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if dg == 0 {
		goto a7
	}
	fB = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, I, df)
	a = m.M
	x = fB
a8:
	if x != 0 {
		goto a9
	}
	bH = 0
	Z = I
	an = 521
	ao = bH
	ap = bH
	aq = n
	ar = bH
	goto g
a7:
	fC = m.Env.PyObject_GetAttr(m, I, df)
	a = m.M
	x = fC
	goto a8
a9:
	dh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dh {
		goto aa
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = di
	if di != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = m.Env.PySequence_Tuple(m, fD)
	a = m.M
	if J == 0 {
		dj = 0
		aO = 521
		aP = dj
		aQ = x
		aR = n
		aS = dj
		goto n
	}
	bI = 521
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		dk = 0
		Z = J
		an = bI
		ao = dk
		ap = x
		aq = n
		ar = dk
		goto g
	}
	bJ = 0
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[71])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fH = m.Env.PyDict_SetItem(m, K, fF, fG)
	a = m.M
	if fH < bJ {
		Z = J
		an = bI
		ao = K
		ap = x
		aq = n
		ar = bJ
		goto g
	}
	aJ = Fn7108(m, x, J, K)
	a = m.M
	if aJ == 0 {
		Z = J
		an = bI
		ao = K
		ap = x
		aq = n
		ar = bJ
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dn {
		goto ac
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = do
	if do != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto ad
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	fI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fJ = m.G43
	if fI == fJ {
		goto ba
	}
	bM = 0
	dv = bQ
	aK = n
	dw = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	ak = Fn7060(m, aK, dv, dw)
	a = m.M
	Fn7023(m, bM)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
af:
	if ak != 0 {
		goto bc
	}
	e = l0
	g = l1
	f = b
	h = 521
	goto a
ba:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dr {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dr + 1
bd:
	ds = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ds {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ds + 1
be:
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = du
	if du != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	bM = bL
	dv = b + 4
	aK = bK
	dw = 2
	goto bb
bc:
	a4 = Fn7351(m, ak)
	a = m.M
	if a4 == 0 {
		d1 = 521
		d2 = 0
		d3 = ak
		goto H
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dB {
		o = a4
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dC
	if dC != 0 {
		o = a4
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	o = a4
	goto l
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a5 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dG {
		goto D
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dH
	if dH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bl = b
	goto m
}
func Fn9566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, cS, c, cT, O, P, ai, Q, cU, cV, s, H, cW, cX, cY, I int32
	var aj, b, ak, al, am, cZ, an, c0, J, c1, c2, c3, ao, ap, c4, aq int32
	var ar, c5, as, c6, at, c7, c8, c9, da, au, db, av, dc, aw, dd, de int32
	var df, dg, ax, ay, dh, R, di, y, az, aA, dj, dk, dl, aB, e, dm int32
	var aC, dn, aD, do, dp, f, aE, aF, dq, dr, S, T, aG, aH, aI, aJ int32
	var w, z, aK, aL, U, t, aM, aN, aO, aP, ds, aQ, dt, aR, du, dv int32
	var aS, aT, aU, aV, u, dw, aW, dx, aX, dy, dz, aY, aZ, a0, a1, dA int32
	var a2, dB, a3, dC, dD, dE, dF, a4, a5, a6, a7, dG, a8, dH, dI, a9 int32
	var dJ, ba, dK, bb, dL, dM, dN, dO, bc, V, dP, dQ, g, dR, bd, dS int32
	var be, dT, dU, h, K, bf, dV, dW, W, X, bg, bh, bi, bj, Y, bk int32
	var A, bl, dX, dY, n, bm, bn, dZ, bo, d0, bp, d1, d2, o, bq, br int32
	var d3, bs, d4, bt, d5, d6, bu, bv, bw, d7, bx, d8, by, d9, ea, eb int32
	var ec, bz, bA, bB, ed, ee, p, ef, bC, eg, bD, eh, ei, i, bE, bF int32
	var ej, ek, Z, aa, bG, bH, bI, bJ, bK, B, ab, bL, bM, C, bN, bO int32
	var el, em, L, bP, bQ, bR, bS, bT, bU, en, bV, eo, bW, ep, eq, er int32
	var es, bX, bY, bZ, b0, et, b1, eu, ev, b2, ew, b3, ex, b4, ey, ez int32
	var eA, eB, b5, eC, b6, eD, b7, eE, eF, eG, eH, b8, eI, b9, eJ, ca int32
	var eK, eL, eM, eN, cb, eO, cc, eP, cd, eQ, eR, eS, eT, ce, eU, eV int32
	var q, eW, cf, eX, cg, eY, eZ, j, ch, ci, e0, e1, ac, ad, cj, ck int32
	var cl, cm, cn, D, ae, co, cp, v, cq, cr, e2, cs, e3, ct, e4, e5 int32
	var cu, cv, cw, e6, cx, e7, cy, e8, e9, fa, fb, cz, fc, cA, fd, cB int32
	var fe, ff, fg, fh, cC, cD, cE, cF, cG, cH, k, l, r, cI, cJ, cK int32
	var cL, E, F, cM, cN, af, ag, d, cO, x, N, cP, cQ, cR, G int32
	var fi int64
	_, _ = cY, c3
	ah = 0
	cS = m.G0
	c = cS - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	cT = m.G1
	fi = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fi
	if l3 == ah {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 104311
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J + 125401
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, J+124823, c)
	a = m.M
b:
	cR = m.G1
	Fn9193(m, cR+102541, 423, cR+967)
	a = m.M
	G = 0
d:
	m.G0 = c + 64
	return G
i:
	ar = 0
	if ar <= aq {
		goto M
	}
	d = 424
a:
	cO = m.G1
	Fn9193(m, cO+102541, d, cO+967)
	a = m.M
	x = ar
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if N == 0 {
		G = x
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		G = x
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		G = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	G = x
	goto d
N:
	c4 = m.Env.PyObject_SetAttr(m, b, am, al)
	a = m.M
	aq = c4
	goto i
O:
	if s == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
e:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[73])))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[74])))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if an == 0 {
		goto N
	}
	c0 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, b, am, al)
	a = m.M
	aq = c0
	goto i
g:
	if l2 != 1 {
		goto L
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	b = I
	goto e
h:
	Q = 0
	cU = m.G1
	cV = Fn9492(m, l3, l1+l2<<2, c+56, Q, c+52, l2, O, cU+104311, Q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cV < Q {
		goto O
	}
	if l2 != 0 {
		b = s
		goto e
	}
	if s != 0 {
		b = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 104311
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 125401
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, H+124823, c+32)
	a = m.M
	goto b
K:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	goto h
M:
	c5 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[75])))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c6)+76))
	if at == 0 {
		goto R
	}
	c7 = m.G30
	c8 = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, b, as, c7)
	a = m.M
	au = c8
S:
	if 0 <= au {
		goto T
	}
	d = 425
	goto a
R:
	c9 = m.G30
	da = m.Env.PyObject_SetAttr(m, b, as, c9)
	a = m.M
	au = da
	goto S
T:
	db = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[76])))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if aw == 0 {
		goto U
	}
	dd = m.G30
	de = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, b, av, dd)
	a = m.M
	ax = de
V:
	if 0 <= ax {
		goto W
	}
	d = 426
	goto a
U:
	df = m.G30
	dg = m.Env.PyObject_SetAttr(m, b, av, df)
	a = m.M
	ax = dg
	goto V
W:
	ay = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[77])))
	R = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[78])))
	di = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dh, R, di)
	a = m.M
	if y == 0 {
		goto X
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		e = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
	e = y
k:
	dm = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[79])))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aD == 0 {
		goto Y
	}
	do = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	f = do
Z:
	if f != 0 {
		goto aa
	}
	E = e
	F = 427
l:
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		d = F
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		d = F
		goto a
	}
	af = E
	ag = F
m:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	d = ag
	goto a
X:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto n
	}
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, aA, dk)
	a = m.M
	if dl != 0 {
		goto ab
	}
	d = 427
	goto a
n:
	aB = Fn9213(m, R)
	a = m.M
	if aB != 0 {
		e = aB
		goto k
	}
	d = 427
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
Y:
	dp = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	f = dp
	goto Z
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = m.G43
	if dq == dr {
		goto ac
	}
	w = 0
	z = f
	aK = c + 60
	aL = -2147483648
ad:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	t = Fn9203(m, z, aK, aL, U)
	a = m.M
	if w == U {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if t != 0 {
		goto ae
	}
	d = 427
	goto a
ac:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
af:
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	w = T
	z = S
	aK = c + 56
	aL = 1
	goto ad
ae:
	ds = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[80])))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if aR == 0 {
		goto ah
	}
	du = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, b, aQ, t)
	a = m.M
	aS = du
ai:
	aT = 0
	if aT <= aS {
		goto aj
	}
	k = aT
	l = 427
	r = t
c:
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if k == 0 {
		d = l
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		d = l
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL == 0 {
		af = k
		ag = l
		goto m
	}
	d = l
	goto a
ah:
	dv = m.Env.PyObject_SetAttr(m, b, aQ, t)
	a = m.M
	aS = dv
	goto ai
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		d = 428
		goto a
	}
	dw = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[81])))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if aX == 0 {
		goto ak
	}
	dy = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, b, aW, u)
	a = m.M
	aY = dy
al:
	aZ = 0
	if aZ <= aY {
		goto am
	}
	k = aZ
	l = 428
	r = u
	goto c
ak:
	dz = m.Env.PyObject_SetAttr(m, b, aW, u)
	a = m.M
	aY = dz
	goto al
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto t
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	dA = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[82])))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dB)+76))
	if a3 == 0 {
		goto an
	}
	dC = m.G5
	dD = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, b, a2, dC)
	a = m.M
	a4 = dD
ao:
	if 0 <= a4 {
		goto ap
	}
	d = 429
	goto a
an:
	dE = m.G5
	dF = m.Env.PyObject_SetAttr(m, b, a2, dE)
	a = m.M
	a4 = dF
	goto ao
ap:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[73])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[83])))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if a8 == 0 {
		goto aq
	}
	dH = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, b, a7, a6)
	a = m.M
	a9 = dH
ar:
	if 0 <= a9 {
		goto as
	}
	d = 430
	goto a
aq:
	dI = m.Env.PyObject_SetAttr(m, b, a7, a6)
	a = m.M
	a9 = dI
	goto ar
as:
	dJ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[84])))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bb == 0 {
		goto at
	}
	dL = m.G5
	dM = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, b, ba, dL)
	a = m.M
	bc = dM
au:
	if 0 <= bc {
		goto av
	}
	d = 433
	goto a
at:
	dN = m.G5
	dO = m.Env.PyObject_SetAttr(m, b, ba, dN)
	a = m.M
	bc = dO
	goto au
av:
	V = 434
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[85])))
	g = Fn9197(m, dQ)
	a = m.M
	if g == 0 {
		d = V
		goto a
	}
	dR = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[86])))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if be == 0 {
		goto aw
	}
	dT = m.T0[be].(func(*base.Module, int32, int32) int32)(m, g, bd)
	a = m.M
	h = dT
ax:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto ay
	}
	if 1073741823 < K {
		goto u
	}
	bf = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	dV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = m.G43
	if dV == dW {
		goto az
	}
	Y = 0
	bk = c + 60
	A = h
	bl = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dY
	n = Fn9203(m, A, bk, bl, 0)
	a = m.M
	Fn9145(m, Y)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if n == 0 {
		d = V
		goto a
	}
	dZ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[88])))
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bp == 0 {
		goto aB
	}
	d1 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, n, bo)
	a = m.M
	o = d1
aC:
	if o != 0 {
		goto aD
	}
	k = 0
	l = 434
	r = n
	goto c
aw:
	dU = m.Env.PyObject_GetAttr(m, g, bd)
	a = m.M
	h = dU
	goto ax
w:
	k = 0
	l = bB
	r = b
	goto c
ay:
	if 1073741823 < K {
		d = V
		goto a
	}
	cG = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	cH = 434
	if cG != 0 {
		d = cH
		goto a
	}
	af = g
	ag = cH
	goto m
az:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bg + 1
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bh + 1
aF:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	Y = X
	bk = c + 56
	A = W
	bl = 2
	goto aA
aB:
	d2 = m.Env.PyObject_GetAttr(m, n, bo)
	a = m.M
	o = d2
	goto aC
aD:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	d3 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[89])))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d4)+76))
	if bt == 0 {
		goto aG
	}
	d5 = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, b, bs, o)
	a = m.M
	bu = d5
aH:
	if 0 <= bu {
		goto aI
	}
	E = o
	F = 434
	goto l
aG:
	d6 = m.Env.PyObject_SetAttr(m, b, bs, o)
	a = m.M
	bu = d6
	goto aH
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	d7 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[90])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	if by == 0 {
		goto aJ
	}
	d9 = m.G5
	ea = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, b, bx, d9)
	a = m.M
	bz = ea
aK:
	if 0 <= bz {
		goto aL
	}
	d = 435
	goto a
aJ:
	eb = m.G5
	ec = m.Env.PyObject_SetAttr(m, b, bx, eb)
	a = m.M
	bz = ec
	goto aK
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
aM:
	bB = 436
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[91])))
	p = Fn9197(m, ee)
	a = m.M
	if p == 0 {
		goto w
	}
	ef = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[92])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bD == 0 {
		goto aN
	}
	eh = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, p, bC)
	a = m.M
	i = eh
aO:
	if i != 0 {
		goto aP
	}
	k = p
	l = bB
	r = b
	goto c
aN:
	ei = m.Env.PyObject_GetAttr(m, p, bC)
	a = m.M
	i = ei
	goto aO
aP:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ek = m.G43
	if ej == ek {
		goto aQ
	}
	bK = c + 60
	B = i
	ab = 0
	bL = -2147483648
aR:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	C = Fn9203(m, B, bK, bL, bM)
	a = m.M
	Fn9145(m, ab)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if C == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	L = m.Env.PyObject_VectorcallMethod(m, em, c+56, int32(-2147483646), int32(0))
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bP {
		goto C
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	if bQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if L != 0 {
		goto aS
	}
	d = 436
	goto a
aQ:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bG {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG + 1
aT:
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bH {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH + 1
aU:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bK = c + 56
	B = Z
	ab = aa
	bL = 1
	goto aR
aS:
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	en = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[94])))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eo)+76))
	if bW == 0 {
		goto aV
	}
	ep = m.G5
	eq = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, b, bV, ep)
	a = m.M
	bX = eq
aW:
	if 0 <= bX {
		goto aX
	}
	d = 438
	goto a
aV:
	er = m.G5
	es = m.Env.PyObject_SetAttr(m, b, bV, er)
	a = m.M
	bX = es
	goto aW
aX:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[95])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[96])))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(et)+76))
	if b1 == 0 {
		goto aY
	}
	eu = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, b, b0, bZ)
	a = m.M
	b2 = eu
aZ:
	if 0 <= b2 {
		goto a0
	}
	d = 441
	goto a
aY:
	ev = m.Env.PyObject_SetAttr(m, b, b0, bZ)
	a = m.M
	b2 = ev
	goto aZ
a0:
	ew = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[97])))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ex)+76))
	if b4 == 0 {
		goto a1
	}
	ey = m.G5
	ez = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, b, b3, ey)
	a = m.M
	b5 = ez
a2:
	if 0 <= b5 {
		goto a3
	}
	d = 442
	goto a
a1:
	eA = m.G5
	eB = m.Env.PyObject_SetAttr(m, b, b3, eA)
	a = m.M
	b5 = eB
	goto a2
a3:
	eC = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[98])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if b7 == 0 {
		goto a4
	}
	eE = m.G5
	eF = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b, b6, eE)
	a = m.M
	b8 = eF
a5:
	if 0 <= b8 {
		goto a6
	}
	d = 443
	goto a
a4:
	eG = m.G5
	eH = m.Env.PyObject_SetAttr(m, b, b6, eG)
	a = m.M
	b8 = eH
	goto a5
a6:
	eI = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[99])))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eJ)+76))
	if ca == 0 {
		goto a7
	}
	eK = m.G30
	eL = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b, b9, eK)
	a = m.M
	cb = eL
a8:
	if 0 <= cb {
		goto a9
	}
	d = 444
	goto a
a7:
	eM = m.G30
	eN = m.Env.PyObject_SetAttr(m, b, b9, eM)
	a = m.M
	cb = eN
	goto a8
a9:
	eO = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[100])))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if cd == 0 {
		goto ba
	}
	eQ = m.G5
	eR = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, b, cc, eQ)
	a = m.M
	ce = eR
bb:
	if 0 <= ce {
		goto bc
	}
	d = 445
	goto a
ba:
	eS = m.G5
	eT = m.Env.PyObject_SetAttr(m, b, cc, eS)
	a = m.M
	ce = eT
	goto bb
bc:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[101])))
	q = Fn9197(m, eV)
	a = m.M
	if q == 0 {
		d = 449
		goto a
	}
	eW = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[102])))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cg == 0 {
		goto bd
	}
	eY = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, q, cf)
	a = m.M
	j = eY
be:
	if j != 0 {
		goto bf
	}
	k = 0
	l = 449
	r = q
	goto c
bd:
	eZ = m.Env.PyObject_GetAttr(m, q, cf)
	a = m.M
	j = eZ
	goto be
bf:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		goto G
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e1 = m.G43
	if e0 == e1 {
		goto bg
	}
	cn = c + 60
	D = j
	ae = 0
	co = -2147483648
bh:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ae
	v = Fn9203(m, D, cn, co, cp)
	a = m.M
	Fn9145(m, ae)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if v != 0 {
		goto bi
	}
	d = 449
	goto a
bg:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj + 1
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck + 1
bk:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto I
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cn = c + 56
	D = ac
	ae = ad
	co = 1
	goto bh
bi:
	e2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[103])))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e3)+76))
	if ct == 0 {
		goto bl
	}
	e4 = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, b, cs, v)
	a = m.M
	cu = e4
bm:
	if 0 <= cu {
		goto bn
	}
	E = v
	F = 449
	goto l
bl:
	e5 = m.Env.PyObject_SetAttr(m, b, cs, v)
	a = m.M
	cu = e5
	goto bm
bn:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto J
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	e6 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[104])))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e7)+76))
	if cy == 0 {
		goto bo
	}
	e8 = m.G30
	e9 = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, b, cx, e8)
	a = m.M
	cz = e9
bp:
	if 0 <= cz {
		goto bq
	}
	d = 451
	goto a
bo:
	fa = m.G30
	fb = m.Env.PyObject_SetAttr(m, b, cx, fa)
	a = m.M
	cz = fb
	goto bp
bq:
	fc = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[105])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if cB == 0 {
		goto br
	}
	fe = m.G30
	ff = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, b, cA, fe)
	a = m.M
	cC = ff
bs:
	if 0 <= cC {
		goto bt
	}
	d = 453
	goto a
br:
	fg = m.G30
	fh = m.Env.PyObject_SetAttr(m, b, cA, fg)
	a = m.M
	cC = fh
	goto bs
bt:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		x = cD
		goto j
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	x = cF
	goto j
}
func Fn9596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bZ, eP, b, d, eQ, eR, b0, eS, eT, eU, eV, b1, bp, eW, b2, eX int32
	var eY, eZ, e0, b3, e1, b4, bq, e2, b5, e3, e4, A, b6, b7, b8, b9 int32
	var ca, e5, e6, cb, br, e7, cc, e8, e9, l, fa, fb, fc, cd, ce, cf int32
	var fd, aI, bs, cg, aJ, fe, ch, bt, ff, ci, fg, fh, u, cj, ck, cl int32
	var fi, fj, aK, cm, bu, cn, co, cp, cq, cr, cs, fk, bv, fl, ah, ct int32
	var cu, fm, fn, fo, cv, cw, v, fp, cx, fq, cy, fr, fs, f, cz, cA int32
	var cB, cC, p, cD, x, cE, cF, bw, cG, ft, fu, bx, cH, aL, cI, cJ int32
	var W, cK, cL, fv, fw, B, cM, cN, fx, by, fy, bz, cO, cP, aM, cQ int32
	var cR, cS, q, bA, cT, cU, cV, r, X, fz, fA, fB, fC, fD, cW, bB int32
	var fE, fF, cX, fG, fH, fI, fJ, cY, ai, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, aN, c8, c9, fK, aO, fL, da, db, aP, bC, fM, fN, fO, dc int32
	var dd, fP, fQ, n, de, fR, fS, df, dg, dh, aQ, di, fT, dj, fU, bD int32
	var aR, aS, aT, dk, c, aU, aj, s, fV, fW, dl, fX, bE, dm, bF, dn int32
	var do, bG, bH, dp, dq, fY, fZ, f0, dr, ds, dt, du, f1, e, C, dv int32
	var f2, f3, dw, dx, aV, dy, f4, dz, bI, dA, dB, ak, f5, f6, f7, f8 int32
	var bJ, dC, dD, dE, f9, ga, gb, aW, dF, bK, dG, dH, dI, bL, al, am int32
	var dJ, dK, t, dL, dM, gc, bM, y, an, dN, gd, ge, dO, dP, dQ, dR int32
	var dS, ao, ap, aX, dT, dU, aY, dV, dW, gf, gg, bN, aZ, bO, dX, bP int32
	var dY, gh, dZ, bQ, d0, gi, o, d1, k, gj, d2, a0, gk, a1, gl, gm int32
	var gn, d3, Y, a2, gp, gq, Z, d4, d5, d6, gr, gs, gt, d7, d8, d9 int32
	var gu, gv, gw, gx, ea, gy, gz, gA, gB, gC, gD, a3, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, gE, el, em, gF, gG, gH, en, w, aq, ar int32
	var as, eo, ep, eq, bR, D, E, F, G, H, er, es, a4, et, eu, ev int32
	var ew, ex, ey, a5, a6, a7, a8, a9, ez, z, aa, ab, ac, ad, ae, af int32
	var eA, eB, bS, bT, bU, bV, bW, bX, I, J, K, L, N, O, eC, eD int32
	var at, au, av, aw, ax, ay, az, aA, ba, bb, bc, bd, be, bf, bg, bh int32
	var eE, eF, aB, aC, aD, aE, aF, aG, aH, bi, bj, bk, bl, bm, bn, bo int32
	var eG, eH, P, Q, R, S, T, U, eI, eJ, eK, eL, g, i, h, j int32
	var gI, eM, V, ag, bY, gJ, eN, eO int32
	_, _, _ = f8, gb, gH
	bZ = 0
	eP = m.G0
	b = eP - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eQ {
	case 0:
		goto am
	case 1:
		goto an
	default:
		eN = b
		eO = bZ
	}
ao:
	m.G0 = eN + 64
	return eO
z:
	gJ = *(*int32)(unsafe.Add(a, uint32(bY)+60))
	eN = bY
	eO = gJ
	goto ao
c:
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = -1
	Fn9221(m, V)
	a = m.M
	bY = ag
	goto z
a:
	gI = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if gI == 0 {
		V = g
		ag = h
		goto c
	}
	eM = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, eM+25533, j, eM+967)
	a = m.M
	V = g
	ag = h
	goto c
h:
	if S == 0 {
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eI {
		goto o
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eJ
	if eJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if U == 0 {
		g = P
		i = Q
		h = R
		j = T
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eK {
		g = P
		i = Q
		h = R
		j = T
		goto a
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eL
	if eL != 0 {
		g = P
		i = Q
		h = R
		j = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	g = P
	i = Q
	h = R
	j = T
	goto a
A:
	eG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eG {
		P = bi
		Q = bj
		R = bk
		S = bl
		T = bn
		U = bo
		goto h
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eH
	if eH != 0 {
		P = bi
		Q = bj
		R = bk
		S = bl
		T = bn
		U = bo
		goto h
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	P = bi
	Q = bj
	R = bk
	S = bl
	T = bn
	U = bo
	goto h
i:
	if aF == 0 {
		P = aB
		Q = aC
		R = aD
		S = aE
		T = aG
		U = aH
		goto h
	}
	bi = aB
	bj = aC
	bk = aD
	bl = aE
	bm = aF
	bn = aG
	bo = aH
	goto A
B:
	eE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eE {
		aB = ba
		aC = bb
		aD = bc
		aE = bd
		aF = be
		aG = bf
		aH = bh
		goto i
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eF
	if eF != 0 {
		aB = ba
		aC = bb
		aD = bc
		aE = bd
		aF = be
		aG = bf
		aH = bh
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aB = ba
	aC = bb
	aD = bc
	aE = bd
	aF = be
	aG = bf
	aH = bh
	goto i
j:
	if az == 0 {
		aB = at
		aC = au
		aD = av
		aE = aw
		aF = ax
		aG = ay
		aH = aA
		goto i
	}
	ba = at
	bb = au
	bc = av
	bd = aw
	be = ax
	bf = ay
	bg = az
	bh = aA
	goto B
f:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		at = l0
		au = l1
		av = b
		aw = I
		ax = J
		ay = K
		az = N
		aA = O
		goto j
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		at = l0
		au = l1
		av = b
		aw = I
		ax = J
		ay = K
		az = N
		aA = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	at = l0
	au = l1
	av = b
	aw = I
	ax = J
	ay = K
	az = N
	aA = O
	goto j
C:
	if bV == 0 {
		at = l0
		au = l1
		av = b
		aw = bS
		ax = bT
		ay = bU
		az = bW
		aA = bX
		goto j
	}
	I = bS
	J = bT
	K = bU
	L = bV
	N = bW
	O = bX
	goto f
d:
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto D
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eB
	if eB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	bS = ae
	bT = ab
	bU = aa
	bV = ac
	bW = ad
	bX = af
	goto C
k:
	ez = 0
	z = a5
	aa = a6
	ab = a7
	ac = a8
	ad = a9
	ae = ez
	af = ez
	goto d
E:
	a5 = ev
	a6 = ew
	a7 = 0
	a8 = ex
	a9 = ey
	goto k
F:
	ev = et
	ew = eu
	ex = 0
	ey = 0
	goto E
G:
	a4 = 0
	I = a4
	J = a4
	K = er
	L = es
	N = a4
	O = a4
	goto f
b:
	a5 = D
	a6 = E
	a7 = F
	a8 = G
	a9 = H
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fL
	da = b + 52
	db = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[106])))
	bC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[107])))
	if bC != fM {
		goto ap
	}
	dc = 24
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(aP+dc)))
	if dd == 0 {
		goto H
	}
	fP = m.T0[dd].(func(*base.Module, int32, int32, int32, int32) int32)(m, aP, da, -2147483646, 0)
	a = m.M
	n = fP
ar:
	if n != 0 {
		goto as
	}
	g = l0
	i = l1
	h = b
	j = 591
	goto a
q:
	fp = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[108])))
	fq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cy == 0 {
		goto at
	}
	fr = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, v, cx)
	a = m.M
	f = fr
au:
	cz = 587
	if f == 0 {
		er = cz
		es = v
		goto G
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto I
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cB
	if cB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	cC = 0
	p = m.Env.PyList_New(m, cC)
	a = m.M
	if p != 0 {
		goto av
	}
	cD = 0
	ba = l0
	bb = l1
	bc = b
	bd = cD
	be = cC
	bf = 588
	bg = f
	bh = cD
	goto B
an:
	if l2 != 0 {
		goto aw
	}
	g = l0
	i = l1
	h = b
	j = 587
	goto a
am:
	eR = m.G5
	if l2 == eR {
		goto ax
	}
	b0 = 575
	if l2 == 0 {
		g = l0
		i = l1
		h = b
		j = b0
		goto a
	}
	eS = m.G1
	eT = m.G10
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+79133)
	a = m.M
	g = l0
	i = l1
	h = b
	j = b0
	goto a
ax:
	eV = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[104])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eW)+76))
	if b2 == 0 {
		goto ay
	}
	eX = m.G31
	eY = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, bp, b1, eX)
	a = m.M
	b3 = eY
az:
	if 0 <= b3 {
		goto aA
	}
	g = l0
	i = l1
	h = b
	j = 577
	goto a
ay:
	eZ = m.G31
	e0 = m.Env.PyObject_SetAttr(m, bp, b1, eZ)
	a = m.M
	b3 = e0
	goto az
aA:
	e1 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[103])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e2 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if b5 == 0 {
		goto aB
	}
	e3 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, bq, b4)
	a = m.M
	A = e3
aC:
	if A != 0 {
		goto aD
	}
	g = l0
	i = l1
	h = b
	j = 579
	goto a
aB:
	e4 = m.Env.PyObject_GetAttr(m, bq, b4)
	a = m.M
	A = e4
	goto aC
aD:
	b6 = m.Env.PyObject_Size(m, A)
	a = m.M
	if b6 == -1 {
		et = A
		eu = 579
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		goto J
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if b6 != 0 {
		goto aE
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
		V = l0
		ag = b
		goto c
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = ca + 1
	V = l0
	ag = b
	goto c
aE:
	e6 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[103])))
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e7 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cc == 0 {
		goto aF
	}
	e8 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, br, cb)
	a = m.M
	l = e8
aG:
	if l != 0 {
		goto aH
	}
	g = l0
	i = l1
	h = b
	j = 584
	goto a
aF:
	e9 = m.Env.PyObject_GetAttr(m, br, cb)
	a = m.M
	l = e9
	goto aG
aH:
	fa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fb = m.G20
	if fa != fb {
		goto K
	}
	fc = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, l)
	a = m.M
	if fc == 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if cd <= 1073741823 {
		goto aI
	}
	aJ = l
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	fe = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[103])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ff = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if ci == 0 {
		goto aJ
	}
	fg = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, bt, ch)
	a = m.M
	u = fg
aK:
	cj = 585
	if u == 0 {
		g = l0
		i = l1
		h = b
		j = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ck {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ck + 1
aL:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	aK = m.Env.PyObject_VectorcallMethod(m, fj, b+48, int32(-2147483647), cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		goto s
	}
	bu = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		co = bu
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto s
	}
	co = cn
aM:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if aK == 0 {
		g = l0
		i = l1
		h = b
		j = cj
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	cs = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[77])))
	bv = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[110])))
	fl = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fk, bv, fl)
	a = m.M
	if ah == 0 {
		goto aN
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		v = ah
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
	v = ah
	goto q
M:
	if 1073741823 < bs {
		aJ = aI
		goto r
	}
	cg = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		aJ = aI
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = aI
	goto r
K:
	cf = m.Env.PySequence_List(m, l)
	a = m.M
	if cf != 0 {
		goto aO
	}
	et = l
	eu = 584
	goto F
aI:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	aI = l
	bs = ce
	goto M
aO:
	fd = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = cf
	bs = fd
	goto M
aJ:
	fh = m.Env.PyObject_GetAttr(m, bt, ch)
	a = m.M
	u = fh
	goto aK
aN:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto N
	}
	fm = m.G11
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, cu, fn)
	a = m.M
	if fo != 0 {
		goto aP
	}
	g = l0
	i = l1
	h = b
	j = 587
	goto a
N:
	cv = Fn9213(m, bv)
	a = m.M
	if cv != 0 {
		v = cv
		goto q
	}
	g = l0
	i = l1
	h = b
	j = 587
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aw:
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cw {
		aO = l2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cw + 1
	aO = l2
	goto p
at:
	fs = m.Env.PyObject_GetAttr(m, v, cx)
	a = m.M
	f = fs
	goto au
av:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cE + 1
aQ:
	cF = -1
	bw = 0
aR:
	cG = cF + 1
	ft = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ft <= cG {
		goto aS
	}
	fu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(fu+bw)))
	cH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cH + 1
aT:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
	if aL == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cK {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cK + 1
aU:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	B = m.Env.PyObject_VectorcallMethod(m, fw, b+48, int32(-2147483647), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	if B != 0 {
		goto aV
	}
	cQ = 0
aW:
	z = x
	aa = 588
	ab = cQ
	ac = p
	ad = f
	ae = 0
	af = 0
	goto d
aS:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	q = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if q != 0 {
		goto aX
	}
	bA = 0
	I = bA
	J = bA
	K = cz
	L = p
	N = f
	O = bA
	goto f
aY:
	cQ = B
	goto aW
aV:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fx <= by {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = by + 1
	fy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(fy+by<<2))) = B
	aM = 0
u:
	if aM == 0 {
		cF = cG
		bw = bw + 4
		goto aR
	}
	goto aY
aZ:
	bz = m.Env.PyList_Append(m, p, B)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		aM = bz
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	if cP != 0 {
		aM = bz
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aM = bz
	goto u
aX:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	cV = 589
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		ev = q
		ew = cV
		ex = 0
		ey = f
		goto E
	}
	X = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[112])))
	fB = m.G31
	fC = m.Env.PyDict_SetItem(m, r, fA, fB)
	a = m.M
	if fC < X {
		D = q
		E = cV
		F = X
		G = r
		H = f
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fD)+64))
	if cW == 0 {
		goto a0
	}
	bB = 587
	fE = m.G1
	fF = m.Env.Py_EnterRecursiveCall(m, fE+19531)
	a = m.M
	if fF != 0 {
		D = q
		E = bB
		F = X
		G = r
		H = f
		goto b
	}
	cX = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, f, q, r)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cX != 0 {
		ai = cX
		goto R
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		D = q
		E = bB
		F = X
		G = r
		H = f
		goto b
	}
	fH = m.G1
	fI = m.G12
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+56327)
	a = m.M
	a5 = q
	a6 = bB
	a7 = X
	a8 = r
	a9 = f
	goto k
R:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto S
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto T
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	c5 = Fn9534(m, l0, ai, b+60)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c7
	if c7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	if c5 == 1 {
		goto a1
	}
	if c5 == 0 {
		goto a2
	}
	g = l0
	i = l1
	h = b
	j = 587
	goto a
a0:
	cY = m.Env.PyObject_Call(m, f, q, r)
	a = m.M
	if cY != 0 {
		ai = cY
		goto R
	}
	a5 = q
	a6 = 587
	a7 = X
	a8 = r
	a9 = f
	goto k
a2:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aO = fK
	goto p
a1:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c8 {
		goto v
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = c9
	if c9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bY = b
	goto z
H:
	fQ = m.Env.PyObject_VectorcallDict(m, aP, da, int32(-2147483646), int32(0))
	a = m.M
	n = fQ
	goto ar
ap:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+85)))
	if fN&8 == 0 {
		goto H
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	dc = fO
	goto aq
as:
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fR = m.G20
	if de == fR {
		goto a3
	}
	fS = m.G21
	if de != fS {
		goto a4
	}
a3:
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if df <= 1073741823 {
		goto a5
	}
	c = n
	aU = 0
	aj = 0
w:
	s = aU
e:
	if aj != 0 {
		goto a6
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fV != fW {
		goto a7
	}
	if dl <= s {
		goto l
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(fX+s<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dm < 1073741824 {
		do = dm
		bG = bE
		goto W
	}
	bH = bE
X:
	e = bH
	C = s + 1
a8:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f2 = m.G21
	if dv == f2 {
		goto a9
	}
	f3 = m.G20
	if dv != f3 {
		goto ba
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dw != 2 {
		ak = dw
		goto Y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dy {
		dz = dx
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dy + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dz = f4
bb:
	bI = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dA <= 1073741823 {
		dH = aV
		dI = dA
		bL = bI
		goto Z
	}
	al = aV
	am = bI
aa:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		ao = al
		ap = am
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK == 0 {
		dQ = al
		dR = e
		dS = am
		goto ab
	}
	ao = al
	ap = am
m:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao
	if aX == 0 {
		goto x
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dT {
		goto x
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dU
	if dU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	if aY == 0 {
		goto y
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dV {
		goto y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dW
	if dW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
y:
	gf = m.G11
	gg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(gf)))
	if bN == aZ {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+172))
	if bO == 0 {
		goto bc
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if dX < 1 {
		s = C
		goto e
	}
	bP = bO + 16
	dY = dX
bd:
	gh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if gh == aZ {
		goto n
	}
	dZ = dY + -1
	if dZ == 0 {
		s = C
		goto e
	}
	bP = bP + 4
	dY = dZ
	goto bd
ac:
	bR = 0
	I = bR
	J = ep
	K = 591
	L = eq
	N = bR
	O = bR
	goto f
ad:
	if 1073741823 < bD {
		c = aR
		aU = aS
		aj = aT
		goto w
	}
	dk = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		c = aR
		aU = aS
		aj = aT
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = aR
	aU = aS
	aj = aT
	goto w
a4:
	aQ = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aQ != 0 {
		goto be
	}
	di = 0
	bi = l0
	bj = l1
	bk = b
	bl = di
	bm = n
	bn = 591
	bo = di
	goto A
a5:
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	dh = 0
	bD = dg
	aR = n
	aS = dh
	aT = dh
	goto ad
be:
	fT = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fT)+112))
	if dj == 0 {
		ep = n
		eq = aQ
		goto ac
	}
	fU = *(*int32)(unsafe.Add(a, uint32(n)))
	bD = fU
	aR = aQ
	aS = -1
	aT = dj
	goto ad
g:
	eo = 0
	bS = eo
	bT = aq
	bU = ar
	bV = c
	bW = as
	bX = eo
	goto C
bf:
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		goto ae
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	gE = Fn9576(m)
	a = m.M
	if gE != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei
	el = m.G1
	if y != 0 {
		goto bh
	}
	em = 30796
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + em
	gF = m.G25
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, el+60307, b+32)
	a = m.M
bg:
	en = 591
	w = 0
	if y == w {
		I = w
		J = w
		K = en
		L = c
		N = w
		O = w
		goto f
	}
	z = y
	aa = en
	ab = w
	ac = c
	ad = w
	ae = w
	af = w
	goto d
l:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto af
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		V = l0
		ag = b
		goto c
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = du + 1
	V = l0
	ag = b
	goto c
a6:
	dp = m.T0[aj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if dp != 0 {
		e = dp
		C = s
		goto a8
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto l
	}
	fY = m.G22
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = Fn9243(m, dq, fZ)
	a = m.M
	if f0 != 0 {
		goto bj
	}
	er = 591
	es = c
	goto G
W:
	*(*int32)(unsafe.Add(a, uint32(bG))) = do + 1
	bH = bG
	goto X
a7:
	if dl <= s {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dn {
		bH = bF
		goto X
	}
	do = dn
	bG = bF
	goto W
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ag:
	goto bf
ab:
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	ao = dQ
	ap = dS
	goto m
ba:
	t = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if t == 0 {
		ep = e
		eq = c
		goto ac
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dL {
		goto ah
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dM
	if dM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	gc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gc)+112))
	y = m.T0[bM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if y != 0 {
		goto bk
	}
	ei = 0
	goto ag
Z:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dI + 1
	al = dH
	am = bL
	goto aa
bl:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dF + 1
bm:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= dG {
		al = aW
		am = bK
		goto aa
	}
	dH = aW
	dI = dG
	bL = bK
	goto Z
Y:
	if ak < 3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f5 = m.G1
	f6 = m.G25
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, f5+124907, b)
	a = m.M
	aq = e
	ar = 591
	as = 0
	goto g
a9:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dB == 2 {
		goto bl
	}
	ak = dB
	goto Y
bn:
	bJ = 0
	dC = 591
	if ak < bJ {
		aq = e
		ar = dC
		as = bJ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	dD = m.G1
	if ak == 1 {
		goto bo
	}
	dE = 30796
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dD + dE
	f9 = m.G25
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, dD+60307, b+16)
	a = m.M
	aq = e
	ar = dC
	as = bJ
	goto g
bo:
	dE = 125401
	goto bp
bk:
	an = m.T0[bM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if an == 0 {
		ei = 1
		goto ag
	}
	dN = 0
	gd = m.T0[bM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ge = Fn9579(m, gd, 2)
	a = m.M
	if !(dN <= ge) {
		z = y
		aa = 591
		ab = dN
		ac = c
		ad = an
		ae = t
		af = 0
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dO {
		ao = y
		ap = an
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dP
	if dP != 0 {
		ao = y
		ap = an
		goto m
	}
	dQ = y
	dR = t
	dS = an
	goto ab
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d1 + 1
bq:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto br
	}
	aq = 0
	ar = 594
	as = o
	goto g
bc:
	bQ = bN
bs:
	if bQ == 0 {
		goto bt
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if d0 != aZ {
		bQ = d0
		goto bs
	}
	goto n
bt:
	gi = m.G14
	if aZ != gi {
		s = C
		goto e
	}
	goto n
br:
	gj = m.G1
	d2 = 595
	a0 = 0
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = m.Env.PyObject_Repr(m, gk)
	a = m.M
	if a1 == a0 {
		D = k
		E = d2
		F = a0
		G = c
		H = o
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[113])))
	gm = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gn = m.G17
	if gm == gn {
		Y = a1
		goto bu
	}
	d3 = Fn9546(m, a1, gl)
	a = m.M
	if d3 == 0 {
		D = k
		E = d2
		F = a0
		G = c
		H = o
		goto b
	}
	Y = d3
bu:
	a2 = 594
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[114])))
	Z = m.Env.PyUnicode_Concat(m, gq, Y)
	a = m.M
	if Z == 0 {
		z = k
		aa = a2
		ab = a0
		ac = c
		ad = o
		ae = Y
		af = 0
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	d6 = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[115])))
	gt = m.Env.PyDict_SetItem(m, k, gs, Z)
	a = m.M
	if !(d6 <= gt) {
		z = k
		aa = a2
		ab = d6
		ac = c
		ad = o
		ae = 0
		af = Z
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto aj
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	d9 = 0
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[116])))
	gw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gx = m.Env.PyDict_SetItem(m, k, gv, gw)
	a = m.M
	if gx < d9 {
		D = k
		E = a2
		F = d9
		G = c
		H = o
		goto b
	}
	ea = 0
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[117])))
	gA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if gB < ea {
		D = k
		E = a2
		F = ea
		G = c
		H = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	a3 = m.Env.PyObject_VectorcallMethod(m, gD, b+48, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto ak
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto al
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if a3 == 0 {
		ef = 0
		aq = ef
		ar = 593
		as = ef
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eg {
		s = C
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eh
	if eh != 0 {
		s = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	s = C
	goto e
bh:
	em = 125401
	goto bi
}
func Fn12183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c5, b, e, c6, c7, aE, c8, c9, da, aF, db, af, dc, F, aG int32
	var aH, dd, de, df, aI, g, dg, aJ, dh, aK, di, dj, h, aL, aM, dk int32
	var dl, ag, ah, aN, aO, aP, aQ, G, aR, v, aS, ai, r, aT, aU, aV int32
	var aW, aX, aY, dm, dn, aZ, a0, a1, a2, do, aj, dp, H, a3, a4, dq int32
	var dr, ds, a5, i, dt, a6, du, a7, dv, dw, f, a8, a9, ba, dx, ak int32
	var dy, I, bb, bc, dz, dA, dB, bd, w, dC, dD, al, am, be, bf, bg int32
	var bh, J, x, bi, bj, dE, bk, an, bl, bm, bn, bo, bp, bq, y, br int32
	var dF, bs, dG, dH, S, bt, bu, bv, bw, bx, dI, ao, dJ, K, by, bz int32
	var dK, dL, dM, bA, j, dN, dO, ap, aq, bB, bC, bD, bE, z, L, bF int32
	var bG, ar, bH, bI, bJ, bK, bL, bM, dP, as, dQ, N, bN, bO, dR, dS int32
	var dT, bP, k, dU, bQ, dV, bR, dW, dX, l, bS, bT, dY, dZ, at, au int32
	var bU, bV, bW, bX, O, A, bY, bZ, b0, T, b1, b2, b3, b4, b5, b6 int32
	var U, b7, b8, d0, d1, V, b9, ca, d2, cb, av, cc, cd, B, ce, d3 int32
	var d4, d5, W, cf, cg, ch, ci, cj, d6, aw, d7, P, ck, cl, d8, d9 int32
	var ea, cm, n, eb, cn, ec, co, ed, ee, o, cp, cq, ef, eg, ax, ay int32
	var cr, cs, ct, cu, C, Q, cv, cw, cx, X, cy, cz, cA, cB, cC, cD int32
	var cE, cF, eh, az, Y, t, Z, cG, ei, ej, ek, aa, cH, cI, aA, el int32
	var em, s, en, cJ, eo, cK, ep, eq, p, cL, cM, er, es, aB, aC, cN int32
	var cO, cP, cQ, aD, R, cR, cS, ab, cT, cU, cV, cW, et, eu, ev, ew int32
	var ex, ey, u, ac, ez, eA, eB, eC, eD, eE, cX, cY, ad, ae, cZ, c0 int32
	var D, E, c1, c2, c, d, eF, c3, eG, c4 int32
	var eH, eI, eJ int64
	q = 0
	c5 = m.G0
	b = c5 - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c6 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		c4 = q
	}
af:
	m.G0 = b + 48
	return c4
m:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c4 = eG
	goto af
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11966(m, l0)
	a = m.M
	goto m
a:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if eF == 0 {
		goto b
	}
	c3 = m.G1
	Fn12169(m)
	a = m.M
	Fn11952(m, c3+13360, d, c3+1743)
	a = m.M
	goto b
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c1 {
		c = l1
		d = E
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c2
	if c2 != 0 {
		c = l1
		d = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = l1
	d = E
	goto a
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		c = l1
		d = ae
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		c = l1
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	c = l1
	d = ae
	goto a
d:
	Y = 0
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	Fn11915(m, Y)
	a = m.M
	Fn12156(m, t, b+28, b+24, b+20)
	a = m.M
	Fn12132(m, t, b+40, b+36, b+32)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	ei = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ei
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[131])))
	aa = m.Env.PyObject_VectorcallMethod(m, ek, b+8, int32(-2147483646), int32(0))
	a = m.M
	Fn11915(m, Z)
	a = m.M
	if aa != 0 {
		goto ah
	}
	u = Y
	ac = 563
e:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11950(m, t, ez, eA, eB)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11915(m, eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11915(m, eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11915(m, eE)
	a = m.M
	if u == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	c = t
	d = ac
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
ai:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d3
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	W = m.Env.PyObject_VectorcallMethod(m, d5, b+8, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if W != 0 {
		goto aj
	}
	c = l1
	d = 563
	goto a
g:
	dg = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[121])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if aK == 0 {
		goto ak
	}
	di = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	h = di
al:
	if h != 0 {
		goto am
	}
	D = g
	E = 548
	goto c
ae:
	if l2 != 0 {
		goto o
	}
	az = 561
	goto d
ad:
	c7 = m.G5
	if l2 == c7 {
		goto an
	}
	aE = 545
	if l2 == 0 {
		c = l1
		d = aE
		goto a
	}
	c8 = m.G1
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetString(m, da, c8+79133)
	a = m.M
	c = l1
	d = aE
	goto a
an:
	aF = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	af = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[120])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, db, af, dc)
	a = m.M
	if F == 0 {
		goto ao
	}
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aG {
		g = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG + 1
	g = F
	goto g
ao:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto q
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, aH, de)
	a = m.M
	if df != 0 {
		goto ap
	}
	c = l1
	d = 548
	goto a
q:
	aI = Fn11955(m, af)
	a = m.M
	if aI != 0 {
		g = aI
		goto g
	}
	c = l1
	d = 548
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ak:
	dj = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	h = dj
	goto al
am:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = m.G43
	if dk == dl {
		goto aq
	}
	G = h
	aR = b + 12
	v = 0
	aS = -2147483648
ar:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	r = Fn11940(m, G, aR, aS, ai)
	a = m.M
	if v == ai {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if r != 0 {
		goto as
	}
	c = l1
	d = 548
	goto a
aq:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
at:
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
au:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	G = ag
	aR = b + 8
	v = ah
	aS = 1
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aX + 1
av:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	aZ = m.Env.PyObject_VectorcallMethod(m, dn, b+8, int32(-2147483647), aY)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if aZ == 0 {
		c = l1
		d = 549
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aZ
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[119])))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[123])))
	dp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, do, aj, dp)
	a = m.M
	if H == 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		i = H
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a3 + 1
	i = H
v:
	dt = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[124])))
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if a7 == 0 {
		goto ax
	}
	dv = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i, a6)
	a = m.M
	f = dv
ay:
	if f != 0 {
		goto az
	}
	ad = i
	ae = 550
	goto n
aw:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto w
	}
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, a4, dr)
	a = m.M
	if ds != 0 {
		goto aA
	}
	c = l1
	d = 550
	goto a
w:
	a5 = Fn11955(m, aj)
	a = m.M
	if a5 != 0 {
		i = a5
		goto v
	}
	c = l1
	d = 550
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ax:
	dw = m.Env.PyObject_GetAttr(m, i, a6)
	a = m.M
	f = dw
	goto ay
az:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	ba = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[119])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[125])))
	dy = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dx, ak, dy)
	a = m.M
	if I == 0 {
		goto aB
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		w = I
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bb + 1
	w = I
y:
	dC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dD = m.G43
	if dC == dD {
		goto aC
	}
	J = f
	x = 0
	bi = b + 12
	bj = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	dE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE
	bk = 0
	an = Fn11940(m, J, bi, bj, bk)
	a = m.M
	if x == bk {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	if an != 0 {
		goto aE
	}
	c = l1
	d = 550
	goto a
aB:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bc, dA)
	a = m.M
	if dB != 0 {
		goto aF
	}
	D = f
	E = 550
	goto c
B:
	bd = Fn11955(m, ak)
	a = m.M
	if bd != 0 {
		w = bd
		goto y
	}
	D = f
	E = 550
	goto c
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aC:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
aG:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
aH:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	J = al
	x = am
	bi = b + 8
	bj = 3
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		bs = an
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bs = dF
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	S = m.Env.PyObject_VectorcallMethod(m, dH, b+8, int32(-2147483646), int32(0))
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if S == 0 {
		c = l1
		d = 551
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	bx = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[119])))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[127])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dI, ao, dJ)
	a = m.M
	if K == 0 {
		goto aJ
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		j = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = by + 1
	j = K
F:
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = m.G43
	if dN == dO {
		goto aK
	}
	z = 0
	L = j
	bF = b + 12
	bG = -2147483648
aL:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	bH = Fn11940(m, L, bF, bG, ar)
	a = m.M
	if z == ar {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if bH != 0 {
		goto aM
	}
	c = l1
	d = 554
	goto a
aJ:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto H
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bz, dL)
	a = m.M
	if dM != 0 {
		goto aN
	}
	c = l1
	d = 554
	goto a
H:
	bA = Fn11955(m, ao)
	a = m.M
	if bA != 0 {
		j = bA
		goto F
	}
	c = l1
	d = 554
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aK:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
aO:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	z = aq
	L = ap
	bF = b + 8
	bG = 1
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bH
	bM = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[119])))
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[128])))
	dQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dP, as, dQ)
	a = m.M
	if N == 0 {
		goto aQ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		k = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bN + 1
	k = N
J:
	dU = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[129])))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bR == 0 {
		goto aR
	}
	dW = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, k, bQ)
	a = m.M
	l = dW
aS:
	if l != 0 {
		goto aT
	}
	D = k
	E = 555
	goto c
aQ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto K
	}
	dR = m.G11
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bO, dS)
	a = m.M
	if dT != 0 {
		goto aU
	}
	c = l1
	d = 555
	goto a
K:
	bP = Fn11955(m, as)
	a = m.M
	if bP != 0 {
		k = bP
		goto J
	}
	c = l1
	d = 555
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aR:
	dX = m.Env.PyObject_GetAttr(m, k, bQ)
	a = m.M
	l = dX
	goto aS
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dZ = m.G43
	if dY == dZ {
		goto aV
	}
	O = l
	A = 0
	bY = b + 12
	bZ = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	eH = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_rotl(eH, int64(32))
	b0 = 0
	T = Fn11940(m, O, bY, bZ, b0)
	a = m.M
	if A == b0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if T != 0 {
		goto aX
	}
	c = l1
	d = 555
	goto a
aV:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bV {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bV + 1
aZ:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	O = at
	A = au
	bY = b + 8
	bZ = 3
	goto aW
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b7 + 1
a0:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[130])))
	V = m.Env.PyObject_VectorcallMethod(m, d1, b+8, int32(-2147483647), b8)
	a = m.M
	Fn11915(m, U)
	a = m.M
	if V == 0 {
		az = 558
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cb = Fn12168(m, l0, d2, b+44)
	a = m.M
	if cb == 1 {
		goto a1
	}
	if cb != 0 {
		az = 561
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto o
a1:
	Fn11976(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	cj = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[119])))
	aw = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[128])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aw, d7)
	a = m.M
	if P == 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		n = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ck + 1
	n = P
S:
	eb = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[132])))
	ec = *(*int32)(unsafe.Add(a, uint32(n)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if co == 0 {
		goto a3
	}
	ed = m.T0[co].(func(*base.Module, int32, int32) int32)(m, n, cn)
	a = m.M
	o = ed
a4:
	if o != 0 {
		goto a5
	}
	ad = n
	ae = 564
	goto n
a2:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto T
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cl, d9)
	a = m.M
	if ea != 0 {
		goto a6
	}
	c = l1
	d = 564
	goto a
T:
	cm = Fn11955(m, aw)
	a = m.M
	if cm != 0 {
		n = cm
		goto S
	}
	c = l1
	d = 564
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a3:
	ee = m.Env.PyObject_GetAttr(m, n, cn)
	a = m.M
	o = ee
	goto a4
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	ef = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eg = m.G43
	if ef == eg {
		goto a7
	}
	C = 0
	Q = o
	cv = b + 12
	cw = -2147483646
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	eI = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_rotl(eI, int64(32))
	cx = 0
	X = Fn11940(m, Q, cv, cw, cx)
	a = m.M
	if C == cx {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	if X != 0 {
		goto a9
	}
	c = l1
	d = 564
	goto a
a7:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cr {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr + 1
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cs {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cs + 1
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	C = ay
	Q = ax
	cv = b + 8
	cw = 3
	goto a8
a9:
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		goto b
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = cF + 1
	goto b
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	aA = 564
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[128])))
	s = Fn11939(m, em)
	a = m.M
	if s == 0 {
		u = Y
		ac = aA
		goto e
	}
	en = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[132])))
	eo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cK == 0 {
		goto bc
	}
	ep = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, s, cJ)
	a = m.M
	p = ep
bd:
	if p != 0 {
		goto be
	}
	u = s
	ac = aA
	goto e
bc:
	eq = m.Env.PyObject_GetAttr(m, s, cJ)
	a = m.M
	p = eq
	goto bd
be:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto Z
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	er = *(*int32)(unsafe.Add(a, uint32(p)+4))
	es = m.G43
	if er == es {
		goto bf
	}
	aD = 0
	R = p
	cR = b + 12
	cS = -2147483646
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	eJ = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_rotl(eJ, int64(32))
	ab = Fn11940(m, R, cR, cS, 0)
	a = m.M
	Fn11915(m, aD)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if ab != 0 {
		goto bh
	}
	u = 0
	ac = aA
	goto e
bf:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cN {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cN + 1
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cO + 1
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto ab
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	aD = aC
	R = aB
	cR = b + 8
	cS = 3
	goto bg
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	et = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11950(m, t, et, eu, ev)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11962(m, t, ew, ex, ey)
	a = m.M
	c = t
	d = az
	goto a
}
func Fn12472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dw, e, dx, c, dy, aN, dz, dA, dB, dC, dD, dE, aO, an, dF, aP int32
	var dG, dH, d, ao, H, dI, dJ, w, dK, aQ, dL, aR, dM, dN, C, aS int32
	var aT, aU, aV, aW, aX, aY, dO, dP, x, dQ, aZ, dR, a0, dS, dT, D int32
	var a1, a2, a3, a4, a5, a6, a7, a8, dU, dV, ap, a9, ba, dW, bb, aq int32
	var dX, bc, dY, dZ, I, bd, be, d0, d1, bf, ar, d2, bg, d3, d4, l int32
	var bh, bi, bj, d5, d6, ab, bk, as, bl, bm, bn, bo, bp, d7, bq, at int32
	var d8, br, d9, ea, eb, ec, bs, ed, bt, au, ee, bu, ef, eg, y, bv int32
	var eh, av, ei, O, bw, bx, ej, ek, el, by, o, em, bz, en, bA, eo int32
	var ep, J, bB, bC, bD, bE, bF, bG, bH, bI, eq, aw, er, P, bJ, bK int32
	var es, et, eu, bL, ev, bM, ax, ew, bN, ex, ey, p, bO, ez, ay, eA int32
	var Q, bP, bQ, eB, eC, eD, bR, q, eE, bS, eF, bT, eG, eH, K, bU int32
	var bV, bW, bX, bY, bZ, b0, eI, az, eJ, R, b1, b2, eK, eL, eM, b3 int32
	var r, eN, b4, eO, b5, eP, eQ, z, b6, b7, eR, b8, aA, eS, b9, eT int32
	var eU, ca, cb, cc, s, eV, cd, eW, ce, eX, eY, A, cf, cg, eZ, ch int32
	var aB, e0, ci, e1, e2, cj, ck, cl, cm, e3, cn, aC, e4, co, e5, e6 int32
	var n, cp, cq, cr, e7, e8, E, cs, aD, ct, cu, cv, e9, cw, aE, fa int32
	var cx, fb, fc, F, cy, cz, cA, cB, cC, cD, cE, fd, fe, ff, fg, B int32
	var fh, cF, fi, cG, fj, fk, G, cH, cI, fl, cJ, cK, cL, fm, fn, fo int32
	var cM, cN, fp, ac, cO, fq, cP, fr, fs, ad, cQ, cR, ft, fu, L, aF int32
	var fv, cS, cT, cU, fw, cV, aG, fx, cW, fy, fz, g, cX, fA, fB, cY int32
	var cZ, c0, c1, ae, fC, c2, fD, af, aH, ag, ah, c3, h, ai, S, t int32
	var fE, fF, c4, fG, aI, c5, aJ, c6, c7, aK, aL, c8, c9, fH, fI, fJ int32
	var da, db, dc, aj, ak, dd, de, N, df, fK, fL, fM, al, dg, dh, di int32
	var dj, dk, dl, dm, dn, T, U, V, f, i, j, k, do, dp, W, X int32
	var Y, dq, dr, Z, aa, u, v, ds, dt, b, aM, fN, du, am, dv int32
	dw = m.G0
	e = dw - 16
	m.G0 = e
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dx != 0 {
		dv = 0
		goto Z
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dy = m.G5
	if l2 == dy {
		goto aa
	}
	aN = 96
	if l2 == 0 {
		b = aN
		goto a
	}
	dz = m.G1
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+79133)
	a = m.M
	b = aN
a:
	aM = 0
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fN == aM {
		am = aM
		goto i
	}
	du = m.G1
	Fn12469(m)
	a = m.M
	Fn12351(m, du+98952, b, du+847)
	a = m.M
	am = aM
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12362(m, l0)
	a = m.M
	dv = am
Z:
	m.G0 = e + 16
	return dv
aa:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[133])))
	if dD == 0 {
		goto e
	}
	dE = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[134])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if aP == 0 {
		goto ab
	}
	dG = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, an, aO)
	a = m.M
	d = dG
ac:
	if d != 0 {
		goto ad
	}
	b = 102
	goto a
d:
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		b = v
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		b = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = v
	goto a
g:
	if Z == 0 {
		b = aa
		goto a
	}
	u = Z
	v = aa
	goto d
j:
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		Z = W
		aa = X
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dr
	if dr != 0 {
		Z = W
		aa = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Z = W
	aa = X
	goto g
b:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto p
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if k == 0 {
		Z = i
		aa = j
		goto g
	}
	W = i
	X = j
	Y = k
	goto j
f:
	f = T
	i = U
	j = V
	k = 0
	goto b
e:
	dW = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[135])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bc == 0 {
		goto ae
	}
	dY = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, aq, bb)
	a = m.M
	I = dY
af:
	if I != 0 {
		goto ag
	}
	b = 104
	goto a
ab:
	dH = m.Env.PyObject_GetAttr(m, an, aO)
	a = m.M
	d = dH
	goto ac
ad:
	ao = 0
	H = 102
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[136])))
	w = Fn12344(m, dJ)
	a = m.M
	if w == ao {
		T = d
		U = ao
		V = H
		goto f
	}
	dK = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[137])))
	dL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if aR == 0 {
		goto ah
	}
	dM = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, w, aQ)
	a = m.M
	C = dM
ai:
	if C == 0 {
		f = d
		i = ao
		j = H
		k = w
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	aU = 0
	aV = Fn12460(m, d, C)
	a = m.M
	if aU <= aV {
		goto aj
	}
	f = d
	i = C
	j = H
	k = aU
	goto b
ah:
	dN = m.Env.PyObject_GetAttr(m, w, aQ)
	a = m.M
	C = dN
	goto ai
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if aV != 0 {
		goto ak
	}
	aY = 0
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[136])))
	x = Fn12344(m, dP)
	a = m.M
	if x != 0 {
		goto al
	}
	f = d
	i = 0
	j = H
	k = aY
	goto b
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
al:
	dQ = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[138])))
	dR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if a0 == 0 {
		goto am
	}
	dS = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, x, aZ)
	a = m.M
	D = dS
an:
	if D == 0 {
		f = d
		i = x
		j = H
		k = aY
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	a3 = 0
	a4 = Fn12460(m, d, D)
	a = m.M
	if a3 <= a4 {
		goto ao
	}
	f = d
	i = a3
	j = H
	k = D
	goto b
am:
	dT = m.Env.PyObject_GetAttr(m, x, aZ)
	a = m.M
	D = dT
	goto an
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto t
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if a4 != 0 {
		goto e
	}
	dU = m.G23
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ap = 0
	Fn12382(m, dV, ap, ap, ap)
	a = m.M
	b = 102
	goto a
ae:
	dZ = m.Env.PyObject_GetAttr(m, aq, bb)
	a = m.M
	I = dZ
	goto af
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	d0 = m.G5
	if I == d0 {
		goto ap
	}
	d1 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[135])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bg == 0 {
		goto aq
	}
	d3 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, ar, bf)
	a = m.M
	l = d3
ar:
	bh = 105
	if l == 0 {
		b = bh
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 1
as:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	ab = m.Env.PyObject_VectorcallMethod(m, d6, e+8, int32(-2147483647), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto k
	}
	as = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		bm = as
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl
at:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if ab == 0 {
		b = bh
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	d7 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[135])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	if br == 0 {
		goto au
	}
	d9 = m.G5
	ea = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, at, bq, d9)
	a = m.M
	bs = ea
av:
	if !(0 <= bs) {
		b = 106
		goto a
	}
ap:
	ed = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[134])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bu == 0 {
		goto aw
	}
	ef = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, au, bt)
	a = m.M
	y = ef
ax:
	if y != 0 {
		goto ay
	}
	b = 108
	goto a
aq:
	d4 = m.Env.PyObject_GetAttr(m, ar, bf)
	a = m.M
	l = d4
	goto ar
au:
	eb = m.G5
	ec = m.Env.PyObject_SetAttr(m, at, bq, eb)
	a = m.M
	bs = ec
	goto av
aw:
	eg = m.Env.PyObject_GetAttr(m, au, bt)
	a = m.M
	y = eg
	goto ax
ay:
	bv = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[140])))
	av = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[136])))
	ei = *(*int32)(unsafe.Add(a, uint32(av)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eh, av, ei)
	a = m.M
	if O == 0 {
		goto az
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		o = O
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bw + 1
	o = O
x:
	em = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[138])))
	en = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bA == 0 {
		goto aA
	}
	eo = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, o, bz)
	a = m.M
	J = eo
aB:
	bB = 0
	if J != 0 {
		goto aC
	}
	f = y
	i = o
	j = 108
	k = bB
	goto b
y:
	T = y
	U = 0
	V = 108
	goto f
az:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aD
	}
	ej = m.G11
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bx, ek)
	a = m.M
	if el == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	by = Fn12354(m, av)
	a = m.M
	if by == 0 {
		goto y
	}
	o = by
	goto x
aA:
	ep = m.Env.PyObject_GetAttr(m, o, bz)
	a = m.M
	J = ep
	goto aB
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto z
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto B
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	if y != J {
		goto aE
	}
	bI = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[140])))
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[136])))
	er = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aw, er)
	a = m.M
	if P == 0 {
		goto aF
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		s = P
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ + 1
	s = P
C:
	eV = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[141])))
	eW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if ce == 0 {
		goto aG
	}
	eX = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, s, cd)
	a = m.M
	A = eX
aH:
	if A != 0 {
		goto aI
	}
	W = 0
	X = 109
	Y = s
	goto j
c:
	dl = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < dm {
		am = dl
		goto i
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm + 1
	am = dn
	goto i
D:
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	goto c
aE:
	ev = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[134])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bN == 0 {
		goto aJ
	}
	ex = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, ax, bM)
	a = m.M
	p = ex
aK:
	if p != 0 {
		goto aL
	}
	b = 121
	goto a
aF:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto E
	}
	es = m.G11
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bK, et)
	a = m.M
	if eu != 0 {
		goto aM
	}
	b = 109
	goto a
E:
	bL = Fn12354(m, aw)
	a = m.M
	if bL != 0 {
		s = bL
		goto C
	}
	b = 109
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aJ:
	ey = m.Env.PyObject_GetAttr(m, ax, bM)
	a = m.M
	p = ey
	goto aK
aL:
	bO = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[140])))
	ay = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[136])))
	eA = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ez, ay, eA)
	a = m.M
	if Q == 0 {
		goto aN
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		q = Q
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP + 1
	q = Q
F:
	eE = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[137])))
	eF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bT == 0 {
		goto aO
	}
	eG = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, q, bS)
	a = m.M
	K = eG
aP:
	if K != 0 {
		goto aQ
	}
	f = q
	i = p
	j = 121
	k = bB
	goto b
aN:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto G
	}
	eB = m.G11
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bQ, eC)
	a = m.M
	if eD != 0 {
		goto aR
	}
	u = p
	v = 121
	goto d
G:
	bR = Fn12354(m, ay)
	a = m.M
	if bR != 0 {
		q = bR
		goto F
	}
	u = p
	v = 121
	goto d
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aO:
	eH = m.Env.PyObject_GetAttr(m, q, bS)
	a = m.M
	K = eH
	goto aP
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if p != K {
		goto c
	}
	b0 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[140])))
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[136])))
	eJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eI, az, eJ)
	a = m.M
	if R == 0 {
		goto aS
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		r = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b1 + 1
	r = R
K:
	eN = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[142])))
	eO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b5 == 0 {
		goto aT
	}
	eP = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, r, b4)
	a = m.M
	z = eP
aU:
	if z != 0 {
		goto aV
	}
	W = 0
	X = 122
	Y = r
	goto j
aS:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto L
	}
	eK = m.G11
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, b2, eL)
	a = m.M
	if eM != 0 {
		goto aW
	}
	b = 122
	goto a
L:
	b3 = Fn12354(m, az)
	a = m.M
	if b3 != 0 {
		r = b3
		goto K
	}
	b = 122
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aT:
	eQ = m.Env.PyObject_GetAttr(m, r, b4)
	a = m.M
	z = eQ
	goto aU
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		goto M
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	eR = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[134])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eS = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eS)+76))
	if b9 == 0 {
		goto aX
	}
	eT = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, aA, b8, z)
	a = m.M
	ca = eT
aY:
	if 0 <= ca {
		goto aZ
	}
	u = z
	v = 122
	goto d
aX:
	eU = m.Env.PyObject_SetAttr(m, aA, b8, z)
	a = m.M
	ca = eU
	goto aY
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto c
	}
	dk = z
	goto D
aG:
	eY = m.Env.PyObject_GetAttr(m, s, cd)
	a = m.M
	A = eY
	goto aH
aI:
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cf {
		goto N
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cg
	if cg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	eZ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[134])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e0 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e0)+76))
	if ci == 0 {
		goto a0
	}
	e1 = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, aB, ch, A)
	a = m.M
	cj = e1
a1:
	ck = 0
	if ck <= cj {
		goto a2
	}
	T = A
	U = ck
	V = 109
	goto f
a0:
	e2 = m.Env.PyObject_SetAttr(m, aB, ch, A)
	a = m.M
	cj = e2
	goto a1
a2:
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	e3 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[143])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	co = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if co == 0 {
		goto a3
	}
	e5 = m.T0[co].(func(*base.Module, int32, int32) int32)(m, aC, cn)
	a = m.M
	n = e5
a4:
	cp = 111
	if n == 0 {
		b = cp
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cq + 1
a5:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cr
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	E = m.Env.PyObject_VectorcallMethod(m, e8, e+8, int32(-2147483647), cr)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto l
	}
	aD = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		cu = aD
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto l
	}
	cu = ct
a6:
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if E == 0 {
		b = cp
		goto a
	}
	e9 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[145])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fa = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cx == 0 {
		goto a7
	}
	fb = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, aE, cw)
	a = m.M
	F = fb
a8:
	cy = 111
	if F != 0 {
		goto a9
	}
	T = E
	U = 0
	V = cy
	goto f
a3:
	e6 = m.Env.PyObject_GetAttr(m, aC, cn)
	a = m.M
	n = e6
	goto a4
a7:
	fc = m.Env.PyObject_GetAttr(m, aE, cw)
	a = m.M
	F = fc
	goto a8
a9:
	cz = 0
	cA = Fn12454(m, E, F)
	a = m.M
	if cA < cz {
		f = E
		i = F
		j = cy
		k = cz
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cD {
		goto Q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cE
	if cE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	if cA == 0 {
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fe = m.G5
	if fd == fe {
		goto c
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[146])))
	B = Fn12344(m, fg)
	a = m.M
	if B == 0 {
		b = 114
		goto a
	}
	fh = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[147])))
	fi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cG == 0 {
		goto ba
	}
	fj = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, B, cF)
	a = m.M
	G = fj
bb:
	if G != 0 {
		goto bc
	}
	u = B
	v = 114
	goto d
ba:
	fk = m.Env.PyObject_GetAttr(m, B, cF)
	a = m.M
	G = fk
	goto bb
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto R
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cJ = m.Env.PyObject_IsSubclass(m, fl, G)
	a = m.M
	if cJ == -1 {
		T = G
		U = 0
		V = 114
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	if cJ != 0 {
		fm = *(*int32)(unsafe.Add(a, uint32(c)+20))
		fn = m.G71
		fo = *(*int32)(unsafe.Add(a, uint32(fn)))
		cM = 0
		Fn12382(m, fo, cM, cM, fm)
		a = m.M
		b = 115
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fp = m.G5
	if cN == fp {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		cP = cN
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO + 1
	fq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cP = fq
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[148])))
	ad = m.Env.PyObject_VectorcallMethod(m, fs, e+8, int32(-2147483646), int32(0))
	a = m.M
	Fn12333(m, ac)
	a = m.M
	if ad == 0 {
		b = 117
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cQ {
		goto T
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cR
	if cR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[149])))
	L = Fn12344(m, fu)
	a = m.M
	if L == 0 {
		b = 118
		goto a
	}
	aF = 0
	fv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cS = m.Env.PyObject_IsInstance(m, fv, L)
	a = m.M
	if cS == -1 {
		f = L
		i = 0
		j = 118
		k = aF
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	if cS == 0 {
		goto c
	}
	fw = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[146])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fx = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cW == 0 {
		goto be
	}
	fy = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, aG, cV)
	a = m.M
	g = fy
bf:
	if g != 0 {
		goto bg
	}
	b = 119
	goto a
be:
	fz = m.Env.PyObject_GetAttr(m, aG, cV)
	a = m.M
	g = fz
	goto bf
bg:
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fA = m.G20
	if cX == fA {
		goto bh
	}
	fB = m.G21
	if cX != fB {
		goto bi
	}
bh:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if cY <= 1073741823 {
		goto bj
	}
	h = g
	ai = 0
	S = 0
m:
	t = ai
n:
	if S != 0 {
		goto bk
	}
	fE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fF = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fE != fF {
		goto bl
	}
	if c4 <= t {
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(fG+t<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if c5 < 1073741824 {
		c7 = c5
		aK = aI
		goto V
	}
	aL = aI
W:
	dc = aL
	aj = t + 1
bm:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	if ak == 0 {
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dd {
		goto o
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = de
	if de != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = df + 1
bn:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fK
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	al = m.Env.PyObject_VectorcallMethod(m, fM, e+8, int32(-2147483646), int32(0))
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dg {
		goto X
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if al != 0 {
		goto bo
	}
	u = h
	v = 120
	goto d
Y:
	if 1073741823 < aH {
		h = af
		ai = ag
		S = ah
		goto m
	}
	c3 = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		h = af
		ai = ag
		S = ah
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = af
	ai = ag
	S = ah
	goto m
bi:
	c1 = 119
	ae = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if ae != 0 {
		goto bp
	}
	f = g
	i = 0
	j = c1
	k = aF
	goto b
bj:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	c0 = 0
	af = g
	aH = cZ
	ag = c0
	ah = c0
	goto Y
bp:
	fC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fC)+112))
	if c2 == 0 {
		f = g
		i = ae
		j = c1
		k = aF
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	af = ae
	aH = fD
	ag = -1
	ah = c2
	goto Y
h:
	da = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < da {
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = db
	if db == 0 {
		dk = h
		goto D
	}
	goto c
bk:
	c8 = m.T0[S].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if c8 != 0 {
		dc = c8
		aj = t
		goto bm
	}
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto h
	}
	fH = m.G22
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = Fn12383(m, c9, fI)
	a = m.M
	if fJ != 0 {
		goto bq
	}
	u = h
	v = 119
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(aK))) = c7 + 1
	aL = aK
	goto W
bl:
	if c4 <= t {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+16+t<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c6 {
		aL = aJ
		goto W
	}
	c7 = c6
	aK = aJ
	goto V
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bo:
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		t = aj
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		t = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	t = aj
	goto n
}
func Fn13656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, c4, b, c5, ai, aj, aL, c6, aM, c7, t, X, c8, c9, da, Y int32
	var aN, c, ak, db, aO, dc, aP, dd, Z, de, df, dg, aQ, aR, dh, j int32
	var di, aS, aT, u, dj, aU, aV, dk, dl, aW, d, dm, aX, aY, v, aZ int32
	var a0, a1, aa, dn, w, a2, do, ab, al, a3, a4, a5, a6, C, z, a7 int32
	var a8, a9, D, ba, bb, bc, bd, be, bf, bg, bh, bi, E, dp, am, x int32
	var dq, bj, an, bk, ao, bl, dr, F, p, q, ds, bm, dt, bn, du, dv int32
	var f, G, bo, dw, ap, dx, H, bp, bq, dy, dz, dA, aq, I, br, bs int32
	var bt, bu, dB, ar, dC, J, bv, bw, dD, dE, dF, as, K, bx, by, bz int32
	var bA, bB, dG, bC, dH, bD, dI, bE, bF, at, bG, dJ, e, L, bH, dK int32
	var au, dL, N, bI, bJ, dM, dN, dO, av, O, bK, bL, bM, bN, dP, aw int32
	var dQ, P, bO, bP, dR, dS, dT, ax, Q, bQ, bR, bS, bT, bU, dU, dV int32
	var r, bV, bW, bX, ay, bY, dW, bZ, dX, b0, dY, dZ, b1, b2, b3, b4 int32
	var d0, b5, d1, b6, d2, d3, i, b7, b8, b9, d4, d5, R, ca, az, cb int32
	var cc, cd, aA, ce, cf, cg, d6, ch, d7, ci, d8, d9, ea, cj, eb, ec int32
	var ed, ee, y, ck, cl, cm, cn, ef, eg, aB, aC, co, cp, cq, aD, S int32
	var cr, ac, cs, ct, cu, cv, cw, cx, eh, cy, ei, cz, ej, ek, el, cA int32
	var em, en, eo, ep, A, cB, cC, cD, cE, aE, aF, g, h, eq, er, cF int32
	var aG, B, aH, T, k, cG, cH, cI, cJ, es, et, eu, ev, ew, aI, cK int32
	var cL, ex, ad, ae, cM, aJ, ey, ez, U, cN, cO, cP, cQ, cR, cS, cT int32
	var l, n, af, cU, cV, s, V, ag, cW, cX, cY, cZ, c0, o, ah, c1 int32
	var c2, c3, W int32
	var eA int64
	_, _ = da, dg
	aK = 0
	c4 = m.G0
	b = c4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	c5 = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	if l3 == aK {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 57025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 125401
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, Z+124823, b)
	a = m.M
b:
	c3 = m.G1
	Fn13461(m, c3+56918, 359, c3+2597)
	a = m.M
	W = 0
e:
	m.G0 = b + 80
	return W
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if j != 0 {
		goto af
	}
	s = 0
	V = 365
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto j
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	c0 = m.G1
	Fn13461(m, c0+56918, V, c0+2597)
	a = m.M
	o = 0
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah == 0 {
		W = o
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c1 {
		W = o
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2
	if c2 != 0 {
		W = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	W = o
	goto e
ag:
	dh = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	j = dh
	goto x
ah:
	if t == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
k:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	db = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[151])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if aP == ak {
		goto ag
	}
	dd = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	j = dd
	goto x
v:
	if l2 != 1 {
		goto ae
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	c = Y
	goto k
w:
	c6 = m.G1
	aM = 0
	c7 = Fn13583(m, l3, l1+l2<<2, b+56, b+52, l2, ai, c6+57025, aM)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c7 < aM {
		goto ah
	}
	if l2 != 0 {
		c = t
		goto k
	}
	if t != 0 {
		c = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 57025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 125401
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, X+124823, b+32)
	a = m.M
	goto b
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	goto w
af:
	di = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[152])))
	u = m.Env.X_PyType_Lookup(m, aS, aT)
	a = m.M
	if u == 0 {
		goto ak
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dj)+136))
	if aU != 0 {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		d = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aV + 1
	d = u
y:
	dm = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[153])))
	v = m.Env.X_PyType_Lookup(m, aX, aY)
	a = m.M
	if v == 0 {
		goto am
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+136))
	if a0 != 0 {
		goto an
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	w = v
	a2 = aZ
ap:
	do = m.G43
	if a2 == do {
		goto aq
	}
	C = w
	z = 0
	a7 = b + 60
	a8 = -2147483648
ar:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	D = Fn13451(m, C, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if z == a9 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	if D == be {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(E)+92))
	am = dp
as:
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	if x == 0 {
		goto at
	}
	dq = m.G5
	if x != dq {
		goto au
	}
at:
	bj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bj != 0 {
		am = bj
		goto as
	}
	an = 0
	F = an
	p = an
	q = an
av:
	ds = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[154])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bn == 0 {
		goto aw
	}
	du = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	f = du
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	G = 366
	if f != 0 {
		goto ay
	}
	g = 0
	h = G
a:
	Fn13432(m, g)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn13432(m, eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn13432(m, er)
	a = m.M
	cF = m.G1
	Fn13461(m, cF+56918, h, cF+2597)
	a = m.M
	Fn13593(m, E, b+76, b+68, b+72)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	T = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if T == 0 {
		ae = B
		goto n
	}
	k = Fn13458(m, d, T)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	if k == 0 {
		ae = B
		goto n
	}
	es = m.G31
	if k == es {
		goto E
	}
	et = m.G30
	if k == et {
		goto E
	}
	eu = m.G5
	if k != eu {
		goto az
	}
E:
	ev = m.G31
	aI = base.B2i32(k == ev)
aA:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if aI < 0 {
		ae = B
		goto n
	}
	if aI != 0 {
		goto aB
	}
	ex = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13485(m, ex, aG, B, aH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = ad
n:
	Fn13594(m, E, p, F, q)
	a = m.M
	l = ae
	n = 365
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		s = l
		V = n
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		s = l
		V = n
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		s = l
		V = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	s = l
	V = n
	goto f
g:
	l = 0
	n = 365
	goto d
al:
	aW = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, u, j, aS)
	a = m.M
	if aW == 0 {
		goto g
	}
	d = aW
	goto y
ak:
	dk = m.G4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetObject(m, dl, aT)
	a = m.M
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
aC:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, ez, b+56, int32(-2147483647), aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if U != 0 {
		goto aD
	}
	l = aJ
	n = 375
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	g = aE
	h = aF
	goto a
H:
	aE = f
	aF = 366
	goto o
p:
	cr = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = F
	if ac == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	eh = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[156])))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(ei)+64))
	if cz != 0 {
		goto aE
	}
	ej = m.Env.PyObject_Call(m, d, cy, int32(0))
	a = m.M
	A = ej
I:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto J
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if A == 0 {
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		o = S
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		o = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = S
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(aD))) = cq + 1
	S = aD
	goto p
m:
	aB = 365
	aC = 0
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		l = aC
		n = aB
		goto d
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		l = aC
		n = aB
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = aC
	n = aB
	goto d
am:
	ef = m.G4
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetObject(m, eg, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
an:
	aa = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, v, j, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	if aa == 0 {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	w = aa
	a2 = dn
	goto ap
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+8))
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a3 + 1
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto L
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	C = ab
	z = al
	a7 = b + 56
	a8 = 1
	goto ar
au:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bk + 1
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bl {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bl + 1
aI:
	dr = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	F = x
	p = ao
	q = dr
	goto av
aw:
	dv = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	f = dv
	goto ax
ay:
	bo = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[157])))
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[158])))
	dx = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dw, ap, dx)
	a = m.M
	if H == 0 {
		goto aJ
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = H
aL:
	br = Fn13609(m, f, I)
	a = m.M
	if br < 0 {
		g = f
		h = G
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if br != 0 {
		goto aM
	}
	bu = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[157])))
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[159])))
	dC = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ar, dC)
	a = m.M
	if J == 0 {
		goto aN
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bv + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = J
aP:
	bx = Fn13609(m, f, K)
	a = m.M
	if bx < 0 {
		g = f
		h = G
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if bx != 0 {
		goto P
	}
	dG = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[154])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bD == 0 {
		goto aQ
	}
	dI = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	e = dI
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	L = 369
	if e != 0 {
		goto aS
	}
	g = 0
	h = L
	goto a
aJ:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aT
	}
	dy = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bq, dz)
	a = m.M
	if dA == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	aq = Fn13464(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	if aq == 0 {
		g = f
		h = G
		goto a
	}
	I = aq
	goto aL
aQ:
	dJ = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	e = dJ
	goto aR
P:
	at = m.G30
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= bG {
		S = at
		goto p
	}
	cq = bG
	aD = at
	goto K
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto P
aN:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aU
	}
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bw, dE)
	a = m.M
	if dF == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	as = Fn13464(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	if as == 0 {
		g = f
		h = G
		goto a
	}
	K = as
	goto aP
aS:
	bH = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[157])))
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[160])))
	dL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dK, au, dL)
	a = m.M
	if N == 0 {
		goto aV
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bI + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = N
aX:
	bK = Fn13609(m, e, O)
	a = m.M
	if bK < 0 {
		g = e
		h = L
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bK != 0 {
		goto aY
	}
	bN = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[157])))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[161])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aw, dQ)
	a = m.M
	if P == 0 {
		goto aZ
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = P
a1:
	bQ = Fn13609(m, e, Q)
	a = m.M
	if bQ < 0 {
		g = e
		h = L
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if bQ != 0 {
		goto U
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[160])))
	r = Fn13450(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bV = 372
	if r != 0 {
		goto a2
	}
	g = 0
	h = bV
	goto a
aV:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto V
	}
	dM = m.G11
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bJ, dN)
	a = m.M
	if dO != 0 {
		goto a3
	}
	aE = e
	aF = 369
	goto o
V:
	av = Fn13464(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if av == 0 {
		g = e
		h = L
		goto a
	}
	O = av
	goto aX
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a2:
	dW = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[154])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dX)+76))
	if b0 == 0 {
		goto a4
	}
	dY = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, c, bZ, r)
	a = m.M
	b1 = dY
a5:
	if b1 < 0 {
		g = r
		h = bV
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	d0 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[151])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b6 == b4 {
		goto a6
	}
	d2 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	i = d2
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	b7 = 373
	if i != 0 {
		goto a8
	}
	g = 0
	h = b7
	goto a
U:
	ay = m.G31
	bY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bY < 1073741824 {
		cq = bY
		aD = ay
		goto K
	}
	S = ay
	goto p
aY:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto U
aZ:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto Y
	}
	dR = m.G11
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bP, dS)
	a = m.M
	if dT != 0 {
		goto a9
	}
	aE = e
	aF = 369
	goto o
Y:
	ax = Fn13464(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if ax == 0 {
		g = e
		h = L
		goto a
	}
	Q = ax
	goto a1
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a4:
	dZ = m.Env.PyObject_SetAttr(m, c, bZ, r)
	a = m.M
	b1 = dZ
	goto a5
a6:
	d3 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	i = d3
	goto a7
a8:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b8 + 1
ba:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	R = m.Env.PyObject_VectorcallMethod(m, d5, b+56, int32(-2147483647), b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if ca < 1073741824 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
t:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	if R == aA {
		g = aA
		h = b7
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	Fn13432(m, p)
	a = m.M
	Fn13432(m, F)
	a = m.M
	Fn13432(m, q)
	a = m.M
	d6 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[156])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d7)+64))
	if ci != 0 {
		goto bc
	}
	d8 = m.Env.PyObject_Call(m, d, ch, int32(0))
	a = m.M
	y = d8
u:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aa
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if y == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto h
bb:
	az = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cc = az
be:
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto t
bd:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb
	goto be
bc:
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+19531)
	a = m.M
	if ea != 0 {
		y = cg
		goto u
	}
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, d, ch, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cj != 0 {
		y = cj
		goto u
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto bf
	}
	ec = m.G1
	ed = m.G12
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+56327)
	a = m.M
bf:
	y = 0
	goto u
aE:
	ek = m.G1
	el = m.Env.Py_EnterRecursiveCall(m, ek+19531)
	a = m.M
	if el != 0 {
		goto ab
	}
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, d, cy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cA != 0 {
		A = cA
		goto I
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto ab
	}
	en = m.G1
	eo = m.G12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+56327)
	a = m.M
ab:
	A = 0
	goto I
aB:
	Fn13432(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn13432(m, B)
	a = m.M
	Fn13432(m, aH)
	a = m.M
	Fn13594(m, E, p, F, q)
	a = m.M
	goto h
az:
	ew = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aI = ew
	goto aA
aD:
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cP {
		goto ac
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cQ
	if cQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ac:
	cR = m.G31
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < cS {
		o = cR
		goto c
	}
	cT = m.G31
	*(*int32)(unsafe.Add(a, uint32(cT))) = cS + 1
	o = cT
	goto c
}
func Fn14422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, di, b, d, dj, dk, aZ, dl, dm, dn, a0, do, ao, dp, A, a1 int32
	var a2, dq, dr, ds, a3, a4, l, a5, dt, ap, du, B, a6, a7, dv, dw int32
	var dx, a8, q, dy, dz, aq, ar, a9, ba, bb, bc, C, r, bd, be, dA int32
	var dB, dC, bf, bg, bh, bi, bj, bk, bl, bm, dD, as, dE, D, bn, dF int32
	var bo, bp, dG, dH, dI, at, dJ, au, E, bq, br, dK, av, bs, dL, dM int32
	var F, dN, bt, dO, bu, dP, dQ, e, aw, dR, bv, bw, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, aa, d3, ax, ab, bx, i, d4, by, ay int32
	var d5, bz, d6, d7, f, bA, az, aA, d8, bB, bC, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ac, ek, ad, aB, bD, n, aC, el, em, en int32
	var bE, eo, ep, bF, bG, bH, bI, bJ, G, bK, bL, bM, bN, eq, er, H int32
	var bO, bP, ae, aD, bQ, bR, bS, es, aE, et, I, bT, bU, eu, ev, ew int32
	var bV, k, bW, ex, aF, ey, J, bX, bY, ez, eA, eB, bZ, s, eC, eD int32
	var aG, aH, b0, b1, b2, b3, K, t, b4, b5, eE, eF, eG, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, eH, aI, eI, L, ce, eJ, cf, cg, eK, eL, eM int32
	var aJ, eN, aK, N, ch, ci, eO, aL, cj, eP, eQ, O, eR, ck, eS, cl int32
	var eT, eU, g, aM, eV, cm, cn, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, af, e7, ag, aN, co, j, e8, cp, aO, e9, cq, fa, fb, h int32
	var cr, aP, fc, cs, ct, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var ah, fo, aQ, ai, cu, o, aR, fp, fq, fr, cv, fs, ft, cw, cx, cy int32
	var cz, cA, P, Q, R, S, u, cB, cC, v, w, x, cD, cE, T, U int32
	var aj, ak, cF, cG, cH, cI, cJ, cK, fu, fv, V, cL, cM, al, aS, cN int32
	var cO, aT, cP, fw, p, fx, fy, aU, aV, cQ, cR, cS, cT, y, W, cU int32
	var cV, cW, X, cX, cY, cZ, c0, c1, c2, c3, c4, fz, am, c5, c6, aW int32
	var z, c7, fA, fB, fC, fD, an, c8, c9, da, db, aX, dc, fE, dd, Y int32
	var Z, de, df, c, fF, dg, fG, dh int32
	aY = 0
	di = m.G0
	b = di - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dj {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		dh = aY
	}
ak:
	m.G0 = b + 48
	return dh
s:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dh = fG
	goto ak
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn14076(m, l0)
	a = m.M
	goto s
a:
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fF == 0 {
		goto e
	}
	Fn14333(m, 0)
	a = m.M
	dg = m.G1
	Fn14065(m, dg+5438, c, dg+2827)
	a = m.M
	goto e
f:
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < de {
		c = Z
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = df
	if df != 0 {
		c = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	c = Z
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c7 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c7 + 1
al:
	fA = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fB
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	an = m.Env.PyObject_VectorcallMethod(m, fD, b+16, int32(-2147483645), int32(0))
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto t
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	if an != 0 {
		goto am
	}
	c = 726
	goto a
h:
	a5 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[163])))
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[165])))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ap, du)
	a = m.M
	if B == 0 {
		goto an
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		q = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 1
	q = B
u:
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dz = m.G43
	if dy == dz {
		goto ao
	}
	C = l
	r = 0
	bd = b + 16 | 4
	be = -2147483645
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	dA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dA
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dC
	bf = Fn14063(m, C, bd, be)
	a = m.M
	if r == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto v
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto w
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if bf != 0 {
		goto aq
	}
	c = 715
	goto a
aj:
	if l2 != 0 {
		goto ar
	}
	c = 725
	goto a
ai:
	dk = m.G5
	if l2 == dk {
		goto as
	}
	aZ = 709
	if l2 == 0 {
		c = aZ
		goto a
	}
	dl = m.G1
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetString(m, dn, dl+79133)
	a = m.M
	c = aZ
	goto a
as:
	a0 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	ao = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[164])))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, do, ao, dp)
	a = m.M
	if A == 0 {
		goto at
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		l = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
	l = A
	goto h
at:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto x
	}
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, a2, dr)
	a = m.M
	if ds != 0 {
		goto au
	}
	c = 715
	goto a
x:
	a3 = Fn14068(m, ao)
	a = m.M
	if a3 != 0 {
		l = a3
		goto h
	}
	c = 715
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		aW = l2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4 + 1
	aW = l2
	goto g
an:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto av
	}
	dv = m.G11
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, a7, dw)
	a = m.M
	if dx == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a8 = Fn14068(m, ap)
	a = m.M
	if a8 != 0 {
		q = a8
		goto u
	}
aw:
	Y = l
	Z = 715
	goto f
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a9 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9 + 1
ax:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ba + 1
ay:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	C = aq
	r = ar
	bd = b + 16
	be = 4
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf
	bm = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[163])))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[165])))
	dE = *(*int32)(unsafe.Add(a, uint32(as)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dD, as, dE)
	a = m.M
	if D == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if bn < 1073741824 {
		goto aA
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dF == D {
		goto j
	}
z:
	bS = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[163])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[164])))
	et = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, es, aE, et)
	a = m.M
	if I == 0 {
		goto aB
	}
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		k = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bT + 1
	k = I
A:
	bW = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[163])))
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[165])))
	ey = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aF, ey)
	a = m.M
	if J == 0 {
		goto aC
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		s = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bX + 1
	s = J
B:
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eD = m.G43
	if eC == eD {
		goto aD
	}
	K = k
	t = 0
	b4 = b + 16 | 4
	b5 = -2147483645
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	eE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	b6 = Fn14063(m, K, b4, b5)
	a = m.M
	if t == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto C
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cb {
		goto D
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cc
	if cc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if b6 != 0 {
		goto aF
	}
	c = 720
	goto a
l:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cP {
		p = aT
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cP + 1
	fw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = fw
aG:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fy = m.G43
	if fx == fy {
		goto aH
	}
	y = 0
	W = p
	cU = b + 20
	cV = -2147483648
aI:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	X = Fn14063(m, W, cU, cV)
	a = m.M
	if y == cW {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cZ {
		goto E
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c0
	if c0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	c1 = 725
	if X == 0 {
		c = c1
		goto a
	}
	c2 = Fn14343(m, l0, X, b+44)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		goto F
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if c2 == 1 {
		goto aJ
	}
	if c2 != 0 {
		c = c1
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aW = fz
	goto g
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cJ {
		goto H
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cK
	if cK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	V = Fn14063(m, fv, b+12, -2147483647)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	al = 723
	if V == 0 {
		c = al
		goto a
	}
	aS = 0
	Fn14098(m, V, aS, aS, aS)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cN {
		c = al
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cO
	if cO != 0 {
		c = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = al
	goto a
J:
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cF {
		c = ak
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cG
	if cG != 0 {
		c = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	c = ak
	goto a
b:
	if T == 0 {
		c = U
		goto a
	}
	aj = T
	ak = U
	goto J
c:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		T = w
		U = x
		goto b
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		T = w
		U = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	T = w
	U = x
	goto b
d:
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if Q == 0 {
		T = R
		U = S
		goto b
	}
	v = Q
	w = R
	x = S
	goto c
j:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		F = av
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
	dL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	F = dM
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	dN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[169])))
	dO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bu == 0 {
		goto aM
	}
	dP = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, F, bt)
	a = m.M
	e = dP
aN:
	if e != 0 {
		goto aO
	}
	c = 718
	goto a
L:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1073741823 < au {
		goto M
	}
	br = au + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	if bq != E {
		goto z
	}
	goto j
az:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto N
	}
	dG = m.G11
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bp, dH)
	a = m.M
	if dI != 0 {
		goto aP
	}
	c = 716
	goto a
aA:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	au = bo
	E = D
	goto L
N:
	at = Fn14068(m, as)
	a = m.M
	if at != 0 {
		goto aQ
	}
	c = 716
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(at)))
	au = dJ
	E = at
	goto L
M:
	if bq != E {
		goto z
	}
	goto j
aM:
	dQ = m.Env.PyObject_GetAttr(m, F, bt)
	a = m.M
	e = dQ
	goto aN
aO:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G17
	if aw != dR {
		goto aR
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv <= 1073741823 {
		goto aS
	}
	i = e
n:
	d4 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[170])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bz == 0 {
		goto aT
	}
	d6 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ay, by)
	a = m.M
	f = d6
aU:
	bA = 0
	az = 718
	if f != 0 {
		goto aV
	}
	Q = bA
	R = 0
	S = az
	u = i
	goto d
O:
	if 1073741823 < ax {
		i = ab
		goto n
	}
	bx = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		i = ab
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = ab
	goto n
aR:
	dS = m.G36
	if aw != dS {
		goto aW
	}
	dT = m.G36
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+44))
	dV = m.T0[dU].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aa = dV
P:
	if aa != 0 {
		goto aX
	}
	v = e
	w = 0
	x = 718
	goto c
aS:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	ax = bw
	ab = e
	goto O
aW:
	dW = m.G35
	if aw == dW {
		dX = m.G35
		dY = *(*int32)(unsafe.Add(a, uint32(dX)+44))
		dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aa = dZ
		goto P
	}
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[171])))
	d2 = m.Env.PyObject_Format(m, e, d1)
	a = m.M
	aa = d2
	goto P
aX:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = d3
	ab = aa
	goto O
aT:
	d7 = m.Env.PyObject_GetAttr(m, ay, by)
	a = m.M
	f = d7
	goto aU
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = m.G17
	if aA != d8 {
		goto aY
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if bB <= 1073741823 {
		goto aZ
	}
	n = f
o:
	aC = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = el
	em = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = em
	en = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	bE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	eo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bG = 25
	bH = 31
	bI = 2
	bJ = 7
	G = Fn14409(m, b+16, eo+ep+69, bF<<(uint(bG)%32)>>(uint(bH)%32)+int32(uint32(bF)>>(uint(bI)%32))&bJ|(bE<<(uint(bG)%32)>>(uint(bH)%32)+int32(uint32(bE)>>(uint(bI)%32))&bJ))
	a = m.M
	if G == 0 {
		Q = bA
		R = n
		S = az
		u = i
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	eq = m.G10
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	H = Fn14063(m, er, b+12, -2147483647)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	ae = 718
	if H == 0 {
		c = ae
		goto a
	}
	aD = 0
	Fn14098(m, H, aD, aD, aD)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		c = ae
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		c = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = ae
	goto a
T:
	if 1073741823 < aB {
		n = ad
		goto o
	}
	bD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		n = ad
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = ad
	goto o
aY:
	d9 = m.G36
	if aA != d9 {
		goto a0
	}
	ea = m.G36
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
	ec = m.T0[eb].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ac = ec
U:
	if ac != 0 {
		goto a1
	}
	Q = f
	R = 0
	S = az
	u = i
	goto d
aZ:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	ad = f
	aB = bC
	goto T
a0:
	ed = m.G35
	if aA == ed {
		ee = m.G35
		ef = *(*int32)(unsafe.Add(a, uint32(ee)+44))
		eg = m.T0[ef].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ac = eg
		goto U
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[171])))
	ej = m.Env.PyObject_Format(m, f, ei)
	a = m.M
	ac = ej
	goto U
a1:
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = ac
	aB = ek
	goto T
aB:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto V
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bU, ev)
	a = m.M
	if ew != 0 {
		goto a2
	}
	c = 720
	goto a
V:
	bV = Fn14068(m, aE)
	a = m.M
	if bV != 0 {
		k = bV
		goto A
	}
	c = 720
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aC:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto W
	}
	ez = m.G11
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bY, eA)
	a = m.M
	if eB != 0 {
		goto a3
	}
	Y = k
	Z = 720
	goto f
W:
	bZ = Fn14068(m, aF)
	a = m.M
	if bZ != 0 {
		s = bZ
		goto B
	}
	Y = k
	Z = 720
	goto f
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aD:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b0 + 1
a4:
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b1 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b1 + 1
a5:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto X
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	K = aG
	t = aH
	b4 = b + 16
	b5 = 4
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b6
	cd = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[163])))
	aI = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[165])))
	eI = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aI, eI)
	a = m.M
	if L == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if ce < 1073741824 {
		goto a7
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eJ != L {
		goto l
	}
Y:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		O = aL
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
	eP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	O = eQ
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	eR = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[169])))
	eS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cl == 0 {
		goto a9
	}
	eT = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, O, ck)
	a = m.M
	g = eT
ba:
	if g != 0 {
		goto bb
	}
	c = 723
	goto a
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741823 < aK {
		goto aa
	}
	ci = aK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	if ch != N {
		goto l
	}
	goto Y
a6:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto ab
	}
	eK = m.G11
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cg, eL)
	a = m.M
	if eM != 0 {
		goto bc
	}
	c = 721
	goto a
a7:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	aK = cf
	N = L
	goto Z
ab:
	aJ = Fn14068(m, aI)
	a = m.M
	if aJ != 0 {
		goto bd
	}
	c = 721
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bd:
	eN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = eN
	N = aJ
	goto Z
aa:
	if ch != N {
		goto l
	}
	goto Y
a9:
	eU = m.Env.PyObject_GetAttr(m, O, ck)
	a = m.M
	g = eU
	goto ba
bb:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = m.G17
	if aM != eV {
		goto be
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm <= 1073741823 {
		goto bf
	}
	j = g
p:
	e8 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[170])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cq == 0 {
		goto bg
	}
	fa = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, aO, cp)
	a = m.M
	h = fa
bh:
	cr = 723
	if h != 0 {
		goto bi
	}
	v = j
	w = 0
	x = cr
	goto c
ac:
	if 1073741823 < aN {
		j = ag
		goto p
	}
	co = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		j = ag
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = ag
	goto p
be:
	eW = m.G36
	if aM != eW {
		goto bj
	}
	eX = m.G36
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+44))
	eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	af = eZ
ad:
	if af == 0 {
		aj = g
		ak = 723
		goto J
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = af
	aN = e7
	goto ac
bf:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	ag = g
	aN = cn
	goto ac
bj:
	e0 = m.G35
	if aM == e0 {
		e1 = m.G35
		e2 = *(*int32)(unsafe.Add(a, uint32(e1)+44))
		e3 = m.T0[e2].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		af = e3
		goto ad
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[171])))
	e6 = m.Env.PyObject_Format(m, g, e5)
	a = m.M
	af = e6
	goto ad
bg:
	fb = m.Env.PyObject_GetAttr(m, aO, cp)
	a = m.M
	h = fb
	goto bh
bi:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fc = m.G17
	if aP != fc {
		goto bk
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if cs <= 1073741823 {
		goto bl
	}
	o = h
q:
	aR = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	cv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	fs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cx = 25
	cy = 31
	cz = 2
	cA = 7
	P = Fn14409(m, b+16, fs+ft+69, cw<<(uint(cx)%32)>>(uint(cy)%32)+int32(uint32(cw)>>(uint(cz)%32))&cA|(cv<<(uint(cx)%32)>>(uint(cy)%32)+int32(uint32(cv)>>(uint(cz)%32))&cA))
	a = m.M
	if P != 0 {
		goto aK
	}
	Q = j
	R = 0
	S = 723
	u = o
	goto d
ae:
	if 1073741823 < aQ {
		o = ai
		goto q
	}
	cu = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		o = ai
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = ai
	goto q
bk:
	fd = m.G36
	if aP != fd {
		goto bm
	}
	fe = m.G36
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ah = fg
af:
	if ah == 0 {
		v = j
		w = h
		x = cr
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = fo
	ai = ah
	goto ae
bl:
	ct = cs + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	aQ = ct
	ai = h
	goto ae
bm:
	fh = m.G35
	if aP == fh {
		fi = m.G35
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ah = fk
		goto af
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[171])))
	fn = m.Env.PyObject_Format(m, h, fm)
	a = m.M
	ah = fn
	goto af
aH:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cQ + 1
bn:
	cR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cR + 1
bo:
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto ag
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	y = aV
	W = aU
	cU = b + 16
	cV = 1
	goto aI
aJ:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
am:
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		goto ah
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dc {
		dd = aX
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dc + 1
	fE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dd = fE
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dd
	goto e
}
func Fn14548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cm, b, aN, aO, au, av, aP, aw, aQ, ax, aR, ay, cn, co, aS int32
	var P, aT, Q, cp, az, cq, R, aU, aA, S, aV, T, aW, U, aX, I int32
	var cr, aY, aZ, cs, ct, cu, V, cv, cw, d, c, W, aB, e, X, cx int32
	var cy, w, a0, cz, a1, a2, a3, a4, cA, a5, cB, cC, cD, a6, cE, cF int32
	var a7, cG, a8, a9, ba, bb, p, bc, bd, cH, cI, aC, aD, be, bf, cJ int32
	var Y, Z, J, aE, aF, f, bg, bh, bi, aa, g, h, cK, ab, bj, bk int32
	var ac, bl, bm, bn, cL, cM, x, K, bo, bp, aG, aH, bq, br, ad, i int32
	var q, ae, bs, y, bt, bu, bv, bw, bx, by, cN, cO, z, L, bz, bA int32
	var aI, aJ, bB, bC, j, af, r, ag, bD, A, bE, bF, bG, bH, cP, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, B, C, D, E, F, bQ, bR, aK, aL int32
	var bS, bT, bU, bV, s, t, u, v, ah, bW, bX, G, H, k, N, ai int32
	var bY, bZ, b0, b1, b2, cQ, aj, aM, ak, al, b3, l, n, o, b4, b5 int32
	var b6, b7, am, b8, b9, an, ca, cb, ao, cc, cd, ce, ap, cR, cS, cT int32
	var aq, cf, cg, ar, ch, ci, as, cj, ck, cl, O int32
	var cU, cV int64
	_, _, _, _ = cr, cu, cD, cT
	at = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aN = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == at {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto g
	}
	if au == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 18481
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 30796
	cr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aY = I + 6360
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto U
	}
	aZ = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, I+124823, b)
	a = m.M
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ci
	if ci != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	cl = m.G1
	Fn14474(m, cl+18476, 197, cl+760)
	a = m.M
	O = 0
b:
	m.G0 = b + 128
	return O
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cg
	if cg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 18481
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap + 30796
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, ap+124823, b+48)
	a = m.M
	goto g
C:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto W
	}
	bT = aB
	bU = 198
X:
	bV = 0
	s = bT
	t = bV
	u = bV
	v = bU
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		G = s
		H = t
		k = u
		N = v
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bW {
		G = s
		H = t
		k = u
		N = v
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX
	if bX != 0 {
		G = s
		H = t
		k = u
		N = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	G = s
	H = t
	k = u
	N = v
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bZ
	if bZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	if k == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	b2 = m.G1
	Fn14474(m, b2+18476, N, b2+760)
	a = m.M
	if e != 0 {
		goto Y
	}
	l = G
	n = H
	o = 0
d:
	if l == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao == 0 {
		O = o
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cc {
		O = o
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cd
	if cd != 0 {
		O = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	O = o
	goto b
e:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = cw
	c = V
	W = cv
	goto C
x:
	switch l2 + -2 {
	case 0:
		aA = at
		goto D
	case 1:
		goto Z
	default:
		goto R
	}
y:
	ay = 0
	cn = m.G1
	co = Fn14522(m, l3, l1+l2<<2, b+80, ay, b+104, l2, au, cn+18481, ay)
	a = m.M
	if co < ay {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS != 0 {
		Q = aS
		goto aa
	}
	P = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	Q = P
aa:
	if 1 < uint32(l2) {
		V = Q
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if cp == 0 {
		ce = l2
		goto B
	}
	az = l2 + 1
	if az == 2 {
		V = Q
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b+104+az<<2)))
	if cq == 0 {
		ce = az
		goto B
	}
	V = Q
	goto e
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto y
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto z
Q:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	goto A
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aV {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if aA != 0 {
		d = T
		c = aA
		W = S
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = U
	goto e
Z:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aU + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	aA = R
	goto D
S:
	aY = I + 7330
	goto T
U:
	aZ = 2
	goto V
E:
	if 1073741823 < aM {
		l = aj
		n = ak
		o = al
		goto d
	}
	b3 = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		l = aj
		n = ak
		o = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = aj
	n = ak
	o = al
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[177])))
	w = Fn14476(m, cy, b+84, -2147483647, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	if w != 0 {
		goto aj
	}
	aK = X
	aL = 199
F:
	bS = 0
	G = bS
	H = bS
	k = aK
	N = aL
	goto c
aj:
	a0 = 0
	cz = m.Env.PyObject_SetItem(m, W, w, e)
	a = m.M
	if a0 <= cz {
		goto ak
	}
	a1 = 0
	B = a0
	C = w
	D = a1
	E = a1
	F = 199
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		s = B
		t = D
		u = E
		v = F
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		s = B
		t = D
		u = E
		v = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = B
	t = D
	u = E
	v = F
	goto j
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	cA = m.G5
	if d == cA {
		a5 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5 + 25667
		cB = m.G4
		cC = *(*int32)(unsafe.Add(a, uint32(cB)))
		cD = m.Env.PyErr_Format(m, cC, a5+125044, b+32)
		a = m.M
		bT = a4
		bU = 200
		goto X
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G9
	cF = m.G1
	if a6 == cE {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[178])))
	cG = m.G28
	if a6 != cG {
		goto am
	}
al:
	a8 = m.Env.PyDict_Size(m, d)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9 <= 1073741823 {
		goto an
	}
	J = d
	aE = a8
	aF = 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	if J != 0 {
		f = J
		bg = aE
		bh = aF
		goto I
	}
	aK = 0
	aL = 200
	goto F
I:
	bi = b + 84
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	g = aa
	h = aa
ao:
	cK = Fn14549(m, f, bg, b+120, b+124, b+116, bh)
	a = m.M
	switch cK + 1 {
	case 0:
		B = g
		C = f
		D = h
		E = aa
		F = 200
		goto q
	case 1:
		goto ap
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if g == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G43
	if cL == cM {
		goto ar
	}
	ad = -2147483646
	i = 0
	q = c
	ae = bi
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bs = 0
	y = Fn14476(m, q, ae, ad, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	if i == bs {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bx = 201
	if y == 0 {
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
as:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G43
	if cN == cO {
		goto at
	}
	j = 0
	af = -2147483646
	r = c
	ag = bi
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bD = 0
	A = Fn14476(m, r, ag, af, bD)
	a = m.M
	if j == bD {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if A == 0 {
		goto K
	}
	cP = m.Env.PyDict_SetItem(m, e, A, y)
	a = m.M
	if 0 <= cP {
		goto au
	}
	B = ab
	C = f
	D = ac
	E = A
	F = bx
	goto q
M:
	f = p
	bg = 0
	bh = bb
	goto I
am:
	if a7 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bb = 0
	p = m.Env.PyObject_VectorcallMethod(m, a7, b+80, int32(-2147483647), bb)
	a = m.M
	if p != 0 {
		goto aw
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	aK = bc
	aL = 200
	goto F
an:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + ba
	J = d
	aE = a8
	aF = ba
	goto H
f:
	J = Y
	aE = Z
	aF = 0
	goto H
av:
	cJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	Y = cJ
	Z = 0
	goto f
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cH = m.G21
	if bd == cH {
		goto M
	}
	cI = m.G20
	if bd == cI {
		goto M
	}
	aC = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aD = 0
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		Y = aC
		Z = aD
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		Y = aC
		Z = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Y = aC
	Z = aD
	goto f
K:
	B = ab
	C = f
	D = ac
	E = 0
	F = bx
	goto q
ap:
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
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO <= 1073741823 {
		goto ax
	}
	l = g
	n = h
	o = e
	goto d
ar:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp + 1
az:
	aG = 3
	aH = b + 80
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		ad = aG
		i = x
		q = K
		ae = aH
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		ad = aG
		i = x
		q = K
		ae = aH
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = aG
	i = x
	q = K
	ae = aH
	goto t
at:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bz + 1
aA:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bA + 1
aB:
	aI = 3
	aJ = b + 80
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		j = z
		af = aI
		r = L
		ag = aJ
		goto v
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		j = z
		af = aI
		r = L
		ag = aJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = z
	af = aI
	r = L
	ag = aJ
	goto v
au:
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g = ab
	h = ac
	goto ao
ax:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	aj = g
	aM = bP
	ak = h
	al = e
	goto E
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = G
	aM = cQ
	ak = H
	al = 0
	goto E
}
