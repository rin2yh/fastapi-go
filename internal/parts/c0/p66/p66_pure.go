//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p65"
	"unsafe"
)

func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 123923
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Y+123345, b+32)
	a = m.M
c:
	dc = m.G1
	Fn388(m, dc+105206, 4066, dc+2422)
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
	Fn388(m, c5+105206, c0, c5+2422)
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
	R = Fn399(m, do, b+100, -2147483647)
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
	dg = Fn524(m, l3, l1+l2<<2, b+96, au, b+92, l2, as, df+106629, au)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W + 123923
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, W+123345, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 25335
	dC = m.G4
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, bd+123566, b)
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
	dN = Fn552(m, bs, dM, b+116, b+104, b+108, aC)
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
	q = Fn783(m, b+124, dX)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV + 25335
	d5 = m.G4
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, bV+123566, b+16)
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
	eg = Fn552(m, b9, ef, b+112, b+104, b+108, aL)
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
	s = Fn783(m, b+124, eq)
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
	cA = Fn783(m, b+120, ew)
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
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1891(m, l0)
	a = m.M
	goto m
b:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e7 == 0 {
		goto e
	}
	cY = m.G1
	Fn1994(m)
	a = m.M
	Fn1878(m, cY+108988, g, cY+1201)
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
	N = Fn1877(m, e6, b+16, -2147483647)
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
	Fn1912(m, N, cP, cP)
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
	j = Fn1877(m, H, b0, b1)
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
	bP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[13])))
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
	m.Env.PyErr_SetString(m, c5, c3+78268)
	a = m.M
	c = aC
	goto a
ag:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[12])))
	if c7 == 0 {
		goto r
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[18])))
	t = Fn1870(m, c9)
	a = m.M
	if t != 0 {
		goto ah
	}
	c = 129
	goto a
r:
	dd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[13])))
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
	Fn1912(m, dc, aG, aG)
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
	aL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[19])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[14])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[20])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	dF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = Fn1985(m, b+12, dF+30, aW<<25>>31+int32(uint32(aW)>>2)&7)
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
	B = Fn1877(m, dH, b+8, -2147483647)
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[23])))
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
	Fn1912(m, B, a2, a2)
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
	dK = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[15])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[16])))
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
	bd = Fn1881(m, ak)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[24])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[19])))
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
	bm = Fn1881(m, al)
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[17])))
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
	bK = Fn1993(m, l0, G, b+28)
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
	bp = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[20])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[25])))
	E = Fn1986(m, b+24, eh)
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
	F = Fn1877(m, ej, b+16, -2147483647)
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
	Fn1912(m, F, bC, bC)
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[23])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eA
	X = 138
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	I = Fn1877(m, eC, b+16, -2147483647)
	a = m.M
	if I == ca {
		c = X
		goto a
	}
	cb = 0
	Fn1912(m, I, cb, cb)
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
	eD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[15])))
	au = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[27])))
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
	k = Fn1877(m, cl, cm, cn)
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
	av = Fn1881(m, au)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[28])))
	aa = m.Env.PyObject_VectorcallMethod(m, eQ, b+12, int32(-2147483647), ay)
	a = m.M
	Fn1860(m, Z)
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
	cD = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[19])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[23])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e2 = m.G17
	if e1 == e2 {
		w = ac
		goto bc
	}
	cF = Fn1987(m, ac, e0)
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[29])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eS
	eT = m.G10
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	K = Fn1877(m, eU, b+16, -2147483647)
	a = m.M
	Fn1860(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	if K == 0 {
		g = 145
		goto b
	}
	cz = 0
	Fn1912(m, K, cz, cz)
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
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, dz, c, d, dA, dB, aQ, dC, dD, dE, dF, aR, al, dG, aS, dH int32
	var dI, e, aT, dJ, aU, am, dK, aV, dL, dM, t, aW, dN, dO, B, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, dP, Y, a7, a8, a9, an, dQ int32
	var ba, ao, dR, bb, dS, dT, h, dU, bc, dV, bd, dW, dX, q, be, bf int32
	var bg, dY, ap, dZ, C, bh, bi, d0, d1, d2, bj, u, bk, bl, bm, bn int32
	var d3, bo, aq, d4, bp, d5, d6, g, d7, d8, d9, ea, bq, D, eb, ec int32
	var ed, ee, br, bs, bt, ef, ar, eg, E, bu, bv, eh, ei, ej, bw, i int32
	var ek, el, as, at, bx, by, bz, bA, v, F, bB, bC, bD, G, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, au, bM, bN, em, bO, av, en, bP, eo, ep int32
	var Z, bQ, bR, eq, er, bS, bT, es, aw, et, H, bU, bV, eu, ev, ew int32
	var bW, f, bX, ex, ax, ey, I, bY, bZ, ez, eA, eB, b0, o, eC, b1 int32
	var ay, eD, b2, eE, eF, j, b3, b4, eG, b5, eH, b6, eI, eJ, w, b7 int32
	var b8, eK, eL, az, aA, b9, ca, cb, cc, J, x, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, eM, co, aB, eN, cp, eO, eP, k, eQ, cq int32
	var eR, cr, eS, eT, y, cs, ct, eU, eV, eW, eX, eY, aC, eZ, cu, aD int32
	var e0, cv, e1, e2, cw, K, e3, e4, e5, e6, cx, cy, e7, cz, e8, aE int32
	var e9, L, cA, cB, fa, fb, fc, cC, l, fd, fe, aF, aG, cD, cE, cF int32
	var cG, z, N, cH, cI, cJ, O, cK, cL, cM, cN, cO, cP, cQ, cR, aH int32
	var aI, cS, cT, p, aJ, cU, ff, cV, cW, cX, cY, cZ, c0, c1, fg, aK int32
	var fh, P, c2, c3, fi, fj, fk, c4, n, fl, fm, aL, aM, c5, c6, c7 int32
	var c8, c9, Q, A, da, db, R, dc, dd, de, df, dg, dh, di, dj, aN int32
	var dk, dl, fn, fo, aO, dm, S, T, dn, do, aa, ab, ac, ad, U, dp int32
	var dq, ae, af, ag, ah, dr, ds, V, W, X, ai, aj, ak, dt, du, r int32
	var s, dv, dw, b, fp, dx, fq, dy int32
	aP = 0
	dz = m.G0
	c = dz - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dA {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	default:
		dy = aP
	}
aq:
	m.G0 = c + 16
	return dy
c:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dy = fq
	goto aq
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto c
a:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fp == 0 {
		goto b
	}
	Fn7095(m, 0)
	a = m.M
	dx = m.G1
	Fn6832(m, dx+95476, b, dx+1506)
	a = m.M
	goto b
e:
	if s == 0 {
		b = r
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		b = r
		goto a
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = r
	goto a
t:
	dt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dt {
		r = aj
		s = ak
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = du
	if du != 0 {
		r = aj
		s = ak
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	r = aj
	s = ak
	goto e
f:
	if V == 0 {
		r = W
		s = X
		goto e
	}
	ai = V
	aj = W
	ak = X
	goto t
u:
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		V = ae
		W = ag
		X = ah
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ds
	if ds != 0 {
		V = ae
		W = ag
		X = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	V = ae
	W = ag
	X = ah
	goto f
g:
	dp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if ab == 0 {
		V = aa
		W = ac
		X = ad
		goto f
	}
	ae = aa
	af = ab
	ag = ac
	ah = ad
	goto u
h:
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		b = T
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		b = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	b = T
	goto a
w:
	dm = 0
	ae = dm
	af = q
	ag = 126
	ah = dm
	goto u
i:
	fn = m.G63
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aO = 0
	Fn6868(m, fo, aO, aO, aO)
	a = m.M
	b = 130
	goto a
x:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto y
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if cY != 0 {
		goto i
	}
	c1 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[34])))
	aK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[35])))
	fh = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, fg, aK, fh)
	a = m.M
	if P == 0 {
		goto ar
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c2 {
		n = P
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c2 + 1
	n = P
z:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fm = m.G43
	if fl == fm {
		goto as
	}
	c9 = c + 4
	Q = n
	A = 0
	da = -2147483648
at:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	R = Fn6824(m, Q, c9, da)
	a = m.M
	if A == db {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dc {
		goto j
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dd
	if dd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < de {
		goto A
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = df
	if df != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	dg = 128
	if R == 0 {
		b = dg
		goto a
	}
	dh = Fn7091(m, l0, R, c+12)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < di {
		goto B
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	if dj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if dh == 1 {
		goto au
	}
	if dh != 0 {
		b = dg
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dk {
		goto C
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dl
	if dl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto i
D:
	ai = f
	aj = 136
	ak = 0
	goto t
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cU {
		cV = aJ
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cU + 1
	ff = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cV = ff
av:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cV
	if p == 0 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	fd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fe = m.G43
	if fd == fe {
		goto aw
	}
	z = 0
	N = l
	cH = c + 4
	cI = -2147483648
ax:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	O = Fn6824(m, N, cH, cI)
	a = m.M
	if z == cJ {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto l
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto E
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	cO = 141
	if O == 0 {
		b = cO
		goto a
	}
	cP = Fn7091(m, l0, O, c+12)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cQ {
		goto F
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cR
	if cR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if cP == 1 {
		goto ay
	}
	if cP != 0 {
		b = cO
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cS {
		p = aH
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cT
	if cT != 0 {
		p = aH
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	p = aH
	goto d
m:
	b = 141
	goto a
G:
	if 0 <= bS {
		goto az
	}
	b = 135
	goto a
aA:
	eq = m.G31
	er = m.Env.PyObject_SetAttr(m, av, bO, eq)
	a = m.M
	bS = er
	goto G
aB:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
o:
	em = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[36])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	en = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(en)+76))
	if bP == 0 {
		goto aA
	}
	eo = m.G31
	ep = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, av, bO, eo)
	a = m.M
	bS = ep
	goto G
H:
	if bs != 0 {
		goto o
	}
	bt = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[34])))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[37])))
	eg = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ef, ar, eg)
	a = m.M
	if E == 0 {
		goto aC
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		i = E
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bu + 1
	i = E
I:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+4))
	el = m.G43
	if ek == el {
		goto aD
	}
	v = 0
	F = i
	bB = c + 4
	bC = -2147483648
aE:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	G = Fn6824(m, F, bB, bC)
	a = m.M
	if v == bD {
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
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	bI = 133
	if G == 0 {
		b = bI
		goto a
	}
	bJ = Fn7091(m, l0, G, c+12)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if bJ == 1 {
		goto aB
	}
	if bJ != 0 {
		b = bI
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto o
ap:
	if l2 != 0 {
		p = 0
		goto d
	}
	goto m
ao:
	if l2 != 0 {
		goto o
	}
	b = 133
	goto a
aF:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eb = m.G31
	if D == eb {
		goto M
	}
	ec = m.G30
	if D == ec {
		goto M
	}
	ed = m.G5
	if D != ed {
		goto aG
	}
M:
	ee = m.G31
	bs = base.B2i32(D == ee)
	goto H
an:
	if l2 != 0 {
		goto i
	}
	b = 128
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	dQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[32])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bb == 0 {
		goto aH
	}
	dS = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ao, ba)
	a = m.M
	h = dS
aI:
	if h != 0 {
		goto aJ
	}
	b = 126
	goto a
am:
	if l2 != 0 {
		goto aK
	}
	b = 125
	goto a
al:
	dB = m.G5
	if l2 == dB {
		goto aL
	}
	aQ = 124
	if l2 == 0 {
		b = aQ
		goto a
	}
	dC = m.G1
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+78268)
	a = m.M
	b = aQ
	goto a
aL:
	dF = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[31])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if aS == 0 {
		goto aM
	}
	dH = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, al, aR)
	a = m.M
	e = dH
aN:
	if e != 0 {
		goto aO
	}
	b = 125
	goto a
aM:
	dI = m.Env.PyObject_GetAttr(m, al, aR)
	a = m.M
	e = dI
	goto aN
aO:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aT + 1
aP:
	dJ = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[32])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if aV == 0 {
		goto aQ
	}
	dL = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, am, aU)
	a = m.M
	t = dL
aR:
	if t != 0 {
		goto aS
	}
	aW = 0
	aa = aW
	ab = e
	ac = 125
	ad = aW
	U = e
	goto g
aQ:
	dM = m.Env.PyObject_GetAttr(m, am, aU)
	a = m.M
	t = dM
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	B = m.Env.PyObject_VectorcallMethod(m, dO, c, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto N
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto O
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto P
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	a3 = 125
	if B == 0 {
		b = a3
		goto a
	}
	a4 = Fn7091(m, l0, B, c+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto Q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if a4 == 1 {
		goto aT
	}
	if a4 != 0 {
		b = a3
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	an = dP
	goto q
aT:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a9 {
		an = l2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9 + 1
	an = l2
	goto q
aH:
	dT = m.Env.PyObject_GetAttr(m, ao, ba)
	a = m.M
	h = dT
	goto aI
aJ:
	dU = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[38])))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bd == 0 {
		goto aU
	}
	dW = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, h, bc)
	a = m.M
	q = dW
aV:
	if q != 0 {
		goto aW
	}
	S = h
	T = 126
	goto h
aU:
	dX = m.Env.PyObject_GetAttr(m, h, bc)
	a = m.M
	q = dX
	goto aV
aW:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto R
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	bg = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[34])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[39])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dY, ap, dZ)
	a = m.M
	if C == 0 {
		goto aX
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		u = C
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bh + 1
	u = C
S:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto T
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto U
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if q != u {
		goto aF
	}
	d3 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[36])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bp == 0 {
		goto aY
	}
	d5 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aq, bo)
	a = m.M
	g = d5
aZ:
	if g != 0 {
		goto a0
	}
	b = 127
	goto a
aX:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto a1
	}
	d0 = m.G11
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bi, d1)
	a = m.M
	if d2 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bj = Fn6835(m, ap)
	a = m.M
	if bj == 0 {
		goto w
	}
	u = bj
	goto S
aY:
	d6 = m.Env.PyObject_GetAttr(m, aq, bo)
	a = m.M
	g = d6
	goto aZ
a0:
	d7 = m.G31
	if g == d7 {
		goto V
	}
	d8 = m.G30
	if g == d8 {
		goto V
	}
	d9 = m.G5
	if g != d9 {
		goto a2
	}
V:
	ea = m.G31
	cY = base.B2i32(g == ea)
	goto x
a2:
	bq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bq {
		cY = bq
		goto x
	}
	S = g
	T = 127
	goto h
aG:
	br = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= br {
		bs = br
		goto H
	}
	b = 132
	goto a
aC:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto W
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bv, ei)
	a = m.M
	if ej != 0 {
		goto a3
	}
	b = 133
	goto a
W:
	bw = Fn6835(m, ar)
	a = m.M
	if bw != 0 {
		i = bw
		goto I
	}
	b = 133
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aD:
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bx + 1
a4:
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
a5:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto X
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	v = at
	F = as
	bB = c
	bC = 1
	goto aE
az:
	bT = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[34])))
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[40])))
	et = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, es, aw, et)
	a = m.M
	if H == 0 {
		goto a6
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		f = H
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
	f = H
Y:
	bX = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[34])))
	ax = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[41])))
	ey = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ex, ax, ey)
	a = m.M
	if I == 0 {
		goto a7
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		o = I
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bY + 1
	o = I
Z:
	eC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[32])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if b2 == 0 {
		goto a8
	}
	eE = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, ay, b1)
	a = m.M
	j = eE
a9:
	b3 = 0
	b4 = 136
	if j != 0 {
		goto ba
	}
	aa = f
	ab = b3
	ac = b4
	ad = 0
	U = o
	goto g
a6:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aa
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bV, ev)
	a = m.M
	if ew != 0 {
		goto bb
	}
	b = 136
	goto a
aa:
	bW = Fn6835(m, aw)
	a = m.M
	if bW != 0 {
		f = bW
		goto Y
	}
	b = 136
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a7:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bc
	}
	ez = m.G11
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bZ, eA)
	a = m.M
	if eB == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b0 = Fn6835(m, ax)
	a = m.M
	if b0 == 0 {
		goto D
	}
	o = b0
	goto Z
a8:
	eF = m.Env.PyObject_GetAttr(m, ay, b1)
	a = m.M
	j = eF
	goto a9
ba:
	eG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[38])))
	eH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if b6 == 0 {
		goto bd
	}
	eI = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, j, b5)
	a = m.M
	w = eI
be:
	if w == 0 {
		aa = f
		ab = b3
		ac = b4
		ad = j
		U = o
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto ab
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eL = m.G43
	if eK == eL {
		goto bf
	}
	J = f
	x = 0
	cd = c + 4
	ce = -2147483646
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	cf = Fn6824(m, J, cd, ce)
	a = m.M
	if x == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	if cf != 0 {
		goto bh
	}
	b = 136
	goto a
bd:
	eJ = m.Env.PyObject_GetAttr(m, j, b5)
	a = m.M
	w = eJ
	goto be
bf:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
bi:
	ca = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ca {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ca + 1
bj:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto af
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	J = az
	x = aA
	cd = c
	ce = 3
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cf
	eM = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[32])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cp == 0 {
		goto bk
	}
	eO = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, aB, co)
	a = m.M
	k = eO
bl:
	if k != 0 {
		goto bm
	}
	b = 137
	goto a
bk:
	eP = m.Env.PyObject_GetAttr(m, aB, co)
	a = m.M
	k = eP
	goto bl
bm:
	eQ = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[42])))
	eR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cr == 0 {
		goto bn
	}
	eS = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, k, cq)
	a = m.M
	y = eS
bo:
	if y != 0 {
		goto bp
	}
	S = k
	T = 137
	goto h
bn:
	eT = m.Env.PyObject_GetAttr(m, k, cq)
	a = m.M
	y = eT
	goto bo
bp:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[43])))
	if eV == 0 {
		goto bq
	}
	eW = m.G5
	if y == eW {
		eX = m.G23
		eY = *(*int32)(unsafe.Add(a, uint32(eX)))
		aC = 0
		Fn6868(m, eY, aC, aC, aC)
		a = m.M
		b = 138
		goto a
	}
bq:
	eZ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[32])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(e0)+76))
	if cv == 0 {
		goto br
	}
	e1 = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, aD, cu, y)
	a = m.M
	cw = e1
bs:
	if 0 <= cw {
		goto bt
	}
	b = 139
	goto a
br:
	e2 = m.Env.PyObject_SetAttr(m, aD, cu, y)
	a = m.M
	cw = e2
	goto bs
bt:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e3 = m.G31
	if K == e3 {
		goto ah
	}
	e4 = m.G30
	if K == e4 {
		goto ah
	}
	e5 = m.G5
	if K != e5 {
		goto bu
	}
ah:
	e6 = m.G31
	cy = base.B2i32(K == e6)
bv:
	if cy == 0 {
		goto bw
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = e7
	goto d
bu:
	cx = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= cx {
		cy = cx
		goto bv
	}
	b = 140
	goto a
bw:
	cz = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[34])))
	aE = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[44])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aE, e9)
	a = m.M
	if L == 0 {
		goto bx
	}
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cA {
		l = L
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cA + 1
	l = L
	goto k
bx:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto by
	}
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cB, fb)
	a = m.M
	if fc == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cC = Fn6835(m, aE)
	a = m.M
	if cC != 0 {
		l = cC
		goto k
	}
	goto m
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cD + 1
bz:
	cE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cE {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cE + 1
bA:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	z = aG
	N = aF
	cH = c
	cI = 1
	goto ax
ay:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
ar:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto aj
	}
	fi = m.G11
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, c3, fj)
	a = m.M
	if fk != 0 {
		goto bB
	}
	b = 128
	goto a
aj:
	c4 = Fn6835(m, aK)
	a = m.M
	if c4 != 0 {
		n = c4
		goto z
	}
	b = 128
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
as:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c5 + 1
bC:
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c6 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c6 + 1
bD:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	c9 = c
	Q = aL
	A = aM
	da = 1
	goto at
au:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn7167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6845(m, l0)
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
	Fn7095(m, 1)
	a = m.M
	dB = m.G1
	Fn6832(m, dB+74253, ae, dB+1506)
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[35])))
	p = Fn6822(m, eR)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[45])))
	if c6 == 0 {
		goto am
	}
	c7 = m.G1
	c8 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[45]))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c7+948980+c8<<2+2488)))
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
	eH = Fn6869(m, ab, cS)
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
	I = Fn7112(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	J = 480
	if I == 0 {
		d = J
		goto a
	}
	cK = Fn7091(m, l0, I, b+28)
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
	Z = Fn6824(m, Y, ca, cb)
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
	ci = Fn7091(m, l0, Z, b+28)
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
	ei = Fn7098(m, w, o)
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
	Fn6832(m, ak+74237, 474, ak+1506)
	a = m.M
	Fn7094(m, l1, b+24, b+20, b+16)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[34])))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[46])))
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
	aD = Fn6824(m, U, br, bs)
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
	dV = Fn6869(m, T, bk)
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
	m.Env.PyErr_SetString(m, dH, dF+34428)
	a = m.M
	d = a9
	goto a
aC:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	bb = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[34])))
	ay = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[47])))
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
	az = Fn6835(m, ay)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[34])))
	aH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[48])))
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
	C = Fn6824(m, W, b+12, -2147483647)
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
	bI = Fn7091(m, l0, C, b+28)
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
	bD = Fn6835(m, aH)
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
	ef = m.Env.PyErr_Format(m, ee, ec+30297, b)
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
	b5 = Fn6835(m, aP)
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[49])))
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
	L = Fn6824(m, ad, dj, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	Fn6787(m, a6)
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
	do = Fn7091(m, l0, L, b+28)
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
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	N = b
	goto e
}
func Fn7171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6845(m, aT)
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
	Fn7095(m, 1)
	a = m.M
	eh = m.G1
	Fn6832(m, eh+18285, h, eh+1506)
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
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[49])))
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
	fS = Fn6869(m, aN, dS)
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
	dN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[45])))
	if dN == 0 {
		goto al
	}
	dO = m.G1
	dP = dN + -1
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[45]))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(dO+948980+dP<<2+2488)))
	m.Env.X_Py_NewReference(m, dQ)
	a = m.M
	a8 = dQ
	goto J
l:
	Y = 0
	al = 521
	aL = Fn7112(m, o)
	a = m.M
	if aL == Y {
		i = al
		j = Y
		k = o
		goto b
	}
	dD = Fn7091(m, l0, aL, b+12)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[50])))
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
	eE = Fn6869(m, ay, b1)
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
	ey = Fn6869(m, aw, bY)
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
	m.Env.PyErr_SetString(m, en, el+34428)
	a = m.M
	e = l0
	g = l1
	f = b
	h = bR
	goto a
ax:
	bS = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[34])))
	bm = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[51])))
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
	bV = Fn6835(m, bm)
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
	cf = Fn6824(m, az, cd, ce)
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
	eO = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[52])))
	cm = Fn7117(m, eN, eO)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eQ
	aU = 511
	eR = m.G25
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aA = Fn6824(m, eS, b+8, -2147483647)
	a = m.M
	if aA == cn {
		e = l0
		g = l1
		f = b
		h = aU
		goto a
	}
	br = 0
	Fn6868(m, aA, br, br, br)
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
	cq = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[52])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[54])))
	ct = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ct {
		cu = bt
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ct + 1
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[54])))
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
	cs = Fn6823(m, eX)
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[47])))
	n = Fn6822(m, fw)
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
	fr = Fn6869(m, aH, c2)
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
	aG = Fn7112(m, l)
	a = m.M
	if aG == 0 {
		r = aj
		s = p
		t = d
		u = l
		goto c
	}
	cW = Fn7091(m, l0, aG, b+12)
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
	Fn6787(m, fi)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fk = Fn7126(m, U, fj)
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
	e2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[34])))
	bB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[47])))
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
	q = Fn6824(m, W, aZ, aY)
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
	cH = Fn6835(m, bB)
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[46])))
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
	fg = m.Env.PyErr_Format(m, ff, fd+30297, b)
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
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[55])))
	I = Fn6822(m, fy)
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
	df = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[56])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[57])))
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
	aJ = Fn6872(m, x, J, K)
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
	ak = Fn6824(m, aK, dv, dw)
	a = m.M
	Fn6787(m, bM)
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
	a4 = Fn7114(m, ak)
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
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, dR, b, c, dS, dT, a8, dU, dV, dW, aF, dX, dY, dZ, w, d0 int32
	var d1, p, a9, ba, bb, bc, bd, aG, aH, be, d2, q, d3, d4, ac, aI int32
	var bf, bg, bh, bi, bj, R, J, bk, bl, x, bm, bn, bo, bp, aJ, d5 int32
	var bq, br, y, d6, bs, bt, bu, r, bv, d7, bw, bx, z, by, bz, bA int32
	var ad, d8, A, bB, d9, ae, af, bC, bD, bE, bF, S, K, bG, bH, bI int32
	var T, bJ, bK, bL, bM, bN, bO, bP, bQ, ea, eb, aK, aL, bR, aM, U int32
	var g, bS, bT, ec, aN, B, ed, bU, aO, bV, aP, bW, ee, h, i, j int32
	var ef, bX, aQ, eg, bY, eh, ei, e, bZ, b0, ej, ek, b1, b2, b3, ag int32
	var el, b4, em, aR, ah, ai, aj, b5, ak, s, V, en, l, W, eo, ep int32
	var b6, eq, aS, b7, aT, b8, aU, b9, aV, ca, aW, cb, er, es, et, aX int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, al, am, cm, cn, C, co int32
	var eu, cp, aY, ev, cq, ew, ex, L, ey, ez, eA, eB, an, cr, cs, ct int32
	var cu, cv, cw, aZ, cx, cy, eC, eD, eE, eF, D, a0, cz, cA, cB, cC int32
	var cD, eG, eH, eI, a1, a2, a3, cE, E, F, ao, cF, cG, t, X, cH int32
	var ap, cI, cJ, cK, cL, cM, aq, cN, cO, cP, eJ, eK, eL, N, eM, cQ int32
	var eN, eO, eP, cR, eQ, eR, eS, eT, G, cS, cT, cU, cV, cW, cX, cY int32
	var eU, cZ, c0, eV, eW, eX, k, O, Y, u, v, eY, eZ, e0, e1, e2 int32
	var a4, c1, c2, e3, e4, e5, e6, a5, P, n, o, c3, ar, c4, c5, c6 int32
	var c7, as, c8, c9, at, da, db, dc, au, dd, de, df, av, dg, dh, di int32
	var aw, dj, dk, dl, dm, dn, do, dp, dq, dr, f, e7, ds, e8, dt, e9 int32
	var fa, fb, du, fc, fd, fe, ff, H, dv, dw, dx, dy, dz, dA, dB, fg int32
	var ax, dC, dD, a6, a7, dE, dF, dG, fh, d, dH, ay, az, dI, dJ, Z int32
	var I, aA, aB, dK, dL, aC, dM, dN, fi, dO, aa, aD, ab, fj, dP, dQ int32
	var aE int64
	Q = 0
	dR = m.G0
	b = dR - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dS {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	default:
		dP = b
		dQ = Q
	}
ap:
	m.G0 = dP + 32
	return dQ
g:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	dP = ab
	dQ = fj
	goto ap
h:
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = -1
	Fn7752(m, aa)
	a = m.M
	ab = aD
	goto g
i:
	aB = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aB == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dL
	if dL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if aC == 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
l:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fi == 0 {
		aa = Z
		aD = I
		goto h
	}
	dO = m.G1
	Fn7886(m)
	a = m.M
	Fn7739(m, dO+67846, aA, dO+2712)
	a = m.M
	aa = Z
	aD = I
	goto h
H:
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		Z = l0
		I = b
		aA = az
		goto i
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ
	if dJ != 0 {
		Z = l0
		I = b
		aA = az
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	Z = l0
	I = b
	aA = az
	goto i
a:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dH == 0 {
		Z = l0
		I = b
		aA = d
		goto i
	}
	ay = dH
	az = d
	goto H
d:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < dG {
		aa = l0
		aD = b
		goto h
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = dG + 1
	aa = l0
	aD = b
	goto h
I:
	if 1073741823 < a7 {
		goto d
	}
	dE = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dE
	if dE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto d
b:
	if f == 0 {
		goto d
	}
	e7 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[58])))
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(e8)+64))
	if dt != 0 {
		goto aq
	}
	e9 = m.Env.PyObject_Call(m, f, ds, int32(0))
	a = m.M
	H = e9
J:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto K
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if dw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	dx = 146
	if H == 0 {
		d = dx
		goto a
	}
	dy = Fn7885(m, l0, H, b+28)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	if dy == 1 {
		goto ar
	}
	if dy != 0 {
		d = dx
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(dB)))
	a6 = dB
	a7 = fg
	goto I
M:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	f = dq
	goto b
as:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if at == 0 {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto m
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
m:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if au == dc {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
n:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av == df {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dg {
		goto o
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dh
	if dh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = Y
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj
	if aw == dj {
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dk {
		goto p
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl
	if dl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if v == 0 {
		f = O
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < do {
		f = O
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	if dp != 0 {
		f = O
		goto b
	}
	dq = O
	dr = v
	goto M
c:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = P
	if ar == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	as = 146
	if o == 0 {
		d = as
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		d = as
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		d = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = as
	goto a
t:
	eY = m.G31
	if k == eY {
		goto N
	}
	eZ = m.G30
	if k == eZ {
		goto N
	}
	e0 = m.G5
	if k != e0 {
		goto at
	}
N:
	e1 = m.G31
	a4 = base.B2i32(k == e1)
au:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto O
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	if a4 < 0 {
		P = Y
		n = u
		o = v
		goto c
	}
	if a4 != 0 {
		goto as
	}
	e3 = m.Env.PyThreadState_Get(m)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn7769(m, e3, e4, e5, e6)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	P = Y
	n = u
	o = v
	goto c
e:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cH
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap == cH {
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cI {
		goto u
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cJ
	if cJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK
	if t == cK {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto v
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aq == 0 {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	cP = m.G1
	Fn7739(m, cP+67740, X, cP+2712)
	a = m.M
	Fn7888(m, l1, b+24, b+16, b+20)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	N = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if N == 0 {
		P = h
		n = i
		o = j
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(eM)+64))
	if cQ != 0 {
		goto av
	}
	eN = m.Env.PyObject_Call(m, g, N, int32(0))
	a = m.M
	G = eN
P:
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		goto Q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cU {
		goto R
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cV
	if cV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	if G == 0 {
		P = h
		n = i
		o = j
		goto c
	}
	cW = Fn7885(m, l0, G, b+28)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	if cW == 1 {
		goto aw
	}
	if cW != 0 {
		P = h
		n = i
		o = j
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cZ
	k = eU
	O = cZ
	Y = h
	u = i
	v = j
	goto t
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 0 {
		t = E
		X = F
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		t = E
		X = F
		goto e
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cG
	if cG != 0 {
		t = E
		X = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	t = E
	X = F
	goto e
an:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aE
	eH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aE
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aE
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH
	if l2 == 0 {
		P = a1
		n = a2
		o = a3
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cE {
		k = l2
		O = cD
		Y = a1
		u = a2
		v = a3
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cE + 1
	k = l2
	O = cD
	Y = a1
	u = a2
	v = a3
	goto t
ao:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		goto ax
	}
	d = 146
	goto a
f:
	a0 = 146
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		d = a0
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		d = a0
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = a0
	goto a
ay:
	eE = m.G4
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetObject(m, eF, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	D = r
	goto f
az:
	eC = m.G4
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	m.Env.PyErr_SetObject(m, eD, br)
	a = m.M
	d = aJ
	goto a
x:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aN = ec
aA:
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	if B == 0 {
		goto aB
	}
	ed = m.G5
	if B != ed {
		goto aC
	}
aB:
	bU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bU != 0 {
		aN = bU
		goto aA
	}
	aO = 0
	h = aO
	i = aO
	j = aO
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aM
	ef = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[59])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bY == 0 {
		goto aE
	}
	eh = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, aQ, bX)
	a = m.M
	e = eh
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	bZ = 147
	if e != 0 {
		goto aG
	}
	E = 0
	F = bZ
	goto j
am:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	if l2 == 0 {
		D = aK
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bR {
		aM = l2
		U = aL
		g = aK
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bR + 1
	aM = l2
	U = aL
	g = aK
	goto x
al:
	dT = m.G5
	if l2 == dT {
		goto aH
	}
	a8 = 141
	if l2 == 0 {
		d = a8
		goto a
	}
	dU = m.G1
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+78268)
	a = m.M
	d = a8
	goto a
aH:
	aF = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[61])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[62])))
	w = Fn7729(m, dY, b, 1, dZ, 2)
	a = m.M
	if w == 0 {
		d = 144
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[60])))
	p = Fn7730(m, w, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		ay = w
		az = 144
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a9 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto U
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto V
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		q = aH
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = d2
aJ:
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d4 = m.G43
	if d3 == d4 {
		goto aK
	}
	bj = b + 4
	R = q
	J = aG
	bk = -2147483648
aL:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	x = Fn7732(m, R, bj, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if J == bl {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto W
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	aJ = 146
	if x == 0 {
		d = aJ
		goto a
	}
	d5 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[63])))
	y = m.Env.X_PyType_Lookup(m, bq, br)
	a = m.M
	if y == 0 {
		goto az
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d6)+136))
	if bs != 0 {
		goto aM
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		r = y
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bt + 1
	r = y
X:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	d7 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[64])))
	z = m.Env.X_PyType_Lookup(m, bw, bx)
	a = m.M
	if z == bv {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+136))
	if bz != 0 {
		goto aN
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bA + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	A = z
	bB = by
aP:
	d9 = m.G43
	if bB == d9 {
		goto aQ
	}
	S = A
	K = 0
	bG = b + 4
	bH = -2147483648
aR:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	T = Fn7732(m, S, bG, bH)
	a = m.M
	if K == bI {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto Y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bN
	if T == bN {
		D = r
		goto f
	}
	bO = Fn7885(m, l0, T, b+28)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bP {
		goto Z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ
	if bQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	if bO == 1 {
		goto aS
	}
	if bO != 0 {
		D = r
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = ea
	U = eb
	g = r
	goto x
aK:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf + 1
aT:
	bg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bg + 1
aU:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto aa
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	bj = b
	R = aI
	J = ac
	bk = 1
	goto aL
aM:
	bu = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, y, x, bq)
	a = m.M
	if bu == 0 {
		d = aJ
		goto a
	}
	r = bu
	goto X
aN:
	ad = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, z, x, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	if ad == 0 {
		D = r
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	A = ad
	bB = d8
	goto aP
aQ:
	ae = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC + 1
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		goto ab
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	S = af
	K = ae
	bG = b
	bH = 1
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	Fn7762(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ab = b
	goto g
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bV + 1
aX:
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bW {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bW + 1
aY:
	ee = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	h = B
	i = aP
	j = ee
	goto aD
aE:
	ei = m.Env.PyObject_GetAttr(m, aQ, bX)
	a = m.M
	e = ei
	goto aF
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = m.G20
	if b0 == ej {
		goto aZ
	}
	ek = m.G21
	if b0 != ek {
		goto a0
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b1 <= 1073741823 {
		goto a1
	}
	ak = 0
	s = e
	V = 0
A:
	en = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = ak
	W = en
B:
	if V != 0 {
		goto a2
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ep = m.G20
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eo != ep {
		goto a3
	}
	if b6 <= l {
		goto ac
	}
	eq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(eq+l<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b7 < 1073741824 {
		aU = aS
		b9 = b7
		goto ad
	}
	aV = aS
ae:
	cl = aV
	al = l + 1
a4:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cl
	if am == 0 {
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cm {
		goto C
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cn
	if cn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = co + 1
a5:
	eu = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[65])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cq == 0 {
		goto a6
	}
	ew = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, aY, cp)
	a = m.M
	L = ew
a7:
	if L == 0 {
		cv = C
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ey
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	an = m.Env.PyObject_VectorcallMethod(m, eB, b, int32(-2147483644), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cs
	if cs != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto ag
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	if an != 0 {
		goto a9
	}
	cv = 0
a8:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	E = cv
	F = 148
	goto j
ah:
	if 1073741823 < aR {
		ak = ah
		s = ai
		V = aj
		goto A
	}
	b5 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		ak = ah
		s = ai
		V = aj
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ak = ah
	s = ai
	V = aj
	goto A
a0:
	ag = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if ag != 0 {
		goto ba
	}
	t = 0
	X = 147
	goto e
a1:
	b2 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	b3 = 0
	aR = b2
	ah = b3
	ai = e
	aj = b3
	goto ah
ba:
	el = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if b4 == 0 {
		E = 0
		F = 147
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = em
	ah = -1
	ai = ag
	aj = b4
	goto ah
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cc {
		goto ai
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cd
	if cd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ai:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce
	if i == ce {
		goto E
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto E
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if j == 0 {
		f = g
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		f = g
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ck
	if ck == 0 {
		dq = g
		dr = j
		goto M
	}
	f = g
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto D
a2:
	ca = m.T0[V].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ca != 0 {
		cl = ca
		al = l
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == aW {
		goto D
	}
	er = m.G22
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = Fn7775(m, cb, es)
	a = m.M
	if et == 0 {
		E = aW
		F = bZ
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ad:
	*(*int32)(unsafe.Add(a, uint32(aU))) = b9 + 1
	aV = aU
	goto ae
a3:
	if b6 <= l {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s+16+l<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b8 {
		aV = aT
		goto ae
	}
	aU = aT
	b9 = b8
	goto ad
a6:
	ex = m.Env.PyObject_GetAttr(m, aY, cp)
	a = m.M
	L = ex
	goto a7
a9:
	aZ = 0
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cx {
		l = al
		W = aZ
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cy
	if cy != 0 {
		l = al
		W = aZ
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	l = al
	W = aZ
	goto B
ax:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cC
	a6 = l2
	a7 = cC
	goto I
av:
	eO = m.G1
	eP = m.Env.Py_EnterRecursiveCall(m, eO+19374)
	a = m.M
	if eP != 0 {
		goto aj
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, g, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		G = cR
		goto P
	}
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto aj
	}
	eR = m.G1
	eS = m.G12
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+55649)
	a = m.M
aj:
	G = 0
	goto P
aw:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c0
	eV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	eX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ab = b
	goto g
at:
	e2 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	a4 = e2
	goto au
aq:
	fa = m.G1
	fb = m.Env.Py_EnterRecursiveCall(m, fa+19374)
	a = m.M
	if fb != 0 {
		goto ak
	}
	du = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, f, ds, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if du != 0 {
		H = du
		goto J
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		goto ak
	}
	fd = m.G1
	fe = m.G12
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+55649)
	a = m.M
ak:
	H = 0
	goto J
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ab = b
	goto g
}
func Fn9349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8975(m, V)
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
	Fn9279(m)
	a = m.M
	Fn8947(m, eM+25201, j, eM+967)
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
	aP = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[67])))
	bC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[68])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[69])))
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
	m.Env.PyErr_SetString(m, eU, eS+78268)
	a = m.M
	g = l0
	i = l1
	h = b
	j = b0
	goto a
ax:
	eV = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[70])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[71])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[71])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[71])))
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
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[72])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[73])))
	bv = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[74])))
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
	cv = Fn8967(m, bv)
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[75])))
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
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[76])))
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
	fF = m.Env.Py_EnterRecursiveCall(m, fE+19374)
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
	m.Env.PyErr_SetString(m, fJ, fH+55649)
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
	c5 = Fn9287(m, l0, ai, b+60)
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
	gE = Fn9329(m)
	a = m.M
	if gE != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei
	el = m.G1
	if y != 0 {
		goto bh
	}
	em = 30434
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + em
	gF = m.G25
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, el+59554, b+32)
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
	f0 = Fn8997(m, dq, fZ)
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
	f8 = m.Env.PyErr_Format(m, f7, f5+123429, b)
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
	dE = 30434
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dD + dE
	f9 = m.G25
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, dD+59554, b+16)
	a = m.M
	aq = e
	ar = dC
	as = bJ
	goto g
bo:
	dE = 123923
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
	ge = Fn9332(m, gd, 2)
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
	gl = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[77])))
	gm = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gn = m.G17
	if gm == gn {
		Y = a1
		goto bu
	}
	d3 = Fn9299(m, a1, gl)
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[78])))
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[79])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[80])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[81])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[82])))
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
	em = 123923
	goto bi
}
func Fn10609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, b, am, cZ, ab, ac, an, ad, ao, c0, c1, ap, c2, aq, c3, ar int32
	var ae, c4, L, c5, c6, c7, N, as, at, O, au, af, ag, av, c8, aw int32
	var c9, ax, w, da, ay, c, db, az, dc, dd, D, de, aA, aB, aC, df int32
	var dg, dh, P, aD, aE, aF, di, dj, aG, aH, aI, dk, dl, dm, dn, aJ int32
	var aK, aL, aM, aN, do, dp, t, aO, aP, B, dq, dr, ds, dt, aQ, aR int32
	var aS, aT, aU, aV, du, dv, Q, aW, aX, aY, aZ, dw, a0, dx, a1, dy int32
	var dz, C, dA, dB, a2, a3, a4, dC, a5, dD, a6, dE, dF, j, a7, dG int32
	var dH, a8, ah, dI, a9, ba, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bb int32
	var dS, bc, dT, dU, n, dV, bd, be, dW, dX, dY, bf, dZ, bg, bh, bi int32
	var d0, R, bj, bk, d1, bl, d2, bm, d3, d4, o, bn, bo, ai, d5, d6 int32
	var S, bp, aj, bq, br, bs, bt, bu, bv, l, bw, bx, d7, by, d8, bz int32
	var d9, ea, bA, bB, bC, bD, d, eb, bE, ec, bF, ed, ee, p, H, ef int32
	var eg, eh, ei, bG, bH, bI, bJ, k, ej, bK, ek, bL, el, em, q, en int32
	var eo, ep, eq, bM, bN, bO, bP, er, bQ, es, bR, et, eu, r, bS, bT int32
	var bU, ev, ew, h, bV, ak, bW, bX, bY, bZ, b0, b1, b2, ex, ey, u int32
	var b3, b4, ez, eA, eB, eC, b5, b6, b7, b8, b9, ca, cb, cc, eD, eE int32
	var eF, T, cd, ce, cf, cg, eG, ch, eH, ci, eI, eJ, s, cj, ck, cl int32
	var eK, eL, i, cm, al, cn, co, cp, cq, cr, cs, ct, eM, eN, v, cu int32
	var cv, eO, eP, eQ, eR, cw, cx, cy, cz, cA, eS, eT, eU, U, cB, cC int32
	var cD, cE, x, y, z, A, cF, cG, I, J, cH, cI, V, cJ, cK, cL int32
	var cM, W, X, Y, e, f, g, cN, E, F, G, cO, cP, cQ, cR, Z int32
	var cS, cT, aa, cU, cV, K int32
	var eV, eW, eX, cW, cX int64
	var eY, eZ float64
	_, _, _ = c7, de, dh
	cY = m.G0
	b = cY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ
	eV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eV
	if l3 == 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto m
	}
	if ab == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 48730
	de = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aA = D + 6331
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto ae
	}
	aB = 2
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto ag
	}
	aC = D + 30434
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, D+123345, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	aF = m.G1
	Fn10459(m, aF+48709, 252, aF+1804)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
A:
	aH = 0
	if aH <= aG {
		goto ai
	}
	aI = 0
	e = aI
	f = aI
	g = 264
a:
	cN = m.G1
	Fn10459(m, cN+48709, g, cN+1804)
	a = m.M
	E = e
	F = f
	G = aH
B:
	if E == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		K = G
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		K = G
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cV
	if cV != 0 {
		K = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = G
	goto f
aj:
	di = m.G31
	dj = m.Env.PyObject_SetAttr(m, c, ay, di)
	a = m.M
	aG = dj
	goto A
g:
	da = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[85])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if az == 0 {
		goto aj
	}
	dc = m.G31
	dd = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, dc)
	a = m.M
	aG = dd
	goto A
x:
	switch l2 + -1 {
	case 0:
		af = 0
		goto C
	case 1:
		goto ak
	default:
		goto ab
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
y:
	c0 = m.G1
	c1 = Fn10565(m, l3, l1+l2<<2, b+56, b+72, l2, ab, c0+48730)
	a = m.M
	if c1 < 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		ae = ap
		goto al
	}
	c2 = m.G30
	aq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aq {
		goto am
	}
	c3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c3))) = aq + 1
am:
	ar = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	ae = ar
al:
	if l2 != 0 {
		w = ae
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c4 != 0 {
		w = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 48730
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 123923
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, L+123345, b+32)
	a = m.M
	goto m
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ao {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ao + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	goto y
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < an {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = an + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto z
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < av {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	if af != 0 {
		w = af
		goto g
	}
	c8 = m.G30
	aw = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aw {
		goto aq
	}
	c9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c9))) = aw + 1
aq:
	ax = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	w = ax
	goto g
ak:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	af = O
	goto C
ac:
	aA = D + 7301
	goto ad
ae:
	aB = 1
	goto af
ag:
	aC = D + 123923
	goto ah
ai:
	dk = m.G31
	if w == dk {
		goto D
	}
	dl = m.G30
	if w == dl {
		goto D
	}
	dm = m.G5
	if w != dm {
		goto as
	}
D:
	dn = m.G31
	aL = base.B2i32(w == dn)
at:
	if aL == 0 {
		goto d
	}
h:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
au:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, dp, b+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	B = 0
	if t != 0 {
		goto av
	}
	e = 0
	f = B
	g = 266
	goto a
as:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto at
	}
	e = 0
	f = aJ
	g = 265
	goto a
i:
	e = W
	f = X
	g = Y
	goto a
F:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	W = cJ
	X = cL
	Y = cM
	goto i
r:
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	if cH <= 1073741823 {
		goto aw
	}
	e = 0
	f = B
	g = J
	goto a
b:
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		W = x
		X = z
		Y = A
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG == 0 {
		cJ = x
		cK = y
		cL = z
		cM = A
		goto F
	}
	e = x
	f = z
	g = A
	goto a
d:
	d = 0
j:
	eb = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[87])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bF == 0 {
		goto ax
	}
	ed = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	p = ed
ay:
	H = 0
	if p != 0 {
		goto az
	}
	e = d
	f = H
	g = 273
	goto a
av:
	dq = m.G31
	if t == dq {
		goto G
	}
	dr = m.G30
	if t == dr {
		goto G
	}
	ds = m.G5
	if t != ds {
		goto aA
	}
G:
	dt = m.G31
	aR = base.B2i32(t == dt)
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if aR != 0 {
		goto aC
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
aD:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, dv, b+56, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto I
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if Q != 0 {
		goto aE
	}
	e = 0
	f = B
	g = 267
	goto a
aA:
	aQ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto aB
	}
	I = t
	J = 266
	goto r
c:
	if l != 0 {
		goto aF
	}
	I = j
	J = 269
	goto r
k:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if R == 0 {
		goto d
	}
	d1 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[89])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bm == 0 {
		goto aG
	}
	d3 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	o = d3
aH:
	bn = 271
	if o != 0 {
		goto aI
	}
	e = 0
	f = B
	g = bn
	goto a
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a9 != 0 {
		goto aK
	}
	bi = bh
aL:
	d0 = m.Env.PyLong_FromLong(m, bi+-1)
	a = m.M
	l = d0
	goto c
aC:
	dR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[90])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bc == 0 {
		goto aM
	}
	dT = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	n = dT
aN:
	if n != 0 {
		goto aO
	}
	e = 0
	f = B
	g = 270
	goto a
aE:
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto K
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ
	if aZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	dw = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[90])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if a1 == 0 {
		goto aP
	}
	dy = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	C = dy
aQ:
	if C != 0 {
		goto aR
	}
	e = 0
	f = B
	g = 268
	goto a
aP:
	dz = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	C = dz
	goto aQ
aR:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[91])))
	a2 = Fn10608(m, C, dB)
	a = m.M
	if !(0 <= a2) {
		I = C
		J = 268
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	if a2 == 0 {
		goto h
	}
	dC = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[90])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if a6 == 0 {
		goto aS
	}
	dE = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = dE
aT:
	if j != 0 {
		goto aU
	}
	e = 0
	f = B
	g = 269
	goto a
aS:
	dF = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = dF
	goto aT
aU:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = m.G36
	dH = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[92])))
	if a7 != dG {
		goto aV
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ah&1 == 0 {
		goto aW
	}
	dI = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = dI
	goto c
aV:
	dO = m.G35
	if a7 != dO {
		goto aX
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(-1)))
	a = m.M
	l = dP
	goto c
aW:
	a9 = ah & 2
	ba = int32(uint32(ah) >> 3)
	if ba == 1 {
		goto aJ
	}
	if ba != 2 {
		goto aY
	}
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	cW = eW<<30 | eX
	if a9 != 0 {
		goto aZ
	}
	cX = cW
a0:
	dJ = m.Env.PyLong_FromLongLong(m, cX+-1)
	a = m.M
	l = dJ
	goto c
aY:
	dK = m.G36
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	l = dN
	goto c
aZ:
	cX = 0 - cW
	goto a0
aX:
	dQ = m.Env.PyNumber_InPlaceSubtract(m, j, a8)
	a = m.M
	l = dQ
	goto c
aM:
	dU = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	n = dU
	goto aN
aO:
	dV = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[91])))
	if n == bd {
		R = 1
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dW = m.G36
	if be == dW {
		dX = *(*int32)(unsafe.Add(a, uint32(n)+8))
		R = dX & 1
		goto k
	}
	dY = m.G35
	if be == dY {
		eZ = *(*float64)(unsafe.Add(a, uint32(n)+8))
		R = base.F64_eq(eZ, float64(0))
		goto k
	}
	bf = 0
	dZ = m.Env.PyObject_RichCompare(m, n, bd, int32(2))
	a = m.M
	bg = Fn10589(m, dZ)
	a = m.M
	if bf <= bg {
		R = bg
		goto k
	}
	x = bf
	y = n
	z = 0
	A = 270
	goto b
aK:
	bi = 0 - bh
	goto aL
aG:
	d4 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	o = d4
	goto aH
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bo + 1
a1:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = m.Env.PyObject_VectorcallMethod(m, d6, b+56, int32(-2147483647), ai)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto s
	}
	aj = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		br = aj
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto s
	}
	br = bq
a2:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bt = 0
	if S == bt {
		e = bt
		f = ai
		g = bn
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	d7 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[90])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	if bz == 0 {
		goto a3
	}
	d9 = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, l)
	a = m.M
	bA = d9
a4:
	bB = 0
	if bB <= bA {
		goto a5
	}
	x = bB
	y = l
	z = 0
	A = 269
	goto b
a3:
	ea = m.Env.PyObject_SetAttr(m, c, by, l)
	a = m.M
	bA = ea
	goto a4
a5:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
ax:
	ee = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	p = ee
	goto ay
az:
	ef = m.G31
	if p == ef {
		goto N
	}
	eg = m.G30
	if p == eg {
		goto N
	}
	eh = m.G5
	if p != eh {
		goto a6
	}
N:
	ei = m.G31
	bH = base.B2i32(p == ei)
a7:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if bH != 0 {
		goto a8
	}
	k = 0
l:
	ej = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[94])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bL == 0 {
		goto a9
	}
	el = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	q = el
ba:
	if q != 0 {
		goto bb
	}
	e = d
	f = k
	g = 277
	goto a
a6:
	bG = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bG {
		bH = bG
		goto a7
	}
	x = d
	y = p
	z = 0
	A = 273
	goto b
a8:
	eG = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[87])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if ci == 0 {
		goto bc
	}
	eI = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	s = eI
bd:
	cj = 274
	if s == 0 {
		e = d
		f = H
		g = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ck + 1
be:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	i = m.Env.PyObject_VectorcallMethod(m, eL, b+56, int32(-2147483647), cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto t
	}
	al = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		co = al
		goto bf
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto t
	}
	co = cn
bf:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if i == 0 {
		e = d
		f = H
		g = cj
		goto a
	}
	if d == 0 {
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
bg:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	v = m.Env.PyObject_VectorcallMethod(m, eN, b+56, int32(-2147483647), ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto P
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if v != 0 {
		goto bh
	}
	W = i
	X = H
	Y = 275
	goto i
a9:
	em = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	q = em
	goto ba
bb:
	en = m.G31
	if q == en {
		goto Q
	}
	eo = m.G30
	if q == eo {
		goto Q
	}
	ep = m.G5
	if q != ep {
		goto bi
	}
Q:
	eq = m.G31
	bN = base.B2i32(q == eq)
bj:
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
	if bN == 0 {
		goto bk
	}
	er = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[94])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if bR == 0 {
		goto bl
	}
	et = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	r = et
bm:
	bS = 278
	if r == 0 {
		e = d
		f = k
		g = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bT + 1
bn:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	h = m.Env.PyObject_VectorcallMethod(m, ew, b+56, int32(-2147483647), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto v
	}
	ak = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		bX = ak
		goto bo
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW
bo:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if h == 0 {
		e = d
		f = k
		g = bS
		goto a
	}
	if k == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + 1
bp:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	u = m.Env.PyObject_VectorcallMethod(m, ey, b+56, int32(-2147483647), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto S
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if u != 0 {
		goto bq
	}
	e = d
	f = h
	g = 279
	goto a
bi:
	bM = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= bM {
		bN = bM
		goto bj
	}
	x = d
	y = q
	z = k
	A = 277
	goto b
T:
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if b9 != 0 {
		k = h
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cc + 1
br:
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eD
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	T = m.Env.PyObject_VectorcallMethod(m, eF, b+56, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if T != 0 {
		goto bs
	}
	e = d
	f = h
	g = 280
	goto a
bk:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		E = d
		F = k
		G = b6
		goto B
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	E = d
	F = k
	G = b8
	goto B
bl:
	eu = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	r = eu
	goto bm
bq:
	ez = m.G31
	if u == ez {
		goto W
	}
	eA = m.G30
	if u == eA {
		goto W
	}
	eB = m.G5
	if u != eB {
		goto bt
	}
W:
	eC = m.G31
	b9 = base.B2i32(u == eC)
	goto T
bt:
	b5 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= b5 {
		b9 = b5
		goto T
	}
	x = d
	y = u
	z = h
	A = 279
	goto b
bs:
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		k = h
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		k = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	k = h
	goto l
bc:
	eJ = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	s = eJ
	goto bd
bh:
	eO = m.G31
	if v == eO {
		goto X
	}
	eP = m.G30
	if v == eP {
		goto X
	}
	eQ = m.G5
	if v != eQ {
		goto bu
	}
X:
	eR = m.G31
	cx = base.B2i32(v == eR)
bv:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	if cx != 0 {
		d = i
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + 1
bw:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eS
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	U = m.Env.PyObject_VectorcallMethod(m, eU, b+56, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if U != 0 {
		goto bx
	}
	W = i
	X = H
	Y = 276
	goto i
bu:
	cw = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto bv
	}
	x = i
	y = v
	z = 0
	A = 275
	goto b
bx:
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		d = i
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		d = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = i
	goto j
aw:
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cI
	V = 0
	if cI != 0 {
		e = V
		f = V
		g = J
		goto a
	}
	cJ = V
	cK = I
	cL = V
	cM = J
	goto F
}
func Fn11056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, dL, b, dM, az, aA, a8, dN, dO, x, ad, dP, dQ, dR, ae, a9 int32
	var c, r, dS, ba, dT, bb, dU, af, dV, dW, dX, bc, bd, dY, h, aB int32
	var be, bf, aC, dZ, d0, o, bg, aD, bh, bi, bj, bk, d1, d2, d3, d4 int32
	var aE, bl, bm, bn, bo, bp, bq, br, d5, aF, d6, K, bs, bt, d7, d8 int32
	var d9, bu, s, ea, bv, eb, bw, ec, ed, p, bx, by, bz, ee, ef, ag int32
	var ah, bA, bB, bC, bD, D, L, bE, bF, eg, eh, N, bG, bH, bI, bJ int32
	var bK, aG, bL, bM, y, ei, aH, z, ej, bN, aI, bO, aJ, bP, ek, A int32
	var e, f, el, bQ, em, bR, en, eo, k, bS, bT, ep, eq, u, bU, aK int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, er, es, et, eu, O int32
	var b6, ev, d, ew, B, ex, l, ey, ez, eA, P, aL, aM, b7, b8, aN int32
	var aO, b9, aP, eB, aQ, ca, eC, cb, aR, cc, aS, aT, cd, ce, aU, cf int32
	var eD, i, ai, eE, eF, cg, ch, ci, E, aj, ak, eG, eH, al, cj, ck int32
	var cl, cm, am, an, ao, ap, cn, co, cp, eI, aq, C, v, eJ, cq, eK int32
	var eL, eM, eN, eO, aV, cr, aW, cs, eP, ct, aX, cu, eQ, eR, aY, cv int32
	var j, cw, cx, cy, eS, eT, ar, cz, cA, cB, cC, eU, cD, eV, aZ, cE int32
	var cF, cG, cH, a0, cI, cJ, cK, cL, cM, as, cN, cO, cP, cQ, eW, cR int32
	var eX, cS, cT, at, cU, cV, eY, eZ, e0, e1, e2, e3, a1, Q, R, S int32
	var T, a2, w, cW, au, cX, cY, cZ, c0, U, c1, c2, F, G, c3, c4 int32
	var c5, e4, c6, e5, c7, e6, e7, g, a3, a4, c8, e8, c9, e9, da, fa int32
	var fb, H, fc, fd, V, db, dc, dd, de, df, dg, a5, dh, di, dj, a6 int32
	var fe, ff, W, dk, dl, dm, dn, do, dp, dq, dr, ds, X, Y, dt, t int32
	var I, J, av, du, dv, dw, dx, aw, dy, dz, ax, dA, dB, dC, Z, aa int32
	var dD, dE, dF, dG, dH, q, n, ay, dI, dJ, dK, ab, ac int32
	var fg int64
	_, _, _ = dR, dX, eH
	a7 = 0
	dL = m.G0
	b = dL - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dM = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(dM)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fg
	if l3 == a7 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto b
	}
	if az == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 64981
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 123923
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, af+123345, b)
	a = m.M
b:
	dK = m.G1
	Fn10781(m, dK+64932, 1039, dK+933)
	a = m.M
	ab = 0
	ac = b
g:
	m.G0 = ac + 112
	return ab
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	aB = 1040
	if h != 0 {
		goto aj
	}
	be = 0
	t = be
	I = be
	J = aB
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == 0 {
		goto l
	}
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		goto l
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dv
	if dv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		goto m
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	dC = m.G1
	Fn10781(m, dC+64932, J, dC+933)
	a = m.M
	Z = 0
	aa = I
ak:
	if aa == 0 {
		q = Z
		n = b
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dD {
		q = Z
		n = b
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dE
	if dE != 0 {
		q = Z
		n = b
		goto c
	}
	dF = Z
	dG = aa
	dH = b
al:
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	q = dF
	n = dH
c:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if ay == 0 {
		ab = q
		ac = n
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		ab = q
		ac = n
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ
	if dJ != 0 {
		ab = q
		ac = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ab = q
	ac = n
	goto g
am:
	dY = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	h = dY
	goto H
an:
	if x == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
p:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	dS = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[99])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bb == r {
		goto am
	}
	dU = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	h = dU
	goto H
F:
	if l2 != 1 {
		goto ai
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a9 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	c = ae
	goto p
G:
	dN = m.G1
	dO = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, az, dN+64981)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dO < 0 {
		goto an
	}
	if l2 != 0 {
		c = x
		goto p
	}
	if x != 0 {
		c = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 64981
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 123923
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ad+123345, b+32)
	a = m.M
	goto b
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto G
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
aq:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	o = m.Env.PyObject_VectorcallMethod(m, d0, b+64, int32(-2147483647), aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto q
	}
	aD = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		bi = aD
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh
ar:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	if o == bk {
		F = aC
		G = aB
		goto d
	}
	d1 = m.G31
	if o == d1 {
		goto I
	}
	d2 = m.G30
	if o == d2 {
		goto I
	}
	d3 = m.G5
	if o != d3 {
		goto as
	}
I:
	d4 = m.G31
	bm = base.B2i32(o == d4)
at:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bm == bp {
		goto au
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[101])))
	aF = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[102])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aF, d6)
	a = m.M
	if K == bq {
		goto av
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		s = K
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bs + 1
	s = K
K:
	ea = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[103])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bw == 0 {
		goto aw
	}
	ec = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, s, bv)
	a = m.M
	p = ec
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	bx = 1041
	if p == 0 {
		F = s
		G = bx
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = m.G43
	if ee == ef {
		goto ay
	}
	D = 0
	L = p
	bE = b + 68
	bF = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eh
	N = Fn10786(m, L, bE, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	if D == 0 {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto r
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	if N == aG {
		t = bI
		I = aG
		J = bx
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
au:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = ei
aA:
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	if z == 0 {
		goto aB
	}
	ej = m.G5
	if z != ej {
		goto aC
	}
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bN != 0 {
		aH = bN
		goto aA
	}
	aI = 0
	A = aI
	e = aI
	f = aI
aD:
	el = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[105])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bR == 0 {
		goto aE
	}
	en = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	k = en
aF:
	if k == 0 {
		goto O
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bS + 1
aG:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	u = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483647), bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU < 1073741824 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
s:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	if u == bY {
		goto O
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	if f == bZ {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	er = m.G31
	if u == er {
		goto P
	}
	es = m.G30
	if u == es {
		goto P
	}
	et = m.G5
	if u != et {
		goto aI
	}
P:
	eu = m.G31
	c5 = base.B2i32(u == eu)
aJ:
	if c5 == 0 {
		goto aK
	}
	e4 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[99])))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if c7 == 0 {
		goto aL
	}
	e6 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	g = e6
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	a3 = 0
	a4 = 1056
	if g == a3 {
		X = a3
		Y = a4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c8 + 1
aN:
	e8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[107])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if da == 0 {
		goto aO
	}
	fa = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	H = fa
aP:
	if H == 0 {
		X = a3
		Y = a4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	V = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto Q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto R
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto S
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	if V == a5 {
		X = a5
		Y = a4
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto h
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di == 0 {
		do = V
		goto T
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dp = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < dq {
		ds = dp
		goto aQ
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq + 1
	ds = dr
aQ:
	Z = ds
	aa = u
	goto ak
U:
	dt = 0
	t = dt
	I = dt
	J = 1041
	goto e
f:
	t = X
	I = u
	J = Y
	goto e
aI:
	c3 = 0
	c4 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if c3 <= c4 {
		c5 = c4
		goto aJ
	}
	X = c3
	Y = 1052
	goto f
d:
	t = F
	I = 0
	J = G
	goto e
as:
	aE = 0
	bl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bl < aE {
		t = aE
		I = aE
		J = aB
		goto e
	}
	bm = bl
	goto at
av:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aR
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bt, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bu = Fn10802(m, aF)
	a = m.M
	if bu == 0 {
		goto U
	}
	s = bu
	goto K
aw:
	ed = m.Env.PyObject_GetAttr(m, s, bv)
	a = m.M
	p = ed
	goto ax
ay:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA + 1
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	D = ag
	L = ah
	bE = b + 64
	bF = 3
	goto az
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bO + 1
aU:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bP + 1
aV:
	ek = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	e = ek
	f = aJ
	goto aD
aE:
	eo = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	k = eo
	goto aF
O:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if b6 == O {
		d = O
		goto aW
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	d = ev
aW:
	ew = m.G74
	B = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = m.G75
	if d == B {
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(ex)))
	if d == l {
		goto w
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+84))
	if -1 < ez {
		goto W
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eA&64 == 0 {
		goto W
	}
	if B == 0 {
		goto aX
	}
	P = 1
	if d == B {
		i = P
		goto a
	}
	if d == l {
		i = P
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aL != 0 {
		goto aY
	}
	aM = d
aZ:
	if aM == 0 {
		goto a0
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if b7 != B {
		aM = b7
		goto aZ
	}
	i = P
a:
	ai = i
x:
	cg = ai
a1:
	if cg == 0 {
		goto a2
	}
w:
	ch = m.G1
	Fn10781(m, ch+64932, 1044, ch+933)
	a = m.M
	Fn10782(m, y, b+108, b+104, b+100)
	a = m.M
	ci = m.Env.PyThreadState_Get(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if eG == E {
		goto X
	}
	eH = m.Env.PyException_SetTraceback(m, ak, E)
	a = m.M
X:
	al = *(*int32)(unsafe.Add(a, uint32(ci)+88))
	*(*int32)(unsafe.Add(a, uint32(ci)+88)) = ak
	if al == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	if aj == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	am = 1046
	an = b + 100
	ao = b + 104
	ap = b + 108
	if E == 0 {
		Q = an
		R = am
		S = ao
		T = ap
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cn {
		Q = an
		R = am
		S = ao
		T = ap
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = co
	if co != 0 {
		Q = an
		R = am
		S = ao
		T = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	Q = an
	R = am
	S = ao
	T = ap
i:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	*(*int32)(unsafe.Add(a, uint32(T))) = a2
	*(*int32)(unsafe.Add(a, uint32(Q))) = a2
	w = R
j:
	cW = *(*int32)(unsafe.Add(a, uint32(y)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = A
	if au == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	U = 0
	if e == U {
		F = U
		G = w
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c1 {
		F = U
		G = w
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	if c2 != 0 {
		F = U
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = U
	G = w
	goto d
aH:
	aK = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bW = aK
a4:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto s
a3:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV
	goto a4
a2:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+88))
	eI = m.G70
	aq = 1044
	if cp == 0 {
		w = aq
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	v = *(*int32)(unsafe.Add(a, uint32(eI)))
	if C == v {
		goto C
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	if cq&67108864 == 0 {
		goto a5
	}
	eK = Fn10800(m, C, v)
	a = m.M
	aY = eK
Y:
	if aY == 0 {
		w = aq
		goto j
	}
C:
	cv = m.G1
	Fn10781(m, cv+64932, 1044, cv+933)
	a = m.M
	Fn10782(m, y, b+100, b+104, b+108)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cw + 1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	cy = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto Z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if ar == 0 {
		goto a8
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	eU = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < cD {
		goto a9
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = cD + 1
a9:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cE {
		goto ab
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cF
	if cF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto ac
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cI {
		goto ad
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cJ
	if cJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto ae
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	cM = *(*int32)(unsafe.Add(a, uint32(y)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = A
	if as == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	eW = m.G5
	if e == 0 {
		q = eW
		n = b
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	eX = m.G5
	if 1073741823 < cR {
		q = eX
		n = b
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	cT = m.G5
	if cS == 0 {
		dF = cT
		dG = e
		dH = b
		goto al
	}
	q = cT
	n = b
	goto c
W:
	eE = m.Env.PyErr_GivenExceptionMatches(m, d, B)
	a = m.M
	if eE != 0 {
		goto w
	}
	eF = m.Env.PyErr_GivenExceptionMatches(m, d, l)
	a = m.M
	cg = eF
	goto a1
aX:
	cb = 1
	if d == l {
		i = cb
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aR == 0 {
		goto ba
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if 1 <= cc {
		goto bb
	}
	ai = 0
	goto x
a0:
	eB = m.G14
	if B == eB {
		i = P
		goto a
	}
	aQ = d
bc:
	if aQ == 0 {
		goto bd
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if ca != l {
		aQ = ca
		goto bc
	}
	i = P
	goto a
aY:
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if !(1 <= b8) {
		ai = 0
		goto x
	}
	aN = aL + 16
	aO = b8 + -1
be:
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = base.B2i32(b9 == B) | base.B2i32(b9 == l)
	if aP != 0 {
		i = aP
		goto a
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO + -1
		goto be
	}
	i = aP
	goto a
bd:
	eC = m.G14
	ai = base.B2i32(l == eC)
	goto x
ba:
	aU = d
bf:
	if aU == 0 {
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if cf != l {
		aU = cf
		goto bf
	}
	i = cb
	goto a
bb:
	aS = aR + 16
	aT = cc + -1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(aS)))
	ce = base.B2i32(cd == l)
	if cd == l {
		i = ce
		goto a
	}
	if aT != 0 {
		aS = aS + 4
		aT = aT + -1
		goto bh
	}
	i = ce
	goto a
bg:
	eD = m.G14
	i = base.B2i32(l == eD)
	goto a
a5:
	eL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if -1 < eM {
		goto k
	}
	if -1 < cq {
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if eN&1073741824 == 0 {
		goto k
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if eO&64 == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aV == 0 {
		goto bi
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if cr < 1 {
		w = aq
		goto j
	}
	aW = aV + 16
	cs = cr
bj:
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eP == v {
		goto C
	}
	ct = cs + -1
	if ct == 0 {
		w = aq
		goto j
	}
	aW = aW + 4
	cs = ct
	goto bj
k:
	eR = m.Env.PyErr_GivenExceptionMatches(m, C, v)
	a = m.M
	aY = eR
	goto Y
bi:
	aX = C
bk:
	if aX == 0 {
		goto bl
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if cu != v {
		aX = cu
		goto bk
	}
	goto C
bl:
	eQ = m.G14
	aY = base.B2i32(v == eQ)
	goto Y
a8:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn10976(m, at, b+84, b+80, b+76)
	a = m.M
	Fn10782(m, at, b+96, b+92, b+88)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10783(m, at, eY, eZ, e0)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10827(m, at, e1, e2, e3)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	Q = b + 76
	R = 1048
	S = b + 80
	T = b + 84
	goto i
T:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto h
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
bm:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if W != 0 {
		goto bn
	}
	X = a6
	Y = 1058
	goto f
aL:
	e7 = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	g = e7
	goto aM
aO:
	fb = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	H = fb
	goto aP
bn:
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		goto h
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	if dn != 0 {
		goto h
	}
	do = W
	goto T
}
func Fn11502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bF, b, d, L, ag, N, O, ah, P, ai, Q, aj, R, ak, S int32
	var al, bG, bH, am, bI, an, bJ, ao, T, ap, bK, aq, bL, ar, U, as int32
	var bM, at, bN, au, V, av, r, aw, W, bO, s, bP, bQ, bR, t, ax int32
	var ay, e, u, az, aA, v, aB, aC, aD, w, aE, aF, aG, aH, x, aI int32
	var X, Y, Z, aa, ab, aJ, bS, aK, bT, aL, ac, bU, aM, bV, aN, ad int32
	var bW, aO, bX, aP, ae, y, aQ, h, i, j, k, aR, z, af, aS, bY int32
	var aT, aU, f, bZ, l, b0, aV, aW, aX, b1, b2, b3, b4, aY, aZ, a0 int32
	var a1, c, a2, a3, a4, a5, a6, a7, b5, A, b6, b7, a8, b8, B, a9 int32
	var ba, o, bb, bc, bd, be, bf, bg, g, C, bh, bi, D, bj, bk, E int32
	var bl, bm, F, bn, bo, G, bp, bq, br, bs, H, bt, bu, I, bv, bw int32
	var J, bx, by, K, bz, bA, bB, bC, bD, p int32
	var bE, b9, ca, cb, n int64
	_, _, _, _ = bR, bZ, b0, b3
	q = 0
	bF = m.G0
	b = bF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == q {
		p = q
		goto b
	}
	L = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54717
	b0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	aV = l + 6331
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto H
	}
	aW = 5
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto J
	}
	aX = l + 30434
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, l+123345, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bB {
		goto v
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bD = m.G1
	Fn11333(m, bD+54698, 206, bD+1119)
	a = m.M
	p = q
b:
	m.G0 = b + 128
	return p
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= br {
		p = g
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		p = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = g
	goto b
w:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	g = bg
	goto a
o:
	bb = m.G1
	Fn11333(m, bb+54698, 206, bb+1119)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		g = 0
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	be = 0
	if bd != 0 {
		g = be
		goto a
	}
	bf = o
	bg = be
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a5 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
Q:
	b5 = m.G2
	A = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[118])))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	B = Fn11482(m, b6, b5+7020, b7, c, a8, a8, b8)
	a = m.M
	if B == 0 {
		o = c
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		g = B
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba == 0 {
		bf = c
		bg = B
		goto w
	}
	g = B
	goto a
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+152))
	aY = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if aY != 0 {
		c = aY
		goto x
	}
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		o = aZ
		goto o
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	o = a1
	goto o
d:
	aR = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[115])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[116])))
	if aS < 1 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bY != 48 {
		goto y
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[116]))) = aU
	f = *(*int32)(unsafe.Add(a, uint32(aT+983780+aU<<2)+1224))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	bZ = m.Env.PyObject_Init(m, f, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto x
p:
	e = 0
	switch l2 + -1 {
	case 0:
		X = e
		Y = e
		Z = e
		aa = e
		goto z
	case 1:
		aF = e
		aG = e
		aH = e
		goto A
	case 2:
		aC = e
		aD = e
		goto B
	case 3:
		aA = e
		goto C
	case 4:
		goto R
	default:
		goto E
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
q:
	bG = m.G1
	bH = Fn11460(m, l3, l1+l2<<2, b+64, d, b+96, l2, N, bG+54717, 1)
	a = m.M
	if bH < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am != 0 {
		T = am
		goto S
	}
	bI = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < an {
		goto T
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an + 1
T:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	T = ao
S:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		U = ap
		goto U
	}
	bK = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aq {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aq + 1
V:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	U = ar
U:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		V = as
		goto W
	}
	bM = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < at {
		goto X
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = at + 1
X:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	V = au
W:
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av != 0 {
		W = av
		goto Y
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	W = r
Y:
	if l2 != 0 {
		h = U
		i = W
		j = T
		k = V
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		h = U
		i = W
		j = T
		k = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 54717
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 123923
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, s+123345, b+32)
	a = m.M
	goto e
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto t
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto u
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if Z != 0 {
		ac = Z
		goto ag
	}
	bS = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aK {
		goto ah
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aK + 1
ah:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	ac = aL
ag:
	if X != 0 {
		ad = X
		goto ai
	}
	bU = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aM {
		goto aj
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aM + 1
aj:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	ad = aN
ai:
	if aa != 0 {
		ae = aa
		goto ak
	}
	bW = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aO {
		goto al
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aO + 1
al:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	ae = aP
ak:
	if Y != 0 {
		h = ad
		i = Y
		j = ac
		k = ae
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	h = ad
	i = y
	j = ac
	k = ae
	goto d
A:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	X = aH
	Y = aF
	Z = x
	aa = aG
	goto z
B:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aF = aC
	aG = aD
	aH = w
	goto A
C:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aC = aA
	aD = v
	goto B
R:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aA = u
	goto C
F:
	aV = l + 7301
	goto G
H:
	aW = 1
	goto I
J:
	aX = l + 123923
	goto K
}
func Fn12215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, dB, dz+78268)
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
	Fn12212(m)
	a = m.M
	Fn12095(m, du+97798, b, du+847)
	a = m.M
	am = aM
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12106(m, l0)
	a = m.M
	dv = am
Z:
	m.G0 = e + 16
	return dv
aa:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[121])))
	if dD == 0 {
		goto e
	}
	dE = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[122])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[123])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[124])))
	w = Fn12088(m, dJ)
	a = m.M
	if w == ao {
		T = d
		U = ao
		V = H
		goto f
	}
	dK = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[125])))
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
	aV = Fn12203(m, d, C)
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[124])))
	x = Fn12088(m, dP)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[126])))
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
	a4 = Fn12203(m, d, D)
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
	Fn12126(m, dV, ap, ap, ap)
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
	bf = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[123])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[127])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[123])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[122])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[128])))
	av = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[124])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[126])))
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
	by = Fn12098(m, av)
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
	eq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[128])))
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[124])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[129])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[122])))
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
	bL = Fn12098(m, aw)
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
	ez = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[128])))
	ay = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[124])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[125])))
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
	bR = Fn12098(m, ay)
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
	eI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[128])))
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[124])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[130])))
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
	b3 = Fn12098(m, az)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[122])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[122])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[131])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[132])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[133])))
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
	cA = Fn12197(m, E, F)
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[134])))
	B = Fn12088(m, fg)
	a = m.M
	if B == 0 {
		b = 114
		goto a
	}
	fh = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[135])))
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
		fn = m.G77
		fo = *(*int32)(unsafe.Add(a, uint32(fn)))
		cM = 0
		Fn12126(m, fo, cM, cM, fm)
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[136])))
	ad = m.Env.PyObject_VectorcallMethod(m, fs, e+8, int32(-2147483646), int32(0))
	a = m.M
	Fn12077(m, ac)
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
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[137])))
	L = Fn12088(m, fu)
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
	cV = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[134])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[136])))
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
	fJ = Fn12127(m, c9, fI)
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
func Fn14162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13817(m, l0)
	a = m.M
	goto s
a:
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fF == 0 {
		goto e
	}
	Fn14073(m, 0)
	a = m.M
	dg = m.G1
	Fn13806(m, dg+5409, c, dg+2798)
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[143])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[138])))
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[140])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dC
	bf = Fn13804(m, C, bd, be)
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
	m.Env.PyErr_SetString(m, dn, dl+78268)
	a = m.M
	c = aZ
	goto a
as:
	a0 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[138])))
	ao = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[139])))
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
	a3 = Fn13809(m, ao)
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
	a8 = Fn13809(m, ap)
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
	dD = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[138])))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[140])))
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
	es = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[138])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[139])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[138])))
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[140])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	b6 = Fn13804(m, K, b4, b5)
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
	X = Fn13804(m, W, cU, cV)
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
	c2 = Fn14083(m, l0, X, b+44)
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
	V = Fn13804(m, fv, b+12, -2147483647)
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
	Fn13839(m, V, aS, aS, aS)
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
	bt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[144])))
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
	at = Fn13809(m, as)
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
	by = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[145])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[146])))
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
	el = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = el
	em = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = em
	en = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[149])))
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
	G = Fn14149(m, b+16, eo+ep+69, bF<<(uint(bG)%32)>>(uint(bH)%32)+int32(uint32(bF)>>(uint(bI)%32))&bJ|(bE<<(uint(bG)%32)>>(uint(bH)%32)+int32(uint32(bE)>>(uint(bI)%32))&bJ))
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
	H = Fn13804(m, er, b+12, -2147483647)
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
	Fn13839(m, H, aD, aD, aD)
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[146])))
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
	bV = Fn13809(m, aE)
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
	bZ = Fn13809(m, aF)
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
	eH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[138])))
	aI = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[140])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[144])))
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
	aJ = Fn13809(m, aI)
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
	cp = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[145])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[146])))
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
	fp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[149])))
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
	P = Fn14149(m, b+16, fs+ft+69, cw<<(uint(cx)%32)>>(uint(cy)%32)+int32(uint32(cw)>>(uint(cz)%32))&cA|(cv<<(uint(cx)%32)>>(uint(cy)%32)+int32(uint32(cv)>>(uint(cz)%32))&cA))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[146])))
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
func Fn14261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, d7, b, d8, ba, bb, bD, bc, d9, ea, y, au, eb, ec, ed, av int32
	var bE, d, bd, bF, ee, i, bG, ef, be, eg, R, bH, aw, eh, ei, ej int32
	var bI, bJ, bK, ek, el, em, bL, z, bM, bN, bO, bP, bQ, bR, bS, en int32
	var bf, eo, S, bT, bU, ep, eq, er, bV, A, bW, bX, bY, bZ, b0, es int32
	var et, bg, b1, b2, b3, b4, O, eu, ev, b5, b6, ew, ex, ey, ez, b7 int32
	var eA, k, eB, b8, eC, eD, T, U, b9, ca, bh, bi, cb, cc, t, B int32
	var ax, ay, cd, ce, cf, cg, ch, ci, bj, cj, eE, bk, eF, V, ck, cl int32
	var eG, eH, eI, eJ, eK, cm, o, eL, cn, eM, co, eN, eO, p, eP, az int32
	var cp, cq, eQ, eR, bl, bm, cr, cs, ct, cu, W, P, cv, cw, cx, l int32
	var cy, cz, cA, cB, eS, X, eT, cC, eU, eV, Y, Z, cD, cE, bn, bo int32
	var cF, cG, C, aa, aA, aB, cH, cI, cJ, eW, eX, eY, cK, n, eZ, cL int32
	var e0, cM, e1, e2, cN, e3, e4, ab, ac, cO, cP, bp, bq, cQ, cR, D int32
	var ad, aC, aD, e5, e6, cS, cT, cU, e7, e8, e9, cV, c, fa, cW, fb int32
	var cX, fc, fd, fe, ff, fg, cY, fh, cZ, c0, fi, fj, ae, af, c1, c2 int32
	var br, bs, c3, c4, E, ag, aE, aF, c5, c6, c7, c8, fk, fl, fm, fn int32
	var q, fo, fp, fq, ah, fr, fs, ai, aj, c9, da, bt, bu, db, dc, F int32
	var ak, aG, aH, al, dd, de, df, dg, ft, bv, dh, di, fu, dj, dk, dl int32
	var dm, r, j, fv, fw, dn, fx, fy, fz, fA, G, fB, bw, do, s, dp int32
	var fC, dq, fD, fE, fF, fG, dr, fH, ds, H, fI, Q, dt, du, dv, dw int32
	var fJ, dx, aI, dy, dz, dA, fK, dB, fL, dC, fM, bx, by, bz, bA, bB int32
	var aJ, dD, dE, dF, dG, am, an, aK, aL, aM, aN, aO, aP, aQ, dH, dI int32
	var aR, aS, aT, aU, aV, aW, aX, dJ, dK, ao, ap, aq, ar, as, I, dL int32
	var dM, aY, aZ, a0, a1, a2, dN, dO, dP, dQ, dR, dS, dT, a3, a4, dU int32
	var e, f, g, h, dV, u, v, w, x, a5, a6, a7, a8, dW, dX, J int32
	var K, L, N, dY, dZ, d0, d1, d2, d3, a9, d4, d5, d6, at int32
	var fN int64
	_, _ = ed, ej
	bC = 0
	d7 = m.G0
	b = d7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bC
	d8 = m.G1
	fN = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fN
	if l3 == bC {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto c
	}
	if ba == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 123923
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, aw+123345, b)
	a = m.M
c:
	d6 = m.G1
	Fn14214(m, d6+630, 62, d6+760)
	a = m.M
	at = 0
d:
	m.G0 = b + 64
	return at
e:
	if K == 0 {
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dY {
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dZ
	if dZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	if L == 0 {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d0 {
		goto h
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	if d1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	if N == 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		goto i
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 == 0 {
		at = J
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d4 {
		at = J
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d5
	if d5 != 0 {
		at = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	at = J
	goto d
A:
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		J = a5
		K = a6
		L = a7
		N = a8
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		J = a5
		K = a6
		L = a7
		N = a8
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	J = a5
	K = a6
	L = a7
	N = a8
	goto e
b:
	if i == 0 {
		J = u
		K = v
		L = w
		N = x
		goto e
	}
	a5 = u
	a6 = v
	a7 = w
	a8 = x
	goto A
a:
	dV = m.G1
	Fn14214(m, dV+630, h, dV+760)
	a = m.M
	u = 0
	v = e
	w = f
	x = g
	goto b
f:
	dU = 0
	e = dU
	f = dU
	g = a3
	h = a4
	goto a
B:
	a3 = 0
	a4 = 70
	goto f
j:
	bM = 0
	bN = m.Env.PySequence_Contains(m, z, i)
	a = m.M
	if bM <= bN {
		goto ad
	}
	dE = z
	dF = bM
	dG = 70
ae:
	am = 0
	an = dE
	aK = am
	aL = am
	aM = am
	aN = dF
	aO = dG
	aP = am
	aQ = am
C:
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto D
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	if aP == 0 {
		ao = aK
		ap = aL
		aq = aM
		ar = aN
		as = aO
		I = aQ
		goto k
	}
	aR = aK
	aS = aL
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
af:
	dJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dJ {
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		I = aX
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dK
	if dK != 0 {
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		I = aX
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ao = aR
	ap = aS
	aq = aT
	ar = aU
	as = aV
	I = aX
k:
	if I == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if ar == 0 {
		e = ao
		f = ap
		g = aq
		h = as
		goto a
	}
	aY = ao
	aZ = ap
	a0 = aq
	a1 = ar
	a2 = as
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dN {
		e = aY
		f = aZ
		g = a0
		h = a2
		goto a
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dO
	if dO != 0 {
		e = aY
		f = aZ
		g = a0
		h = a2
		goto a
	}
	dP = aY
	dQ = aZ
	dR = a0
	dS = a1
	dT = a2
ah:
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	e = dP
	f = dQ
	g = dR
	h = dT
	goto a
ai:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aj
	}
	ek = m.G11
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bK, el)
	a = m.M
	if em == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	bL = Fn14217(m, be)
	a = m.M
	if bL == 0 {
		goto B
	}
	z = bL
	goto j
ak:
	if y == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
m:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bF {
		i = bd
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bF + 1
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ee
al:
	bG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[151])))
	be = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[152])))
	eg = *(*int32)(unsafe.Add(a, uint32(be)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ef, be, eg)
	a = m.M
	if R == 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		z = R
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH + 1
	z = R
	goto j
y:
	if l2 != 1 {
		goto ac
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	d = av
	goto m
z:
	bc = 0
	d9 = m.G1
	ea = Fn14262(m, l3, l1+l2<<2, b+56, bc, b+52, l2, ba, d9+724, bc)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ea < bc {
		goto ak
	}
	if l2 != 0 {
		d = y
		goto m
	}
	if y != 0 {
		d = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 123923
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, au+123345, b+32)
	a = m.M
	goto c
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	goto z
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	if bN != 1 {
		goto ao
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		aJ = bQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
	aJ = bQ
n:
	dD = 0
	u = d
	v = dD
	w = dD
	x = aJ
	goto b
F:
	a3 = 0
	a4 = 72
	goto f
ao:
	bS = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[151])))
	bf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[153])))
	eo = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, en, bf, eo)
	a = m.M
	if S == 0 {
		goto ap
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		A = S
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
	A = S
G:
	bW = 0
	bX = m.Env.PySequence_Contains(m, A, i)
	a = m.M
	if bW <= bX {
		goto aq
	}
	dE = A
	dF = bW
	dG = 72
	goto ae
ap:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto ar
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bU, eq)
	a = m.M
	if er == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bV = Fn14217(m, bf)
	a = m.M
	if bV == 0 {
		goto F
	}
	A = bV
	goto G
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if bX != 1 {
		goto as
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bg = 0
	b1 = m.Env.PyObject_VectorcallMethod(m, et, b+56, int32(-2147483646), bg)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if b1 == 0 {
		goto au
	}
	b4 = 0
	a5 = b1
	a6 = b4
	a7 = b4
	a8 = bg
	goto A
as:
	O = 0
	eu = m.G8
	ev = m.Env.PyObject_IsSubclass(m, i, eu)
	a = m.M
	switch ev + 1 {
	case 0:
		e = O
		f = O
		g = O
		h = 76
		goto a
	case 1:
		goto av
	default:
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		aJ = b5
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
	aJ = b5
	goto n
au:
	a3 = bg
	a4 = 73
	goto f
av:
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[155])))
	ey = m.Env.PyObject_GetOptionalAttr(m, i, ex, b+56)
	a = m.M
	if ey != 0 {
		goto aw
	}
	ez = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < b7 {
		goto J
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = b7 + 1
J:
	cj = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[151])))
	bk = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[156])))
	eF = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eE, bk, eF)
	a = m.M
	if V == 0 {
		goto ax
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		o = V
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ck + 1
	o = V
K:
	eL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[157])))
	eM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if co == 0 {
		goto ay
	}
	eN = m.T0[co].(func(*base.Module, int32, int32) int32)(m, o, cn)
	a = m.M
	p = eN
az:
	eP = m.G5
	if p != 0 {
		goto aA
	}
	az = 0
	aR = eP
	aS = az
	aT = az
	aU = az
	aV = 84
	aW = o
	aX = az
	goto af
aw:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		a3 = O
		a4 = 80
		goto f
	}
	eB = m.G5
	if k == eB {
		goto J
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b8 + 1
aB:
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eD = m.G43
	if eC == eD {
		goto aC
	}
	t = 0
	B = k
	ax = b + 60
	ay = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cd = 0
	ce = Fn14216(m, B, ax, ay, cd)
	a = m.M
	if t == cd {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bj = 0
	if ce == bj {
		goto aD
	}
	u = ce
	v = k
	w = 0
	x = bj
	goto b
aC:
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b9 + 1
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ca + 1
aF:
	bh = 2
	bi = b + 56
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		t = U
		B = T
		ax = bi
		ay = bh
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		t = U
		B = T
		ax = bi
		ay = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = U
	B = T
	ax = bi
	ay = bh
	goto o
aD:
	e = k
	f = 0
	g = bj
	h = 82
	goto a
q:
	e = bA
	f = 0
	g = bB
	h = 84
	goto a
ax:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aG
	}
	eG = m.G11
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G5
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cl, eH)
	a = m.M
	if eJ == 0 {
		bA = eI
		bB = O
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	eK = m.G5
	cm = Fn14217(m, bk)
	a = m.M
	if cm == 0 {
		bA = eK
		bB = O
		goto q
	}
	o = cm
	goto K
ay:
	eO = m.Env.PyObject_GetAttr(m, o, cn)
	a = m.M
	p = eO
	goto az
aA:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto M
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eR = m.G43
	if eQ == eR {
		goto aH
	}
	W = p
	P = 0
	cv = b + 60
	cw = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	cx = 0
	l = Fn14216(m, W, cv, cw, cx)
	a = m.M
	if P == cx {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		goto N
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	eS = m.G5
	X = 0
	if l == X {
		bA = eS
		bB = X
		goto q
	}
	eT = m.G5
	if l == eT {
		goto aJ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cC + 1
aK:
	eU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eV = m.G43
	if eU == eV {
		goto aL
	}
	C = l
	aa = 0
	aA = b + 60
	aB = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cH = Fn14216(m, C, aA, aB, 0)
	a = m.M
	Fn14192(m, aa)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		goto O
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	if cJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	eW = m.G5
	if cH != 0 {
		r = l
		j = cH
		goto t
	}
	e = eW
	f = l
	g = 0
	h = 86
	goto a
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cr + 1
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cs + 1
aN:
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	W = bl
	P = bm
	cv = b + 56
	cw = 2
	goto aI
t:
	fv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+87)))
	if fw&16 == 0 {
		goto aO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	fx = m.G5
	if 1073741823 < dn {
		u = d
		v = fx
		w = r
		x = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dn + 1
	dC = d
aP:
	fM = m.G5
	u = dC
	v = fM
	w = r
	x = j
	goto b
aJ:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[158])))
	cK = m.G5
	n = Fn14263(m, d, eY)
	a = m.M
	if n != 0 {
		goto aQ
	}
	e = cK
	f = cK
	g = X
	h = 88
	goto a
aL:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD + 1
aR:
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
aS:
	bn = 2
	bo = b + 56
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		C = Y
		aa = Z
		aA = bo
		aB = bn
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		C = Y
		aa = Z
		aA = bo
		aB = bn
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	C = Y
	aa = Z
	aA = bo
	aB = bn
	goto s
aQ:
	eZ = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < cL {
		goto Q
	}
	e0 = m.G5
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = cM
	if cM != 0 {
		goto Q
	}
	e1 = m.G5
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
Q:
	e2 = m.G5
	if n == e2 {
		goto aT
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cN + 1
aU:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e4 = m.G43
	if e3 == e4 {
		goto aV
	}
	D = n
	ad = 0
	aC = b + 60
	aD = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e6
	cS = Fn14216(m, D, aC, aD, 0)
	a = m.M
	Fn14192(m, ad)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	e7 = m.G5
	if cS == 0 {
		goto aW
	}
	r = n
	j = cS
	goto t
aT:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[160])))
	cV = m.G5
	c = Fn14263(m, d, e9)
	a = m.M
	if c != 0 {
		goto aX
	}
	e = cV
	f = cV
	g = X
	h = 92
	goto a
aV:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO + 1
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cP {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP + 1
aZ:
	bp = 2
	bq = b + 56
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		D = ab
		ad = ac
		aC = bq
		aD = bp
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		D = ab
		ad = ac
		aC = bq
		aD = bp
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = ab
	ad = ac
	aC = bq
	aD = bp
	goto u
aW:
	e = e7
	f = n
	g = 0
	h = 90
	goto a
aX:
	fa = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < cW {
		goto S
	}
	fb = m.G5
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = cX
	if cX != 0 {
		goto S
	}
	fc = m.G5
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
S:
	fd = m.G31
	if c == fd {
		goto T
	}
	fe = m.G30
	if c == fe {
		goto T
	}
	ff = m.G5
	if c != ff {
		goto a0
	}
T:
	fg = m.G31
	cZ = base.B2i32(c == fg)
a1:
	if cZ == 0 {
		goto a2
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c0 + 1
a3:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = m.G43
	if fi == fj {
		goto a4
	}
	E = c
	ag = 0
	aE = b + 60
	aF = -2147483648
v:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	c6 = Fn14216(m, E, aE, aF, c5)
	a = m.M
	Fn14192(m, ag)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	fk = m.G5
	if c6 != 0 {
		r = c
		j = c6
		goto t
	}
	e = fk
	f = c
	g = 0
	h = 94
	goto a
a0:
	cY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	fh = m.G5
	if 0 <= cY {
		cZ = cY
		goto a1
	}
	e = fh
	f = c
	g = 0
	h = 93
	goto a
a2:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[161])))
	fn = m.G5
	q = Fn14206(m, fm)
	a = m.M
	if q != 0 {
		goto a5
	}
	e = fn
	f = c
	g = X
	h = 96
	goto a
a4:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c1 + 1
a6:
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c2 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2 + 1
a7:
	br = 1
	bs = b + 56
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		E = ae
		ag = af
		aE = bs
		aF = br
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		E = ae
		ag = af
		aE = bs
		aF = br
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = ae
	ag = af
	aE = bs
	aF = br
	goto v
a5:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[162])))
	fq = m.G5
	ah = m.Env.PyUnicode_Format(m, fp, i)
	a = m.M
	if ah == 0 {
		aY = fq
		aZ = c
		a0 = 0
		a1 = q
		a2 = 96
		goto ag
	}
	fr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fs = m.G43
	if fr == fs {
		goto a8
	}
	F = q
	ak = 0
	aG = b + 60
	aH = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	al = Fn14216(m, F, aG, aH, 0)
	a = m.M
	Fn14192(m, ak)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dd {
		goto V
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = de
	if de != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < df {
		goto W
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dg
	if dg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	ft = m.G5
	bv = 0
	dh = 96
	if al == bv {
		e = ft
		f = c
		g = bv
		h = dh
		goto a
	}
	Fn14264(m, al)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	fu = m.G5
	if 1073741823 < di {
		e = fu
		f = c
		g = bv
		h = dh
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	dk = m.G5
	dl = 0
	dm = 96
	if dj != 0 {
		e = dk
		f = c
		g = dl
		h = dm
		goto a
	}
	dP = dk
	dQ = c
	dR = dl
	dS = al
	dT = dm
	goto ah
a8:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c9 + 1
a9:
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = da + 1
ba:
	bt = 2
	bu = b + 56
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < db {
		F = ai
		ak = aj
		aG = bu
		aH = bt
		goto w
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dc
	if dc != 0 {
		F = ai
		ak = aj
		aG = bu
		aH = bt
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	F = ai
	ak = aj
	aG = bu
	aH = bt
	goto w
x:
	an = G
	aK = bx
	aL = r
	aM = j
	aN = by
	aO = do
	aP = 0
	aQ = bz
	goto C
aO:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[163])))
	fA = m.G5
	G = Fn14206(m, fz)
	a = m.M
	if G == 0 {
		e = fA
		f = r
		g = j
		h = 100
		goto a
	}
	fB = m.G5
	bw = 0
	do = 100
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s == 0 {
		bx = fB
		by = 0
		bz = bw
		goto x
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = d
	fC = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < dq {
		goto bc
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = dq + 1
bc:
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fG = m.G21
	if fF != fG {
		goto bd
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dr {
		H = j
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dr + 1
	H = j
X:
	fI = m.G5
	Q = m.Env.PyNumber_Add(m, s, H)
	a = m.M
	if Q == 0 {
		an = G
		aK = fI
		aL = r
		aM = j
		aN = s
		aO = do
		aP = H
		aQ = bw
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		goto Y
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = du
	if du != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto Z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dw
	if dw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	fJ = m.G5
	dx = 0
	aI = Fn14242(m, G, Q, dx)
	a = m.M
	if aI != 0 {
		goto be
	}
	bx = fJ
	by = dx
	bz = Q
	goto x
bd:
	fH = m.G5
	ds = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if ds == 0 {
		bx = fH
		by = s
		bz = bw
		goto x
	}
	H = ds
	goto X
be:
	dy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dy {
		goto aa
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dz
	if dz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	fK = m.G5
	if 1073741823 < dA {
		u = aI
		v = fK
		w = r
		x = j
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	fL = m.G5
	if dB != 0 {
		u = aI
		v = fL
		w = r
		x = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	dC = aI
	goto aP
}
