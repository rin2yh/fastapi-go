//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p79"
	"unsafe"
)

func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c0, b, aM, ak, al, aN, am, aO, an, aP, ao, c1, c2, aQ, c3 int32
	var aR, c4, aS, W, c5, ap, c6, X, aT, aq, ar, aU, as, aV, c7, aW int32
	var c8, aX, F, c9, aY, aZ, da, db, dc, k, e, f, a0, dd, de, a1 int32
	var df, dg, dh, g, di, dj, dk, o, dl, a2, dm, a3, dn, do, l, a4 int32
	var a5, dp, dq, at, au, a6, a7, a8, a9, G, av, ba, bb, bc, H, bd int32
	var be, bf, aw, ax, bg, bh, ay, bi, dr, bj, ds, bk, dt, du, i, bl int32
	var dv, dw, dx, dy, bm, bn, bo, bp, bq, br, az, dz, dA, r, bs, bt int32
	var dB, bu, dC, bv, dD, dE, s, bw, bx, by, bz, bA, dF, dG, p, dH int32
	var bB, dI, bC, dJ, dK, h, bD, bE, dL, bF, dM, bG, dN, dO, t, I int32
	var bH, bI, dP, dQ, J, K, bJ, bK, aA, aB, bL, bM, u, L, Y, Z int32
	var N, bN, bO, bP, bQ, bR, aC, aD, bS, bT, aE, bU, dR, dS, dT, dU int32
	var bV, bW, aa, bX, bY, aF, bZ, b0, b1, b2, dV, dW, b3, dX, dY, dZ int32
	var C, d0, d1, ab, b4, b5, b6, b7, b8, b9, ca, d2, d3, cb, d4, d5 int32
	var d6, v, d7, cc, d8, cd, d9, ea, j, eb, ec, ed, ee, ce, cf, cg int32
	var ch, ef, eg, eh, ei, q, ej, ci, ek, cj, el, em, n, en, ck, cl int32
	var eo, ep, aG, aH, cm, cn, co, cp, O, aI, cq, cr, cs, P, ct, cu int32
	var eq, cv, aJ, cw, er, cx, cy, cz, cA, w, x, y, cB, cC, Q, R int32
	var aK, aL, cD, cE, z, A, B, cF, cG, S, T, U, c, d, cH, D int32
	var E, cI, cJ, cK, cL, ac, cM, cN, ad, cO, cP, ae, cQ, cR, cS, af int32
	var es, et, eu, ag, cT, cU, ah, cV, cW, ai, cX, cY, cZ, V int32
	var ev, ew int64
	_, _, _ = c9, dc, eu
	aj = 0
	c0 = m.G0
	b = c0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aM = m.G1
	ev = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ew
	if l3 == aj {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto i
	}
	if ak == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 11922
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 20997
	c9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aY = F + 4790
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto ab
	}
	aZ = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, F+99579, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cZ = m.G1
	Fn265(m, cZ+11894, 319, cZ+1573)
	a = m.M
	V = 0
f:
	m.G0 = b + 96
	return V
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 11922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 20997
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, af+99579, b+32)
	a = m.M
	goto i
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G11
	de = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2])))
	if a0 == dd {
		goto ad
	}
	df = m.G33
	if a0 != df {
		goto ae
	}
ad:
	dg = Fn431(m, f, a1)
	a = m.M
	g = dg
af:
	if g != 0 {
		goto ag
	}
	c = 325
	d = 0
a:
	cH = m.G1
	Fn265(m, cH+11894, c, cH+1573)
	a = m.M
	D = 0
	E = d
w:
	if g == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if E == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		V = D
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		V = D
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		V = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	V = D
	goto f
r:
	switch l2 + -2 {
	case 0:
		aq = aj
		goto x
	case 1:
		goto ah
	default:
		goto Y
	}
s:
	ao = 0
	c1 = m.G1
	c2 = Fn393(m, l3, l1+l2<<2, b+64, ao, b+80, l2, ak, c1+11922, ao)
	a = m.M
	if c2 < ao {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ != 0 {
		W = aQ
		goto ai
	}
	c3 = m.G9
	aR = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aR {
		goto aj
	}
	c4 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c4))) = aR + 1
aj:
	aS = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	W = aS
ai:
	if 1 < uint32(l2) {
		k = W
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if c5 == 0 {
		cS = l2
		goto v
	}
	ap = l2 + 1
	if ap == 2 {
		k = W
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+80+ap<<2)))
	if c6 == 0 {
		cS = ap
		goto v
	}
	k = W
	goto b
t:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	goto s
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto t
X:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto u
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if aq != 0 {
		k = aq
		goto b
	}
	c7 = m.G9
	aW = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aW {
		goto ap
	}
	c8 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c8))) = aW + 1
ap:
	aX = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	k = aX
	goto b
ah:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	aq = X
	goto x
Z:
	aY = F + 5543
	goto aa
ab:
	aZ = 2
	goto ac
ae:
	dh = m.Env.PyObject_GetItem(m, f, a1)
	a = m.M
	g = dh
	goto af
ag:
	di = m.G5
	if g != di {
		goto ar
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[3])))
	o = Fn252(m, dk)
	a = m.M
	if o != 0 {
		goto as
	}
	c = 327
	d = 0
	goto a
c:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = T
	d = U
	goto a
g:
	if z == 0 {
		c = A
		d = B
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		c = A
		d = B
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		c = A
		d = B
		goto a
	}
	S = z
	T = A
	U = B
	goto c
p:
	aK = 329
	aL = 0
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		z = R
		A = aK
		B = aL
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		z = R
		A = aK
		B = aL
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	z = R
	A = aK
	B = aL
	goto g
d:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		c = x
		d = y
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		c = x
		d = y
		goto a
	}
	S = w
	T = x
	U = y
	goto c
ar:
	dr = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[4])))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bk == 0 {
		goto at
	}
	dt = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	i = dt
au:
	bl = 329
	if i != 0 {
		goto av
	}
	c = bl
	d = 0
	goto a
as:
	dl = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[5])))
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a3 == 0 {
		goto aw
	}
	dn = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, o, a2)
	a = m.M
	l = dn
ax:
	if l != 0 {
		goto ay
	}
	w = o
	x = 327
	y = 0
	goto d
aw:
	do = m.Env.PyObject_GetAttr(m, o, a2)
	a = m.M
	l = do
	goto ax
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dq = m.G23
	if dp == dq {
		goto az
	}
	G = l
	av = 0
	ba = -2147483648
	bb = b + 68
aA:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	H = Fn261(m, G, bb, ba, bc)
	a = m.M
	Fn235(m, av)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	bf = 327
	aw = 0
	if H == aw {
		c = bf
		d = aw
		goto a
	}
	ax = 0
	Fn300(m, H, ax, ax, ax)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		c = bf
		d = aw
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	ay = 0
	bi = 327
	if bh == ay {
		S = H
		T = bi
		U = ay
		goto c
	}
	c = bi
	d = ay
	goto a
az:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + 1
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	G = at
	av = au
	ba = 1
	bb = b + 64
	goto aA
at:
	du = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	i = du
	goto au
av:
	dv = m.G9
	if i == dv {
		goto B
	}
	dw = m.G10
	if i == dw {
		goto B
	}
	dx = m.G5
	if i != dx {
		goto aD
	}
B:
	dy = m.G9
	bo = base.B2i32(i == dy)
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if bo == 0 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
aF:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	r = m.Env.PyObject_VectorcallMethod(m, dA, b+64, int32(-2147483647), az)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if r == 0 {
		c = bl
		d = az
		goto a
	}
	dB = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[4])))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bv == 0 {
		goto aG
	}
	dD = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, e, bu)
	a = m.M
	s = dD
aH:
	if s != 0 {
		goto aI
	}
	Q = r
	R = 0
	goto p
aD:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bn < bm {
		Q = i
		R = bm
		goto p
	}
	bo = bn
	goto aE
F:
	if b0 == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
aJ:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G11
	dW = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[7])))
	if b2 == dV {
		goto aK
	}
	dX = m.G33
	if b2 != dX {
		goto aL
	}
aK:
	dY = Fn431(m, f, b3)
	a = m.M
	C = dY
aM:
	if C != 0 {
		goto aN
	}
	w = e
	x = 333
	y = 0
	goto d
G:
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto H
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	aF = 0
	bZ = 330
	if h == aF {
		c = bZ
		d = aF
		goto a
	}
	w = h
	x = bZ
	y = aF
	goto d
D:
	dR = m.G9
	if k == dR {
		goto I
	}
	dS = m.G10
	if k == dS {
		goto I
	}
	dT = m.G5
	if k != dT {
		goto aO
	}
I:
	dU = m.G9
	b0 = base.B2i32(k == dU)
	goto F
aG:
	dE = m.Env.PyObject_GetAttr(m, e, bu)
	a = m.M
	s = dE
	goto aH
aI:
	bw = m.Env.PySequence_Contains(m, s, r)
	a = m.M
	if bw < 0 {
		Q = r
		R = s
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if bw != 0 {
		goto D
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[3])))
	p = Fn252(m, dG)
	a = m.M
	if p == 0 {
		c = 330
		d = 0
		goto a
	}
	dH = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[8])))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bC == 0 {
		goto aP
	}
	dJ = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, p, bB)
	a = m.M
	h = dJ
aQ:
	if h == 0 {
		aa = p
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	dL = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[4])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bG == 0 {
		goto aR
	}
	dN = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, e, bF)
	a = m.M
	t = dN
aS:
	if t != 0 {
		goto aT
	}
	w = h
	x = 330
	y = 0
	goto d
aP:
	dK = m.Env.PyObject_GetAttr(m, p, bB)
	a = m.M
	h = dK
	goto aQ
aR:
	dO = m.Env.PyObject_GetAttr(m, e, bF)
	a = m.M
	t = dO
	goto aS
aT:
	I = m.Env.PySet_New(m, t)
	a = m.M
	if I == 0 {
		aa = t
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dQ = m.G23
	if dP == dQ {
		goto aU
	}
	u = h
	L = 0
	Y = b + 68
	Z = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	N = Fn261(m, u, Y, Z, 0)
	a = m.M
	Fn235(m, L)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bR = 330
	aC = 0
	if N == aC {
		c = bR
		d = aC
		goto a
	}
	aD = 0
	Fn300(m, N, aD, aD, aD)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		c = bR
		d = aC
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	aE = 0
	bU = 330
	if bT == aE {
		S = N
		T = bU
		U = aE
		goto c
	}
	c = bU
	d = aE
	goto a
aU:
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ + 1
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bK + 1
aW:
	aA = 2
	aB = b + 64
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		u = J
		L = K
		Y = aB
		Z = aA
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		u = J
		L = K
		Y = aB
		Z = aA
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = J
	L = K
	Y = aB
	Z = aA
	goto q
aO:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bV <= bW {
		b0 = bW
		goto F
	}
	c = 332
	d = bV
	goto a
h:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G11
	d3 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[9])))
	if ca == d2 {
		goto aX
	}
	d4 = m.G33
	if ca != d4 {
		goto aY
	}
aX:
	d5 = Fn431(m, f, cb)
	a = m.M
	v = d5
aZ:
	if v != 0 {
		goto a0
	}
	c = 335
	d = 0
	goto a
aL:
	dZ = m.Env.PyObject_GetItem(m, f, b3)
	a = m.M
	C = dZ
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ab = m.Env.PyObject_VectorcallMethod(m, d1, b+64, int32(-2147483646), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	if ab == 0 {
		c = 333
		d = 0
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto h
aY:
	d6 = m.Env.PyObject_GetItem(m, f, cb)
	a = m.M
	v = d6
	goto aZ
a0:
	d7 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[11])))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if cd == 0 {
		goto a1
	}
	d9 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, e, cc)
	a = m.M
	j = d9
a2:
	if j != 0 {
		goto a3
	}
	c = 336
	d = v
	goto a
a1:
	ea = m.Env.PyObject_GetAttr(m, e, cc)
	a = m.M
	j = ea
	goto a2
a3:
	eb = m.G9
	if j == eb {
		goto R
	}
	ec = m.G10
	if j == ec {
		goto R
	}
	ed = m.G5
	if j != ed {
		goto a4
	}
R:
	ee = m.G9
	cf = base.B2i32(j == ee)
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	ef = m.G5
	if v != ef {
		goto T
	}
	if cf == 0 {
		goto T
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[3])))
	ei = m.G5
	q = Fn252(m, eh)
	a = m.M
	if q != 0 {
		goto a6
	}
	c = 337
	d = ei
	goto a
a4:
	ce = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ce {
		cf = ce
		goto a5
	}
	z = j
	A = 336
	B = v
	goto g
T:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if cA <= 1073741823 {
		goto a7
	}
	D = f
	E = v
	goto w
a6:
	ej = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[12])))
	ek = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cj == 0 {
		goto a8
	}
	el = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, q, ci)
	a = m.M
	n = el
a9:
	en = m.G5
	if n != 0 {
		goto ba
	}
	w = q
	x = 337
	y = en
	goto d
a8:
	em = m.Env.PyObject_GetAttr(m, q, ci)
	a = m.M
	n = em
	goto a9
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	eo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ep = m.G23
	if eo == ep {
		goto bb
	}
	O = n
	aI = 0
	cq = -2147483648
	cr = b + 68
bc:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	P = Fn261(m, O, cr, cq, cs)
	a = m.M
	Fn235(m, aI)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	eq = m.G5
	cv = 337
	if P == 0 {
		c = cv
		d = eq
		goto a
	}
	aJ = 0
	Fn300(m, P, aJ, aJ, aJ)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(P)))
	er = m.G5
	if 1073741823 < cw {
		c = cv
		d = er
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cx
	cy = m.G5
	cz = 337
	if cx == 0 {
		S = P
		T = cz
		U = cy
		goto c
	}
	c = cz
	d = cy
	goto a
bb:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cm {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm + 1
bd:
	cn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cn {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cn + 1
be:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	O = aG
	aI = aH
	cq = 1
	cr = b + 64
	goto bc
a7:
	*(*int32)(unsafe.Add(a, uint32(f))) = cA + 1
	D = f
	E = v
	goto w
}
func Fn4280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, F, cV, ah, ai, aD, aj, aE, ak, aF, cW, aG, cX, aH, cY int32
	var aI, cZ, aJ, al, aK, c0, aL, c1, aM, am, aN, c2, aO, c3, aP, an int32
	var aQ, c4, aR, c5, aS, ao, aT, c6, aU, c7, aV, ap, c8, G, c9, da int32
	var db, H, aW, aX, aq, I, aY, aZ, J, a0, ar, as, at, a1, dc, a2 int32
	var dd, a3, a4, de, a5, df, a6, a7, dg, K, dh, a8, di, dj, dk, a9 int32
	var dl, ba, bb, c, s, l, L, n, bc, N, bd, be, dm, bf, bg, t int32
	var dn, o, do, bh, bi, bj, dp, dq, dr, O, bk, bl, P, bm, bn, Q int32
	var bo, bp, R, bq, br, S, bs, bt, bu, ds, bv, bw, bx, by, bz, d int32
	var bA, bB, bC, dt, au, du, u, bD, bE, dv, dw, dx, bF, i, dy, bG int32
	var dz, bH, dA, dB, j, T, bI, dC, dD, av, aw, bJ, bK, bL, bM, v int32
	var p, bN, bO, dE, dF, bP, U, bQ, bR, bS, bT, bU, bV, dG, dH, dI int32
	var dJ, bW, ax, bX, bY, w, dK, dL, dM, dN, V, bZ, b0, dO, b1, dP int32
	var x, dQ, dR, dS, dT, dU, W, dV, b2, dW, b3, dX, dY, ay, b4, b5 int32
	var b6, b7, dZ, d0, X, d1, b8, d2, b9, ca, d3, d4, Y, d5, cb, d6 int32
	var cc, d7, d8, d9, ea, cd, ce, cf, y, eb, ec, ed, ee, Z, cg, ch int32
	var z, h, ci, ef, az, eg, A, cj, ck, eh, ei, ej, cl, k, ek, el int32
	var aA, aB, cm, cn, co, cp, q, cq, B, cr, cs, aa, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, e, f, g, cC, C, r, D, cD, cE, cF, cG int32
	var ab, cH, cI, ac, cJ, cK, ad, cL, cM, ae, cN, cO, af, cP, cQ, ag int32
	var cR, cS, E int32
	var aC, em, en, eo, cT int64
	_, _, _, _ = db, dn, do, dr
	cU = m.G0
	b = cU - 128
	m.G0 = b
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	F = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	em = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	en = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	if l3 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59350
	do = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	bh = o + 4790
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto Y
	}
	bi = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto aa
	}
	bj = o + 20997
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, o+99579, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bu = m.G1
	Fn4056(m, bu+59343, 811, bu+2134)
	a = m.M
	E = 0
e:
	m.G0 = b + 128
	return E
l:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto A
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		E = r
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		E = r
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		E = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	E = r
	goto e
a:
	cC = m.G1
	Fn4056(m, cC+59343, f, cC+2134)
	a = m.M
	C = e
	r = 0
	D = g
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bA + 1
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
ad:
	bC = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[19])))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	du = *(*int32)(unsafe.Add(a, uint32(au)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dt, au, du)
	a = m.M
	if u == 0 {
		goto ae
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		i = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bD + 1
	i = u
C:
	dy = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[21])))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bH == 0 {
		goto af
	}
	dA = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, i, bG)
	a = m.M
	j = dA
ag:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto ah
	}
	if 1073741823 < T {
		goto D
	}
	bI = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	dC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dD = m.G23
	if dC == dD {
		goto ai
	}
	v = j
	p = 0
	bN = b + 64 | 4
	bO = -2147483645
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	bP = 0
	U = Fn4081(m, v, bN, bO, bP)
	a = m.M
	if p == bP {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto E
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if U != 0 {
		goto ak
	}
	e = c
	f = 833
	g = d
	goto a
F:
	ds = *(*int32)(unsafe.Add(a, uint32(N)+152))
	bv = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if bv != 0 {
		d = bv
		goto B
	}
	bw = 811
	bx = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		e = c
		f = bw
		g = bx
		goto a
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = by + 1
	e = c
	f = bw
	g = bz
	goto a
s:
	bc = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[17])))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[18])))
	if be < 1 {
		goto F
	}
	dm = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dm != 16 {
		goto F
	}
	bf = m.G1
	bg = be + -1
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[18]))) = bg
	t = *(*int32)(unsafe.Add(a, uint32(bf+871764+bg<<2)+3144))
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(t))) = cT
	dn = m.Env.PyObject_Init(m, t, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	d = t
	goto B
v:
	aq = 0
	switch l2 + -1 {
	case 0:
		ar = aq
		as = aq
		goto G
	case 1:
		aZ = aq
		goto H
	case 2:
		goto al
	default:
		goto V
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
w:
	cW = m.G1
	aG = 0
	cX = Fn4199(m, l3, l1+l2<<2, b+64, b+96, l2, ah, cW+59350, aG)
	a = m.M
	if cX < aG {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH != 0 {
		al = aH
		goto am
	}
	cY = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aI {
		goto an
	}
	cZ = m.G10
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aI + 1
an:
	aJ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	al = aJ
am:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK != 0 {
		am = aK
		goto ao
	}
	c0 = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aL {
		goto ap
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aL + 1
ap:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	am = aM
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN != 0 {
		an = aN
		goto aq
	}
	c2 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aO {
		goto ar
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aO + 1
ar:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	an = aP
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		ao = aQ
		goto as
	}
	c4 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aR {
		goto at
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aR + 1
at:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	ao = aS
as:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT != 0 {
		ap = aT
		goto au
	}
	c6 = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aU {
		goto av
	}
	c7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(c7))) = aU + 1
av:
	aV = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	ap = aV
au:
	if l2 != 0 {
		c = an
		s = am
		l = al
		L = ao
		n = ap
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		c = an
		s = am
		l = al
		L = ao
		n = ap
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 59350
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 100125
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, G+99579, b+32)
	a = m.M
	goto f
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto x
U:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto y
G:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	if as != 0 {
		a4 = as
		goto aA
	}
	dc = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a2 {
		goto aB
	}
	dd = m.G10
	*(*int32)(unsafe.Add(a, uint32(dd))) = a2 + 1
aB:
	a3 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = a3
aA:
	if ar != 0 {
		a7 = ar
		goto aC
	}
	de = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < a5 {
		goto aD
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = a5 + 1
aD:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = a6
aC:
	dg = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(dg)))
	if K < 1073741824 {
		goto aE
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
I:
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a9 {
		goto aF
	}
	dl = m.G10
	*(*int32)(unsafe.Add(a, uint32(dl))) = a9 + 1
aF:
	ba = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	bb = m.G5
	c = bb
	s = a7
	l = a4
	L = bb
	n = ba
	goto s
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a0 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	ar = aZ
	as = J
	goto G
al:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aY + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	aZ = I
	goto H
aE:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if K == 1073741823 {
		goto I
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = K + 2
	goto I
W:
	bh = o + 5543
	goto X
Y:
	bi = 1
	goto Z
aa:
	bj = o + 100125
	goto ab
ae:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto J
	}
	dv = m.G18
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bE, dw)
	a = m.M
	if dx != 0 {
		goto aI
	}
	e = c
	f = 833
	g = d
	goto a
J:
	bF = Fn4080(m, au)
	a = m.M
	if bF != 0 {
		i = bF
		goto C
	}
	e = c
	f = 833
	g = d
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
af:
	dB = m.Env.PyObject_GetAttr(m, i, bG)
	a = m.M
	j = dB
	goto ag
K:
	if bY == 0 {
		goto aJ
	}
	w = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	dL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	dM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	dN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	V = Fn4068(m, w+714092, dK, 0, dL, dM, dN)
	a = m.M
	if V != 0 {
		goto aK
	}
	e = c
	f = 835
	g = d
	goto a
ah:
	ax = 833
	if 1073741823 < T {
		e = c
		f = ax
		g = d
		goto a
	}
	bX = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		e = c
		f = ax
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = c
	f = ax
	g = d
	goto a
ai:
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
aL:
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bK + 1
aM:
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
	v = av
	p = aw
	bN = b + 64
	bO = 4
	goto aj
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	dG = m.G9
	if l == dG {
		goto N
	}
	dH = m.G10
	if l == dH {
		goto N
	}
	dI = m.G5
	if l != dI {
		goto aN
	}
N:
	dJ = m.G9
	bY = base.B2i32(l == dJ)
	goto K
aN:
	bW = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bW {
		bY = bW
		goto K
	}
	e = c
	f = 834
	g = d
	goto a
b:
	ci = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[19])))
	az = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[26])))
	eg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ef, az, eg)
	a = m.M
	if A == 0 {
		goto aO
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		k = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cj + 1
	k = A
O:
	ek = *(*int32)(unsafe.Add(a, uint32(k)+4))
	el = m.G23
	if ek == el {
		goto aP
	}
	q = 0
	cq = b + 64 | 4
	B = k
	cr = -2147483645
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cs = 0
	aa = Fn4081(m, B, cq, cr, cs)
	a = m.M
	if q == cs {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		goto t
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	if cu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto P
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if aa == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto Q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA <= 1073741823 {
		goto aR
	}
	C = h
	r = cz
	D = d
	goto l
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = z
	goto b
aJ:
	dO = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != dO {
		goto R
	}
	dP = m.G5
	if b1 != dP {
		goto R
	}
	x = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	dR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	dS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	dT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	dU = m.G5
	W = Fn4068(m, x+714108, dT, 0, dS, dR, dQ)
	a = m.M
	if W != 0 {
		goto aS
	}
	e = dU
	f = 838
	g = d
	goto a
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		h = V
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 == 0 {
		z = V
		goto c
	}
	h = V
	goto b
R:
	dX = m.G5
	if c != dX {
		goto aT
	}
	dY = m.G5
	ay = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[19])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23])))
	if b1 != dY {
		goto aU
	}
	b7 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[29])))
	d0 = m.G5
	X = Fn4068(m, b7+714124, b6, 0, b5, b4, dZ)
	a = m.M
	if X != 0 {
		goto aV
	}
	e = d0
	f = 842
	g = d
	goto a
aS:
	dV = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < b2 {
		h = W
		goto b
	}
	dW = m.G5
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = b3
	if b3 == 0 {
		z = W
		goto c
	}
	h = W
	goto b
aT:
	d7 = m.G9
	if n == d7 {
		goto S
	}
	d8 = m.G10
	if n == d8 {
		goto S
	}
	d9 = m.G5
	if n != d9 {
		goto aW
	}
S:
	ea = m.G9
	ce = base.B2i32(n == ea)
aX:
	if ce == 0 {
		goto aY
	}
	h = c
	goto b
aU:
	ca = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[30])))
	d4 = m.G5
	Y = Fn4068(m, ca+714140, b6, d, b5, b4, d3)
	a = m.M
	if Y != 0 {
		goto aZ
	}
	e = d4
	f = 846
	g = d
	goto a
aV:
	d1 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < b8 {
		h = X
		goto b
	}
	d2 = m.G5
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = b9
	if b9 == 0 {
		z = X
		goto c
	}
	h = X
	goto b
aZ:
	d5 = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < cb {
		h = Y
		goto b
	}
	d6 = m.G5
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = cc
	if cc == 0 {
		z = Y
		goto c
	}
	h = Y
	goto b
aW:
	cd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cd {
		ce = cd
		goto aX
	}
	e = c
	f = 853
	g = d
	goto a
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cf + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	y = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	Z = Fn4068(m, y+714156, eb, d, ec, ed, ee)
	a = m.M
	if Z == 0 {
		e = c
		f = 856
		g = d
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		h = Z
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		h = Z
		goto b
	}
	z = Z
	goto c
u:
	e = h
	f = 859
	g = d
	goto a
aO:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto a1
	}
	eh = m.G18
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, ck, ei)
	a = m.M
	if ej == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cl = Fn4080(m, az)
	a = m.M
	if cl == 0 {
		goto u
	}
	k = cl
	goto O
aP:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cm {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cm + 1
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn + 1
a3:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	q = aB
	cq = b + 64
	B = aA
	cr = 4
	goto aQ
aR:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	C = h
	r = cB
	D = d
	goto l
}
func Fn4842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aU, c7, T, aV, as, aW, at, aX, c8, c9, au, aY, av, aZ int32
	var U, da, db, dc, dd, de, a0, aw, ax, a1, df, a2, a3, ay, z, A int32
	var dg, dh, di, dj, a4, az, aA, aB, a5, V, a6, dk, a7, a8, B, dl int32
	var dm, a9, ba, bb, bc, bd, be, c, bf, bg, D, dn, aC, v, do, bh int32
	var aD, bi, aE, bj, dp, w, h, i, dq, bk, aF, dr, bl, ds, dt, o int32
	var bm, bn, du, dv, bo, dw, dx, dy, d, bp, bq, br, dz, dA, bs, bt int32
	var W, bu, dB, bv, X, bw, bx, E, dC, dD, dE, dF, aG, by, bz, dG int32
	var dH, dI, F, bA, G, bB, aH, aI, bC, bD, j, bE, bF, aJ, dJ, aK int32
	var p, H, bG, bH, bI, dK, bJ, bK, dL, dM, dN, aL, dO, dP, bL, bM int32
	var Y, Z, aM, bN, bO, bP, bQ, bR, bS, I, J, bT, bU, k, bV, aa int32
	var bW, bX, bY, ab, bZ, b0, b1, b2, b3, b4, dQ, C, ac, x, s, dR int32
	var b5, dS, dT, dU, dV, dW, aN, b6, aO, b7, dX, b8, aP, b9, dY, dZ int32
	var aQ, ca, cb, aR, cc, q, r, cd, ad, ce, cf, cg, ch, ci, cj, ae int32
	var ck, cl, af, cm, cn, ag, co, cp, cq, ah, cr, cs, ct, ai, cu, cv int32
	var cw, aj, cx, cy, cz, cA, cB, cC, cD, l, cE, K, cF, d0, d1, d2 int32
	var cG, cH, d3, d4, d5, cI, cJ, d6, d7, d8, aS, cK, d9, ea, eb, L int32
	var ec, ed, ee, ef, n, N, cL, O, e, f, g, ak, cM, cN, t, P int32
	var Q, al, cO, cP, am, cQ, cR, cS, cT, cU, u, y, cV, cW, an, cX int32
	var cY, ao, cZ, c0, R, ap, eg, eh, ei, aq, c1, c2, ar, c3, c4, c5 int32
	var S int32
	var ej, aT int64
	_, _, _, _, _, _ = dc, dl, dF, dI, dN, ei
	c6 = m.G0
	b = c6 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	aU = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	ej = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	if l3 == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto f
	}
	if T == 0 {
		goto I
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto J
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 14957
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 20997
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, U+99579, b+48)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ar == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	c5 = m.G1
	Fn4730(m, c5+14928, 23, c5+1802)
	a = m.M
	S = 0
h:
	m.G0 = b + 144
	return S
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	*(*int32)(unsafe.Add(a, uint32(b+96))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 14957
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 20997
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, ap+99579, b+80)
	a = m.M
	goto f
Z:
	R = z + 2
	goto d
aa:
	R = z + 3
	goto d
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[33])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[34])))
	if a6 < 1 {
		goto K
	}
	dk = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dk != 24 {
		goto K
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[34]))) = a8
	B = *(*int32)(unsafe.Add(a, uint32(a7+878964+a8<<2)+488))
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(B))) = aT
	dl = m.Env.PyObject_Init(m, B, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	c = B
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	bf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bf {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bg {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
ad:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aC = dn
ae:
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	if v == 0 {
		goto af
	}
	do = m.G5
	if v != do {
		goto ag
	}
af:
	bh = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bh != 0 {
		aC = bh
		goto ae
	}
	aD = 0
	w = aD
	h = aD
	i = aD
ah:
	dq = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[35])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bl == 0 {
		goto ai
	}
	ds = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, aF, bk)
	a = m.M
	o = ds
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bm = 0
	if o == bm {
		k = bm
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	du = m.G11
	dv = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[36])))
	if bn == du {
		goto ak
	}
	dw = m.G33
	if bn != dw {
		goto al
	}
ak:
	dx = Fn4843(m, o, bo)
	a = m.M
	d = dx
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	if d != 0 {
		goto an
	}
	I = o
	J = 0
L:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		k = J
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		k = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = J
b:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	aa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aa == bV {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ab == bY {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		goto o
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0
	if b0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b1
	if k == b1 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+88))
	dQ = m.G38
	C = 0
	ac = 27
	if b4 == C {
		q = C
		r = ac
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	s = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if x == s {
		goto q
	}
	dR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dR)+84))
	if b5&67108864 == 0 {
		goto ao
	}
	dS = Fn4846(m, x, s)
	a = m.M
	aQ = dS
M:
	if aQ == 0 {
		q = C
		r = ac
		goto e
	}
q:
	ca = m.G1
	Fn4730(m, ca+14928, 27, ca+1802)
	a = m.M
	Fn4847(m, D, b+140, b+136, b+112)
	a = m.M
	cb = 29
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		q = C
		r = cb
		goto e
	}
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc != 0 {
		goto ap
	}
	q = aR
	r = cb
e:
	cd = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = w
	if ad == 0 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		e = q
		f = c
		g = r
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		e = q
		f = c
		g = r
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		e = q
		f = c
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = q
	f = c
	g = r
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak == 0 {
		t = e
		P = f
		Q = g
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cM {
		t = e
		P = f
		Q = g
		goto j
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cN
	if cN != 0 {
		t = e
		P = f
		Q = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	t = e
	P = f
	Q = g
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al == 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cO {
		goto t
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if am == 0 {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	cU = m.G1
	Fn4730(m, cU+14928, Q, cU+1802)
	a = m.M
	u = 0
	y = P
k:
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an == 0 {
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto w
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ao == 0 {
		S = u
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cZ {
		S = u
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0
	if c0 != 0 {
		S = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	S = u
	goto h
O:
	a0 = (2 - l2) & 3
	if a0 == 0 {
		ay = l2
		goto aq
	}
	aw = l2
	ax = b + 128 + l2<<2
	a1 = a0
ar:
	df = *(*int32)(unsafe.Add(a, uint32(ax)))
	if df == 0 {
		R = aw
		goto d
	}
	a2 = aw + 1
	a3 = a1 + -1
	if a3 != 0 {
		aw = a2
		ax = ax + 4
		a1 = a3
		goto ar
	}
	ay = a2
aq:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = ay
	A = b + 128 + ay<<2
as:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if dg == 0 {
		R = z
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dh != 0 {
		goto at
	}
	R = z + 1
	goto d
W:
	dd = m.G1
	de = Fn4837(m, l3, aV, b+112, b+128, l2, T, dd+14957)
	a = m.M
	if de < 0 {
		goto f
	}
	goto O
I:
	if l2 != 2 {
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	goto i
J:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	c8 = m.G1
	c9 = Fn4837(m, l3, aV, b+112, b+128, l2, T, c8+14957)
	a = m.M
	if c9 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto O
X:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	goto J
at:
	di = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if di == 0 {
		goto Z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dj == 0 {
		goto aa
	}
	a4 = z + 4
	if a4 != 2 {
		z = a4
		A = A + 16
		goto as
	}
	goto i
K:
	dm = *(*int32)(unsafe.Add(a, uint32(V)+152))
	a9 = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if a9 != 0 {
		c = a9
		goto ab
	}
	ba = 0
	bb = 23
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		e = ba
		f = bc
		g = bb
		goto a
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	e = ba
	f = be
	g = bb
	goto a
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
ay:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bj + 1
az:
	dp = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	h = aE
	i = dp
	goto ah
ai:
	dt = m.Env.PyObject_GetAttr(m, aF, bk)
	a = m.M
	o = dt
	goto aj
c:
	l = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	if l != 0 {
		goto aA
	}
	t = 0
	P = c
	Q = 31
	goto j
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
al:
	dy = m.Env.PyObject_GetItem(m, o, bo)
	a = m.M
	d = dy
	goto am
an:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dz = m.G32
	if br == dz {
		goto aB
	}
	dA = m.G31
	if br != dA {
		goto aC
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bs != 2 {
		E = bs
		goto R
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		bv = bt
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu + 1
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bv = dB
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bw + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	aH = W
	aI = X
S:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Y = aH
	Z = aI
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	if h == aM {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if i == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS == 0 {
		goto P
	}
	goto c
aC:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aF
	}
	k = 0
	goto b
aG:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bA + 1
aH:
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		aH = F
		aI = G
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
	aH = F
	aI = G
	goto S
R:
	if E < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dC = m.G1
	dD = m.G26
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+99663, b)
	a = m.M
	k = 0
	goto b
aB:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bx == 2 {
		goto aG
	}
	E = bx
	goto R
aI:
	aG = 0
	if E < aG {
		k = aG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	by = m.G1
	if E != 0 {
		goto aJ
	}
	bz = 20997
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by + bz
	dG = m.G26
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, by+42843, b+16)
	a = m.M
	k = aG
	goto b
aJ:
	bz = 100125
	goto aK
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto U
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	p = m.T0[aK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	if p == aJ {
		bG = aJ
		goto aL
	}
	H = m.T0[aK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	if H != 0 {
		goto aM
	}
	bG = 1
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	dK = Fn4844(m)
	a = m.M
	if dK != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	bJ = m.G1
	if p != 0 {
		goto aO
	}
	bK = 20997
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + bK
	dL = m.G26
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, bJ+42843, b+32)
	a = m.M
aN:
	aL = 0
	if p == aL {
		k = aL
		goto b
	}
	I = p
	J = aL
	goto L
aM:
	dO = m.T0[aK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dP = Fn4845(m, dO)
	a = m.M
	if dP < 0 {
		I = p
		J = j
		goto L
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		Y = p
		Z = H
		goto x
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		Y = p
		Z = H
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	Y = p
	Z = H
	goto x
aO:
	bK = 100125
	goto aP
ap:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	if ae == 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cc
	if af == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ag == 0 {
		goto C
	}
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		goto C
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	if cp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cq
	ah = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ah == cq {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai == ct {
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		goto E
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	cw = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = w
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	if aj == cx {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if h == 0 {
		goto G
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cA {
		goto G
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cB
	if cB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if i == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto c
	}
	goto P
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+84))
	if -1 < dU {
		goto l
	}
	if -1 < b5 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dV&1073741824 == 0 {
		goto l
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if dW&64 == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aN == 0 {
		goto aQ
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if b6 < 1 {
		q = C
		r = ac
		goto e
	}
	aO = aN + 16
	b7 = b6
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dX == s {
		goto q
	}
	b8 = b7 + -1
	if b8 == 0 {
		q = C
		r = ac
		goto e
	}
	aO = aO + 4
	b7 = b8
	goto aR
l:
	dZ = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	aQ = dZ
	goto M
aQ:
	aP = x
aS:
	if aP == 0 {
		goto aT
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if b9 != s {
		aP = b9
		goto aS
	}
	goto q
aT:
	dY = m.G21
	aQ = base.B2i32(s == dY)
	goto M
aA:
	cE = 0
	K = 31
	cF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[35])))
	d1 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[37])))
	d2 = m.Env.PyDict_SetItem(m, l, d0, d1)
	a = m.M
	if d2 < cE {
		e = cE
		f = c
		g = K
		goto a
	}
	cG = 0
	cH = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[38])))
	d4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[39])))
	d5 = m.Env.PyDict_SetItem(m, l, d3, d4)
	a = m.M
	if d5 < cG {
		e = cG
		f = c
		g = K
		goto a
	}
	cI = 0
	cJ = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[40])))
	d7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[41])))
	d8 = m.Env.PyDict_SetItem(m, l, d6, d7)
	a = m.M
	if d8 < cI {
		e = cI
		f = c
		g = K
		goto a
	}
	aS = 0
	cK = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[42])))
	ea = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[43])))
	eb = m.Env.PyDict_SetItem(m, l, d9, ea)
	a = m.M
	if eb < aS {
		e = aS
		f = c
		g = K
		goto a
	}
	L = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	ed = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	ee = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[46])))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	n = Fn4729(m, L+722020, 8, ec, c, ed, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	if n == 0 {
		e = aS
		f = c
		g = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	if N == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= O {
		u = n
		y = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	if O == 1073741823 {
		u = n
		y = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		u = n
		y = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = n
	y = c
	goto k
}
func Fn5158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, dd, b, B, W, X, aD, Y, aE, Z, aF, aa, aG, ab, aH, ac int32
	var aI, ad, de, df, aJ, dg, aK, dh, aL, ae, aM, di, aN, dj, aO, af int32
	var aP, dk, aQ, dl, aR, ag, aS, dm, aT, dn, aU, ah, aV, do, aW, dp int32
	var aX, ai, aY, dq, aZ, dr, a0, aj, ds, C, dt, du, dv, D, a1, a2 int32
	var ak, a3, al, a4, am, a5, an, a6, E, a7, a8, ao, a9, dw, ap, dx int32
	var ba, dy, bb, aq, bc, dz, bd, dA, be, ar, bf, dB, bg, dC, bh, as int32
	var bi, dD, bj, dE, bk, at, bl, dF, bm, dG, bn, au, bo, dH, bp, dI int32
	var bq, t, F, u, v, G, w, dJ, br, c, dK, bs, dL, o, dM, bt int32
	var bu, bv, dN, dO, dP, H, bw, bx, I, by, bz, J, bA, bB, K, bC int32
	var bD, L, bE, bF, N, bG, bH, bI, dQ, bJ, bK, bL, dR, av, dS, x int32
	var bM, bN, dT, dU, dV, bO, f, dW, dX, aw, ax, bP, bQ, bR, bS, bT int32
	var p, y, bU, ay, i, bV, bW, bX, bY, dY, bZ, dZ, b0, d0, d1, b1 int32
	var b2, b3, b4, d2, az, d3, z, b5, b6, d4, d5, d6, b7, g, d7, d8 int32
	var aA, aB, b8, b9, ca, cb, e, h, cc, cd, d9, j, ce, k, cf, cg int32
	var ch, ci, cj, ck, ea, cl, eb, cm, ec, ed, cn, co, cp, ee, cq, ef int32
	var cr, eg, eh, cs, ei, ct, cu, ej, cv, l, ek, cw, el, cx, em, en int32
	var cy, cz, cA, eo, cB, cC, n, ep, cD, eq, cE, er, es, cF, cG, cH int32
	var et, cI, eu, cJ, ev, ew, ex, ey, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, q, r, cU, cV, cW, cX, d, cY, s, O, cZ, c0, P, c1 int32
	var c2, Q, c3, c4, R, c5, c6, S, c7, c8, T, c9, da, U, db, dc int32
	var A int32
	var aC, ez, eA, eB, eC int64
	_, _, _ = dv, dM, dP
	V = 0
	dd = m.G0
	b = dd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	B = m.G1
	ez = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eC
	if l3 == V {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76841
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	bt = o + 4790
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	if l2 < 1 {
		goto ac
	}
	bu = 6
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	if l2 < 1 {
		goto ae
	}
	bv = o + 20997
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, o+99579, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	bI = m.G1
	Fn5072(m, bI+74669, 23, bI+1422)
	a = m.M
	A = 0
c:
	m.G0 = b + 128
	return A
B:
	bK = 0
	if bK <= bJ {
		goto ag
	}
	d = 55
a:
	cY = m.G1
	Fn5072(m, cY+74669, d, cY+1422)
	a = m.M
	s = bK
C:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if T == 0 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto q
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		A = s
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		A = s
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		A = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	A = s
	goto c
ah:
	dQ = m.Env.PyObject_SetAttr(m, c, br, t)
	a = m.M
	bJ = dQ
	goto B
d:
	dJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[52])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bs == 0 {
		goto ah
	}
	dL = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, t)
	a = m.M
	bJ = dL
	goto B
u:
	switch l2 + -1 {
	case 0:
		a8 = V
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto ai
	default:
		goto Z
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
v:
	ad = 0
	de = m.G1
	df = Fn5159(m, l3, l1+l2<<2, b+64, ad, b+96, l2, W, de+76841, ad)
	a = m.M
	if df < ad {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ != 0 {
		ae = aJ
		goto aj
	}
	dg = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < aK {
		goto ak
	}
	dh = m.G10
	*(*int32)(unsafe.Add(a, uint32(dh))) = aK + 1
ak:
	aL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	ae = aL
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		af = aM
		goto al
	}
	di = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aN {
		goto am
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aN + 1
am:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	af = aO
al:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP != 0 {
		ag = aP
		goto an
	}
	dk = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aQ {
		goto ao
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = aQ + 1
ao:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	ag = aR
an:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS != 0 {
		ah = aS
		goto ap
	}
	dm = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aT {
		goto aq
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aT + 1
aq:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	ah = aU
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		ai = aV
		goto ar
	}
	do = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aW {
		goto as
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = aW + 1
as:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ai = aX
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aY != 0 {
		aj = aY
		goto at
	}
	dq = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aZ {
		goto au
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aZ + 1
au:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	aj = a0
at:
	if l2 != 0 {
		t = ae
		F = af
		u = ag
		v = ah
		G = ai
		w = aj
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ds != 0 {
		t = ae
		F = af
		u = ag
		v = ah
		G = ai
		w = aj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 100125
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, C+99579, b+32)
	a = m.M
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto v
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto w
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto x
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	goto y
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	goto z
Y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto A
D:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		ap = a8
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = dw
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if ap != 0 {
		aq = ap
		goto aC
	}
	dx = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ba {
		goto aD
	}
	dy = m.G10
	*(*int32)(unsafe.Add(a, uint32(dy))) = ba + 1
aD:
	bb = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	aq = bb
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc != 0 {
		ar = bc
		goto aE
	}
	dz = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < bd {
		goto aF
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = bd + 1
aF:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	ar = be
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf != 0 {
		as = bf
		goto aG
	}
	dB = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < bg {
		goto aH
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = bg + 1
aH:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	as = bh
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi != 0 {
		at = bi
		goto aI
	}
	dD = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bj {
		goto aJ
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bj + 1
aJ:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	at = bk
aI:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bl != 0 {
		au = bl
		goto aK
	}
	dF = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < bm {
		goto aL
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = bm + 1
aL:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	au = bn
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo != 0 {
		t = aq
		F = ar
		u = as
		v = at
		G = au
		w = bo
		goto d
	}
	dH = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bp {
		goto aM
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bp + 1
aM:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	t = aq
	F = ar
	u = as
	v = at
	G = au
	w = bq
	goto d
E:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	a8 = E
	goto D
F:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	goto E
G:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a5 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	goto F
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	goto G
ai:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	goto H
aa:
	bt = o + 5543
	goto ab
ac:
	bu = 1
	goto ad
ae:
	bv = o + 100125
	goto af
ag:
	bL = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[53])))
	av = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[54])))
	dS = *(*int32)(unsafe.Add(a, uint32(av)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dR, av, dS)
	a = m.M
	if x == 0 {
		goto aS
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		f = x
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + 1
	f = x
I:
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dX = m.G23
	if dW == dX {
		goto aT
	}
	bT = b + 68
	p = 0
	y = f
	bU = -2147483648
aU:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	i = Fn5068(m, y, bT, bU, ay)
	a = m.M
	if p == ay {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if i != 0 {
		goto aV
	}
	d = 56
	goto a
aS:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto K
	}
	dT = m.G18
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bN, dU)
	a = m.M
	if dV != 0 {
		goto aW
	}
	d = 56
	goto a
K:
	bO = Fn5074(m, av)
	a = m.M
	if bO != 0 {
		f = bO
		goto I
	}
	d = 56
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
aX:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	bT = b + 64
	p = ax
	y = aw
	bU = 1
	goto aU
aV:
	dY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[55])))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+76))
	if b0 == 0 {
		goto aZ
	}
	d0 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, c, bZ, i)
	a = m.M
	b1 = d0
a0:
	if 0 <= b1 {
		goto a1
	}
	q = i
	r = 56
s:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		d = r
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		d = r
		goto a
	}
	cW = q
	cX = r
a2:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	d = cX
	goto a
aZ:
	d1 = m.Env.PyObject_SetAttr(m, c, bZ, i)
	a = m.M
	b1 = d1
	goto a0
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	b4 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[53])))
	az = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[56])))
	d3 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, d2, az, d3)
	a = m.M
	if z == 0 {
		goto a3
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		g = z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b5 + 1
	g = z
N:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d8 = m.G23
	if d7 == d8 {
		goto a4
	}
	e = 0
	h = g
	cc = b + 68
	cd = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d9 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[57])))
	if j == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ce + 1
a7:
	k = m.Env.PyObject_Vectorcall(m, h, cc, cd, j)
	a = m.M
	if e == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ch {
		goto O
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	if ci != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto P
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	if k != 0 {
		goto a8
	}
	d = 57
	goto a
a3:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto Q
	}
	d4 = m.G18
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, b6, d5)
	a = m.M
	if d6 != 0 {
		goto a9
	}
	d = 57
	goto a
Q:
	b7 = Fn5074(m, az)
	a = m.M
	if b7 != 0 {
		g = b7
		goto N
	}
	d = 57
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
a4:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b8 + 1
ba:
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
bb:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	e = aB
	h = aA
	cc = b + 64
	cd = 2
	goto a5
a6:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto S
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	cQ = 57
	if e == 0 {
		d = cQ
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		d = cQ
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	cT = 57
	if cS != 0 {
		d = cT
		goto a
	}
	cW = e
	cX = cT
	goto a2
a8:
	ea = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[58])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if cm == 0 {
		goto bc
	}
	ec = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, c, cl, k)
	a = m.M
	cn = ec
bd:
	if 0 <= cn {
		goto be
	}
	q = k
	r = 57
	goto s
bc:
	ed = m.Env.PyObject_SetAttr(m, c, cl, k)
	a = m.M
	cn = ed
	goto bd
be:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	ee = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[59])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ef)+76))
	if cr == 0 {
		goto bf
	}
	eg = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, c, cq, w)
	a = m.M
	cs = eg
bg:
	if 0 <= cs {
		goto bh
	}
	d = 58
	goto a
bf:
	eh = m.Env.PyObject_SetAttr(m, c, cq, w)
	a = m.M
	cs = eh
	goto bg
bh:
	ei = m.G5
	if v != ei {
		goto bi
	}
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct != 0 {
		l = ct
		goto U
	}
	d = 59
	goto a
U:
	ek = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[60])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(el)+76))
	if cx == 0 {
		goto bj
	}
	em = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, cw, l)
	a = m.M
	cy = em
bk:
	if 0 <= cy {
		goto bl
	}
	q = l
	r = 59
	goto s
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	ej = m.G11
	cv = Fn5068(m, ej, b+68, -2147483647, cu)
	a = m.M
	if cv != 0 {
		l = cv
		goto U
	}
	d = 59
	goto a
bj:
	en = m.Env.PyObject_SetAttr(m, c, cw, l)
	a = m.M
	cy = en
	goto bk
bl:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	eo = m.G5
	if u != eo {
		goto bm
	}
	cB = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cB != 0 {
		n = cB
		goto W
	}
	d = 60
	goto a
W:
	ep = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[61])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cE == 0 {
		goto bn
	}
	er = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, n)
	a = m.M
	cF = er
bo:
	if 0 <= cF {
		goto bp
	}
	q = n
	r = 60
	goto s
bm:
	cC = m.Env.PySequence_List(m, u)
	a = m.M
	if cC != 0 {
		n = cC
		goto W
	}
	d = 60
	goto a
bn:
	es = m.Env.PyObject_SetAttr(m, c, cD, n)
	a = m.M
	cF = es
	goto bo
bp:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	et = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[62])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if cJ == 0 {
		goto bq
	}
	ev = m.G5
	ew = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, c, cI, ev)
	a = m.M
	cK = ew
br:
	if 0 <= cK {
		goto bs
	}
	d = 61
	goto a
bq:
	ex = m.G5
	ey = m.Env.PyObject_SetAttr(m, c, cI, ex)
	a = m.M
	cK = ey
	goto br
bs:
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		s = cL
		goto C
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	s = cN
	goto C
}
func Fn5639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, eC, b, g, bH, bI, p, bJ, bK, eD, bb, bc, bL, bM, bN, eE int32
	var eF, s, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aB, bY, aC, eG int32
	var eH, eI, l, bZ, eJ, bd, eK, Z, b0, b1, eL, eM, eN, b2, r, b3 int32
	var b4, x, b5, eO, b6, eP, eQ, b7, eR, eS, eT, eU, b8, c, b9, ca int32
	var cb, cc, cd, d, ce, eV, cf, eW, cg, eX, eY, h, ch, ci, eZ, e0 int32
	var cj, ck, cl, aD, aE, e1, cm, e2, be, aF, aG, aH, cn, aI, f, aa int32
	var co, t, i, j, e3, e4, cp, e5, bf, cq, bg, cr, cs, bh, bi, ct int32
	var cu, e6, e7, e8, cv, cw, cx, cy, cz, cA, cB, cC, cD, e9, fa, P int32
	var cE, cF, y, cG, cH, fb, cI, fc, cJ, fd, fe, cK, cL, cM, cN, ff int32
	var cO, fg, cP, fh, fi, q, cQ, cR, fj, fk, aJ, cS, bj, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, bk, c1, bl, e, aK, c2, fl, fm, c3, c4, aL int32
	var c5, fn, c6, bm, c7, c8, ab, fo, fp, fq, fr, bn, c9, da, fs, ft int32
	var fu, aM, db, bo, dc, dd, bp, de, ac, ad, df, dg, n, dh, di, fv int32
	var bq, z, ae, dj, fw, fx, dk, dl, dm, dn, do, k, o, dp, dq, dr int32
	var ds, dt, du, fy, fz, Q, dv, dw, dx, dy, dz, dA, dB, dC, u, dD int32
	var dE, fA, br, fB, fC, dF, dG, bs, dH, bt, bu, dI, dJ, dK, dL, fD int32
	var dM, dN, fE, fF, fG, dO, dP, dQ, aN, dR, aO, aP, aQ, aR, af, bv int32
	var bw, bx, by, bz, dS, dT, ag, ah, ai, aj, ak, aS, al, dU, dV, dW int32
	var dX, dY, dZ, d0, bA, bB, bC, bD, bE, d1, d2, d3, d4, d5, d6, bF int32
	var R, S, T, U, A, V, W, X, Y, d7, d8, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, d9, ea, am, an, ao, ap, aq, ar, as, a1, a2, a3, a4 int32
	var a5, a6, a7, eb, ec, at, au, a8, B, C, D, ed, ee, ef, eg, eh int32
	var ei, ej, bG, av, aw, ax, ay, az, aA, ek, el, E, F, G, H, I int32
	var em, en, v, J, K, L, a9, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ba, fH, fI, fJ, ex, ey, ez, eA, eB, N, O int32
	var fK int64
	_, _, _, _, _ = eI, fr, fu, fG, fJ
	w = 0
	eC = m.G0
	b = eC - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == w {
		N = b
		O = w
		goto b
	}
	bH = 1
	if bH < l2 {
		goto am
	}
	bI = bH
an:
	p = m.Env.PyTuple_FromArray(m, l1+4, bI+-1)
	a = m.M
	if p != 0 {
		goto ao
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		N = b
		O = w
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK == 0 {
		eu = b
		ev = w
		ew = g
		goto A
	}
	N = b
	O = w
b:
	m.G0 = N + 112
	return O
a:
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		goto B
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ey
	if ey != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ez {
		goto C
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eA
	if eA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	eB = m.G1
	Fn5423(m, eB+49205, 391, eB+1681)
	a = m.M
	N = b
	O = w
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba + 49287
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba + 100125
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, ba+99579, b+80)
	a = m.M
	goto a
A:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	N = eu
	O = ev
	goto b
ao:
	eD = m.G1
	fK = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fK
	if l3 == 0 {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb < 0 {
		goto a
	}
	if bb == 0 {
		goto E
	}
	if l2 == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
ap:
	bM = 1
	if l2 < bM {
		goto ar
	}
	bN = bM
as:
	eE = m.G1
	eF = Fn5541(m, l3, l1+l2<<2, b+104, g, b+100, bN, bb, eE+49287, 1)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eF < 0 {
		goto at
	}
	if 0 < l2 {
		l = s
		goto i
	}
	bO = (1 - l2) & 7
	if bO == 0 {
		bT = l2
		goto au
	}
	bP = l2
	bQ = bO
av:
	if s == 0 {
		goto D
	}
	bR = bP + 1
	bS = bQ + -1
	if bS != 0 {
		bP = bR
		bQ = bS
		goto av
	}
	bT = bR
au:
	if uint32(l2+6) < 7 {
		l = s
		goto i
	}
	bU = bT + -1
aw:
	if s == 0 {
		goto D
	}
	bV = bU + 8
	if bV != 0 {
		bU = bV
		goto aw
	}
	l = s
i:
	bZ = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[64])))
	bd = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[65])))
	eK = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, bd, eK)
	a = m.M
	if Z == 0 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		r = Z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0 + 1
	r = Z
F:
	b3 = 396
	b4 = 0
	x = m.Env.PyDict_Copy(m, g)
	a = m.M
	if x != 0 {
		goto ay
	}
	b5 = 0
	bA = b4
	bB = b5
	bC = b5
	bD = b3
	bE = r
G:
	d1 = bA
	d2 = bB
	d3 = bC
	d4 = bD
	d5 = bE
	d6 = 0
az:
	bF = 0
	R = d1
	S = d2
	T = d3
	U = d4
	A = d5
	V = d6
	W = bF
	X = bF
	Y = bF
c:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d7 {
		goto H
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d8
	if d8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if S == 0 {
		am = R
		an = T
		ao = U
		ap = V
		aq = W
		ar = X
		as = Y
		goto j
	}
	aT = R
	aU = S
	aV = T
	aW = U
	aX = V
	aY = W
	aZ = X
	a0 = Y
aA:
	d9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d9 {
		am = aT
		an = aV
		ao = aW
		ap = aX
		aq = aY
		ar = aZ
		as = a0
		goto j
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ea
	if ea != 0 {
		am = aT
		an = aV
		ao = aW
		ap = aX
		aq = aY
		ar = aZ
		as = a0
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	am = aT
	an = aV
	ao = aW
	ap = aX
	aq = aY
	ar = aZ
	as = a0
j:
	if ap == 0 {
		at = am
		au = an
		a8 = ao
		B = aq
		C = ar
		D = as
		goto k
	}
	a1 = am
	a2 = an
	a3 = ao
	a4 = ap
	a5 = aq
	a6 = ar
	a7 = as
aB:
	eb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eb {
		at = a1
		au = a2
		a8 = a3
		B = a5
		C = a6
		D = a7
		goto k
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ec
	if ec != 0 {
		at = a1
		au = a2
		a8 = a3
		B = a5
		C = a6
		D = a7
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	at = a1
	au = a2
	a8 = a3
	B = a5
	C = a6
	D = a7
k:
	if C == 0 {
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		goto l
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ef {
		goto m
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eg
	if eg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eh {
		goto n
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ei
	if ei != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	ej = m.G1
	Fn5423(m, ej+49205, a8, ej+1681)
	a = m.M
	bG = 0
	if au == bG {
		E = at
		F = b
		G = bG
		H = g
		I = p
		goto o
	}
	av = at
	aw = au
	ax = b
	ay = bG
	az = g
	aA = p
I:
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		E = av
		F = ax
		G = ay
		H = az
		I = aA
		goto o
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = el
	if el != 0 {
		E = av
		F = ax
		G = ay
		H = az
		I = aA
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	E = av
	F = ax
	G = ay
	H = az
	I = aA
o:
	if E == 0 {
		v = F
		J = G
		K = H
		L = I
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		v = F
		J = G
		K = H
		L = I
		goto d
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		v = F
		J = G
		K = H
		L = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = F
	J = G
	K = H
	L = I
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if a9 == 0 {
		goto p
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eo {
		goto p
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ep
	if ep != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	eq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eq {
		goto J
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = er
	if er != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	es = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < es {
		N = v
		O = J
		goto b
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = et
	if et != 0 {
		N = v
		O = J
		goto b
	}
	eu = v
	ev = J
	ew = K
	goto A
am:
	bI = l2
	goto an
E:
	if l2 < 1 {
		goto aC
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bY + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	l = aB
	goto i
ar:
	bN = l2
	goto as
at:
	if s == 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 49287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 100125
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aC+99579, b)
	a = m.M
	goto a
e:
	bA = b4
	bB = x
	bC = 0
	bD = b3
	bE = r
	goto G
K:
	d0 = 0
	a1 = dW
	a2 = c
	a3 = dX
	a4 = dY
	a5 = dZ
	a6 = d0
	a7 = d0
	goto aB
L:
	aS = 397
	al = 0
	if ah == al {
		R = al
		S = ag
		T = c
		U = aS
		A = f
		V = d
		W = ai
		X = aj
		Y = ak
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		R = al
		S = ag
		T = c
		U = aS
		A = f
		V = d
		W = ai
		X = aj
		Y = ak
		goto c
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		R = al
		S = ag
		T = c
		U = aS
		A = f
		V = d
		W = ai
		X = aj
		Y = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = al
	S = ag
	T = c
	U = aS
	A = f
	V = d
	W = ai
	X = aj
	Y = ak
	goto c
q:
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	ag = bv
	ah = bw
	ai = bx
	aj = by
	ak = bz
	goto L
r:
	if j == 0 {
		ag = aO
		ah = i
		ai = aP
		aj = aQ
		ak = aR
		goto L
	}
	af = j
	bv = aO
	bw = i
	bx = aP
	by = aQ
	bz = aR
	goto q
f:
	dR = 0
	aO = e
	aP = dR
	aQ = aN
	aR = dR
	goto r
N:
	dQ = 0
	aO = dQ
	aP = dQ
	aQ = dO
	aR = dP
	goto r
O:
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	fD = Fn5550(m)
	a = m.M
	if fD != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ
	dM = m.G1
	if z != 0 {
		goto aF
	}
	dN = 20997
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM + dN
	fE = m.G26
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, dM+42843, b+64)
	a = m.M
aE:
	dO = z
	dP = 0
	goto N
s:
	dI = 0
	af = k
	bv = bt
	bw = o
	bx = bu
	by = dI
	bz = dI
	goto q
Q:
	dH = m.G1
	Fn5423(m, dH+49205, 396, dH+1681)
	a = m.M
	v = b
	J = 0
	K = g
	L = p
	goto d
ax:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aH
	}
	eL = m.G18
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, b1, eM)
	a = m.M
	if eN == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	b2 = Fn5426(m, bd)
	a = m.M
	if b2 == 0 {
		goto Q
	}
	r = b2
	goto F
ay:
	eO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eO)+64))
	if b6 == 0 {
		goto aI
	}
	eP = m.G1
	eQ = m.Env.Py_EnterRecursiveCall(m, eP+10430)
	a = m.M
	if eQ != 0 {
		goto e
	}
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, r, p, x)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b7 != 0 {
		c = b7
		goto R
	}
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR != 0 {
		goto e
	}
	eS = m.G1
	eT = m.G19
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+41256)
	a = m.M
	goto e
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	cd = 0
	d = m.Env.PyList_New(m, cd)
	a = m.M
	if d != 0 {
		goto aJ
	}
	ce = m.G1
	Fn5423(m, ce+49205, 397, ce+1681)
	a = m.M
	av = cd
	aw = c
	ax = b
	ay = 0
	az = g
	aA = p
	goto I
aI:
	b8 = m.Env.PyObject_Call(m, r, p, x)
	a = m.M
	if b8 == 0 {
		goto e
	}
	c = b8
	goto R
aJ:
	eV = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[66])))
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cg == 0 {
		goto aK
	}
	eX = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, l, cf)
	a = m.M
	h = eX
aL:
	if h != 0 {
		goto aM
	}
	ch = 0
	dW = ch
	dX = 397
	dY = d
	dZ = ch
	goto K
aK:
	eY = m.Env.PyObject_GetAttr(m, l, cf)
	a = m.M
	h = eY
	goto aL
aM:
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eZ = m.G31
	if ci == eZ {
		goto aN
	}
	e0 = m.G32
	if ci != e0 {
		goto aO
	}
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if cj <= 1073741823 {
		goto aP
	}
	aI = 0
	f = h
	aa = 0
t:
	co = 0
	t = aI
	i = co
	j = co
u:
	if aa != 0 {
		goto aQ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e4 = m.G31
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e3 != e4 {
		goto aR
	}
	if cp <= t {
		goto g
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e5+t<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cq < 1073741824 {
		cs = cq
		bh = bf
		goto U
	}
	bi = bf
V:
	e = bi
	aK = t + 1
aS:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fl = m.G32
	if c2 == fl {
		goto aT
	}
	fm = m.G31
	if c2 != fm {
		goto aU
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c3 != 2 {
		ab = c3
		goto W
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c5 {
		c6 = c4
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c5 + 1
	fn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c6 = fn
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if c7 <= 1073741823 {
		dd = aL
		bp = bm
		de = c7
		goto X
	}
	ac = aL
	ad = bm
Y:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		k = ac
		o = ad
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	if dg == 0 {
		dm = ac
		dn = e
		do = ad
		goto Z
	}
	k = ac
	o = ad
h:
	if j == 0 {
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if i == 0 {
		goto w
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto w
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
aW:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, fz, b+104, int32(-2147483647), du)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aa
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if Q != 0 {
		goto aX
	}
	dx = 0
	bt = dx
	bu = dx
	goto s
ab:
	if 1073741823 < be {
		aI = aF
		f = aG
		aa = aH
		goto t
	}
	cn = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		aI = aF
		f = aG
		aa = aH
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aI = aF
	f = aG
	aa = aH
	goto t
aO:
	aD = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aD != 0 {
		goto aY
	}
	aE = 0
	aT = aE
	aU = h
	aV = c
	aW = 397
	aX = d
	aY = aE
	aZ = aE
	a0 = aE
	goto aA
aP:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	cl = 0
	be = ck
	aF = cl
	aG = h
	aH = cl
	goto ab
aY:
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(e1)+112))
	if cm == 0 {
		d1 = 0
		d2 = h
		d3 = c
		d4 = 397
		d5 = aD
		d6 = d
		goto az
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	be = e2
	aF = -1
	aG = aD
	aH = cm
	goto ab
g:
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if j == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
aZ:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	P = m.Env.PyObject_VectorcallMethod(m, fa, b+104, int32(-2147483647), cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto ad
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if P != 0 {
		goto a0
	}
	bk = 398
ae:
	c1 = m.G1
	Fn5423(m, c1+49205, bk, c1+1681)
	a = m.M
	bl = 0
af:
	av = d
	aw = c
	ax = b
	ay = bl
	az = g
	aA = p
	goto I
aQ:
	ct = m.T0[aa].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ct != 0 {
		e = ct
		aK = t
		goto aS
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto g
	}
	e6 = m.G27
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = Fn5458(m, cu, e7)
	a = m.M
	if e8 != 0 {
		goto a1
	}
	cv = 0
	dO = cv
	dP = cv
	goto N
U:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cs + 1
	bi = bh
	goto V
aR:
	if cp <= t {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cr {
		bi = bg
		goto V
	}
	cs = cr
	bh = bg
	goto U
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
a0:
	y = m.Env.PyNumber_Add(m, d, P)
	a = m.M
	if y == 0 {
		dW = d
		dX = 398
		dY = P
		dZ = 0
		goto K
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	fb = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[66])))
	fc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fc)+76))
	if cJ == 0 {
		goto a2
	}
	fd = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, l, cI, y)
	a = m.M
	cK = fd
a3:
	cL = 0
	if cL <= cK {
		goto a4
	}
	bA = d
	bB = cL
	bC = c
	bD = 398
	bE = y
	goto G
a2:
	fe = m.Env.PyObject_SetAttr(m, l, cI, y)
	a = m.M
	cK = fe
	goto a3
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	ff = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[69])))
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cP == 0 {
		goto a5
	}
	fh = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, l, cO)
	a = m.M
	q = fh
a6:
	cQ = 399
	if q == 0 {
		bk = cQ
		goto ae
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cR + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	aJ = m.Env.PyObject_VectorcallMethod(m, fk, b+104, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cS {
		goto z
	}
	bj = cS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		cU = bj
		goto a8
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT
a8:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if aJ == 0 {
		bk = cQ
		goto ae
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	cY = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < cZ {
		bl = cY
		goto af
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ + 1
	bl = c0
	goto af
a5:
	fi = m.Env.PyObject_GetAttr(m, l, cO)
	a = m.M
	q = fi
	goto a6
Z:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	k = dm
	o = do
	goto h
aU:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto a9
	}
	aN = 0
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(bp))) = de + 1
	ac = dd
	ad = bp
	goto Y
ba:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < db {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = db + 1
bb:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= dc {
		ac = aM
		ad = bo
		goto Y
	}
	dd = aM
	bp = bo
	de = dc
	goto X
W:
	if ab < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fo = m.G1
	fp = m.G26
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, fo+99663, b+32)
	a = m.M
	aN = 0
	goto f
aT:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c8 == 2 {
		goto ba
	}
	ab = c8
	goto W
bc:
	bn = 0
	if ab < bn {
		aN = bn
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	c9 = m.G1
	if ab == 1 {
		goto bd
	}
	da = 20997
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9 + da
	fs = m.G26
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, c9+42843, b+48)
	a = m.M
	aN = bn
	goto f
bd:
	da = 100125
	goto be
a9:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	fv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(fv)+112))
	z = m.T0[bq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if z == 0 {
		dJ = 0
		goto O
	}
	ae = m.T0[bq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ae == 0 {
		dJ = 1
		goto O
	}
	dj = 0
	fw = m.T0[bq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fx = Fn5547(m, fw, 2)
	a = m.M
	if !(dj <= fx) {
		aO = dj
		aP = n
		aQ = z
		aR = ae
		goto r
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		k = z
		o = ae
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		k = z
		o = ae
		goto h
	}
	dm = z
	dn = n
	do = ae
	goto Z
aX:
	dy = 0
	dz = m.Env.PySequence_Contains(m, Q, k)
	a = m.M
	if dz < dy {
		bt = Q
		bu = dy
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto ak
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if dz != 0 {
		t = aK
		i = o
		j = k
		goto u
	}
	dC = 0
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u == 0 {
		bt = 0
		bu = dC
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dD + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	dE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dE {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dE + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	fA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(fA <= br) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = br + 1
		fB = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(fB+br<<2))) = u
		t = aK
		i = o
		j = k
		goto u
	}
	fC = m.Env.PyList_Append(m, d, u)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto al
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	bs = 0
	if fC == bs {
		t = aK
		i = o
		j = k
		goto u
	}
	af = k
	bv = u
	bw = o
	bx = dC
	by = bs
	bz = bs
	goto q
aF:
	dN = 100125
	goto aG
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, bG, eb, ak, bH, a4, bI, a5, bJ, a6, ec, ed, a7, bK, a8 int32
	var bL, al, ee, ef, eg, a9, eh, ei, bM, ba, bb, bN, ej, bO, bP, bc int32
	var D, E, ek, el, em, en, bQ, F, bR, G, bd, eo, ep, l, bS, bT int32
	var bU, am, bV, bW, eq, er, bX, L, bY, be, bZ, b0, b1, N, b2, d int32
	var bf, es, bg, b3, et, eu, bh, ev, b4, ew, b5, ex, ey, g, bi, b6 int32
	var ez, eA, b7, b8, b9, an, ca, cb, cc, cd, eB, ce, cf, eC, ao, bj int32
	var ap, aq, cg, e, ar, O, bk, j, r, c, s, o, t, h, u, i int32
	var v, eD, eE, ch, eF, bl, ci, bm, cj, bn, ck, bo, cl, cm, eG, eH int32
	var eI, bp, cn, co, cp, cq, bq, cr, cs, br, as, H, bs, eJ, eK, w int32
	var ct, cu, cv, eL, cw, eM, cx, eN, eO, x, cy, cz, cA, eP, cB, cC int32
	var cD, eQ, bt, cE, cF, cG, cH, cI, cJ, f, at, cK, eR, eS, cL, cM int32
	var au, cN, eT, cO, bu, cP, cQ, P, eU, eV, eW, eX, bv, cR, cS, eY int32
	var eZ, e0, av, cT, bw, cU, cV, cW, bx, Q, R, cX, cY, k, cZ, c0 int32
	var e1, by, q, S, c1, e2, e3, c2, c3, c4, c5, c6, n, p, c7, c8 int32
	var c9, da, db, dc, dd, de, e4, e5, I, bz, df, dg, dh, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, di, dj, fe, J, K, dk, dl, dm, dn, do, aw int32
	var dp, ff, fg, dq, ax, ay, az, aA, aB, aC, aD, bA, dr, ds, dt, bB int32
	var fh, du, dv, fi, fj, fk, aE, dw, bC, bD, bE, dx, dy, dz, dA, bF int32
	var T, U, V, W, X, Y, Z, aa, ab, dB, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, dC, dD, y, z, aP, A, aQ, aR, aS, B, C, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, aT, aU, aV, aW, aX, aY, dO int32
	var ac, ad, ae, af, ag, ah, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var aZ, dZ, d0, a0, d1, d2, ai, a1, fl, fm, fn, a2, d3, d4, a3, d5 int32
	var d6, d7, aj int32
	var fo, fp, fq, d8, d9 int64
	var fr float64
	_, _, _, _, _ = eg, eX, e0, fk, fn
	ea = m.G0
	b = ea - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bG = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eb
	fo = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fo
	if l3 == 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto c
	}
	if ak == 0 {
		goto H
	}
	bH = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto I
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 87479
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 20997
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, al+99579, b+48)
	a = m.M
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 == 0 {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d5 {
		goto k
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d6
	if d6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
k:
	d7 = m.G1
	Fn5423(m, d7+87396, 624, d7+1681)
	a = m.M
	aj = 0
e:
	m.G0 = b + 128
	return aj
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a2 == 0 {
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d3 {
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d4
	if d4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1 + 87479
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1 + 20997
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, a1+99579, b+80)
	a = m.M
	goto c
af:
	ai = D + 2
	goto a
ag:
	ai = D + 3
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bR + 1
ah:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	l = m.Env.PyObject_VectorcallMethod(m, ep, b+104, int32(-2147483647), bd)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	bU = 628
	if l != 0 {
		goto ai
	}
	am = 0
	aT = am
	aU = am
	aV = bU
	aW = bd
	aX = am
	aY = am
l:
	dO = m.G1
	Fn5423(m, dO+87396, aV, dO+1681)
	a = m.M
	ac = 0
	ad = aT
	ae = aU
	af = aW
	ag = aX
	ah = aY
aj:
	if ad == 0 {
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dP {
		goto m
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dQ
	if dQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	if ah == 0 {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dR {
		goto n
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dS
	if dS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	if ae == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	if ag == 0 {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dV {
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW
	if dW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if af == 0 {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dX {
		goto q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dY
	if dY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ == 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dZ {
		goto r
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d0
	if d0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == 0 {
		aj = ac
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d1 {
		aj = ac
		goto e
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d2
	if d2 != 0 {
		aj = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aj = ac
	goto e
K:
	bM = (2 - l2) & 3
	if bM == 0 {
		bc = l2
		goto ak
	}
	ba = l2
	bb = b + 120 + l2<<2
	bN = bM
al:
	ej = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ej == 0 {
		ai = ba
		goto a
	}
	bO = ba + 1
	bP = bN + -1
	if bP != 0 {
		ba = bO
		bb = bb + 4
		bN = bP
		goto al
	}
	bc = bO
ak:
	if uint32(l2+1) < 3 {
		goto f
	}
	D = bc
	E = b + 120 + bc<<2
am:
	ek = *(*int32)(unsafe.Add(a, uint32(E)))
	if ek == 0 {
		ai = D
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if el != 0 {
		goto an
	}
	ai = D + 1
	goto a
ac:
	a9 = 0
	eh = m.G1
	ei = Fn5541(m, l3, bH, b+104, a9, b+120, l2, ak, eh+87479, a9)
	a = m.M
	if ei < a9 {
		goto c
	}
	goto K
H:
	if l2 != 2 {
		goto ae
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	goto f
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = 0
	ec = m.G1
	ed = Fn5541(m, l3, bH, b+104, a6, b+120, l2, ak, ec+87479, a6)
	a = m.M
	if ed < a6 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto K
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	goto I
an:
	em = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if em == 0 {
		goto af
	}
	en = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if en == 0 {
		goto ag
	}
	bQ = D + 4
	if bQ != 2 {
		D = bQ
		E = E + 16
		goto am
	}
	goto f
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
as:
	bW = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	bX = 0
	L = m.Env.PyObject_VectorcallMethod(m, er, b+104, int32(-2147483646), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto s
	}
	be = bY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		b0 = be
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ
at:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	N = 0
	if L == N {
		aT = N
		aU = N
		aV = bU
		aW = bX
		aX = N
		aY = N
		goto l
	}
	b2 = 0
	d = m.Env.PyList_New(m, b2)
	a = m.M
	if d == 0 {
		bf = 0
		aT = L
		aU = bf
		aV = 630
		aW = b2
		aX = bf
		aY = bf
		goto l
	}
	es = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[76])))
	b3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b3 {
		bh = bg
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b3 + 1
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[76])))
	bh = eu
au:
	ev = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[66])))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if b5 == 0 {
		goto av
	}
	ex = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, G, b4)
	a = m.M
	g = ex
aw:
	if g != 0 {
		goto ax
	}
	bi = 0
	cb = bi
	cc = bi
	cd = bi
ay:
	dx = cb
	dy = 0
	dz = cc
	dA = cd
az:
	bF = 0
	T = dx
	U = dy
	V = bh
	W = bF
	X = dz
	Y = bF
	Z = bF
	aa = 0
	ab = dA
t:
	dB = 631
	if V == 0 {
		y = T
		z = U
		aP = W
		A = X
		aQ = dB
		aR = Y
		aS = Z
		B = aa
		C = ab
		goto u
	}
	aF = T
	aG = U
	aH = V
	aI = W
	aJ = X
	aK = dB
	aL = Y
	aM = Z
	aN = aa
	aO = ab
aA:
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dC {
		y = aF
		z = aG
		aP = aI
		A = aJ
		aQ = aK
		aR = aL
		aS = aM
		B = aN
		C = aO
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dD
	if dD != 0 {
		y = aF
		z = aG
		aP = aI
		A = aJ
		aQ = aK
		aR = aL
		aS = aM
		B = aN
		C = aO
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	y = aF
	z = aG
	aP = aI
	A = aJ
	aQ = aK
	aR = aL
	aS = aM
	B = aN
	C = aO
u:
	if z == 0 {
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto v
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	aT = L
	aU = aP
	aV = aQ
	aW = aR
	aX = aS
	aY = d
	goto l
av:
	ey = m.Env.PyObject_GetAttr(m, G, b4)
	a = m.M
	g = ey
	goto aw
g:
	bk = 0
	r = bk
	s = bh
	t = ar
	u = bk
	v = bk
	j = r
	c = s
	o = t
	h = u
	i = v
A:
	if O != 0 {
		goto aB
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eE = m.G31
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eD != eE {
		goto aC
	}
	if ch <= o {
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(eF+o<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ci < 1073741824 {
		bn = bl
		ck = ci
		goto L
	}
	bo = bl
M:
	f = bo
	at = o + 1
aD:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G32
	if cK == eR {
		goto aE
	}
	eS = m.G31
	if cK != eS {
		goto aF
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cL != 2 {
		P = cL
		goto N
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cN {
		cO = cM
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cN + 1
	eT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = eT
aG:
	bu = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cP <= 1073741823 {
		cV = au
		cW = cP
		bx = bu
		goto O
	}
	Q = au
	R = bu
P:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		n = Q
		p = R
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY == 0 {
		c4 = f
		c5 = Q
		c6 = R
		goto Q
	}
	n = Q
	p = R
i:
	if i == 0 {
		goto B
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		goto B
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c8
	if c8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
aH:
	if j == 0 {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto D
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = m.G12
	e5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[77])))
	if de != e4 {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz&1 == 0 {
		goto aJ
	}
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		K = I
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = df + 1
	K = I
R:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto S
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	dm = 0
	dn = Fn5549(m, n, L)
	a = m.M
	if dm <= dn {
		goto aK
	}
	dq = 632
aL:
	ax = dm
	ay = e
	az = K
	aA = c
	aB = dq
	aC = p
	aD = n
E:
	bA = 0
	aF = ax
	aG = ay
	aH = az
	aI = aA
	aJ = bA
	aK = aB
	aL = aC
	aM = aD
	aN = bA
	aO = bA
	goto aA
T:
	if 1073741823 < bj {
		e = ao
		ar = ap
		O = aq
		goto g
	}
	cg = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		e = ao
		ar = ap
		O = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = ao
	ar = ap
	O = aq
	goto g
aM:
	eB = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eB)+112))
	if ce != 0 {
		goto aN
	}
	cf = 0
	dx = g
	dy = an
	dz = cf
	dA = cf
	goto az
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ez = m.G31
	if b6 == ez {
		goto aO
	}
	eA = m.G32
	if b6 != eA {
		goto aP
	}
aO:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b7 <= 1073741823 {
		goto aQ
	}
	e = g
	ar = 0
	O = 0
	goto g
aP:
	an = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if an != 0 {
		goto aM
	}
	ca = 0
	cb = g
	cc = ca
	cd = ca
	goto ay
aQ:
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	b9 = 0
	ao = g
	bj = b8
	ap = b9
	aq = b9
	goto T
aN:
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = an
	bj = eC
	ap = -1
	aq = ce
	goto T
F:
	T = 0
	U = e
	V = c
	W = j
	X = bC
	Y = h
	Z = i
	aa = bD
	ab = bE
	goto t
j:
	dw = 0
	T = f
	U = e
	V = c
	W = j
	X = dw
	Y = h
	Z = i
	aa = aE
	ab = dw
	goto t
U:
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto V
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bB = 0
	fh = Fn5550(m)
	a = m.M
	if fh == bB {
		goto aR
	}
	bC = q
	bD = bB
	bE = 0
	goto F
aS:
	dq = 633
	goto aL
h:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		cs = bq
		goto aT
	}
	cr = bq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	cs = cr
aT:
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br < 1 {
		bt = cs
		cE = j
		goto aU
	}
	as = br
	H = j
	bs = br<<2 + -4
aV:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as <= eJ {
		goto aW
	}
	cD = H
aX:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = eQ
	cE = cD
aU:
	if 1073741823 < bt {
		goto Y
	}
	cF = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		cJ = cG
		goto aY
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	cJ = cI
aY:
	ac = cJ
	ad = L
	ae = cE
	af = h
	ag = i
	ah = d
	goto aj
aB:
	cl = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cl != 0 {
		f = cl
		at = o
		goto aD
	}
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto h
	}
	eG = m.G27
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = Fn5458(m, cm, eH)
	a = m.M
	if eI != 0 {
		goto aZ
	}
	bp = 0
	bC = bp
	bD = bp
	bE = bp
	goto F
L:
	*(*int32)(unsafe.Add(a, uint32(bn))) = ck + 1
	bo = bn
	goto M
aC:
	if ch <= o {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16+o<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cj {
		bo = bm
		goto M
	}
	bn = bm
	ck = cj
	goto L
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
a0:
	cD = w
	goto aX
aW:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(eK+bs)))
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ct + 1
a1:
	if H == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	eL = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[66])))
	eM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cx == 0 {
		goto a2
	}
	eN = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, G, cw)
	a = m.M
	x = eN
a3:
	cy = 636
	if x != 0 {
		goto a4
	}
	cz = 0
	ax = cz
	ay = cz
	az = d
	aA = w
	aB = cy
	aC = h
	aD = i
	goto E
a2:
	eO = m.Env.PyObject_GetAttr(m, G, cw)
	a = m.M
	x = eO
	goto a3
a4:
	cA = 0
	eP = m.Env.PyObject_DelItem(m, x, w)
	a = m.M
	if !(cA <= eP) {
		ax = cA
		ay = x
		az = d
		aA = w
		aB = cy
		aC = h
		aD = i
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if 1 < uint32(as) {
		as = as + -1
		H = w
		bs = bs + -4
		goto aV
	}
	goto a0
Q:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	n = c5
	p = c6
	goto i
aF:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto a5
	}
	aE = 0
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(bx))) = cW + 1
	Q = cV
	R = bx
	goto P
a6:
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cT + 1
a7:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= cU {
		Q = av
		R = bw
		goto P
	}
	cV = av
	cW = cU
	bx = bw
	goto O
N:
	if P < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eU = m.G1
	eV = m.G26
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, eU+99663, b)
	a = m.M
	aE = 0
	goto j
aE:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ == 2 {
		goto a6
	}
	P = cQ
	goto N
a8:
	bv = 0
	if P < bv {
		aE = bv
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	cR = m.G1
	if P == 1 {
		goto a9
	}
	cS = 20997
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cR + cS
	eY = m.G26
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, cR+42843, b+16)
	a = m.M
	aE = bv
	goto j
a9:
	cS = 100125
	goto ba
a5:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	by = *(*int32)(unsafe.Add(a, uint32(e1)+112))
	q = m.T0[by].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if q == 0 {
		dr = 0
		goto U
	}
	S = m.T0[by].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if S == 0 {
		dr = 1
		goto U
	}
	c1 = 0
	e2 = m.T0[by].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	e3 = Fn5547(m, e2, 2)
	a = m.M
	if e3 < c1 {
		T = c1
		U = e
		V = c
		W = j
		X = q
		Y = h
		Z = i
		aa = S
		ab = k
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		n = q
		p = S
		goto i
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		n = q
		p = S
		goto i
	}
	c4 = k
	c5 = q
	c6 = S
	goto Q
b:
	if J != 0 {
		K = J
		goto R
	}
	ax = 0
	ay = e
	az = c
	aA = c
	aB = 631
	aC = p
	aD = n
	goto E
bb:
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dg != 0 {
		goto bc
	}
	dj = di
bd:
	fe = m.Env.PyLong_FromLong(m, dj+1)
	a = m.M
	J = fe
	goto b
aI:
	fb = m.G34
	if de != fb {
		goto be
	}
	fr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fc = m.Env.PyFloat_FromDouble(m, base.F64_add(fr, float64(1)))
	a = m.M
	J = fc
	goto b
aJ:
	dg = bz & 2
	dh = int32(uint32(bz) >> 3)
	if dh == 1 {
		goto bb
	}
	if dh != 2 {
		goto bf
	}
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	d8 = fp<<30 | fq
	if dg != 0 {
		goto bg
	}
	d9 = d8
bh:
	e6 = m.Env.PyLong_FromLongLong(m, d9+1)
	a = m.M
	J = e6
	goto b
bf:
	e7 = m.G12
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+48))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	J = fa
	goto b
bg:
	d9 = 0 - d8
	goto bh
be:
	fd = m.Env.PyNumber_Add(m, c, I)
	a = m.M
	J = fd
	goto b
bc:
	dj = 0 - di
	goto bd
aK:
	if dn == 0 {
		r = c
		s = K
		t = at
		u = p
		v = n
		j = r
		c = s
		o = t
		h = u
		i = v
		goto A
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if do <= aw {
		goto ab
	}
	if aw <= do>>1 {
		goto ab
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw + 1
	ff = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ff+aw<<2))) = c
	r = c
	s = K
	t = at
	u = p
	v = n
	j = r
	c = s
	o = t
	h = u
	i = v
	goto A
ab:
	fg = m.Env.PyList_Append(m, d, c)
	a = m.M
	if fg != -1 {
		r = c
		s = K
		t = at
		u = p
		v = n
		j = r
		c = s
		o = t
		h = u
		i = v
		goto A
	}
	goto aS
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	du = m.G1
	if q != 0 {
		goto bj
	}
	dv = 20997
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du + dv
	fi = m.G26
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, du+42843, b+32)
	a = m.M
	bC = q
	bD = bB
	bE = 0
	goto F
bj:
	dv = 100125
	goto bk
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, cG, e, f, cH, cI, ad, aG, cJ, cK, cL, cM, R, cN, cO, cP int32
	var cQ, aH, ae, cR, aI, cS, cT, v, S, aJ, aK, cU, aL, aM, aN, aO int32
	var cV, cW, aP, af, aQ, aR, cX, ag, aS, cY, cZ, z, T, aT, aU, c0 int32
	var aV, aW, aX, aY, c1, c2, aZ, ah, a0, a1, a2, a3, a4, c3, c4, a5 int32
	var ai, c5, a6, c6, c7, o, a7, c8, c9, da, db, a8, a9, ba, bb, bc int32
	var U, dc, dd, V, de, df, A, B, bd, be, bf, bg, bh, bi, bj, bk int32
	var dg, bl, bm, aj, dh, bn, ak, di, bo, dj, dk, p, bp, dl, dm, dn int32
	var do, bq, br, bs, bt, bu, w, bv, W, dp, dq, C, bw, bx, by, bz int32
	var bA, bB, dr, X, bC, bD, ds, al, bE, dt, du, bF, dv, dw, dx, g int32
	var am, an, dy, D, dz, dA, ao, dB, dC, dD, r, dE, dF, dG, dH, dI int32
	var dJ, ap, bG, bH, E, bI, bJ, x, dK, bK, dL, bL, dM, dN, i, F int32
	var dO, bM, dP, bN, dQ, dR, aq, bO, dS, dT, dU, dV, ar, bP, bQ, bR int32
	var bS, Y, bT, bU, dW, bV, as, dX, bW, dY, dZ, j, y, d0, bX, d1 int32
	var bY, d2, d3, at, bZ, d4, d5, d6, d7, au, b0, q, b1, b2, d8, d9 int32
	var ea, eb, b3, b4, b5, b6, b7, ec, b8, av, ed, b9, ee, ef, eg, eh int32
	var ca, cb, G, ei, ej, ek, el, cc, cd, ce, aw, cf, em, cg, en, ch int32
	var eo, ep, ci, eq, er, es, h, ax, et, H, eu, ev, ay, ew, ex, ey int32
	var s, ez, eA, eB, eC, eD, eE, az, cj, ck, cl, I, cm, cn, eF, co int32
	var aA, eG, cp, eH, eI, eJ, eK, cq, aB, J, eL, eM, t, eN, eO, K int32
	var L, cr, cs, aC, aD, ct, cu, Z, u, aa, N, cv, O, cw, cx, P int32
	var cy, cz, eP, aE, cA, eQ, eR, cB, eS, Q, cC, ab, ac, cD, k, l int32
	var b, c, d, cE, eT, cF, eU, n int32
	aF = 0
	cG = m.G0
	e = cG - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cH {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	default:
		n = aF
	}
c:
	m.G0 = e + 16
	return n
o:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = eU
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7114(m, l0)
	a = m.M
	goto o
a:
	Fn7063(m, b)
	a = m.M
	Fn7063(m, c)
	a = m.M
	cE = 0
	Fn7063(m, cE)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eT == cE {
		goto d
	}
	Fn7306(m, 1)
	a = m.M
	cF = m.G1
	Fn7086(m, cF+40133, d, cF+964)
	a = m.M
	goto d
b:
	b = 0
	c = k
	d = l
	goto a
p:
	b = 0
	c = cD
	d = 237
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = v
	m.Env.PyObject_GC_Track(m, ac)
	a = m.M
	n = ac
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = z
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	n = ab
	goto c
s:
	bm = l2
	aj = bl
t:
	switch aj {
	case 0:
		goto X
	default:
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bm
	Fn7063(m, ds)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dt = m.G11
	du = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[78])))
	if bE == dt {
		goto Y
	}
	dv = m.G33
	if bE != dv {
		goto Z
	}
Y:
	dw = Fn7283(m, al, bF)
	a = m.M
	g = dw
aa:
	am = 0
	an = 244
	if g == am {
		Q = an
		goto e
	}
	dy = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[79])))
	dz = m.G5
	if D != dz {
		goto ab
	}
	dA = m.G5
	if g != dA {
		goto f
	}
	E = 1
g:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E == 0 {
		goto ac
	}
	dK = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[80])))
	dL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bL == 0 {
		goto ad
	}
	dM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, x, bK)
	a = m.M
	i = dM
ae:
	F = 245
	if i == 0 {
		Q = F
		goto e
	}
	dO = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[81])))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dP)+64))
	if bN == 0 {
		goto af
	}
	dQ = m.G1
	dR = m.Env.Py_EnterRecursiveCall(m, dQ+10430)
	a = m.M
	if dR == 0 {
		goto ag
	}
	b = i
	c = 0
	d = F
	goto a
v:
	bl = 0
	goto s
W:
	if l2 != 0 {
		goto ah
	}
	bi = 0
	b = bi
	c = bi
	d = 253
	goto a
V:
	if l2 != 0 {
		goto v
	}
	bh = 0
	b = bh
	c = bh
	d = 249
	goto a
U:
	if l2 != 0 {
		goto ai
	}
	bf = 0
	b = bf
	c = bf
	d = 243
	goto a
aj:
	c4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[82])))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a6 == 0 {
		goto ak
	}
	c6 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, ai, a5)
	a = m.M
	o = c6
al:
	a7 = 240
	if o == 0 {
		k = R
		l = a7
		goto b
	}
	c8 = m.G9
	if o == c8 {
		goto w
	}
	c9 = m.G10
	if o == c9 {
		goto w
	}
	da = m.G5
	if o != da {
		goto am
	}
w:
	db = m.G9
	ba = base.B2i32(o == db)
an:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if ba == 0 {
		goto v
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dd
	V = 241
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	A = Fn7097(m, df, e+8, -2147483647, U)
	a = m.M
	if A == U {
		k = U
		l = V
		goto b
	}
	B = 0
	Fn7136(m, A, B, B)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		k = B
		l = V
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		k = B
		l = V
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	b = 0
	c = B
	d = V
	goto a
T:
	if l2 != 0 {
		goto ao
	}
	a2 = 0
	b = a2
	c = a2
	d = 238
	goto a
S:
	if l2 != 0 {
		goto ap
	}
	cD = 0
	goto p
R:
	cI = m.G5
	if l2 == cI {
		goto aq
	}
	ad = 0
	aG = 235
	if l2 == ad {
		k = ad
		l = aG
		goto b
	}
	cJ = m.G1
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetString(m, cL, cJ+25902)
	a = m.M
	k = ad
	l = aG
	goto b
aq:
	cM = m.G1
	R = 0
	cN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[84])))
	cP = m.Env.PyObject_HasAttrWithError(m, cN, cO)
	a = m.M
	switch cP + 1 {
	case 0:
		b = R
		c = R
		d = 236
		goto a
	case 1:
		goto aj
	default:
	}
	cQ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[84])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aI == 0 {
		goto ar
	}
	cS = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	v = cS
as:
	if v == 0 {
		cD = R
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cU = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[85])))
	if aL == 0 {
		goto at
	}
	aM = m.G1
	aN = aL + -1
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[85]))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(aM+894756+aN<<2+2028)))
	m.Env.X_Py_NewReference(m, aO)
	a = m.M
	ac = aO
	goto q
ar:
	cT = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	v = cT
	goto as
at:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[86])))
	aP = m.Env.X_PyObject_GC_New(m, cW)
	a = m.M
	if aP != 0 {
		ac = aP
		goto q
	}
	af = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		n = af
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		n = af
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = af
	goto c
ap:
	cX = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[87])))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		z = ag
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[87])))
	z = cZ
au:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	c0 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[85])))
	if aV != 0 {
		aW = m.G1
		aX = aV + -1
		*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[85]))) = aX
		aY = *(*int32)(unsafe.Add(a, uint32(aW+894756+aX<<2+2028)))
		m.Env.X_Py_NewReference(m, aY)
		a = m.M
		ab = aY
		goto r
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[86])))
	aZ = m.Env.X_PyObject_GC_New(m, c2)
	a = m.M
	if aZ != 0 {
		ab = aZ
		goto r
	}
	ah = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		n = ah
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		n = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = ah
	goto c
ao:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		goto d
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = a4 + 1
	goto d
ak:
	c7 = m.Env.PyObject_GetAttr(m, ai, a5)
	a = m.M
	o = c7
	goto al
am:
	a8 = 0
	a9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if a9 < a8 {
		b = o
		c = a8
		d = a7
		goto a
	}
	ba = a9
	goto an
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bg + 1
av:
	bl = 1
	goto s
ah:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		goto d
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = bk + 1
	goto d
e:
	cC = 0
	b = cC
	c = cC
	d = Q
	goto a
aw:
	bm = dr
	aj = 1
	goto t
y:
	aj = 0
	goto t
ax:
	eP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[87])))
	cA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cA {
		cB = aE
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cA + 1
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[87])))
	cB = eR
ay:
	Fn7125(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	eS = Fn7315(m, cB)
	a = m.M
	n = eS
	goto c
X:
	dh = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[82])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	di = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bo == 0 {
		goto az
	}
	dj = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, ak, bn)
	a = m.M
	p = dj
aA:
	bp = 242
	if p == 0 {
		Q = bp
		goto e
	}
	dl = m.G9
	if p == dl {
		goto z
	}
	dm = m.G10
	if p == dm {
		goto z
	}
	dn = m.G5
	if p != dn {
		goto aB
	}
z:
	do = m.G9
	bs = base.B2i32(p == do)
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if bs != 0 {
		goto ax
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
aD:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	C = m.Env.PyObject_VectorcallMethod(m, dq, e+4, int32(-2147483647), W)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	by = 243
	if C == 0 {
		k = W
		l = by
		goto b
	}
	bz = Fn7314(m, l0, C, e+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if bz == 1 {
		goto aE
	}
	if bz != 0 {
		b = 0
		c = W
		d = by
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto aw
az:
	dk = m.Env.PyObject_GetAttr(m, ak, bn)
	a = m.M
	p = dk
	goto aA
aB:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if br < bq {
		b = p
		c = bq
		d = bp
		goto a
	}
	bs = br
	goto aC
aE:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto o
Z:
	dx = m.Env.PyObject_GetItem(m, al, bF)
	a = m.M
	g = dx
	goto aa
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eo = m.G11
	ep = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[78])))
	if ch == eo {
		goto aF
	}
	eq = m.G33
	if ch != eq {
		goto aG
	}
aF:
	er = Fn7283(m, x, ci)
	a = m.M
	h = er
aH:
	ax = 250
	if h == 0 {
		k = am
		l = ax
		goto b
	}
	et = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[89])))
	eu = m.G5
	if H != eu {
		goto aI
	}
	ev = m.G5
	if h != ev {
		goto h
	}
	I = 1
i:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto D
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if I == 0 {
		goto y
	}
	eF = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[90])))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if cp == 0 {
		goto aJ
	}
	eH = m.G9
	eI = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, aA, co, eH)
	a = m.M
	cq = eI
aK:
	aB = 0
	if aB <= cq {
		goto aL
	}
	b = 0
	c = aB
	d = 251
	goto a
ad:
	dN = m.Env.PyObject_GetAttr(m, x, bK)
	a = m.M
	i = dN
	goto ae
aM:
	b = g
	c = 0
	d = an
	goto a
aN:
	dF = m.G9
	if r == dF {
		goto E
	}
	dG = m.G10
	if r == dG {
		goto E
	}
	dH = m.G5
	if r != dH {
		goto aO
	}
E:
	dI = m.G9
	ap = base.B2i32(r == dI)
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if ap < 0 {
		goto aM
	}
	E = ap
	goto g
aQ:
	if g == D {
		E = 1
		goto g
	}
	dE = m.Env.PyUnicode_Equal(m, g, D)
	a = m.M
	E = base.B2i32(dE != 0)
	goto g
f:
	r = m.Env.PyObject_RichCompare(m, g, D, int32(2))
	a = m.M
	if r != 0 {
		goto aN
	}
	b = g
	c = 0
	d = an
	goto a
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dB = m.G34
	if ao == dB {
		goto f
	}
	dC = m.G12
	if ao != dC {
		goto aR
	}
	if g == D {
		E = 1
		goto g
	}
	goto f
aR:
	dD = m.G14
	if ao == dD {
		goto aQ
	}
	goto f
aO:
	dJ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	ap = dJ
	goto aP
G:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto H
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bQ
	if Y == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	dW = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[80])))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bW == 0 {
		goto aS
	}
	dY = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, as, bV)
	a = m.M
	j = dY
aT:
	y = 246
	if j == 0 {
		Q = y
		goto e
	}
	d0 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[91])))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d1)+64))
	if bY == 0 {
		goto aU
	}
	d2 = m.G1
	d3 = m.Env.Py_EnterRecursiveCall(m, d2+10430)
	a = m.M
	if d3 != 0 {
		k = j
		l = y
		goto b
	}
	at = 0
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, j, bX, at)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		q = bZ
		goto I
	}
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 != 0 {
		b = at
		c = j
		d = y
		goto a
	}
	d5 = m.G1
	d6 = m.G19
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetString(m, d7, d5+41256)
	a = m.M
	b = at
	c = j
	d = y
	goto a
af:
	ar = 0
	bP = m.Env.PyObject_Call(m, i, bM, ar)
	a = m.M
	if bP == ar {
		b = i
		c = ar
		d = F
		goto a
	}
	bQ = bP
	goto G
ag:
	aq = 0
	bO = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, i, bM, aq)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bO != 0 {
		bQ = bO
		goto G
	}
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS != 0 {
		b = i
		c = aq
		d = F
		goto a
	}
	dT = m.G1
	dU = m.G19
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	m.Env.PyErr_SetString(m, dV, dT+41256)
	a = m.M
	b = i
	c = aq
	d = F
	goto a
aS:
	dZ = m.Env.PyObject_GetAttr(m, as, bV)
	a = m.M
	j = dZ
	goto aT
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto J
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	d8 = m.G9
	if q == d8 {
		goto K
	}
	d9 = m.G10
	if q == d9 {
		goto K
	}
	ea = m.G5
	if q != ea {
		goto aV
	}
K:
	eb = m.G9
	b5 = base.B2i32(q == eb)
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto L
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	if b5 == 0 {
		goto aX
	}
aY:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ei = m.G9
	if G == ei {
		goto M
	}
	ej = m.G10
	if G == ej {
		goto M
	}
	ek = m.G5
	if G != ek {
		goto aZ
	}
M:
	el = m.G9
	ce = base.B2i32(G == el)
a0:
	if ce == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cf {
		cg = aw
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cf + 1
	em = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cg = em
a1:
	Fn7125(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	en = Fn7315(m, cg)
	a = m.M
	n = en
	goto c
aU:
	au = 0
	b0 = m.Env.PyObject_Call(m, j, bX, au)
	a = m.M
	if b0 == au {
		b = au
		c = j
		d = y
		goto a
	}
	q = b0
	goto I
a2:
	b = 0
	c = cc
	d = 248
	goto a
aZ:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if cd < cc {
		goto a2
	}
	ce = cd
	goto a0
a3:
	b = 0
	c = cb
	d = 247
	goto a
aX:
	ec = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[82])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if b9 == 0 {
		goto a4
	}
	ee = m.G9
	ef = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, av, b8, ee)
	a = m.M
	ca = ef
a5:
	cb = 0
	if ca < cb {
		goto a3
	}
	goto aY
a6:
	b = q
	c = b3
	d = y
	goto a
aV:
	b3 = 0
	b4 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b4 < b3 {
		goto a6
	}
	b5 = b4
	goto aW
a4:
	eg = m.G9
	eh = m.Env.PyObject_SetAttr(m, av, b8, eg)
	a = m.M
	ca = eh
	goto a5
aG:
	es = m.Env.PyObject_GetItem(m, x, ci)
	a = m.M
	h = es
	goto aH
N:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	cl = 0
	if az < cl {
		b = h
		c = cl
		d = ax
		goto a
	}
	I = az
	goto i
a7:
	eE = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	az = eE
	goto N
a8:
	if h == H {
		I = 1
		goto i
	}
	eD = m.Env.PyUnicode_Equal(m, h, H)
	a = m.M
	I = base.B2i32(eD != 0)
	goto i
h:
	s = m.Env.PyObject_RichCompare(m, h, H, int32(2))
	a = m.M
	if s == 0 {
		b = h
		c = am
		d = ax
		goto a
	}
	ez = m.G9
	if s == ez {
		goto P
	}
	eA = m.G10
	if s == eA {
		goto P
	}
	eB = m.G5
	if s != eB {
		goto a7
	}
P:
	eC = m.G9
	az = base.B2i32(s == eC)
	goto N
aI:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ew = m.G34
	if ay == ew {
		goto h
	}
	ex = m.G12
	if ay != ex {
		goto a9
	}
	if h == H {
		I = 1
		goto i
	}
	goto h
a9:
	ey = m.G14
	if ay == ey {
		goto a8
	}
	goto h
aJ:
	eJ = m.G9
	eK = m.Env.PyObject_SetAttr(m, aA, co, eJ)
	a = m.M
	cq = eK
	goto aK
aL:
	J = 252
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[92])))
	t = Fn7083(m, eM)
	a = m.M
	if t == 0 {
		k = aB
		l = J
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eO = m.G23
	if eN == eO {
		goto ba
	}
	Z = -2147483648
	u = t
	aa = e + 8
	N = 0
n:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	O = Fn7097(m, u, aa, Z, cv)
	a = m.M
	Fn7063(m, N)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto Q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if O == 0 {
		Q = J
		goto e
	}
	P = 0
	Fn7136(m, O, P, P)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cy {
		k = P
		l = J
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cz
	if cz != 0 {
		k = P
		l = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	b = 0
	c = P
	d = J
	goto a
ba:
	K = *(*int32)(unsafe.Add(a, uint32(t)+8))
	L = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
bc:
	aC = 1
	aD = e + 4
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		Z = aC
		u = K
		aa = aD
		N = L
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		Z = aC
		u = K
		aa = aD
		N = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Z = aC
	u = K
	aa = aD
	N = L
	goto n
}
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aV, c4, R, aW, ar, aX, as, aY, at, c5, c6, au, aZ, av int32
	var a0, S, c7, c8, c9, aw, da, db, a1, ax, ay, a2, dc, a3, a4, az int32
	var A, B, dd, de, df, dg, a5, C, a6, aA, a7, dh, di, d, a8, a9 int32
	var dj, ba, dk, bb, dl, dm, o, bc, bd, aB, dn, aC, be, bf, K, do int32
	var j, bg, bh, bi, bj, bk, dp, dq, q, bl, dr, ds, c, bm, bn, bo int32
	var bp, bq, br, D, dt, du, dv, dw, bs, aD, dx, dy, dz, dA, dB, bt int32
	var bu, dC, aE, bv, bw, dD, dE, bx, by, bz, dF, dG, dH, dI, dJ, T int32
	var dK, dL, r, dM, dN, E, U, bA, bB, bC, bD, h, bE, dO, dP, bF int32
	var dQ, bG, bH, dR, dS, dT, dU, bI, bJ, dV, dW, bK, dX, bL, dY, bM int32
	var dZ, d0, bN, d1, d2, bO, bP, d3, bQ, bR, d4, d5, d6, bS, d7, bT int32
	var bU, d8, d9, bV, bW, ea, bX, eb, bY, ec, bZ, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, s, b0, aF, F, b1, b2, b3, aG, V, i, W int32
	var L, en, b4, b5, b6, b7, X, eo, b8, b9, ep, aH, ca, aI, eq, l int32
	var Y, cb, Z, t, aa, cc, cd, er, ab, ce, ac, ad, ae, es, cf, et int32
	var cg, eu, ch, ev, aJ, aK, aL, ci, aM, ew, cj, ck, ex, cl, k, cm int32
	var ey, cn, co, cp, af, ez, eA, cq, cr, cs, eB, eC, eD, eE, u, eF int32
	var eG, p, ct, cu, cv, eH, eI, cw, eJ, eK, N, cx, cy, cz, cA, eL int32
	var eM, O, cB, cC, ag, cD, cE, ah, aN, aO, aP, aQ, aR, cF, cG, aS int32
	var aT, cH, v, w, x, y, z, cI, cJ, G, H, I, J, ai, aj, ak int32
	var al, cK, cL, g, e, f, cM, cN, cO, cP, cQ, cR, cS, n, am, cT int32
	var cU, an, cV, cW, P, ao, eN, eO, eP, ap, cX, cY, aq, cZ, c0, c1 int32
	var Q int32
	var eQ int64
	var c2, aU, eR float64
	_, _, _, _, _, _ = c9, dB, dJ, el, ep, eP
	c3 = m.G0
	b = c3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aV = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	eQ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eQ
	if l3 == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto g
	}
	if R == 0 {
		goto y
	}
	aW = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto z
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 63457
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 20997
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, S+99579, b+48)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	c1 = m.G1
	Fn8629(m, c1+63441, 116, c1+2648)
	a = m.M
	Q = b
i:
	m.G0 = Q + 144
	return 0
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap == 0 {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 63457
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 20997
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ao+99579, b+80)
	a = m.M
	goto g
ad:
	P = A + 2
	goto c
ae:
	P = A + 3
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a7 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	d = m.Env.PyObject_VectorcallMethod(m, di, b+128, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if d == 0 {
		goto ag
	}
	dj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[97])))
	dk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bb == 0 {
		goto ah
	}
	dl = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, aA, ba)
	a = m.M
	o = dl
ai:
	if o != 0 {
		goto aj
	}
	bc = 0
	g = 118
	e = bc
	f = bc
a:
	cM = m.G1
	Fn8629(m, cM+63441, g, cM+2648)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if e == 0 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto p
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		n = b
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		n = b
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		n = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = b
k:
	am = *(*int32)(unsafe.Add(a, uint32(n)+112))
	if am == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(n)+116))
	if an == 0 {
		Q = n
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cV {
		Q = n
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cW
	if cW != 0 {
		Q = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Q = n
	goto i
C:
	a1 = (2 - l2) & 3
	if a1 == 0 {
		az = l2
		goto ak
	}
	ax = l2
	ay = b + 112 + l2<<2
	a2 = a1
al:
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dc == 0 {
		P = ax
		goto c
	}
	a3 = ax + 1
	a4 = a2 + -1
	if a4 != 0 {
		ax = a3
		ay = ay + 4
		a2 = a4
		goto al
	}
	az = a3
ak:
	if uint32(l2+1) < 3 {
		goto j
	}
	A = az
	B = b + 112 + az<<2
am:
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if dd == 0 {
		P = A
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if de != 0 {
		goto an
	}
	P = A + 1
	goto c
aa:
	aw = 0
	da = m.G1
	db = Fn8691(m, l3, aW, b+128, aw, b+112, l2, R, da+63457, aw)
	a = m.M
	if db < aw {
		goto g
	}
	goto C
y:
	if l2 != 2 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	goto j
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	at = 0
	c5 = m.G1
	c6 = Fn8691(m, l3, aW, b+128, at, b+112, l2, R, c5+63457, at)
	a = m.M
	if c6 < at {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto C
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	goto z
an:
	df = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if df == 0 {
		goto ad
	}
	dg = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dg == 0 {
		goto ae
	}
	a5 = A + 4
	if a5 != 2 {
		A = a5
		B = B + 16
		goto am
	}
	goto j
D:
	cK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cK {
		g = aj
		e = ak
		f = al
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cL
	if cL != 0 {
		g = aj
		e = ak
		f = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	g = aj
	e = ak
	f = al
	goto a
d:
	if G == 0 {
		g = H
		e = I
		f = J
		goto a
	}
	ai = G
	aj = H
	ak = I
	al = J
	goto D
e:
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		G = v
		H = w
		I = y
		J = z
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		G = v
		H = w
		I = y
		J = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	G = v
	H = w
	I = y
	J = z
	goto d
r:
	cH = 0
	v = cH
	w = aS
	x = o
	y = aT
	z = cH
	goto e
E:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	if aP == 0 {
		G = aN
		H = aO
		I = aQ
		J = aR
		goto d
	}
	v = aN
	w = aO
	x = aP
	y = aQ
	z = aR
	goto e
G:
	if bu != 0 {
		goto as
	}
	dC = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[98])))
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bv {
		V = 1
		i = aE
		goto H
	}
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv + bw
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[98])))
	V = bw
	i = dE
H:
	W = V
	L = b + 143
at:
	en = m.G1
	b4 = 100
	b5 = base.I32_div_s(W, b4)
	b6 = W - b5*b4
	b7 = b6 >> 31
	X = b6 ^ b7 - b7
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en+474000+X<<1))))
	*(*uint16)(unsafe.Add(a, uint32(L+-3))) = uint16(eo)
	b8 = L + -2
	if 198 < uint32(W+99) {
		W = b5
		L = b8
		goto at
	}
	b9 = L + -3
	ep = base.B2i32(uint32(X) < 10)
	if uint32(X) < 10 {
		goto au
	}
	aH = b9
av:
	ca = b + 142 - aH
	if -1 < V {
		l = ca
		Y = aH
		goto aw
	}
	if uint32(X) < 10 {
		goto ax
	}
	aI = L + -4
ay:
	eq = 45
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(eq)
	l = ca + 1
	Y = aI
aw:
	if l == 1 {
		goto az
	}
	cb = 0
	if cb < l {
		goto aA
	}
	Z = cb
aB:
	t = m.Env.PyUnicode_New(m, Z, int32(127))
	a = m.M
	if t != 0 {
		goto aC
	}
	g = 126
	e = c
	f = i
	goto a
ag:
	bt = m.G1
	Fn8629(m, bt+63441, 117, bt+2648)
	a = m.M
	n = b
	goto k
ah:
	dm = m.Env.PyObject_GetAttr(m, aA, ba)
	a = m.M
	o = dm
	goto ai
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	if aB == 0 {
		goto I
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if dn == 0 {
		goto I
	}
	aC = 0
	be = 118
	bf = m.G5
	K = m.Env.PySlice_New(m, bf, d, bf)
	a = m.M
	if K == aC {
		aS = be
		aT = aC
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	j = m.T0[do].(func(*base.Module, int32, int32) int32)(m, o, K)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if j == 0 {
		aS = be
		aT = aC
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bk + 1
aD:
	dp = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	dq = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[99])))
	if q == 0 {
		goto aE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bl + 1
aF:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[100])))
	c = m.Env.PyObject_VectorcallMethod(m, ds, b+128, int32(-2147483647), q)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	D = 0
	if c != 0 {
		goto aG
	}
	g = 118
	e = 0
	f = D
	goto a
I:
	dx = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	dy = m.G1
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, dy+58385, b)
	a = m.M
	aS = 118
	aT = 0
	goto r
aE:
	aD = 0
	ah = j
	aN = j
	aO = 118
	aP = aD
	aQ = aD
	aR = aD
	goto E
aG:
	dt = m.G9
	if c == dt {
		goto O
	}
	du = m.G10
	if c == du {
		goto O
	}
	dv = m.G5
	if c != dv {
		goto aH
	}
O:
	dw = m.G9
	bu = base.B2i32(c == dw)
	goto G
aH:
	bs = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bs {
		bu = bs
		goto G
	}
	g = 119
	e = c
	f = 0
	goto a
as:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	if by == 0 {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz != 0 {
		goto aJ
	}
aI:
	dF = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = m.G1
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+58385, b+16)
	a = m.M
	g = 123
	e = c
	f = D
	goto a
aJ:
	T = 123
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[101])))
	r = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	if r == 0 {
		g = T
		e = c
		f = D
		goto a
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[102])))
	E = m.Env.PyUnicode_Join(m, dN, r)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto aK
	}
	if 1073741823 < U {
		goto P
	}
	bA = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bB == -1 {
		aG = E
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	h = m.Env.PyLong_FromSsize_t(m, bB)
	a = m.M
	if h != 0 {
		goto aL
	}
	g = 123
	e = c
	f = 0
	goto a
s:
	ai = aG
	aj = 123
	ak = c
	al = 0
	goto D
R:
	G = h
	H = 123
	I = c
	J = 0
	goto d
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	b3 = m.Env.PyObject_Size(m, c)
	a = m.M
	if b3 != -1 {
		V = b3
		i = F
		goto H
	}
	g = 124
	e = c
	f = F
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
	F = d
	goto f
aK:
	if 1073741823 < U {
		g = T
		e = c
		f = D
		goto a
	}
	b0 = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		g = T
		e = c
		f = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = T
	e = c
	f = D
	goto a
aL:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = m.G34
	if bE != dO {
		goto aM
	}
	dP = m.G5
	if h == dP {
		goto aN
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(bF) {
		goto aO
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bG = dQ * (1 - bF&3)
	if bG != 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH < 1073741824 {
		aF = bH
		goto t
	}
	F = d
	goto f
b:
	if s == 0 {
		goto R
	}
	F = s
	goto f
aM:
	d1 = m.G12
	if bE != d1 {
		goto aQ
	}
	d2 = m.G5
	if h == d2 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bO) {
		goto aR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(bP) {
		goto T
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = d3 * (1 - bP&3)
	if bQ != 0 {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bR {
		F = d
		goto f
	}
	aF = bR
	goto t
aN:
	dT = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dU)+48))
	if bI == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto l
	}
	dV = m.G35
	dW = m.G5
	bK = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, dW)
	a = m.M
	if dV != bK {
		s = bK
		goto b
	}
	dX = m.G35
	bL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bL {
		goto l
	}
	dY = m.G35
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = bM
	if bM != 0 {
		goto l
	}
	dZ = m.G35
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
l:
	d0 = m.G1
	bN = m.G5
	Fn8689(m, d, bN, d0+99491)
	a = m.M
	aG = bN
	goto s
v:
	eR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dS = m.Env.PyFloat_FromDouble(m, base.F64_sub(eR, aU))
	a = m.M
	s = dS
	goto b
aP:
	aU = base.F64_convert_i32_s(bG)
	goto v
aO:
	c2 = m.Env.PyLong_AsDouble(m, h)
	a = m.M
	if base.F64_ne(c2, float64(-1)) != 0 {
		aU = c2
		goto v
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		aU = float64(-1)
		goto v
	}
	goto R
aQ:
	em = m.Env.PyNumber_Subtract(m, d, h)
	a = m.M
	s = em
	goto b
u:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	if bV == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		goto m
	}
	ea = m.G35
	bX = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	if ea != bX {
		s = bX
		goto b
	}
	eb = m.G35
	bY = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bY {
		goto m
	}
	ec = m.G35
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = bZ
	if bZ != 0 {
		goto m
	}
	ed = m.G35
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ef
	ei = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+99970, b+32)
	a = m.M
	aG = h
	goto s
T:
	d7 = m.G12
	bT = *(*int32)(unsafe.Add(a, uint32(d7)+48))
	if bT == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto u
	}
	d8 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	s = d8
	goto b
aR:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if d6&1 == 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if bS < 1073741824 {
		aF = bS
		goto t
	}
	F = d
	goto f
aS:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d5 = m.Env.PyLong_FromSsize_t(m, d4*(1-bO&3)-bQ)
	a = m.M
	s = d5
	goto b
au:
	aH = b8
	goto av
ax:
	aI = b9
	goto ay
n:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+87)))
	if ey&1 == 0 {
		goto aT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		u = i
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cn + 1
	u = i
w:
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[103])))
	p = m.Env.PyObject_Format(m, u, eG)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto U
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if p == 0 {
		goto V
	}
	cv = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	cw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	eK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = Fn8700(m, b+128, 4, eJ+eK+42, cw<<25>>31+int32(uint32(cw)>>2)&7)
	a = m.M
	if N != 0 {
		goto aU
	}
	ah = p
	aN = 0
	aO = 125
	aP = k
	aQ = c
	aR = i
	goto E
az:
	ex = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	cl = m.Env.PyUnicode_FromOrdinal(m, ex)
	a = m.M
	if cl != 0 {
		k = cl
		goto n
	}
	g = 126
	e = c
	f = i
	goto a
aC:
	aa = Z - l
	cc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cc&32 == 0 {
		goto aV
	}
	if cc&64 != 0 {
		goto aW
	}
	cd = 28
aX:
	ab = t + cd
aY:
	if aa < 1 {
		goto W
	}
	if aa == 0 {
		goto W
	}
	base.MemoryFill(m, ab, int32(32), aa)
W:
	if l < 1 {
		k = t
		goto n
	}
	ce = l & 3
	if uint32(l) < 4 {
		aK = 0
		goto aZ
	}
	ac = 0
a0:
	ad = ab + aa + ac
	ae = Y + ac
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(es)
	cf = 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cf))))
	*(*uint8)(unsafe.Add(a, uint32(ad+cf))) = uint8(et)
	cg = 2
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cg))))
	*(*uint8)(unsafe.Add(a, uint32(ad+cg))) = uint8(eu)
	ch = 3
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ch))))
	*(*uint8)(unsafe.Add(a, uint32(ad+ch))) = uint8(ev)
	aJ = ac + 4
	if l&2147483644 != aJ {
		ac = aJ
		goto a0
	}
	if ce == 0 {
		k = t
		goto n
	}
	aK = aJ
aZ:
	aL = ab + (aK + Z - l)
	ci = ce
	aM = Y + aK
a1:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(ew)
	cj = 1
	ck = ci + -1
	if ck != 0 {
		aL = aL + cj
		ci = ck
		aM = aM + cj
		goto a1
	}
	k = t
	goto n
aA:
	Z = l
	goto aB
aV:
	er = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ab = er
	goto aY
aW:
	cd = 20
	goto aX
aU:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	eL = m.G26
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	O = Fn8624(m, eM, b+124, -2147483647)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ag = 125
	if O == 0 {
		g = ag
		e = c
		f = i
		goto a
	}
	Fn8704(m, O)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cD {
		g = ag
		e = c
		f = i
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cE
	if cE != 0 {
		g = ag
		e = c
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	g = ag
	e = c
	f = i
	goto a
V:
	v = 0
	w = 126
	x = k
	y = c
	z = i
	goto e
aT:
	co = *(*int32)(unsafe.Add(a, uint32(cm)+48))
	if co == 0 {
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+64))
	if cp == 0 {
		goto x
	}
	af = m.T0[cp].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if af == 0 {
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eA = m.G12
	if ez == eA {
		u = af
		goto w
	}
	cq = Fn8703(m, af)
	a = m.M
	if cq != 0 {
		u = cq
		goto w
	}
	goto V
x:
	cr = 0
	cs = 126
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		v = cr
		w = cs
		x = k
		y = c
		z = i
		goto e
	}
	eC = m.G1
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+64093)
	a = m.M
	v = cr
	w = cs
	x = k
	y = c
	z = i
	goto e
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dH, b, aD, dI, aE, aF, a3, aG, a4, aH, a5, aI, a6, dJ, dK, p int32
	var dL, a7, dM, a8, X, a9, dN, ba, dO, bb, Y, bc, dP, bd, dQ, be int32
	var Z, bf, dR, bg, dS, q, aa, bh, bi, ab, bj, bk, bl, ac, bm, aJ int32
	var aK, aL, y, bn, dT, bo, dU, bp, bq, br, bs, bt, dV, bu, dW, bv int32
	var ad, aM, ae, aN, dX, bw, dY, bx, af, dZ, by, d0, z, d1, bz, bA int32
	var d2, d3, d4, bB, bC, ag, bD, bE, ah, bF, bG, ai, bH, bI, bJ, aj int32
	var ak, al, bK, e, f, g, l, bL, bM, bN, bO, d5, aO, d6, A, bP int32
	var bQ, d7, d8, d9, bR, h, ea, eb, aP, aQ, bS, bT, bU, bV, bW, B int32
	var bX, r, c, bY, bZ, b0, b1, b2, ec, ed, b3, b4, am, b5, ee, aR int32
	var an, b6, ef, aS, ao, b7, eg, b8, aT, b9, ca, C, eh, ei, ej, ek int32
	var cb, cc, el, em, en, ap, cd, aq, ce, ar, cf, aU, cg, aV, ch, ci int32
	var cj, ck, D, E, F, G, cl, cm, d, cn, co, eo, ep, H, j, aW int32
	var eq, cp, n, er, s, es, I, et, eu, cq, cr, cs, ct, cu, cv, cw int32
	var k, t, u, v, cx, cy, cz, cA, cB, cC, ev, ew, ex, ey, cD, cE int32
	var cF, ez, cG, eA, aX, eB, as, cH, cI, eC, eD, eE, cJ, eF, aY, eG int32
	var at, cK, cL, eH, eI, eJ, cM, aZ, cN, o, cO, eK, a0, eL, J, cP int32
	var cQ, eM, eN, eO, cR, i, eP, eQ, a1, a2, cS, cT, cU, cV, w, cW int32
	var K, cX, cY, cZ, c0, c1, c2, au, av, c3, c4, L, c5, c6, c7, c8 int32
	var aw, ax, N, O, c9, da, eR, eS, eT, eU, eV, P, db, ay, dc, dd int32
	var de, df, Q, R, S, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, T, x, U, V, ds, dt, du, dv, dw, dx, az, dy, dz, aA, dA int32
	var dB, aB, dC, dD, aC, dE, dF, W int32
	var dG, eW, eX int64
	_, _, _, _, _ = d1, d4, ek, en, eV
	dH = m.G0
	b = dH - 128
	m.G0 = b
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dG
	aD = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dI
	eW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	if l3 == 0 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE <= -1 {
		goto b
	}
	if aE == 0 {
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
		goto B
	case 4:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 33632
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 20997
	d1 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto aj
	}
	bz = z + 4790
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 0 {
		goto al
	}
	bA = 4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, z+99579, b)
	a = m.M
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	bJ = m.G1
	Fn8917(m, bJ+33623, 372, bJ+2374)
	a = m.M
	W = 0
c:
	m.G0 = b + 128
	return W
l:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bL + 1
an:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bM + 1
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
ap:
	bO = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[109])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[110])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aO, d6)
	a = m.M
	if A == 0 {
		goto aq
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		h = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bP + 1
	h = A
C:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G23
	if ea == eb {
		goto ar
	}
	bW = b + 96 | 4
	B = h
	bX = -2147483645
	r = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	c = Fn8911(m, B, bW, bX)
	a = m.M
	if r == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto D
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if c == 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G32
	if b2 == ec {
		goto at
	}
	ed = m.G31
	if b2 != ed {
		goto au
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 != 4 {
		C = b3
		goto E
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b5 {
		aR = b4
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b5 + 1
	ee = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = ee
av:
	an = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b6 {
		aS = aR
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b6 + 1
	ef = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = ef
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b7 {
		b8 = aS
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7 + 1
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = eg
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if b9 <= 1073741823 {
		aV = aT
		ch = an
		ci = am
		cj = ao
		ck = b9
		goto F
	}
	D = aT
	E = an
	F = am
	G = ao
G:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		k = D
		t = E
		u = F
		v = G
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm == 0 {
		cs = c
		ct = D
		cu = E
		cv = F
		cw = G
		goto H
	}
	k = D
	t = E
	u = F
	v = G
d:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto I
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	ev = m.G9
	if l == ev {
		goto L
	}
	ew = m.G10
	if l == ew {
		goto L
	}
	ex = m.G5
	if l != ex {
		goto ay
	}
L:
	ey = m.G9
	cF = base.B2i32(l == ey)
az:
	ez = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[109])))
	if cF == 0 {
		goto aA
	}
	eA = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[111])))
	eB = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, cG, aX, eB)
	a = m.M
	if as == 0 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= cH {
		o = as
		goto e
	}
	aZ = as
	cN = cH
aC:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cN + 1
	o = aZ
e:
	cO = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[109])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[112])))
	eL = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, eK, a0, eL)
	a = m.M
	if J == 0 {
		goto aD
	}
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		i = J
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP + 1
	i = J
M:
	eP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eQ = m.G23
	if eP == eQ {
		goto aE
	}
	w = 0
	cW = b + 96 | 4
	K = i
	cX = -2147483643
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	cY = Fn8911(m, K, cW, cX)
	a = m.M
	if w == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c1 {
		goto N
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	if cY != 0 {
		c4 = cY
		L = o
		goto aG
	}
O:
	au = o
	av = 408
o:
	c3 = m.G1
	Fn8917(m, c3+33623, av, c3+2374)
	a = m.M
	c4 = 0
	L = au
aG:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto P
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c6
	if c6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	if L == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c8
	if c8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	T = t
	x = c4
	U = v
	V = u
Q:
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ds {
		goto R
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dt
	if dt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto T
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dx
	if dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB == 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto s
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		W = x
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		W = x
		goto c
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		W = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	W = x
	goto c
f:
	bK = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	e = aj
	f = ak
	g = al
	l = bK
	goto l
aH:
	if p == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
x:
	q = 0
	switch l2 {
	case 0:
		goto aI
	case 1:
		aJ = q
		aK = q
		aL = q
		goto U
	case 2:
		bk = q
		bl = q
		goto V
	case 3:
		bi = q
		goto W
	case 4:
		goto aJ
	default:
		goto ai
	}
y:
	dJ = m.G1
	dK = Fn9042(m, l3, l1+l2<<2, b+96, b+80, l2, aE, dJ+33632)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dK < 0 {
		goto aH
	}
	if p != 0 {
		X = p
		goto aK
	}
	dL = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < a7 {
		goto aL
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = a7 + 1
aL:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	X = a8
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 != 0 {
		Y = a9
		goto aM
	}
	dN = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ba {
		goto aN
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = ba + 1
aN:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	Y = bb
aM:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc != 0 {
		Z = bc
		goto aO
	}
	dP = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bd {
		goto aP
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bd + 1
aP:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	Z = be
aO:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bf != 0 {
		e = X
		f = Z
		g = Y
		l = bf
		goto l
	}
	dR = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bg {
		aj = X
		ak = Z
		al = Y
		goto f
	}
	dS = m.G10
	*(*int32)(unsafe.Add(a, uint32(dS))) = bg + 1
	aj = X
	ak = Z
	al = Y
	goto f
z:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a6 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a6 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	goto y
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	goto z
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	goto A
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	goto B
X:
	if aM != 0 {
		af = aM
		goto aU
	}
	dX = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bw {
		goto aV
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bw + 1
aV:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	af = bx
aU:
	if aN != 0 {
		e = ad
		f = af
		g = ae
		l = aN
		goto l
	}
	dZ = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < by {
		aj = ad
		ak = af
		al = ae
		goto f
	}
	d0 = m.G10
	*(*int32)(unsafe.Add(a, uint32(d0))) = by + 1
	aj = ad
	ak = af
	al = ae
	goto f
Y:
	dV = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bu {
		goto aW
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bu + 1
aW:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	ad = br
	aM = bs
	ae = bv
	aN = bt
	goto X
aI:
	dT = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bo {
		goto aX
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bo + 1
aX:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = 0
	br = bp
	bs = bq
	bt = bq
	goto Y
U:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bn + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if aK == 0 {
		br = y
		bs = aJ
		bt = aL
		goto Y
	}
	ad = y
	aM = aJ
	ae = aK
	aN = aL
	goto X
V:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bm + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	aJ = bk
	aK = ac
	aL = bl
	goto U
W:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	bk = ab
	bl = bi
	goto V
aJ:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	bi = aa
	goto W
aj:
	bz = z + 5543
	goto ak
al:
	bA = 0
	goto am
a:
	dr = m.G1
	Fn8917(m, dr+33623, 401, dr+2374)
	a = m.M
	T = e
	x = 0
	U = f
	V = g
	goto Q
aq:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto a2
	}
	d7 = m.G18
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d8)
	a = m.M
	if d9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bR = Fn8930(m, aO)
	a = m.M
	if bR == 0 {
		goto a
	}
	h = bR
	goto C
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bS + 1
a3:
	bT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bT {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bT + 1
a4:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto Z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	bW = b + 96
	B = aP
	bX = 4
	r = aQ
	goto as
g:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
aa:
	if j == 0 {
		goto t
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto t
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	di = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < di {
		goto u
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dj
	if dj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if Q == 0 {
		goto v
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dk {
		goto v
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dl
	if dl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if R == 0 {
		goto w
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto w
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	do = m.G1
	Fn8917(m, do+33623, 401, do+2374)
	a = m.M
	T = e
	x = 0
	U = f
	V = g
	goto Q
ab:
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		goto ac
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ac:
	Q = db
	R = dc
	S = dd
	goto aa
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	eR = Fn9084(m)
	a = m.M
	if eR != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	eS = m.G1
	eT = m.G26
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, eS+42843, b+64)
	a = m.M
a5:
	P = 0
	if N == P {
		Q = P
		R = P
		S = O
		goto aa
	}
	db = P
	ay = N
	dc = P
	dd = O
	goto ab
H:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	k = ct
	t = cu
	u = cv
	v = cw
	goto d
au:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ae
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ep)+112))
	j = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if j != 0 {
		goto a6
	}
	aW = 0
	aw = eo + 20997
	ax = aW
	N = aW
	O = aW
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(aV))) = ck + 1
	D = aV
	E = ch
	F = ci
	G = cj
	goto G
a7:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cd {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cd + 1
a8:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ce {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ce + 1
a9:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cf + 1
ba:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= cg {
		D = aU
		E = aq
		F = ap
		G = ar
		goto G
	}
	aV = aU
	ch = aq
	ci = ap
	cj = ar
	ck = cg
	goto F
E:
	if C < 5 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	eh = m.G1
	ei = m.G26
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+99663, b+32)
	a = m.M
	goto g
at:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == 4 {
		goto a7
	}
	C = ca
	goto E
bb:
	if C < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	cb = m.G1
	if C == 1 {
		goto bc
	}
	cc = 20997
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb + cc
	el = m.G26
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, cb+42843, b+48)
	a = m.M
	goto g
bc:
	cc = 100125
	goto bd
a6:
	eq = m.G1
	cp = 0
	n = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if n == 0 {
		aw = eq + 100125
		ax = 1
		N = 0
		O = cp
		goto h
	}
	er = m.G1
	s = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if s == 0 {
		aw = er + 20997
		ax = 2
		N = n
		O = cp
		goto h
	}
	es = m.G1
	I = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if I == 0 {
		aw = es + 20997
		ax = 3
		N = n
		O = s
		goto h
	}
	et = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	eu = Fn9083(m, et, 4)
	a = m.M
	if !(0 <= eu) {
		db = I
		ay = n
		dc = d
		dd = s
		goto ab
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		k = I
		t = n
		u = j
		v = s
		goto d
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		k = I
		t = n
		u = j
		v = s
		goto d
	}
	cs = d
	ct = I
	cu = n
	cv = j
	cw = s
	goto H
ay:
	cD = 0
	cE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cD <= cE {
		cF = cE
		goto az
	}
	au = cD
	av = 403
	goto o
af:
	au = 0
	av = 404
	goto o
aA:
	eF = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[113])))
	eG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, cG, aY, eG)
	a = m.M
	if at == 0 {
		goto be
	}
	cK = *(*int32)(unsafe.Add(a, uint32(at)))
	if cK < 1073741824 {
		aZ = at
		cN = cK
		goto aC
	}
	o = at
	goto e
aB:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bf
	}
	eC = m.G18
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cI, eD)
	a = m.M
	if eE == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cJ = Fn8930(m, aX)
	a = m.M
	if cJ == 0 {
		goto af
	}
	o = cJ
	goto e
be:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bg
	}
	eH = m.G18
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cL, eI)
	a = m.M
	if eJ == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cM = Fn8930(m, aY)
	a = m.M
	if cM != 0 {
		o = cM
		goto e
	}
bh:
	au = 0
	av = 406
	goto o
aD:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bi
	}
	eM = m.G18
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cQ, eN)
	a = m.M
	if eO == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cR = Fn8930(m, a0)
	a = m.M
	if cR == 0 {
		goto O
	}
	i = cR
	goto M
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cS + 1
bj:
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cT {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cT + 1
bk:
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto ag
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	w = a2
	cW = b + 96
	K = a1
	cX = 6
	goto aF
}
func Fn9537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, cJ, b, cK, ad, ae, ap, af, cL, cM, r, L, cN, cO, cP, N int32
	var aq, c, ag, cQ, ar, cR, as, cS, O, cT, cU, cV, at, au, cW, n int32
	var cX, av, aw, s, cY, ax, ay, az, d, cZ, aA, aB, t, aC, aD, aE int32
	var P, c0, u, aF, c1, Q, ah, aG, aH, aI, aJ, E, y, aK, aL, aM int32
	var F, aN, aO, aP, aQ, aR, aS, aT, aU, aV, R, c2, ai, v, c3, aW int32
	var aj, aX, ak, aY, c4, w, e, f, c5, aZ, c6, a0, c7, c8, p, c9 int32
	var da, a1, a2, a3, a4, db, S, dc, a5, dd, de, h, df, a6, a7, dg int32
	var dh, di, dj, a8, dk, a9, dl, ba, dm, dn, bb, do, dp, al, bc, bd int32
	var dq, dr, T, be, bf, bg, ds, U, dt, bh, du, bi, dv, dw, bj, dx int32
	var bk, dy, dz, g, dA, bl, bm, dB, dC, dD, dE, bn, dF, G, bo, bp int32
	var bq, br, bs, bt, dG, bu, dH, dI, bv, dJ, bw, dK, bx, dL, dM, i int32
	var by, bz, bA, dN, dO, H, bB, am, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, dP, bP, dQ, bQ, dR, dS, dT, bR, dU, dV, dW int32
	var dX, z, bS, bT, bU, bV, I, J, bW, bX, j, V, bY, bZ, W, b0 int32
	var b1, b2, A, o, B, C, dY, b3, dZ, d0, d1, b4, d2, d3, d4, d5 int32
	var k, b5, b6, b7, b8, d6, d7, d8, d9, ea, an, b9, ca, eb, X, x int32
	var cb, Y, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, Z int32
	var cp, cq, cr, cs, ct, cu, cv, l, aa, cw, cx, q, ab, cy, cz, cA int32
	var cB, cC, cD, cE, cF, D, ac, cG, cH, cI, K int32
	var ec int64
	var ed, ee float64
	_, _ = cP, cV
	ao = 0
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	cK = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	if l3 == ao {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 9305
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 100125
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+99579, b)
	a = m.M
c:
	cI = m.G1
	Fn9343(m, cI+9287, 787, cI+2269)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	if n != 0 {
		goto ad
	}
	q = 0
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto k
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	cC = m.G1
	Fn9343(m, cC+9287, 794, cC+2269)
	a = m.M
	D = 0
H:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = D
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		K = D
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cH
	if cH != 0 {
		K = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = D
	goto e
ae:
	cW = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	n = cW
	goto G
af:
	if r == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	cQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[115])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if as == ag {
		goto ae
	}
	cS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	n = cS
	goto G
E:
	if l2 != 1 {
		goto ac
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c = N
	goto l
F:
	af = 0
	cL = m.G1
	cM = Fn9435(m, l3, l1+l2<<2, b+56, af, b+52, l2, ad, cL+9305, af)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cM < af {
		goto af
	}
	if l2 != 0 {
		c = r
		goto l
	}
	if r != 0 {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 9305
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 100125
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, L+99579, b+32)
	a = m.M
	goto c
ab:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto F
d:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		D = cD
		goto H
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	D = cF
	goto H
ad:
	cX = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[116])))
	s = m.Env.X_PyType_Lookup(m, av, aw)
	a = m.M
	if s == 0 {
		goto ai
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cY)+136))
	if ax != 0 {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		d = s
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	d = s
I:
	cZ = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[117])))
	t = m.Env.X_PyType_Lookup(m, aA, aB)
	a = m.M
	if t == 0 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+136))
	if aD != 0 {
		goto al
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	u = t
	aF = aC
an:
	c1 = m.G23
	if aF == c1 {
		goto ao
	}
	E = u
	y = 0
	aK = b + 60
	aL = -2147483648
ap:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	F = Fn9355(m, E, aK, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if y == aM {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	if F == aR {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto K
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto L
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	ai = c2
aq:
	v = *(*int32)(unsafe.Add(a, uint32(ai)))
	if v == 0 {
		goto ar
	}
	c3 = m.G5
	if v != c3 {
		goto as
	}
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aW != 0 {
		ai = aW
		goto aq
	}
	aj = 0
	w = aj
	e = aj
	f = aj
at:
	c5 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[118])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if a0 == 0 {
		goto au
	}
	c7 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	p = c7
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if p != 0 {
		goto aw
	}
	j = 795
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	b2 = m.G1
	Fn9343(m, b2+9287, j, b2+2269)
	a = m.M
	Fn9344(m, R, b+76, b+68, b+72)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if C == 0 {
		x = o
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dY)+64))
	if b3 != 0 {
		goto ax
	}
	dZ = m.Env.PyObject_Call(m, d, C, int32(0))
	a = m.M
	k = dZ
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if k == 0 {
		x = o
		goto q
	}
	d6 = m.G9
	if k == d6 {
		goto P
	}
	d7 = m.G10
	if k == d7 {
		goto P
	}
	d8 = m.G5
	if k != d8 {
		goto ay
	}
P:
	d9 = m.G9
	an = base.B2i32(k == d9)
az:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if an < 0 {
		x = o
		goto q
	}
	if an != 0 {
		goto aA
	}
	eb = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, eb, A, o, B)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	x = X
q:
	cb = *(*int32)(unsafe.Add(a, uint32(R)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = w
	if Y == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if e == 0 {
		l = x
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		l = x
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		l = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = x
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		q = l
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		q = l
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		q = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	q = l
	goto f
R:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto d
t:
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		j = J
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		j = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	j = J
	goto a
u:
	l = 0
	goto b
g:
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[115])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bx == 0 {
		goto aB
	}
	dL = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	i = dL
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	by = 805
	if i == 0 {
		j = by
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bz + 1
aD:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	H = m.Env.PyObject_VectorcallMethod(m, dO, b+56, int32(-2147483647), bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if bB < 1073741824 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
v:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	if H == bF {
		j = by
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	if f == bI {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto x
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dP = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[120])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dQ)+64))
	if bQ != 0 {
		goto aF
	}
	dR = m.Env.PyObject_Call(m, d, bP, int32(0))
	a = m.M
	z = dR
T:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if z == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if bV != 0 {
		goto d
	}
	cv = z
	goto R
h:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto V
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	ds = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[121])))
	if T == bg {
		goto aG
	}
	dt = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[122])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bi == 0 {
		goto aH
	}
	dv = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, U, bh)
	a = m.M
	bj = dv
aI:
	if 0 <= bj {
		goto g
	}
	j = 798
	goto a
ai:
	dq = m.G4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetObject(m, dr, aw)
	a = m.M
	goto u
aj:
	az = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, s, n, av)
	a = m.M
	if az == 0 {
		goto u
	}
	d = az
	goto I
n:
	al = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		l = al
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		l = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = al
	goto b
ak:
	do = m.G4
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetObject(m, dp, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto n
al:
	P = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, t, n, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	if P == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u = P
	aF = c0
	goto an
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
aJ:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto W
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	E = Q
	y = ah
	aK = b + 56
	aL = 1
	goto ap
as:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aX + 1
aL:
	ak = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aY {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY + 1
aM:
	c4 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	e = c4
	f = ak
	goto at
au:
	c8 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	p = c8
	goto av
aw:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[123])))
	a1 = Fn9502(m, p, da)
	a = m.M
	if !(0 <= a1) {
		I = p
		J = 795
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto X
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	db = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[121])))
	if a1 == a4 {
		goto aN
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if a5 == 0 {
		goto aO
	}
	dd = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	h = dd
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if h != 0 {
		goto aQ
	}
	j = 796
	goto a
aN:
	dk = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[123])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if ba == 0 {
		goto aR
	}
	dm = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, S, a9)
	a = m.M
	bb = dm
aS:
	if 0 <= bb {
		goto g
	}
	j = 804
	goto a
aO:
	de = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	h = de
	goto aP
aQ:
	df = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[123])))
	if h == a6 {
		T = 1
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dg = m.G12
	if a7 == dg {
		dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
		T = dh & 1
		goto h
	}
	di = m.G34
	if a7 == di {
		ed = *(*float64)(unsafe.Add(a, uint32(h)+8))
		T = base.F64_eq(ed, float64(0))
		goto h
	}
	dj = m.Env.PyObject_RichCompare(m, h, a6, int32(2))
	a = m.M
	a8 = Fn9466(m, dj)
	a = m.M
	if 0 <= a8 {
		T = a8
		goto h
	}
	I = h
	J = 796
	goto t
aR:
	dn = m.Env.PyObject_SetAttr(m, c, S, a9)
	a = m.M
	bb = dn
	goto aS
aG:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bk == 0 {
		goto aT
	}
	dy = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	g = dy
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g != 0 {
		goto aV
	}
	j = 799
	goto a
aH:
	dw = m.Env.PyObject_SetAttr(m, c, U, bh)
	a = m.M
	bj = dw
	goto aI
aT:
	dz = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	g = dz
	goto aU
aV:
	dA = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[124])))
	if g != bl {
		goto aW
	}
	G = 1
i:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto Y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	if G == bq {
		goto g
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[122])))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[121])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if bu == 0 {
		goto aX
	}
	dH = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, c, bt, bs)
	a = m.M
	bv = dH
aY:
	if 0 <= bv {
		goto g
	}
	j = 802
	goto a
aW:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dB = m.G12
	if bm != dB {
		goto aZ
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dC&-6 != 10 {
		G = 0
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = base.B2i32(dF == 2)
	goto i
aZ:
	dD = m.G34
	if bm == dD {
		ee = *(*float64)(unsafe.Add(a, uint32(g)+8))
		G = base.F64_eq(ee, float64(-2))
		goto i
	}
	dE = m.Env.PyObject_RichCompare(m, g, bl, int32(2))
	a = m.M
	bn = Fn9466(m, dE)
	a = m.M
	if 0 <= bn {
		G = bn
		goto i
	}
	I = g
	J = 799
	goto t
aX:
	dI = m.Env.PyObject_SetAttr(m, c, bt, bs)
	a = m.M
	bv = dI
	goto aY
aB:
	dM = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	i = dM
	goto aC
aE:
	am = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bD = am
a1:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto v
a0:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto v
	}
	bD = bC
	goto a1
aF:
	dS = m.G1
	dT = m.Env.Py_EnterRecursiveCall(m, dS+10430)
	a = m.M
	if dT != 0 {
		goto Z
	}
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, d, bP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bR != 0 {
		z = bR
		goto T
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU != 0 {
		goto Z
	}
	dV = m.G1
	dW = m.G19
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	m.Env.PyErr_SetString(m, dX, dV+41256)
	a = m.M
Z:
	z = 0
	goto T
aA:
	if A == 0 {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if o == 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if B == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	co = *(*int32)(unsafe.Add(a, uint32(R)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = w
	if Z == 0 {
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if e == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto d
	}
	cv = e
	goto R
ax:
	d0 = m.G1
	d1 = m.Env.Py_EnterRecursiveCall(m, d0+10430)
	a = m.M
	if d1 != 0 {
		goto aa
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, d, C, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		k = b4
		goto M
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 != 0 {
		goto aa
	}
	d3 = m.G1
	d4 = m.G19
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetString(m, d5, d3+41256)
	a = m.M
aa:
	k = 0
	goto M
ay:
	ea = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	an = ea
	goto az
}
func Fn9555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, cM, b, cN, am, an, aK, ao, cO, cP, p, S, cQ, cR, cS, T int32
	var aL, e, ap, cT, aM, cU, aN, cV, U, cW, cX, cY, aO, aP, cZ, c int32
	var aQ, B, aR, aS, c0, c1, aT, c2, aU, c3, c4, g, c5, aV, aW, q int32
	var c6, aX, aY, c7, c8, aZ, d, c9, a0, a1, r, a2, a3, a4, V, da int32
	var s, a5, db, W, aq, a6, a7, a8, a9, J, C, ba, bb, bc, K, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, X, dc, ar, t, dd, bm, as, bn int32
	var at, bo, de, u, v, w, bp, D, bq, br, df, dg, bs, dh, bt, di int32
	var dj, h, au, bu, bv, E, bw, bx, L, dk, by, bz, x, bA, dl, bB int32
	var dm, bC, bD, bE, dn, do, bF, dp, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var dq, bO, dr, bP, ds, dt, du, bQ, dv, dw, dx, dy, F, bR, bS, bT int32
	var bU, dz, dA, av, aw, bV, bW, dB, dC, dD, dE, dF, G, H, dG, bX int32
	var ax, ay, I, N, i, bY, bZ, b0, b1, dH, dI, dJ, dK, dL, az, b2 int32
	var b3, dM, Y, Z, aA, b4, dN, dO, b5, b6, aB, b7, dP, b8, aa, b9 int32
	var ca, O, dQ, dR, dS, dT, aC, cb, cc, cd, dU, dV, dW, ab, ce, P int32
	var cf, f, ac, dX, aD, y, aE, cg, dY, dZ, ch, ci, j, k, cj, d0 int32
	var ck, d1, cl, d2, d3, cm, cn, co, cp, cq, cr, cs, ct, ad, d4, cu int32
	var cv, d5, d6, d7, ae, af, ag, cw, l, n, o, ah, cx, cy, aF, aG int32
	var aH, Q, cz, ai, cA, cB, cC, cD, cE, aI, aj, ak, cF, cG, z, A int32
	var cH, cI, al, cJ, cK, cL, R int32
	var d8 int64
	_, _, _, _, _, _ = cS, cY, dF, dT, dW, d7
	aJ = 0
	cM = m.G0
	b = cM - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	cN = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d8
	if l3 == aJ {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 70645
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 100125
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, U+99579, b+64)
	a = m.M
b:
	cL = m.G1
	Fn9343(m, cL+70581, 976, cL+2269)
	a = m.M
	R = 0
e:
	m.G0 = b + 144
	return R
w:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	if c != 0 {
		goto Z
	}
	aF = 0
	aG = 977
x:
	aH = 0
	Q = aF
	cz = aG
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ai == 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto h
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cB
	if cB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	if Q == 0 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto i
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	cE = m.G1
	Fn9343(m, cE+70581, cz, cE+2269)
	a = m.M
	aI = 0
	if c == aI {
		z = aI
		A = aH
		goto j
	}
	aj = aI
	ak = aH
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		z = aj
		A = ak
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		z = aj
		A = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = aj
	A = ak
j:
	if A == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if al == 0 {
		R = z
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		R = z
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		R = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	R = z
	goto e
ac:
	cZ = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	c = cZ
	goto w
ad:
	if p == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	cT = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[125])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aN == ap {
		goto ac
	}
	cV = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	c = cV
	goto w
u:
	if l2 != 1 {
		goto Y
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	e = T
	goto l
v:
	ao = 0
	cO = m.G1
	cP = Fn9435(m, l3, l1+l2<<2, b+120, ao, b+116, l2, am, cO+70645, ao)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cP < ao {
		goto ad
	}
	if l2 != 0 {
		e = p
		goto l
	}
	if p != 0 {
		e = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S + 70645
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 100125
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, S+99579, b+96)
	a = m.M
	goto b
X:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	goto v
Z:
	aQ = 0
	B = Fn9455(m, c, 1, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	if B == 0 {
		aF = aQ
		aG = 978
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	c0 = m.G5
	if B != c0 {
		goto c
	}
	c1 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[126])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aU == 0 {
		goto ag
	}
	c3 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, e, aT)
	a = m.M
	g = c3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	if g != 0 {
		goto ai
	}
	aF = 0
	aG = 979
	goto x
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ah == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	aH = n
	Q = l
	cz = o
	goto aa
f:
	cw = 0
	l = cw
	n = cw
	o = ag
	goto a
z:
	ag = 979
	goto f
g:
	l = ae
	n = 0
	o = af
	goto a
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = m.G32
	if b4 == dN {
		goto aj
	}
	dO = m.G31
	if b4 != dO {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != 2 {
		O = b5
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b7 {
		b8 = b6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b7 + 1
	dP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = dP
al:
	aa = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b9 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	j = aB
	k = aa
n:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	d0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[125])))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if cl == cj {
		goto an
	}
	d2 = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, e, ck, k)
	a = m.M
	cm = d2
ao:
	cn = 0
	if cn <= cm {
		goto ap
	}
	l = cn
	n = j
	o = 983
	goto a
ag:
	c4 = m.Env.PyObject_GetAttr(m, e, aT)
	a = m.M
	g = c4
	goto ah
ai:
	c5 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[116])))
	q = m.Env.X_PyType_Lookup(m, aV, aW)
	a = m.M
	if q == 0 {
		goto aq
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+136))
	if aX != 0 {
		goto ar
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		d = q
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
	d = q
B:
	c9 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[117])))
	r = m.Env.X_PyType_Lookup(m, a0, a1)
	a = m.M
	if r == 0 {
		goto as
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+136))
	if a3 != 0 {
		goto at
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a4 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	s = r
	a5 = a2
av:
	db = m.G23
	if a5 == db {
		goto aw
	}
	J = s
	C = 0
	ba = b + 124
	bb = -2147483648
ax:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	K = Fn9355(m, J, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	if C == bc {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	if K == bh {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ar = dc
ay:
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	if t == 0 {
		goto az
	}
	dd = m.G5
	if t != dd {
		goto aA
	}
az:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bm != 0 {
		ar = bm
		goto ay
	}
	as = 0
	u = as
	v = as
	w = as
aB:
	bp = 0
	D = Fn9455(m, c, 1, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	if D != 0 {
		goto aC
	}
	G = bp
	H = 980
d:
	Fn9327(m, G)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9327(m, dG)
	a = m.M
	bX = m.G1
	Fn9343(m, bX+70581, H, bX+2269)
	a = m.M
	Fn9344(m, X, b+136, b+140, b+132)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	N = m.Env.PyTuple_FromArray(m, b+120, int32(3))
	a = m.M
	if N == 0 {
		Z = I
		goto q
	}
	i = Fn9356(m, d, N, 0)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	if i == 0 {
		Z = I
		goto q
	}
	dH = m.G9
	if i == dH {
		goto H
	}
	dI = m.G10
	if i == dI {
		goto H
	}
	dJ = m.G5
	if i != dJ {
		goto aD
	}
H:
	dK = m.G9
	az = base.B2i32(i == dK)
aE:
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
	if az < 0 {
		Z = I
		goto q
	}
	if az != 0 {
		goto aF
	}
	dM = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, dM, ax, ay, I)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	Z = Y
q:
	Fn9345(m, X, v, u, w)
	a = m.M
	l = Z
	n = 0
	o = 979
	goto a
ar:
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, q, g, aV)
	a = m.M
	if aZ == 0 {
		goto z
	}
	d = aZ
	goto B
aq:
	c7 = m.G4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetObject(m, c8, aW)
	a = m.M
	ag = 979
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	G = h
	H = au
	goto d
aG:
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	dC = m.G1
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+25645, b+48)
	a = m.M
	goto J
p:
	av = 979
	aw = 0
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		ae = aw
		af = av
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		ae = aw
		af = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ae = aw
	af = av
	goto g
as:
	dz = m.G4
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetObject(m, dA, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto p
at:
	V = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, r, g, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(V)+4))
	s = V
	a5 = da
	goto av
aw:
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aH:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	J = W
	C = aq
	ba = b + 120
	bb = 1
	goto ax
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bn + 1
aJ:
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bo + 1
aK:
	de = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	v = at
	w = de
	goto aB
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	df = m.G5
	if D != df {
		goto M
	}
	dg = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[127])))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bt == 0 {
		goto aL
	}
	di = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, e, bs)
	a = m.M
	h = di
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	au = 981
	if h != 0 {
		goto aN
	}
	G = 0
	H = au
	goto d
M:
	if v == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto t
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	dq = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[120])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dr)+64))
	if bP != 0 {
		goto aO
	}
	ds = m.Env.PyObject_Call(m, d, bO, int32(0))
	a = m.M
	F = ds
N:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if F == 0 {
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
aL:
	dj = m.Env.PyObject_GetAttr(m, e, bs)
	a = m.M
	h = dj
	goto aM
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if bv == 0 {
		goto aG
	}
	E = m.T0[bv].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		Fn9546(m)
		a = m.M
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto P
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	dk = Fn9556(m, c, L, E)
	a = m.M
	if dk < L {
		G = L
		H = au
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	x = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	bA = 982
	if x == 0 {
		G = L
		H = bA
		goto d
	}
	dl = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < bB {
		goto aP
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = bB + 1
aP:
	bC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		goto aQ
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bE + 1
aQ:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = do
	bF = 0
	dp = Fn9556(m, c, 1, x)
	a = m.M
	if dp < bF {
		G = bF
		H = bA
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto M
aO:
	dt = m.G1
	du = m.Env.Py_EnterRecursiveCall(m, dt+10430)
	a = m.M
	if du != 0 {
		goto S
	}
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, d, bO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ != 0 {
		F = bQ
		goto N
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		goto S
	}
	dw = m.G1
	dx = m.G19
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+41256)
	a = m.M
S:
	F = 0
	goto N
aF:
	Fn9327(m, ax)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn9327(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	Fn9327(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	Fn9345(m, X, v, u, w)
	a = m.M
	goto c
aD:
	dL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	az = dL
	goto aE
T:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	d4 = Fn9478(m)
	a = m.M
	if d4 == ad {
		goto aR
	}
	l = y
	n = ad
	o = ac
	goto a
ak:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	ac = 983
	if f == 0 {
		ag = ac
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	y = m.T0[aD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	if y != 0 {
		goto aS
	}
	cr = 0
	goto T
aT:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce + 1
aU:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		j = ab
		k = P
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cf + 1
	j = ab
	k = P
	goto n
A:
	if O < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dQ = m.G1
	dR = m.G26
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, dQ+99663, b)
	a = m.M
	ag = 983
	goto f
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == 2 {
		goto aT
	}
	O = ca
	goto A
aV:
	aC = 0
	cb = 983
	if O < aC {
		ae = aC
		af = cb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	cc = m.G1
	if O != 0 {
		goto aW
	}
	cd = 20997
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + cd
	dU = m.G26
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, cc+42843, b+16)
	a = m.M
	l = aC
	n = 0
	o = cb
	goto a
aW:
	cd = 100125
	goto aX
aS:
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	if aE == 0 {
		cr = 1
		goto T
	}
	cg = 0
	dY = m.T0[aD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dZ = Fn9477(m, dY)
	a = m.M
	if !(cg <= dZ) {
		l = y
		n = cg
		o = ac
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	j = y
	k = aE
	goto n
an:
	d3 = m.Env.PyObject_SetAttr(m, e, ck, k)
	a = m.M
	cm = d3
	goto ao
ap:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
aY:
	aj = j
	ak = j
	goto ab
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cr
	cu = m.G1
	if y != 0 {
		goto aZ
	}
	cv = 20997
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu + cv
	d5 = m.G26
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, cu+42843, b+32)
	a = m.M
	l = y
	n = ad
	o = ac
	goto a
aZ:
	cv = 100125
	goto a0
}
func Fn9606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dy, b, a4, dz, aw, dA, G, a5, a6, dB, dC, dD, a7, k, dE, a8 int32
	var dF, a9, dG, dH, i, ad, ba, bb, H, dI, dJ, l, bc, ax, bd, be int32
	var bf, ae, dK, dL, dM, dN, bg, bh, ay, az, bi, bj, bk, bl, bm, dO int32
	var aA, dP, I, bn, bo, dQ, dR, dS, bp, p, dT, dU, aB, aC, bq, br int32
	var bs, bt, bu, B, J, bv, bw, n, bx, by, bz, bA, af, dV, dW, dX int32
	var dY, bB, bC, bD, bE, bF, bG, dZ, aD, d0, K, bH, bI, d1, d2, d3 int32
	var bJ, q, d4, d5, aE, aF, bK, bL, bM, bN, bO, C, L, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, ag, bY, d6, d7, d8, d9, bZ, ea, aG, eb int32
	var N, b0, b1, ec, ed, ee, b2, D, b3, ef, eg, h, b4, b5, b6, eh int32
	var ei, b7, b8, b9, ca, aH, ah, ej, cb, ek, aI, ai, aj, ak, cc, al int32
	var g, O, aJ, e, r, el, em, cd, en, aK, ce, aL, cf, aM, cg, aN int32
	var ch, ci, eo, ep, eq, cj, ck, cl, er, aO, es, P, cm, cn, et, eu int32
	var ev, co, s, ew, ex, Q, R, cp, cq, aP, aQ, cr, cs, v, y, am int32
	var an, ct, o, cu, cv, cw, cx, ey, ez, eA, eB, cy, cz, cA, cB, cC int32
	var eC, aR, eD, S, cD, cE, eE, eF, eG, cF, t, eH, cG, eI, cH, eJ int32
	var eK, j, cI, cJ, cK, cL, eL, eM, ao, cM, aS, cN, cO, cP, cQ, cR int32
	var cS, eN, aT, eO, T, cT, cU, eP, eQ, eR, cV, u, eS, eT, U, V int32
	var cW, cX, aU, aV, cY, cZ, w, z, ap, aq, c0, ar, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, f, as, da, db, dc, eU, eV, W, X, dd, de int32
	var aW, aX, df, dg, x, A, at, au, dh, av, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, Y, aY, aZ, a0, dr, ds, a1, a2, a3, Z, aa, ab, dt int32
	var du, c, d, dv, E, F, dw, dx, ac int32
	dy = m.G0
	b = dy - 16
	m.G0 = b
	a4 = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[128])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[129])))
	dA = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aw, dA)
	a = m.M
	if G == 0 {
		goto ah
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		k = G
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5 + 1
	k = G
t:
	dE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[130])))
	dF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if a9 == 0 {
		goto ai
	}
	dG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, k, a8)
	a = m.M
	i = dG
aj:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
		goto ak
	}
	if 1073741823 < ad {
		goto u
	}
	ba = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
al:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	l = m.Env.PyObject_VectorcallMethod(m, dJ, b+8, int32(-2147483647), H)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto e
	}
	ax = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		be = ax
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto e
	}
	be = bd
am:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ae = 1704
	if l == 0 {
		c = H
		d = ae
		goto a
	}
	dK = m.G9
	if l == dK {
		goto v
	}
	dL = m.G10
	if l == dL {
		goto v
	}
	dM = m.G5
	if l != dM {
		goto an
	}
v:
	dN = m.G9
	bj = base.B2i32(l == dN)
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto w
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if bj == 0 {
		goto x
	}
	bm = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[128])))
	aA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[132])))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aA, dP)
	a = m.M
	if I == 0 {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		p = I
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bn + 1
	p = I
y:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dU = m.G23
	if dT == dU {
		goto aq
	}
	bu = b + 12
	B = 0
	J = p
	bv = -2147483648
ar:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	n = Fn9355(m, J, bu, bv)
	a = m.M
	if B == bw {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	af = 0
	if n == af {
		c = af
		d = ae
		goto a
	}
	dV = m.G9
	if n == dV {
		goto A
	}
	dW = m.G10
	if n == dW {
		goto A
	}
	dX = m.G5
	if n != dX {
		goto as
	}
A:
	dY = m.G9
	bD = base.B2i32(n == dY)
at:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		goto B
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if bD == 0 {
		goto x
	}
	bG = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[128])))
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[133])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aD, d0)
	a = m.M
	if K == 0 {
		goto au
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		q = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	q = K
C:
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d5 = m.G23
	if d4 == d5 {
		goto av
	}
	bO = b + 12
	C = 0
	L = q
	bP = -2147483648
aw:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	bR = Fn9355(m, L, bO, bP)
	a = m.M
	if C == bQ {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if bR != 0 {
		ac = bR
		goto b
	}
	c = 0
	d = 1707
a:
	dv = m.G1
	Fn9343(m, dv+35039, d, dv+2269)
	a = m.M
	E = 0
	F = c
E:
	if F == 0 {
		ac = E
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		ac = E
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		ac = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ac = E
b:
	m.G0 = b + 16
	return ac
F:
	c = 0
	d = 1704
	goto a
ah:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto ax
	}
	dB = m.G18
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, a6, dC)
	a = m.M
	if dD == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a7 = Fn9362(m, aw)
	a = m.M
	if a7 == 0 {
		goto F
	}
	k = a7
	goto t
ai:
	dH = m.Env.PyObject_GetAttr(m, k, a8)
	a = m.M
	i = dH
	goto aj
h:
	dt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dt {
		c = Z
		d = aa
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = du
	if du != 0 {
		c = Z
		d = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c = Z
	d = aa
	goto a
G:
	if a3 == 0 {
		c = a1
		d = a2
		goto a
	}
	Z = a1
	aa = a2
	ab = a3
	goto h
i:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	a1 = aY
	a2 = aZ
	a3 = a0
	goto G
I:
	Y = do
	aY = dp
	aZ = dq
	a0 = 0
	goto i
x:
	ag = 0
	bY = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[128])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[134])))
	d8 = m.G9
	d9 = m.Env.PyDict_SetItem(m, d6, d7, d8)
	a = m.M
	if ag <= d9 {
		goto ay
	}
	c = ag
	d = 1710
	goto a
J:
	do = bW
	dp = bX
	dq = 1704
	goto I
ak:
	ay = 1704
	az = 0
	if 1073741823 < ad {
		c = az
		d = ay
		goto a
	}
	bi = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		c = az
		d = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = az
	d = ay
	goto a
an:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bg <= bh {
		bj = bh
		goto ao
	}
	bW = l
	bX = bg
	goto J
ap:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto az
	}
	dQ = m.G18
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bo, dR)
	a = m.M
	if dS == 0 {
		c = H
		d = ae
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bp = Fn9362(m, aA)
	a = m.M
	if bp == 0 {
		c = H
		d = ae
		goto a
	}
	p = bp
	goto y
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bq + 1
aA:
	br = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	bu = b + 8
	B = aC
	J = aB
	bv = 1
	goto ar
as:
	bB = 0
	bC = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bC < bB {
		bW = n
		bX = bB
		goto J
	}
	bD = bC
	goto at
au:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto L
	}
	d1 = m.G18
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bI, d2)
	a = m.M
	if d3 != 0 {
		goto aC
	}
	c = af
	d = 1707
	goto a
L:
	bJ = Fn9362(m, aD)
	a = m.M
	if bJ != 0 {
		q = bJ
		goto C
	}
	c = af
	d = 1707
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
av:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bK {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bK + 1
aD:
	bL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bL {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL + 1
aE:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bO = b + 8
	C = aF
	L = aE
	bP = 1
	goto aw
ay:
	bZ = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[128])))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[135])))
	eb = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aG, eb)
	a = m.M
	if N == 0 {
		goto aF
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b0 {
		D = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b0 + 1
	D = N
N:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	h = Fn9355(m, eg, b+12, -2147483647)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto O
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if h != 0 {
		goto aG
	}
	c = b3
	d = 1714
	goto a
aF:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto P
	}
	ec = m.G18
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, b1, ed)
	a = m.M
	if ee != 0 {
		goto aH
	}
	c = ag
	d = 1714
	goto a
P:
	b2 = Fn9362(m, aG)
	a = m.M
	if b2 != 0 {
		D = b2
		goto N
	}
	c = ag
	d = 1714
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G31
	if b6 == eh {
		goto aI
	}
	ei = m.G32
	if b6 != ei {
		goto aJ
	}
aI:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b7 <= 1073741823 {
		goto aK
	}
	al = 0
	g = h
	O = 0
j:
	aJ = b + 12
	e = 0
	r = al
k:
	if O != 0 {
		goto aL
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)+4))
	em = m.G31
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if el != em {
		goto aM
	}
	if cd <= r {
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(en+r<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce < 1073741824 {
		aM = aK
		cg = ce
		goto Q
	}
	aN = aK
R:
	f = aN
	as = r + 1
aN:
	if e == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dc + 1
aO:
	eU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eV = m.G23
	if eU == eV {
		goto aP
	}
	x = 0
	A = f
	at = -2147483648
	au = aJ
m:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	av = Fn9355(m, A, au, at)
	a = m.M
	if x == dh {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dk {
		goto S
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dl
	if dl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if av != 0 {
		goto aQ
	}
	Z = f
	aa = 1715
	ab = g
	goto h
T:
	if 1073741823 < aI {
		al = ai
		g = aj
		O = ak
		goto j
	}
	cc = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		al = ai
		g = aj
		O = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	al = ai
	g = aj
	O = ak
	goto j
aJ:
	ca = 1714
	aH = 0
	ah = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ah == aH {
		do = h
		dp = aH
		dq = ca
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ej)+112))
	if cb == 0 {
		Y = h
		aY = aH
		aZ = ca
		a0 = ah
		goto i
	}
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = ek
	ai = -1
	aj = ah
	ak = cb
	goto T
aK:
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	b9 = 0
	aI = b8
	ai = b9
	aj = h
	ak = b9
	goto T
c:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	cl = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[128])))
	aO = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[132])))
	es = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, er, aO, es)
	a = m.M
	if P == 0 {
		goto aR
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		s = P
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cm + 1
	s = P
V:
	ew = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = m.G23
	if ew == ex {
		goto aS
	}
	v = 0
	y = s
	am = -2147483648
	an = aJ
o:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	o = Fn9355(m, y, an, am)
	a = m.M
	if v == ct {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	if o != 0 {
		goto aT
	}
	c = e
	d = 1717
	goto a
aL:
	ch = m.T0[O].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ch != 0 {
		f = ch
		as = r
		goto aN
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto c
	}
	eo = m.G27
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = Fn9432(m, ci, ep)
	a = m.M
	if eq != 0 {
		goto aU
	}
	Z = e
	aa = 1714
	ab = g
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cg + 1
	aN = aM
	goto R
aM:
	if cd <= r {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+16+r<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cf {
		aN = aL
		goto R
	}
	aM = aL
	cg = cf
	goto Q
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
aR:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto X
	}
	et = m.G18
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, cn, eu)
	a = m.M
	if ev != 0 {
		goto aV
	}
	c = e
	d = 1717
	goto a
X:
	co = Fn9362(m, aO)
	a = m.M
	if co != 0 {
		s = co
		goto V
	}
	c = e
	d = 1717
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aS:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+8))
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cp + 1
aW:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cq {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq + 1
aX:
	aP = 1
	aQ = b + 8
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		v = R
		y = Q
		am = aP
		an = aQ
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		v = R
		y = Q
		am = aP
		an = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = R
	y = Q
	am = aP
	an = aQ
	goto o
aT:
	ey = m.G9
	if o == ey {
		goto Y
	}
	ez = m.G10
	if o == ez {
		goto Y
	}
	eA = m.G5
	if o != eA {
		goto aY
	}
Y:
	eB = m.G9
	cz = base.B2i32(o == eB)
aZ:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if cz == 0 {
		goto d
	}
	cC = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[128])))
	aR = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[129])))
	eD = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aR, eD)
	a = m.M
	if S == 0 {
		goto a0
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		t = S
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cD + 1
	t = S
aa:
	eH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[130])))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cH == 0 {
		goto a1
	}
	eJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, t, cG)
	a = m.M
	j = eJ
a2:
	if j != 0 {
		goto a3
	}
	Y = t
	aY = e
	aZ = 1718
	a0 = 0
	goto i
aY:
	cy = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cy {
		cz = cy
		goto aZ
	}
	a1 = e
	a2 = 1717
	a3 = o
	goto G
d:
	cS = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[128])))
	aT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[133])))
	eO = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aT, eO)
	a = m.M
	if T == 0 {
		goto a4
	}
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		u = T
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cT + 1
	u = T
ab:
	eS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eT = m.G23
	if eS == eT {
		goto a5
	}
	w = 0
	z = u
	ap = -2147483648
	aq = aJ
q:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	ar = Fn9355(m, z, aq, ap)
	a = m.M
	if w == c0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto ac
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	if ar != 0 {
		goto a6
	}
	c = e
	d = 1721
	goto a
a0:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ad
	}
	eE = m.G18
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, cE, eF)
	a = m.M
	if eG != 0 {
		goto a7
	}
	c = e
	d = 1718
	goto a
ad:
	cF = Fn9362(m, aR)
	a = m.M
	if cF != 0 {
		t = cF
		goto aa
	}
	c = e
	d = 1718
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
a1:
	eK = m.Env.PyObject_GetAttr(m, t, cG)
	a = m.M
	j = eK
	goto a2
a3:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cK + 1
a8:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, eM, b+8, int32(-2147483647), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto s
	}
	aS = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		cO = aS
		goto a9
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto s
	}
	cO = cN
a9:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ao == 0 {
		c = e
		d = 1718
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto d
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
a4:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto af
	}
	eP = m.G18
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, cU, eQ)
	a = m.M
	if eR != 0 {
		goto ba
	}
	c = e
	d = 1721
	goto a
af:
	cV = Fn9362(m, aT)
	a = m.M
	if cV != 0 {
		u = cV
		goto ab
	}
	c = e
	d = 1721
	goto a
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a5:
	U = *(*int32)(unsafe.Add(a, uint32(u)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cW + 1
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cX + 1
bc:
	aU = 1
	aV = b + 8
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		w = V
		z = U
		ap = aU
		aq = aV
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		w = V
		z = U
		ap = aU
		aq = aV
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = V
	z = U
	ap = aU
	aq = aV
	goto q
a6:
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		E = c7
		F = e
		goto E
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	E = c9
	F = e
	goto E
aP:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dd {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dd + 1
bd:
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = de + 1
be:
	aW = 1
	aX = b + 8
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < df {
		x = X
		A = W
		at = aW
		au = aX
		goto m
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dg
	if dg != 0 {
		x = X
		A = W
		at = aW
		au = aX
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = X
	A = W
	at = aW
	au = aX
	goto m
aQ:
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		e = f
		r = as
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		e = f
		r = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	e = f
	r = as
	goto k
}
func Fn11152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cU, b, cV, af, ag, aI, cW, cX, t, Q, cY, cZ, c0, R, aJ int32
	var u, aK, c1, h, aL, S, c2, c3, c4, aM, aN, c5, aO, c6, aP, c7 int32
	var c8, y, aQ, c9, da, aR, aS, T, db, aT, aU, aV, g, ah, aW, k int32
	var l, v, dc, dd, aX, de, ai, aY, aj, aZ, a0, ak, al, a1, a2, df int32
	var dg, dh, a3, a4, a5, di, a6, j, a7, a8, a9, n, ba, dj, dk, dl int32
	var dm, dn, do, z, am, bb, bc, bd, dp, dq, dr, ds, dt, du, be, bf int32
	var dv, B, bg, bh, bi, c, bj, bk, dw, dx, dy, A, an, bl, bm, bn int32
	var dz, dA, dB, dC, dD, dE, bo, bp, dF, C, d, bq, dG, U, dH, dI int32
	var dJ, br, dK, dL, dM, dN, bs, bt, dO, bu, bv, dP, bw, dQ, bx, dR int32
	var by, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, V, d2, bz, d3, bA int32
	var bB, bC, d4, bD, bE, d5, d6, bF, d7, bG, bH, d8, d9, bI, ea, eb int32
	var ec, bJ, bK, ed, bL, ee, bM, ef, bN, eg, bO, ao, bP, eh, ei, bQ int32
	var ej, bR, ek, el, em, en, eo, ep, eq, er, es, et, ap, bS, eu, bT int32
	var i, W, ev, aq, X, bU, e, ew, ex, ey, bV, ar, bW, bX, bY, bZ int32
	var ez, eA, eB, eC, eD, b0, as, eE, eF, D, eG, at, Y, b1, f, eH int32
	var eI, b2, b3, b4, b5, b6, eJ, eK, eL, eM, au, eN, av, Z, b7, o int32
	var p, b8, b9, ca, cb, cc, cd, eO, eP, eQ, aa, ab, ce, cf, eR, eS int32
	var aw, eT, cg, ax, eU, eV, eW, eX, ac, ay, az, ch, E, eY, eZ, ad int32
	var ci, cj, aA, ck, cl, e0, F, G, H, cm, w, cn, co, cp, cq, cr int32
	var I, q, r, J, x, K, cs, ct, cu, cv, cw, cx, cy, cz, aB, aC int32
	var aD, cA, L, N, O, cB, cC, cD, cE, cF, cG, cH, cI, s, ae, cJ int32
	var cK, cL, P int32
	var e1, e2, e3, cM, cN, e4, e5, cO, cP, e6, e7, cQ, aE int64
	var e8, e9, cR, cS, aF, fa, aG, cT float64
	_, _, _, _, _, _ = c0, c4, dl, d0, es, eQ
	aH = 0
	cU = m.G0
	b = cU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	cV = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e1
	if l3 == aH {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto c
	}
	if af == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 30339
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 100125
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, S+99579, b+64)
	a = m.M
c:
	cL = m.G1
	Fn10885(m, cL+30317, 745, cL+2805)
	a = m.M
	P = 0
f:
	m.G0 = b + 128
	return P
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ae == 0 {
		P = s
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		P = s
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		P = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = s
	goto f
ah:
	c5 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[139])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aP == 0 {
		goto ai
	}
	c7 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	y = c7
aj:
	if y != 0 {
		goto ak
	}
	cy = 748
al:
	cz = 0
	aB = cz
	aC = cz
	aD = cy
H:
	cA = m.G1
	Fn10885(m, cA+30317, aD, cA+2805)
	a = m.M
	L = aB
	N = aC
	O = 0
am:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto I
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if y == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if L == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	if N == 0 {
		s = O
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cH {
		s = O
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cI
	if cI != 0 {
		s = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	s = O
	goto d
an:
	if t == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	c1 = m.G36
	h = Fn10894(m, c1, b+124, -2147483648)
	a = m.M
	if h != 0 {
		goto ah
	}
	aL = m.G1
	Fn10885(m, aL+30317, 747, aL+2805)
	a = m.M
	s = 0
	goto d
F:
	if l2 != 1 {
		goto ag
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	u = R
	goto r
G:
	cW = m.G1
	cX = Fn11038(m, l3, l1+l2<<2, b+120, b+116, l2, af, cW+30339)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cX < 0 {
		goto an
	}
	if l2 != 0 {
		u = t
		goto r
	}
	if t != 0 {
		u = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q + 30339
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q + 100125
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, Q+99579, b+96)
	a = m.M
	goto c
af:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	goto G
ai:
	c8 = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	y = c8
	goto aj
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c9 = m.G31
	if aQ == c9 {
		goto aq
	}
	da = m.G32
	if aQ != da {
		goto ar
	}
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		aS = 0
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + 1
	aS = 0
as:
	aV = aS
	g = u
	ah = 0
at:
	aW = 0
	k = aW
	l = aW
	v = aV
au:
	if ah != 0 {
		goto av
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G31
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dc != dd {
		goto aw
	}
	if aX <= v {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(de+v<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aY < 1073741824 {
		a0 = aY
		ak = ai
		goto J
	}
	al = ai
K:
	j = al
	a7 = v + 1
ax:
	if k == 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	n = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if n != 0 {
		goto ay
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 92426
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ba+54049, b)
	a = m.M
az:
	bg = 0
	bh = j
	bi = 750
aA:
	I = l
	q = 0
	r = bg
	J = bh
	x = g
	K = bi
h:
	cs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cs {
		goto L
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ct
	if ct != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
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
	if q == 0 {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto u
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aB = J
	aC = I
	aD = K
	goto H
M:
	cr = 0
	I = cn
	q = cr
	r = cr
	J = co
	x = cp
	K = cq
	goto h
ar:
	T = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if T == 0 {
		cy = 749
		goto al
	}
	db = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(db)+112))
	if aT != 0 {
		aV = -1
		g = T
		ah = aT
		goto at
	}
	aU = 0
	cn = aU
	co = aU
	cp = T
	cq = 749
	goto M
b:
	I = c
	q = 0
	r = w
	J = j
	x = g
	K = 751
	goto h
N:
	I = c
	q = cm
	r = 0
	J = j
	x = g
	K = 751
	goto h
e:
	I = c
	q = 0
	r = G
	J = p
	x = g
	K = H
	goto h
aB:
	G = aa
	H = 753
	goto e
v:
	if l == 0 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto w
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = m.G12
	dy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[140])))
	if dw != dx {
		goto aC
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an&1 == 0 {
		goto aD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		d = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bl + 1
	d = A
O:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = m.G34
	if bq != dG {
		goto aE
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G34
	if U != dH {
		goto aF
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dI = m.Env.PyFloat_FromDouble(m, base.F64_mul(e8, e9))
	a = m.M
	i = dI
a:
	if i == 0 {
		w = d
		goto b
	}
	W = i
x:
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = ev
	X = W
aG:
	if 1073741823 < aq {
		e = X
		goto i
	}
	bU = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		e = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = X
i:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ex = m.G12
	ey = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[141])))
	if ew != ex {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar&1 == 0 {
		goto aH
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if bW <= 1073741823 {
		goto aI
	}
	f = e
z:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eI = m.G12
	if eH != eI {
		goto aJ
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b2&1 == 0 {
		goto aK
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b3 <= 1073741823 {
		goto aL
	}
	o = f
A:
	p = Fn11149(m, j, o, 1)
	a = m.M
	if p == 0 {
		cm = o
		goto N
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	if cc != 0 {
		goto aM
	}
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd + 11097
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, cd+54049, b+16)
	a = m.M
	G = 0
	H = 752
	goto e
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto R
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	di = m.G13
	a6 = Fn10894(m, di, b+124, -2147483647)
	a = m.M
	if a6 == a5 {
		goto aN
	}
	L = k
	N = l
	O = a6
	goto am
av:
	a1 = m.T0[ah].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if a1 != 0 {
		j = a1
		a7 = v
		goto ax
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto g
	}
	df = m.G27
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = Fn10925(m, a2, dg)
	a = m.M
	if dh != 0 {
		goto aO
	}
	bg = 0
	bh = k
	bi = 749
	goto aA
J:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
	al = ak
	goto K
aw:
	if aX <= v {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+16+v<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		al = aj
		goto K
	}
	a0 = aZ
	ak = aj
	goto J
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aN:
	aB = k
	aC = l
	aD = 754
	goto H
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dn = m.G12
	do = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[142])))
	if dm != dn {
		goto aP
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if am&1 == 0 {
		goto aQ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		c = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bb + 1
	c = z
	goto v
j:
	if B != 0 {
		c = B
		goto v
	}
	goto az
aR:
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bc != 0 {
		goto aS
	}
	bf = be
aT:
	dv = m.Env.PyLong_FromLong(m, bf|2)
	a = m.M
	B = dv
	goto j
aP:
	du = m.Env.PyNumber_Or(m, n, z)
	a = m.M
	B = du
	goto j
aQ:
	bc = am & 2
	bd = int32(uint32(am) >> 3)
	if bd == 1 {
		goto aR
	}
	if bd != 2 {
		goto aU
	}
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	cM = e2<<30 | e3
	if bc != 0 {
		goto aV
	}
	cN = cM
aW:
	dp = m.Env.PyLong_FromLongLong(m, cN|2)
	a = m.M
	B = dp
	goto j
aU:
	dq = m.G12
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+60))
	dt = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, n, z)
	a = m.M
	B = dt
	goto j
aV:
	cN = 0 - cM
	goto aW
aS:
	bf = 0 - be
	goto aT
k:
	if C != 0 {
		d = C
		goto O
	}
	cn = c
	co = j
	cp = g
	cq = 751
	goto M
aX:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bm != 0 {
		goto aY
	}
	bp = bo
aZ:
	dF = m.Env.PyLong_FromLong(m, bp^1)
	a = m.M
	C = dF
	goto k
aC:
	dE = m.Env.PyNumber_Xor(m, c, A)
	a = m.M
	C = dE
	goto k
aD:
	bm = an & 2
	bn = int32(uint32(an) >> 3)
	if bn == 1 {
		goto aX
	}
	if bn != 2 {
		goto a0
	}
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cO = e4<<30 | e5
	if bm != 0 {
		goto a1
	}
	cP = cO
a2:
	dz = m.Env.PyLong_FromLongLong(m, cP^1)
	a = m.M
	C = dz
	goto k
a0:
	dA = m.G12
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+56))
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	C = dD
	goto k
a1:
	cP = 0 - cO
	goto a2
aY:
	bp = 0 - bo
	goto aZ
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
	W = c
	goto x
B:
	cT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(cT, float64(0)) != 0 {
		goto a3
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS < 1073741824 {
		bT = bS
		goto S
	}
	W = c
	goto x
aE:
	d1 = m.G12
	if bq != d1 {
		goto a4
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = m.G12
	if V != d2 {
		goto a5
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bz) {
		goto a6
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = d3 * (1 - bz&3)
	if bA != 0 {
		goto a7
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bB {
		W = c
		goto x
	}
	bT = bB
	goto S
aF:
	dJ = m.G12
	if U != dJ {
		goto a8
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(br) {
		goto a9
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = base.F64_convert_i32_s(dK * (1 - br&3))
	goto B
a8:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if dM&1 == 0 {
		goto C
	}
	dN = m.G34
	bs = *(*int32)(unsafe.Add(a, uint32(dN)+48))
	if bs == 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if bt == 0 {
		goto C
	}
	dO = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = dO
	goto a
a9:
	cR = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(cR, float64(-1)) != 0 {
		aG = cR
		goto B
	}
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		aG = float64(-1)
		goto B
	}
	w = d
	goto b
C:
	bu = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if bu == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if bv == 0 {
		goto l
	}
	dP = m.G35
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if dP != bw {
		i = bw
		goto a
	}
	dQ = m.G35
	bx = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bx {
		goto l
	}
	dR = m.G35
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = by
	if by != 0 {
		goto l
	}
	dS = m.G35
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 42
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dU
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 120
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, dX+99970, b+32)
	a = m.M
	w = d
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
	X = d
	goto aG
a4:
	et = m.Env.PyNumber_Multiply(m, c, d)
	a = m.M
	i = et
	goto a
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if bJ == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if bK == 0 {
		goto m
	}
	ed = m.G35
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if ed != bL {
		i = bL
		goto a
	}
	ee = m.G35
	bM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bM {
		goto m
	}
	ef = m.G35
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = bN
	if bN != 0 {
		goto m
	}
	eg = m.G35
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
m:
	bO = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if bO == 0 {
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if ao == 0 {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bP) {
		goto ba
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ei = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, eh*(1-bP&3))
	a = m.M
	i = ei
	goto a
a5:
	d9 = m.G34
	if V != d9 {
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bI) {
		goto bb
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = base.F64_convert_i32_s(ea * (1 - bI&3))
V:
	fa = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ec = m.Env.PyFloat_FromDouble(m, base.F64_mul(aF, fa))
	a = m.M
	i = ec
	goto a
W:
	d7 = m.G12
	bG = *(*int32)(unsafe.Add(a, uint32(d7)+48))
	if bG == 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if bH == 0 {
		goto D
	}
	d8 = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = d8
	goto a
a6:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if d6&1 == 0 {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF <= 1073741823 {
		goto bc
	}
	e = d
	goto i
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bC) {
		goto W
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = d4 * (1 - bC&3)
	if bD != 0 {
		goto bd
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE <= 1073741823 {
		goto be
	}
	e = d
	goto i
bd:
	d5 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bD)*base.I64_extend_i32_s(bA))
	a = m.M
	i = d5
	goto a
be:
	ap = bE + 1
	goto T
bc:
	ap = bF + 1
	goto T
bb:
	cS = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(cS, float64(-1)) != 0 {
		aF = cS
		goto V
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		w = d
		goto b
	}
	aF = float64(-1)
	goto V
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 42
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+12))
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em
	ep = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 120
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ep+99970, b+48)
	a = m.M
	w = d
	goto b
ba:
	bQ = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	if bQ != -1 {
		bR = bQ
		goto bf
	}
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej != 0 {
		w = d
		goto b
	}
	bR = -1
bf:
	ek = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, bR)
	a = m.M
	i = ek
	goto a
a3:
	eu = m.Env.PyFloat_FromDouble(m, base.F64_mul(aG, cT))
	a = m.M
	i = eu
	goto a
X:
	if 1073741823 < at {
		f = Y
		goto z
	}
	b1 = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		f = Y
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = Y
	goto z
n:
	if D == 0 {
		cm = e
		goto N
	}
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	at = eG
	Y = D
	goto X
bg:
	eF = m.Env.PyLong_FromLong(m, int32(uint32(as)>>8))
	a = m.M
	D = eF
	goto n
y:
	eE = m.Env.PyNumber_Rshift(m, e, bV)
	a = m.M
	D = eE
	goto n
aH:
	bY = ar & 2
	bZ = int32(uint32(ar) >> 3)
	if bZ == 1 {
		goto bh
	}
	if bZ != 2 {
		goto bi
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cQ = e6<<30 | e7
	if bY != 0 {
		goto bj
	}
	aE = cQ
bk:
	if aE < 0 {
		goto y
	}
	ez = m.Env.PyLong_FromLongLong(m, int64(uint64(aE)>>8))
	a = m.M
	D = ez
	goto n
aI:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	at = bX
	Y = e
	goto X
bh:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bY != 0 {
		goto bl
	}
	as = b0
bm:
	if 0 <= as {
		goto bg
	}
	goto y
bi:
	eA = m.G12
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+48))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+48))
	eD = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, e, bV)
	a = m.M
	D = eD
	goto n
bj:
	aE = 0 - cQ
	goto bk
bl:
	as = 0 - b0
	goto bm
Y:
	if 1073741823 < av {
		o = Z
		goto A
	}
	b7 = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		o = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = Z
	goto A
Z:
	if au == 0 {
		w = f
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	av = eN
	Z = au
	goto Y
aJ:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[143])))
	eM = m.Env.PyNumber_And(m, f, eL)
	a = m.M
	au = eM
	goto Z
aK:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b2&2 == 0 {
		b6 = b5
		goto bn
	}
	b6 = 1073741824 - b5
bn:
	eJ = m.Env.PyLong_FromLong(m, b6&255)
	a = m.M
	au = eJ
	goto Z
aL:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	av = b4
	Z = f
	goto Y
aM:
	aa = 0
	ab = Fn11145(m, cc, p)
	a = m.M
	if ab == 0 {
		G = aa
		H = 752
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eS = m.G12
	if eR != eS {
		goto ab
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(aw) {
		goto ab
	}
	if aw&1 != 0 {
		ac = 0
		goto ac
	}
	eT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cg = eT * (1 - aw&2)
	if 255 < uint32(cg) {
		goto E
	}
	ac = cg
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ay == 2147483647 {
		goto bo
	}
	az = m.Env.PyByteArray_Resize(m, h, ay+1)
	a = m.M
	if az == 0 {
		goto bp
	}
	if az != 1 {
		F = az
		goto o
	}
bo:
	ch = 753
	E = m.Env.PyLong_FromLong(m, ac)
	a = m.M
	if E == 0 {
		G = aa
		H = ch
		goto e
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	ad = m.Env.PyObject_VectorcallMethod(m, eZ, b+120, int32(-2147483646), int32(0))
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	if ad == 0 {
		G = aa
		H = ch
		goto e
	}
	aA = 0
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		F = aA
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl
	if cl != 0 {
		F = aA
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	F = aA
o:
	if F != -1 {
		k = p
		l = c
		v = a7
		goto au
	}
ae:
	goto aB
E:
	eV = m.G1
	eW = m.G26
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+99704)
	a = m.M
	goto ae
ab:
	ax = Fn11076(m, p)
	a = m.M
	if uint32(ax) < 256 {
		ac = ax
		goto ac
	}
	if ax != -1 {
		goto E
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto ae
	}
	goto E
bp:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*uint8)(unsafe.Add(a, uint32(e0+ay))) = uint8(ac)
	F = 0
	goto o
}
func Fn11975(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, cZ, b, s, c0, af, v, c1, az, ag, aA, ah, aB, c2, t, d int32
	var e, ai, c3, aC, O, aj, c4, c5, c6, aD, aE, c7, c8, k, aF, aG int32
	var c9, aH, aI, w, da, aJ, aK, db, dc, aL, f, dd, aM, aN, x, aO int32
	var aP, aQ, P, de, y, aR, df, Q, ak, aS, aT, aU, aV, aW, K, D int32
	var aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, L, dg, al, z, dh, a6 int32
	var am, a7, an, a8, di, R, h, i, a9, ba, dj, dk, g, bb, bc, dl int32
	var A, dm, dn, do, ao, dp, dq, dr, ds, dt, ap, du, dv, dw, dx, dy int32
	var bd, dz, dA, dB, dC, aq, be, bf, N, bg, bh, bi, bj, E, n, F int32
	var G, dD, bk, dE, l, bl, bm, bn, S, ar, bo, bp, bq, br, bs, bt int32
	var dF, bu, dG, bv, dH, dI, dJ, bw, dK, dL, dM, dN, j, bx, by, bz int32
	var bA, dO, dP, dQ, dR, dS, as, bB, bC, dT, T, B, bD, U, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, V, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dU, dV int32
	var b9, dW, dX, dY, dZ, H, ca, cb, cc, cd, ce, W, cf, cg, ch, ci int32
	var cj, ck, o, p, X, cl, cm, cn, Y, co, cp, cq, cr, cs, I, ct int32
	var at, d0, C, u, d1, cu, d2, d3, d4, d5, d6, au, cv, cw, av, d7 int32
	var cx, aw, cy, d8, d9, ax, cz, cA, Z, cB, cC, ea, cD, eb, cE, aa int32
	var cF, cG, cH, cI, ec, cJ, ed, cK, ee, ef, cL, ab, cM, cN, cO, cP int32
	var cQ, cR, ac, cS, cT, ad, cU, cV, cW, J, q, r, cX, cY, ae int32
	ay = 0
	cZ = m.G0
	b = cZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	af = c0
ai:
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	if v == 0 {
		goto aj
	}
	c1 = m.G5
	if v != c1 {
		goto ak
	}
aj:
	az = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if az != 0 {
		af = az
		goto ai
	}
	ag = 0
	t = ag
	d = ag
	e = ag
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ai = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3
	aC = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[145])))
	aj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[146])))
	if aj != c4 {
		goto am
	}
	aD = 24
an:
	aE = *(*int32)(unsafe.Add(a, uint32(O+aD)))
	if aE == 0 {
		goto P
	}
	c7 = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, O, aC, -2147483646, 0)
	a = m.M
	k = c7
ao:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		goto ap
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	I = aF
e:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct
	at = *(*int32)(unsafe.Add(a, uint32(s)+88))
	d0 = m.G18
	if at == ct {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(at)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d0)))
	if C != u {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	Z = at
ar:
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cB {
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cC
	if cC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	ea = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < cD {
		goto as
	}
	eb = m.G10
	*(*int32)(unsafe.Add(a, uint32(eb))) = cD + 1
as:
	cE = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = t
	if aa == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ec = m.G10
	if e == 0 {
		J = ec
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = m.G10
	if 1073741823 < cJ {
		J = ed
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	ee = m.G10
	if cK != 0 {
		J = ee
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ef = m.G10
	J = ef
g:
	if I == 0 {
		ae = J
		goto o
	}
	q = J
	r = I
a:
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cX {
		ae = q
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cY
	if cY != 0 {
		ae = q
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ae = q
o:
	m.G0 = b + 32
	return ae
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
at:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
au:
	c2 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	t = v
	d = ah
	e = c2
	goto al
P:
	c8 = m.Env.PyObject_VectorcallDict(m, O, aC, int32(-2147483646), int32(0))
	a = m.M
	k = c8
	goto ao
am:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if c5&8 == 0 {
		goto P
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aD = c6
	goto an
ap:
	c9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[147])))
	w = m.Env.X_PyType_Lookup(m, aH, aI)
	a = m.M
	if w == 0 {
		goto av
	}
	da = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(da)+136))
	if aJ != 0 {
		goto aw
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		f = w
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aK + 1
	f = w
Q:
	dd = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[148])))
	x = m.Env.X_PyType_Lookup(m, aM, aN)
	a = m.M
	if x == 0 {
		goto ax
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	if aP != 0 {
		goto ay
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = x
	aR = aO
aA:
	df = m.G23
	if aR == df {
		goto aB
	}
	aW = b + 12
	K = y
	D = 0
	aX = -2147483648
aC:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	c = Fn11865(m, K, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if D == aY {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a1 {
		goto R
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	if c == a3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto S
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(L)+92))
	al = dg
aD:
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	if z == 0 {
		goto aE
	}
	dh = m.G5
	if z != dh {
		goto aF
	}
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if a6 != 0 {
		al = a6
		goto aD
	}
	am = 0
	R = am
	h = am
	i = am
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
aH:
	ba = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	g = m.Env.PyObject_VectorcallMethod(m, dk, b+8, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto T
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if g == 0 {
		goto h
	}
	dl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[151])))
	dm = m.G5
	if A != dm {
		goto aI
	}
	dn = m.G5
	do = m.G9
	if g != dn {
		goto i
	}
	l = do
b:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto U
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = R
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	if S == ar {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	dF = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[152])))
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dG)+64))
	if bv != 0 {
		goto aJ
	}
	dH = m.Env.PyObject_Call(m, f, bu, int32(0))
	a = m.M
	H = dH
V:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if H != 0 {
		goto aK
	}
	o = 0
	p = c
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == cn {
		goto v
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto v
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	if o == cq {
		I = p
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		I = p
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		I = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	I = p
	goto e
aJ:
	dU = m.G1
	dV = m.Env.Py_EnterRecursiveCall(m, dU+10430)
	a = m.M
	if dV != 0 {
		goto X
	}
	b9 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, f, bu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b9 != 0 {
		H = b9
		goto V
	}
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW != 0 {
		goto X
	}
	dX = m.G1
	dY = m.G19
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	m.Env.PyErr_SetString(m, dZ, dX+41256)
	a = m.M
X:
	H = 0
	goto V
aL:
	if E == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bM
	if n == bM {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP
	if F == bP {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	bS = *(*int32)(unsafe.Add(a, uint32(L)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = R
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	if V == bT {
		goto z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	if h == 0 {
		goto A
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if d == 0 {
		goto C
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto C
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if t == 0 {
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto D
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto E
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		q = b6
		r = c
		goto a
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	q = b8
	r = c
	goto a
j:
	bD = *(*int32)(unsafe.Add(a, uint32(L)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = R
	if U == 0 {
		goto F
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	if h == 0 {
		goto G
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto G
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if i == 0 {
		o = B
		p = c
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		o = B
		p = c
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		o = B
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = B
	p = c
	goto c
H:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto Y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto Z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	if j == 0 {
		B = n
		goto j
	}
	dO = m.G9
	if j == dO {
		goto aa
	}
	dP = m.G10
	if j == dP {
		goto aa
	}
	dQ = m.G5
	if j != dQ {
		goto aM
	}
aa:
	dR = m.G9
	as = base.B2i32(j == dR)
aN:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	if as < 0 {
		B = n
		goto j
	}
	if as != 0 {
		goto aL
	}
	dT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11881(m, dT, E, n, F)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	B = T
	goto j
aO:
	dI = m.G1
	dJ = m.Env.Py_EnterRecursiveCall(m, dI+10430)
	a = m.M
	if dJ != 0 {
		goto ac
	}
	bw = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, f, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bw != 0 {
		j = bw
		goto H
	}
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK != 0 {
		goto ac
	}
	dL = m.G1
	dM = m.G19
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+41256)
	a = m.M
ac:
	j = 0
	goto H
h:
	bj = m.G1
	Fn11857(m, bj+3080, 146, bj+2185)
	a = m.M
	Fn11956(m, L, b+28, b+20, b+24)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if G == 0 {
		B = n
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+64))
	if bk != 0 {
		goto aO
	}
	dE = m.Env.PyObject_Call(m, f, G, int32(0))
	a = m.M
	j = dE
	goto H
i:
	bg = m.Env.PyObject_RichCompare(m, g, A, int32(2))
	a = m.M
	if bg != 0 {
		l = bg
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
d:
	o = N
	p = 0
	goto c
aw:
	aL = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, w, k, aH)
	a = m.M
	if aL != 0 {
		f = aL
		goto Q
	}
	N = 0
	goto d
av:
	db = m.G4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetObject(m, dc, aI)
	a = m.M
	N = 0
	goto d
q:
	aq = 0
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		N = aq
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		N = aq
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = aq
	goto d
ax:
	dB = m.G4
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	m.Env.PyErr_SetObject(m, dC, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto q
ay:
	P = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, x, k, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	if P == 0 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y = P
	aR = de
	goto aA
aB:
	Q = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
aP:
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto ad
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	aW = b + 8
	K = Q
	D = ak
	aX = 1
	goto aC
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
aR:
	an = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
aS:
	di = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	R = z
	h = an
	i = di
	goto aG
aI:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = m.G34
	if ao == dp {
		goto i
	}
	dq = m.G12
	if ao != dq {
		goto aT
	}
	dr = m.G9
	if g == A {
		l = dr
		goto b
	}
	goto i
aT:
	ds = m.G13
	if ao != ds {
		goto i
	}
	dt = m.G9
	if g == A {
		l = dt
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	du = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ap != du {
		goto ae
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if dv != dw {
		goto ae
	}
	dx = m.G9
	if ap == 1 {
		l = dx
		goto b
	}
	dy = m.G9
	bd = 16
	dz = m.Env.Memcmp(m, g+bd, A+bd, ap)
	a = m.M
	if dz == 0 {
		l = dy
		goto b
	}
ae:
	dA = m.G10
	l = dA
	goto b
aM:
	dS = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	as = dS
	goto aN
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto af
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	ce = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = t
	if W == 0 {
		goto I
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	if cg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	if d == 0 {
		goto J
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if e == 0 {
		q = l
		r = c
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		q = l
		r = c
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		q = l
		r = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = l
	r = c
	goto a
f:
	cL = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = t
	if ab == 0 {
		goto K
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto L
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto M
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto O
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cU {
		goto O
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV
	if cV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
O:
	cW = m.G1
	Fn11857(m, cW+3080, 145, cW+2185)
	a = m.M
	J = 0
	goto g
aq:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if cu&67108864 == 0 {
		goto aU
	}
	d2 = Fn11977(m, C, u)
	a = m.M
	ax = d2
ag:
	if ax == 0 {
		goto f
	}
ah:
	cz = *(*int32)(unsafe.Add(a, uint32(s)+88))
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = cA
	if cz == cA {
		goto l
	}
	Z = cz
	goto ar
aU:
	d3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+84))
	if -1 < d4 {
		goto k
	}
	if -1 < cu {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if d5&1073741824 == 0 {
		goto k
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if d6&64 == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if au == 0 {
		goto aV
	}
	cv = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if cv < 1 {
		goto f
	}
	cw = cv
	av = au + 16
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if d7 == u {
		goto ah
	}
	cx = cw + -1
	if cx == 0 {
		goto f
	}
	cw = cx
	av = av + 4
	goto aW
k:
	d9 = m.Env.PyErr_GivenExceptionMatches(m, C, u)
	a = m.M
	ax = d9
	goto ag
aV:
	aw = C
aX:
	if aw == 0 {
		goto aY
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if cy != u {
		aw = cy
		goto aX
	}
	goto ah
aY:
	d8 = m.G21
	ax = base.B2i32(u == d8)
	goto ag
}
