//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p88"
	"unsafe"
)

func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 53824
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 99017
	c0 = m.G26
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, ae+98397, c)
	a = m.M
b:
	ba = m.G1
	Fn1009(m, ba+53787, 699, ba+2354)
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
	Fn1009(m, cM+53787, cL, cM+2354)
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
	c5 = m.G22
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
	cY = m.G22
	if a4 == cY {
		goto ay
	}
	cZ = m.G16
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
	cU = Fn1155(m, l3, l1+l2<<2, c+64, ap, c+76, l2, an, cT+53824, ap)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 53824
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 99017
	cV = m.G26
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ac+98397, c+32)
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
	c7 = m.G37
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = Fn1033(m, bh, c8)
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
	dn = m.G33
	if v == dn {
		goto O
	}
	do = m.G34
	if v == do {
		goto O
	}
	dp = m.G5
	if v != dp {
		goto aJ
	}
O:
	dq = m.G33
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
	dk = m.G12
	if ax == dk {
		goto i
	}
	dl = m.G11
	if ax != dl {
		goto aL
	}
	if i != L {
		goto i
	}
	N = 1
	goto j
aL:
	dm = m.G15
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
	dM = m.G22
	if bE == dM {
		goto aP
	}
	dN = m.G16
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
	dQ = m.G22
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
	eb = m.G22
	if b0 == eb {
		goto aX
	}
	ec = m.G16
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
	ef = m.G22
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
	dG = m.G33
	if w == dG {
		goto aa
	}
	dH = m.G34
	if w == dH {
		goto aa
	}
	dI = m.G5
	if w != dI {
		goto a7
	}
aa:
	dJ = m.G33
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
	dD = m.G12
	if aA == dD {
		goto k
	}
	dE = m.G11
	if aA != dE {
		goto a9
	}
	if j != P {
		goto k
	}
	Q = 1
	goto l
a9:
	dF = m.G15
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
	dS = m.G37
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn1033(m, bP, dT)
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
	d2 = m.G12
	if aI == d2 {
		goto o
	}
	d3 = m.G11
	if aI != d3 {
		goto bd
	}
	if k != S {
		goto o
	}
	T = 1
	goto p
bd:
	d4 = m.G15
	if aI != d4 {
		goto o
	}
	if k != S {
		goto bb
	}
	T = 1
	goto p
bc:
	d5 = m.G33
	if x == d5 {
		goto ac
	}
	d6 = m.G34
	if x == d6 {
		goto ac
	}
	d7 = m.G5
	if x != d7 {
		goto be
	}
ac:
	d8 = m.G33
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
	eh = m.G37
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = Fn1033(m, cb, ei)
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
	eu = m.G33
	if y == eu {
		goto af
	}
	ev = m.G34
	if y == ev {
		goto af
	}
	ew = m.G5
	if y != ew {
		goto bj
	}
af:
	ex = m.G33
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
	er = m.G12
	if aP == er {
		goto r
	}
	es = m.G11
	if aP != es {
		goto bl
	}
	if l != U {
		goto r
	}
	V = 1
	goto s
bl:
	et = m.G15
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
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 99017
	dh = m.G26
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ad+98397, b+64)
	a = m.M
c:
	c9 = m.G1
	Fn1009(m, c9+80157, 829, c9+2354)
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
	Fn1009(m, c0+80157, u, c0+2354)
	a = m.M
	ap = s
	aq = b
	ar = t
	as = a4
	at = v
	goto l
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	do = m.G22
	if bc == do {
		goto ah
	}
	dp = m.G16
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
	dt = m.G22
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
	dJ = m.G16
	if bA == dJ {
		goto an
	}
	dK = m.G22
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
	dW = m.G33
	if g == dW {
		goto F
	}
	dX = m.G34
	if g == dX {
		goto F
	}
	dY = m.G5
	if g != dY {
		goto aq
	}
F:
	dZ = m.G33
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
	Y = Fn1001(m, X, ce, cd)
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
	dd = Fn1155(m, l3, l1+l2<<2, b+128, aC, b+124, l2, aA, dc+80712, aC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 99017
	de = m.G26
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, ab+98397, b+96)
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
	es = Fn1263(m)
	a = m.M
	if es != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
	cF = m.G1
	if z != 0 {
		goto aG
	}
	cG = 26280
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF + cG
	et = m.G39
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, cF+49410, b+48)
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
	dv = m.G37
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = Fn1033(m, br, dw)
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
	dA = m.G33
	if o == dA {
		goto V
	}
	dB = m.G34
	if o == dB {
		goto V
	}
	dC = m.G5
	if o != dC {
		goto aL
	}
V:
	dD = m.G33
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
	dN = m.G39
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, dM+98481, b+16)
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
	bJ = 26280
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	dQ = m.G39
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, bI+49410, b+32)
	a = m.M
	q = i
	A = e
	B = bH
	C = f
	D = d
	goto b
aT:
	bJ = 99017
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
	dV = Fn1266(m, dU, 2)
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
	en = m.G22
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
	d3 = m.G8
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, b7, d4)
	a = m.M
	if d5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b8 = Fn1012(m, aO)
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
	ea = m.G15
	if co == ea {
		goto a0
	}
	eb = m.G5
	if n != eb {
		cp = m.G1
		ec = *(*int32)(unsafe.Add(a, uint32(co)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cp + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
		ed = m.G26
		ee = *(*int32)(unsafe.Add(a, uint32(ed)))
		ef = m.Env.PyErr_Format(m, ee, cp+26051, b)
		a = m.M
		goto u
	}
a0:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = m.G22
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
	cG = 99017
	goto aH
}
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d3 = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 59732
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 99017
	c2 = m.G26
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, ak+98397, b+32)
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
	Fn1560(m, cR+59702, 69, cR+2901)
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
	Fn1560(m, cC+59702, cv, cC+2901)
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
	aS = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[16])))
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
	cV = Fn1635(m, l3, l1+l2<<2, b+96, c, b+92, l2, ax, cU+59732, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 59732
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai + 99017
	cW = m.G26
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ai+98397, b+64)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[17])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[16])))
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 19215
	dh = m.G4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bb+98657, b)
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
	ds = Fn1643(m, t, dr, b+128, b+132, b+136, bm)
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
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[19])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[20])))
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
	dk = m.G23
	dl = m.G1
	if bc == dk {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[21])))
	dm = m.G18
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
	do = m.G16
	if bh == do {
		goto H
	}
	dp = m.G22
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
	B = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[19])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[20])))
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
	m.Env.PyErr_SetString(m, d1, dZ+43941)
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
	o = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[22])))
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
aI:
	dC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[16])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[23])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[24])))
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
	dM = m.G15
	if b0 == dM {
		goto aO
	}
	dN = m.G5
	if p != dN {
		b1 = m.G1
		dO = *(*int32)(unsafe.Add(a, uint32(b0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO
		dP = m.G26
		dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
		dR = m.Env.PyErr_Format(m, dQ, b1+26051, b+16)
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
	dS = m.G26
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	A = Fn1554(m, dT, b+100, -2147483647, al)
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
	Fn1592(m, A, aJ, aJ)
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
func Fn2990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eo = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 47120
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 26280
	dw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	bg = K + 7019
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	if l2 < 2 {
		goto ae
	}
	bh = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	dx = m.G26
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, K+98397, b)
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
	Fn2814(m, dm+47019, 541, dm+3024)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD + 47120
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD + 26280
	el = m.G26
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, aD+98397, b+80)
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
	Fn2814(m, bk+47019, 550, bk+3024)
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
	dp = Fn2916(m, l3, l1+l2<<2, b+112, aM, b+128, l2, aI, do+47120, aM)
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
	bg = K + 7679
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[27])))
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
	Fn2814(m, c1+47019, cZ, c1+3024)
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
	br = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[28])))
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
	dG = m.G22
	if bt == dG {
		goto az
	}
	dH = m.G16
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
	dL = m.G22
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
	dS = m.G16
	if bO == dS {
		goto aF
	}
	dT = m.G22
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[27])))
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
	Fn2814(m, cY+47019, aw, cY+3024)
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
	ef = Fn2951(m)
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
	cH = 26280
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG + cH
	eg = m.G39
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, cG+49410, b+64)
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
	dN = m.G37
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = Fn2838(m, bI, dO)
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
	dW = m.G39
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, dV+98481, b+32)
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
	bX = 26280
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW + bX
	dZ = m.G39
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, bW+49410, b+48)
	a = m.M
	q = f
	v = d
	w = e
	x = c
	y = bV
	goto a
aV:
	bX = 99017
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
	d4 = Fn2950(m, d3, 2)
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
	cj = Fn2938(m, F, u)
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
	cm = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[29])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[30])))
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
	cH = 99017
	goto aN
}
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 56581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 26280
	ci = m.G26
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, H+98397, b)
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
	Fn3147(m, ce+56466, 137, ce+954)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 56581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 26280
	dz = m.G26
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, T+98397, b+32)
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
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[33])))
	aj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[34])))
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
	I = Fn3140(m, w, aR, aS)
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
	Fn3147(m, b1+56466, f, b1+954)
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
	cm = Fn3231(m, l3, az, b+64, ae, b+80, l2, G, cl+56581, ae)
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
	ch = Fn3231(m, l3, az, b+64, aa, b+80, l2, G, cg+56581, aa)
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
	cu = m.G8
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aL, cv)
	a = m.M
	if cw != 0 {
		goto ak
	}
	f = 147
	goto b
A:
	aM = Fn3150(m, aj)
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[35])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[35])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[36])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[36])))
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
	cK = m.G12
	if x != cK {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G12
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[37])))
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
	di = m.G33
	if n == di {
		goto L
	}
	dj = m.G34
	if n == dj {
		goto L
	}
	dk = m.G5
	if n != dk {
		goto ay
	}
L:
	dl = m.G33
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
	cT = m.G11
	if x != cT {
		goto aA
	}
	if d == c {
		e = 1
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G11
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
	cM = m.G11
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
	cO = m.G33
	if k == cO {
		goto M
	}
	cP = m.G34
	if k == cP {
		goto M
	}
	cQ = m.G5
	if k != cQ {
		goto aJ
	}
M:
	cR = m.G33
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
	c4 = m.G15
	if x != c4 {
		goto aL
	}
	if d != c {
		goto aM
	}
	e = 1
	goto a
aB:
	cX = m.G12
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
	cZ = m.G33
	if l == cZ {
		goto N
	}
	c0 = m.G34
	if l == c0 {
		goto N
	}
	c1 = m.G5
	if l != c1 {
		goto aQ
	}
N:
	c2 = m.G33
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
	c8 = m.G17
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
	c6 = m.G15
	if c5 != c6 {
		goto e
	}
	c7 = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(c7 != 0)
	goto a
aS:
	dd = m.G25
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
	c9 = m.G17
	if bt == c9 {
		da = Fn3249(m, d, c)
		a = m.M
		e = da
		goto a
	}
	db = m.G25
	if bt != db {
		goto e
	}
	dc = Fn3250(m, d, c)
	a = m.M
	e = dc
	goto a
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G25
	if bu == de {
		df = Fn3251(m, d, c)
		a = m.M
		e = df
		goto a
	}
	dg = m.G17
	if bu != dg {
		goto e
	}
	dh = Fn3252(m, d, c)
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[38])))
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
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	bO = 153
	dv = m.G39
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	z = Fn3140(m, dw, b+68, -2147483647)
	a = m.M
	if z == bN {
		f = bO
		goto b
	}
	bP = 0
	Fn3180(m, z, bP, bP)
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
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3463(m, l0)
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
	Fn3559(m)
	a = m.M
	Fn3450(m, cU+85870, F, cU+1139)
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
	di = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[40])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[41])))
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
	c8 = m.G26
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+60006)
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[42])))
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
	a4 = Fn3579(m, l0, J, b+60)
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
	dk = m.G8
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
	bk = Fn3453(m, aw)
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
	ds = m.G30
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
	dy = m.G30
	if z == dy {
		N = aa
		goto e
	}
	goto d
ar:
	bH = m.G1
	Fn3450(m, bH+85624, 67, bH+1139)
	a = m.M
	Fn3560(m, l1, b+48, b+52, b+56)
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
	dC = m.G23
	dD = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[43])))
	if bJ == dC {
		goto aQ
	}
	dE = m.G18
	if bJ != dE {
		goto aR
	}
aQ:
	dF = Fn3580(m, aJ, bK)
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
	Fn3560(m, C, b+44, b+40, b+36)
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
	O = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[44])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[40])))
	aM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[45])))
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
	g = Fn3480(m, R, bX, bY)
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
	d1 = m.G33
	if g == d1 {
		goto ab
	}
	d2 = m.G34
	if g == d2 {
		goto ab
	}
	d3 = m.G5
	if g != d3 {
		goto a3
	}
ab:
	d4 = m.G33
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
	dN = m.G33
	if j == dN {
		goto ae
	}
	dO = m.G34
	if j == dO {
		goto ae
	}
	dP = m.G5
	if j != dP {
		goto a7
	}
ae:
	dQ = m.G33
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
	dK = m.G12
	if aK == dK {
		goto g
	}
	dL = m.G11
	if aK != dL {
		goto a9
	}
	if f != O {
		goto g
	}
	P = 1
	goto h
a9:
	dM = m.G15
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cg + 36489
	d8 = m.G50
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, cg+9653, b)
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
	dV = m.G8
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
	bS = Fn3453(m, aM)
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
	Fn3486(m, cf, aQ, aQ, eb)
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
func Fn4872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eE = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an + 42212
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an + 99017
	dD = m.G26
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, an+98397, b+16)
	a = m.M
b:
	dt = m.G1
	Fn4607(m, dt+42185, 154, dt+1913)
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
	Fn4607(m, dj+42185, B, dj+1913)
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
	F = Fn4603(m, S, bv, bw, bx)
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
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[47])))
	aI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[48])))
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
	dG = m.G8
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bp, dH)
	a = m.M
	if dI == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bq = Fn4614(m, aF)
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
	dB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[47])))
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[49])))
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
	dx = Fn4873(m, l3, l1+l2<<2, b+72, b+68, l2, aD, dw+42212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 42212
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 99017
	dy = m.G26
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, al+98397, b+48)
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
	dN = m.G8
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bE, dO)
	a = m.M
	if dP == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bF = Fn4614(m, aI)
	a = m.M
	if bF == 0 {
		goto H
	}
	G = bF
	goto z
ap:
	bK = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[47])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[50])))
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
	I = Fn4603(m, V, bS, bT, bU)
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
	dS = m.G8
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bM, dT)
	a = m.M
	if dU == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bN = Fn4614(m, aJ)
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
	dZ = m.G37
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = Fn4642(m, b4, d0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9 + 26280
	d2 = m.G39
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, b9+49410, b)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[47])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[51])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[52])))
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
	d9 = m.G8
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, ck, ea)
	a = m.M
	if eb == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	cl = Fn4614(m, aQ)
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
	eg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[47])))
	aR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[51])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[53])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	aS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[51])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[54])))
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
	ei = m.G8
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, cs, ej)
	a = m.M
	if ek == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ct = Fn4614(m, aR)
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
	er = m.G8
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, cA, es)
	a = m.M
	if et == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cB = Fn4614(m, aS)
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
func Fn5900(m *base.Module) int32 {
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
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	em = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = em
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	en = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = en
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	eo = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	t = Fn5925(m, b+88, b+96, au, at, as, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))) = t
	if t == 0 {
		goto a
	}
	l = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	ep = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	u = Fn5925(m, b+80, b+96, aw, ax, ay, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	eq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eq
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	er = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	es = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	v = Fn5925(m, b+72, b+96, a4, a3, a2, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	et = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = et
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eu
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	ev = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	w = Fn5925(m, b+64, b+96, bA, bz, by, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	ew = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ew
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	ex = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ex
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(ey, int64(32))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	ez = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ez
	x = Fn5925(m, b+56, b+96, b5, b4, b3, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	eA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eA
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	eB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eB
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	eC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	y = Fn5925(m, b+48, b+96, cB, cA, cz, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110]))) = y
	if y == 0 {
		goto a
	}
	c = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	eD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eD
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	eE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eE
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	eF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eF
	z = Fn5925(m, b+40, b+96, dd, dc, db, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	eG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	df = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	A = Fn5925(m, b+32, b+96, df, dg, dh, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = di
	eH = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eH
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	eI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eI
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dG
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(eJ, int64(32))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	eK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	B = Fn5925(m, b+24, b+96, dM, dL, dK, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = B
	if B == 0 {
		goto a
	}
	j = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dN
	eL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eL
	dO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dP
	eM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eM
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
	eN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(eN, int64(32))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	eg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	eO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	C = Fn5925(m, b+16, b+96, eh, eg, ef, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	eP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	ej = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	D = Fn5925(m, b+8, b+96, ej, ek, el, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126]))) = D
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
func Fn7423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, ai, cX, aj, ak, aL, al, aM, am, aN, an, aO, cY, cZ, aP int32
	var c0, aQ, c1, aR, K, aS, c2, L, aT, N, c3, ao, c4, ap, O, aU int32
	var aV, P, aW, aq, ar, as, aX, at, aY, c5, aZ, c6, a0, au, c7, Q int32
	var a1, x, c8, a2, a3, c9, da, db, n, q, dc, dd, de, a4, df, av int32
	var dg, y, a5, a6, dh, di, dj, a7, g, dk, a8, dl, a9, dm, dn, h int32
	var ba, bb, do, dp, aw, ax, bc, bd, be, bf, z, bg, r, bh, bi, f int32
	var bj, bk, bl, bm, bn, bo, dq, dr, bp, bq, ay, br, bs, bt, bu, ds int32
	var az, bv, dt, du, c, bw, dv, aA, dw, A, bx, by, dx, dy, dz, bz int32
	var i, dA, bA, dB, bB, dC, dD, d, bC, bD, bE, bF, dE, aB, dF, B int32
	var bG, bH, dG, dH, dI, bI, j, dJ, bJ, dK, bK, dL, dM, e, bL, bM int32
	var bN, bO, C, dN, dO, aC, aD, bP, bQ, bR, bS, s, D, bT, bU, bV int32
	var aE, bW, bX, bY, bZ, b0, b1, R, k, b2, b3, dP, dQ, E, b4, b5 int32
	var dR, dS, aF, aG, b6, b7, b8, b9, ca, t, cb, F, cc, S, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, G, H, aH, aI int32
	var aJ, cr, cs, T, U, V, ct, cu, o, I, cv, cw, cx, W, X, Y int32
	var cy, cz, u, p, cA, aK, v, w, cB, cC, l, Z, cD, cE, aa, cF int32
	var cG, ab, cH, cI, ac, cJ, cK, cL, ad, dT, dU, dV, ae, cM, cN, af int32
	var cO, cP, ag, cQ, cR, ah, cS, cT, cU, J int32
	var cV, dW, dX int64
	_, _, _ = c8, db, dV
	cW = m.G0
	b = cW - 112
	m.G0 = b
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	ai = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	dW = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dX
	if l3 == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto h
	}
	if aj == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 11245
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 26280
	c8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	a2 = x + 7019
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	if l2 < 2 {
		goto ac
	}
	a3 = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	c9 = m.G26
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, x+98397, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	cU = m.G1
	Fn7271(m, cU+11229, 35, cU+1091)
	a = m.M
	J = 0
e:
	m.G0 = b + 112
	return J
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 11245
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 26280
	dT = m.G26
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ad+98397, b+32)
	a = m.M
	goto h
a:
	dc = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	de = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == dc {
		goto ae
	}
	a4 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[131])))
	av = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[136])))
	dg = *(*int32)(unsafe.Add(a, uint32(av)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, df, av, dg)
	a = m.M
	if y == 0 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		g = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
	g = y
C:
	dk = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[137])))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if a9 == 0 {
		goto ag
	}
	dm = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, a8)
	a = m.M
	h = dm
ah:
	if h != 0 {
		goto ai
	}
	W = g
	X = 36
	Y = 0
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		u = X
		p = Y
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		u = X
		p = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	u = X
	p = Y
b:
	cA = m.G1
	Fn7271(m, cA+11229, u, cA+1091)
	a = m.M
	aK = 0
	if p == aK {
		l = aK
		goto f
	}
	v = aK
	w = p
l:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		l = v
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		l = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Z == 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto m
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if cE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		J = l
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		J = l
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		J = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	J = l
	goto e
w:
	ap = 0
	switch l2 + -2 {
	case 0:
		aq = ap
		ar = ap
		goto D
	case 1:
		aV = ap
		goto E
	case 2:
		goto ak
	default:
		goto Z
	}
x:
	cY = m.G1
	cZ = Fn7424(m, l3, l1+l2<<2, b+64, b+96, l2, aj, cY+11245)
	a = m.M
	if cZ < 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP != 0 {
		K = aP
		goto al
	}
	c0 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aQ {
		goto am
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aQ + 1
am:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	K = aR
al:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aS != 0 {
		N = aS
		goto an
	}
	c2 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[130])))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = L
an:
	if 1 < uint32(l2) {
		n = N
		q = K
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c3 == 0 {
		cL = l2
		goto B
	}
	ao = l2 + 1
	if ao == 2 {
		n = N
		q = K
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+96+ao<<2)))
	if c4 == 0 {
		cL = ao
		goto B
	}
	n = N
	q = K
	goto a
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	goto x
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	goto y
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	goto z
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	goto A
D:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aX + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	if ar != 0 {
		au = ar
		goto av
	}
	c5 = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aZ {
		goto aw
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aZ + 1
aw:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	au = a0
av:
	if aq != 0 {
		n = aq
		q = au
		goto a
	}
	c7 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[130])))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	n = Q
	q = au
	goto a
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	aq = aV
	ar = P
	goto D
ak:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	aV = O
	goto E
aa:
	a2 = x + 7679
	goto ab
ac:
	a3 = 2
	goto ad
p:
	bw = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[131])))
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[132])))
	dw = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aA, dw)
	a = m.M
	if A == 0 {
		goto aA
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		i = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bx + 1
	i = A
F:
	dA = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[133])))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bB == 0 {
		goto aB
	}
	dC = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, i, bA)
	a = m.M
	d = dC
aC:
	if d != 0 {
		goto aD
	}
	bC = 0
	T = bC
	U = bC
	V = i
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		o = T
		I = U
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		o = T
		I = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	o = T
	I = U
q:
	if o == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	cx = 37
	if I == 0 {
		u = cx
		p = c
		goto b
	}
	W = I
	X = cx
	Y = c
	goto aj
ae:
	ds = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[130])))
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		c = az
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[130])))
	c = du
	goto p
g:
	bu = m.G1
	Fn7271(m, bu+11229, 36, bu+1091)
	a = m.M
	l = 0
	goto f
af:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aF
	}
	dh = m.G8
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a6, di)
	a = m.M
	if dj == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	a7 = Fn7274(m, av)
	a = m.M
	if a7 == 0 {
		goto g
	}
	g = a7
	goto C
ag:
	dn = m.Env.PyObject_GetAttr(m, g, a8)
	a = m.M
	h = dn
	goto ah
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dp = m.G32
	if do == dp {
		goto aG
	}
	z = h
	bg = b + 68
	r = 0
	bh = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bi = 0
	f = Fn7264(m, z, bg, bh, bi)
	a = m.M
	if r == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if f == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bn + 1
aI:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bp = m.Env.PyObject_VectorcallMethod(m, dr, b+64, int32(-2147483647), bo)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto t
	}
	ay = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		bs = ay
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto t
	}
	bs = br
aJ:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if bp != 0 {
		c = bp
		goto p
	}
	goto g
aG:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bc + 1
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd + 1
aL:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	z = aw
	bg = b + 64
	r = ax
	bh = 2
	goto aH
aA:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto J
	}
	dx = m.G8
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, by, dy)
	a = m.M
	if dz != 0 {
		goto aM
	}
	u = 37
	p = c
	goto b
J:
	bz = Fn7274(m, aA)
	a = m.M
	if bz != 0 {
		i = bz
		goto F
	}
	u = 37
	p = c
	goto b
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aB:
	dD = m.Env.PyObject_GetAttr(m, i, bA)
	a = m.M
	d = dD
	goto aC
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bF = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[131])))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[134])))
	dF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aB, dF)
	a = m.M
	if B == 0 {
		goto aN
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		j = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
	j = B
L:
	dJ = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[135])))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bK == 0 {
		goto aO
	}
	dL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, j, bJ)
	a = m.M
	e = dL
aP:
	if e == 0 {
		cp = j
		goto M
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bN = 0
	bO = m.Env.PyObject_Size(m, c)
	a = m.M
	if bO == -1 {
		G = bN
		H = e
		goto c
	}
	C = m.Env.PyLong_FromSsize_t(m, bO)
	a = m.M
	if C == 0 {
		G = bN
		H = e
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dO = m.G32
	if dN == dO {
		goto aQ
	}
	s = 0
	D = e
	bT = b + 64 | 4
	bU = -2147483645
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bV = 0
	aE = Fn7264(m, D, bT, bU, bV)
	a = m.M
	if s == bV {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	R = 0
	if aE == R {
		cp = R
		goto M
	}
	k = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if k != 0 {
		goto aS
	}
	aH = R
	aI = 0
	aJ = aE
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if aJ == 0 {
		o = aH
		I = aI
		goto q
	}
	T = aH
	U = aI
	V = aJ
	goto aE
c:
	aH = G
	aI = H
	aJ = 0
	goto aT
R:
	cq = 0
	G = cq
	H = cq
	goto c
aN:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aU
	}
	dG = m.G8
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bH, dH)
	a = m.M
	if dI == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bI = Fn7274(m, aB)
	a = m.M
	if bI == 0 {
		goto R
	}
	j = bI
	goto L
aO:
	dM = m.Env.PyObject_GetAttr(m, j, bJ)
	a = m.M
	e = dM
	goto aP
M:
	G = cp
	H = 0
	goto c
aQ:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP + 1
aV:
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bQ + 1
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	s = aD
	D = aC
	bT = b + 64
	bU = 4
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aE
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[130])))
	E = m.Env.PyBytes_Join(m, dQ, k)
	a = m.M
	if E == 0 {
		G = R
		H = k
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = m.G32
	if dR == dS {
		goto aZ
	}
	ca = b + 68
	t = 0
	cb = -2147483647
	F = d
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	cc = 0
	S = Fn7264(m, F, ca, cb, cc)
	a = m.M
	if t == cc {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if S != 0 {
		goto a1
	}
	cj = m.G1
	Fn7271(m, cj+11229, 37, cj+1091)
	a = m.M
	v = 0
	w = c
	goto l
aZ:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b6 + 1
a2:
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b7 + 1
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	ca = b + 64
	t = aG
	cb = 2
	F = aF
	goto a0
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		v = cm
		w = c
		goto l
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	v = co
	w = c
	goto l
}
func Fn7442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, cE, b, aD, aE, g, aF, ae, af, aG, ag, aH, ah, aI, aJ, aK int32
	var cF, cG, aL, aM, ai, aj, cH, ak, al, t, u, cI, cJ, cK, cL, aN int32
	var am, aO, an, aP, ao, aQ, F, cM, cN, cO, ap, n, G, aR, aS, cP int32
	var cQ, c, aT, aU, aV, w, cR, aq, o, cS, aW, ar, aX, as, aY, cT int32
	var p, d, f, aZ, cU, a0, cV, cW, a1, at, cX, cY, cZ, c0, a2, a3 int32
	var x, c1, c2, H, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, q, bi, c3, I, r, i, c4, bj, c5, c6, c7, c8, c9, au int32
	var bk, av, bl, da, bm, aw, bn, db, dc, ax, bo, e, bp, bq, dd, de int32
	var J, br, bs, bt, bu, bv, bw, K, bx, by, bz, bA, L, bB, bC, bD int32
	var N, bE, bF, bG, bH, bI, bJ, y, bK, h, ay, df, bL, bM, az, bN int32
	var z, bO, aA, bP, A, B, bQ, bR, bS, bT, O, bU, bV, bW, bX, bY int32
	var bZ, v, P, Q, dg, dh, R, b0, b1, b2, b3, b4, b5, aB, j, k int32
	var b6, S, b7, b8, b9, ca, cb, cc, l, C, T, cd, ce, U, cf, cg int32
	var ch, ci, cj, di, ck, cl, aC, V, cm, s, W, cn, co, X, cp, cq int32
	var Y, cr, cs, ct, cu, D, Z, dj, dk, dl, aa, cv, cw, ab, cx, cy int32
	var ac, cz, cA, cB, cC, cD, E int32
	var dm, dn int64
	_, _, _ = cO, dh, dl
	ad = 0
	cE = m.G0
	b = cE - 128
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
	dm = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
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
	cF = m.G1
	cG = Fn7424(m, l3, l1+l2<<2, b+64, b+88, aK, ae, cF+34653)
	a = m.M
	if cG < 0 {
		goto K
	}
	if 2 < l2 {
		goto d
	}
	aL = 3
	aM = l2 & aL
	if aM == aL {
		al = l2
		goto ak
	}
	ai = b + 88 + l2<<2
	aj = 0
al:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cH == 0 {
		goto am
	}
	ak = aj + 1
	if aM^ak != 3 {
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
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if cI == 0 {
		D = t
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cJ != 0 {
		goto ao
	}
	D = t + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 34653
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 26280
	dj = m.G26
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, Z+98397, b+32)
	a = m.M
K:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cw
	if cw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= cB {
		goto L
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	cD = m.G1
	Fn7271(m, cD+34628, 77, cD+1091)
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
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
ar:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = m.Env.PyObject_VectorcallMethod(m, cQ, b+64, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto M
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	if c != 0 {
		goto as
	}
	l = aV
	C = 79
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		goto o
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	cj = m.G1
	Fn7271(m, cj+34628, C, cj+1091)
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
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto s
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= ct {
		E = s
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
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
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	goto d
ai:
	aK = l2
	goto aj
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cK == 0 {
		goto ap
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cL == 0 {
		goto aq
	}
	aN = t + 4
	if aN != 3 {
		t = aN
		u = u + 16
		goto an
	}
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 34653
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 26280
	cM = m.G26
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, F+98397, b)
	a = m.M
	goto f
N:
	if 1073741823 < aC {
		s = V
		goto h
	}
	cm = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		s = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = V
	goto h
a:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck <= 1073741823 {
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
	cR = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aq = cR
az:
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	if o == 0 {
		goto aA
	}
	cS = m.G5
	if o != cS {
		goto aB
	}
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aW != 0 {
		aq = aW
		goto az
	}
	ar = 0
	p = ar
	d = ar
	f = ar
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
aD:
	cU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if a0 == 0 {
		goto aE
	}
	cV = m.G1
	cW = m.Env.Py_EnterRecursiveCall(m, cV+12836)
	a = m.M
	if cW != 0 {
		goto i
	}
	a1 = 0
	at = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, ap, g, a1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at == a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	x = at
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, c2, b+64, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto P
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto Q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if H == 0 {
		goto aH
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto R
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if d == 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto u
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if f == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto a
	}
	goto O
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
aI:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
aJ:
	cT = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	d = as
	f = cT
	goto aC
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	bi = *(*int32)(unsafe.Add(a, uint32(w)+88))
	c3 = m.G8
	I = 81
	if bi == q {
		j = q
		k = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c3)))
	if r == i {
		goto v
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if bj&67108864 == 0 {
		goto aK
	}
	c5 = Fn7433(m, r, i)
	a = m.M
	ax = c5
S:
	if ax == 0 {
		j = q
		k = I
		goto b
	}
v:
	bo = m.G1
	Fn7271(m, bo+34628, 81, bo+1091)
	a = m.M
	Fn7434(m, w, b+124, b+116, b+120)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto T
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if J == 0 {
		goto aN
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K == 0 {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto W
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = p
	if N == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if f == 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ == 0 {
		goto O
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto j
aE:
	a2 = 0
	a3 = m.Env.PyObject_Call(m, ap, g, a2)
	a = m.M
	if a3 == a2 {
		goto i
	}
	x = a3
	goto aG
aF:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX != 0 {
		goto i
	}
	cY = m.G1
	cZ = m.G28
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.Env.PyErr_SetString(m, c0, cY+47128)
	a = m.M
	goto i
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto j
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	S = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = p
	if S == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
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
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		l = j
		C = k
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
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
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto k
	}
	if -1 < bj {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if c8&1073741824 == 0 {
		goto k
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if c9&64 == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if au == 0 {
		goto aO
	}
	bk = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bk < 1 {
		j = q
		k = I
		goto b
	}
	av = au + 16
	bl = bk
aP:
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if da == i {
		goto v
	}
	bm = bl + -1
	if bm == 0 {
		j = q
		k = I
		goto b
	}
	av = av + 4
	bl = bm
	goto aP
k:
	dc = m.Env.PyErr_GivenExceptionMatches(m, r, i)
	a = m.M
	ax = dc
	goto S
aO:
	aw = r
aQ:
	if aw == 0 {
		goto aR
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if bn != i {
		aw = bn
		goto aQ
	}
	goto v
aR:
	db = m.G30
	ax = base.B2i32(i == db)
	goto S
aN:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(y)+92))
	h = *(*int32)(unsafe.Add(a, uint32(bK)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay
	if h == ay {
		goto aS
	}
	df = m.G5
	if h != df {
		goto aT
	}
aS:
	if h == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	bP = 0
	A = bP
	B = bP
	bQ = ay
aU:
	Fn7434(m, y, b+112, b+108, b+104)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto X
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	bT = *(*int32)(unsafe.Add(a, uint32(y)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bQ
	if O == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	if B == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if A == 0 {
		goto F
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	if bZ != 0 {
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
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if dg == v {
		goto Y
	}
	dh = m.Env.PyException_SetTraceback(m, Q, v)
	a = m.M
Y:
	R = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = Q
	if R == 0 {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto H
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto I
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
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
	k = 83
	goto b
aT:
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bN + 1
aV:
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if z != 0 {
		goto aW
	}
	aA = 0
Z:
	A = aA
	B = az
	bQ = h
	goto aU
aW:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		aA = z
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bO + 1
	aA = z
	goto Z
at:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = di
	V = 0
	goto N
ay:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	aC = cl
	V = c
	goto N
}
func Fn9226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d8 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[146])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 26280
	cG = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aJ = t + 7019
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 2 {
		goto S
	}
	aK = 5
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	cH = m.G26
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, t+98397, b)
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
	Fn9099(m, cm+76766, 274, cm+1117)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 26280
	d5 = m.G26
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, K+98397, b+32)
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
	cK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[149])))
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
	Fn9099(m, b0+76766, d, b0+1117)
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
	cq = Fn9199(m, l3, l1+l2<<2, b+64, Y, b+96, l2, S, cp+77850, Y)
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
	z = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[147])))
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
	E = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[147])))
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
	aJ = t + 7679
	goto R
S:
	aK = 2
	goto T
V:
	cM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[150])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[151])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[152])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[153])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[154])))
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
	da = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[155])))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[156])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[157])))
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
	dc = m.G8
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a9, dd)
	a = m.M
	if de != 0 {
		goto aJ
	}
	d = 295
	goto a
C:
	ba = Fn9102(m, ai)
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
	dj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[155])))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[158])))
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
	dl = m.G8
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bi, dm)
	a = m.M
	if dn != 0 {
		goto aO
	}
	d = 296
	goto a
F:
	bj = Fn9102(m, aj)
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
	ds = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[155])))
	ak = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[156])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[159])))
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
	du = m.G8
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, br, dv)
	a = m.M
	if dw != 0 {
		goto aT
	}
	d = 297
	goto a
I:
	bs = Fn9102(m, ak)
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
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[156])))
	k = Fn9080(m, dC)
	a = m.M
	if k == 0 {
		d = 299
		goto a
	}
	dD = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[160])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[156])))
	l = Fn9080(m, dI)
	a = m.M
	if l == 0 {
		d = 300
		goto a
	}
	dJ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[161])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[156])))
	n = Fn9080(m, dO)
	a = m.M
	if n == 0 {
		d = 301
		goto a
	}
	dP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[162])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[156])))
	o = Fn9080(m, dU)
	a = m.M
	if o == 0 {
		d = 302
		goto a
	}
	dV = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[163])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[164])))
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
func Fn9290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cu
	d8 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 89373
	cG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Z
	}
	aE = A + 7019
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
	aG = A + 26280
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	cH = m.G26
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, A+98397, c)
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
	Fn9099(m, aJ+89348, 705, aJ+1117)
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
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[152])))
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
	G = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[169])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[168])))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		k = ak
		p = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[168])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[150])))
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
	cw = Fn9199(m, l3, l1+l2<<2, c+56, ae, c+72, l2, ab, cv+89373, ae)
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
	J = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K + 89373
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K + 7679
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K + 99017
	cz = m.G26
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+98397, c+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[167])))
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
	aE = A + 7679
	goto aa
ab:
	aF = 1
	goto ac
ad:
	aG = A + 99017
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
	Fn9099(m, cl+89348, j, cl+1117)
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
	Fn9099(m, cc+89348, r, cc+1117)
	a = m.M
	k = 0
	p = q
	goto c
aj:
	c5 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[160])))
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
	cT = m.G12
	if ai == cT {
		goto g
	}
	cU = m.G11
	if ai != cU {
		goto aA
	}
	if i != G {
		goto g
	}
	H = 1
	goto h
aA:
	cV = m.G15
	if ai != cV {
		goto g
	}
	if i != G {
		goto ay
	}
	H = 1
	goto h
az:
	cW = m.G33
	if s == cW {
		goto B
	}
	cX = m.G34
	if s == cX {
		goto B
	}
	cY = m.G5
	if s != cY {
		goto aB
	}
B:
	cZ = m.G33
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
	c9 = m.G33
	if l == c9 {
		goto D
	}
	da = m.G34
	if l == da {
		goto D
	}
	db = m.G5
	if l != db {
		goto aD
	}
D:
	dc = m.G33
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[170])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[162])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[147])))
	bb = Fn9230(m, d, dl)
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
	bc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[162])))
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
	bf = Fn9252(m, d, u)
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
	bm = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[150])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[171])))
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
	dA = m.G33
	if f == dA {
		goto I
	}
	dB = m.G34
	if f == dB {
		goto I
	}
	dC = m.G5
	if f != dC {
		goto aQ
	}
I:
	dD = m.G33
	bv = base.B2i32(f == dD)
aR:
	if bv != 0 {
		goto J
	}
	dE = m.G33
	if e == dE {
		goto K
	}
	dF = m.G34
	if e == dF {
		goto K
	}
	dG = m.G5
	if e != dG {
		goto aS
	}
K:
	dH = m.G33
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[172])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[162])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[162])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[162])))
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
	v = Fn9253(m, t, E, 1)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[162])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[162])))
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
	d1 = m.G33
	if o == d1 {
		goto U
	}
	d2 = m.G34
	if o == d2 {
		goto U
	}
	d3 = m.G5
	if o != d3 {
		goto bc
	}
U:
	d4 = m.G33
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[172])))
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
func Fn9526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dl, b, dm, av, aw, a5, dn, do, A, ah, dp, dq, dr, ai, a6 int32
	var g, a7, i, a8, aj, ds, dt, du, a9, ba, bb, bc, dv, dw, H, bd int32
	var be, bf, ak, c, ax, bg, bh, bi, dx, Y, ay, bj, bk, dy, bl, al int32
	var j, k, az, bm, dz, d, bn, bo, dA, dB, bp, bq, am, br, dC, bs int32
	var aA, bt, bu, Z, dD, dE, dF, dG, aB, bv, bw, bx, dH, dI, dJ, an int32
	var by, aC, bz, bA, aD, bB, aa, ab, bC, bD, e, bE, bF, dK, aE, B int32
	var ac, dL, dM, bG, bH, bI, bJ, bK, h, n, bL, bM, bN, bO, dN, bP int32
	var aF, ao, dO, dP, dQ, bQ, r, dR, bR, dS, bS, dT, dU, C, I, bT int32
	var bU, dV, dW, dX, l, bV, bW, bX, dY, dZ, bY, d0, d1, bZ, b0, b1 int32
	var b2, b3, o, b4, b5, b6, b7, b8, ap, b9, d2, d3, ca, cb, cc, d4 int32
	var d5, aG, s, t, cd, d6, ce, d7, cf, d8, d9, p, ea, cg, eb, ch int32
	var ec, ed, D, ci, cj, ee, ck, aq, ef, eg, eh, cl, f, cm, cn, co int32
	var ei, aH, ej, ad, cp, cq, ek, el, em, cr, E, aI, aJ, J, cs, ct int32
	var en, cu, ar, eo, ep, eq, cv, u, cw, cx, aK, er, es, et, cy, eu int32
	var ev, cz, cA, cB, cC, cD, as, cE, cF, cG, cH, aL, cI, aM, aN, aO int32
	var aP, aQ, aR, aS, cJ, aT, aU, aV, aW, aX, aY, aZ, cK, cL, cM, ew int32
	var cN, cO, ex, ey, ez, K, F, L, N, O, cP, cQ, ae, P, Q, G int32
	var R, S, T, U, V, cR, cS, at, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var W, X, a0, a1, a2, a3, c1, c2, c3, c4, c5, c6, c7, c8, c9, v int32
	var w, x, y, da, db, dc, dd, de, df, dg, dh, z, q, au, di, dj int32
	var dk, af, ag int32
	var eA int64
	_, _, _, _, _ = dr, du, dG, dJ, ez
	a4 = 0
	dl = m.G0
	b = dl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	dm = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eA
	if l3 == a4 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto a
	}
	if av == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 99017
	ds = m.G26
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, aj+98397, b+48)
	a = m.M
a:
	dk = m.G1
	Fn9379(m, dk+81406, 545, dk+2242)
	a = m.M
	af = 0
	ag = b
c:
	m.G0 = ag + 144
	return af
b:
	au = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if au == 0 {
		af = z
		ag = q
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		af = z
		ag = q
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		af = z
		ag = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	af = z
	ag = q
	goto c
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bb + 1
ac:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	H = m.Env.PyObject_VectorcallMethod(m, dw, b+112, int32(-2147483647), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if H != 0 {
		goto ad
	}
	bf = m.G1
	Fn9379(m, bf+81406, 547, bf+2242)
	a = m.M
	ak = 0
	v = ak
	w = ak
	x = ak
	y = ak
d:
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto v
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	if db != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if y == 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	if x == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	if w == 0 {
		z = v
		q = b
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		z = v
		q = b
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		z = v
		q = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	z = v
	q = b
	goto b
ae:
	if A == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
j:
	a7 = 0
	i = m.Env.PyList_New(m, a7)
	a = m.M
	if i != 0 {
		goto ab
	}
	a8 = m.G1
	Fn9379(m, a8+81406, 546, a8+2242)
	a = m.M
	z = a7
	q = b
	goto b
s:
	if l2 != 1 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	g = ai
	goto j
t:
	dn = m.G1
	do = Fn9470(m, l3, l1+l2<<2, b+112, b+108, l2, av, dn+81553)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if do < 0 {
		goto ae
	}
	if l2 != 0 {
		g = A
		goto j
	}
	if A != 0 {
		g = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 99017
	dp = m.G26
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ah+98397, b+80)
	a = m.M
	goto a
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto t
ad:
	c = m.Env.PySequence_List(m, H)
	a = m.M
	if c != 0 {
		goto ah
	}
	ax = 0
	K = ax
	F = H
	L = 547
	N = ax
	O = ax
e:
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	ae = 0
	if c == ae {
		W = K
		X = ae
		a0 = ae
		a1 = L
		a2 = N
		a3 = O
		goto x
	}
	P = ae
	Q = K
	G = c
	R = c
	S = L
	T = N
	U = O
	V = ae
f:
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cS
	if cS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	if P == 0 {
		W = Q
		X = V
		a0 = R
		a1 = S
		a2 = T
		a3 = U
		goto x
	}
	at = P
	cT = Q
	cU = R
	cV = S
	cW = T
	cX = U
	cY = V
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	W = cT
	X = cY
	a0 = cU
	a1 = cV
	a2 = cW
	a3 = cX
x:
	if W == 0 {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c1 {
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c2
	if c2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if X == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	c5 = a3
	c6 = a2
	c7 = a0
	c8 = a1
aj:
	c9 = m.G1
	Fn9379(m, c9+81406, c8, c9+2242)
	a = m.M
	v = 0
	w = c5
	x = c6
	y = c7
	goto d
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	bi = 0
	dx = m.Env.PyList_Sort(m, c)
	a = m.M
	if !(bi <= dx) {
		Y = 0
		P = bi
		Q = Y
		G = c
		R = Y
		S = 547
		T = Y
		U = Y
		V = Y
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		bk = ay
		goto ak
	}
	bj = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	bk = bj
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= dy {
		goto al
	}
	bl = 0
	aG = bk
	s = bl
	t = bl
am:
	if 1073741823 < aG {
		goto B
	}
	cd = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	d6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[175])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cf == 0 {
		goto an
	}
	d8 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, g, ce)
	a = m.M
	p = d8
ao:
	if p != 0 {
		goto ap
	}
	c5 = s
	c6 = t
	c7 = c
	c8 = 550
	goto aj
C:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	ew = Fn9490(m)
	a = m.M
	if ew != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	cN = m.G1
	if B != 0 {
		goto ar
	}
	cO = 26280
as:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN + cO
	ex = m.G39
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, cN+49410, b+32)
	a = m.M
aq:
	P = B
	Q = 0
	G = c
	R = c
	S = 548
	T = k
	U = j
	V = 0
	goto f
m:
	P = aT
	Q = aU
	G = aV
	R = c
	S = aY
	T = aX
	U = aW
	V = aZ
	goto f
n:
	cJ = 0
	aT = aR
	aU = cJ
	aV = c
	aW = h
	aX = n
	aY = aS
	aZ = cJ
	goto m
o:
	K = aQ
	F = r
	L = 549
	N = n
	O = h
	goto e
al:
	al = 0
	j = al
	k = al
	az = al
	bm = al
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(dz+az)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
au:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = m.G16
	if bo == dA {
		goto av
	}
	dB = m.G22
	if bo != dB {
		goto aw
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != 2 {
		Z = bp
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		bs = bq
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = dC
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bt <= 1073741823 {
		bA = bt
		aD = aA
		bB = am
		goto F
	}
	aa = aA
	ab = am
G:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		h = aa
		n = ab
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD == 0 {
		bI = d
		bJ = aa
		bK = ab
		goto H
	}
	h = aa
	n = ab
g:
	if k == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	dN = m.G1
	bP = 549
	aF = 0
	ao = m.Env.PyObject_Str(m, n)
	a = m.M
	if ao == aF {
		aR = aF
		aS = bP
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[176])))
	dP = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dQ = m.G15
	if dP == dQ {
		r = ao
		goto ay
	}
	bQ = Fn9488(m, ao, dO)
	a = m.M
	if bQ == 0 {
		aR = aF
		aS = bP
		goto n
	}
	r = bQ
ay:
	dR = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[177])))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bS == 0 {
		goto az
	}
	dT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, h, bR)
	a = m.M
	C = dT
aA:
	if C != 0 {
		goto aB
	}
	aQ = 0
	goto o
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = d5
	s = h
	t = n
	goto am
H:
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	h = bJ
	n = bK
	goto g
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	B = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if B != 0 {
		goto aE
	}
	cK = 0
	goto C
J:
	K = 0
	F = d
	L = 548
	N = k
	O = j
	goto e
aw:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto aD
	}
	goto J
F:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA + 1
	aa = aD
	ab = bB
	goto G
aF:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= bz {
		aa = aC
		ab = an
		goto G
	}
	bA = bz
	aD = aC
	bB = an
	goto F
E:
	if Z < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dD = m.G1
	dE = m.G39
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+98481, b)
	a = m.M
	goto J
av:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bu == 2 {
		goto aF
	}
	Z = bu
	goto E
aH:
	aB = 0
	bv = 548
	if Z < aB {
		K = aB
		F = d
		L = bv
		N = k
		O = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bw = m.G1
	if Z == 1 {
		goto aI
	}
	bx = 26280
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw + bx
	dH = m.G39
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bw+49410, b+16)
	a = m.M
	K = aB
	F = d
	L = bv
	N = k
	O = j
	goto e
aI:
	bx = 99017
	goto aJ
aE:
	ac = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ac == 0 {
		cK = 1
		goto C
	}
	dL = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	dM = Fn9485(m, dL, 2)
	a = m.M
	if !(0 <= dM) {
		P = B
		Q = ac
		G = c
		R = c
		S = 548
		T = k
		U = j
		V = e
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		h = ac
		n = B
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		h = ac
		n = B
		goto g
	}
	bI = e
	bJ = ac
	bK = B
	goto H
az:
	dU = m.Env.PyObject_GetAttr(m, h, bR)
	a = m.M
	C = dU
	goto aA
aB:
	I = m.Env.PyObject_Repr(m, C)
	a = m.M
	if I == 0 {
		aQ = C
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	dV = m.G5
	if I != dV {
		l = I
		goto aK
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[178])))
	l = dX
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	bY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b0 = 25
	b1 = 31
	b2 = 2
	b3 = 7
	o = Fn9489(m, b+132, 3, d0+d1+1, bZ<<(uint(b0)%32)>>(uint(b1)%32)+int32(uint32(bZ)>>(uint(b2)%32))&b3|(bY<<(uint(b0)%32)>>(uint(b1)%32)+int32(uint32(bY)>>(uint(b2)%32))&b3))
	a = m.M
	if o == 0 {
		aQ = l
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b8 <= ap {
		goto O
	}
	if ap <= b8>>1 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d2+ap<<2))) = o
aN:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cc = bm + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc < d4 {
		j = h
		k = n
		az = az + 4
		bm = cc
		goto at
	}
	goto aC
O:
	d3 = m.Env.PyList_Append(m, i, o)
	a = m.M
	if d3 != -1 {
		goto aN
	}
	aR = o
	aS = 549
	goto n
an:
	d9 = m.Env.PyObject_GetAttr(m, g, ce)
	a = m.M
	p = d9
	goto ao
ap:
	ea = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[180])))
	eb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ch == 0 {
		goto aO
	}
	ec = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, p, cg)
	a = m.M
	D = ec
aP:
	if D == 0 {
		aL = p
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	ee = m.G1
	ck = 0
	aq = m.Env.PyObject_Str(m, D)
	a = m.M
	if aq == ck {
		goto R
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[176])))
	eg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eh = m.G15
	if eg == eh {
		f = aq
		goto aQ
	}
	cl = Fn9488(m, aq, ef)
	a = m.M
	if cl == 0 {
		goto R
	}
	f = cl
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		goto S
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	co = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[181])))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[182])))
	ej = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aH, ej)
	a = m.M
	if ad == 0 {
		goto aR
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		E = ad
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp + 1
	E = ad
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = 550
	J = Fn9371(m, E, b+116, -2147483647)
	a = m.M
	if J == aI {
		aM = E
		aN = aI
		aO = f
		aP = aJ
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		goto V
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	en = m.G1
	cu = 0
	ar = m.Env.PyObject_Str(m, J)
	a = m.M
	if ar == cu {
		goto W
	}
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[176])))
	ep = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eq = m.G15
	if ep == eq {
		u = ar
		goto aS
	}
	cv = Fn9488(m, ar, eo)
	a = m.M
	if cv == 0 {
		goto W
	}
	u = cv
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	aK = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cA = 25
	cB = 31
	cC = 2
	cD = 7
	as = Fn9489(m, b+112, 5, eu+ev+4, cz<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cz)>>(uint(cC)%32))&cD|(cy<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cy)>>(uint(cC)%32))&cD))
	a = m.M
	if as != 0 {
		goto aT
	}
	aM = u
	aN = 0
	aO = f
	aP = aJ
U:
	aT = aM
	aU = aN
	aV = aO
	aW = s
	aX = t
	aY = aP
	aZ = 0
	goto m
aO:
	ed = m.Env.PyObject_GetAttr(m, p, cg)
	a = m.M
	D = ed
	goto aP
r:
	cI = 0
	aM = cI
	aN = cI
	aO = aL
	aP = 550
	goto U
R:
	at = D
	cT = 0
	cU = c
	cV = 550
	cW = t
	cX = s
	cY = ck
	goto ai
aR:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aU
	}
	ek = m.G8
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, cq, el)
	a = m.M
	if em == 0 {
		aL = f
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	cr = Fn9372(m, aH)
	a = m.M
	if cr == 0 {
		aL = f
		goto r
	}
	E = cr
	goto T
W:
	aT = 0
	aU = J
	aV = f
	aW = s
	aX = t
	aY = aJ
	aZ = cu
	goto m
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		v = as
		w = s
		x = t
		y = c
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		v = as
		w = s
		x = t
		y = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = as
	w = s
	x = t
	y = c
	goto d
ar:
	cO = 99017
	goto as
}
func Fn10150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, af, b, ag, s, t, y, u, ah, ai, g, k, aj, ak, al, l int32
	var z, e, am, A, an, B, ao, n, ap, aq, ar, C, D, as, f, c int32
	var o, E, at, au, d, j, F, G, av, H, I, J, v, K, L, aw int32
	var ax, ay, p, N, O, P, Q, az, aA, aB, R, aC, S, aD, aE, aF int32
	var T, U, V, W, X, Y, q, w, Z, h, aa, ab, i, ac, ad, ae int32
	var r int32
	var aG int64
	_, _, _ = al, ar, aB
	x = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	ag = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	if l3 == x {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 7010
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 99017
	ap = m.G26
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98397, b+16)
	a = m.M
b:
	ae = m.G1
	Fn9809(m, ae+6991, 1168, ae+3661)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
j:
	if f == 0 {
		goto a
	}
	c = m.Env.PyObject_GetIter(m, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto r
	}
	if 1073741823 < o {
		goto k
	}
	E = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+112))
	d = m.T0[au].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if d == 0 {
		goto s
	}
	j = m.Env.PySequence_List(m, c)
	a = m.M
	if j == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto l
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if av == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H <= 1073741823 {
		goto v
	}
	h = d
f:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		i = h
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		i = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = h
g:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		r = i
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto e
w:
	as = m.Env.PyObject_GetAttr(m, e, A)
	a = m.M
	f = as
	goto j
x:
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[187])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto w
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, A)
	a = m.M
	f = ao
	goto j
h:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
i:
	u = 0
	ah = m.G1
	ai = Fn9997(m, l3, l1+l2<<2, b+80, u, b+92, l2, s, ah+7010, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai < u {
		goto x
	}
	if l2 != 0 {
		e = g
		goto d
	}
	if g != 0 {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 7010
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 99017
	aj = m.G26
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+98397, b+48)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	goto i
m:
	if 1073741823 < w {
		h = q
		goto f
	}
	Z = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		h = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = q
	goto f
a:
	Y = m.G1
	Fn9809(m, Y+6991, 1172, Y+3661)
	a = m.M
	i = 0
	goto g
t:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
r:
	if 1073741823 < o {
		goto a
	}
	T = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
u:
	aC = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < S {
		goto z
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = S + 1
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = m.G5
	q = aF
	w = aE
	goto m
v:
	R = H + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	q = d
	w = R
	goto m
s:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto c
	}
	aw = m.G37
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = Fn9832(m, L, ax)
	a = m.M
	if ay == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(v)+88))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = N
	if p == N {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 26280
	az = m.G39
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, Q+49410, b)
	a = m.M
	goto a
}
func Fn10233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, dx, b, dy, aM, aN, bt, dz, bu, dA, t, X, dB, dC, dD, Y int32
	var bv, d, aO, C, dE, dF, dG, dH, Z, bw, aa, dI, dJ, dK, bx, by int32
	var c, D, ab, dL, dM, q, bz, dN, dO, E, dP, dQ, dR, dS, F, dT int32
	var dU, bA, bB, dV, dW, dX, dY, dZ, f, bC, bD, bE, d0, d1, bF, bG int32
	var bH, ac, d2, bI, d3, aP, ad, ae, af, bJ, ag, g, G, bK, i, u int32
	var j, d4, d5, bL, d6, aQ, bM, aR, bN, bO, aS, aT, bP, bQ, d7, d8 int32
	var d9, bR, bS, bT, bU, bV, bW, bX, ea, bY, eb, bZ, ec, ed, k, ee int32
	var ef, eg, eh, b0, b1, ah, b2, b3, b4, b5, b6, ei, ej, aU, b7, b8 int32
	var l, ek, aV, b9, el, em, ca, cb, ai, cc, en, eo, aj, cd, ce, cf int32
	var cg, ep, eq, ak, ch, ci, cj, ck, cl, e, cm, cn, er, es, co, cp int32
	var al, cq, et, cr, aW, cs, ct, H, eu, ev, ew, ex, aX, cu, cv, ey int32
	var ez, eA, am, cw, aY, cx, cy, cz, aZ, I, J, cA, cB, h, cC, cD int32
	var eB, a0, v, K, cE, eC, eD, cF, cG, cH, cI, cJ, n, r, cK, cL int32
	var cM, cN, cO, a1, o, cP, cQ, cR, eE, a2, eF, a3, cS, cT, an, a4 int32
	var cU, cV, cW, eG, cX, cY, eH, eI, eJ, cZ, c0, c1, ao, c2, ap, aq int32
	var ar, as, L, a5, a6, a7, a8, a9, c3, c4, c5, c6, N, c7, c8, c9 int32
	var da, db, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, at, au, av, aw, ax, ay, az, aA, dc, dd, O, P int32
	var Q, R, S, T, U, aB, aC, aD, aE, aF, aG, aH, de, df, w, aI int32
	var x, aJ, y, z, dg, dh, di, dj, dk, dl, dm, dn, do, aK, dp, A int32
	var B, dq, dr, ds, dt, s, p, aL, du, dv, dw, V, W int32
	var eK int64
	_, _, _, _, _ = dD, dK, ex, eA, eJ
	bs = 0
	dx = m.G0
	b = dx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	dy = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	if l3 == bs {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto a
	}
	if aM == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa + 17494
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa + 99017
	dI = m.G26
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, aa+98397, b+64)
	a = m.M
a:
	dw = m.G1
	Fn10176(m, dw+17457, 105, dw+1462)
	a = m.M
	V = 0
	W = b
d:
	m.G0 = W + 128
	return V
b:
	aL = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if aL == 0 {
		V = s
		W = p
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < du {
		V = s
		W = p
		goto d
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dv
	if dv != 0 {
		V = s
		W = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	V = s
	W = p
	goto d
ac:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto ad
	}
	aK = 113
i:
	dp = m.G1
	Fn10176(m, dp+17457, aK, dp+1462)
	a = m.M
	A = c
	B = 0
A:
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dq {
		goto B
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr
	if dr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	if A == 0 {
		s = B
		p = b
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		s = B
		p = b
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		s = B
		p = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = B
	p = b
	goto b
ae:
	if t == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
j:
	aO = 0
	C = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[189])))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[190])))
	dG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[191])))
	dH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[192])))
	Z = Fn10170(m, C+846496, aO, dE, aO, dF, dG, dH)
	a = m.M
	if Z != 0 {
		goto ac
	}
	bw = m.G1
	Fn10176(m, bw+17457, 106, bw+1462)
	a = m.M
	s = aO
	p = b
	goto b
y:
	if l2 != 1 {
		goto ab
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bv {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bv + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	d = Y
	goto j
z:
	dz = m.G1
	bu = 0
	dA = Fn10222(m, l3, l1+l2<<2, b+120, b+116, l2, aM, dz+17494, bu)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dA < bu {
		goto ae
	}
	if l2 != 0 {
		d = t
		goto j
	}
	if t != 0 {
		d = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X + 17494
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X + 99017
	dB = m.G26
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, X+98397, b+96)
	a = m.M
	goto a
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	goto z
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	ab = 113
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[193])))
	q = Fn10173(m, dM, b+124, -2147483647)
	a = m.M
	if q != 0 {
		goto ah
	}
	bi = c
	bj = D
	bk = ab
	bl = 0
C:
	bm = bi
	bn = 0
	bo = bj
	bp = bk
	bq = bl
D:
	br = 0
	at = bm
	au = bn
	av = bo
	aw = br
	ax = bp
	ay = bq
	az = br
	aA = br
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dc {
		O = au
		P = av
		Q = aw
		R = ax
		S = ay
		T = az
		U = aA
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dd
	if dd != 0 {
		O = au
		P = av
		Q = aw
		R = ax
		S = ay
		T = az
		U = aA
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	O = au
	P = av
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
k:
	if S == 0 {
		w = O
		aI = P
		x = Q
		aJ = R
		y = T
		z = U
		goto l
	}
	aB = O
	aC = P
	aD = Q
	aE = R
	aF = S
	aG = T
	aH = U
aj:
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < de {
		w = aB
		aI = aC
		x = aD
		aJ = aE
		y = aG
		z = aH
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = df
	if df != 0 {
		w = aB
		aI = aC
		x = aD
		aJ = aE
		y = aG
		z = aH
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	w = aB
	aI = aC
	x = aD
	aJ = aE
	y = aG
	z = aH
l:
	if w == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if y == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	do = m.G1
	Fn10176(m, do+17457, aJ, do+1462)
	a = m.M
	A = aI
	B = 0
	goto A
ah:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dN = m.G23
	dO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[194])))
	if bz == dN {
		goto ak
	}
	dP = m.G18
	if bz != dP {
		goto al
	}
ak:
	dQ = m.Env.PyDict_GetItemRef(m, q, E, b+120)
	a = m.M
	if dQ != 0 {
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+87)))
	if dS&4 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = m.Env.PyTuple_Pack(m, int32(1), b+48)
	a = m.M
	if F == 0 {
		goto c
	}
	dT = m.G38
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetObject(m, dU, F)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f = dV
E:
	if f != 0 {
		goto an
	}
	bi = c
	bj = D
	bk = ab
	bl = q
	goto C
al:
	dZ = m.Env.PyObject_GetItem(m, q, E)
	a = m.M
	f = dZ
	goto E
c:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f = dY
	goto E
am:
	dW = m.G38
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	m.Env.PyErr_SetObject(m, dX, E)
	a = m.M
	goto c
an:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d0 = m.G22
	if bE == d0 {
		goto ao
	}
	d1 = m.G16
	if bE != d1 {
		goto ap
	}
ao:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if bF <= 1073741823 {
		goto aq
	}
	ag = 0
	g = f
	G = 0
q:
	bK = 0
	i = bK
	u = ag
	j = bK
ar:
	if G != 0 {
		goto as
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d5 = m.G22
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d4 != d5 {
		goto at
	}
	if bL <= u {
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d6+u<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bM < 1073741824 {
		bO = bM
		aS = aQ
		goto G
	}
	aT = aQ
H:
	e = aT
	cm = u + 1
au:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	er = m.G16
	if cn == er {
		goto av
	}
	es = m.G22
	if cn != es {
		goto aw
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if co != 2 {
		H = co
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		cr = cp
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cq + 1
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cr = et
ax:
	aW = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cs <= 1073741823 {
		cy = al
		cz = cs
		aZ = aW
		goto J
	}
	I = al
	J = aW
K:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		n = I
		r = J
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB == 0 {
		cH = I
		cI = e
		cJ = J
		goto L
	}
	n = I
	r = J
f:
	if i == 0 {
		goto r
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto r
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto s
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	cO = 0
	a1 = Fn10236(m, r)
	a = m.M
	if a1 != 0 {
		goto ay
	}
	cP = 0
az:
	cQ = 0
	L = n
	a5 = cP
	a6 = cQ
	a7 = r
	a8 = cQ
	a9 = cO
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	c5 = a5
	c6 = a6
	N = a7
	c7 = a8
	c8 = a9
aA:
	c9 = 0
	if N == c9 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	ba = c
	bb = c5
	bc = c9
	bd = c6
	be = 113
	bf = g
	bg = c7
	bh = c8
aB:
	if ba == 0 {
		O = bb
		P = bc
		Q = bd
		R = be
		S = bf
		T = bg
		U = bh
		goto k
	}
	at = ba
	au = bb
	av = bc
	aw = bd
	ax = be
	ay = bf
	az = bg
	aA = bh
	goto ai
O:
	if 1073741823 < aP {
		ag = ad
		g = ae
		G = af
		goto q
	}
	bJ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		ag = ad
		g = ae
		G = af
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ag = ad
	g = ae
	G = af
	goto q
ap:
	ac = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ac != 0 {
		goto aC
	}
	bm = c
	bn = f
	bo = D
	bp = ab
	bq = 0
	goto D
aq:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	bH = 0
	aP = bG
	ad = bH
	ae = f
	af = bH
	goto O
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d2)+112))
	if bI == 0 {
		bm = c
		bn = f
		bo = D
		bp = ab
		bq = ac
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = d3
	ad = -1
	ae = ac
	af = bI
	goto O
u:
	if i == 0 {
		c5 = ap
		c6 = aq
		N = j
		c7 = ar
		c8 = as
		goto aA
	}
	L = i
	a5 = ap
	a6 = aq
	a7 = j
	a8 = ar
	a9 = as
	goto M
g:
	c2 = 0
	ap = e
	aq = c2
	ar = ao
	as = c2
	goto u
P:
	c1 = 0
	ap = c1
	aq = cZ
	ar = c0
	as = c1
	goto u
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	eG = Fn10237(m)
	a = m.M
	if eG != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cU
	cX = m.G1
	if v != 0 {
		goto aF
	}
	cY = 26280
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cX + cY
	eH = m.G39
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cX+49410, b+32)
	a = m.M
aE:
	cZ = 0
	c0 = v
	goto P
e:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if i == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	ea = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[195])))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bZ == 0 {
		goto aH
	}
	ec = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, bY)
	a = m.M
	k = ec
aI:
	if k != 0 {
		goto aJ
	}
	aK = 114
	goto i
as:
	bP = m.T0[G].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bP != 0 {
		e = bP
		cm = u
		goto au
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto e
	}
	d7 = m.G37
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn10234(m, bQ, d8)
	a = m.M
	if d9 != 0 {
		goto aK
	}
	bR = 0
	cZ = bR
	c0 = bR
	goto P
G:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO + 1
	aT = aS
	goto H
at:
	if bL <= u {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+16+u<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bN {
		aT = aR
		goto H
	}
	bO = bN
	aS = aR
	goto G
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aH:
	ed = m.Env.PyObject_GetAttr(m, d, bY)
	a = m.M
	k = ed
	goto aI
aJ:
	ee = m.G33
	if k == ee {
		goto S
	}
	ef = m.G34
	if k == ef {
		goto S
	}
	eg = m.G5
	if k != eg {
		goto aL
	}
S:
	eh = m.G33
	b2 = base.B2i32(k == eh)
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if b2 == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aN:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	aU = m.Env.PyObject_VectorcallMethod(m, ej, b+120, int32(-2147483647), b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if aU != 0 {
		goto aO
	}
	aK = 115
	goto i
aL:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b0 <= b1 {
		b2 = b1
		goto aM
	}
	ah = 0
	ba = k
	bb = ah
	bc = c
	bd = ah
	be = 114
	bf = ah
	bg = b0
	bh = ah
	goto aB
h:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
aP:
	A = c
	B = c
	goto A
aO:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bi = aU
		bj = c
		bk = 115
		bl = 0
		goto C
	}
	ek = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[197])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b9 {
		ca = aV
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b9 + 1
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[197])))
	ca = em
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cb <= ai {
		goto V
	}
	if ai <= cb>>1 {
		goto V
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai + 1
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(en+ai<<2))) = l
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
aT:
	cg = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, eq, b+120, int32(-2147483646), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if ak != 0 {
		goto aU
	}
	aK = 116
	goto i
V:
	eo = m.Env.PyList_Append(m, c, l)
	a = m.M
	if eo != -1 {
		goto aS
	}
	aj = 0
	aB = aj
	aC = c
	aD = aj
	aE = 115
	aF = l
	aG = aj
	aH = aj
	goto aj
aU:
	cj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cj {
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ck
	if ck != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto h
Y:
	goto aD
L:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	n = cH
	r = cJ
	goto f
aw:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aV
	}
	ao = 0
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cz + 1
	I = cy
	J = aZ
	goto K
aW:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cw + 1
aX:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= cx {
		I = am
		J = aY
		goto K
	}
	cy = am
	cz = cx
	aZ = aY
	goto J
I:
	if H < 3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eu = m.G1
	ev = m.G39
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+98481, b)
	a = m.M
	ao = 0
	goto g
av:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ct == 2 {
		goto aW
	}
	H = ct
	goto I
aY:
	aX = 0
	if H < aX {
		ao = aX
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	cu = m.G1
	if H != 0 {
		goto aZ
	}
	cv = 26280
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu + cv
	ey = m.G39
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, cu+49410, b+16)
	a = m.M
	ao = aX
	goto g
aZ:
	cv = 99017
	goto a0
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(eB)+112))
	v = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if v == 0 {
		cU = 0
		goto Y
	}
	K = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if K == 0 {
		cU = 1
		goto Y
	}
	cE = 0
	eC = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	eD = Fn10235(m, eC)
	a = m.M
	if !(cE <= eD) {
		ap = cE
		aq = K
		ar = v
		as = h
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		n = v
		r = K
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		n = v
		r = K
		goto f
	}
	cH = v
	cI = h
	cJ = K
	goto L
a1:
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cR + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	eE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eE <= a2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2 + 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eF+a2<<2))) = o
	an = 0
x:
	a4 = 0
	if an == a4 {
		i = n
		u = cm
		j = r
		goto ar
	}
	L = n
	a5 = a4
	a6 = o
	a7 = r
	a8 = a4
	a9 = cO
	goto M
ay:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto a1
	}
	cP = a1
	goto az
a3:
	a3 = m.Env.PyList_Append(m, c, o)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		an = a3
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		an = a3
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	an = a3
	goto x
aF:
	cY = 99017
	goto aG
}
func Fn11628(m *base.Module) int32 {
	a := m.M
	var aD, b, O, c, s, aE, aF, aG, aH, aI, aJ, aK, P, t, aL, aM int32
	var aN, aO, aP, aQ, aR, Q, w, aS, aT, aU, aV, aW, aX, R, C, aY int32
	var aZ, a0, a1, a2, S, T, J, a3, a4, a5, a6, U, x, a7, a8, a9 int32
	var ba, bb, bc, V, D, bd, be, bf, bg, bh, W, e, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, X, n, bw, bx, by, bz int32
	var bA, bB, bC, bD, Y, i, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var Z, j, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aa, f, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ab, d, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, ac, E, cp, cq, cr int32
	var cs, ct, ad, o, cu, cv, cw, cx, cy, cz, cA, cB, ae, u, cC, cD int32
	var cE, cF, cG, cH, cI, af, y, cJ, cK, cL, cM, cN, cO, ag, F, cP int32
	var cQ, cR, cS, cT, ah, G, cU, cV, cW, cX, cY, ai, p, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, aj, q, c7, c8, c9, da, db, dc, dd, de, ak int32
	var g, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, al, r int32
	var ds, dt, du, dv, dw, dx, dy, dz, am, l, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, an, H, dJ, dK, dL, dM, dN, ao, h, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, ap, z, d0, d1, d2, d3, d4, d5 int32
	var aq, A, d6, d7, d8, d9, ea, eb, ar, as, K, ec, ed, ee, ef, at int32
	var v, eg, eh, ei, ej, ek, el, em, au, B, en, eo, ep, eq, er, es int32
	var av, k, et, aw, eu, ev, ew, ex, ey, ez, eA, eB, ax, ay, az, L int32
	var aA, N, aB, aC, I int32
	var eC, eD int64
	aD = m.G0
	b = aD - 176
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = O
		goto b
	}
	s = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[204])))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[205])))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206])))
	P = Fn11651(m, b+124, b+128, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204])))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[212])))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	Q = Fn11651(m, b+120, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214]))) = Q
	if Q == 0 {
		goto a
	}
	w = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	aW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218])))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
	R = Fn11651(m, b+116, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[220]))) = R
	if R == 0 {
		goto a
	}
	C = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204])))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[223])))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224])))
	S = Fn11651(m, b+112, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[225]))) = S
	if S == 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[204])))
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[227])))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[228])))
	U = Fn11651(m, b+108, b+128, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[229]))) = U
	if U == T {
		goto a
	}
	x = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[233])))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[234])))
	V = Fn11651(m, b+104, b+128, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[235]))) = V
	if V == 0 {
		goto a
	}
	D = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	bg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227])))
	bh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[238])))
	W = Fn11651(m, b+100, b+128, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[239]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	X = Fn11651(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[256])))
	Y = Fn11651(m, b+92, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[257]))) = Y
	if Y == 0 {
		goto a
	}
	i = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	Z = Fn11651(m, b+88, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264]))) = Z
	if Z == 0 {
		goto a
	}
	j = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[270])))
	aa = Fn11651(m, b+84, b+128, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[271]))) = aa
	if aa == 0 {
		goto a
	}
	f = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	eC = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eC
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	ab = Fn11651(m, b+80, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283]))) = ab
	if ab == 0 {
		goto a
	}
	d = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	eD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(eD, int64(32))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	ac = Fn11651(m, b+76, b+128, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294]))) = ac
	if ac == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[296])))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[297])))
	ad = Fn11651(m, b+72, b+128, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[298]))) = ad
	if ad == 0 {
		goto a
	}
	o = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[303])))
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[304])))
	ae = Fn11651(m, b+68, b+128, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[305]))) = ae
	if ae == 0 {
		goto a
	}
	u = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[307])))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[308])))
	af = Fn11651(m, b+64, b+128, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[309]))) = af
	if af == 0 {
		goto a
	}
	y = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[312])))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[313])))
	ag = Fn11651(m, b+60, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[314]))) = ag
	if ag == 0 {
		goto a
	}
	F = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	cS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[316])))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[317])))
	ah = Fn11651(m, b+56, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[318]))) = ah
	if ah == 0 {
		goto a
	}
	G = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[204])))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[321])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[322])))
	ai = Fn11651(m, b+52, b+128, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[323]))) = ai
	if ai == 0 {
		goto a
	}
	p = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[329])))
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[330])))
	aj = Fn11651(m, b+48, b+128, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[331]))) = aj
	if aj == 0 {
		goto a
	}
	q = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = da
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	dd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[335])))
	de = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[336])))
	ak = Fn11651(m, b+44, b+128, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[337]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[344])))
	al = Fn11651(m, b+40, b+128, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[345]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[347])))
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[348])))
	am = Fn11651(m, b+36, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[349]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[353])))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[354])))
	an = Fn11651(m, b+32, b+128, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[355]))) = an
	if an == 0 {
		goto a
	}
	H = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[204])))
	dM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[358])))
	dN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[359])))
	ao = Fn11651(m, b+28, b+128, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[360]))) = ao
	if ao == 0 {
		goto a
	}
	h = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[365])))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[366])))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ
	ap = Fn11651(m, b+24, b+128, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[368]))) = ap
	if ap == 0 {
		goto a
	}
	z = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[370])))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[371])))
	aq = Fn11651(m, b+20, b+128, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[372]))) = aq
	if aq == 0 {
		goto a
	}
	A = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	ea = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[375])))
	ar = Fn11651(m, b+16, b+128, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[376]))) = ar
	if ar == 0 {
		goto a
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	K = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[204])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[378])))
	ef = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[379])))
	at = Fn11651(m, b+12, b+128, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[380]))) = at
	if at == as {
		goto a
	}
	v = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	el = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[385])))
	em = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[386])))
	au = Fn11651(m, b+8, b+128, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[387]))) = au
	if au == 0 {
		goto a
	}
	B = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	er = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[385])))
	es = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[389])))
	av = Fn11651(m, b+4, b+128, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[390]))) = av
	if av == 0 {
		goto a
	}
	k = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	eu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	eA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[395])))
	eB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[396])))
	ax = Fn11651(m, b, b+128, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[397]))) = ax
	if ax == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		I = 0
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	L = 0
	if az == L {
		aC = L
		goto c
	}
	I = L
b:
	m.G0 = b + 176
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aC
	goto b
a:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		I = O
		goto b
	}
	N = -1
	aB = aA + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		I = N
		goto b
	}
	aC = N
	goto c
}
