//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p96"
	"unsafe"
)

func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, cR, c, cS, an, ao, a2, ap, cT, cU, F, ac, cV, cW, cX, ad int32
	var a3, G, a4, cY, cZ, a5, a6, ae, c0, c1, c2, a7, a8, af, c3, a9 int32
	var ba, d, aq, bb, s, t, c4, c5, bc, c6, ar, bd, as, be, at, bf int32
	var au, bg, bh, c7, c8, c9, bi, bj, da, av, bk, db, dc, bl, b, K int32
	var bm, bn, dd, bo, de, bp, df, dg, i, aw, H, dh, L, di, dj, ax int32
	var dk, dl, dm, v, dn, do, dp, dq, dr, ay, bq, br, bs, ds, N, bt int32
	var bu, dt, ag, du, bv, dv, dw, O, bw, bx, dx, by, dy, dz, j, az int32
	var dA, P, dB, dC, aA, dD, dE, dF, w, dG, dH, dI, dJ, dK, aB, bz int32
	var bA, bB, dL, Q, bC, bD, bE, dM, dN, bF, bG, bH, bI, ah, dO, bJ int32
	var e, ai, aC, q, u, dP, dQ, bK, dR, aD, bL, aE, bM, aF, bN, aG int32
	var bO, bP, dS, dT, dU, bQ, bR, f, R, bS, bT, dV, bU, dW, bV, dX int32
	var dY, k, aH, dZ, S, d0, d1, aI, d2, d3, d4, x, d5, d6, d7, d8 int32
	var d9, aJ, bW, bX, ea, T, bY, bZ, b0, eb, ec, b1, b2, b3, b4, aj int32
	var ed, b5, aK, g, ak, I, B, ee, ef, b6, eg, aL, b7, aM, b8, aN int32
	var b9, aO, ca, cb, eh, ei, ej, cc, cd, ce, h, cf, cg, ek, ch, el int32
	var ci, em, en, l, cj, eo, U, ep, eq, aP, er, es, et, y, eu, ev int32
	var ew, ex, ey, aQ, ck, cl, ez, V, cm, cn, eA, co, eB, cp, eC, eD int32
	var W, cq, cr, cs, ct, cu, cv, cw, cx, cy, aR, aS, aT, aU, X, Y int32
	var Z, al, aV, aW, aX, cz, cA, cB, aY, n, z, r, A, o, p, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aZ, a0, C, D, cN, cO int32
	var J, E, am, cP, cQ, aa, ab int32
	var eE int64
	_, _ = cX, c2
	a1 = 0
	cR = m.G0
	c = cR - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a1
	cS = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eE
	if l3 == a1 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto b
	}
	if an == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 61178
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 107899
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, ae+107279, c)
	a = m.M
b:
	ba = m.G1
	Fn780(m, ba+61141, 699, ba+2244)
	a = m.M
	aa = 0
	ab = c
e:
	m.G0 = ab + 80
	return aa
f:
	am = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if am == 0 {
		aa = J
		ab = E
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		aa = J
		ab = E
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		aa = J
		ab = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aa = J
	ab = E
	goto e
c:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		J = D
		E = c
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		J = D
		E = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	J = D
	E = c
	goto f
C:
	if aZ == 0 {
		J = a0
		E = c
		goto f
	}
	C = aZ
	D = a0
	goto c
D:
	cM = m.G1
	Fn780(m, cM+61141, cL, cM+2244)
	a = m.M
	aZ = cK
	a0 = 0
	goto C
a:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto E
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cD
	if cD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if o == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	cK = z
	cL = A
	goto D
F:
	aY = 0
	n = aY
	z = cz
	r = cA
	A = cB
	o = aY
	p = aY
	goto a
G:
	s = 0
	t = bb
g:
	if aq != 0 {
		goto al
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4 != c5 {
		goto am
	}
	if bc <= t {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c6+t<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bd < 1073741824 {
		at = ar
		bf = bd
		goto H
	}
	au = ar
I:
	b = au
	K = t + 1
an:
	if s == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	dd = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bp == 0 {
		goto ao
	}
	df = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, b, bo)
	a = m.M
	i = df
ap:
	aw = 703
	H = 0
	if i == H {
		al = aw
		goto x
	}
	dh = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[2])))
	di = m.G5
	if L != di {
		goto aq
	}
	dj = m.G5
	if i != dj {
		goto i
	}
	N = 1
j:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if N == 0 {
		goto ar
	}
	du = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[3])))
	if ag == 0 {
		goto as
	}
	dv = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, bv)
	a = m.M
	O = dv
at:
	if O != 0 {
		goto au
	}
	al = 704
x:
	aV = b
	aW = al
	aX = 0
K:
	n = 0
	z = aV
	r = d
	A = aW
	o = aX
	p = H
	goto a
av:
	af = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if af != 0 {
		goto aw
	}
	cK = 0
	cL = 702
	goto D
ax:
	if F == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cY = m.G11
	if a4 == cY {
		goto ay
	}
	cZ = m.G13
	if a4 != cZ {
		goto av
	}
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		a6 = 0
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5 + 1
	a6 = 0
az:
	d = G
	aq = a6
	bb = 0
	goto G
A:
	if l2 != 1 {
		goto ak
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	G = ad
	goto y
B:
	ap = 0
	cT = m.G1
	cU = Fn927(m, l3, l1+l2<<2, c+64, ap, c+76, l2, an, cT+61178, ap)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cU < ap {
		goto ax
	}
	if l2 != 0 {
		G = F
		goto y
	}
	if F != 0 {
		G = F
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 61178
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 107899
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ac+107279, c+32)
	a = m.M
	goto b
aj:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	goto B
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+112))
	if a9 != 0 {
		d = af
		aq = a9
		bb = -1
		goto G
	}
	cz = 0
	cA = af
	cB = 702
	goto F
d:
	aV = X
	aW = Y
	aX = Z
	goto K
z:
	n = aS
	z = aR
	r = d
	A = aT
	o = aU
	p = 0
	goto a
L:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	C = cw
	D = cx
	goto c
M:
	n = g
	z = h
	r = d
	A = cj
	o = e
	p = l
	goto a
aC:
	eA = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[3])))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cp == 0 {
		goto aD
	}
	eC = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, h, co)
	a = m.M
	W = eC
aE:
	if W != 0 {
		goto aF
	}
	n = g
	z = h
	r = d
	A = 710
	o = e
	p = H
	goto a
h:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	da = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[4])))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		bl = av
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bk + 1
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[4])))
	bl = dc
aG:
	aZ = s
	a0 = bl
	goto C
al:
	bg = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bg != 0 {
		b = bg
		K = t
		goto an
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto h
	}
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = Fn804(m, bh, c8)
	a = m.M
	if c9 != 0 {
		goto aH
	}
	cz = s
	cA = d
	cB = 702
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(at))) = bf + 1
	au = at
	goto I
am:
	if bc <= t {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		au = as
		goto I
	}
	at = as
	bf = be
	goto H
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ao:
	dg = m.Env.PyObject_GetAttr(m, b, bo)
	a = m.M
	i = dg
	goto ap
aI:
	ds = m.Env.PyUnicode_Equal(m, i, L)
	a = m.M
	N = base.B2i32(ds != 0)
	goto j
i:
	v = m.Env.PyObject_RichCompare(m, i, L, int32(2))
	a = m.M
	if v == 0 {
		X = b
		Y = aw
		Z = i
		goto d
	}
	dn = m.G26
	if v == dn {
		goto O
	}
	do = m.G14
	if v == do {
		goto O
	}
	dp = m.G5
	if v != dp {
		goto aJ
	}
O:
	dq = m.G26
	ay = base.B2i32(v == dq)
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	bs = 0
	if bs <= ay {
		N = ay
		goto j
	}
	aR = b
	aS = bs
	aT = aw
	aU = i
	goto z
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dk = m.G25
	if ax == dk {
		goto i
	}
	dl = m.G27
	if ax != dl {
		goto aL
	}
	if i != L {
		goto i
	}
	N = 1
	goto j
aL:
	dm = m.G33
	if ax != dm {
		goto i
	}
	if i != L {
		goto aI
	}
	N = 1
	goto j
aJ:
	dr = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ay = dr
	goto aK
ar:
	dx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	if ag == 0 {
		goto aM
	}
	dy = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, by)
	a = m.M
	j = dy
aN:
	az = 705
	if j == 0 {
		al = az
		goto x
	}
	dA = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[5])))
	dB = m.G5
	if P != dB {
		goto aO
	}
	dC = m.G5
	if j != dC {
		goto k
	}
	Q = 1
l:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	if Q == 0 {
		s = b
		t = K
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dM = m.G11
	if bE == dM {
		goto aP
	}
	dN = m.G13
	if bE != dN {
		goto aQ
	}
aP:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		e = b
		ai = bF
		aC = bF
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 1
	bH = 0
	e = b
	ai = bH
	aC = bH
R:
	q = b
	u = aC
m:
	if ai != 0 {
		goto aR
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G11
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dP != dQ {
		goto aS
	}
	if bK <= u {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dR+u<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bL < 1073741824 {
		aF = aD
		bN = bL
		goto S
	}
	aG = aD
T:
	f = aG
	R = u + 1
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	dV = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bV == 0 {
		goto aU
	}
	dX = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, bU)
	a = m.M
	k = dX
aV:
	aH = 707
	if k == 0 {
		X = f
		Y = aH
		Z = e
		goto d
	}
	dZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[6])))
	d0 = m.G5
	if S != d0 {
		goto aW
	}
	d1 = m.G5
	if k != d1 {
		goto o
	}
	T = 1
p:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto V
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if T == 0 {
		q = f
		u = R
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G11
	if b0 == eb {
		goto aX
	}
	ec = m.G13
	if b0 != ec {
		goto aY
	}
aX:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		aK = b1
		g = f
		ak = b1
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b2 + 1
	b3 = 0
	aK = b3
	g = f
	ak = b3
W:
	I = aK
	B = f
aZ:
	if ak != 0 {
		goto a0
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ef = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ee != ef {
		goto a1
	}
	if b6 <= I {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(eg+I<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b7 < 1073741824 {
		aN = aL
		b9 = b7
		goto X
	}
	aO = aL
Y:
	ce = I + 1
	h = aO
a2:
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto Z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ek = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if ci == 0 {
		goto a3
	}
	em = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, h, ch)
	a = m.M
	l = em
a4:
	cj = 709
	if l != 0 {
		goto a5
	}
	n = g
	z = h
	r = d
	A = cj
	o = e
	p = H
	goto a
as:
	dw = m.Env.PyObject_GetAttr(m, b, bv)
	a = m.M
	O = dw
	goto at
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		C = b
		D = O
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		C = b
		D = O
		goto c
	}
	cw = b
	cx = O
	cy = d
	goto L
aM:
	dz = m.Env.PyObject_GetAttr(m, b, by)
	a = m.M
	j = dz
	goto aN
a6:
	dL = m.Env.PyUnicode_Equal(m, j, P)
	a = m.M
	Q = base.B2i32(dL != 0)
	goto l
k:
	w = m.Env.PyObject_RichCompare(m, j, P, int32(2))
	a = m.M
	if w == 0 {
		X = b
		Y = az
		Z = j
		goto d
	}
	dG = m.G26
	if w == dG {
		goto aa
	}
	dH = m.G14
	if w == dH {
		goto aa
	}
	dI = m.G5
	if w != dI {
		goto a7
	}
aa:
	dJ = m.G26
	aB = base.B2i32(w == dJ)
a8:
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto ab
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	bB = 0
	if aB < bB {
		aR = b
		aS = bB
		aT = az
		aU = j
		goto z
	}
	Q = aB
	goto l
aO:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dD = m.G25
	if aA == dD {
		goto k
	}
	dE = m.G27
	if aA != dE {
		goto a9
	}
	if j != P {
		goto k
	}
	Q = 1
	goto l
a9:
	dF = m.G33
	if aA != dF {
		goto k
	}
	if j != P {
		goto a6
	}
	Q = 1
	goto l
a7:
	dK = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aB = dK
	goto a8
aQ:
	bI = 706
	ah = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if ah == 0 {
		al = bI
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	if bJ == 0 {
		X = b
		Y = bI
		Z = ah
		goto d
	}
	e = ah
	ai = bJ
	aC = -1
	goto R
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		s = q
		t = K
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		s = q
		t = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = q
	t = K
	goto g
aR:
	bO = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bO != 0 {
		f = bO
		R = u
		goto aT
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto n
	}
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn804(m, bP, dT)
	a = m.M
	if dU != 0 {
		goto ba
	}
	aV = q
	aW = 706
	aX = e
	goto K
S:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN + 1
	aG = aF
	goto T
aS:
	if bK <= u {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+16+u<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bM {
		aG = aE
		goto T
	}
	aF = aE
	bN = bM
	goto S
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aU:
	dY = m.Env.PyObject_GetAttr(m, f, bU)
	a = m.M
	k = dY
	goto aV
bb:
	ea = m.Env.PyUnicode_Equal(m, k, S)
	a = m.M
	T = base.B2i32(ea != 0)
	goto p
o:
	x = m.Env.PyObject_RichCompare(m, k, S, int32(2))
	a = m.M
	if x != 0 {
		goto bc
	}
	n = k
	z = f
	r = d
	A = aH
	o = e
	p = H
	goto a
aW:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d2 = m.G25
	if aI == d2 {
		goto o
	}
	d3 = m.G27
	if aI != d3 {
		goto bd
	}
	if k != S {
		goto o
	}
	T = 1
	goto p
bd:
	d4 = m.G33
	if aI != d4 {
		goto o
	}
	if k != S {
		goto bb
	}
	T = 1
	goto p
bc:
	d5 = m.G26
	if x == d5 {
		goto ac
	}
	d6 = m.G14
	if x == d6 {
		goto ac
	}
	d7 = m.G5
	if x != d7 {
		goto be
	}
ac:
	d8 = m.G26
	aJ = base.B2i32(x == d8)
bf:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto ad
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
	if bX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	if aJ < 0 {
		aR = f
		aS = k
		aT = aH
		aU = e
		goto z
	}
	T = aJ
	goto p
be:
	d9 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aJ = d9
	goto bf
aY:
	b4 = 708
	aj = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aj == 0 {
		X = f
		Y = b4
		Z = e
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	if b5 != 0 {
		aK = -1
		g = aj
		ak = b5
		goto W
	}
	n = aj
	z = f
	r = d
	A = b4
	o = e
	p = H
	goto a
q:
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		q = B
		u = R
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		q = B
		u = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = B
	u = R
	goto m
a0:
	ca = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ca != 0 {
		ce = I
		h = ca
		goto a2
	}
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto q
	}
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = Fn804(m, cb, ei)
	a = m.M
	if ej != 0 {
		goto bg
	}
	n = g
	z = B
	r = d
	A = 708
	o = e
	p = H
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(aN))) = b9 + 1
	aO = aN
	goto Y
a1:
	if b6 <= I {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+16+I<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b8 {
		aO = aM
		goto Y
	}
	aN = aM
	b9 = b8
	goto X
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a3:
	en = m.Env.PyObject_GetAttr(m, h, ch)
	a = m.M
	l = en
	goto a4
a5:
	eo = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[2])))
	ep = m.G5
	if U != ep {
		goto bh
	}
	eq = m.G5
	if l != eq {
		goto r
	}
	V = 1
s:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	if V == 0 {
		I = ce
		B = h
		goto aZ
	}
	goto aC
bi:
	ez = m.Env.PyUnicode_Equal(m, l, U)
	a = m.M
	V = base.B2i32(ez != 0)
	goto s
r:
	y = m.Env.PyObject_RichCompare(m, l, U, int32(2))
	a = m.M
	if y == 0 {
		goto M
	}
	eu = m.G26
	if y == eu {
		goto af
	}
	ev = m.G14
	if y == ev {
		goto af
	}
	ew = m.G5
	if y != ew {
		goto bj
	}
af:
	ex = m.G26
	aQ = base.B2i32(y == ex)
bk:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if aQ < 0 {
		goto M
	}
	V = aQ
	goto s
bh:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G25
	if aP == er {
		goto r
	}
	es = m.G27
	if aP != es {
		goto bl
	}
	if l != U {
		goto r
	}
	V = 1
	goto s
bl:
	et = m.G33
	if aP != et {
		goto r
	}
	if l != U {
		goto bi
	}
	V = 1
	goto s
bj:
	ey = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aQ = ey
	goto bk
aD:
	eD = m.Env.PyObject_GetAttr(m, h, co)
	a = m.M
	W = eD
	goto aE
aF:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ah
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		C = h
		D = W
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv == 0 {
		cw = h
		cx = W
		cy = g
		goto L
	}
	C = h
	D = W
	goto c
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, da, b, db, aA, aB, a2, aC, dc, dd, x, ab, de, df, dg, ac int32
	var a3, Q, a4, c, ad, dh, di, dj, a5, a6, dk, a7, dl, a8, dm, dn int32
	var j, a9, ba, bb, bc, do, dp, bd, be, bf, bg, bh, ae, bi, dq, bj int32
	var dr, aD, af, ag, ah, bk, ai, d, R, bl, k, e, f, ds, dt, bm int32
	var du, aE, bn, aF, bo, bp, aG, aH, bq, br, dv, dw, dx, aI, bs, bt int32
	var dy, dz, o, bu, bv, dA, dB, dC, dD, bw, bx, dE, dF, by, dG, aJ int32
	var bz, dH, dI, i, y, bA, dJ, dK, bB, bC, aj, bD, dL, bE, aK, bF int32
	var bG, S, dM, dN, dO, dP, bH, bI, bJ, dQ, dR, dS, ak, bK, aL, bL int32
	var aM, bM, bN, T, U, bO, bP, l, bQ, bR, dT, aN, z, V, dU, dV int32
	var bS, bT, bU, bV, bW, g, h, bX, bY, bZ, b0, dW, dX, dY, dZ, b1 int32
	var b2, b3, d0, r, b4, b5, d1, aO, d2, W, b6, b7, d3, d4, d5, b8 int32
	var p, d6, d7, aP, aQ, b9, ca, cb, cc, X, cd, ce, O, Y, cf, cg int32
	var ch, ci, cj, d8, d9, n, ck, cl, cm, cn, co, ea, eb, cp, ec, ed int32
	var ee, ef, eg, eh, cq, al, cr, ei, ej, ek, el, cs, am, ct, cu, cv int32
	var cw, em, en, cx, an, cy, eo, ep, eq, er, cz, ao, cA, cB, cC, cD int32
	var cE, es, cF, cG, et, eu, ev, q, A, B, C, D, cH, cI, aR, aS int32
	var aT, aU, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aV, aW, aX, aY, aZ int32
	var a0, E, F, G, H, P, I, J, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var s, t, u, v, c0, ap, aq, ar, as, at, au, av, aw, ax, ay, c1 int32
	var c2, w, K, L, N, c3, c4, c5, c6, az, c7, c8, c9, Z, aa int32
	var ew int64
	_, _, _, _, _, _ = dg, dj, dP, dS, ef, ev
	a1 = 0
	da = m.G0
	b = da - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	db = m.G1
	ew = *(*int64)(unsafe.Add(a, uint32(db)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ew
	if l3 == a1 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto c
	}
	if aA == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 107899
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ad+107279, b+64)
	a = m.M
c:
	c9 = m.G1
	Fn780(m, c9+89890, 829, c9+2244)
	a = m.M
	Z = b
	aa = 0
e:
	m.G0 = Z + 144
	return aa
f:
	if K == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c5 {
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c6
	if c6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if az == 0 {
		Z = w
		aa = L
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c7 {
		Z = w
		aa = L
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c8
	if c8 != 0 {
		Z = w
		aa = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Z = w
	aa = L
	goto e
y:
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		w = av
		K = aw
		L = ax
		N = ay
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		w = av
		K = aw
		L = ax
		N = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	w = av
	K = aw
	L = ax
	N = ay
	goto f
l:
	if ap == 0 {
		w = aq
		K = ar
		L = as
		N = at
		goto f
	}
	au = ap
	av = aq
	aw = ar
	ax = as
	ay = at
	goto y
a:
	c0 = m.G1
	Fn780(m, c0+89890, u, c0+2244)
	a = m.M
	ap = s
	aq = b
	ar = t
	as = a4
	at = v
	goto l
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	do = m.G11
	if bc == do {
		goto ah
	}
	dp = m.G13
	if bc != dp {
		goto ai
	}
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if bd <= 1073741823 {
		goto aj
	}
	ai = 0
	d = j
	R = 0
m:
	bl = 0
	k = ai
	e = bl
	f = bl
d:
	if R != 0 {
		goto ak
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ds != dt {
		goto al
	}
	if bm <= k {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(du+k<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bn < 1073741824 {
		bp = bn
		aG = aE
		goto z
	}
	aH = aE
A:
	i = aH
	y = k + 1
am:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dJ = m.G13
	if bA == dJ {
		goto an
	}
	dK = m.G11
	if bA != dK {
		goto ao
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bB != 2 {
		S = bB
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		bE = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
	dL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = dL
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bF <= 1073741823 {
		aM = aK
		bM = aj
		bN = bF
		goto C
	}
	T = aK
	U = aj
D:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		g = T
		h = U
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP == 0 {
		bU = T
		bV = i
		bW = U
		goto E
	}
	g = T
	h = U
h:
	if e == 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto o
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	dW = m.G26
	if g == dW {
		goto F
	}
	dX = m.G14
	if g == dX {
		goto F
	}
	dY = m.G5
	if g != dY {
		goto aq
	}
F:
	dZ = m.G26
	b3 = base.B2i32(g == dZ)
ar:
	if b3 == 0 {
		goto as
	}
	d0 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[7])))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b4 + 1
at:
	b5 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[8])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[9])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aO, d2)
	a = m.M
	if W == 0 {
		goto au
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		p = W
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	p = W
G:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d7 = m.G32
	if d6 == d7 {
		goto av
	}
	X = p
	cd = -2147483647
	ce = b + 132
	O = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	Y = Fn772(m, X, ce, cd)
	a = m.M
	if O == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto H
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	cj = 833
	if Y != 0 {
		goto ax
	}
	aV = g
	aW = h
	aX = cj
	aY = d
	aZ = 0
	a0 = r
I:
	E = 0
	F = aW
	G = aX
	H = aV
	P = aY
	I = aZ
	J = a0
q:
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	if cT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if E == 0 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cU {
		goto r
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cV
	if cV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if I == 0 {
		s = c
		t = F
		u = G
		v = H
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cY {
		s = c
		t = F
		u = G
		v = H
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cZ
	if cZ != 0 {
		s = c
		t = F
		u = G
		v = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = c
	t = F
	u = G
	v = H
	goto a
K:
	bb = 0
	s = a9
	t = bb
	u = ba
	v = bb
	goto a
ay:
	dk = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[10])))
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if a8 == 0 {
		goto az
	}
	dm = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, Q, a7)
	a = m.M
	j = dm
aA:
	if j != 0 {
		goto ag
	}
	a9 = c
	ba = 831
	goto K
aB:
	if x == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
t:
	a4 = 0
	c = m.Env.PyList_New(m, a4)
	a = m.M
	if c != 0 {
		goto ay
	}
	a9 = 0
	ba = 830
	goto K
w:
	if l2 != 1 {
		goto af
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a3 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	Q = ac
	goto t
x:
	aC = 0
	dc = m.G1
	dd = Fn927(m, l3, l1+l2<<2, b+128, aC, b+124, l2, aA, dc+90445, aC)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dd < aC {
		goto aB
	}
	if l2 != 0 {
		Q = x
		goto t
	}
	if x != 0 {
		Q = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 107899
	de = m.G16
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, ab+107279, b+96)
	a = m.M
	goto c
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a2 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a2 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	goto x
az:
	dn = m.Env.PyObject_GetAttr(m, Q, a7)
	a = m.M
	j = dn
	goto aA
L:
	aV = cN
	aW = cO
	aX = cP
	aY = cQ
	aZ = cR
	a0 = 0
	goto I
M:
	cN = cJ
	cO = cK
	cP = cL
	cQ = cM
	cR = 0
	goto L
N:
	if aU != 0 {
		cJ = aR
		cK = aS
		cL = aT
		cM = aU
		goto M
	}
	s = c
	t = aS
	u = aT
	v = aR
	goto a
b:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto O
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	aR = C
	aS = A
	aT = B
	aU = D
	goto N
P:
	if 1073741823 < aD {
		ai = af
		d = ag
		R = ah
		goto m
	}
	bk = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		ai = af
		d = ag
		R = ah
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ai = af
	d = ag
	R = ah
	goto m
ai:
	bg = 831
	bh = 0
	ae = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ae != 0 {
		goto aE
	}
	bi = 0
	q = j
	A = bh
	B = bg
	C = bi
	D = bi
	goto b
aj:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	bf = 0
	aD = be
	af = bf
	ag = j
	ah = bf
	goto P
aE:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	if bj == 0 {
		q = j
		A = bh
		B = bg
		C = 0
		D = ae
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = dr
	af = -1
	ag = ae
	ah = bj
	goto P
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	es = Fn1035(m)
	a = m.M
	if es != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
	cF = m.G1
	if z != 0 {
		goto aG
	}
	cG = 29282
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF + cG
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, cF+56102, b+48)
	a = m.M
aF:
	E = z
	F = e
	G = 831
	H = f
	P = d
	I = 0
	J = 0
	goto q
S:
	aV = g
	aW = h
	aX = 833
	aY = d
	aZ = 0
	a0 = r
	goto I
aI:
	q = n
	A = h
	B = 833
	C = g
	D = d
	goto b
g:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto T
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[11])))
	o = m.Env.PyUnicode_Join(m, dz, c)
	a = m.M
	if o != 0 {
		goto aJ
	}
	s = c
	t = e
	u = 836
	v = f
	goto a
ak:
	bq = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bq != 0 {
		i = bq
		y = k
		goto am
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto g
	}
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = Fn804(m, br, dw)
	a = m.M
	if dx != 0 {
		goto aK
	}
	aI = 0
	E = aI
	F = e
	G = 831
	H = f
	P = d
	I = aI
	J = aI
	goto q
z:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp + 1
	aH = aG
	goto A
al:
	if bm <= k {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bo {
		aH = aF
		goto A
	}
	bp = bo
	aG = aF
	goto z
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	dA = m.G26
	if o == dA {
		goto V
	}
	dB = m.G14
	if o == dB {
		goto V
	}
	dC = m.G5
	if o != dC {
		goto aL
	}
V:
	dD = m.G26
	bx = base.B2i32(o == dD)
aM:
	if bx == 0 {
		goto aN
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[12])))
	by = m.Env.PyNumber_Add(m, dF, o)
	a = m.M
	if by == 0 {
		goto W
	}
	au = o
	av = b
	aw = e
	ax = by
	ay = f
	goto y
aN:
	dG = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[4])))
	bz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bz <= 1073741823 {
		goto aO
	}
	ap = o
	aq = b
	ar = e
	as = aJ
	at = f
	goto l
W:
	s = o
	t = e
	u = 837
	v = f
	goto a
aL:
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bw < 0 {
		goto W
	}
	bx = bw
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bz + 1
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[4])))
	ap = o
	aq = b
	ar = e
	as = dI
	at = f
	goto l
E:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	g = bU
	h = bW
	goto h
ao:
	l = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if l != 0 {
		goto aP
	}
	q = i
	A = e
	B = 831
	C = f
	D = d
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bN + 1
	T = aM
	U = bM
	goto D
aQ:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bK + 1
aR:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bL {
		T = aL
		U = ak
		goto D
	}
	aM = aL
	bM = ak
	bN = bL
	goto C
B:
	if S < 3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	dM = m.G1
	dN = m.G34
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, dM+107363, b+16)
	a = m.M
	q = i
	A = e
	B = 831
	C = f
	D = d
	goto b
an:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bG == 2 {
		goto aQ
	}
	S = bG
	goto B
aS:
	bH = 831
	if S < 0 {
		q = i
		A = e
		B = bH
		C = f
		D = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	bI = m.G1
	if S == 1 {
		goto aT
	}
	bJ = 29282
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	dQ = m.G34
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, bI+56102, b+32)
	a = m.M
	q = i
	A = e
	B = bH
	C = f
	D = d
	goto b
aT:
	bJ = 107899
	goto aU
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto X
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	dT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dT)+112))
	z = m.T0[aN].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if z == 0 {
		cC = 0
		goto Q
	}
	V = m.T0[aN].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if V == 0 {
		cC = 1
		goto Q
	}
	dU = m.T0[aN].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	dV = Fn1038(m, dU, 2)
	a = m.M
	if !(0 <= dV) {
		E = z
		F = e
		G = 831
		H = f
		P = d
		I = l
		J = V
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		g = V
		h = z
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		g = V
		h = z
		goto h
	}
	bU = V
	bV = l
	bW = z
	goto E
aq:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b1 <= b2 {
		b3 = b2
		goto ar
	}
	cN = g
	cO = h
	cP = 832
	cQ = d
	cR = b1
	goto L
u:
	goto aI
v:
	k = y
	e = h
	f = g
	goto d
as:
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = m.G11
	if em != en {
		goto aV
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cx <= an {
		goto Y
	}
	if an <= cx>>1 {
		goto Y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cy + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an + 1
	eo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eo+an<<2))) = h
	goto v
au:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aX
	}
	d3 = m.G20
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, b7, d4)
	a = m.M
	if d5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b8 = Fn783(m, aO)
	a = m.M
	if b8 == 0 {
		goto S
	}
	p = b8
	goto G
av:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b9 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b9 + 1
aY:
	ca = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ca {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ca + 1
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	X = aP
	cd = 2
	ce = b + 128
	O = aQ
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	n = m.Env.PyObject_VectorcallMethod(m, d9, b+128, int32(-2147483645), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto aa
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	if n == 0 {
		cJ = g
		cK = h
		cL = cj
		cM = d
		goto M
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ea = m.G33
	if co == ea {
		goto a0
	}
	eb = m.G5
	if n != eb {
		cp = m.G1
		ec = *(*int32)(unsafe.Add(a, uint32(co)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cp + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
		ed = m.G16
		ee = *(*int32)(unsafe.Add(a, uint32(ed)))
		ef = m.Env.PyErr_Format(m, ee, cp+29047, b)
		a = m.M
		goto u
	}
a0:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = m.G11
	if eg != eh {
		goto a1
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cq <= al {
		goto ac
	}
	if al <= cq>>1 {
		goto ac
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cr + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al + 1
	ei = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ei+al<<2))) = n
i:
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		k = y
		e = h
		f = g
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		k = y
		e = h
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto v
a1:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	cs = 0
	am = m.Env.PyObject_VectorcallMethod(m, el, b+128, int32(-2147483646), cs)
	a = m.M
	if am == cs {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto i
ac:
	ej = m.Env.PyList_Append(m, c, n)
	a = m.M
	if 0 <= ej {
		goto i
	}
	goto u
ad:
	aR = g
	aS = h
	aT = 835
	aU = d
	goto N
aV:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	cz = 0
	ao = m.Env.PyObject_VectorcallMethod(m, er, b+128, int32(-2147483646), cz)
	a = m.M
	if ao == cz {
		goto ad
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cA {
		k = y
		e = h
		f = g
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cB
	if cB != 0 {
		k = y
		e = h
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto v
Y:
	ep = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= ep {
		k = y
		e = h
		f = g
		goto d
	}
	goto ad
aG:
	cG = 107899
	goto aH
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aQ, c4, aa, aR, az, aS, aA, c5, c6, aB, c7, c8, c9, da int32
	var ab, db, dc, dd, aC, de, df, dg, ac, dh, di, dj, g, aT, dk, dl int32
	var dm, dn, do, ad, aU, aV, ae, aW, aX, aY, dp, aZ, Q, dq, a0, dr int32
	var ds, f, dt, du, dv, dw, a1, a2, af, a3, y, a4, a5, dx, aD, dy int32
	var R, a6, a7, dz, dA, dB, a8, a9, n, dC, ba, dD, bb, dE, dF, o int32
	var S, bc, bd, T, aE, e, dG, be, dH, bf, dI, dJ, h, bg, dK, dL int32
	var dM, dN, bh, bi, bj, bk, bl, bm, bn, aF, bo, bp, aG, bq, br, bs int32
	var bt, dO, c, d, dP, aH, bu, dQ, dR, bv, dS, dT, bw, dU, bx, dV int32
	var dW, i, dX, dY, dZ, d0, by, bz, bA, bB, bC, d1, bD, d2, aI, d3 int32
	var U, bE, bF, d4, d5, d6, bG, d7, aJ, d8, V, bH, bI, d9, ea, eb int32
	var bJ, p, ec, ed, aK, aL, bK, bL, bM, bN, z, O, bO, bP, ee, A int32
	var bQ, ag, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, q, ef, eg int32
	var aM, aN, b2, b3, b4, b5, P, B, b6, b7, eh, C, b8, ah, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, ci, cj, ck, cl, cm, ei, cn, ej, co, ek, el int32
	var j, cp, cq, em, en, D, cr, aO, cs, ct, cu, eo, cv, ep, cw, eq int32
	var er, E, cx, cy, aw, cz, cA, cB, cC, W, X, Y, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, F, k, u, v, l, w, cN, cO, cP, cQ int32
	var cR, aP, r, s, t, cS, G, H, I, J, cT, cU, K, L, N, cV int32
	var cW, cX, cY, x, ax, cZ, c0, ay, c1, c2, Z int32
	var es int64
	_, _, _, _ = da, dd, dj, do
	c3 = m.G0
	b = c3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aQ = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	es = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = es
	if l3 == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto c
	}
	if aa == 0 {
		goto v
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 73325
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab + 107899
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ab+107279, b+16)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	aY = m.G1
	Fn780(m, aY+73298, 2847, aY+2244)
	a = m.M
	Z = 0
g:
	m.G0 = b + 128
	return Z
X:
	dp = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[18])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a0 == 0 {
		goto Y
	}
	dr = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	f = dr
Z:
	if f == 0 {
		goto k
	}
	dt = m.G26
	if f == dt {
		goto w
	}
	du = m.G14
	if f == du {
		goto w
	}
	dv = m.G5
	if f != dv {
		goto aa
	}
w:
	dw = m.G26
	a3 = base.B2i32(f == dw)
ab:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 != 0 {
		goto ac
	}
	if 1073741823 < y {
		goto x
	}
	a4 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	a5 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	dy = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aD, dy)
	a = m.M
	if R == 0 {
		goto ad
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		n = R
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a6 + 1
	n = R
y:
	dC = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[20])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bb == 0 {
		goto ae
	}
	dE = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, n, ba)
	a = m.M
	o = dE
af:
	if o != 0 {
		goto ag
	}
	S = 0
	ap = 2849
	aq = n
	ar = S
	as = S
	at = S
	au = S
	av = S
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ci {
		F = ap
		k = ar
		u = as
		v = at
		l = au
		w = av
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cj
	if cj == 0 {
		cG = ap
		cH = aq
		cI = ar
		cJ = as
		cK = at
		cL = au
		cM = av
		goto z
	}
	F = ap
	k = ar
	u = as
	v = at
	l = au
	w = av
d:
	if k == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	cR = m.G1
	Fn780(m, cR+73298, F, cR+2244)
	a = m.M
	aP = 0
	if u == aP {
		K = aP
		L = v
		N = w
		goto n
	}
	G = u
	H = aP
	I = v
	J = w
h:
	cT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cT {
		K = H
		L = I
		N = J
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cU
	if cU != 0 {
		K = H
		L = I
		N = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	K = H
	L = I
	N = J
n:
	if N == 0 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cV {
		goto o
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cW
	if cW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if L == 0 {
		x = K
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		x = K
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		x = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = K
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		Z = x
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c1 {
		Z = x
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c2
	if c2 != 0 {
		Z = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	Z = x
	goto g
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g != 0 {
		goto X
	}
	aT = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT + 73325
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aT+97391, b+48)
	a = m.M
	goto c
U:
	aC = 0
	de = m.G1
	df = Fn927(m, l3, aR, b+96, aC, b+88, l2, aa, de+73325, aC)
	a = m.M
	if df < aC {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dg != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac + 73325
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac + 107899
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ac+107279, b+64)
	a = m.M
	goto c
v:
	if l2 != 1 {
		goto W
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 73325
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, aB+97391, b)
	a = m.M
	goto c
V:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aS + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	aA = 0
	c5 = m.G1
	c6 = Fn927(m, l3, aR, b+96, aA, b+88, l2, aa, c5+73325, aA)
	a = m.M
	if c6 < aA {
		goto c
	}
	goto A
Y:
	ds = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	f = ds
	goto Z
a:
	cS = m.G1
	Fn780(m, cS+73298, s, cS+2244)
	a = m.M
	G = e
	H = 0
	I = r
	J = t
	goto h
z:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	F = cG
	k = cI
	u = cJ
	v = cK
	l = cL
	w = cM
	goto d
q:
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if cD <= 1073741823 {
		goto aj
	}
	F = W
	k = Y
	u = e
	v = d
	l = 0
	w = c
	goto d
e:
	ei = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[21])))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if co == 0 {
		goto ak
	}
	ek = m.T0[co].(func(*base.Module, int32, int32) int32)(m, g, cn)
	a = m.M
	j = ek
al:
	cp = 2856
	if j == 0 {
		r = d
		s = cp
		t = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	D = m.Env.PyObject_VectorcallMethod(m, en, b+96, int32(-2147483646), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto r
	}
	aO = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		ct = aO
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto r
	}
	ct = cs
an:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if D == 0 {
		r = d
		s = cp
		t = c
		goto a
	}
	eo = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[21])))
	ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cw == 0 {
		goto ao
	}
	eq = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, g, cv)
	a = m.M
	E = eq
ap:
	cx = 2856
	if E != 0 {
		goto aq
	}
	W = cx
	X = D
	Y = 0
	goto q
B:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto e
ar:
	ck = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl
	if cl != 0 {
		goto e
	}
	cm = ah
	goto B
s:
	if aj == 0 {
		F = ai
		k = ak
		u = al
		v = am
		l = an
		w = ao
		goto d
	}
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = am
	au = an
	av = ao
	goto ah
b:
	dG = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[23])))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bf == 0 {
		goto as
	}
	dI = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, g, be)
	a = m.M
	h = dI
at:
	if h != 0 {
		goto au
	}
	bg = 0
	r = bg
	s = 2850
	t = bg
	goto a
C:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	e = aE
	goto b
ac:
	if 1073741823 < y {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	if y == 1073741823 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		aE = f
		goto C
	}
	e = f
	goto b
k:
	a9 = m.G1
	Fn780(m, a9+73298, 2849, a9+2244)
	a = m.M
	x = 0
	goto i
aa:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ab
	}
	af = 0
	ai = 2849
	aj = f
	ak = a1
	al = af
	am = af
	an = af
	ao = af
	goto s
ad:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto av
	}
	dz = m.G20
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, a7, dA)
	a = m.M
	if dB == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a8 = Fn783(m, aD)
	a = m.M
	if a8 != 0 {
		n = a8
		goto y
	}
	goto k
ae:
	dF = m.Env.PyObject_GetAttr(m, n, ba)
	a = m.M
	o = dF
	goto af
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	if T == 1073741823 {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		e = o
		goto b
	}
	aE = o
	goto C
as:
	dJ = m.Env.PyObject_GetAttr(m, g, be)
	a = m.M
	h = dJ
	goto at
au:
	dK = m.G26
	if h == dK {
		goto E
	}
	dL = m.G14
	if h == dL {
		goto E
	}
	dM = m.G5
	if h != dM {
		goto aw
	}
E:
	dN = m.G26
	bk = base.B2i32(h == dN)
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if bk == 0 {
		goto ay
	}
	bn = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[24])))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= bo {
		c = aF
		goto G
	}
	br = bo
	bs = bn + 918916
	bt = aF
az:
	*(*int32)(unsafe.Add(a, uint32(bt))) = br + 1
	dO = *(*int32)(unsafe.Add(a, uint32(bs)))
	c = dO
G:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto aA
	}
	r = 0
	s = 2851
	t = c
	goto a
aw:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bh <= bi {
		bk = bi
		goto ax
	}
	bj = 0
	F = 2850
	k = h
	u = e
	v = bj
	l = bh
	w = bj
	goto d
ay:
	bp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[25])))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bq {
		c = aG
		goto G
	}
	br = bq
	bs = bp + 918912
	bt = aG
	goto az
aA:
	dP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[4])))
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bu {
		bv = aH
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bu + 1
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[4])))
	bv = dR
aB:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bv
	dT = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[26])))
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bx == 0 {
		goto aC
	}
	dV = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, Q, bw)
	a = m.M
	i = dV
aD:
	if i != 0 {
		goto aE
	}
	r = d
	s = 2852
	t = c
	goto a
aC:
	dW = m.Env.PyObject_GetAttr(m, Q, bw)
	a = m.M
	i = dW
	goto aD
aE:
	dX = m.G26
	if i == dX {
		goto H
	}
	dY = m.G14
	if i == dY {
		goto H
	}
	dZ = m.G5
	if i != dZ {
		goto aF
	}
H:
	d0 = m.G26
	bA = base.B2i32(i == d0)
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	d1 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[8])))
	if bA == 0 {
		goto aH
	}
	d2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[27])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, bD, aI, d3)
	a = m.M
	if U == 0 {
		goto aI
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		q = U
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bE + 1
	q = U
J:
	ef = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eg = m.G32
	if ef == eg {
		goto aJ
	}
	P = q
	B = 0
	b6 = b + 96 | 4
	b7 = -2147483644
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	eh = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[28])))
	if C == 0 {
		cg = P
		ch = B
		goto aL
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b8 + 1
aM:
	ah = m.Env.PyObject_Vectorcall(m, P, b6, b7, C)
	a = m.M
	if B == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto L
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if ah != 0 {
		goto ar
	}
	cf = 0
	cg = cf
	ch = cf
aL:
	ai = 2853
	aj = cg
	ak = ch
	al = e
	am = d
	an = 0
	ao = c
	goto s
aF:
	by = 0
	bz = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if by <= bz {
		bA = bz
		goto aG
	}
	W = 2852
	X = i
	Y = by
	goto q
aH:
	d7 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[29])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bD, aJ, d8)
	a = m.M
	if V == 0 {
		goto aN
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		p = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bH + 1
	p = V
M:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ed = m.G32
	if ec == ed {
		goto aO
	}
	z = 0
	O = p
	bO = b + 96 | 4
	bP = -2147483644
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	ee = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[28])))
	if A == 0 {
		bY = z
		bZ = O
		goto aQ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
aR:
	ag = m.Env.PyObject_Vectorcall(m, O, bO, bP, A)
	a = m.M
	if z == 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if ag != 0 {
		goto aS
	}
	bX = 0
	bY = bX
	bZ = bX
aQ:
	ai = 2855
	aj = bY
	ak = 0
	al = e
	am = d
	an = bZ
	ao = c
	goto s
aI:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto P
	}
	d4 = m.G20
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bF, d5)
	a = m.M
	if d6 != 0 {
		goto aT
	}
	r = d
	s = 2853
	t = c
	goto a
P:
	bG = Fn783(m, aI)
	a = m.M
	if bG != 0 {
		q = bG
		goto J
	}
	r = d
	s = 2853
	t = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aN:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Q
	}
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bI, ea)
	a = m.M
	if eb != 0 {
		goto aU
	}
	r = d
	s = 2855
	t = c
	goto a
Q:
	bJ = Fn783(m, aJ)
	a = m.M
	if bJ != 0 {
		p = bJ
		goto M
	}
	r = d
	s = 2855
	t = c
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aO:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK + 1
aV:
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bL + 1
aW:
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	z = aL
	O = aK
	bO = b + 96
	bP = 5
	goto aP
aS:
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1
	if b1 != 0 {
		goto e
	}
	cm = ag
	goto B
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b2 + 1
aX:
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto S
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	P = aM
	B = aN
	b6 = b + 96
	b7 = 5
	goto aK
ak:
	el = m.Env.PyObject_GetAttr(m, g, cn)
	a = m.M
	j = el
	goto al
ao:
	er = m.Env.PyObject_GetAttr(m, g, cv)
	a = m.M
	E = er
	goto ap
aq:
	cy = 0
	aw = Fn1000(m, D, E, cy)
	a = m.M
	if aw == cy {
		W = cx
		X = D
		Y = E
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		G = e
		H = aw
		I = d
		J = c
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		G = e
		H = aw
		I = d
		J = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = e
	H = aw
	I = d
	J = c
	goto h
aj:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	cF = 0
	if cE != 0 {
		F = W
		k = Y
		u = e
		v = d
		l = cF
		w = c
		goto d
	}
	cG = W
	cH = X
	cI = Y
	cJ = e
	cK = d
	cL = cF
	cM = c
	goto z
}
func Fn1422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, cS, b, c, cT, ax, ay, aP, cU, cV, q, ai, cW, cX, cY, aj int32
	var aQ, d, aR, cZ, aS, c0, aT, c1, ak, c2, c3, c4, aU, aV, c5, g int32
	var aW, c6, aX, c7, aY, c8, c9, r, R, da, db, h, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, dc, a9, dd, ba, de, df, e, dg, bb, dh int32
	var di, dj, bc, dk, dl, bd, dm, dn, be, bf, az, s, bg, bh, do, dp int32
	var aA, aB, bi, bj, dq, k, y, bk, bl, aC, t, bm, bn, bo, S, l int32
	var n, bp, dr, ds, aD, bq, br, aE, bs, bt, dt, u, bu, du, dv, T int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, dw, v, w, dx, aF, bF int32
	var dy, f, aG, bG, dz, bH, bI, bJ, bK, i, bL, bM, U, dA, dB, o int32
	var bN, dC, bO, dD, bP, dE, dF, j, bQ, aH, dG, bR, dH, bS, dI, dJ int32
	var z, bT, bU, dK, dL, p, bV, bW, bX, bY, bZ, aI, b0, dM, dN, b1 int32
	var dO, dP, dQ, dR, al, dS, dT, A, b2, b3, b4, aJ, b5, b6, b7, dU int32
	var B, b8, dV, dW, V, b9, ca, cb, cc, dX, dY, cd, ce, dZ, d0, d1 int32
	var cf, cg, ch, ci, cj, ck, cl, C, D, E, F, G, H, I, J, K int32
	var L, x, N, cm, cn, am, an, ao, ap, aq, ar, as, co, cp, W, X int32
	var Y, Z, aa, ab, at, cq, cr, cs, ct, cu, aK, aL, ac, aM, ad, au int32
	var cv, av, cw, cx, cy, cz, cA, cB, cC, d2, aN, cD, cE, cF, aO, cG int32
	var O, P, ae, Q, cH, cI, cJ, cK, aw, cL, cM, cN, cO, cP, cQ, cR int32
	var af, ag int32
	var d3 int64
	_, _, _, _ = cY, c4, dj, dR
	ah = 0
	cS = m.G0
	b = cS - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == ah {
		af = b
		ag = ah
		goto e
	}
	cT = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d3
	if l3 == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto a
	}
	if ax == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 68542
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 107899
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, ak+107279, b+32)
	a = m.M
a:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	cR = m.G1
	Fn1332(m, cR+68512, 69, cR+2799)
	a = m.M
	af = b
	ag = ah
e:
	m.G0 = af + 144
	return ag
v:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	if g != 0 {
		goto W
	}
	a6 = 0
	a7 = 76
X:
	cs = 0
	ct = a6
	cu = a7
Y:
	aK = 0
	aL = cs
	ac = aK
	aM = aK
	ad = aK
	au = ct
	cv = cu
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cw {
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cx
	if cx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
g:
	if ac == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	if ad == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	cC = m.G1
	Fn1332(m, cC+68512, cv, cC+2799)
	a = m.M
	if au != 0 {
		goto aa
	}
	O = aL
	P = b
	ae = 0
	Q = aM
w:
	if O == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	if Q == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(P)+92))
	if aw == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		af = P
		ag = ae
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		af = P
		ag = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = P
	ag = ae
	goto e
ab:
	c5 = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	g = c5
	goto v
ac:
	if q == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	cZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[31])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aT == aR {
		goto ab
	}
	c1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	g = c1
	goto v
s:
	if l2 != 1 {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	d = aj
	goto m
t:
	cU = m.G1
	cV = Fn1408(m, l3, l1+l2<<2, b+96, c, b+92, l2, ax, cU+68542, 1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cV < 0 {
		goto ac
	}
	if l2 != 0 {
		d = q
		goto m
	}
	if q != 0 {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 68542
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai + 107899
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ai+107279, b+64)
	a = m.M
	goto a
U:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	goto t
x:
	if 1073741823 < aN {
		goto y
	}
	cG = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	O = cF
	P = b
	ae = cE
	Q = cD
	goto w
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	aL = W
	ac = X
	aM = Y
	ad = Z
	au = ab
	cv = aa
	goto Z
z:
	co = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < co {
		W = am
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cp
	if cp != 0 {
		W = am
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = am
	X = ao
	Y = ap
	Z = aq
	aa = ar
	ab = as
	goto b
af:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	dc = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[32])))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if ba == a8 {
		goto ag
	}
	de = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	e = de
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	if e != 0 {
		goto ai
	}
	cs = 0
	ct = h
	cu = 77
	goto Y
W:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
aj:
	c6 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[31])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aY == 0 {
		goto ak
	}
	c8 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, aX)
	a = m.M
	r = c8
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	if r != 0 {
		goto am
	}
	R = 0
	am = R
	an = g
	ao = R
	ap = R
	aq = R
	ar = 76
	as = R
	goto z
ak:
	c9 = m.Env.PyObject_GetAttr(m, d, aX)
	a = m.M
	r = c9
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	h = m.Env.PyObject_VectorcallMethod(m, db, b+96, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if h != 0 {
		goto af
	}
	a6 = a3
	a7 = 76
	goto X
ag:
	df = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	e = df
	goto ah
ai:
	dg = m.G5
	if e != dg {
		goto an
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 21364
	dh = m.G4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bb+107539, b)
	a = m.M
ao:
	bk = 0
	bl = 77
ap:
	aC = 0
	W = aC
	X = bk
	Y = aC
	Z = aC
	aa = bl
	ab = h
	goto b
D:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	l = S
	n = S
aq:
	bp = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ds = Fn1416(m, t, dr, b+128, b+132, b+136, bm)
	a = m.M
	switch ds + 1 {
	case 0:
		H = l
		I = S
		J = bp
		K = n
		L = bp
		x = t
		N = 77
		goto f
	case 1:
		goto ar
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if n == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	dt = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bu + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	T = m.Env.PyObject_VectorcallMethod(m, dv, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	if T != 0 {
		goto at
	}
	by = 0
	H = aD
	I = by
	J = bx
	K = aE
	L = by
	x = t
	N = 78
f:
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto G
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if I == 0 {
		W = H
		X = J
		Y = K
		Z = L
		aa = N
		ab = h
		goto b
	}
	am = H
	an = I
	ao = J
	ap = K
	aq = L
	ar = N
	as = h
	goto z
H:
	t = s
	bm = 0
	goto D
an:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = m.G9
	dl = m.G1
	if bc == dk {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[36])))
	dm = m.G10
	if bc != dm {
		goto av
	}
au:
	dn = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dn
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		k = e
		y = 1
		goto c
	}
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = be + bf
	k = e
	y = bf
c:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	if k != 0 {
		t = k
		bm = y
		goto D
	}
	goto ao
av:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	if bd == az {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	s = m.Env.PyObject_VectorcallMethod(m, bd, b+96, int32(-2147483647), int32(0))
	a = m.M
	if s != 0 {
		goto ax
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	bk = bg
	bl = 77
	goto ap
aw:
	dq = m.Env.PyObject_GetIter(m, e)
	a = m.M
	k = dq
	y = az
	goto c
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	do = m.G13
	if bh == do {
		goto H
	}
	dp = m.G11
	if bh == dp {
		goto H
	}
	aA = m.Env.PyObject_GetIter(m, s)
	a = m.M
	aB = 0
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		k = aA
		y = aB
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		k = aA
		y = aB
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = aA
	y = aB
	goto c
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bD = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dw = m.Env.PyDict_Size(m, c)
	a = m.M
	if bD != dw {
		cd = l
		ce = n
		goto J
	}
	v = l
	w = n
az:
	dx = m.Env.PyDict_Next(m, c, b+124, b+96, b+140)
	a = m.M
	if dx == 0 {
		goto aA
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bF {
		f = aF
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bF + 1
	dy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = dy
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bG {
		bH = aG
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG + 1
	dz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bH = dz
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	if v == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bK
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	dA = m.Env.PyObject_HasAttrWithError(m, d, f)
	a = m.M
	switch dA + 1 {
	case 0:
		H = f
		I = U
		J = U
		K = i
		L = U
		x = c
		N = 80
		goto f
	case 1:
		goto aD
	default:
	}
	dU = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[34])))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b8 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	V = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if V != 0 {
		goto aF
	}
	C = f
	D = U
	E = 0
	F = i
	G = 84
d:
	H = C
	I = D
	J = E
	K = F
	L = 0
	x = c
	N = G
	goto f
at:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	l = aD
	n = aE
	goto aq
M:
	C = f
	D = 0
	E = ck
	F = i
	G = cl
	goto d
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if ci <= 1073741823 {
		goto aG
	}
	O = v
	P = b
	ae = h
	Q = w
	goto w
J:
	dZ = m.G1
	d0 = m.G6
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetString(m, d1, dZ+49510)
	a = m.M
	cf = 0
	C = cd
	D = cf
	E = cf
	F = ce
	G = 79
	goto d
aH:
	cd = f
	ce = i
	goto J
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dB = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[37])))
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
aI:
	dC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[31])))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bP == 0 {
		goto aJ
	}
	dE = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	j = dE
aK:
	bQ = 83
	aH = 0
	if j == aH {
		C = f
		D = aH
		E = o
		F = i
		G = bQ
		goto d
	}
	dG = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[38])))
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bS == 0 {
		goto aL
	}
	dI = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, j, bR)
	a = m.M
	z = dI
aM:
	if z != 0 {
		goto aN
	}
	H = f
	I = aH
	J = o
	K = i
	L = j
	x = c
	N = bQ
	goto f
aJ:
	dF = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	j = dF
	goto aK
aL:
	dJ = m.Env.PyObject_GetAttr(m, j, bR)
	a = m.M
	z = dJ
	goto aM
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	p = m.Env.PyObject_VectorcallMethod(m, dL, b+96, int32(-2147483645), int32(0))
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bZ = 82
	aI = 0
	if p == aI {
		ck = aI
		cl = bZ
		goto M
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dM = m.G33
	if b0 == dM {
		goto aO
	}
	dN = m.G5
	if p != dN {
		b1 = m.G1
		dO = *(*int32)(unsafe.Add(a, uint32(b0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO
		dP = m.G16
		dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
		dR = m.Env.PyErr_Format(m, dQ, b1+29047, b+16)
		a = m.M
		C = f
		D = p
		E = aI
		F = i
		G = bZ
		goto d
	}
aO:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	A = Fn1326(m, dT, b+100, -2147483647, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	b4 = 81
	if A == 0 {
		ck = al
		cl = b4
		goto M
	}
	aJ = 0
	Fn1364(m, A, aJ, aJ)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	C = f
	D = aJ
	E = b7
	F = i
	G = b4
	goto d
aF:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dY = m.Env.PyDict_Size(m, c)
	a = m.M
	if dX == dY {
		v = f
		w = i
		goto az
	}
	goto aH
aG:
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	aN = cj
	cD = w
	cE = h
	cF = v
	aO = h
	goto x
aa:
	d2 = *(*int32)(unsafe.Add(a, uint32(au)))
	aN = d2
	cD = aM
	cE = 0
	cF = aL
	aO = au
	goto x
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, dn, b, a4, aI, aJ, a5, aK, a6, aL, a7, aM, do, dp, a8, dq int32
	var a9, dr, ba, ad, ds, aN, dt, ae, bb, aO, aP, bc, aQ, bd, du, be int32
	var dv, bf, K, dw, bg, bh, dx, dy, dz, t, i, bi, E, bj, h, bk int32
	var bl, bm, dA, dB, u, bn, bo, bp, bq, dC, br, dD, bs, dE, dF, j int32
	var bt, dG, dH, bu, bv, bw, bx, by, af, bz, dI, bA, dJ, aR, ag, ah int32
	var ai, bB, aj, c, L, bC, d, e, o, dK, dL, bD, dM, aS, bE, aT int32
	var bF, bG, aU, aV, bH, bI, dN, dO, dP, aW, bJ, bK, dQ, bL, dR, bM int32
	var bN, f, N, bO, dS, dT, bP, bQ, ak, bR, dU, bS, aX, bT, bU, O int32
	var dV, dW, dX, dY, bV, bW, bX, dZ, d0, d1, al, bY, aY, bZ, b0, aZ int32
	var b1, P, Q, b2, b3, k, b4, b5, d2, a0, r, R, d3, d4, b6, b7 int32
	var b8, b9, ca, g, l, cb, cc, cd, ce, cf, cg, d5, d6, F, ch, ci int32
	var cj, ck, cl, d7, cm, d8, cn, d9, ea, n, co, cp, eb, ec, p, cq int32
	var a1, cr, cs, ct, cu, am, cv, ed, ee, cw, cx, a2, cy, cz, cA, cB int32
	var cC, cD, cE, cF, ef, cG, cH, eg, eh, ei, q, v, w, x, y, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, S, T, U, V, W, X, Y, an, ao int32
	var ap, aq, ar, as, at, cQ, cR, z, au, av, A, aw, B, cS, cT, cU int32
	var cV, cW, cX, cY, ej, cZ, c0, c1, a3, ek, Z, G, H, I, J, c2 int32
	var C, ax, D, ay, c3, c4, c5, c6, aa, az, s, c7, c8, aA, c9, da int32
	var aB, db, dc, aC, dd, de, df, aD, el, em, en, aE, dg, dh, aF, di int32
	var dj, aG, dk, dl, dm, ab, ac int32
	var eo, ep int64
	_, _, _, _, _, _ = dw, dz, dY, d1, ei, en
	aH = 0
	dn = m.G0
	b = dn - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	a4 = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ep
	if l3 == aH {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto h
	}
	if aI == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 53524
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 29282
	dw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	bg = K + 7868
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	if l2 < 2 {
		goto ae
	}
	bh = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, K+107279, b)
	a = m.M
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aF == 0 {
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < di {
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dj
	if dj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == 0 {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dk {
		goto j
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dl
	if dl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	dm = m.G1
	Fn2591(m, dm+53453, 541, dm+2886)
	a = m.M
	ab = 0
	ac = b
d:
	m.G0 = ac + 144
	return ab
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aE == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dg {
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dh
	if dh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD + 53524
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD + 29282
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, aD+107279, b+80)
	a = m.M
	goto h
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bi + 1
ag:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = 0
	h = m.Env.PyList_New(m, bj)
	a = m.M
	if h != 0 {
		goto ah
	}
	bk = m.G1
	Fn2591(m, bk+53453, 550, bk+2886)
	a = m.M
	aa = bj
	az = i
	s = b
ai:
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if aA == 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c9 {
		goto k
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = da
	if da != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+132))
	if aB == 0 {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < db {
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dc
	if dc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+136))
	if aC == 0 {
		ab = aa
		ac = s
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dd {
		ab = aa
		ac = s
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = de
	if de != 0 {
		ab = aa
		ac = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ab = aa
	ac = s
	goto d
z:
	switch l2 + -2 {
	case 0:
		aO = aH
		goto F
	case 1:
		goto aj
	default:
		goto ab
	}
A:
	aM = 0
	do = m.G1
	dp = Fn2694(m, l3, l1+l2<<2, b+112, aM, b+128, l2, aI, do+53524, aM)
	a = m.M
	if dp < aM {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a8 != 0 {
		ad = a8
		goto ak
	}
	dq = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < a9 {
		goto al
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = a9 + 1
al:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	ad = ba
ak:
	if 1 < uint32(l2) {
		t = ad
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ds == 0 {
		df = l2
		goto D
	}
	aN = l2 + 1
	if aN == 2 {
		t = ad
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b+128+aN<<2)))
	if dt == 0 {
		df = aN
		goto D
	}
	t = ad
	goto b
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = a7 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	goto A
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a6 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	goto B
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	goto C
F:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bc + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bd + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	if aO != 0 {
		t = aO
		goto b
	}
	du = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < be {
		goto ar
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = be + 1
ar:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	t = bf
	goto b
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	aO = ae
	goto F
ac:
	bg = K + 8549
	goto ad
ae:
	bh = 2
	goto af
ah:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + 1
at:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	u = m.Env.PyObject_VectorcallMethod(m, dB, b+112, int32(-2147483647), bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if u != 0 {
		goto au
	}
	cZ = 551
	c0 = i
av:
	c1 = m.G1
	Fn2591(m, c1+53453, cZ, c1+2886)
	a = m.M
	a3 = 0
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = ek
	G = a3
	H = a3
	I = a3
	J = c0
m:
	if 1073741823 < Z {
		C = G
		ax = H
		D = I
		ay = J
		goto n
	}
	c2 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c2
	if c2 != 0 {
		C = G
		ax = H
		D = I
		ay = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	C = G
	ax = H
	D = I
	ay = J
n:
	if C == 0 {
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto o
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c4
	if c4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c5 {
		goto p
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c6
	if c6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	aa = ax
	az = ay
	s = b
	goto ai
au:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	dC = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[43])))
	dD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bs == 0 {
		goto aw
	}
	dE = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, E, br)
	a = m.M
	j = dE
ax:
	if j != 0 {
		goto ay
	}
	cZ = 552
	c0 = u
	goto av
aw:
	dF = m.Env.PyObject_GetAttr(m, E, br)
	a = m.M
	j = dF
	goto ax
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = m.G11
	if bt == dG {
		goto az
	}
	dH = m.G13
	if bt != dH {
		goto aA
	}
az:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if bu <= 1073741823 {
		goto aB
	}
	aj = 0
	c = j
	L = 0
q:
	bC = 0
	d = bC
	e = bC
	o = aj
e:
	if L != 0 {
		goto aC
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dK != dL {
		goto aD
	}
	if bD <= o {
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(dM+o<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bE < 1073741824 {
		bG = bE
		aU = aS
		goto I
	}
	aV = aS
J:
	f = aV
	N = o + 1
aE:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G13
	if bO == dS {
		goto aF
	}
	dT = m.G11
	if bO != dT {
		goto aG
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bP != 2 {
		O = bP
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bR {
		bS = bQ
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bR + 1
	dU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = dU
aH:
	aX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bT <= 1073741823 {
		b0 = ak
		aZ = aX
		b1 = bT
		goto L
	}
	P = ak
	Q = aX
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		g = P
		l = Q
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 == 0 {
		b8 = P
		b9 = f
		ca = Q
		goto N
	}
	g = P
	l = Q
g:
	if d == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
aI:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	F = m.Env.PyObject_VectorcallMethod(m, d6, b+112, int32(-2147483647), cg)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto O
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if F != 0 {
		goto aJ
	}
	a2 = 553
P:
	cy = 0
	S = cy
	T = g
	U = l
	V = cy
	W = c
	X = a2
	Y = 0
t:
	if W == 0 {
		z = S
		au = T
		av = U
		A = V
		aw = X
		B = Y
		goto u
	}
	an = S
	ao = T
	ap = U
	aq = V
	ar = W
	as = X
	at = Y
aK:
	cQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cQ {
		z = an
		au = ao
		av = ap
		A = aq
		aw = as
		B = at
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cR
	if cR != 0 {
		z = an
		au = ao
		av = ap
		A = aq
		aw = as
		B = at
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	z = an
	au = ao
	av = ap
	A = aq
	aw = as
	B = at
u:
	if z == 0 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		goto w
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	cY = m.G1
	Fn2591(m, cY+53453, aw, cY+2886)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = ej
	G = au
	H = 0
	I = av
	J = u
	goto m
Q:
	S = cK
	T = cL
	U = cM
	V = cN
	W = cO
	X = cP
	Y = 0
	goto t
a:
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		goto R
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	cK = 0
	cL = v
	cM = w
	cN = 0
	cO = x
	cP = y
	goto Q
S:
	if 1073741823 < aR {
		aj = ag
		c = ah
		L = ai
		goto q
	}
	bB = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		aj = ag
		c = ah
		L = ai
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aj = ag
	c = ah
	L = ai
	goto q
aA:
	bx = 552
	by = 0
	af = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if af != 0 {
		goto aL
	}
	bz = 0
	q = j
	v = by
	w = bz
	x = bz
	y = bx
	goto a
aB:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	bw = 0
	aR = bv
	ag = bw
	ah = j
	ai = bw
	goto S
aL:
	dI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dI)+112))
	if bA == 0 {
		q = j
		v = by
		w = 0
		x = af
		y = bx
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = dJ
	ag = -1
	ah = af
	ai = bA
	goto S
T:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cE = 0
	cF = 552
	ef = Fn2729(m)
	a = m.M
	if ef != 0 {
		cK = r
		cL = d
		cM = e
		cN = cE
		cO = c
		cP = cF
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	cG = m.G1
	if r != 0 {
		goto aM
	}
	cH = 29282
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG + cH
	eg = m.G34
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, cG+56102, b+64)
	a = m.M
	S = r
	T = d
	U = e
	V = cE
	W = c
	X = cF
	Y = 0
	goto t
V:
	q = cz
	v = g
	w = l
	x = c
	y = cA
	goto a
f:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ != 0 {
		goto aO
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bL + 1
aP:
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = dR
	G = d
	H = t
	I = e
	J = u
	goto m
aC:
	bH = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bH != 0 {
		f = bH
		N = o
		goto aE
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto f
	}
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = Fn2615(m, bI, dO)
	a = m.M
	if dP != 0 {
		goto aQ
	}
	aW = 0
	an = aW
	ao = d
	ap = e
	aq = aW
	ar = c
	as = 552
	at = aW
	goto aK
I:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
	aV = aU
	goto J
aD:
	if bD <= o {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16+o<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		aV = aT
		goto J
	}
	bG = bF
	aU = aT
	goto I
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bM <= 1073741823) {
		C = d
		ax = h
		D = e
		ay = u
		goto n
	}
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	Z = bN
	G = d
	H = h
	I = e
	J = u
	goto m
N:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	g = b8
	l = ca
	goto g
aG:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto aR
	}
	q = f
	v = d
	w = e
	x = c
	y = 552
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b1 + 1
	P = b0
	Q = aZ
	goto M
aS:
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bY {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bY + 1
aT:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= bZ {
		P = al
		Q = aY
		goto M
	}
	b0 = al
	aZ = aY
	b1 = bZ
	goto L
K:
	if O < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dV = m.G1
	dW = m.G34
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, dV+107363, b+32)
	a = m.M
	q = f
	v = d
	w = e
	x = c
	y = 552
	goto a
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU == 2 {
		goto aS
	}
	O = bU
	goto K
aU:
	bV = 552
	if O < 0 {
		q = f
		v = d
		w = e
		x = c
		y = bV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	bW = m.G1
	if O == 1 {
		goto aV
	}
	bX = 29282
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW + bX
	dZ = m.G34
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, bW+56102, b+48)
	a = m.M
	q = f
	v = d
	w = e
	x = c
	y = bV
	goto a
aV:
	bX = 107899
	goto aW
aR:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d2)+112))
	r = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if r == 0 {
		cB = 0
		goto T
	}
	R = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if R == 0 {
		cB = 1
		goto T
	}
	d3 = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	d4 = Fn2728(m, d3, 2)
	a = m.M
	if !(0 <= d4) {
		S = r
		T = d
		U = e
		V = R
		W = c
		X = 552
		Y = k
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		g = r
		l = R
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		g = r
		l = R
		goto g
	}
	b8 = r
	b9 = k
	ca = R
	goto N
aJ:
	cj = Fn2716(m, F, u)
	a = m.M
	if !(0 <= cj) {
		cz = F
		cA = 553
		goto V
	}
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	if cj == 0 {
		d = g
		e = l
		o = N
		goto e
	}
	d7 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[44])))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if cn == 0 {
		goto aX
	}
	d9 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, E, cm)
	a = m.M
	n = d9
aY:
	co = 554
	if n == 0 {
		a2 = co
		goto P
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cp + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	p = m.Env.PyObject_VectorcallMethod(m, ec, b+112, int32(-2147483645), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto y
	}
	a1 = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		cs = a1
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr
a0:
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if p == 0 {
		a2 = co
		goto P
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cu <= am {
		goto Z
	}
	if am <= cu>>1 {
		goto Z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cv + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am + 1
	ed = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(ed+am<<2))) = p
a2:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		d = g
		e = l
		o = N
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		d = g
		e = l
		o = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = g
	e = l
	o = N
	goto e
aX:
	ea = m.Env.PyObject_GetAttr(m, E, cm)
	a = m.M
	n = ea
	goto aY
Z:
	ee = m.Env.PyList_Append(m, h, p)
	a = m.M
	if ee != -1 {
		goto a2
	}
	cz = p
	cA = 554
	goto V
aM:
	cH = 107899
	goto aN
}
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cf, b, ay, G, az, X, aA, Y, aB, Z, aC, aa, cg, ch, ab int32
	var aD, ac, aE, ad, aF, H, ci, cj, ck, ae, cl, cm, aG, aH, af, ag int32
	var cn, ah, ai, p, q, co, cp, cq, cr, aI, aJ, g, h, r, cs, aj int32
	var ct, v, aK, aL, cu, cv, cw, aM, j, cx, cy, ak, al, aN, aO, aP int32
	var aQ, w, s, aR, aS, I, aT, aU, aV, aW, aX, aY, am, cz, cA, cB int32
	var cC, aZ, cD, a0, cE, cF, i, a1, a2, cG, cH, d, a3, an, a4, a5 int32
	var a6, a7, a8, cI, cJ, c, a9, ba, x, cK, bb, cL, cM, ao, bc, cN int32
	var bd, k, cO, cP, cQ, cR, cS, J, be, bf, cT, bg, cU, K, ap, bh int32
	var bi, bj, bk, bl, y, bm, aq, ar, as, cV, cW, bn, bo, cX, at, bp int32
	var cY, bq, l, cZ, c0, c1, c2, c3, L, br, bs, c4, c5, c6, c7, c8 int32
	var bt, c9, da, db, dc, dd, bu, de, df, dg, dh, n, di, dj, dk, dl int32
	var dm, N, bv, bw, au, av, o, bx, by, bz, dn, do, e, bA, bB, bC int32
	var bD, O, bE, bF, dp, dq, bG, bH, dr, ds, t, bI, bJ, bK, bL, bM int32
	var bN, dt, du, bO, dv, dw, z, bP, bQ, bR, bS, bT, dx, dy, aw, bU int32
	var bV, P, bW, A, B, bX, bY, bZ, b0, f, b1, u, Q, b2, b3, R int32
	var b4, b5, S, b6, b7, C, T, dz, dA, dB, U, b8, b9, V, ca, cb int32
	var W, cc, cd, ce, D int32
	var dC, dD int64
	var dE, dF, E, F float64
	_, _ = ck, dB
	ax = 0
	cf = m.G0
	b = cf - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ay = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	if l3 == ax {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto h
	}
	if G == 0 {
		goto t
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 64809
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29282
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, H+107279, b)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	ce = m.G1
	Fn2925(m, ce+64694, 137, ce+873)
	a = m.M
	D = 0
j:
	m.G0 = b + 96
	return D
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 64809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29282
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, T+107279, b+32)
	a = m.M
	goto h
T:
	C = q + 2
	goto f
U:
	C = q + 3
	goto f
V:
	C = l2 + ag
	goto f
k:
	aJ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[48])))
	aj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49])))
	ct = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cs, aj, ct)
	a = m.M
	if v == 0 {
		goto W
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		j = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	j = v
w:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cy = m.G32
	if cx == cy {
		goto X
	}
	w = j
	s = 0
	aR = b + 68
	aS = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	I = Fn2918(m, w, aR, aS)
	a = m.M
	if s == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if I != 0 {
		goto Z
	}
	f = 147
b:
	b1 = m.G1
	Fn2925(m, b1+64694, f, b1+873)
	a = m.M
	u = 0
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		D = u
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		D = u
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		D = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = u
	goto j
z:
	aG = 3
	aH = l2 & aG
	if aH == aG {
		ai = l2
		goto aa
	}
	af = b + 80 + l2<<2
	ag = 0
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	if cn == 0 {
		goto V
	}
	ah = ag + 1
	if aH^ah != 3 {
		af = af + 4
		ag = ah
		goto ab
	}
	ai = l2 + ah
aa:
	if uint32(l2) < 3 {
		goto k
	}
	p = b + 80 + ai<<2
	q = ai
ac:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if co == 0 {
		C = q
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cp != 0 {
		goto ad
	}
	C = q + 1
	goto f
Q:
	ae = 0
	cl = m.G1
	cm = Fn3010(m, l3, az, b+64, ae, b+80, l2, G, cl+64809, ae)
	a = m.M
	if cm < ae {
		goto h
	}
	goto z
t:
	if l2 != 3 {
		goto S
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	goto k
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = 0
	cg = m.G1
	ch = Fn3010(m, l3, az, b+64, aa, b+80, l2, G, cg+64809, aa)
	a = m.M
	if ch < aa {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto z
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto u
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto v
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cq == 0 {
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cr == 0 {
		goto U
	}
	aI = q + 4
	if aI != 3 {
		p = p + 16
		q = aI
		goto ac
	}
	goto k
W:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto A
	}
	cu = m.G20
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aL, cv)
	a = m.M
	if cw != 0 {
		goto ak
	}
	f = 147
	goto b
A:
	aM = Fn2928(m, aj)
	a = m.M
	if aM != 0 {
		j = aM
		goto w
	}
	f = 147
	goto b
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
X:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	w = ak
	s = al
	aR = b + 64
	aS = 2
	goto Y
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	am = 148
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[50])))
	cB = m.Env.PyObject_HasAttrWithError(m, g, cA)
	a = m.M
	switch cB + 1 {
	case 0:
		f = am
		goto b
	case 1:
		goto D
	default:
	}
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[50])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a0 == 0 {
		goto an
	}
	cE = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	i = cE
ao:
	if i == 0 {
		f = am
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
ap:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto q
	}
	an = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		a5 = an
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4
aq:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		f = am
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a7 + 1
ar:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = m.Env.PyObject_VectorcallMethod(m, cJ, b+64, int32(-2147483647), a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if c == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = m.G25
	if x != cK {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G25
	if bb != cL {
		goto at
	}
	dE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(dE, dF) != 0 {
		goto c
	}
	e = 1
a:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if e == 0 {
		goto D
	}
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto au
	}
	f = 149
	goto b
H:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	f = bZ
	goto b
r:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		f = A
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY
	if bY != 0 {
		f = A
		goto b
	}
	bZ = A
	b0 = B
	goto H
D:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+87)))
	if dq&16 == 0 {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + 1
av:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = m.Env.PyObject_VectorcallMethod(m, ds, b+64, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if t != 0 {
		goto aw
	}
	f = 150
	goto b
an:
	cF = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	i = cF
	goto ao
c:
	e = 0
	goto a
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = base.B2i32(dn-do == 0)
	goto a
g:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bz = 148
	if c == 0 {
		f = bz
		goto b
	}
	A = bz
	B = c
	goto r
d:
	if 0 <= o {
		e = o
		goto a
	}
	goto g
s:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	o = au
	goto d
e:
	n = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	di = m.G26
	if n == di {
		goto L
	}
	dj = m.G14
	if n == dj {
		goto L
	}
	dk = m.G5
	if n != dk {
		goto ay
	}
L:
	dl = m.G26
	N = base.B2i32(n == dl)
az:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		o = N
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		o = N
		goto d
	}
	au = N
	av = n
	goto s
as:
	cT = m.G27
	if x != cT {
		goto aA
	}
	if d == c {
		e = 1
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G27
	if bg != cU {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K != ap {
		goto aC
	}
	y = int32(uint32(K) >> 3)
aD:
	if y == 0 {
		e = 1
		goto a
	}
	if y == 1 {
		goto ax
	}
	bm = y<<2 + 8
	aq = d + bm
	ar = y
	as = c + bm
aE:
	cV = *(*int32)(unsafe.Add(a, uint32(aq)))
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	bn = cV - cW
	if uint32(ar) < 2 {
		goto aF
	}
	bo = -4
	if bn == 0 {
		aq = aq + bo
		ar = ar + -1
		as = as + bo
		goto aE
	}
aF:
	e = base.B2i32(bn == 0)
	goto a
at:
	cM = m.G27
	if bb != cM {
		goto e
	}
	E = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ao) {
		goto aG
	}
	bc = 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(E, base.F64_convert_i32_s(cN*(bc-ao&3))) != 0 {
		goto c
	}
	e = bc
	goto a
aG:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(E)<<1) {
		goto c
	}
	bd = ao & 3
	if base.F64_ge(E, float64(0)) == 0 {
		goto aH
	}
	if 1 < uint32(bd) {
		goto c
	}
	if base.F64_lt(E, float64(1.073741824e+09)) != 0 {
		goto c
	}
aI:
	k = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if k == 0 {
		goto g
	}
	cO = m.G26
	if k == cO {
		goto M
	}
	cP = m.G14
	if k == cP {
		goto M
	}
	cQ = m.G5
	if k != cQ {
		goto aJ
	}
M:
	cR = m.G26
	J = base.B2i32(k == cR)
aK:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		o = J
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf == 0 {
		au = J
		av = k
		goto s
	}
	o = J
	goto d
aH:
	if bd == 0 {
		goto c
	}
	if base.F64_gt(E, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aI
aJ:
	cS = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	J = cS
	goto aK
aA:
	c4 = m.G33
	if x != c4 {
		goto aL
	}
	if d != c {
		goto aM
	}
	e = 1
	goto a
aB:
	cX = m.G25
	if bg != cX {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(at) {
		goto aN
	}
	bp = 1
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(F, base.F64_convert_i32_s(cY*(bp-at&3))) != 0 {
		e = bp
		goto a
	}
	goto c
aC:
	bh = 3
	bi = K & bh
	if bi != ap&bh {
		e = 0
		goto a
	}
	bj = 0
	bk = 3
	bl = int32(uint32(K) >> (uint(bk) % 32))
	if base.B2i32(bl-int32(uint32(ap)>>(uint(bk)%32)) != bj)&base.B2i32(bi != 1) != 0 {
		e = bj
		goto a
	}
	y = bl
	goto aD
aN:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto c
	}
	bq = at & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aO
	}
	if 1 < uint32(bq) {
		goto c
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto c
	}
aP:
	l = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if l == 0 {
		goto g
	}
	cZ = m.G26
	if l == cZ {
		goto N
	}
	c0 = m.G14
	if l == c0 {
		goto N
	}
	c1 = m.G5
	if l != c1 {
		goto aQ
	}
N:
	c2 = m.G26
	L = base.B2i32(l == c2)
aR:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		o = L
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs == 0 {
		au = L
		av = l
		goto s
	}
	o = L
	goto d
aO:
	if bq == 0 {
		goto c
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aP
aQ:
	c3 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	L = c3
	goto aR
aL:
	c8 = m.G42
	if x != c8 {
		goto aS
	}
	if d != c {
		goto aT
	}
	e = 1
	goto a
aM:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = m.G33
	if c5 != c6 {
		goto e
	}
	c7 = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(c7 != 0)
	goto a
aS:
	dd = m.G38
	if x != dd {
		goto e
	}
	if d != c {
		goto aU
	}
	e = 1
	goto a
aT:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G42
	if bt == c9 {
		da = Fn3028(m, d, c)
		a = m.M
		e = da
		goto a
	}
	db = m.G38
	if bt != db {
		goto e
	}
	dc = Fn3029(m, d, c)
	a = m.M
	e = dc
	goto a
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G38
	if bu == de {
		df = Fn3030(m, d, c)
		a = m.M
		e = df
		goto a
	}
	dg = m.G42
	if bu != dg {
		goto e
	}
	dh = Fn3031(m, d, c)
	a = m.M
	e = dh
	goto a
ay:
	dm = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	N = dm
	goto az
au:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = h
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bF + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = g
	u = O
	goto y
I:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bT + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aw = m.Env.PyObject_VectorcallMethod(m, dy, b+64, int32(-2147483645), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	if aw != 0 {
		goto aY
	}
	f = 155
	goto b
aw:
	bK = m.Env.PyObject_Size(m, t)
	a = m.M
	if bK == -1 {
		A = 150
		B = t
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	if bK < 2 {
		goto I
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	bO = 153
	dv = m.G34
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	z = Fn2918(m, dw, b+68, -2147483647)
	a = m.M
	if z == bN {
		f = bO
		goto b
	}
	bP = 0
	Fn2958(m, z, bP, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		f = bO
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	bS = 153
	if bR == 0 {
		bZ = bS
		b0 = z
		goto H
	}
	f = bS
	goto b
aY:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P == 0 {
		A = 155
		B = aw
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	u = P
	goto y
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c4, b, c, c5, c6, aW, c7, c8, c9, da, aq, r, db, aX, ar int32
	var aY, as, aZ, dc, G, H, I, s, a0, dd, de, df, dg, dh, J, a1 int32
	var a2, a3, a4, a5, a6, at, a7, a8, Z, a9, ba, bb, bc, bd, v, au int32
	var w, p, av, be, x, bf, y, bg, i, d, bh, di, aw, dj, K, bi int32
	var bj, dk, dl, dm, bk, e, dn, do, dp, dq, bl, dr, bm, ax, bn, ay int32
	var az, bo, bp, aA, bq, ds, L, br, aB, aC, bs, dt, bt, aD, z, du int32
	var dv, dw, aa, aE, bu, aF, bv, dx, bw, aG, bx, dy, by, N, aH, dz int32
	var ab, bz, bA, dA, dB, ac, bB, bC, bD, bE, bF, bG, aI, bH, ad, bI int32
	var aJ, bJ, dC, dD, bK, dE, dF, dG, f, t, dH, O, dI, dJ, aK, dK int32
	var dL, dM, j, dN, dO, dP, dQ, dR, aL, bL, bM, dS, P, bN, bO, bP int32
	var dT, aM, dU, Q, bQ, bR, dV, dW, dX, bS, k, dY, dZ, aN, aO, bT int32
	var bU, bV, bW, bX, R, A, bY, d0, g, bZ, b0, b1, b2, aP, b3, d1 int32
	var d2, d3, d4, b4, b5, b6, b7, d5, S, b8, B, ae, d6, d7, af, b9 int32
	var ca, cb, cc, cd, ce, ag, cf, cg, d8, d9, ea, aQ, eb, ch, h, l int32
	var C, ah, ci, cj, ck, n, aR, ec, cl, cm, aS, cn, T, co, aT, cp int32
	var U, V, cq, aU, cr, cs, ct, cu, ai, cv, cw, cx, cy, cz, cA, D int32
	var aj, ak, ed, ee, al, cB, cC, cD, cE, cF, cG, aV, q, u, cH, am int32
	var cI, cJ, cK, cL, cM, cN, E, F, an, cO, cP, ao, cQ, cR, ap, cS int32
	var cT, ef, cU, W, X, Y, cV, cW, cX, cY, cZ, c0, c1, c2, eg, eh int32
	var c3 int32
	_, _, _, _ = dB, d7, ea, ee
	o = 0
	c4 = m.G0
	b = c4 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c5 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		c3 = o
	}
al:
	m.G0 = b + 64
	return c3
L:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c3 = eh
	goto al
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3243(m, l0)
	a = m.M
	goto L
M:
	if W == 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	if X == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cX {
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cY
	if cY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if Y == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < c2 {
		goto f
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = c2 + 1
	goto f
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto m
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap == 0 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto n
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	ef = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if ef == 0 {
		goto f
	}
	cU = m.G1
	Fn3340(m)
	a = m.M
	Fn3230(m, cU+95387, F, cU+1058)
	a = m.M
	goto f
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	if p != 0 {
		goto am
	}
	be = 0
	i = be
	d = be
p:
	bh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[55])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[56])))
	dj = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, di, aw, dj)
	a = m.M
	if K == 0 {
		goto an
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		e = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bi + 1
	e = K
N:
	if d == e {
		ab = 1
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if -1 < do {
		goto r
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dp&64 == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dq)+84))
	if -1 < bl {
		goto O
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dr&64 == 0 {
		goto O
	}
	bm = 1
	if d == e {
		L = bm
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ax == 0 {
		goto ao
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if 1 <= bn {
		goto ap
	}
	br = 0
aq:
	ab = br
q:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if p == 0 {
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if dA == i {
		goto Q
	}
	dB = m.Env.PyException_SetTraceback(m, p, i)
	a = m.M
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = p
	if ac == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	if ab != 0 {
		goto ar
	}
	q = l1
	u = 67
v:
	cH = *(*int32)(unsafe.Add(a, uint32(q)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = au
	if am == 0 {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if w == 0 {
		E = q
		F = u
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		E = q
		F = u
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		E = q
		F = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	E = q
	F = u
	goto b
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		W = bc
		X = bb
		Y = bd
		goto M
	}
	v = bc
	au = bb
	w = bd
	goto o
aj:
	c6 = m.G5
	if l2 == c6 {
		goto as
	}
	aW = 65
	if l2 == 0 {
		E = l1
		F = aW
		goto b
	}
	c7 = m.G1
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+68829)
	a = m.M
	E = l1
	F = aW
	goto b
as:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aq = da
at:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto au
	}
	db = m.G5
	if r != db {
		goto av
	}
au:
	aX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aX != 0 {
		aq = aX
		goto at
	}
	ar = 0
	G = ar
	H = ar
	I = ar
aw:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a0 + 1
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = df
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	J = m.Env.PyObject_VectorcallMethod(m, dh, b+16, int32(-2147483644), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto R
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	if J == a3 {
		v = G
		au = H
		w = I
		goto o
	}
	a4 = Fn3360(m, l0, J, b+60)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto S
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if a4 == 1 {
		goto ay
	}
	if a4 != 0 {
		v = G
		au = H
		w = I
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto T
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = a8
	if a8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	W = G
	X = H
	Y = I
	goto M
av:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
az:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ + 1
aA:
	dc = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	G = as
	H = r
	I = dc
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto L
am:
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + 1
aB:
	y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if y == 0 {
		i = 0
		d = x
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		i = y
		d = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bg + 1
	i = y
	d = x
	goto p
an:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto U
	}
	dk = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bj, dl)
	a = m.M
	if dm != 0 {
		goto aC
	}
	q = l1
	u = 68
	goto v
U:
	bk = Fn3233(m, aw)
	a = m.M
	if bk != 0 {
		e = bk
		goto N
	}
	q = l1
	u = 68
	goto v
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
r:
	dz = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ab = dz
	goto q
O:
	if bl&67108864 == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aB {
		goto aD
	}
	aH = 0
V:
	ab = aH
	goto q
c:
	br = L
	goto aq
ao:
	aA = d
aE:
	if aA == 0 {
		goto aF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	if bq != e {
		aA = bq
		goto aE
	}
	L = bm
	goto c
ap:
	ay = ax + 16
	az = bn + -1
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	bp = base.B2i32(bo == e)
	if bo == e {
		L = bp
		goto c
	}
	if az != 0 {
		ay = ay + 4
		az = az + -1
		goto aG
	}
	L = bp
	goto c
aF:
	ds = m.G23
	L = base.B2i32(e == ds)
	goto c
aD:
	aC = e + 16
	bs = aB
aH:
	dt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if d == dt {
		goto aI
	}
	bt = bs + -1
	if bt != 0 {
		aC = aC + 4
		bs = bt
		goto aH
	}
	aD = 0
aJ:
	z = *(*int32)(unsafe.Add(a, uint32(e+16+aD<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto d
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if dw&64 == 0 {
		goto d
	}
	aa = 1
	if d == z {
		N = aa
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aE == 0 {
		goto aK
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bu < 1 {
		goto d
	}
	aF = aE + 16
	bv = bu
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == z {
		N = aa
		goto e
	}
	bw = bv + -1
	if bw == 0 {
		goto d
	}
	aF = aF + 4
	bv = bw
	goto aL
aI:
	aH = 1
	goto V
e:
	aH = N
	goto V
aM:
	N = 0
	goto e
d:
	by = aD + 1
	if by != aB {
		aD = by
		goto aJ
	}
	goto aM
aK:
	aG = d
aN:
	if aG == 0 {
		goto aO
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bx != z {
		aG = bx
		goto aN
	}
	N = aa
	goto e
aO:
	dy = m.G23
	if z == dy {
		N = aa
		goto e
	}
	goto d
ar:
	bH = m.G1
	Fn3230(m, bH+95103, 67, bH+1058)
	a = m.M
	Fn3341(m, l1, b+48, b+52, b+56)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bI + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dC = m.G9
	dD = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[58])))
	if bJ == dC {
		goto aQ
	}
	dE = m.G10
	if bJ != dE {
		goto aR
	}
aQ:
	dF = Fn3361(m, aJ, bK)
	a = m.M
	f = dF
aS:
	t = 69
	if f != 0 {
		goto aT
	}
	h = 0
	l = t
a:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	if h == ah {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(C)+92))
	n = *(*int32)(unsafe.Add(a, uint32(ck)))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = aR
	if n == aR {
		goto aU
	}
	ec = m.G5
	if n != ec {
		goto aV
	}
aU:
	if n == 0 {
		goto A
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cp = 0
	U = cp
	V = cp
	cq = aR
aW:
	Fn3341(m, C, b+44, b+40, b+36)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
W:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cq
	if ai == ct {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if U == 0 {
		goto D
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak == 0 {
		goto X
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if ed == D {
		goto X
	}
	ee = m.Env.PyException_SetTraceback(m, ak, D)
	a = m.M
X:
	al = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = ak
	if al == 0 {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if D == 0 {
		goto G
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto G
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	q = C
	u = l
	goto v
aR:
	dG = m.Env.PyObject_GetItem(m, aJ, bK)
	a = m.M
	f = dG
	goto aS
aT:
	dH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[59])))
	dI = m.G5
	if O != dI {
		goto aX
	}
	dJ = m.G5
	if f != dJ {
		goto g
	}
	P = 1
h:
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
	if P == 0 {
		S = ad
		goto aY
	}
	bP = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[55])))
	aM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[60])))
	dU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aM, dU)
	a = m.M
	if Q == 0 {
		goto aZ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		k = Q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ + 1
	k = Q
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dZ = m.G32
	if dY == dZ {
		goto a0
	}
	bX = b + 20
	R = k
	A = 0
	bY = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d0
	g = Fn3260(m, R, bX, bY)
	a = m.M
	if A == 0 {
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	aP = 0
	if g == aP {
		h = aP
		l = t
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b3 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	d1 = m.G26
	if g == d1 {
		goto ab
	}
	d2 = m.G14
	if g == d2 {
		goto ab
	}
	d3 = m.G5
	if g != d3 {
		goto a3
	}
ab:
	d4 = m.G26
	b5 = base.B2i32(g == d4)
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto ac
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	if b5 != 0 {
		goto a5
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = d5
aY:
	b8 = m.Env.PyThreadState_Get(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if S == 0 {
		goto ad
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if d6 == B {
		goto ad
	}
	d7 = m.Env.PyException_SetTraceback(m, S, B)
	a = m.M
ad:
	af = *(*int32)(unsafe.Add(a, uint32(b8)+88))
	*(*int32)(unsafe.Add(a, uint32(b8)+88)) = S
	if af == 0 {
		goto I
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	if ae == 0 {
		goto J
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if B == 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	h = ag
	l = 71
	goto a
a6:
	dS = m.Env.PyUnicode_Equal(m, f, O)
	a = m.M
	P = base.B2i32(dS != 0)
	goto h
g:
	j = m.Env.PyObject_RichCompare(m, f, O, int32(2))
	a = m.M
	if j == 0 {
		h = f
		l = t
		goto a
	}
	dN = m.G26
	if j == dN {
		goto ae
	}
	dO = m.G14
	if j == dO {
		goto ae
	}
	dP = m.G5
	if j != dP {
		goto a7
	}
ae:
	dQ = m.G26
	aL = base.B2i32(j == dQ)
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto af
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if 0 <= aL {
		P = aL
		goto h
	}
	h = f
	l = t
	goto a
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = m.G25
	if aK == dK {
		goto g
	}
	dL = m.G27
	if aK != dL {
		goto a9
	}
	if f != O {
		goto g
	}
	P = 1
	goto h
a9:
	dM = m.G33
	if aK != dM {
		goto g
	}
	if f != O {
		goto a6
	}
	P = 1
	goto h
a7:
	dR = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aL = dR
	goto a8
a5:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cf != 0 {
		goto ba
	}
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg + 39610
	d8 = m.G43
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, cg+10711, b)
	a = m.M
	ch = aP
bb:
	h = ch
	l = 70
	goto a
aZ:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto ag
	}
	dV = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bR, dW)
	a = m.M
	if dX != 0 {
		goto bc
	}
	h = 0
	l = t
	goto a
ag:
	bS = Fn3233(m, aM)
	a = m.M
	if bS != 0 {
		k = bS
		goto Z
	}
	h = 0
	l = t
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
a0:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bT + 1
bd:
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU + 1
be:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto ah
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	bX = b + 16
	R = aN
	A = aO
	bY = 2
	goto a1
a3:
	b4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= b4 {
		b5 = b4
		goto a4
	}
	h = g
	l = t
	goto a
ba:
	aQ = 0
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn3266(m, cf, aQ, aQ, eb)
	a = m.M
	ch = aQ
	goto bb
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cn {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cn + 1
bf:
	T = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if T != 0 {
		goto bg
	}
	aT = 0
ai:
	U = aT
	V = aS
	cq = n
	goto aW
bg:
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		aT = T
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = co + 1
	aT = T
	goto ai
}
func Fn4295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, V, q, r, u, W, X, d, i, Y, Z, aa, j, v int32
	var f, w, k, x, ab, y, z, l, ac, n, ad, ae, af, A, B, ag int32
	var C, D, E, F, G, e, H, ah, s, ai, I, aj, o, J, K, g int32
	var L, N, O, P, Q, R, c, p, S, T, h int32
	var ak int64
	_, _, _ = aa, ac, af
	t = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	V = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == t {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 52754
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107899
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+107279, b)
	a = m.M
a:
	G = m.G1
	Fn4167(m, G+52734, 32, G+843)
	a = m.M
	h = 0
c:
	m.G0 = b + 80
	return h
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		h = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		h = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn4167(m, L+52734, 32, L+843)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = g
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
m:
	ah = m.G2
	s = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	I = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	o = Fn4298(m, ah+2227, ai, e, I, I, aj)
	a = m.M
	if o == 0 {
		g = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = o
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = o
		R = e
		goto h
	}
	c = o
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+152))
	C = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if C != 0 {
		e = C
		goto i
	}
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		g = D
		goto d
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	g = F
	goto d
n:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	w = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	if x < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ab != 68 {
		goto j
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63]))) = z
	l = *(*int32)(unsafe.Add(a, uint32(y+947124+z<<2)+572))
	base.MemoryFill(m, l, int32(0), int32(68))
	ac = m.Env.PyObject_Init(m, l, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	e = l
	goto i
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto e
g:
	W = m.G1
	X = Fn4296(m, l3, l1+l2<<2, b+64, b+76, l2, q, W+52754)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 52754
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+107279, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
}
func Fn4925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, du, b, dv, aD, aE, bi, dw, dx, r, al, dy, dz, dA, am, bj int32
	var e, bk, bl, dB, aF, dC, R, bm, an, dD, dE, dF, bn, bo, bp, dG int32
	var dH, dI, bq, j, dJ, dK, aG, aH, br, bs, bt, bu, bv, S, E, bw int32
	var bx, F, by, bz, bA, bB, bC, dL, aI, dM, T, bD, bE, dN, dO, dP int32
	var bF, G, bG, bH, bI, bJ, bK, dQ, aJ, dR, U, bL, bM, dS, dT, dU int32
	var bN, k, dV, dW, aK, aL, bO, bP, bQ, bR, H, V, bS, bT, bU, I int32
	var bV, bW, bX, bY, g, aM, bZ, b0, dX, dY, f, c, b1, b2, aN, b3 int32
	var b4, dZ, d0, d1, ao, b5, b6, b7, b8, b9, d2, d3, d4, ca, cb, cc int32
	var cd, ce, aO, J, ap, aP, d5, d6, d, cf, cg, ch, ci, d7, aQ, d8 int32
	var W, cj, ck, d9, ea, eb, cl, l, ec, cm, ed, cn, ee, ef, h, co int32
	var cp, cq, eg, aR, eh, X, cr, cs, ei, ej, ek, ct, n, el, cu, em int32
	var cv, en, eo, i, cw, cx, cy, ep, aS, eq, Y, cz, cA, er, es, et int32
	var cB, o, eu, cC, ev, cD, ew, ex, p, cE, cF, ey, ez, eA, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, K, cS, cT, cU, aT, cV int32
	var cW, cX, cY, aU, cZ, c0, c1, L, aV, aW, aq, c2, eB, c3, eC, eD int32
	var c4, c5, c6, c7, c8, c9, aX, ar, aY, aZ, a0, a1, a2, da, db, as int32
	var at, au, av, aw, ax, dc, dd, N, O, P, s, Q, Z, aa, ab, ac int32
	var ad, ae, de, df, t, u, v, w, x, dg, dh, di, y, z, A, B int32
	var dj, a3, a4, a5, a6, a7, a8, a9, ba, bb, dk, bc, dl, bd, be, bf int32
	var bg, dm, af, ag, ah, ai, ay, az, aA, aB, dn, do, C, D, q, dp int32
	var dq, aC, dr, ds, dt, aj, ak int32
	var eE int64
	_, _, _ = dA, dF, d4
	bh = 0
	du = m.G0
	b = du - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	dv = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	if l3 == bh {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto b
	}
	if aD == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an + 47526
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an + 107899
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, an+107279, b+16)
	a = m.M
b:
	dt = m.G1
	Fn4659(m, dt+47499, 154, dt+1823)
	a = m.M
	aj = 0
	ak = b
e:
	m.G0 = ak + 80
	return aj
f:
	if C == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if aC == 0 {
		aj = D
		ak = q
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dr {
		aj = D
		ak = q
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ds
	if ds != 0 {
		aj = D
		ak = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aj = D
	ak = q
	goto e
u:
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dn {
		C = ay
		D = az
		q = aA
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = do
	if do != 0 {
		C = ay
		D = az
		q = aA
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	C = ay
	D = az
	q = aA
	goto f
g:
	if ai == 0 {
		C = af
		D = ag
		q = ah
		goto f
	}
	ay = af
	az = ag
	aA = ah
	aB = ai
	goto u
v:
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dm
	if dm != 0 {
		af = bc
		ag = bd
		ah = be
		ai = bf
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	af = bc
	ag = bd
	ah = be
	ai = bf
	goto g
w:
	dk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dk {
		af = a7
		ag = a8
		ah = a9
		ai = ba
		goto g
	}
	bc = a7
	dl = dk
	bd = a8
	be = a9
	bf = ba
	bg = bb
	goto v
x:
	if a6 == 0 {
		af = a3
		ag = a4
		ah = b
		ai = a5
		goto g
	}
	a7 = a3
	a8 = a4
	a9 = b
	ba = a5
	bb = a6
	goto w
a:
	dj = m.G1
	Fn4659(m, dj+47499, B, dj+1823)
	a = m.M
	a3 = y
	a4 = 0
	a5 = z
	a6 = A
	goto x
l:
	di = 0
	y = e
	z = di
	A = di
	B = 157
	goto a
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = m.G32
	if dJ == dK {
		goto am
	}
	bv = b + 76
	S = j
	E = 0
	bw = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bx = 0
	F = Fn4655(m, S, bv, bw, bx)
	a = m.M
	if E == bx {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if F == 0 {
		goto l
	}
	bC = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[68])))
	aI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[69])))
	dM = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aI, dM)
	a = m.M
	if T == 0 {
		goto ao
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		G = T
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bD + 1
	G = T
z:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if F == G {
		goto ap
	}
	L = e
	aV = 0
	aW = 0
aq:
	aq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aq != 0 {
		goto ar
	}
	y = L
	z = aV
	A = aW
	B = 162
	goto a
as:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto at
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bp, dH)
	a = m.M
	if dI == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bq = Fn4666(m, aF)
	a = m.M
	if bq == 0 {
		goto l
	}
	j = bq
	goto m
au:
	if r == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
o:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
av:
	bl = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[68])))
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[70])))
	dC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aF, dC)
	a = m.M
	if R == 0 {
		goto as
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		j = R
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm + 1
	j = R
	goto m
s:
	if l2 != 1 {
		goto al
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	e = am
	goto o
t:
	dw = m.G1
	dx = Fn4926(m, l3, l1+l2<<2, b+72, b+68, l2, aD, dw+47526)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dx < 0 {
		goto au
	}
	if l2 != 0 {
		e = r
		goto o
	}
	if r != 0 {
		e = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 47526
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 107899
	dy = m.G16
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, al+107279, b+48)
	a = m.M
	goto b
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	goto t
am:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = br + 1
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bs + 1
az:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	bv = b + 72
	S = aG
	E = aH
	bw = 2
	goto an
h:
	if u == 0 {
		y = t
		z = v
		A = w
		B = x
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		y = t
		z = v
		A = w
		B = x
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh != 0 {
		y = t
		z = v
		A = w
		B = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = t
	z = v
	A = w
	B = x
	goto a
p:
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		t = Z
		u = aa
		v = ab
		w = ac
		x = ae
		goto h
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		t = Z
		u = aa
		v = ab
		w = ac
		x = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	t = Z
	u = aa
	v = ab
	w = ac
	x = ae
	goto h
c:
	if s == 0 {
		goto aA
	}
	Z = N
	aa = O
	ab = P
	ac = s
	ad = s
	ae = Q
	goto p
D:
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		N = as
		O = at
		P = au
		s = av
		Q = ax
		goto c
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dd
	if dd != 0 {
		N = as
		O = at
		P = au
		s = av
		Q = ax
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	N = as
	O = at
	P = au
	s = av
	Q = ax
	goto c
E:
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		goto F
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	if a1 == 0 {
		N = aX
		O = aY
		P = aZ
		s = a0
		Q = a2
		goto c
	}
	as = aX
	at = aY
	au = aZ
	av = a0
	aw = a1
	ax = a2
	goto D
G:
	c9 = 0
	aX = e
	ar = c5
	aY = c6
	aZ = c9
	a0 = c9
	a1 = c7
	a2 = c8
	goto E
H:
	c4 = 0
	c5 = F
	c6 = c4
	c7 = c4
	c8 = 157
	goto G
ao:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aB
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bE, dO)
	a = m.M
	if dP == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bF = Fn4666(m, aI)
	a = m.M
	if bF == 0 {
		goto H
	}
	G = bF
	goto z
ap:
	bK = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[68])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[71])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aJ, dR)
	a = m.M
	if U == 0 {
		goto aC
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		k = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bL + 1
	k = U
I:
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = m.G32
	if dV == dW {
		goto aD
	}
	H = 0
	V = k
	bS = b + 76
	bT = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bU = 0
	I = Fn4655(m, V, bS, bT, bU)
	a = m.M
	if H == bU {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
J:
	if I == 0 {
		goto i
	}
	g = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if g != 0 {
		goto aF
	}
	aM = 0
	Z = e
	aa = aM
	ab = aM
	ac = aM
	ad = I
	ae = 158
	goto p
K:
	y = e
	z = c1
	A = 0
	B = 158
	goto a
i:
	c1 = 0
	goto K
aC:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aG
	}
	dS = m.G20
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bM, dT)
	a = m.M
	if dU == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bN = Fn4666(m, aJ)
	a = m.M
	if bN == 0 {
		goto i
	}
	k = bN
	goto I
aD:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bO + 1
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bP + 1
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	H = aL
	V = aK
	bS = b + 72
	bT = 2
	goto aE
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	f = m.T0[dY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if f == 0 {
		goto aJ
	}
	c = m.Env.PySequence_List(m, g)
	a = m.M
	if c == 0 {
		c5 = g
		c6 = 0
		c7 = f
		c8 = 158
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto N
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
aK:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= aO {
		goto aL
	}
	aU = 0
P:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto Q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	L = f
	aV = aU
	aW = c
	goto aq
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	if b3 == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto d
	}
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = Fn4694(m, b4, d0)
	a = m.M
	if d1 == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = b5
	if ao == b5 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
d:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9 + 29282
	d2 = m.G34
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, b9+56102, b)
	a = m.M
	c1 = b8
	goto K
aL:
	J = 0
	ap = aO
	aP = aO<<2 + -4
aM:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap <= d5 {
		goto aN
	}
	aU = J
	goto P
S:
	Z = f
	aa = cX
	ab = d
	ac = c
	ad = c
	ae = cY
	goto p
T:
	cX = 0
	cY = 160
	goto S
U:
	as = f
	at = cW
	au = d
	av = c
	aw = h
	ax = 160
	goto D
V:
	cW = 0
	goto U
W:
	aX = f
	ar = i
	aY = cV
	aZ = d
	a0 = c
	a1 = h
	a2 = 160
	goto E
X:
	cV = 0
	goto W
j:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto aO
	}
	N = f
	O = 0
	P = d
	s = c
	Q = 161
	goto c
aP:
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
aN:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(d6+aP)))
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
aQ:
	if J == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	ci = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[68])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[72])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aQ, d8)
	a = m.M
	if W == 0 {
		goto aR
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		l = W
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cj + 1
	l = W
aa:
	ec = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[73])))
	ed = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if cn == 0 {
		goto aS
	}
	ee = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, l, cm)
	a = m.M
	h = ee
aT:
	if h != 0 {
		goto aU
	}
	cX = l
	cY = 160
	goto S
aR:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto aV
	}
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, ck, ea)
	a = m.M
	if eb == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	cl = Fn4666(m, aQ)
	a = m.M
	if cl == 0 {
		goto T
	}
	l = cl
	goto aa
aS:
	ef = m.Env.PyObject_GetAttr(m, l, cm)
	a = m.M
	h = ef
	goto aT
aU:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cq = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[68])))
	aR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[72])))
	eh = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aR, eh)
	a = m.M
	if X == 0 {
		goto aW
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		n = X
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
	n = X
ac:
	el = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[74])))
	em = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cv == 0 {
		goto aX
	}
	en = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, n, cu)
	a = m.M
	i = en
aY:
	if i == 0 {
		cW = n
		goto U
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cy = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[68])))
	aS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[72])))
	eq = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aS, eq)
	a = m.M
	if Y == 0 {
		goto aZ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		o = Y
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cz + 1
	o = Y
ae:
	eu = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[75])))
	ev = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cD == 0 {
		goto a0
	}
	ew = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, o, cC)
	a = m.M
	p = ew
a1:
	if p == 0 {
		cV = o
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	ey = m.Env.PyObject_IsInstance(m, d, h)
	a = m.M
	if ey != 0 {
		goto ag
	}
	ez = m.Env.PyObject_IsInstance(m, d, i)
	a = m.M
	if ez != 0 {
		goto ag
	}
	eA = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto aj
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	if eA != 0 {
		goto j
	}
	if ap < 2 {
		aU = d
		goto P
	}
	J = d
	ap = ap + -1
	aP = aP + -4
	goto aM
aW:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto a2
	}
	ei = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, cs, ej)
	a = m.M
	if ek == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ct = Fn4666(m, aR)
	a = m.M
	if ct == 0 {
		goto V
	}
	n = ct
	goto ac
aX:
	eo = m.Env.PyObject_GetAttr(m, n, cu)
	a = m.M
	i = eo
	goto aY
aZ:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto a3
	}
	er = m.G20
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, cA, es)
	a = m.M
	if et == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cB = Fn4666(m, aS)
	a = m.M
	if cB == 0 {
		goto X
	}
	o = cB
	goto ae
a0:
	ex = m.Env.PyObject_GetAttr(m, o, cC)
	a = m.M
	p = ex
	goto a1
ag:
	goto aP
aO:
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = f
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = d
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cU <= 1073741823) {
		ay = f
		az = K
		aA = b
		aB = d
		goto u
	}
	aT = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		bc = f
		dl = aT
		bd = K
		be = b
		bf = d
		bg = c
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a7 = f
	a8 = K
	a9 = b
	ba = d
	bb = c
	goto w
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c2 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = L
	eB = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < c3 {
		goto a7
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = c3 + 1
a7:
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = eD
	a3 = L
	a4 = aq
	a5 = aV
	a6 = aW
	goto x
aA:
	t = N
	u = O
	v = P
	w = 0
	x = Q
	goto h
}
func Fn5957(m *base.Module) int32 {
	a := m.M
	var J, b, s, k, d, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, t, l, av, aw, ax, ay, u int32
	var e, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, v, f, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, w, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, x, h, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, y, c, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, z, n int32
	var de, df, dg, dh, A, i, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, B, j, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, C, o, ei, ej, ek, el, D, E, F, q int32
	var G, r, H, I, p int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	J = m.G0
	b = J - 256
	m.G0 = b
	s = -1
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		p = s
		goto b
	}
	d = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	em = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = em
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	en = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = en
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	eo = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	t = Fn5982(m, b+88, b+96, au, at, as, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = t
	if t == 0 {
		goto a
	}
	l = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	ep = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	u = Fn5982(m, b+80, b+96, aw, ax, ay, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	eq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eq
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	er = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	es = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	v = Fn5982(m, b+72, b+96, a4, a3, a2, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	et = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = et
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eu
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	ev = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	w = Fn5982(m, b+64, b+96, bA, bz, by, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	ew = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ew
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	ex = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ex
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(ey, int64(32))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	ez = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ez
	x = Fn5982(m, b+56, b+96, b5, b4, b3, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	eA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eA
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	eB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eB
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	eC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	y = Fn5982(m, b+48, b+96, cB, cA, cz, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))) = y
	if y == 0 {
		goto a
	}
	c = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	eD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eD
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	eE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eE
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	eF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eF
	z = Fn5982(m, b+40, b+96, dd, dc, db, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	eG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	df = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	A = Fn5982(m, b+32, b+96, df, dg, dh, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = di
	eH = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eH
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	eI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eI
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dG
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(eJ, int64(32))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	eK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	B = Fn5982(m, b+24, b+96, dM, dL, dK, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141]))) = B
	if B == 0 {
		goto a
	}
	j = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dN
	eL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eL
	dO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dP
	eM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eM
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
	eN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(eN, int64(32))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	eg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	eO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	C = Fn5982(m, b+16, b+96, eh, eg, ef, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	eP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	ej = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	D = Fn5982(m, b+8, b+96, ej, ek, el, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 256
	return p
c:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn8106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cH, b, aM, Z, aN, cI, cJ, e, i, H, aa, aO, cK, cL, cM int32
	var cN, cO, aP, aQ, ab, cP, cQ, cR, cS, aR, aS, cT, ac, cU, B, aT int32
	var aU, cV, cW, cX, aV, j, cY, aW, cZ, aX, c0, c1, g, aY, ad, aZ int32
	var a0, a1, c2, ae, c3, C, a2, a3, c4, c5, c6, a4, s, c7, c8, af int32
	var ag, a5, a6, a7, a8, x, t, a9, ba, ah, c9, da, u, bb, db, bc int32
	var bd, be, bf, bg, bh, bi, bj, I, ai, bk, bl, bm, bn, bo, aj, dc int32
	var bp, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, J, bq, K, do int32
	var dp, dq, ak, dr, br, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var L, v, n, al, bs, bt, bu, bv, bw, dD, am, dE, D, bx, by, dF int32
	var dG, dH, an, N, dI, bz, dJ, bA, dK, dL, k, bB, O, ao, bC, bD int32
	var bE, dM, dN, ap, aq, bF, bG, bH, bI, bJ, y, E, bK, bL, dO, dP int32
	var c, bM, bN, bO, bP, ar, as, bQ, bR, at, dQ, bS, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, P, bT, f, d2, bU, d3, bV, d4, d5 int32
	var w, au, d, bW, bX, av, d6, bY, bZ, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, Q, aw, ax, ay, ei, R, az, b0, h, ej, ek, b1 int32
	var el, em, b2, b3, b4, b5, b6, z, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, aA, aB, aC, cj, aD, aE, aF, aG, aH, o, p, A int32
	var q, F, r, S, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, aI int32
	var en, aJ, T, aK, cv, l, U, cw, cx, V, cy, cz, W, cA, cB, X int32
	var cC, cD, Y, cE, cF, cG, G int32
	var eo, ep int64
	_, _, _ = cO, cS, dq
	aL = 0
	cH = m.G0
	b = cH - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aM = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	if l3 == aL {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	aN = 0
	cI = m.G1
	cJ = Fn8089(m, l3, l1+l2<<2, b+80, b+64, aN, Z, cI+57060)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cJ < aN {
		goto ae
	}
	if e != 0 {
		goto af
	}
	aa = b + 80
u:
	aO = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 57060
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, aO+97391, b+48)
	a = m.M
ae:
	if e == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto f
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	cG = m.G1
	Fn8042(m, cG+57046, 80, cG+1882)
	a = m.M
	G = 0
d:
	m.G0 = b + 112
	return G
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto h
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		G = l
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		G = l
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		G = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = l
	goto d
v:
	if 1073741823 < aJ {
		l = T
		goto b
	}
	cv = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cv
	if cv != 0 {
		l = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	l = T
	goto b
w:
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = en
	T = 0
	aK = aI
	goto v
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	cu = m.G1
	Fn8042(m, cu+57046, F, cu+1882)
	a = m.M
	if A != 0 {
		aI = A
		goto w
	}
	l = 0
	goto b
o:
	o = aD
	p = aE
	A = 0
	q = aF
	F = aG
	r = aH
	goto c
p:
	cj = 0
	aD = aA
	aE = cj
	aF = cj
	aG = aB
	aH = aC
	goto o
x:
	aA = 0
	aB = ch
	aC = ci
	goto p
y:
	ch = 83
	ci = 0
	goto x
z:
	aA = g
	aB = 86
	aC = 0
	goto p
A:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = m.G33
	if ak != dr {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		v = i
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
	v = i
B:
	n = Fn8107(m, b+108, v)
	a = m.M
	if n != 0 {
		goto ah
	}
	aA = v
	aB = 89
	aC = 0
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 57060
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 29282
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, K+107279, b+16)
	a = m.M
	goto a
ai:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[151])))
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[152])))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ac, cU)
	a = m.M
	if B == aR {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		j = B
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aT + 1
	j = B
C:
	cY = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[153])))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if aX == 0 {
		goto ak
	}
	c0 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, j, aW)
	a = m.M
	g = c0
al:
	aY = 83
	if g != 0 {
		goto am
	}
	ad = 0
	aD = ad
	aE = j
	aF = ad
	aG = aY
	aH = ad
	goto o
s:
	if l2 != 0 {
		goto t
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 57060
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, ab+97391, b)
	a = m.M
	goto a
af:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i == 0 {
		aa = b + 80 | 4
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H != 0 {
		goto ai
	}
	aa = b + 80 | 8
	goto u
aj:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto an
	}
	cV = m.G20
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aU, cW)
	a = m.M
	if cX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aV = Fn8044(m, ac)
	a = m.M
	if aV == 0 {
		goto y
	}
	j = aV
	goto C
ak:
	c1 = m.Env.PyObject_GetAttr(m, j, aW)
	a = m.M
	g = c1
	goto al
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[151])))
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[154])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c2, ae, c3)
	a = m.M
	if C == 0 {
		goto ao
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		s = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
	s = C
E:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = m.G32
	if c7 == c8 {
		goto ap
	}
	x = g
	t = 0
	a9 = b + 80 | 4
	ba = -2147483648
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ah = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = da
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[157])))
	if u == 0 {
		bk = x
		bl = s
		bm = t
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bb + 1
as:
	db = m.Env.PyObject_Vectorcall(m, x, a9, ba, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	if t == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I != 0 {
		goto at
	}
	ai = 0
	bk = ai
	bl = ai
	bm = ai
ar:
	aD = bk
	aE = bl
	aF = bm
	aG = aY
	aH = 0
	goto o
ao:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto au
	}
	c4 = m.G20
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a3, c5)
	a = m.M
	if c6 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a4 = Fn8044(m, ae)
	a = m.M
	if a4 == 0 {
		goto z
	}
	s = a4
	goto E
ap:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	x = af
	t = ag
	a9 = b + 80
	ba = 1
	goto aq
at:
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G33
	if aj != dc {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	goto A
ax:
	dd = m.G27
	if aj != dd {
		goto az
	}
	de = m.G27
	df = *(*int32)(unsafe.Add(a, uint32(de)+44))
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	J = dg
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	if J != 0 {
		goto A
	}
	bq = m.G1
	Fn8042(m, bq+57046, 89, bq+1882)
	a = m.M
	l = 0
	goto b
az:
	dh = m.G25
	if aj == dh {
		di = m.G25
		dj = *(*int32)(unsafe.Add(a, uint32(di)+44))
		dk = m.T0[dj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		J = dk
		goto K
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[158])))
	dn = m.Env.PyObject_Format(m, e, dm)
	a = m.M
	J = dn
	goto K
ag:
	ds = m.G27
	if ak != ds {
		goto aA
	}
	dt = m.G27
	du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	L = dv
L:
	if L != 0 {
		v = L
		goto B
	}
	ch = 89
	ci = 0
	goto x
aA:
	dw = m.G25
	if ak == dw {
		dx = m.G25
		dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
		dz = m.T0[dy].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		L = dz
		goto L
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[158])))
	dC = m.Env.PyObject_Format(m, i, dB)
	a = m.M
	L = dC
	goto L
ah:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	bw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[151])))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[159])))
	dE = *(*int32)(unsafe.Add(a, uint32(am)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dD, am, dE)
	a = m.M
	if D == 0 {
		goto aB
	}
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bx + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	N = D
aD:
	dI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[160])))
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bA == 0 {
		goto aE
	}
	dK = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, N, bz)
	a = m.M
	k = dK
aF:
	bB = 90
	if k != 0 {
		goto aG
	}
	O = 0
	o = O
	p = O
	A = n
	q = O
	F = bB
	r = O
	goto c
O:
	cg = m.G1
	Fn8042(m, cg+57046, 90, cg+1882)
	a = m.M
	aI = n
	goto w
aB:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	dF = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, by, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto O
P:
	an = Fn8044(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	if an == 0 {
		goto O
	}
	N = an
	goto aD
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aE:
	dL = m.Env.PyObject_GetAttr(m, N, bz)
	a = m.M
	k = dL
	goto aF
aG:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	dM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = m.G32
	if dM == dN {
		goto aI
	}
	bJ = b + 80 | 4
	y = bE
	E = k
	bK = -2147483645
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	bL = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	c = Fn8069(m, E, bJ, bK)
	a = m.M
	if y == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	ar = 0
	if c != 0 {
		goto aK
	}
	as = 0
	o = as
	p = as
	A = n
	q = ar
	F = bB
	r = as
	goto c
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bG + 1
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	bJ = b + 80
	y = aq
	E = ap
	bK = 4
	goto aJ
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G33
	if at != dQ {
		goto aN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		f = c
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
	f = c
U:
	d2 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[163])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bV == 0 {
		goto aO
	}
	d4 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, H, bU)
	a = m.M
	w = d4
aP:
	au = 91
	if w != 0 {
		goto aQ
	}
	aw = 0
	ax = au
	ay = f
V:
	o = aw
	p = 0
	A = c
	q = ar
	F = ax
	r = ay
	goto c
W:
	o = 0
	p = cf
	A = c
	q = ar
	F = au
	r = f
	goto c
e:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	el = *(*int32)(unsafe.Add(a, uint32(f)+8))
	em = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b3 = 25
	b4 = 31
	b5 = 2
	b6 = 7
	z = Fn8101(m, b+80, el+em+1, b2<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(b2)>>(uint(b5)%32))&b6|(b1<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(b1)>>(uint(b5)%32))&b6))
	a = m.M
	if z == 0 {
		cf = h
		goto W
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if cd <= 1073741823 {
		goto aR
	}
	l = z
	goto b
aa:
	if 1073741823 < az {
		h = R
		goto e
	}
	b0 = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		h = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = R
	goto e
aS:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	R = Q
	az = ei
	goto aa
aN:
	dR = m.G27
	if at != dR {
		goto aT
	}
	dS = m.G27
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = dU
ab:
	if P != 0 {
		f = P
		goto U
	}
	bT = 0
	aw = bT
	ax = 91
	ay = bT
	goto V
aT:
	dV = m.G25
	if at == dV {
		dW = m.G25
		dX = *(*int32)(unsafe.Add(a, uint32(dW)+44))
		dY = m.T0[dX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = dY
		goto ab
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[158])))
	d1 = m.Env.PyObject_Format(m, c, d0)
	a = m.M
	P = d1
	goto ab
aO:
	d5 = m.Env.PyObject_GetAttr(m, H, bU)
	a = m.M
	w = d5
	goto aP
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d = Fn8069(m, w, b+80|4, -2147483648)
	a = m.M
	if d == 0 {
		cf = w
		goto W
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto ac
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = m.G33
	if av != d6 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY <= 1073741823 {
		goto aV
	}
	h = d
	goto e
aU:
	d7 = m.G27
	if av != d7 {
		goto aW
	}
	d8 = m.G27
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+44))
	ea = m.T0[d9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = ea
ad:
	if Q != 0 {
		goto aS
	}
	aw = d
	ax = au
	ay = f
	goto V
aV:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	R = d
	az = bZ
	goto aa
aW:
	eb = m.G25
	if av == eb {
		ec = m.G25
		ed = *(*int32)(unsafe.Add(a, uint32(ec)+44))
		ee = m.T0[ed].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		Q = ee
		goto ad
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[158])))
	eh = m.Env.PyObject_Format(m, d, eg)
	a = m.M
	Q = eh
	goto ad
aR:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	aJ = ce
	T = z
	aK = z
	goto v
}
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, cF, b, aD, aE, g, aF, ae, af, aG, ag, aH, ah, aI, aJ, aK int32
	var cG, aL, cH, aM, aN, ai, aj, cI, ak, al, t, u, cJ, cK, cL, cM int32
	var aO, am, aP, an, aQ, ao, aR, F, cN, cO, cP, ap, n, G, aS, aT int32
	var cQ, cR, c, aU, aV, aW, w, cS, aq, o, cT, aX, ar, aY, as, aZ int32
	var cU, p, d, f, a0, cV, a1, cW, cX, a2, at, cY, cZ, c0, c1, a3 int32
	var a4, x, c2, c3, H, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, q, bj, c4, I, r, i, c5, bk, c6, c7, c8, c9, da int32
	var au, bl, av, bm, db, bn, aw, bo, dc, dd, ax, bp, e, bq, br, de int32
	var df, J, bs, bt, bu, bv, bw, bx, K, by, bz, bA, bB, L, bC, bD int32
	var bE, N, bF, bG, bH, bI, bJ, bK, y, bL, h, ay, dg, bM, bN, az int32
	var bO, z, bP, aA, bQ, A, B, bR, bS, bT, bU, O, bV, bW, bX, bY int32
	var bZ, b0, v, P, Q, dh, di, R, b1, b2, b3, b4, b5, b6, aB, j int32
	var k, b7, S, b8, b9, ca, cb, cc, cd, l, C, T, ce, cf, U, cg int32
	var ch, ci, cj, ck, dj, cl, cm, aC, V, cn, s, W, co, cp, X, cq int32
	var cr, Y, cs, ct, cu, cv, D, Z, dk, dl, dm, aa, cw, cx, ab, cy int32
	var cz, ac, cA, cB, cC, cD, cE, E int32
	var dn, do int64
	_, _, _ = cP, di, dm
	ad = 0
	cF = m.G0
	b = cF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aD = 3
	if aD < l2 {
		goto aa
	}
	aE = aD
ab:
	g = m.Env.PyTuple_FromArray(m, l1+12, aE+-3)
	a = m.M
	if g == 0 {
		E = ad
		goto c
	}
	aF = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = do
	if l3 == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto K
	}
	if ae == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
ad:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
ac:
	aJ = 3
	if l2 < aJ {
		goto ai
	}
	aK = aJ
aj:
	cG = m.G1
	aL = 0
	cH = Fn8404(m, l3, l1+l2<<2, b+64, 0, b+88, aK, ae, cG+37438, aL)
	a = m.M
	if cH < aL {
		goto K
	}
	if 2 < l2 {
		goto d
	}
	aM = 3
	aN = l2 & aM
	if aN == aM {
		al = l2
		goto ak
	}
	ai = b + 88 + l2<<2
	aj = 0
al:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cI == 0 {
		goto am
	}
	ak = aj + 1
	if aN^ak != 3 {
		ai = ai + 4
		aj = ak
		goto al
	}
	al = l2 + ak
ak:
	if uint32(l2) < 3 {
		goto d
	}
	t = al
	u = b + 88 + al<<2
an:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cJ == 0 {
		D = t
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cK != 0 {
		goto ao
	}
	D = t + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 37438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29282
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Z+107279, b+32)
	a = m.M
K:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa == 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= cC {
		goto L
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	cE = m.G1
	Fn8167(m, cE+37413, 92, cE+1010)
	a = m.M
	E = ad
c:
	m.G0 = b + 128
	return E
aa:
	aE = l2
	goto ab
ap:
	D = t + 2
	goto e
aq:
	D = t + 3
	goto e
am:
	D = l2 + aj
	goto e
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
ar:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483647), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto M
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	if c != 0 {
		goto as
	}
	l = aW
	C = 94
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto p
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ck = m.G1
	Fn8167(m, ck+37413, C, ck+1010)
	a = m.M
	if c != 0 {
		goto at
	}
	s = 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= cu {
		E = s
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		E = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = s
	goto c
J:
	if l2 < 3 {
		goto au
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	goto d
ai:
	aK = l2
	goto aj
ao:
	cL = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cL == 0 {
		goto ap
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cM == 0 {
		goto aq
	}
	aO = t + 4
	if aO != 3 {
		t = aO
		u = u + 16
		goto an
	}
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 37438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29282
	cN = m.G16
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, F+107279, b)
	a = m.M
	goto f
N:
	if 1073741823 < aC {
		s = V
		goto h
	}
	cn = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		s = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = V
	goto h
a:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl <= 1073741823 {
		goto ay
	}
	s = c
	goto h
O:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aq = cS
az:
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	if o == 0 {
		goto aA
	}
	cT = m.G5
	if o != cT {
		goto aB
	}
aA:
	aX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aX != 0 {
		aq = aX
		goto az
	}
	ar = 0
	p = ar
	d = ar
	f = ar
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cV)+64))
	if a1 == 0 {
		goto aE
	}
	cW = m.G1
	cX = m.Env.Py_EnterRecursiveCall(m, cW+14230)
	a = m.M
	if cX != 0 {
		goto i
	}
	a2 = 0
	at = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, ap, g, a2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at == a2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	x = at
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto P
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto Q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if H == 0 {
		goto aH
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto R
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if d == 0 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto t
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if f == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto a
	}
	goto O
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aY + 1
aI:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ + 1
aJ:
	cU = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	d = as
	f = cU
	goto aC
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	bj = *(*int32)(unsafe.Add(a, uint32(w)+88))
	c4 = m.G20
	I = 96
	if bj == q {
		j = q
		k = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c4)))
	if r == i {
		goto v
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c5)+84))
	if bk&67108864 == 0 {
		goto aK
	}
	c6 = Fn8414(m, r, i)
	a = m.M
	ax = c6
S:
	if ax == 0 {
		j = q
		k = I
		goto b
	}
v:
	bp = m.G1
	Fn8167(m, bp+37413, 96, bp+1010)
	a = m.M
	Fn8415(m, w, b+124, b+116, b+120)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + 1
aL:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, df, b+64, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto T
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if J == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto V
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto W
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(w)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = p
	if N == 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto z
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if f == 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK == 0 {
		goto O
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto j
aE:
	a3 = 0
	a4 = m.Env.PyObject_Call(m, ap, g, a3)
	a = m.M
	if a4 == a3 {
		goto i
	}
	x = a4
	goto aG
aF:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY != 0 {
		goto i
	}
	cZ = m.G1
	c0 = m.G24
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetString(m, c1, cZ+53532)
	a = m.M
	goto i
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto j
b:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	S = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = p
	if S == 0 {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto B
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if f == 0 {
		l = j
		C = k
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		l = j
		C = k
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		l = j
		C = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	C = k
	goto g
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < c8 {
		goto k
	}
	if -1 < bk {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if c9&1073741824 == 0 {
		goto k
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if da&64 == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if au == 0 {
		goto aO
	}
	bl = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bl < 1 {
		j = q
		k = I
		goto b
	}
	av = au + 16
	bm = bl
aP:
	db = *(*int32)(unsafe.Add(a, uint32(av)))
	if db == i {
		goto v
	}
	bn = bm + -1
	if bn == 0 {
		j = q
		k = I
		goto b
	}
	av = av + 4
	bm = bn
	goto aP
k:
	dd = m.Env.PyErr_GivenExceptionMatches(m, r, i)
	a = m.M
	ax = dd
	goto S
aO:
	aw = r
aQ:
	if aw == 0 {
		goto aR
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if bo != i {
		aw = bo
		goto aQ
	}
	goto v
aR:
	dc = m.G23
	ax = base.B2i32(i == dc)
	goto S
aN:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(y)+92))
	h = *(*int32)(unsafe.Add(a, uint32(bL)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = ay
	if h == ay {
		goto aS
	}
	dg = m.G5
	if h != dg {
		goto aT
	}
aS:
	if h == 0 {
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto C
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	bQ = 0
	A = bQ
	B = bQ
	bR = ay
aU:
	Fn8415(m, y, b+112, b+108, b+104)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	bU = *(*int32)(unsafe.Add(a, uint32(y)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	if O == 0 {
		goto D
	}
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto D
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	if B == 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		goto E
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY
	if bY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if A == 0 {
		goto F
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto F
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b0
	if b0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto Y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if dh == v {
		goto Y
	}
	di = m.Env.PyException_SetTraceback(m, Q, v)
	a = m.M
Y:
	R = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = Q
	if R == 0 {
		goto G
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto H
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	j = e
	k = 98
	goto b
aT:
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bO + 1
aV:
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if z != 0 {
		goto aW
	}
	aA = 0
Z:
	A = aA
	B = az
	bR = h
	goto aU
aW:
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		aA = z
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bP + 1
	aA = z
	goto Z
at:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = dj
	V = 0
	goto N
ay:
	cm = cl + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	aC = cm
	V = c
	goto N
}
func Fn9202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, b, aO, cL, ap, aq, aP, ar, aQ, as, cM, cN, u, cO, aa, aR int32
	var ab, aS, cP, aT, cQ, ac, aU, at, B, aV, cR, ad, aW, au, cS, aX int32
	var cT, C, cU, aY, aZ, cV, cW, cX, a0, a1, ae, a2, a3, a4, af, a5 int32
	var D, E, a6, ag, a7, cY, a8, a9, F, cZ, c0, ba, bb, bc, bd, be int32
	var c, bf, bg, v, G, c1, c2, c3, av, ah, d, c4, e, c5, bh, c6 int32
	var aw, c7, bi, j, c8, c9, da, db, dc, ai, bj, bk, dd, H, ax, bl int32
	var ay, bm, bn, bo, bp, I, bq, az, aA, aB, de, df, aC, br, dg, dh int32
	var J, K, di, dj, dk, dl, dm, dn, do, w, L, dp, dq, bs, bt, dr int32
	var bu, ds, bv, k, bw, dt, aD, bx, aE, by, bz, bA, du, aF, dv, N int32
	var bB, bC, dw, dx, dy, bD, g, bE, dz, aG, dA, O, bF, bG, dB, dC int32
	var dD, bH, x, dE, dF, aH, aI, bI, bJ, bK, bL, bM, P, y, bN, dG int32
	var dH, f, bO, bP, bQ, bR, bS, bT, bU, Q, bV, dI, dJ, dK, dL, s int32
	var dM, bW, dN, bX, dO, dP, bY, aj, bZ, b0, dQ, aJ, dR, R, b1, b2 int32
	var dS, dT, dU, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, l, dV, dW int32
	var aK, aL, cd, ce, cf, cg, ch, S, z, ci, cj, ck, cl, cm, cn, n int32
	var o, co, T, U, cp, cq, cr, cs, ak, dX, ct, dY, dZ, al, d0, d1 int32
	var V, aM, cu, cv, W, cw, am, cx, d2, d3, t, cy, d4, d5, cz, aN int32
	var cA, cB, X, d6, d7, d8, d9, p, Y, q, r, cC, i, h, cD, cE int32
	var an, cF, cG, ao, cH, cI, Z int32
	var ea, cJ int64
	var A float64
	_, _, _ = cU, cX, cZ
	cK = m.G0
	b = cK - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aO = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	ea = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ea
	if l3 == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap <= -1 {
		goto e
	}
	if ap == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 72562
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29282
	cU = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto Y
	}
	aY = C + 7868
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 0 {
		goto aa
	}
	aZ = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, C+107279, b)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ae == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	a4 = m.G1
	Fn8953(m, a4+72552, 555, a4+1770)
	a = m.M
	Z = 0
f:
	m.G0 = b + 64
	return Z
n:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[171])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[172])))
	if a7 < 1 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if cY != 16 {
		goto w
	}
	a8 = m.G1
	a9 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[172]))) = a9
	F = *(*int32)(unsafe.Add(a, uint32(a8+991316+a9<<2)+2688))
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	cZ = m.Env.PyObject_Init(m, F, ag)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	c = F
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bg + 1
ae:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G < 1073741824 {
		goto af
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	ah = c2
o:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah&16777216 == 0 {
		goto ag
	}
	c4 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[173])))
	c5 = m.G5
	if e == c5 {
		goto x
	}
	if d == e {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = m.G25
	if bh != c6 {
		goto ah
	}
	A = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aw) {
		goto ai
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(A, base.F64_convert_i32_s(c7*(1-aw&3))) == 0 {
		goto a
	}
	t = e
g:
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cy {
		cz = t
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cy + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[173])))
	cz = d5
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cA {
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cB
	if cB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a:
	X = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174])))
	d7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[175])))
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[176])))
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[177])))
	p = Fn8937(m, X+860208, 0, d6, c, d7, d8, d9)
	a = m.M
	if p != 0 {
		goto ak
	}
	q = c
	r = 597
b:
	cC = m.G1
	Fn8953(m, cC+72552, r, cC+1770)
	a = m.M
	i = q
	h = 0
c:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ao == 0 {
		Z = h
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		Z = h
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		Z = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Z = h
	goto f
h:
	a5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	D = af
	E = a5
	goto n
al:
	if u == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
t:
	switch l2 {
	case 0:
		goto am
	case 1:
		at = 0
		goto z
	case 2:
		goto an
	default:
		goto X
	}
u:
	as = 0
	cM = m.G1
	cN = Fn9114(m, l3, l1+l2<<2, b+32, as, b+24, l2, ap, cM+72562, as)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cN < as {
		goto al
	}
	if u != 0 {
		ab = u
		goto ao
	}
	cO = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[178])))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = aa
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aS != 0 {
		D = ab
		E = aS
		goto n
	}
	cP = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aT {
		af = ab
		goto h
	}
	cQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aT + 1
	af = ab
	goto h
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	goto u
W:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aP {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aP + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	goto v
A:
	cS = m.G14
	aX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aX {
		af = au
		goto h
	}
	cT = m.G14
	*(*int32)(unsafe.Add(a, uint32(cT))) = aX + 1
	af = au
	goto h
am:
	cR = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[178])))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	au = ad
	goto A
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if at != 0 {
		D = B
		E = at
		goto n
	}
	au = B
	goto A
an:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	at = ac
	goto z
Y:
	aY = C + 8549
	goto Z
aa:
	aZ = 0
	goto ab
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+152))
	ba = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, ag, 0)
	a = m.M
	if ba != 0 {
		c = ba
		goto ac
	}
	bb = 555
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		q = bc
		r = bb
		goto b
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	q = be
	r = bb
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(c3)+84))
	if G == 1073741823 {
		ah = av
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	if G != 0 {
		ah = av
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ah = av
	goto o
B:
	if cx == 0 {
		goto a
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[173])))
	t = d3
	goto g
i:
	cx = int32(uint32(am) >> 31)
	goto B
q:
	if W == 0 {
		goto a
	}
	if H&2 != 0 {
		goto av
	}
	cw = W
aw:
	am = cw
	goto i
j:
	dX = m.G5
	if ak == dX {
		goto a
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ
	al = 594
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	V = Fn8941(m, d1, b+36, -2147483647)
	a = m.M
	if V == ct {
		q = c
		r = al
		goto b
	}
	aM = 0
	Fn8986(m, V, aM, aM, aM)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		q = c
		r = al
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		q = c
		r = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = c
	r = al
	goto b
C:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L < 1073741824 {
		goto ax
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dq = m.G58
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp != dq {
		ak = bs
		goto j
	}
	k = bs
D:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
ay:
	dt = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[178])))
	bx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bx {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bx + 1
az:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	by = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	bA = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[176])))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[180])))
	dv = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, du, aF, dv)
	a = m.M
	if N == 0 {
		goto aA
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		g = N
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
	g = N
F:
	bE = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[176])))
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[181])))
	dA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aG, dA)
	a = m.M
	if O == 0 {
		goto aB
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		x = O
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
	x = O
G:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dF = m.G32
	if dE == dF {
		goto aC
	}
	bM = b + 32 | 4
	P = g
	y = 0
	bN = -2147483644
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	dG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dG
	f = Fn8941(m, P, bM, bN)
	a = m.M
	if y == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	if f == 0 {
		goto k
	}
	bU = 590
	Q = m.G1
	bV = 0
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[182])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[175])))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[176])))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	s = Fn8937(m, Q+860192, bV, dI, c, dJ, dK, dL)
	a = m.M
	if s == bV {
		n = f
		o = bU
		goto d
	}
	dM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[184])))
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	if bX == 0 {
		goto aE
	}
	dO = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, f, bW, s)
	a = m.M
	bY = dO
aF:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if bY < 0 {
		goto aG
	}
	if 1073741823 < aj {
		goto J
	}
	bZ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	b0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[176])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[185])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aJ, dR)
	a = m.M
	if R == 0 {
		goto aH
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		l = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b1 + 1
	l = R
K:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G32
	if dV == dW {
		goto aI
	}
	ch = b + 36
	S = l
	z = 0
	ci = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	cj = Fn8941(m, S, ch, ci)
	a = m.M
	if z == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	if cj != 0 {
		T = f
		U = cj
		goto aK
	}
	n = f
	o = 591
d:
	co = m.G1
	Fn8953(m, co+72552, o, co+1770)
	a = m.M
	T = n
	U = 0
aK:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto M
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if T == 0 {
		i = c
		h = U
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		i = c
		h = U
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		i = c
		h = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	i = c
	h = U
	goto c
aL:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = dn - do
	goto q
ag:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K < 1073741824 {
		goto aM
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if dj == 0 {
		goto N
	}
	goto C
l:
	if 0 <= J {
		cx = J
		goto B
	}
	q = c
	r = 583
	goto b
x:
	dg = m.Env.PyObject_RichCompare(m, d, e, int32(0))
	a = m.M
	dh = Fn9178(m, dg)
	a = m.M
	J = dh
	goto l
ah:
	dd = m.G27
	if bh != dd {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != ax {
		goto aN
	}
	I = int32(uint32(H) >> 3)
aO:
	if I == 0 {
		goto a
	}
	if I == 1 {
		goto aL
	}
	bq = I<<2 + 8
	az = e + bq
	aA = d + bq
	aB = I
aP:
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	df = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = de - df
	if uint32(aB) < 2 {
		W = aC
		goto q
	}
	br = -4
	if aC == 0 {
		az = az + br
		aA = aA + br
		aB = aB + -1
		goto aP
	}
	W = aC
	goto q
ai:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto aQ
	}
	if base.F64_lt(A, float64(0)) != 0 {
		t = e
		goto g
	}
	goto a
aQ:
	bi = aw & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto aR
	}
	if 1 < uint32(bi) {
		goto a
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		t = e
		goto g
	}
aS:
	j = m.Env.PyObject_RichCompare(m, d, e, int32(0))
	a = m.M
	if j != 0 {
		goto aT
	}
	q = c
	r = 583
	goto b
aR:
	if bi == 0 {
		t = e
		goto g
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aS
aT:
	c8 = m.G26
	if j == c8 {
		goto O
	}
	c9 = m.G14
	if j == c9 {
		goto O
	}
	da = m.G5
	if j != da {
		goto aU
	}
O:
	db = m.G26
	ai = base.B2i32(j == db)
aV:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		J = ai
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		J = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	J = ai
	goto l
aU:
	dc = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ai = dc
	goto aV
aN:
	bl = 3
	ay = H & bl
	bm = ax & bl
	if !(uint32(ay) <= uint32(bm)) {
		am = -1
		goto i
	}
	if !(uint32(bm) <= uint32(ay)) {
		am = 1
		goto i
	}
	bn = 3
	bo = int32(uint32(H) >> (uint(bn) % 32))
	bp = (bo - int32(uint32(ax)>>(uint(bn)%32))) * (1 - ay)
	if bp != 0 {
		am = bp
		goto i
	}
	I = bo
	goto aO
N:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = dm
	goto j
aM:
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+64))
	if K == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if dl != 0 {
		goto C
	}
	goto N
ax:
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
	bt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	if L != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	dr = m.G58
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != dr {
		ak = bu
		goto j
	}
	k = bu
	goto D
Q:
	ds = m.G58
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != ds {
		ak = bv
		goto j
	}
	k = bv
	goto D
k:
	n = 0
	o = 589
	goto d
aA:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aW
	}
	dw = m.G20
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bC, dx)
	a = m.M
	if dy == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bD = Fn8951(m, aF)
	a = m.M
	if bD == 0 {
		goto k
	}
	g = bD
	goto F
R:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	n = ca
	o = cc
	goto d
S:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	b8 = 0
	b9 = 589
	if b7 != 0 {
		n = b8
		o = b9
		goto d
	}
	ca = b8
	cb = g
	cc = b9
	goto R
aB:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aX
	}
	dB = m.G20
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bG, dC)
	a = m.M
	if dD == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bH = Fn8951(m, aG)
	a = m.M
	if bH == 0 {
		goto S
	}
	x = bH
	goto G
aC:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bJ + 1
aZ:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	bM = b + 32
	P = aH
	y = aI
	bN = 5
	goto aD
aE:
	dP = m.Env.PyObject_SetAttr(m, f, bW, s)
	a = m.M
	bY = dP
	goto aF
aG:
	if 1073741823 < aj {
		n = f
		o = bU
		goto d
	}
	b4 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	b5 = 590
	if b4 == 0 {
		ca = f
		cb = s
		cc = b5
		goto R
	}
	n = f
	o = b5
	goto d
aH:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto U
	}
	dS = m.G20
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, b2, dT)
	a = m.M
	if dU != 0 {
		goto a0
	}
	n = f
	o = 591
	goto d
U:
	b3 = Fn8951(m, aJ)
	a = m.M
	if b3 != 0 {
		l = b3
		goto K
	}
	n = f
	o = 591
	goto d
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aI:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cd {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cd + 1
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ce + 1
a2:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	ch = b + 32
	S = aK
	z = aL
	ci = 3
	goto aJ
av:
	cw = 0 - W
	goto aw
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= Y {
		i = c
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
	if Y == 1073741823 {
		i = c
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		i = c
		h = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = c
	h = p
	goto c
}
func Fn10249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, co, b, R, S, T, al, U, am, V, an, W, ao, X, ap, Y int32
	var cp, cq, aq, cr, z, ar, A, as, cs, at, ct, au, B, cu, cv, av int32
	var cw, cx, cy, Z, cz, aa, ab, aw, ax, C, ay, az, aA, D, aB, aC int32
	var ac, ad, ae, aD, af, aE, cA, E, aF, ag, cB, aG, cC, aH, ah, cD int32
	var aI, cE, cF, t, cG, aJ, aK, cH, cI, cJ, p, q, r, aL, c, aM int32
	var cK, cL, j, aN, aO, cM, aP, cN, aQ, cO, cP, aR, aS, aT, cQ, aU int32
	var cR, aV, cS, cT, aW, cU, aX, cV, aY, cW, cX, aZ, cY, a0, cZ, a1 int32
	var c0, c1, c2, c3, a2, a3, c4, a4, c5, a5, c6, c7, c8, c9, a6, a7 int32
	var da, ai, db, u, a8, a9, dc, dd, de, ba, g, df, bb, dg, bc, dh int32
	var di, bd, be, bf, bg, dj, aj, dk, v, bh, bi, dl, dm, dn, bj, h int32
	var do, bk, dp, bl, dq, dr, bm, bn, bo, bp, ds, ak, dt, w, bq, br int32
	var du, dv, dw, bs, i, dx, bt, dy, bu, dz, dA, bv, bw, bx, dB, dC int32
	var k, dD, by, dE, bz, dF, dG, bA, bB, bC, dH, dI, l, dJ, bD, dK int32
	var bE, dL, dM, bF, bG, bH, dN, dO, n, dP, bI, dQ, bJ, dR, dS, bK int32
	var bL, bM, dT, dU, o, dV, bN, dW, bO, dX, dY, bP, bQ, bR, dZ, bS int32
	var d0, bT, d1, d2, d3, d4, bU, bV, bW, bX, e, f, bY, bZ, d, b0 int32
	var s, F, b1, b2, G, b3, b4, H, b5, b6, I, b7, b8, J, b9, ca int32
	var cb, K, d5, d6, d7, L, cc, cd, N, ce, cf, O, cg, ch, P, ci int32
	var cj, Q, ck, cl, cm, x int32
	var cn, d8, d9, ea int64
	_, _, _ = cG, cJ, d7
	y = 0
	co = m.G0
	b = co - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	R = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if l3 == y {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	cG = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aJ = t + 7868
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 2 {
		goto S
	}
	aK = 5
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, t+107279, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	cm = m.G1
	Fn10121(m, cm+86634, 274, cm+1036)
	a = m.M
	x = 0
e:
	m.G0 = b + 128
	return x
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29282
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, K+107279, b+32)
	a = m.M
	goto f
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
U:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aM = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	j = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if j != 0 {
		goto V
	}
	d = 282
a:
	b0 = m.G1
	Fn10121(m, b0+86634, d, b0+1036)
	a = m.M
	s = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b8
	if b8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		x = s
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b9 {
		x = s
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ca
	if ca != 0 {
		x = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = s
	goto e
o:
	aa = 1
	switch l2 + -2 {
	case 0:
		aC = aa
		ac = y
		ad = 0
		goto x
	case 1:
		az = aa
		aA = y
		goto y
	case 2:
		ax = aa
		goto z
	case 3:
		goto W
	default:
		goto P
	}
p:
	Y = 0
	cp = m.G1
	cq = Fn10222(m, l3, l1+l2<<2, b+64, Y, b+96, l2, S, cp+87756, Y)
	a = m.M
	if cq < Y {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq != 0 {
		A = aq
		goto X
	}
	cr = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[189])))
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	A = z
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		B = as
		goto Z
	}
	cs = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < at {
		goto aa
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	B = au
Z:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cu != 0 {
		goto ab
	}
	cv = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < av {
		goto ac
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = av + 1
ac:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
ab:
	if 1 < uint32(l2) {
		p = B
		q = A
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cy == 0 {
		cb = l2
		goto u
	}
	Z = l2 + 1
	if Z == 2 {
		p = B
		q = A
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if cz == 0 {
		cb = Z
		goto u
	}
	p = B
	q = A
	goto c
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto p
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto q
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto r
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto s
O:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto t
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	if ad != 0 {
		ag = ad
		goto ak
	}
	cA = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[189])))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	ag = E
ak:
	if ac != 0 {
		ah = ac
		goto am
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto an
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
an:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	ah = aH
am:
	if aC == 0 {
		p = ah
		q = ag
		goto c
	}
	cD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aI {
		goto ao
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI + 1
ao:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cF
	p = ah
	q = ag
	goto c
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	aC = az
	ac = aA
	ad = D
	goto x
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ay + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	az = ax
	aA = C
	goto y
W:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	ax = 0
	goto z
Q:
	aJ = t + 8549
	goto R
S:
	aK = 2
	goto T
V:
	cM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[192])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if aQ == 0 {
		goto as
	}
	cO = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, j)
	a = m.M
	aR = cO
at:
	if 0 <= aR {
		goto au
	}
	e = j
	f = 282
b:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		d = f
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = f
	goto a
as:
	cP = m.Env.PyObject_SetAttr(m, c, aP, j)
	a = m.M
	aR = cP
	goto at
au:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cQ = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[193])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if aV == 0 {
		goto av
	}
	cS = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, q)
	a = m.M
	aW = cS
aw:
	if 0 <= aW {
		goto ax
	}
	d = 283
	goto a
av:
	cT = m.Env.PyObject_SetAttr(m, c, aU, q)
	a = m.M
	aW = cT
	goto aw
ax:
	cU = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[194])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if aY == 0 {
		goto ay
	}
	cW = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, p)
	a = m.M
	aZ = cW
az:
	if 0 <= aZ {
		goto aA
	}
	d = 284
	goto a
ay:
	cX = m.Env.PyObject_SetAttr(m, c, aX, p)
	a = m.M
	aZ = cX
	goto az
aA:
	cY = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[195])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if a1 == 0 {
		goto aB
	}
	c0 = m.G5
	c1 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, c0)
	a = m.M
	a2 = c1
aC:
	a3 = 292
	if a2 < 0 {
		d = a3
		goto a
	}
	c4 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[196])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if a5 == 0 {
		goto aD
	}
	c6 = m.G5
	c7 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, c6)
	a = m.M
	a6 = c7
aE:
	if a6 < 0 {
		d = a3
		goto a
	}
	a7 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[197])))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[198])))
	db = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, da, ai, db)
	a = m.M
	if u == 0 {
		goto aF
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		g = u
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a8 + 1
	g = u
B:
	df = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[199])))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dg)+76))
	if bc == 0 {
		goto aG
	}
	dh = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, g)
	a = m.M
	bd = dh
aH:
	if 0 <= bd {
		goto aI
	}
	e = g
	f = 295
	goto b
aB:
	c2 = m.G5
	c3 = m.Env.PyObject_SetAttr(m, c, a0, c2)
	a = m.M
	a2 = c3
	goto aC
aD:
	c8 = m.G5
	c9 = m.Env.PyObject_SetAttr(m, c, a4, c8)
	a = m.M
	a6 = c9
	goto aE
aF:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto C
	}
	dc = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a9, dd)
	a = m.M
	if de != 0 {
		goto aJ
	}
	d = 295
	goto a
C:
	ba = Fn10124(m, ai)
	a = m.M
	if ba != 0 {
		g = ba
		goto B
	}
	d = 295
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aG:
	di = m.Env.PyObject_SetAttr(m, c, bb, g)
	a = m.M
	bd = di
	goto aH
aI:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bg = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[197])))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[198])))
	dk = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aj, dk)
	a = m.M
	if v == 0 {
		goto aK
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		h = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bh + 1
	h = v
E:
	do = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[200])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bl == 0 {
		goto aL
	}
	dq = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, h)
	a = m.M
	bm = dq
aM:
	if 0 <= bm {
		goto aN
	}
	e = h
	f = 296
	goto b
aK:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto F
	}
	dl = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bi, dm)
	a = m.M
	if dn != 0 {
		goto aO
	}
	d = 296
	goto a
F:
	bj = Fn10124(m, aj)
	a = m.M
	if bj != 0 {
		h = bj
		goto E
	}
	d = 296
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aL:
	dr = m.Env.PyObject_SetAttr(m, c, bk, h)
	a = m.M
	bm = dr
	goto aM
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bp = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[197])))
	ak = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[198])))
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ak, dt)
	a = m.M
	if w == 0 {
		goto aP
	}
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		i = w
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bq + 1
	i = w
H:
	dx = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[201])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dy)+76))
	if bu == 0 {
		goto aQ
	}
	dz = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, c, bt, i)
	a = m.M
	bv = dz
aR:
	if 0 <= bv {
		goto aS
	}
	e = i
	f = 297
	goto b
aP:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto I
	}
	du = m.G20
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, br, dv)
	a = m.M
	if dw != 0 {
		goto aT
	}
	d = 297
	goto a
I:
	bs = Fn10124(m, ak)
	a = m.M
	if bs != 0 {
		i = bs
		goto H
	}
	d = 297
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aQ:
	dA = m.Env.PyObject_SetAttr(m, c, bt, i)
	a = m.M
	bv = dA
	goto aR
aS:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[198])))
	k = Fn10102(m, dC)
	a = m.M
	if k == 0 {
		d = 299
		goto a
	}
	dD = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[202])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bz == 0 {
		goto aU
	}
	dF = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, k)
	a = m.M
	bA = dF
aV:
	if 0 <= bA {
		goto aW
	}
	e = k
	f = 299
	goto b
aU:
	dG = m.Env.PyObject_SetAttr(m, c, by, k)
	a = m.M
	bA = dG
	goto aV
aW:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[198])))
	l = Fn10102(m, dI)
	a = m.M
	if l == 0 {
		d = 300
		goto a
	}
	dJ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[203])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bE == 0 {
		goto aX
	}
	dL = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, l)
	a = m.M
	bF = dL
aY:
	if 0 <= bF {
		goto aZ
	}
	e = l
	f = 300
	goto b
aX:
	dM = m.Env.PyObject_SetAttr(m, c, bD, l)
	a = m.M
	bF = dM
	goto aY
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[198])))
	n = Fn10102(m, dO)
	a = m.M
	if n == 0 {
		d = 301
		goto a
	}
	dP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[204])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bJ == 0 {
		goto a0
	}
	dR = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, c, bI, n)
	a = m.M
	bK = dR
a1:
	if 0 <= bK {
		goto a2
	}
	e = n
	f = 301
	goto b
a0:
	dS = m.Env.PyObject_SetAttr(m, c, bI, n)
	a = m.M
	bK = dS
	goto a1
a2:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[198])))
	o = Fn10102(m, dU)
	a = m.M
	if o == 0 {
		d = 302
		goto a
	}
	dV = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[205])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dW)+76))
	if bO == 0 {
		goto a3
	}
	dX = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, o)
	a = m.M
	bP = dX
a4:
	if 0 <= bP {
		goto a5
	}
	e = o
	f = 302
	goto b
a3:
	dY = m.Env.PyObject_SetAttr(m, c, bN, o)
	a = m.M
	bP = dY
	goto a4
a5:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	dZ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[206])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d0)+76))
	if bT == 0 {
		goto a6
	}
	d1 = m.G5
	d2 = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, bS, d1)
	a = m.M
	bU = d2
a7:
	if 0 <= bU {
		goto a8
	}
	d = 303
	goto a
a6:
	d3 = m.G5
	d4 = m.Env.PyObject_SetAttr(m, c, bS, d3)
	a = m.M
	bU = d4
	goto a7
a8:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		s = bV
		goto w
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	s = bX
	goto w
}
func Fn10313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, c, ar, cu, ab, ac, as, ad, at, ae, cv, cw, au, cx, J, av int32
	var af, cy, K, cz, cA, cB, L, aw, ax, N, ay, ag, ah, az, cC, O int32
	var aA, d, b, aB, cD, aC, cE, aD, cF, A, cG, aE, aF, aG, cH, cI int32
	var cJ, P, aH, aI, aJ, cK, B, aK, aL, aM, cL, cM, aN, cN, aO, cO int32
	var cP, i, cQ, G, cR, cS, ai, cT, cU, cV, aP, s, cW, cX, cY, cZ int32
	var c0, aj, aQ, aR, aS, c1, H, aT, aU, c2, ak, aV, c3, c4, c5, aW int32
	var c6, aX, c7, c8, l, c9, da, db, dc, aY, aZ, a0, a1, a2, a3, dd int32
	var de, a4, a5, a6, df, a7, dg, a8, dh, di, C, al, a9, ba, dj, dk int32
	var dl, bb, dm, bc, dn, bd, do, dp, u, be, bf, bg, bh, dq, bi, dr int32
	var bj, ds, dt, am, bk, bl, e, du, bm, dv, bn, dw, dx, n, bo, bp int32
	var dy, dz, f, bq, an, br, bs, bt, dA, dB, dC, dD, bu, bv, dE, dF int32
	var dG, dH, bw, bx, by, bz, dI, dJ, Q, bA, bB, bC, bD, dK, bE, dL int32
	var bF, dM, dN, D, bG, bH, dO, dP, bI, dQ, bJ, dR, dS, t, bK, ao int32
	var bL, E, v, bM, bN, bO, bP, dT, bQ, dU, bR, dV, dW, bS, bT, bU int32
	var dX, bV, dY, bW, dZ, d0, o, d1, d2, d3, d4, bX, bY, bZ, b0, b1 int32
	var b2, d5, d6, R, b3, b4, b5, b6, b7, b8, b9, S, T, ca, cb, q int32
	var r, cc, U, V, W, F, w, x, y, z, cd, ce, cf, cg, ch, ci int32
	var cj, ck, h, g, j, cl, d7, X, ap, Y, aq, cm, k, p, cn, co int32
	var Z, cp, cq, aa, cr, cs, I int32
	var d8 int64
	_, _, _ = cB, cG, cJ
	ct = m.G0
	c = ct - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ar = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cu
	d8 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d8
	if l3 == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto l
	}
	if ab == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 98849
	cG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Z
	}
	aE = A + 7868
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE
	if l2 < 1 {
		goto ab
	}
	aF = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	if l2 < 1 {
		goto ad
	}
	aG = A + 29282
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, A+107279, c)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if P == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	aJ = m.G1
	Fn10121(m, aJ+98824, 705, aJ+1036)
	a = m.M
	I = 0
f:
	m.G0 = c + 80
	return I
t:
	aK = 709
	if B == 0 {
		q = d
		r = aK
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	cL = m.G5
	if B == cL {
		goto af
	}
	cM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[194])))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aO == 0 {
		goto ag
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, b, aN)
	a = m.M
	i = cO
ah:
	if i == 0 {
		q = d
		r = aK
		goto b
	}
	cQ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[211])))
	cR = m.G5
	if G != cR {
		goto ai
	}
	cS = m.G5
	if i != cS {
		goto g
	}
	H = 1
h:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if H == 0 {
		goto aj
	}
af:
	c2 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[210])))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		k = ak
		p = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[210])))
	k = c4
	p = d
c:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto w
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aa == 0 {
		I = k
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		I = k
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs
	if cs != 0 {
		I = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = k
	goto f
ak:
	cK = m.Env.PyObject_GetAttr(m, b, aC)
	a = m.M
	B = cK
	goto t
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
al:
	cD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[192])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aD == 0 {
		goto ak
	}
	cF = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, aC)
	a = m.M
	B = cF
	goto t
q:
	switch l2 + -1 {
	case 0:
		ag = 0
		goto x
	case 1:
		goto am
	default:
		goto Y
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if L == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
r:
	ae = 0
	cv = m.G1
	cw = Fn10222(m, l3, l1+l2<<2, c+56, ae, c+72, l2, ab, cv+98849, ae)
	a = m.M
	if cw < ae {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if au != 0 {
		af = au
		goto an
	}
	cx = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[209])))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = J
	af = J
an:
	if l2 != 0 {
		d = af
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cy != 0 {
		d = af
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K + 98849
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K + 8549
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K + 107899
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+107279, c+32)
	a = m.M
	goto l
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	goto r
X:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	goto s
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ah
	if ag != 0 {
		d = ag
		goto i
	}
	cC = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[209])))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	d = O
	goto i
am:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = N
	ag = N
	goto x
Z:
	aE = A + 8549
	goto aa
ab:
	aF = 1
	goto ac
ad:
	aG = A + 107899
	goto ae
y:
	if 1073741823 < ap {
		k = X
		p = Y
		goto c
	}
	cm = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		k = X
		p = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	k = X
	p = Y
	goto c
a:
	cl = m.G1
	Fn10121(m, cl+98824, j, cl+1036)
	a = m.M
	if g != 0 {
		goto au
	}
	k = 0
	p = h
	goto c
z:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	h = ch
	g = ci
	j = ck
	goto a
j:
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	if y == 0 {
		h = w
		g = x
		j = z
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cf {
		h = w
		g = x
		j = z
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cg
	if cg != 0 {
		h = w
		g = x
		j = z
		goto a
	}
	ch = w
	ci = x
	cj = y
	ck = z
	goto z
k:
	F = U
	w = d
	x = V
	y = 0
	z = W
	goto j
b:
	cc = m.G1
	Fn10121(m, cc+98824, r, cc+1036)
	a = m.M
	k = 0
	p = q
	goto c
aj:
	c5 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[202])))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aX == 0 {
		goto av
	}
	c7 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, b, aW)
	a = m.M
	l = c7
aw:
	if l != 0 {
		goto ax
	}
	q = d
	r = 711
	goto b
ag:
	cP = m.Env.PyObject_GetAttr(m, b, aN)
	a = m.M
	i = cP
	goto ah
ay:
	c1 = m.Env.PyUnicode_Equal(m, i, G)
	a = m.M
	H = base.B2i32(c1 != 0)
	goto h
g:
	aP = 709
	s = m.Env.PyObject_RichCompare(m, i, G, int32(2))
	a = m.M
	if s != 0 {
		goto az
	}
	U = i
	V = 0
	W = aP
	goto k
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cT = m.G25
	if ai == cT {
		goto g
	}
	cU = m.G27
	if ai != cU {
		goto aA
	}
	if i != G {
		goto g
	}
	H = 1
	goto h
aA:
	cV = m.G33
	if ai != cV {
		goto g
	}
	if i != G {
		goto ay
	}
	H = 1
	goto h
az:
	cW = m.G26
	if s == cW {
		goto B
	}
	cX = m.G14
	if s == cX {
		goto B
	}
	cY = m.G5
	if s != cY {
		goto aB
	}
B:
	cZ = m.G26
	aj = base.B2i32(s == cZ)
aC:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aS = 0
	if aj < aS {
		U = i
		V = aS
		W = aP
		goto k
	}
	H = aj
	goto h
aB:
	c0 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aj = c0
	goto aC
av:
	c8 = m.Env.PyObject_GetAttr(m, b, aW)
	a = m.M
	l = c8
	goto aw
ax:
	c9 = m.G26
	if l == c9 {
		goto D
	}
	da = m.G14
	if l == da {
		goto D
	}
	db = m.G5
	if l != db {
		goto aD
	}
D:
	dc = m.G26
	a0 = base.B2i32(l == dc)
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if a0 == 0 {
		goto aF
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	a4 = m.Env.PyObject_VectorcallMethod(m, de, c+56, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
F:
	if a4 != 0 {
		k = a4
		p = d
		goto c
	}
	q = d
	r = 712
	goto b
aD:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto aE
	}
	U = l
	V = aY
	W = 711
	goto k
aF:
	df = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[204])))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a8 == 0 {
		goto aH
	}
	dh = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, b, a7)
	a = m.M
	C = dh
aI:
	al = 713
	if C == 0 {
		q = d
		r = al
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	dj = m.G5
	if C == dj {
		e = d
		goto o
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[189])))
	bb = Fn10253(m, d, dl)
	a = m.M
	if bb < 0 {
		q = d
		r = al
		goto b
	}
	if bb != 0 {
		goto H
	}
	dm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[204])))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bd == 0 {
		goto aJ
	}
	do = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, b, bc)
	a = m.M
	u = do
aK:
	if u == 0 {
		q = d
		r = al
		goto b
	}
	be = 0
	bf = Fn10275(m, d, u)
	a = m.M
	if be <= bf {
		goto aL
	}
	U = u
	V = be
	W = 713
	goto k
aH:
	di = m.Env.PyObject_GetAttr(m, b, a7)
	a = m.M
	C = di
	goto aI
o:
	du = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[192])))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bn == 0 {
		goto aM
	}
	dw = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, b, bm)
	a = m.M
	n = dw
aN:
	bo = 715
	if n == 0 {
		q = e
		r = bo
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bp + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	f = m.Env.PyObject_VectorcallMethod(m, dz, c+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto p
	}
	an = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		bs = an
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto p
	}
	bs = br
aP:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if f == 0 {
		q = e
		r = bo
		goto b
	}
	dA = m.G26
	if f == dA {
		goto I
	}
	dB = m.G14
	if f == dB {
		goto I
	}
	dC = m.G5
	if f != dC {
		goto aQ
	}
I:
	dD = m.G26
	bv = base.B2i32(f == dD)
aR:
	if bv != 0 {
		goto J
	}
	dE = m.G26
	if e == dE {
		goto K
	}
	dF = m.G14
	if e == dF {
		goto K
	}
	dG = m.G5
	if e != dG {
		goto aS
	}
K:
	dH = m.G26
	bx = base.B2i32(e == dH)
aT:
	if bx == 0 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = by + 1
aU:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bz
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Q = m.Env.PyObject_VectorcallMethod(m, dJ, c+56, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
L:
	if Q != 0 {
		goto aV
	}
	h = e
	g = f
	j = 717
	goto a
H:
	dq = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[204])))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bj == 0 {
		goto aW
	}
	ds = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, b, bi)
	a = m.M
	am = ds
aX:
	if am != 0 {
		goto aY
	}
	q = d
	r = 714
	goto b
aJ:
	dp = m.Env.PyObject_GetAttr(m, b, bc)
	a = m.M
	u = dp
	goto aK
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if bf == 0 {
		e = d
		goto o
	}
	goto H
aW:
	dt = m.Env.PyObject_GetAttr(m, b, bi)
	a = m.M
	am = dt
	goto aX
aY:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	e = am
	goto o
aM:
	dx = m.Env.PyObject_GetAttr(m, b, bm)
	a = m.M
	n = dx
	goto aN
aQ:
	bu = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aR
	}
	h = e
	g = f
	j = 716
	goto a
O:
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		h = e
		g = f
		j = T
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		h = e
		g = f
		j = T
		goto a
	}
	ch = e
	ci = f
	cj = S
	ck = T
	goto z
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b8 <= 1073741823 {
		goto aZ
	}
	k = f
	p = e
	goto c
P:
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto d
J:
	dK = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[204])))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bF == 0 {
		goto a0
	}
	dM = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, b, bE)
	a = m.M
	D = dM
a1:
	if D != 0 {
		goto a2
	}
	h = e
	g = f
	j = 718
	goto a
aS:
	bw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aT
	}
	h = e
	g = f
	j = 716
	goto a
aV:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD == 0 {
		b7 = Q
		goto P
	}
	goto d
a0:
	dN = m.Env.PyObject_GetAttr(m, b, bE)
	a = m.M
	D = dN
	goto a1
a2:
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	dO = m.G5
	if D == dO {
		goto d
	}
	dP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[204])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bJ == 0 {
		goto a3
	}
	dR = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, b, bI)
	a = m.M
	t = dR
a4:
	if t != 0 {
		goto a5
	}
	h = e
	g = f
	j = 719
	goto a
a3:
	dS = m.Env.PyObject_GetAttr(m, b, bI)
	a = m.M
	t = dS
	goto a4
a5:
	bK = 0
	ao = 719
	bL = m.Env.PyObject_Size(m, f)
	a = m.M
	if bL == -1 {
		F = t
		w = e
		x = f
		y = bK
		z = ao
		goto j
	}
	E = m.Env.PyLong_FromSsize_t(m, bL)
	a = m.M
	if E == 0 {
		F = t
		w = e
		x = f
		y = bK
		z = ao
		goto j
	}
	v = Fn10276(m, t, E, 1)
	a = m.M
	if v == 0 {
		F = t
		w = e
		x = f
		y = E
		z = ao
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	dT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[204])))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if bR == 0 {
		goto a6
	}
	dV = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, b, bQ, v)
	a = m.M
	bS = dV
a7:
	if 0 <= bS {
		goto a8
	}
	S = v
	T = 719
	goto O
a6:
	dW = m.Env.PyObject_SetAttr(m, b, bQ, v)
	a = m.M
	bS = dW
	goto a7
a8:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	dX = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[204])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bW == 0 {
		goto a9
	}
	dZ = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, b, bV)
	a = m.M
	o = dZ
ba:
	if o != 0 {
		goto bb
	}
	h = e
	g = f
	j = 720
	goto a
a9:
	d0 = m.Env.PyObject_GetAttr(m, b, bV)
	a = m.M
	o = d0
	goto ba
bb:
	d1 = m.G26
	if o == d1 {
		goto U
	}
	d2 = m.G14
	if o == d2 {
		goto U
	}
	d3 = m.G5
	if o != d3 {
		goto bc
	}
U:
	d4 = m.G26
	bY = base.B2i32(o == d4)
bd:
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
	if bY != 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b1 + 1
be:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b2
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	R = m.Env.PyObject_VectorcallMethod(m, d6, c+56, int32(-2147483647), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	if R != 0 {
		goto bf
	}
	h = e
	g = f
	j = 721
	goto a
bc:
	bX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bX {
		bY = bX
		goto bd
	}
	S = o
	T = 720
	goto O
bf:
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b5 {
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b6
	if b6 != 0 {
		goto d
	}
	b7 = R
	goto P
aZ:
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	X = f
	ap = b9
	Y = e
	aq = f
	goto y
au:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	X = 0
	ap = d7
	Y = h
	aq = g
	goto y
}
func Fn11164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, df, b, dg, aM, aN, a8, aO, dh, di, z, ak, dj, dk, dl, al int32
	var a9, aP, ba, dm, aQ, dn, J, bb, am, do, dp, dq, bc, bd, be, dr int32
	var ds, dt, bf, p, du, bg, dv, bh, dw, dx, n, an, bi, bj, bk, dy int32
	var dz, f, bl, aR, bm, bn, bo, bp, dA, dB, bq, br, ao, bs, dC, bt int32
	var aS, bu, bv, K, dD, dE, dF, dG, bw, bx, by, dH, dI, dJ, ap, bz int32
	var aT, bA, aU, bB, bC, L, N, bD, bE, h, bF, bG, bH, dK, aV, A int32
	var O, bI, dL, dM, bJ, bK, bL, bM, bN, bO, c, d, aW, bP, aq, dN int32
	var P, dO, dP, aX, dQ, dR, dS, dT, bQ, bR, q, dU, dV, dW, dX, dY int32
	var aY, bS, bT, bU, dZ, d0, Q, d1, d2, aZ, d3, d4, d5, bV, r, d6 int32
	var d7, d8, d9, ea, a0, bW, bX, eb, R, bY, bZ, b0, b1, b2, b3, b4 int32
	var S, b5, b6, b7, ec, ed, e, b8, b9, ca, ee, ef, cb, cc, ar, cd int32
	var eg, a1, as, ce, eh, cf, a2, cg, ch, T, ei, ej, ek, el, ci, cj int32
	var ck, em, en, eo, at, cl, au, cm, a3, cn, a4, co, cp, cq, U, V int32
	var W, cr, cs, g, ct, cu, ep, eq, av, B, cv, er, F, es, X, et int32
	var eu, cw, cx, cy, cz, cA, cB, G, o, H, cC, cD, aw, a5, a6, ax int32
	var cE, cF, ev, ew, ex, ey, ez, ay, cG, az, aA, aB, aC, Y, aD, aE int32
	var cH, cI, aF, aG, aH, aI, aJ, aK, cJ, cK, i, j, k, l, cL, cM int32
	var cN, cO, cP, eA, cQ, cR, eB, eC, eD, cS, s, t, u, v, w, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, C, D, I, c1, x, Z, aa, E, ab int32
	var ac, ad, c2, c3, ae, af, ag, ah, ai, c4, c5, c6, c7, c8, c9, da int32
	var db, y, aL, dc, dd, de, aj int32
	var eE int64
	_, _, _, _, _, _, _, _ = dl, dq, dG, dJ, el, eo, ez, eD
	a7 = 0
	df = m.G0
	b = df - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	dg = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
	if l3 == a7 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto b
	}
	if aM == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 51976
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 107899
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, am+107279, b+96)
	a = m.M
b:
	de = m.G1
	Fn10833(m, de+51940, 1049, de+3421)
	a = m.M
	aj = 0
g:
	m.G0 = b + 160
	return aj
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aL == 0 {
		aj = y
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dc {
		aj = y
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dd
	if dd != 0 {
		aj = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aj = y
	goto g
A:
	if ae == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	if ag == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if ah == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	if ai == 0 {
		y = af
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		y = af
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		y = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	y = af
	goto e
f:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	ae = Z
	af = ad
	ag = ab
	ah = ac
	ai = aa
	goto A
c:
	c1 = m.G1
	Fn10833(m, c1+51940, I, c1+3421)
	a = m.M
	x = 0
	if D == x {
		ae = C
		af = x
		ag = x
		ah = x
		ai = x
		goto A
	}
	Z = C
	aa = x
	E = D
	ab = x
	ac = x
	ad = x
	goto f
C:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	C = cX
	D = cZ
	I = c0
	goto c
d:
	if w == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if t == 0 {
		C = s
		D = u
		I = v
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		C = s
		D = u
		I = v
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		C = s
		D = u
		I = v
		goto c
	}
	cX = s
	cY = t
	cZ = u
	c0 = v
	goto C
D:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto E
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	eA = Fn11030(m)
	a = m.M
	if eA != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	cQ = m.G1
	if A != 0 {
		goto ae
	}
	cR = 29282
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cQ + cR
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cQ+56102, b+80)
	a = m.M
ad:
	cS = 0
	s = cS
	t = cS
	u = 0
	v = 1060
	w = A
	goto d
a:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		C = i
		D = k
		I = l
		goto c
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		C = i
		D = k
		I = l
		goto c
	}
	cX = i
	cY = j
	cZ = k
	c0 = l
	goto C
F:
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cJ {
		s = aF
		t = aH
		u = aI
		v = aJ
		w = aK
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cK
	if cK != 0 {
		s = aF
		t = aH
		u = aI
		v = aJ
		w = aK
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	s = aF
	t = aH
	u = aI
	v = aJ
	w = aK
	goto d
s:
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	if aA == 0 {
		s = az
		t = aB
		u = aC
		v = aD
		w = aE
		goto d
	}
	aF = az
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
	aK = aE
	goto F
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
ag:
	b7 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	e = m.Env.PyObject_VectorcallMethod(m, ed, b+152, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if e == 0 {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = m.G13
	if ca == ee {
		goto ai
	}
	ef = m.G11
	if ca != ef {
		goto aj
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cb != 3 {
		T = cb
		goto I
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cd {
		a1 = cc
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd + 1
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = eg
ak:
	as = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ce {
		cf = a1
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ce + 1
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = eh
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cg <= 1073741823 {
		a4 = a2
		co = ar
		cp = cg
		cq = as
		goto J
	}
	U = a2
	V = ar
	W = as
K:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		G = U
		o = V
		H = W
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs == 0 {
		cy = U
		cz = e
		cA = V
		cB = W
		goto L
	}
	G = U
	o = V
	H = W
i:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if cC <= 1073741823 {
		goto am
	}
	Z = c
	aa = G
	E = d
	ab = o
	ac = H
	ad = o
	goto f
j:
	if 1073741823 < S {
		goto h
	}
	b5 = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
M:
	if bU != 0 {
		goto an
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	S = dZ
	goto j
k:
	bR = 1061
	q = m.Env.PyObject_RichCompare(m, c, P, int32(3))
	a = m.M
	if q != 0 {
		goto ao
	}
	i = c
	j = c
	k = d
	l = bR
	goto a
t:
	bQ = m.G1
	Fn10833(m, bQ+51940, 1060, bQ+3421)
	a = m.M
	y = 0
	goto e
u:
	du = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[218])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bh == 0 {
		goto ap
	}
	dw = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, p, bg)
	a = m.M
	n = dw
aq:
	if n != 0 {
		goto ar
	}
	an = 0
	aF = an
	aG = p
	aH = an
	aI = an
	aJ = 1060
	aK = an
	goto F
as:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto at
	}
	dr = m.G20
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, be, ds)
	a = m.M
	if dt == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bf = Fn10840(m, aQ)
	a = m.M
	if bf == 0 {
		goto t
	}
	p = bf
	goto u
au:
	if z == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
v:
	ba = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[216])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[217])))
	dn = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aQ, dn)
	a = m.M
	if J == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		p = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	p = J
	goto u
y:
	if l2 != 1 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	aP = al
	goto v
z:
	aO = 0
	dh = m.G1
	di = Fn11022(m, l3, l1+l2<<2, b+152, aO, b+148, l2, aM, dh+51976, aO)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if di < aO {
		goto au
	}
	if l2 != 0 {
		aP = z
		goto v
	}
	if z != 0 {
		aP = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak + 51976
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak + 107899
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ak+107279, b+128)
	a = m.M
	goto b
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < a8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = a8 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	goto z
ap:
	dx = m.Env.PyObject_GetAttr(m, p, bg)
	a = m.M
	n = dx
	goto aq
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	f = m.Env.PyObject_VectorcallMethod(m, dz, b+152, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto w
	}
	aR = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		bn = aR
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm
ay:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if f == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dA = m.G13
	if bp == dA {
		goto az
	}
	dB = m.G11
	if bp != dB {
		goto aA
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bq != 2 {
		K = bq
		goto O
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bs {
		bt = br
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bs + 1
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = dC
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bu <= 1073741823 {
		aU = aS
		bB = bu
		bC = ao
		goto P
	}
	L = aS
	N = ao
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		c = L
		d = N
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE == 0 {
		bM = L
		bN = f
		bO = N
		goto R
	}
	c = L
	d = N
l:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		aq = aW
		goto aC
	}
	bP = aW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	aq = bP
aC:
	dN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[222])))
	dO = m.G5
	if P != dO {
		goto aD
	}
	dP = m.G5
	if c != dP {
		goto k
	}
	S = aq
	goto j
R:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	c = bM
	d = bO
	goto l
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	dK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	A = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if A != 0 {
		goto aF
	}
	cN = 0
	goto D
T:
	bF = 0
	i = bF
	j = f
	k = bF
	l = 1060
	goto a
aA:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto aE
	}
	goto T
P:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
	L = aU
	N = bC
	goto Q
aG:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= bA {
		L = aT
		N = ap
		goto Q
	}
	aU = aT
	bB = bA
	bC = ap
	goto P
O:
	if K < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	dD = m.G1
	dE = m.G34
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+107363, b+48)
	a = m.M
	goto T
az:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bv == 2 {
		goto aG
	}
	K = bv
	goto O
aI:
	bw = 0
	if K < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	bx = m.G1
	if K == 1 {
		goto aK
	}
	by = 29282
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bx+56102, b+64)
	a = m.M
aJ:
	i = 0
	j = f
	k = bw
	l = 1060
	goto a
aK:
	by = 107899
	goto aL
aF:
	O = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if O == 0 {
		cN = 1
		goto D
	}
	bI = 0
	dL = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dM = Fn11029(m, dL, 2)
	a = m.M
	if !(bI <= dM) {
		bJ = 0
		az = bJ
		aA = h
		aB = bJ
		aC = bI
		Y = O
		aD = 1060
		aE = A
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bK <= 1073741823) {
		c = O
		d = A
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		c = O
		d = A
		goto l
	}
	bM = O
	bN = h
	bO = A
	goto R
aD:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G25
	if aX == dQ {
		goto k
	}
	dR = m.G27
	if aX != dR {
		goto aM
	}
	if c == P {
		S = aq
		goto j
	}
	goto k
aM:
	dS = m.G33
	if aX != dS {
		goto k
	}
	if c == P {
		S = aq
		goto j
	}
	dT = m.Env.PyUnicode_Equal(m, c, P)
	a = m.M
	bU = base.B2i32(dT == 0)
	goto M
ao:
	dU = m.G26
	if q == dU {
		goto U
	}
	dV = m.G14
	if q == dV {
		goto U
	}
	dW = m.G5
	if q != dW {
		goto aN
	}
U:
	dX = m.G26
	aY = base.B2i32(q == dX)
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if 0 <= aY {
		bU = aY
		goto M
	}
	i = c
	j = c
	k = d
	l = bR
	goto a
aN:
	dY = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aY = dY
	goto aO
an:
	d0 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[223])))
	d1 = m.G5
	if Q != d1 {
		goto aP
	}
	d2 = m.G5
	if c != d2 {
		goto m
	}
	R = 0
n:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if R == 0 {
		goto h
	}
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		b3 = b0
		goto aQ
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	b3 = b2
aQ:
	b4 = 0
	Z = c
	aa = b4
	E = d
	ab = 0
	ac = b4
	ad = b3
	goto f
aR:
	eb = m.Env.PyUnicode_Equal(m, c, Q)
	a = m.M
	R = base.B2i32(eb == 0)
	goto n
m:
	bV = 1061
	r = m.Env.PyObject_RichCompare(m, c, Q, int32(3))
	a = m.M
	if r != 0 {
		goto aS
	}
	i = c
	j = c
	k = d
	l = bV
	goto a
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = m.G25
	if aZ == d3 {
		goto m
	}
	d4 = m.G27
	if aZ != d4 {
		goto aT
	}
	if c != Q {
		goto m
	}
	R = 0
	goto n
aT:
	d5 = m.G33
	if aZ != d5 {
		goto m
	}
	if c != Q {
		goto aR
	}
	R = 0
	goto n
aS:
	d6 = m.G26
	if r == d6 {
		goto X
	}
	d7 = m.G14
	if r == d7 {
		goto X
	}
	d8 = m.G5
	if r != d8 {
		goto aU
	}
X:
	d9 = m.G26
	a0 = base.B2i32(r == d9)
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if 0 <= a0 {
		R = a0
		goto n
	}
	i = c
	j = c
	k = d
	l = bV
	goto a
aU:
	ea = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	a0 = ea
	goto aV
x:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto Z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	ev = Fn11030(m)
	a = m.M
	if ev != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	ew = m.G1
	ex = m.G34
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, ew+56102, b+32)
	a = m.M
aW:
	ay = 0
	cG = 1063
	if B == ay {
		s = c
		t = ay
		u = d
		v = cG
		w = ax
		goto d
	}
	az = c
	aA = ay
	aB = ay
	aC = d
	Y = B
	aD = cG
	aE = ax
	goto s
ah:
	cD = m.G1
	Fn10833(m, cD+51940, 1063, cD+3421)
	a = m.M
	aw = 0
	Z = c
	aa = aw
	E = d
	ab = aw
	ac = aw
	ad = aw
	goto f
L:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	G = cy
	o = cA
	H = cB
	goto i
aj:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto aX
	}
	i = c
	j = e
	k = d
	l = 1063
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(a4))) = cp + 1
	U = a4
	V = co
	W = cq
	goto K
aY:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cl + 1
aZ:
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cm {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cm + 1
a0:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741824 <= cn {
		U = a3
		V = at
		W = au
		goto K
	}
	a4 = a3
	co = at
	cp = cn
	cq = au
	goto J
I:
	if T < 4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ei = m.G1
	ej = m.G34
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+107363, b)
	a = m.M
	i = c
	j = e
	k = d
	l = 1063
	goto a
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ch == 3 {
		goto aY
	}
	T = ch
	goto I
a1:
	ci = 1063
	if T < 0 {
		i = c
		j = e
		k = d
		l = ci
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	cj = m.G1
	if T == 1 {
		goto a2
	}
	ck = 29282
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + ck
	em = m.G34
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, cj+56102, b+16)
	a = m.M
	i = c
	j = e
	k = d
	l = ci
	goto a
a2:
	ck = 107899
	goto a3
aX:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(eq)+112))
	B = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if B == 0 {
		cv = 0
		a5 = ep + 29282
		a6 = cv
		ax = cv
		goto x
	}
	er = m.G1
	F = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		a5 = er + 107899
		a6 = 1
		ax = 0
		goto x
	}
	es = m.G1
	X = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if X == 0 {
		a5 = es + 29282
		a6 = 2
		ax = F
		goto x
	}
	et = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eu = Fn11029(m, et, 3)
	a = m.M
	if !(0 <= eu) {
		az = c
		aA = X
		aB = g
		aC = d
		Y = B
		aD = 1063
		aE = F
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		G = X
		o = B
		H = F
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		G = X
		o = B
		H = F
		goto i
	}
	cy = X
	cz = g
	cA = B
	cB = F
	goto L
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = cC + 1
	Z = c
	aa = G
	E = d
	ab = o
	ac = H
	ad = o
	goto f
ae:
	cR = 107899
	goto af
}
