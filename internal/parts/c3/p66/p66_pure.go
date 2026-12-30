//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p65"
	"unsafe"
)

func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dq, b, aR, dr, aj, aS, au, aT, av, aU, ds, dt, aw, aV, ax, aW int32
	var ak, du, dv, dw, dx, dy, aX, ay, az, aY, dz, aZ, a0, aA, O, P int32
	var dA, dB, dC, dD, a1, a2, c, d, dE, aB, dF, V, a3, a4, dG, dH int32
	var dI, a5, f, dJ, a6, dK, a7, dL, dM, g, W, dN, a8, dO, a9, dP int32
	var dQ, h, al, dR, ba, dS, bb, dT, dU, i, aC, dV, bc, dW, bd, dX int32
	var dY, r, be, dZ, bf, d0, bg, d1, d2, t, d3, d4, aD, aE, bh, bi int32
	var bj, bk, bl, v, bm, u, d5, F, bn, am, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, d6, d7 int32
	var w, bI, bJ, bK, d8, aF, d9, X, bL, bM, ea, eb, ec, bN, x, ed int32
	var bO, ee, bP, ef, eg, G, aG, bQ, bR, Q, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, eh, ei, ej, b0, b1, ek, el, y, b2, b3, b4, em, aH, en int32
	var Y, b5, b6, eo, ep, eq, b7, z, er, b8, es, b9, et, eu, H, ca int32
	var cb, R, cc, cd, ce, cf, cg, ch, ci, cj, ev, ew, ex, ck, cl, ey int32
	var ez, D, cm, cn, co, eA, aI, eB, Z, cp, cq, eC, eD, eE, cr, A int32
	var eF, cs, eG, ct, eH, eI, I, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var eJ, eK, eL, cD, cE, eM, eN, B, cF, cG, cH, eO, aJ, eP, aa, cI int32
	var cJ, eQ, eR, eS, cK, ab, an, cL, cM, C, eT, cN, eU, cO, eV, eW int32
	var J, cP, cQ, cR, cS, cT, cU, cV, cW, eX, eY, eZ, cX, cY, cZ, ac int32
	var ad, ae, K, L, E, N, c0, c1, aK, aL, aM, aN, aO, aP, aQ, ao int32
	var j, s, k, l, n, o, p, q, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, S, T, af, ag, de, df, e, dg, U, ap, dh, di int32
	var aq, dj, dk, ah, ar, e0, e1, e2, as, dl, dm, at, dn, do, dp, ai int32
	var e3 int64
	_, _ = dw, e2
	dq = m.G0
	b = dq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aR = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	e3 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e3
	if l3 == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto f
	}
	if aj == 0 {
		goto s
	}
	aS = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto t
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 18628
	du = m.G13
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, ak+88888, b)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dp = m.G1
	Fn363(m, dp+80982, 278, dp+1587)
	a = m.M
	ai = 0
h:
	m.G0 = b + 96
	return ai
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if as == 0 {
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dl {
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dm
	if dm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 18628
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ar+88888, b+32)
	a = m.M
	goto f
ap:
	ah = O + 2
	goto d
aq:
	ah = O + 3
	goto d
i:
	a2 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	aB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	dF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aB, dF)
	a = m.M
	if V == 0 {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a3 {
		f = V
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a3 + 1
	f = V
u:
	dJ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[4])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if a7 == 0 {
		goto as
	}
	dL = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, d, a6)
	a = m.M
	g = dL
at:
	W = 0
	if g != 0 {
		goto au
	}
	aK = W
	aL = f
	aM = 282
v:
	aN = aK
	aO = aL
	aP = 0
	aQ = aM
w:
	ao = 0
	j = aN
	s = aO
	k = aP
	l = ao
	n = ao
	o = aQ
	p = ao
	q = ao
b:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if l == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c6 {
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c7
	if c7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto o
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if k == 0 {
		S = j
		T = o
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		S = j
		T = o
		goto j
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dd
	if dd != 0 {
		S = j
		T = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	S = j
	T = o
j:
	if S == 0 {
		e = T
		goto a
	}
	af = S
	ag = T
y:
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		e = ag
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		e = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	e = ag
a:
	dg = m.G1
	Fn363(m, dg+80982, e, dg+1587)
	a = m.M
	U = 0
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dh {
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = di
	if di != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		ai = U
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dj {
		ai = U
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dk
	if dk != 0 {
		ai = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ai = U
	goto h
A:
	aX = (2 - l2) & 3
	if aX == 0 {
		aA = l2
		goto av
	}
	ay = l2
	az = b + 56 + l2<<2
	aY = aX
aw:
	dz = *(*int32)(unsafe.Add(a, uint32(az)))
	if dz == 0 {
		ah = ay
		goto d
	}
	aZ = ay + 1
	a0 = aY + -1
	if a0 != 0 {
		ay = aZ
		az = az + 4
		aY = a0
		goto aw
	}
	aA = aZ
av:
	if uint32(l2+1) < 3 {
		goto i
	}
	O = aA
	P = b + 56 + aA<<2
ax:
	dA = *(*int32)(unsafe.Add(a, uint32(P)))
	if dA == 0 {
		ah = O
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if dB != 0 {
		goto ay
	}
	ah = O + 1
	goto d
am:
	dx = m.G1
	dy = Fn574(m, l3, aS, b+64, b+56, l2, aj, dx+81547)
	a = m.M
	if dy < 0 {
		goto f
	}
	goto A
s:
	if l2 != 2 {
		goto ao
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	goto i
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	ds = m.G1
	dt = Fn574(m, l3, aS, b+64, b+56, l2, aj, ds+81547)
	a = m.M
	if dt < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto A
an:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	goto t
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if dC == 0 {
		goto ap
	}
	dD = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if dD == 0 {
		goto aq
	}
	a1 = O + 4
	if a1 != 2 {
		O = a1
		P = P + 16
		goto ax
	}
	goto i
ar:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto B
	}
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a4, dH)
	a = m.M
	if dI != 0 {
		goto aD
	}
	e = 280
	goto a
B:
	a5 = Fn366(m, aB)
	a = m.M
	if a5 != 0 {
		f = a5
		goto u
	}
	e = 280
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
as:
	dM = m.Env.PyObject_GetAttr(m, d, a6)
	a = m.M
	g = dM
	goto at
au:
	dN = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[5])))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if a9 == 0 {
		goto aE
	}
	dP = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, d, a8)
	a = m.M
	h = dP
aF:
	if h != 0 {
		goto aG
	}
	al = 0
	j = W
	s = f
	k = al
	l = g
	n = al
	o = 283
	p = al
	q = al
	goto b
aE:
	dQ = m.Env.PyObject_GetAttr(m, d, a8)
	a = m.M
	h = dQ
	goto aF
aG:
	dR = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[6])))
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bb == 0 {
		goto aH
	}
	dT = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	i = dT
aI:
	if i != 0 {
		goto aJ
	}
	aC = 0
	j = W
	s = f
	k = aC
	l = g
	n = h
	o = 284
	p = aC
	q = aC
	goto b
aH:
	dU = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	i = dU
	goto aI
aJ:
	dV = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[7])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bd == 0 {
		goto aK
	}
	dX = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	r = dX
aL:
	if r != 0 {
		goto aM
	}
	be = 0
	j = W
	s = f
	k = be
	l = g
	n = h
	o = 285
	p = be
	q = i
	goto b
aK:
	dY = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	r = dY
	goto aL
aM:
	dZ = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[8])))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bg == 0 {
		goto aN
	}
	d1 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	t = d1
aO:
	if t != 0 {
		goto aP
	}
	j = W
	s = f
	k = 0
	l = g
	n = h
	o = 286
	p = r
	q = i
	goto b
aN:
	d2 = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	t = d2
	goto aO
aP:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = m.G28
	if d3 == d4 {
		goto aQ
	}
	bl = b + 64 | 4
	v = f
	bm = -2147483647
	u = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	d5 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[9])))
	if F == 0 {
		goto aS
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn + 1
aT:
	am = m.Env.PyObject_Vectorcall(m, v, bl, bm, F)
	a = m.M
	if u == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if am != 0 {
		goto aU
	}
	e = 280
	goto a
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bh {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bh + 1
aV:
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bi {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bi + 1
aW:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bl = b + 64
	v = aD
	bm = 2
	u = aE
	goto aR
c:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c0 {
		goto K
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c1
	if c1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if L == 0 {
		S = K
		T = N
		goto j
	}
	aK = K
	aL = L
	aM = N
	goto v
e:
	K = 0
	L = ac
	E = ad
	N = ae
	goto c
L:
	ac = 0
	ad = w
	ae = 289
	goto e
M:
	aK = 0
	aL = y
	aM = 291
	goto v
N:
	ac = 0
	ad = D
	ae = 293
	goto e
r:
	eT = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[10])))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cO == 0 {
		goto aX
	}
	eV = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, C, cN)
	a = m.M
	J = eV
aY:
	if J != 0 {
		goto aZ
	}
	K = B
	L = 0
	E = C
	N = 295
	goto c
aS:
	ab = 0
	an = 280
	if u == ab {
		j = ab
		s = v
		k = t
		l = g
		n = h
		o = an
		p = r
		q = i
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		j = ab
		s = v
		k = t
		l = g
		n = h
		o = an
		p = r
		q = i
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		j = ab
		s = v
		k = t
		l = g
		n = h
		o = an
		p = r
		q = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = ab
	s = v
	k = t
	l = g
	n = h
	o = an
	p = r
	q = i
	goto b
aU:
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
a0:
	bH = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if w == 0 {
		e = 289
		goto a
	}
	bK = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[2])))
	aF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[13])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aF, d9)
	a = m.M
	if X == 0 {
		goto a1
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		x = X
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bL + 1
	x = X
Q:
	ed = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[10])))
	ee = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bP == 0 {
		goto a2
	}
	ef = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, x, bO)
	a = m.M
	G = ef
a3:
	aG = 289
	if G == 0 {
		ac = x
		ad = w
		ae = aG
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	Q = m.Env.PyNumber_Negative(m, G)
	a = m.M
	if Q != 0 {
		goto a4
	}
	K = G
	L = 0
	E = w
	N = aG
	goto c
a1:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto a5
	}
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bM, eb)
	a = m.M
	if ec == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bN = Fn366(m, aF)
	a = m.M
	if bN == 0 {
		goto L
	}
	x = bN
	goto Q
a2:
	eg = m.Env.PyObject_GetAttr(m, x, bO)
	a = m.M
	G = eg
	goto a3
a4:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	bU = 0
	bV = Fn594(m, w, Q)
	a = m.M
	if bV < bU {
		K = bU
		L = Q
		E = w
		N = aG
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	if bV == 0 {
		goto a6
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[11])))
	ej = m.Env.PyObject_DelItem(m, c, ei)
	a = m.M
	if !(0 <= ej) {
		e = 290
		goto a
	}
a6:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
a7:
	b1 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if y == 0 {
		e = 291
		goto a
	}
	b4 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[2])))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[13])))
	en = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, em, aH, en)
	a = m.M
	if Y == 0 {
		goto a8
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		z = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5 + 1
	z = Y
W:
	er = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[10])))
	es = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b9 == 0 {
		goto a9
	}
	et = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, z, b8)
	a = m.M
	H = et
ba:
	if H != 0 {
		goto bb
	}
	ac = y
	ad = z
	ae = 291
	goto e
a8:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bc
	}
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b6, ep)
	a = m.M
	if eq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b7 = Fn366(m, aH)
	a = m.M
	if b7 == 0 {
		goto M
	}
	z = b7
	goto W
a9:
	eu = m.Env.PyObject_GetAttr(m, z, b8)
	a = m.M
	H = eu
	goto ba
bb:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	R = m.Env.PyNumber_Negative(m, H)
	a = m.M
	if R == 0 {
		aN = H
		aO = y
		aP = 0
		aQ = 291
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto Y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	ce = 0
	cf = Fn594(m, y, R)
	a = m.M
	if !(ce <= cf) {
		K = ce
		L = y
		E = R
		N = 291
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto aa
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if cf == 0 {
		goto bd
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[14])))
	ex = m.Env.PyObject_DelItem(m, c, ew)
	a = m.M
	if !(0 <= ex) {
		e = 292
		goto a
	}
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ck + 1
be:
	cl = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if D == 0 {
		e = 293
		goto a
	}
	co = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[13])))
	eB = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aI, eB)
	a = m.M
	if Z == 0 {
		goto bf
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		A = Z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp + 1
	A = Z
ac:
	eF = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[10])))
	eG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if ct == 0 {
		goto bg
	}
	eH = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, A, cs)
	a = m.M
	I = eH
bh:
	cu = 293
	if I == 0 {
		ac = A
		ad = D
		ae = cu
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	cx = 0
	cy = Fn594(m, D, I)
	a = m.M
	if cy < cx {
		K = I
		L = cx
		E = D
		N = cu
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	if cy == 0 {
		goto ag
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[15])))
	eL = m.Env.PyObject_DelItem(m, c, eK)
	a = m.M
	if 0 <= eL {
		goto ag
	}
	e = 294
	goto a
bf:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bi
	}
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cq, eD)
	a = m.M
	if eE == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cr = Fn366(m, aI)
	a = m.M
	if cr == 0 {
		goto N
	}
	A = cr
	goto ac
bg:
	eI = m.Env.PyObject_GetAttr(m, A, cs)
	a = m.M
	I = eI
	goto bh
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
bj:
	cE = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto ah
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if B == 0 {
		e = 295
		goto a
	}
	cH = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[2])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[13])))
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aJ, eP)
	a = m.M
	if aa == 0 {
		goto bk
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cI {
		C = aa
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI + 1
	C = aa
	goto r
bk:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto ai
	}
	eQ = m.G15
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cJ, eR)
	a = m.M
	if eS != 0 {
		goto bl
	}
	af = B
	ag = 295
	goto y
ai:
	cK = Fn366(m, aJ)
	a = m.M
	if cK != 0 {
		C = cK
		goto r
	}
	af = B
	ag = 295
	goto y
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aX:
	eW = m.Env.PyObject_GetAttr(m, C, cN)
	a = m.M
	J = eW
	goto aY
aZ:
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cR = 0
	cS = Fn594(m, B, J)
	a = m.M
	if !(cR <= cS) {
		aN = B
		aO = J
		aP = cR
		aQ = 295
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto ak
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cV {
		goto al
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cW
	if cW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	if cS == 0 {
		goto bm
	}
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[16])))
	eZ = m.Env.PyObject_DelItem(m, c, eY)
	a = m.M
	if !(0 <= eZ) {
		e = 296
		goto a
	}
bm:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		U = cX
		goto z
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	U = cZ
	goto z
}
func Fn2570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, c9, b, da, aq, ar, aQ, db, dc, s, Y, dd, de, df, Z, aR int32
	var h, as, dg, aS, dh, aT, di, aa, dj, dk, dl, aU, aV, dm, o, dn int32
	var aW, aX, t, do, aY, aZ, a0, g, dp, a1, a2, u, a3, a4, a5, ab int32
	var dq, v, a6, dr, ac, at, a7, a8, a9, ba, K, z, bb, bc, bd, L int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, N, ds, au, w, dt, bn, av int32
	var bo, aw, bp, du, ad, j, k, dv, bq, dw, br, dx, dy, l, dz, x int32
	var dA, dB, bs, dC, O, ax, dD, bt, ay, bu, bv, bw, bx, P, by, az int32
	var aA, aB, dE, dF, aC, bz, dG, dH, dI, ae, dJ, dK, bA, bB, dL, dM int32
	var dN, dO, Q, bC, bD, dP, dQ, A, bE, af, B, dR, dS, dT, bF, dU int32
	var dV, ag, bG, bH, bI, bJ, dW, dX, c, bK, bL, e, R, dY, bM, dZ int32
	var d0, d1, aD, d2, d3, d4, bN, d5, d6, d7, d8, bO, d9, S, aE, ea int32
	var bP, aF, bQ, bR, bS, bT, T, eb, bU, aG, aH, aI, ec, ed, aJ, bV int32
	var ee, aK, ef, eg, eh, bW, ei, ej, ek, el, em, en, bX, eo, ep, eq int32
	var bY, er, es, bZ, et, eu, ev, ew, ex, ey, b0, ez, eA, eB, eC, eD int32
	var eE, eF, b1, C, b2, b3, d, ah, b4, b5, ai, b6, b7, b8, D, E int32
	var F, G, eG, b9, eH, eI, eJ, ca, eK, eL, eM, eN, n, cb, cc, cd int32
	var ce, eO, eP, eQ, eR, eS, aL, cf, cg, eT, aM, ch, aj, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, ak, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, eU, U, eV, cE, cF, eW, eX, r, cG, f, cH, cI int32
	var V, cJ, cK, cL, al, aN, aO, cM, cN, cO, cP, cQ, cR, eY, cS, eZ int32
	var cT, e0, e1, e2, cU, e3, e4, e5, e6, H, cV, cW, cX, cY, i, am int32
	var cZ, c0, y, an, c1, c2, ao, c3, c4, c5, q, p, ap, c6, c7, c8 int32
	var W, X int32
	var e7 int64
	var e8, e9, I, J float64
	_, _ = df, dl
	aP = 0
	c9 = m.G0
	b = c9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	da = m.G1
	e7 = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	if l3 == aP {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 36137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 89434
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aa+88888, b)
	a = m.M
e:
	c8 = m.G1
	Fn2503(m, c8+36125, 126, c8+2152)
	a = m.M
	W = 0
	X = b
j:
	m.G0 = X + 80
	return W
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o == 0 {
		y = b
		goto f
	}
	dn = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[18])))
	t = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if t == 0 {
		goto ap
	}
	do = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(do)+136))
	if aY != 0 {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		g = t
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ + 1
	g = t
J:
	dp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[19])))
	u = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if u == 0 {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	v = u
	a6 = a3
au:
	dr = m.G28
	if a6 == dr {
		goto av
	}
	K = v
	z = 0
	bb = b + 60
	bc = -2147483648
aw:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	L = Fn2517(m, K, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if z == bd {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	if L == bi {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(N)+92))
	au = ds
ax:
	w = *(*int32)(unsafe.Add(a, uint32(au)))
	if w == 0 {
		goto ay
	}
	dt = m.G5
	if w != dt {
		goto az
	}
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bn != 0 {
		au = bn
		goto ax
	}
	av = 0
	ad = av
	j = av
	k = av
aA:
	dv = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[20])))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if br == 0 {
		goto aB
	}
	dx = m.T0[br].(func(*base.Module, int32, int32) int32)(m, h, bq)
	a = m.M
	l = dx
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	if l == 0 {
		d = b
		goto g
	}
	dz = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[21])))
	dA = m.G5
	if x == dA {
		goto N
	}
	dB = m.G12
	if x == l {
		af = dB
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dC = m.G26
	if bs != dC {
		goto aD
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if O != ax {
		goto aE
	}
	P = int32(uint32(O) >> 3)
aF:
	if P == 0 {
		goto n
	}
	if P == 1 {
		goto aG
	}
	by = P<<2 + 8
	az = P
	aA = x + by
	aB = l + by
aH:
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = dE - dF
	if uint32(az) < 2 {
		Q = aC
		goto P
	}
	bz = -4
	if aC == 0 {
		az = az + -1
		aA = aA + bz
		aB = aB + bz
		goto aH
	}
	Q = aC
P:
	if Q == 0 {
		goto n
	}
	if O&2 != 0 {
		goto aI
	}
	bC = Q
aJ:
	bD = bC
aK:
	dP = m.G11
	if bD < 0 {
		A = dP
		goto Q
	}
n:
	dQ = m.G12
	A = dQ
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		af = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bE + 1
	af = A
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	B = af
aL:
	dR = m.G11
	if B == dR {
		goto R
	}
	dS = m.G12
	if B == dS {
		goto R
	}
	dT = m.G5
	if B != dT {
		goto aM
	}
R:
	bF = m.G11
	if B == bF {
		ag = bF
		goto S
	}
	V = l
T:
	cJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	cL = *(*int32)(unsafe.Add(a, uint32(N)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ad
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	if al == aN {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	eY = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[22])))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(eZ)+64))
	if cT != 0 {
		goto aN
	}
	e0 = m.Env.PyObject_Call(m, g, cS, int32(0))
	a = m.M
	H = e0
V:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	if H == 0 {
		i = b
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cX {
		q = aO
		p = b
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cY
	if cY != 0 {
		q = aO
		p = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = aO
	p = b
h:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if ap == 0 {
		W = q
		X = p
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		W = q
		X = p
		goto j
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		W = q
		X = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = q
	X = p
	goto j
aO:
	dm = m.Env.PyObject_GetAttr(m, h, aS)
	a = m.M
	o = dm
	goto I
aP:
	if s == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
r:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	dg = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[23])))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if aT == as {
		goto aO
	}
	di = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, h, aS)
	a = m.M
	o = di
	goto I
G:
	if l2 != 1 {
		goto ao
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	h = Z
	goto r
H:
	db = m.G1
	dc = Fn2558(m, l3, l1+l2<<2, b+56, b+52, l2, aq, db+36137)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dc < 0 {
		goto aP
	}
	if l2 != 0 {
		h = s
		goto r
	}
	if s != 0 {
		h = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 36137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 89434
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, Y+88888, b+32)
	a = m.M
	goto e
an:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	goto H
f:
	an = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if an == 0 {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if ao == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto t
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	c5 = m.G1
	Fn2503(m, c5+36125, 134, c5+2152)
	a = m.M
	q = 0
	p = y
	goto h
b:
	am = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if am == 0 {
		y = i
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		y = i
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	y = i
	goto f
X:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	V = e
	goto T
a:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	goto X
i:
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cG + 1
	f = r
	goto a
Z:
	eX = m.G12
	r = eX
	goto i
aa:
	eW = m.G11
	if cF < 1 {
		r = eW
		goto i
	}
	goto Z
u:
	eV = m.G11
	if U == 0 {
		r = eV
		goto i
	}
	if S&2 != 0 {
		goto aS
	}
	cE = U
aT:
	cF = cE
	goto aa
d:
	eU = m.G12
	f = eU
	goto a
g:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ah == 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ai == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	b8 = m.G1
	Fn2503(m, b8+36125, 135, b8+2152)
	a = m.M
	Fn2504(m, N, d+72, d+76, d+68)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = F
	G = m.Env.PyTuple_FromArray(m, d+56, int32(3))
	a = m.M
	if G == 0 {
		goto x
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+64))
	if b9 != 0 {
		goto aU
	}
	eH = m.Env.PyObject_Call(m, g, G, int32(0))
	a = m.M
	n = eH
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto ac
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if n == 0 {
		goto x
	}
	eO = m.G11
	if n == eO {
		goto ae
	}
	eP = m.G12
	if n == eP {
		goto ae
	}
	eQ = m.G5
	if n != eQ {
		goto aV
	}
ae:
	eR = m.G11
	aL = base.B2i32(n == eR)
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto af
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	if aL < 0 {
		goto x
	}
	if aL != 0 {
		goto aX
	}
	eT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2556(m, eT, D, E, F)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aM
x:
	ch = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ad
	if aj == 0 {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if k == 0 {
		i = d
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		i = d
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		i = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = d
	goto b
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		d = b
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b3
	if b3 != 0 {
		d = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = b
	goto g
aG:
	dN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Q = dN - dO
	goto P
ap:
	dL = m.G4
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	m.Env.PyErr_SetObject(m, dM, aX)
	a = m.M
	i = b
	goto b
aq:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, t, o, aW)
	a = m.M
	if a0 == 0 {
		i = b
		goto b
	}
	g = a0
	goto J
m:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		i = b
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		i = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = b
	goto b
ar:
	dJ = m.G4
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetObject(m, dK, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
as:
	ab = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, u, o, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	if ab == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	v = ab
	a6 = dq
	goto au
av:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+8))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + 1
aY:
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto ag
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	K = ac
	z = at
	bb = b + 56
	bc = 1
	goto aw
az:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bo + 1
a0:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp + 1
a1:
	du = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ad = w
	j = aw
	k = du
	goto aA
aB:
	dy = m.Env.PyObject_GetAttr(m, h, bq)
	a = m.M
	l = dy
	goto aC
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ae == 0 {
		C = l
		goto k
	}
	B = ae
	goto aL
N:
	dI = m.Env.PyObject_RichCompare(m, x, l, int32(0))
	a = m.M
	ae = dI
	goto ah
aD:
	dG = m.G27
	if bs != dG {
		goto N
	}
	dH = Fn2571(m, x, l)
	a = m.M
	ae = dH
	goto ah
aE:
	dD = m.G11
	bt = 3
	ay = O & bt
	bu = ax & bt
	if uint32(bu) < uint32(ay) {
		A = dD
		goto Q
	}
	if uint32(ay) < uint32(bu) {
		goto n
	}
	bv = 3
	bw = int32(uint32(O) >> (uint(bv) % 32))
	bx = (bw - int32(uint32(ax)>>(uint(bv)%32))) * (1 - ay)
	if bx != 0 {
		bD = bx
		goto aK
	}
	P = bw
	goto aF
aI:
	bC = 0 - Q
	goto aJ
c:
	b1 = m.Env.PyObject_RichCompare(m, e, c, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	if b1 != 0 {
		goto X
	}
	C = e
	goto k
a2:
	eE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = eE - eF
	goto u
a3:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = eD
	goto T
S:
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bG {
		goto ai
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bH
	if bH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
a4:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = m.Env.PyObject_VectorcallMethod(m, dX, b+56, int32(-2147483647), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto aj
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c == 0 {
		goto a5
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dY = m.G27
	if R != dY {
		goto a6
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = m.G27
	if bM != dZ {
		goto a7
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.G11
	if base.F64_le(e9, e8) == 0 {
		goto d
	}
	f = d0
	goto a
aM:
	dU = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dU == 0 {
		goto a3
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = dV
	goto S
a5:
	if e == 0 {
		d = b
		goto g
	}
	C = e
	goto k
a6:
	d7 = m.G26
	if R != d7 {
		goto a8
	}
	d8 = m.G11
	if e == c {
		f = d8
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G26
	if bO != d9 {
		goto a9
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != aE {
		goto ba
	}
	T = int32(uint32(S) >> 3)
bb:
	eb = m.G11
	if T == 0 {
		r = eb
		goto i
	}
	if T == 1 {
		goto a2
	}
	bU = T<<2 + 8
	aG = e + bU
	aH = T
	aI = c + bU
bc:
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	ed = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ec - ed
	if uint32(aH) < 2 {
		U = aJ
		goto u
	}
	bV = -4
	if aJ == 0 {
		aG = aG + bV
		aH = aH + -1
		aI = aI + bV
		goto bc
	}
	U = aJ
	goto u
a7:
	d1 = m.G26
	if bM != d1 {
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aD) {
		goto bd
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = m.G11
	if base.F64_le(I, base.F64_convert_i32_s(d2*(1-aD&3))) == 0 {
		goto d
	}
	f = d3
	goto a
bd:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto be
	}
	d4 = m.G11
	if base.F64_le(I, float64(0)) == 0 {
		goto d
	}
	f = d4
	goto a
be:
	bN = aD & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto bf
	}
	if 1 < uint32(bN) {
		goto d
	}
	d5 = m.G11
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto c
	}
	f = d5
	goto a
bf:
	d6 = m.G11
	if bN == 0 {
		f = d6
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto c
a8:
	ek = m.G10
	if R != ek {
		goto bg
	}
	el = m.G11
	if e == c {
		f = el
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = m.G10
	if em != en {
		goto c
	}
	bX = m.Env.PyUnicode_Compare(m, e, c)
	a = m.M
	if bX != -1 {
		goto ak
	}
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	C = e
	goto k
a9:
	ee = m.G27
	if bO != ee {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aK) {
		goto bh
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eg = m.G11
	if base.F64_ge(J, base.F64_convert_i32_s(ef*(1-aK&3))) != 0 {
		f = eg
		goto a
	}
	goto d
ba:
	ea = m.G11
	bP = 3
	aF = S & bP
	bQ = aE & bP
	if uint32(bQ) < uint32(aF) {
		r = ea
		goto i
	}
	if uint32(aF) < uint32(bQ) {
		goto Z
	}
	bR = 3
	bS = int32(uint32(S) >> (uint(bR) % 32))
	bT = (bS - int32(uint32(aE)>>(uint(bR)%32))) * (1 - aF)
	if bT != 0 {
		cF = bT
		goto aa
	}
	T = bS
	goto bb
bh:
	if uint64(base.I64_reinterpret_f64(J)<<1) < 18437736874454810624 {
		goto bi
	}
	eh = m.G11
	if base.F64_ge(J, float64(0)) == 0 {
		goto d
	}
	f = eh
	goto a
bi:
	bW = aK & 3
	if base.F64_ge(J, float64(0)) == 0 {
		goto bj
	}
	ei = m.G11
	if 1 < uint32(bW) {
		f = ei
		goto a
	}
	if base.F64_lt(J, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto c
bj:
	if bW == 0 {
		goto d
	}
	ej = m.G11
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	f = ej
	goto a
bg:
	er = m.G32
	if R != er {
		goto bk
	}
	es = m.G11
	if e == c {
		f = es
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G32
	if bZ != et {
		goto bl
	}
	eu = Fn2572(m, e, c)
	a = m.M
	f = eu
	goto a
ak:
	ep = m.G12
	eq = m.G11
	if bX < 1 {
		goto bm
	}
	bY = ep
bn:
	f = bY
	goto a
bm:
	bY = eq
	goto bn
bk:
	ex = m.G41
	if R != ex {
		goto c
	}
	ey = m.G11
	if e == c {
		f = ey
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = m.G41
	if b0 != ez {
		goto bo
	}
	eA = Fn2574(m, e, c)
	a = m.M
	f = eA
	goto a
bl:
	ev = m.G41
	if bZ != ev {
		goto c
	}
	ew = Fn2573(m, e, c)
	a = m.M
	f = ew
	goto a
bo:
	eB = m.G32
	if b0 != eB {
		goto c
	}
	eC = Fn2575(m, e, c)
	a = m.M
	f = eC
	goto a
aX:
	if D == 0 {
		goto A
	}
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if E == 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if F == 0 {
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	cu = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ad
	if ak == 0 {
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k == 0 {
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	cB = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < cC {
		q = cB
		p = d
		goto h
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = cC + 1
	q = cD
	p = d
	goto h
aU:
	eI = m.G1
	eJ = m.Env.Py_EnterRecursiveCall(m, eI+9520)
	a = m.M
	if eJ != 0 {
		goto al
	}
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, g, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ca != 0 {
		n = ca
		goto ab
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK != 0 {
		goto al
	}
	eL = m.G1
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	m.Env.PyErr_SetString(m, eN, eL+36487)
	a = m.M
al:
	n = 0
	goto ab
aV:
	eS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aL = eS
	goto aW
aS:
	cE = 0 - U
	goto aT
aN:
	e1 = m.G1
	e2 = m.Env.Py_EnterRecursiveCall(m, e1+9520)
	a = m.M
	if e2 != 0 {
		goto am
	}
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, g, cS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cU != 0 {
		H = cU
		goto V
	}
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 != 0 {
		goto am
	}
	e4 = m.G1
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+36487)
	a = m.M
am:
	H = 0
	goto V
}
func Fn3105(m *base.Module, l0 int32) int32 {
	a := m.M
	var cY, d, cZ, aH, c0, c1, c2, aI, aJ, P, ae, aK, aL, aM, aN, aO int32
	var aP, af, c3, c4, c5, c6, ag, aQ, ah, aR, c7, aS, ai, c8, aT, c9 int32
	var aU, aV, aW, aX, aY, aZ, a0, aj, h, E, a1, a2, ak, da, db, w int32
	var Q, q, dc, dd, a3, a4, de, a5, a6, al, F, df, dg, am, R, an int32
	var ao, S, T, ap, U, aq, ar, dh, di, a7, a8, V, dj, W, a9, ba int32
	var dk, bb, bc, X, dl, G, bd, dm, be, dn, bf, do, bg, dp, bh, bi int32
	var bj, as, at, dq, dr, ds, bk, Y, dt, bl, du, bm, dv, bn, H, bo int32
	var bp, bq, br, dw, dx, bs, dy, dz, dA, dB, au, dC, dD, dE, dF, av int32
	var dG, dH, bt, dI, dJ, j, aw, dK, bu, bv, dL, dM, x, dN, dO, dP int32
	var dQ, y, z, bw, bx, dR, dS, dT, by, bz, Z, dU, dV, A, bA, dW int32
	var dX, dY, bB, bC, bD, dZ, d0, r, bE, d1, bF, B, d2, d3, d4, bG int32
	var bH, bI, bJ, bK, d5, d6, s, bL, d7, bM, C, d8, d9, ea, bN, bO int32
	var bP, bQ, bR, eb, ec, I, D, bS, bT, ax, bU, ed, ee, ef, bV, bW int32
	var eg, eh, k, ei, bX, ej, bY, ek, el, t, bZ, b0, b1, em, en, eo int32
	var b2, b3, ep, eq, l, er, b4, es, b5, et, eu, u, b6, b7, b8, b9 int32
	var ev, ew, ex, ca, cb, J, ey, ez, eA, eB, v, eC, cc, cd, eD, eE int32
	var eF, ce, cf, ay, eG, eH, eI, eJ, K, eK, eL, eM, eN, n, eO, eP int32
	var az, cg, ch, ci, eQ, eR, eS, cj, ck, L, eT, eU, eV, eW, o, eX int32
	var eY, aA, cl, cm, cn, eZ, e0, e1, co, cp, N, e2, e3, e4, e5, p int32
	var e6, e7, aB, cq, cr, cs, e8, e9, fa, ct, cu, i, cv, aa, cw, fb int32
	var fc, fd, cx, cy, fe, ff, fg, cz, cA, fh, fi, fj, cB, cC, fk, fl int32
	var fm, cD, cE, ab, ac, cF, cG, O, e, g, f, cH, cI, cJ, cK, cL int32
	var aC, cM, cN, fn, fo, fp, aD, aE, cO, cP, cQ, cR, cS, b, c, fq int32
	var cT, fr, fs, aF, cU, ad, ft, cV, cW, fu, fv, fw, fx, fy, fz, cX int32
	var aG int32
	var fA, fB int64
	_, _, _, _, _ = c7, eC, eO, eX, e6
	cY = m.G0
	d = cY - 256
	m.G0 = d
	cZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[25])))
	if aH == 0 {
		goto E
	}
	if aH != l0 {
		goto F
	}
	aG = 0
g:
	m.G0 = d + 256
	return aG
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + 1
G:
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[25]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[26]))) = P
	ae = 0
	if P != 0 {
		goto H
	}
	b = ae
	c = 1
a:
	fq = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[25])))
	if cT == 0 {
		goto I
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[26])))
	if b^1|base.B2i32(fs == 0) != 0 {
		ad = cT
		goto J
	}
	aF = m.G1
	Fn3115(m, aF+11737, c, aF+926)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[25])))
	if cU == 0 {
		goto c
	}
	ad = cU
J:
	ft = m.G1
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[25]))) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
c:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[25])))
	if fz != 0 {
		goto K
	}
	cX = -1
L:
	aG = cX
	goto g
F:
	c0 = m.G1
	c1 = m.G6
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.Env.PyErr_SetString(m, c2, c0+84508)
	a = m.M
	aG = -1
	goto g
H:
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aK + 1
M:
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27]))) = aM
	if aM == 0 {
		b = ae
		c = 1
		goto a
	}
	aN = m.G1
	aO = m.Env.PyImport_AddModuleRef(m, aN+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[28]))) = aO
	if aO == 0 {
		b = ae
		c = 1
		goto a
	}
	aP = 0
	af = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	c5 = m.Env.PyObject_SetAttrString(m, c3, af+71284, c4)
	a = m.M
	if !(aP <= c5) {
		b = aP
		c = 1
		goto a
	}
	c6 = m.G7
	ag = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ag&-65536 == 51314688 {
		goto N
	}
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ag) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ag)>>(uint(aQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah + 11742
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah + 38923
	aR = d + 48
	c7 = m.Env.PyOS_snprintf(m, aR, int32(200), ah+58098, d+aQ)
	a = m.M
	aS = 1
	ai = 0
	c8 = m.Env.PyErr_WarnEx(m, ai, aR, aS)
	a = m.M
	if c8 < ai {
		b = ai
		c = aS
		goto a
	}
N:
	aT = 0
	c9 = m.G1
	aU = m.Env.PyTuple_New(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[29]))) = aU
	if aU == 0 {
		b = aT
		c = 1
		goto a
	}
	aV = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+89434, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[30]))) = aX
	if aX == 0 {
		b = aV
		c = 1
		goto a
	}
	aY = 0
	aZ = m.G1
	a0 = m.Env.PyUnicode_FromStringAndSize(m, aZ+89434, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31]))) = a0
	if a0 == 0 {
		b = aY
		c = 1
		goto a
	}
	aj = 0
	h = m.Env.PyBytes_FromStringAndSize(m, aj, int32(1402))
	a = m.M
	if h == aj {
		b = aj
		c = 1
		goto a
	}
	E = h + 16
	a1 = 0
	a2 = a1
	ak = a1
O:
	da = m.G1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+295040+ak))))
	w = a2
	Q = db | 65280
	q = ak + 1
P:
	if Q&1 == 0 {
		goto Q
	}
	dc = m.G1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc+295040+q))))
	*(*uint8)(unsafe.Add(a, uint32(E+w))) = uint8(dd)
	a3 = 1
	S = w + a3
	T = q + a3
R:
	if 1402 <= uint32(S) {
		goto S
	}
	if Q&512 == 0 {
		a2 = S
		ak = T
		goto O
	}
	w = S
	Q = int32(uint32(Q) >> 1)
	q = T
	goto P
S:
	if T != 938 {
		goto T
	}
	ap = 0
	U = ap
	aq = ap
	ar = ap
U:
	dh = m.G1
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dh+294832+U))))
	a7 = di & 511
	a8 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, E+aq, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = V
	if V == a8 {
		W = V
		goto h
	}
	if uint32(ar) < 10 {
		W = V
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	W = dj
h:
	if W != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cS = 1
W:
	b = 0
	c = cS
	goto a
Q:
	a4 = q + 2
	de = m.G1
	a5 = de + 295040 + q
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	al = a6 & 255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(a5+1))))
	if a6 <= -1 {
		goto X
	}
	am = a4
	R = F
	an = al
j:
	ao = R + 3
	if ao == 0 {
		goto Y
	}
	base.MemoryCopy(m, E+w, E+(w-(an+R))+-3, ao)
Y:
	S = ao + w
	T = am
	goto R
X:
	if !(base.I32_extend8_s(F) < 0) {
		am = a4
		R = F & 31
		an = F<<2&384 + al
		goto j
	}
	df = m.G1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+295040+q+2))))
	am = q + 3
	R = dg
	an = F<<7&16256 + al
	goto j
k:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = cQ
	c = cR
	goto a
T:
	fn = m.G1
	fo = m.G6
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+57320)
	a = m.M
	aD = 1
	aE = 0
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		b = aE
		c = aD
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		b = aE
		c = aD
		goto a
	}
	cQ = aE
	cR = aD
	goto k
Z:
	X = 1
	dl = m.G1
	G = E + bb
	bd = m.Env.PyBytes_FromStringAndSize(m, G, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[32]))) = bd
	if bd == 0 {
		goto e
	}
	dm = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, G+1, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[33]))) = be
	if be == 0 {
		goto e
	}
	dn = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, G+33, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[34]))) = bf
	if bf == 0 {
		goto e
	}
	do = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, G+52, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[35]))) = bg
	if bg == 0 {
		goto e
	}
	dp = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, G+84, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[36]))) = bh
	if bh == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	as = 104
aa:
	at = 1
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq+782148+as)))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		cS = at
		goto W
	}
	bk = as + 4
	if bk != 328 {
		as = bk
		goto aa
	}
	Y = 0
	dt = m.G1
	bl = m.Env.PyLong_FromLong(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[37]))) = bl
	if bl == Y {
		b = Y
		c = at
		goto a
	}
	du = m.G1
	bm = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[38]))) = bm
	if bm == 0 {
		b = Y
		c = at
		goto a
	}
	dv = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dv
	bn = 1
	H = m.Env.PyTuple_Pack(m, bn, d)
	a = m.M
	if H == 0 {
		goto ab
	}
	bo = m.G1
	bp = Fn3106(m, 0, bo+640096, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[39]))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		bs = bp
		goto ac
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[39])))
	bs = dx
ac:
	if bs != 0 {
		goto m
	}
ab:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto m
	}
	b = bn
	c = 1
	goto a
V:
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(dk+782148+U+104))) = W
	bb = aq + a7
	bc = ar + 1
	if bc != 51 {
		U = U + 4
		aq = bb
		ar = bc
		goto U
	}
	goto Z
e:
	aC = 0
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		b = aC
		c = X
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN == 0 {
		cQ = aC
		cR = X
		goto k
	}
	b = aC
	c = X
	goto a
m:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz != 0 {
		goto d
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[40])))
	if dB == 0 {
		goto ae
	}
	au = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	dD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41])))
	dE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	dF = m.Env.PyObject_SetAttr(m, dC, dD, dE)
	a = m.M
	if dF < 0 {
		goto d
	}
ae:
	av = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if av == 0 {
		goto d
	}
	dG = m.G1
	dH = m.Env.PyDict_GetItemString(m, av, dG+11742)
	a = m.M
	if dH != 0 {
		goto af
	}
	bt = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[25])))
	dJ = m.Env.PyDict_SetItemString(m, av, bt+11742, dI)
	a = m.M
	if dJ < 0 {
		goto d
	}
af:
	j = m.G1
	aw = m.G9
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))) = j + 782452
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = j + 782400
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = j + 782392
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dK
	bu = 1
	bv = m.Env.PyTuple_FromArray(m, d+48, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))) = bv
	if bv != 0 {
		goto ag
	}
	b = bu
	c = 1
	goto a
d:
	cL = 1
	b = cL
	c = cL
	goto a
ag:
	dL = Fn3107(m)
	a = m.M
	if dL < 0 {
		goto d
	}
	dM = Fn3108(m)
	a = m.M
	if dM < 0 {
		goto d
	}
	x = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dN
	fA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = fA
	dO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dP
	fB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = fB
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dQ
	y = 1
	z = Fn3109(m, d+48, 8)
	a = m.M
	if z == 0 {
		b = y
		c = 9
		goto a
	}
	bw = 0
	bx = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[26])))
	dS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[56])))
	dT = m.Env.PyDict_SetItem(m, dR, dS, z)
	a = m.M
	if bw <= dT {
		goto ah
	}
	e = 9
	g = z
	f = bw
b:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if f == 0 {
		b = y
		c = e
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		b = y
		c = e
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		b = y
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = y
	c = e
	goto a
ah:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	Z = 0
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[57])))
	A = Fn3110(m, dV, Z, Z)
	a = m.M
	if A == 0 {
		b = y
		c = 15
		goto a
	}
	bA = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[26])))
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[57])))
	dY = m.Env.PyDict_SetItem(m, dW, dX, A)
	a = m.M
	if !(0 <= dY) {
		e = 15
		g = A
		f = Z
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	bD = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[58])))
	r = Fn3110(m, d0, d+48, 1)
	a = m.M
	if r == 0 {
		b = 1
		c = 17
		goto a
	}
	bE = 17
	d1 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[55])))
	B = Fn3111(m, r, bF)
	a = m.M
	if B == 0 {
		e = bE
		g = r
		f = Z
		goto b
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[26])))
	d4 = m.Env.PyDict_SetItem(m, d3, bF, B)
	a = m.M
	if !(0 <= d4) {
		e = bE
		g = r
		f = B
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bK = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[59])))
	s = Fn3110(m, d6, d+48, 1)
	a = m.M
	if s == 0 {
		b = 1
		c = 18
		goto a
	}
	bL = 18
	d7 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[52])))
	C = Fn3111(m, s, bM)
	a = m.M
	if C == 0 {
		e = bL
		g = s
		f = 0
		goto b
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[26])))
	ea = m.Env.PyDict_SetItem(m, d9, bM, C)
	a = m.M
	if ea < 0 {
		e = bL
		g = s
		f = C
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bR = 20
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[52])))
	I = Fn3112(m, ec)
	a = m.M
	if I == 0 {
		O = bR
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	D = Fn3113(m, I, d+52, -2147483648)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if D == 0 {
		O = bR
		goto f
	}
	ax = 0
	bU = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[26])))
	ee = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[60])))
	ef = m.Env.PyDict_SetItem(m, ed, ee, D)
	a = m.M
	if ax <= ef {
		goto ai
	}
	e = 20
	g = D
	f = ax
	goto b
f:
	b = 1
	c = O
	goto a
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[60])))
	k = Fn3112(m, eh)
	a = m.M
	if k == 0 {
		b = 1
		c = 22
		goto a
	}
	ei = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[61])))
	ej = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bY == 0 {
		goto aj
	}
	ek = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, k, bX)
	a = m.M
	t = ek
ak:
	if t != 0 {
		goto al
	}
	e = 22
	g = k
	f = ax
	goto b
aj:
	el = m.Env.PyObject_GetAttr(m, k, bX)
	a = m.M
	t = el
	goto ak
al:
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
	b1 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[26])))
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[62])))
	eo = m.Env.PyDict_SetItem(m, em, en, t)
	a = m.M
	if 0 <= eo {
		goto am
	}
	ab = 22
	ac = t
an:
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cF {
		O = ab
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG
	if cG != 0 {
		O = ab
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	O = ab
	goto f
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[60])))
	l = Fn3112(m, eq)
	a = m.M
	if l == 0 {
		b = 1
		c = 23
		goto a
	}
	er = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[50])))
	es = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b5 == 0 {
		goto ao
	}
	et = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, l, b4)
	a = m.M
	u = et
ap:
	if u != 0 {
		goto aq
	}
	ab = 23
	ac = l
	goto an
ao:
	eu = m.Env.PyObject_GetAttr(m, l, b4)
	a = m.M
	u = eu
	goto ap
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	b8 = 0
	b9 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[26])))
	ew = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[50])))
	ex = m.Env.PyDict_SetItem(m, ev, ew, u)
	a = m.M
	if !(b8 <= ex) {
		e = 23
		g = u
		f = b8
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	J = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
	ez = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[63])))
	eA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	eB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[64])))
	v = Fn3114(m, J+640032, ey, ez, eA, eB)
	a = m.M
	if v == 0 {
		b = 1
		c = 25
		goto a
	}
	eC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cc = 0
	cd = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[26])))
	eE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[51])))
	eF = m.Env.PyDict_SetItem(m, eD, eE, v)
	a = m.M
	if !(cc <= eF) {
		e = 25
		g = v
		f = cc
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	ay = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[26])))
	eH = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[65])))
	eI = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[38])))
	eJ = m.Env.PyDict_SetItem(m, eG, eH, eI)
	a = m.M
	if !(0 <= eJ) {
		b = 1
		c = 31
		goto a
	}
	K = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
	eL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[63])))
	eM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	eN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
	n = Fn3114(m, K+640048, eK, eL, eM, eN)
	a = m.M
	if n == 0 {
		b = 1
		c = 33
		goto a
	}
	eO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	eP = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = az
	cg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cg + 1
ar:
	ch = 0
	ci = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[26])))
	eR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[53])))
	eS = m.Env.PyDict_SetItem(m, eQ, eR, n)
	a = m.M
	if !(ch <= eS) {
		e = 33
		g = n
		f = ch
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	L = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54])))
	eU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63])))
	eV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[67])))
	o = Fn3114(m, L+640064, eT, eU, eV, eW)
	a = m.M
	if o == 0 {
		b = 1
		c = 47
		goto a
	}
	eX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	eY = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = aA
	cl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cl {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cl + 1
as:
	cm = 0
	cn = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[26])))
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[54])))
	e1 = m.Env.PyDict_SetItem(m, eZ, e0, o)
	a = m.M
	if !(cm <= e1) {
		e = 47
		g = o
		f = cm
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto C
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	N = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	e3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63])))
	e4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	e5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	p = Fn3114(m, N+640080, e2, e3, e4, e5)
	a = m.M
	if p == 0 {
		b = 1
		c = 60
		goto a
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	e7 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aB
	cq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cq + 1
at:
	cr = 0
	cs = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[26])))
	e9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[68])))
	fa = m.Env.PyDict_SetItem(m, e8, e9, p)
	a = m.M
	if !(cr <= fa) {
		e = 60
		g = p
		f = cr
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto d
	}
	cv = 0
	aa = 1
	cw = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	fc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[71])))
	fd = m.Env.PyDict_SetItem(m, i, fb, fc)
	a = m.M
	if fd < cv {
		e = aa
		g = i
		f = cv
		goto b
	}
	cx = 0
	cy = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[72])))
	ff = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[73])))
	fg = m.Env.PyDict_SetItem(m, i, fe, ff)
	a = m.M
	if fg < cx {
		e = aa
		g = i
		f = cx
		goto b
	}
	cz = 0
	cA = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[74])))
	fi = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[75])))
	fj = m.Env.PyDict_SetItem(m, i, fh, fi)
	a = m.M
	if fj < cz {
		e = aa
		g = i
		f = cz
		goto b
	}
	cB = 0
	cC = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[26])))
	fl = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[76])))
	fm = m.Env.PyDict_SetItem(m, fk, fl, i)
	a = m.M
	if fm < cB {
		e = aa
		g = i
		f = cB
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
I:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto c
	}
	fv = m.G1
	fw = m.G3
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	m.Env.PyErr_SetString(m, fx, fv+11737)
	a = m.M
	goto c
K:
	cX = 0
	goto L
}
func Fn3154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aW, b, aX, E, F, S, aY, aZ, j, x, a0, a1, a2, y, T int32
	var c, a3, g, a4, z, a5, a6, a7, U, V, W, a8, G, a9, X, h int32
	var ba, bb, bc, bd, be, A, Y, Z, bf, o, H, aa, I, ab, ac, ad int32
	var ae, p, af, J, K, L, bg, bh, N, ag, bi, bj, q, bk, bl, r int32
	var ah, B, ai, aj, bm, O, bn, s, ak, al, bo, bp, bq, am, e, br int32
	var an, bs, ao, bt, bu, i, C, ap, bv, bw, P, Q, aq, ar, as, at int32
	var k, t, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, bx, by, aF int32
	var bz, bA, f, aG, aH, bB, aI, u, l, aJ, aK, aL, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, aM, aN, aO, aP, aQ, aR, aS, d, aT, v, D, aU int32
	var aV, w int32
	var bK int64
	var n float64
	_, _, _ = a2, a7, bG
	R = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	aX = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	if l3 == R {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto c
	}
	if E == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 3349
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 89434
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, z+88888, b+16)
	a = m.M
c:
	aD = m.G1
	Fn3115(m, aD+3341, 25, aD+926)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		w = v
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		w = v
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		w = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = v
	goto f
a:
	aT = m.G1
	Fn3115(m, aT+3341, d, aT+926)
	a = m.M
	v = 0
	goto n
o:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	d = aR
	goto a
b:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	aF = 28
	bz = m.G38
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	f = Fn3113(m, bA, b+76, -2147483647)
	a = m.M
	if f == aE {
		d = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if aH&1073741824 == 0 {
		goto B
	}
	m.Env.PyErr_SetObject(m, aG, f)
	a = m.M
d:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		d = aF
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	aQ = 28
	if aP != 0 {
		d = aQ
		goto a
	}
	aR = aQ
	aS = f
	goto o
e:
	aj = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	O = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[60])))
	bn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bm, O, bn)
	a = m.M
	if s == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		e = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	e = s
p:
	br = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[79])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ao == 0 {
		goto D
	}
	bt = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	i = bt
E:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto F
	}
	if 1073741823 < C {
		goto q
	}
	ap = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = m.G28
	if bv == bw {
		goto G
	}
	k = 0
	t = i
	au = b + 76
	av = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aw = Fn3113(m, t, au, av)
	a = m.M
	if k == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if aw != 0 {
		v = aw
		goto n
	}
	d = 29
	goto a
s:
	if ai != 0 {
		goto b
	}
	goto e
g:
	ai = base.B2i32(B < 1)
	goto s
j:
	if r == 0 {
		goto b
	}
	if o&2 != 0 {
		goto I
	}
	ah = r
J:
	B = ah
	goto g
K:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = bk - bl
	goto j
h:
	if 0 <= q {
		ai = q
		goto s
	}
	d = 27
	goto a
t:
	bi = m.Env.PyObject_RichCompare(m, c, g, int32(1))
	a = m.M
	bj = Fn3156(m, bi)
	a = m.M
	q = bj
	goto h
L:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G27
	if W != a8 {
		goto M
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(G) {
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_le(n, base.F64_convert_i32_s(a9*(1-G&3))) != 0 {
		goto b
	}
	goto e
O:
	if j == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
k:
	a3 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[37])))
	a4 = m.G5
	if g == a4 {
		goto t
	}
	if c != g {
		goto L
	}
	goto b
l:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	c = y
	goto k
m:
	aY = m.G1
	aZ = Fn3155(m, l3, l1+l2<<2, b+72, b+68, l2, E, aY+3349)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aZ < 0 {
		goto O
	}
	if l2 != 0 {
		c = j
		goto k
	}
	if j != 0 {
		c = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 3349
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 89434
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+88888, b+48)
	a = m.M
	goto c
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto m
M:
	bf = m.G26
	if W != bf {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o != H {
		goto R
	}
	p = int32(uint32(o) >> 3)
S:
	if p == 0 {
		goto b
	}
	if p == 1 {
		goto K
	}
	af = p<<2 + 8
	J = g + af
	K = c + af
	L = p
T:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	N = bg - bh
	if uint32(L) < 2 {
		r = N
		goto j
	}
	ag = -4
	if N == 0 {
		J = J + ag
		K = K + ag
		L = L + -1
		goto T
	}
	r = N
	goto j
N:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto U
	}
	if base.F64_le(n, float64(0)) != 0 {
		goto b
	}
	goto e
U:
	X = G & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto V
	}
	if 1 < uint32(X) {
		goto e
	}
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		goto b
	}
W:
	h = m.Env.PyObject_RichCompare(m, c, g, int32(1))
	a = m.M
	if h != 0 {
		goto X
	}
	d = 27
	goto a
V:
	if X == 0 {
		goto b
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto W
X:
	ba = m.G11
	if h == ba {
		goto u
	}
	bb = m.G12
	if h == bb {
		goto u
	}
	bc = m.G5
	if h != bc {
		goto Y
	}
u:
	bd = m.G11
	A = base.B2i32(h == bd)
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		q = A
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		q = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = A
	goto h
Y:
	be = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	A = be
	goto Z
R:
	aa = 3
	I = o & aa
	ab = H & aa
	if !(uint32(I) <= uint32(ab)) {
		B = -1
		goto g
	}
	if !(uint32(ab) <= uint32(I)) {
		B = 1
		goto g
	}
	ac = 3
	ad = int32(uint32(o) >> (uint(ac) % 32))
	ae = (ad - int32(uint32(H)>>(uint(ac)%32))) * (1 - I)
	if ae != 0 {
		B = ae
		goto g
	}
	p = ad
	goto S
I:
	ah = 0 - r
	goto J
C:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto v
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, al, bp)
	a = m.M
	if bq != 0 {
		goto aa
	}
	d = 29
	goto a
v:
	am = Fn3117(m, O)
	a = m.M
	if am != 0 {
		e = am
		goto p
	}
	d = 29
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
D:
	bu = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	i = bu
	goto E
F:
	if C <= 1073741823 {
		goto ab
	}
	d = 29
	goto a
G:
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ad:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	k = Q
	t = P
	au = b + 72
	av = 2
	goto H
ab:
	aB = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	aC = 29
	if aB != 0 {
		d = aC
		goto a
	}
	aR = aC
	aS = e
	goto o
B:
	if -1 < aH {
		goto x
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if bB&64 == 0 {
		goto x
	}
	aI = 0
	u = m.Env.PyTuple_New(m, aI)
	a = m.M
	if u == aI {
		goto d
	}
	l = m.Env.PyObject_Call(m, f, u, int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if l == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if bC&64 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	bD = m.G1
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, bD+81623, b)
	a = m.M
af:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
ae:
	m.Env.PyErr_SetObject(m, f, l)
	a = m.M
	goto af
x:
	bH = m.G1
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+31874)
	a = m.M
	goto d
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, eE, b, bP, az, bQ, a2, bR, a3, bS, a4, bT, eF, bU, eG, a5 int32
	var bV, a6, bW, a7, bX, aA, eH, eI, eJ, eK, bY, eL, bZ, b0, a8, a9 int32
	var eM, ba, bb, y, z, eN, eO, eP, eQ, b1, eR, h, bc, l, b2, b3 int32
	var eS, bd, eT, U, b4, b5, eU, eV, eW, b6, be, f, eX, b7, eY, eZ int32
	var e0, b8, e1, e2, b9, e3, ca, cb, cc, cd, t, ce, cf, e4, e5, bf int32
	var bg, cg, ch, e6, aB, aC, bh, bi, V, ci, cj, q, ck, cl, W, c int32
	var d, e, X, e7, A, cm, cn, co, B, cp, cq, aD, j, cr, e8, e9 int32
	var cs, ct, cu, cv, bj, fa, cw, fb, aE, bk, aF, cx, aG, Y, n, u int32
	var r, fc, fd, cy, fe, bl, cz, bm, cA, bn, cB, aH, bo, cC, ff, fg int32
	var fh, cD, cE, aI, cF, cG, cH, bp, fi, cI, cJ, cK, bq, fj, fk, cL int32
	var cM, cN, fl, cO, fm, cP, k, fn, br, bs, bt, cQ, bu, cR, cS, fo int32
	var bv, cT, cU, bw, cV, bx, by, cW, Z, cX, cY, o, cZ, c0, c1, c2 int32
	var c3, c4, c5, v, C, fp, fq, c6, fr, bz, c7, bA, c8, bB, c9, bC int32
	var da, db, aa, dc, dd, de, df, g, bD, fs, bE, dg, ft, fu, p, aJ int32
	var fv, fw, i, bF, dh, di, s, dj, ab, dk, dl, fx, fy, fz, aK, bG int32
	var dm, dn, do, dp, dq, bH, dr, ac, ds, D, dt, du, dv, dw, bI, bJ int32
	var dx, dy, aL, aM, aN, bK, bL, bM, dz, fA, fB, fC, dA, dB, dC, dD int32
	var dE, dF, w, aO, dG, dH, fD, fE, ad, fF, fG, fH, fI, ae, aP, E int32
	var dI, dJ, dK, dL, dM, dN, aQ, dO, F, G, H, I, J, K, L, N int32
	var dP, af, ag, ah, ai, aj, ak, x, al, am, an, dQ, dR, aR, aS, dS int32
	var dT, dU, dV, dW, dX, ao, ap, aq, ar, as, at, bN, au, dY, dZ, d0 int32
	var av, d1, d2, d3, aw, aT, d4, d5, aU, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, O, P, Q, R, S, T, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, aV, er, es, aW, et, eu, aX, ev, ew, ax, aY, fJ int32
	var fK, fL, aZ, ex, ey, a0, ez, eA, a1, eB, eC, eD, ay int32
	var fM, fN int64
	_, _, _ = eJ, e0, fL
	bO = 0
	eE = m.G0
	b = eE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bP = m.G1
	fM = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fN
	if l3 == bO {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto I
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 13012
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 18628
	eH = m.G13
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, aA+88888, b+16)
	a = m.M
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto m
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eB {
		goto n
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eC
	if eC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
n:
	eD = m.G1
	Fn3477(m, eD+13005, 1273, eD+1979)
	a = m.M
	ay = 0
e:
	m.G0 = b + 128
	return ay
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ex {
		goto d
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ey
	if ey != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 13012
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 18628
	fJ = m.G13
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aY+88888, b+48)
	a = m.M
	goto c
an:
	ax = z + 2
	goto a
ao:
	ax = z + 3
	goto a
ap:
	ax = l2 + a9
	goto a
f:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aq
	}
	aR = bc
	aS = 1276
o:
	dS = 0
	dT = dS
	dU = aR
	dV = aS
	dW = dS
ar:
	dX = 0
	ao = dX
	ap = dT
	aq = dX
	ar = dU
	as = dV
	at = dW
g:
	bN = 0
	au = bN
	dY = ao
	dZ = ap
	d0 = aq
	av = bN
	d1 = ar
	d2 = as
	d3 = at
	aw = bN
as:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aT == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aU == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	if aw == 0 {
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	if au == 0 {
		goto s
	}
	ea = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ea {
		goto s
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eb
	if eb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
s:
	if av == 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ec {
		goto t
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ed
	if ed != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	ee = m.G1
	Fn3477(m, ee+13005, d2, ee+1979)
	a = m.M
	O = 0
	P = dY
	Q = dZ
	R = d0
	S = d1
	T = d3
L:
	if l == 0 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto u
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if S == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eh {
		goto v
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ei
	if ei != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if T == 0 {
		goto w
	}
	ej = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ej {
		goto w
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ek
	if ek != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if Q == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < el {
		goto x
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = em
	if em != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		goto y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eo
	if eo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if P == 0 {
		goto z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ep {
		goto z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	if eq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == 0 {
		goto A
	}
	er = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < er {
		goto A
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = es
	if es != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW == 0 {
		goto B
	}
	et = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < et {
		goto B
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eu
	if eu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX == 0 {
		ay = O
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ev {
		ay = O
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ew
	if ew != 0 {
		ay = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ay = O
	goto e
M:
	bZ = 3
	b0 = l2 & bZ
	if b0 == bZ {
		bb = l2
		goto at
	}
	a8 = b + 104 + l2<<2
	a9 = 0
au:
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eM == 0 {
		goto ap
	}
	ba = a9 + 1
	if b0^ba != 3 {
		a8 = a8 + 4
		a9 = ba
		goto au
	}
	bb = l2 + ba
at:
	if uint32(l2) < 3 {
		goto f
	}
	y = b + 104 + bb<<2
	z = bb
av:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if eN == 0 {
		ax = z
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if eO != 0 {
		goto aw
	}
	ax = z + 1
	goto a
ak:
	eK = m.G1
	bY = 0
	eL = Fn3620(m, l3, bQ, b+80, b+104, l2, az, eK+13012, bY)
	a = m.M
	if eL < bY {
		goto c
	}
	goto M
I:
	if l2 != 3 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	goto f
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	eF = m.G1
	bU = 0
	eG = Fn3620(m, l3, bQ, b+80, b+104, l2, az, eF+13012, bU)
	a = m.M
	if eG < bU {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto M
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto J
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bR + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	goto K
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if eP == 0 {
		goto an
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if eQ == 0 {
		goto ao
	}
	b1 = z + 4
	if b1 != 3 {
		y = y + 16
		z = b1
		goto av
	}
	goto f
aq:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	b3 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[82])))
	bd = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[83])))
	eT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eS, bd, eT)
	a = m.M
	if U == b2 {
		goto aD
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	f = U
aF:
	eX = m.G5
	if f != eX {
		goto aG
	}
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b7 + 13808
	eY = m.G4
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, b7+89139, b)
	a = m.M
N:
	aR = 0
	aS = 1277
	goto o
aD:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto O
	}
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, b5, eV)
	a = m.M
	if eW != 0 {
		goto aH
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	aR = b6
	aS = 1277
	goto o
O:
	be = Fn3501(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	if be == 0 {
		goto N
	}
	f = be
	goto aF
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aG:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e1 = m.G9
	e2 = m.G1
	if b8 == e1 {
		goto aI
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[84])))
	e3 = m.G22
	if b8 != e3 {
		goto aJ
	}
aI:
	ca = m.Env.PyDict_Size(m, f)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if cb <= 1073741823 {
		goto aK
	}
	bh = ca
	bi = 1
	V = f
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	if V == 0 {
		goto N
	}
	ci = bh
	cj = bi
	q = V
aL:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	c = W
	d = W
	e = W
C:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	e7 = Fn3722(m, q, ci, b+124, b+116, b+120, cj)
	a = m.M
	switch e7 + 1 {
	case 0:
		af = X
		ag = X
		ah = c
		ai = X
		aj = d
		ak = 1277
		x = q
		al = W
		am = e
		an = X
		goto h
	case 1:
		goto aM
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d == 0 {
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto D
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e == co {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto E
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aD = 0
	j = Fn3680(m, B, aD, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	if j == aD {
		aQ = c
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e8 = m.G20
	if cr == e8 {
		goto aN
	}
	e9 = m.G21
	if cr != e9 {
		goto aO
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		aG = cs
		Y = cs
		goto F
	}
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	cv = 0
	aE = cv
	bk = cu
	aF = cv
aP:
	if 1073741823 < bk {
		aG = aE
		Y = aF
		goto F
	}
	cx = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		aG = aE
		Y = aF
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = aE
	Y = aF
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	n = c
	u = aG
aQ:
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Y != 0 {
		goto aR
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fd = m.G20
	cy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fc != fd {
		goto aS
	}
	if cy <= u {
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(fe+u<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cz < 1073741824 {
		bn = bl
		cB = cz
		goto R
	}
	aH = bl
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = aH
	cF = u + 1
aT:
	if n == 0 {
		goto G
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	fi = m.Env.PyDict_SetItem(m, l, aI, A)
	a = m.M
	if bp <= fi {
		n = aI
		u = cF
		goto aQ
	}
	cI = 0
	F = bp
	G = aI
	H = A
	I = 1279
	J = q
	K = cI
	L = B
	N = cI
b:
	dP = 0
	af = dP
	ag = F
	ah = G
	ai = dP
	aj = H
	ak = I
	x = J
	al = K
	am = L
	an = N
h:
	dQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	au = af
	dY = ag
	dZ = ah
	d0 = al
	av = ai
	d1 = aj
	d2 = ak
	d3 = am
	aw = an
	goto as
U:
	ci = 0
	cj = cd
	q = t
	goto aL
aJ:
	if b9 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	cd = 0
	t = m.Env.PyObject_VectorcallMethod(m, b9, b+80, int32(-2147483647), cd)
	a = m.M
	if t != 0 {
		goto aV
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce
	aR = ce
	aS = 1277
	goto o
aK:
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + cc
	bh = ca
	bi = cc
	V = f
	goto P
k:
	bh = aB
	bi = 0
	V = aC
	goto P
aU:
	e6 = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aB = 0
	aC = e6
	goto k
aV:
	cf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e4 = m.G21
	if cf == e4 {
		goto U
	}
	e5 = m.G20
	if cf == e5 {
		goto U
	}
	bf = m.Env.PyObject_GetIter(m, t)
	a = m.M
	bg = 0
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cg {
		aB = bg
		aC = bf
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	if ch != 0 {
		aB = bg
		aC = bf
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aB = bg
	aC = bf
	goto k
i:
	dO = 0
	F = dO
	G = aQ
	H = A
	I = 1278
	J = q
	K = dO
	L = B
	N = aD
	goto b
aM:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fj = m.G20
	if bq == fj {
		goto aW
	}
	fk = m.G21
	if bq != fk {
		goto aX
	}
aW:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cL + 1
aY:
	cM = h + 12
	cN = h + 16
	fl = m.G20
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq == fl {
		goto aZ
	}
	cP = 1
	if cP <= cO {
		goto a0
	}
a1:
	dD = fm
	dE = 0
	dF = h
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	w = dE
	aO = dF
a3:
	dG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dG {
		goto W
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH
	if dH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	fD = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+64))
	if fE != 0 {
		goto a4
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fG
	fH = m.G13
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	ae = Fn3502(m, fI, b+84, -2147483647, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	aP = 1288
	if ae == ad {
		ao = ad
		ap = c
		aq = w
		ar = d
		as = aP
		at = e
		goto g
	}
	E = 0
	Fn3531(m, ae, E, E, E)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dI {
		ao = E
		ap = c
		aq = w
		ar = d
		as = aP
		at = e
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dJ
	if dJ != 0 {
		ao = E
		ap = c
		aq = w
		ar = d
		as = aP
		at = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ao = E
	ap = c
	aq = w
	ar = d
	as = aP
	at = e
	goto g
aO:
	bj = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	if bj == 0 {
		aQ = c
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fa)+112))
	if cw == 0 {
		aQ = c
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = -1
	bk = fb
	aF = cw
	goto aP
j:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		c = n
		d = A
		e = B
		goto C
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		c = n
		d = A
		e = B
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = n
	d = A
	e = B
	goto C
aR:
	bo = m.T0[Y].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	if bo != 0 {
		aI = bo
		cF = u
		goto aT
	}
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto j
	}
	ff = m.G37
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = Fn3521(m, cC, fg)
	a = m.M
	if fh == 0 {
		aQ = n
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cB + 1
	aH = bn
	goto S
aS:
	if cy <= u {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r+u<<2+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cA {
		aH = bm
		goto S
	}
	bn = bm
	cB = cA
	goto R
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	F = dA
	G = c
	H = d
	I = dB
	J = o
	K = dC
	L = e
	N = c3
	goto b
Y:
	dD = 0
	dE = C
	dF = o
	goto a2
Z:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == bM {
		goto aa
	}
	fA = m.G37
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn3521(m, dz, fB)
	a = m.M
	if fC != 0 {
		goto a5
	}
	F = bM
	G = c
	H = d
	I = 1281
	J = bK
	K = bL
	L = e
	N = 0
	goto b
ab:
	c3 = 0
	c4 = 1282
	c5 = m.Env.PyDict_Contains(m, l, Z)
	a = m.M
	if c3 <= c5 {
		goto a6
	}
	dA = 0
	dB = c4
	dC = Z
	goto X
H:
	cW = 1
	Z = bx
	cX = 0
	cY = cN
	o = h
	cZ = by
	c0 = cM
	c1 = h + 8
	c2 = h + 4
	goto ab
ac:
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = cU + cV
	bx = bw
	by = cV
	goto H
aZ:
	cS = 1
	if cO < cS {
		goto a1
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cM)))
	bv = *(*int32)(unsafe.Add(a, uint32(fo)))
	cT = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cT {
		bx = bv
		by = cS
		goto H
	}
	cU = cT
	bw = bv
	goto ac
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(cN)))
	cR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cR < 1073741824 {
		cU = cR
		bw = bu
		goto ac
	}
	bx = bu
	by = cP
	goto H
aX:
	k = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if k == 0 {
		dT = c
		dU = d
		dV = 1281
		dW = e
		goto ar
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(fn)+112))
	if br == 0 {
		bs = 0
		F = bs
		G = c
		H = d
		I = 1281
		J = k
		K = bs
		L = e
		N = bs
		goto b
	}
	bt = 0
	cQ = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cQ == bt {
		bK = k
		bL = bt
		goto Z
	}
	cW = -1
	Z = cQ
	cX = br
	cY = k + 16
	o = k
	cZ = bt
	c0 = k + 12
	c1 = k + 8
	c2 = k + 4
	goto ab
a6:
	if c5 != 1 {
		goto a7
	}
	g = Z
a8:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	fs = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[86])))
	dg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dg {
		p = bE
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dg + 1
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[86])))
	p = fu
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aJ = 1284
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[87])))
	i = Fn3481(m, fw)
	a = m.M
	if i != 0 {
		goto ba
	}
	dh = aJ
	di = 0
bb:
	af = 0
	ag = p
	ah = c
	ai = bD
	aj = d
	ak = dh
	x = o
	al = g
	am = e
	an = di
	goto h
l:
	dA = aM
	dB = aN
	dC = aL
	goto X
a7:
	v = cW
	C = Z
bc:
	if cZ == 0 {
		goto bd
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c2)))
	fq = m.G20
	c6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fp != fq {
		goto be
	}
	if c6 <= v {
		goto Y
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c0)))
	bz = *(*int32)(unsafe.Add(a, uint32(fr+v<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if c7 < 1073741824 {
		bB = bz
		c9 = c7
		goto ad
	}
	bC = bz
ae:
	db = v + 1
	aa = bC
bf:
	dc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dc {
		goto af
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dd
	if dd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	de = 0
	df = m.Env.PyDict_Contains(m, l, aa)
	a = m.M
	if df < de {
		aL = aa
		aM = de
		aN = c4
		goto l
	}
	if df != 1 {
		v = db
		C = aa
		goto bc
	}
	g = aa
	goto a8
bd:
	da = m.T0[cX].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if da != 0 {
		db = v
		aa = da
		goto bf
	}
	bK = o
	bL = C
	goto Z
ad:
	*(*int32)(unsafe.Add(a, uint32(bB))) = c9 + 1
	bC = bB
	goto ae
be:
	if c6 <= v {
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(cY+v<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c8 {
		bC = bA
		goto ae
	}
	bB = bA
	c9 = c8
	goto ad
bg:
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s != 0 {
		goto bh
	}
	af = bF
	ag = p
	ah = c
	ai = bD
	aj = d
	ak = aJ
	x = o
	al = g
	am = e
	an = i
	goto h
ba:
	bF = Fn3734(m, l, g)
	a = m.M
	if bF != 0 {
		goto bg
	}
	dh = 1285
	di = i
	goto bb
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dj + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	ab = m.Env.PyUnicode_Format(m, p, s)
	a = m.M
	if ab == 0 {
		af = 0
		ag = p
		ah = c
		ai = s
		aj = d
		ak = aJ
		x = o
		al = g
		am = e
		an = i
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	fx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fy = m.G28
	if fx == fy {
		goto bj
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dq = -2147483647
	bH = fz
	dr = b + 84
	ac = i
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ds = 0
	D = Fn3502(m, ac, dr, dq, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	Fn3459(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dv {
		goto ai
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dw
	if dw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	if D != 0 {
		goto bl
	}
	F = p
	G = c
	H = d
	I = aJ
	J = o
	K = g
	L = e
	N = 0
	goto b
bj:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm + 1
bm:
	dn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dn {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dn + 1
bn:
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	dq = 2
	bH = aK
	dr = b + 80
	ac = bG
	goto bk
bl:
	bI = 0
	Fn3531(m, D, bI, bI, bI)
	a = m.M
	bJ = 1284
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dx {
		aL = g
		aM = p
		aN = bJ
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dy
	if dy != 0 {
		aL = g
		aM = p
		aN = bJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aL = g
	aM = p
	aN = bJ
	goto l
aa:
	w = bL
	aO = bK
	goto a3
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a4:
	dK = 0
	dL = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		O = dL
		P = dK
		Q = c
		R = w
		S = d
		T = e
		goto L
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM + 1
	O = dN
	P = dK
	Q = c
	R = w
	S = d
	T = e
	goto L
}
func Fn3739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, dZ, b, bg, aL, aM, bh, aN, bi, d0, bj, d1, bk, d2, bl, d3 int32
	var bm, ac, d4, aO, d5, aP, bn, aQ, bo, d6, bp, d7, bq, ad, d8, d9 int32
	var ea, ae, eb, af, p, ec, ed, f, v, ee, aR, q, ef, br, I, bs int32
	var ag, bt, eg, J, A, K, bu, eh, ei, c, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ej, r, bH, ek, el, L, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, aS, em, en, N, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var s, aT, bY, B, bZ, C, b0, k, d, eo, b1, ep, b2, eq, er, e int32
	var es, et, eu, ev, b3, ew, b4, aU, b5, aV, aW, b6, b7, aX, b8, ex int32
	var O, b9, aY, aZ, ca, ey, cb, a0, D, ez, eA, eB, ah, a1, cc, a2 int32
	var cd, eC, ce, a3, cf, eD, cg, P, a4, eE, ai, ch, ci, eF, eG, aj int32
	var cj, ck, cl, cm, cn, co, E, ak, eH, a5, eI, Q, cp, cq, eJ, eK int32
	var eL, cr, R, F, al, cs, ct, cu, l, a6, eM, cv, cw, cx, a7, cy int32
	var S, cz, a8, cA, n, o, a9, cB, cC, eN, eO, T, cD, cE, cF, cG int32
	var cH, cI, am, cJ, cK, cL, cM, cN, cO, cP, G, an, ao, eP, eQ, ap int32
	var cQ, cR, cS, cT, cU, cV, aq, cW, ar, cX, cY, cZ, c0, c1, c2, as int32
	var c3, c4, c5, at, c6, c7, c8, au, c9, da, db, dc, i, eR, ba, eS int32
	var dd, eT, eU, eV, eW, H, eX, eY, U, V, de, df, bb, bc, dg, dh int32
	var t, w, av, aw, di, W, dj, dk, dl, dm, dn, do, ax, X, bd, dp int32
	var dq, g, h, dr, ay, eZ, az, aA, ds, dt, du, dv, Y, dw, dx, u int32
	var j, x, aB, dy, dz, aC, dA, dB, aD, dC, dD, dE, dF, dG, be, Z int32
	var aa, dH, dI, y, z, dJ, dK, aE, dL, dM, aF, dN, dO, aG, dP, dQ int32
	var dR, aH, e0, e1, e2, aI, dS, dT, aJ, dU, dV, aK, dW, dX, dY, ab int32
	var e3, e4 int64
	_, _, _, _ = ea, eG, eQ, e2
	bf = 0
	dZ = m.G0
	b = dZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bg = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	if l3 == bf {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto i
	}
	if aL == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 50673
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 18628
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ad+88888, b)
	a = m.M
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aJ == 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK == 0 {
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto k
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
k:
	dY = m.G1
	Fn3477(m, dY+50666, 1335, dY+1979)
	a = m.M
	ab = 0
g:
	m.G0 = b + 128
	return ab
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == 0 {
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dS {
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dT
	if dT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 50673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 18628
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aH+88888, b+32)
	a = m.M
	goto i
h:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[90])))
	f = Fn3474(m, ed, p, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	if f != 0 {
		goto aw
	}
	u = 0
	j = p
	x = 1338
b:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dz
	if dz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dB
	if dB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	dG = m.G1
	Fn3477(m, dG+50666, x, dG+1979)
	a = m.M
	be = 0
	if f == be {
		y = u
		z = be
		goto p
	}
	Z = u
	aa = be
Z:
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dH {
		y = Z
		z = aa
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dI
	if dI != 0 {
		y = Z
		z = aa
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = Z
	z = aa
p:
	if y == 0 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == 0 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF == 0 {
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto s
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		ab = z
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		ab = z
		goto g
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		ab = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = z
	goto g
V:
	if l2 != 2 {
		goto av
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bo + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	d6 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bp {
		goto az
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bp + 1
az:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	ae = bq
	goto h
W:
	d0 = m.G1
	bj = 0
	d1 = Fn3620(m, l3, l1+l2<<2, b+64, b+88, l2, aL, d0+50673, bj)
	a = m.M
	if d1 < bj {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bk != 0 {
		ac = bk
		goto aA
	}
	d2 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bl {
		goto aB
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bl + 1
aB:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	ac = bm
aA:
	if 1 < uint32(l2) {
		ae = ac
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if d4 == 0 {
		dR = l2
		goto Y
	}
	aO = l2 + 1
	if aO == 2 {
		ae = ac
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+88+aO<<2)))
	if d5 == 0 {
		dR = aO
		goto Y
	}
	ae = ac
	goto h
X:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	goto W
au:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	goto X
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aR = ee
aE:
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	if q == 0 {
		goto aF
	}
	ef = m.G5
	if q != ef {
		goto aG
	}
aF:
	br = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if br != 0 {
		aR = br
		goto aE
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	J = I
	A = I
	K = I
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ei, b+64, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto aa
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if c == 0 {
		goto aJ
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if K == bx {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	if J == bA {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if A == bD {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ej = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r == 0 {
		R = c
		goto ab
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bH + 1
aL:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[93])))
	L = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483646), r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto ac
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto ad
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if L == 0 {
		R = bK
		goto ab
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto ae
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aM:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, en, b+64, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto af
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	if N == bS {
		dc = aS
		goto ag
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto ah
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		Z = c
		aa = bV
		goto Z
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	Z = c
	aa = bX
	goto Z
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bs + 1
aN:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
aO:
	eg = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	J = q
	A = eg
	K = ag
	goto aH
a:
	dr = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dr)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(dr))) = eZ
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < du {
		goto x
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	if dv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	Y = 0
	if az == Y {
		u = Y
		j = g
		x = h
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dw {
		u = Y
		j = g
		x = h
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dx
	if dx != 0 {
		u = Y
		j = g
		x = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	u = Y
	j = g
	x = h
	goto b
y:
	eR = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[95])))
	eS = m.G5
	if ba == eS {
		goto aP
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	eU = m.G10
	if dd == eU {
		goto ai
	}
	if eT&268435456 == 0 {
		goto ai
	}
aP:
	eV = m.Env.PyNumber_Remainder(m, ba, af)
	a = m.M
	H = eV
aQ:
	if H != 0 {
		goto aR
	}
	g = i
	h = 1343
	goto a
ag:
	u = c
	j = dc
	x = 1347
	goto b
ab:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	if R == al {
		goto z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cs {
		goto z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ct
	if ct != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	cu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	l = *(*int32)(unsafe.Add(a, uint32(cu)))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	if l == a6 {
		goto aS
	}
	eM = m.G5
	if l != eM {
		goto aT
	}
aS:
	cv = 0
	if l == cv {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cA = 0
	n = cA
	o = cA
	a9 = cv
aU:
	Fn3478(m, F, b+112, b+116, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
aV:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, eO, b+64, int32(-2147483647), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto aj
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	if T == cF {
		goto aW
	}
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto ak
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = a9
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	if am == cJ {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if o == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto C
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao == 0 {
		goto al
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if eP == G {
		goto al
	}
	eQ = m.Env.PyException_SetTraceback(m, ao, G)
	a = m.M
al:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = ao
	if ap == 0 {
		goto E
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto E
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR
	if cR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	if an == 0 {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if G == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cU {
		goto G
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	u = c
	j = aq
	x = 1345
	goto b
aJ:
	s = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto aX
	}
	bY = 0
	k = bY
	d = bY
H:
	eo = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[96])))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b2 == 0 {
		goto aY
	}
	eq = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, f, b1)
	a = m.M
	e = eq
aZ:
	if e != 0 {
		goto a0
	}
	g = 0
	h = 1341
	goto a
aX:
	B = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ + 1
a1:
	C = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		k = 0
		d = B
		goto H
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		k = C
		d = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
	k = C
	d = B
	goto H
aY:
	er = m.Env.PyObject_GetAttr(m, f, b1)
	a = m.M
	e = er
	goto aZ
a0:
	if d == e {
		ai = 1
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+84))
	if -1 < et {
		goto J
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eu&64 == 0 {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ev)+84))
	if -1 < b3 {
		goto am
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ew&64 == 0 {
		goto am
	}
	b4 = 1
	if d == e {
		O = b4
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aU == 0 {
		goto a2
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if 1 <= b5 {
		goto a3
	}
	b9 = 0
a4:
	ai = b9
I:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto an
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	if s == 0 {
		goto ao
	}
	eF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if eF == k {
		goto ao
	}
	eG = m.Env.PyException_SetTraceback(m, s, k)
	a = m.M
ao:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = s
	if aj == 0 {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		goto K
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto L
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto M
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if ai != 0 {
		goto a5
	}
	g = E
	h = 1340
	goto a
J:
	eE = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ai = eE
	goto I
am:
	if b3&67108864 == 0 {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aY {
		goto a6
	}
	a4 = 0
ap:
	ai = a4
	goto I
c:
	b9 = O
	goto a4
a2:
	aX = d
a7:
	if aX == 0 {
		goto a8
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if b8 != e {
		aX = b8
		goto a7
	}
	O = b4
	goto c
a3:
	aV = aU + 16
	aW = b5 + -1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	b7 = base.B2i32(b6 == e)
	if b6 == e {
		O = b7
		goto c
	}
	if aW != 0 {
		aV = aV + 4
		aW = aW + -1
		goto a9
	}
	O = b7
	goto c
a8:
	ex = m.G18
	O = base.B2i32(e == ex)
	goto c
a6:
	aZ = e + 16
	ca = aY
ba:
	ey = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if d == ey {
		goto bb
	}
	cb = ca + -1
	if cb != 0 {
		aZ = aZ + 4
		ca = cb
		goto ba
	}
	a0 = 0
bc:
	D = *(*int32)(unsafe.Add(a, uint32(e+16+a0<<2)))
	ez = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+84))
	if -1 < eA {
		goto d
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if eB&64 == 0 {
		goto d
	}
	ah = 1
	if d == D {
		P = ah
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a1 == 0 {
		goto bd
	}
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if cc < 1 {
		goto d
	}
	a2 = a1 + 16
	cd = cc
be:
	eC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eC == D {
		P = ah
		goto e
	}
	ce = cd + -1
	if ce == 0 {
		goto d
	}
	a2 = a2 + 4
	cd = ce
	goto be
bb:
	a4 = 1
	goto ap
e:
	a4 = P
	goto ap
bf:
	P = 0
	goto e
d:
	cg = a0 + 1
	if cg != aY {
		a0 = cg
		goto bc
	}
	goto bf
bd:
	a3 = d
bg:
	if a3 == 0 {
		goto bh
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if cf != D {
		a3 = cf
		goto bg
	}
	P = ah
	goto e
bh:
	eD = m.G18
	if D == eD {
		P = ah
		goto e
	}
	goto d
a5:
	ak = m.G1
	Fn3477(m, ak+50666, 1340, ak+1979)
	a = m.M
	Fn3478(m, v, b+104, b+108, b+124)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[97])))
	eI = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a5, eI)
	a = m.M
	if Q == 0 {
		goto bi
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		i = Q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
	i = Q
	goto y
bi:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aq
	}
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cq, eK)
	a = m.M
	if eL != 0 {
		goto bj
	}
	g = E
	h = 1342
	goto a
aq:
	cr = Fn3501(m, a5)
	a = m.M
	if cr != 0 {
		i = cr
		goto y
	}
	g = E
	h = 1342
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
aT:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
bk:
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if S != 0 {
		goto bl
	}
	a8 = 0
ar:
	n = a8
	o = a7
	a9 = l
	goto aU
bl:
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		a8 = S
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cz + 1
	a8 = S
	goto ar
aW:
	cW = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a9
	if ar == 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
N:
	if o == 0 {
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto O
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Q:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c5
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at == c5 {
		goto R
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto R
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c7
	if c7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c8
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == c8 {
		goto S
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = db
	dc = db
	goto ag
ai:
	eW = m.Env.PyUnicode_Format(m, ba, af)
	a = m.M
	H = eW
	goto aQ
aR:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eY = m.G28
	if eX == eY {
		goto bm
	}
	t = 0
	w = i
	av = -2147483647
	aw = b + 68
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	di = 0
	W = Fn3502(m, w, aw, av, di)
	a = m.M
	if t == di {
		goto U
	}
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dj {
		goto U
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dk
	if dk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	ax = 1342
	X = 0
	if W == X {
		g = X
		h = ax
		goto a
	}
	bd = 0
	Fn3531(m, W, bd, bd, bd)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		g = X
		h = ax
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		g = X
		h = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	g = X
	h = ax
	goto a
bm:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
bn:
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = df + 1
bo:
	bb = 2
	bc = b + 64
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		t = V
		w = U
		av = bb
		aw = bc
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		t = V
		w = U
		av = bb
		aw = bc
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = V
	w = U
	av = bb
	aw = bc
	goto T
}
func Fn4910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, em, b, by, ak, bz, aR, bA, aS, bB, aT, bC, aU, en, eo, aV int32
	var bD, aW, bE, aX, bF, al, ep, eq, er, aY, es, et, bG, bH, aZ, a0 int32
	var eu, a1, a2, G, H, ev, ew, ex, ey, bI, I, bJ, o, J, bK, ez int32
	var eA, p, bL, bM, bN, bO, eB, eC, r, bP, a3, bQ, bR, bS, bT, bU int32
	var eD, eE, bV, s, bW, bX, bY, eF, a4, bZ, eG, eH, a5, eI, b0, eJ int32
	var b1, eK, eL, k, a6, b2, eM, eN, b3, b4, b5, am, b6, b7, b8, b9 int32
	var eO, ca, cb, eP, a7, an, ao, ap, cc, aq, d, N, a8, c, a9, z int32
	var ba, g, bb, h, bc, i, bd, eQ, eR, cd, eS, be, ce, bf, cf, bg int32
	var cg, bh, ch, ci, eT, eU, eV, bi, cj, ck, cl, cm, eW, cn, eX, co int32
	var eY, eZ, f, bj, l, cp, cq, cr, e0, e1, cs, ar, ct, e2, cu, e3 int32
	var e4, e5, bk, as, cv, cw, cx, cy, cz, cA, cB, e, cC, cD, e6, e7 int32
	var cE, cF, at, cG, e8, cH, bl, cI, cJ, O, e9, fa, fb, fc, bm, cK int32
	var cL, fd, fe, ff, au, cM, bn, cN, cO, cP, bo, P, Q, cQ, cR, n int32
	var cS, cT, fg, bp, t, R, cU, fh, fi, cV, cW, cX, cY, cZ, q, j int32
	var c0, c1, c2, c3, c4, c5, c6, c7, fj, fk, K, bq, c8, c9, da, fl int32
	var fm, fn, fo, fp, fq, fr, fs, db, dc, ft, L, A, dd, de, df, dg int32
	var dh, di, fu, fv, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, S int32
	var T, U, V, W, X, Y, br, du, dv, dw, bs, fw, dx, dy, fx, fy int32
	var fz, av, dz, bt, bu, bv, dA, dB, dC, dD, bw, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, dE, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, dF int32
	var dG, B, aG, C, D, aH, aI, aJ, E, F, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, u, v, w, x, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, y, aK, d7, d8, aL, d9, ea, aM int32
	var eb, ec, ai, aN, fA, fB, fC, aO, ed, ee, aP, ef, eg, aQ, eh, ei int32
	var ej, aj int32
	var fD, fE, fF, fG, ek, el int64
	var fH float64
	_, _, _, _, _ = er, fc, ff, fz, fC
	bx = 0
	em = m.G0
	b = em - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	by = m.G1
	fD = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fE
	if l3 == bx {
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto d
	}
	if ak == 0 {
		goto I
	}
	bz = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 6974
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 18628
	ep = m.G13
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, al+88888, b+48)
	a = m.M
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	ej = m.G1
	Fn4649(m, ej+6934, 655, ej+1526)
	a = m.M
	aj = 0
f:
	m.G0 = b + 144
	return aj
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO == 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ed {
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee
	if ee != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN + 6974
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN + 18628
	fA = m.G13
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, aN+88888, b+80)
	a = m.M
	goto d
ap:
	ai = H + 2
	goto a
aq:
	ai = H + 3
	goto a
ar:
	ai = l2 + a0
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ + 1
as:
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	J = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	p = m.Env.PyObject_VectorcallMethod(m, eA, b+112, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if p == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bN + 1
at:
	bO = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	r = m.Env.PyObject_VectorcallMethod(m, eC, b+112, int32(-2147483646), int32(0))
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto s
	}
	a3 = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		bR = a3
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ
au:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if r == 0 {
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bT + 1
av:
	bU = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bV = 0
	s = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483646), bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	if s != 0 {
		goto aw
	}
	bY = 0
	dS = 661
	dT = bV
	dU = bY
	dV = bY
ax:
	dW = m.G1
	Fn4649(m, dW+6934, dS, dW+1526)
	a = m.M
	u = dT
	v = 0
	w = dU
	x = dV
h:
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	if s == 0 {
		goto t
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto t
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d0
	if d0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto u
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto v
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if u == 0 {
		y = v
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d5 {
		y = v
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d6
	if d6 != 0 {
		y = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = v
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK == 0 {
		goto w
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		goto w
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aL == 0 {
		goto x
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d9 {
		goto x
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ea
	if ea != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aM == 0 {
		aj = y
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eb {
		aj = y
		goto f
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ec
	if ec != 0 {
		aj = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aj = y
	goto f
P:
	bG = 3
	bH = l2 & bG
	if bH == bG {
		a2 = l2
		goto ay
	}
	aZ = b + 128 + l2<<2
	a0 = 0
az:
	eu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eu == 0 {
		goto ar
	}
	a1 = a0 + 1
	if bH^a1 != 3 {
		aZ = aZ + 4
		a0 = a1
		goto az
	}
	a2 = l2 + a1
ay:
	if uint32(l2) < 3 {
		goto g
	}
	G = b + 128 + a2<<2
	H = a2
aA:
	ev = *(*int32)(unsafe.Add(a, uint32(G)))
	if ev == 0 {
		ai = H
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ew != 0 {
		goto aB
	}
	ai = H + 1
	goto a
am:
	aY = 0
	es = m.G1
	et = Fn4767(m, l3, bz, b+112, aY, b+128, l2, ak, es+6974, aY)
	a = m.M
	if et < aY {
		goto d
	}
	goto P
I:
	if l2 != 3 {
		goto ao
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bD + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	goto g
J:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = 0
	en = m.G1
	eo = Fn4767(m, l3, bz, b+112, aU, b+128, l2, ak, en+6974, aU)
	a = m.M
	if eo < aU {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto P
K:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bB + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	goto J
an:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	goto K
aB:
	ex = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if ex == 0 {
		goto ap
	}
	ey = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if ey == 0 {
		goto aq
	}
	bI = H + 4
	if bI != 3 {
		G = G + 16
		H = bI
		goto aA
	}
	goto g
j:
	if D == 0 {
		goto y
	}
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if E == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if F == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	dR = m.G1
	Fn4649(m, dR+6934, aG, dR+1526)
	a = m.M
	u = aH
	v = 0
	w = aI
	x = aJ
	goto h
Q:
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		B = aw
		aG = ay
		C = az
		D = aA
		aH = aB
		aI = aC
		aJ = aD
		E = aE
		F = aF
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		B = aw
		aG = ay
		C = az
		D = aA
		aH = aB
		aI = aC
		aJ = aD
		E = aE
		F = aF
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	B = aw
	aG = ay
	C = az
	D = aA
	aH = aB
	aI = aC
	aJ = aD
	E = aE
	F = aF
	goto j
k:
	dE = 663
	if aa == 0 {
		B = Z
		aG = dE
		C = ab
		D = ac
		aH = ad
		aI = ae
		aJ = af
		E = ag
		F = ah
		goto j
	}
	aw = Z
	ax = aa
	ay = dE
	az = ab
	aA = ac
	aB = ad
	aC = ae
	aD = af
	aE = ag
	aF = ah
	goto Q
R:
	bw = 0
	Z = dA
	aa = a5
	ab = dB
	ac = dC
	ad = bw
	ae = bw
	af = bw
	ag = 0
	ah = dD
	goto k
D:
	Z = 0
	aa = c
	ab = bt
	ac = d
	ad = g
	ae = h
	af = i
	ag = bu
	ah = bv
	goto k
l:
	dz = 0
	Z = e
	aa = c
	ab = dz
	ac = d
	ad = g
	ae = h
	af = i
	ag = av
	ah = dz
	goto k
S:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto T
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	bs = 0
	fw = Fn4776(m)
	a = m.M
	if fw == bs {
		goto aI
	}
	bt = t
	bu = bs
	bv = 0
	goto D
b:
	br = 0
	aw = S
	ax = T
	ay = U
	az = br
	aA = V
	aB = W
	aC = X
	aD = Y
	aE = br
	aF = br
	goto Q
U:
	S = ds
	T = A
	U = dt
	V = d
	W = j
	X = q
	Y = c
	goto b
E:
	u = j
	v = dk
	w = q
	x = c
	goto h
M:
	dr = m.G1
	Fn4649(m, dr+6934, 660, dr+1526)
	a = m.M
	y = 0
	goto i
aw:
	eF = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[103])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bZ {
		a5 = a4
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bZ + 1
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[103])))
	a5 = eH
aJ:
	eI = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[104])))
	eJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b1 == 0 {
		goto aK
	}
	eK = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, J, b0)
	a = m.M
	k = eK
aL:
	if k != 0 {
		goto aM
	}
	a6 = 0
	b7 = a6
	b8 = a6
	b9 = a6
aN:
	dA = b7
	dB = b8
	dC = 0
	dD = b9
	goto R
aK:
	eL = m.Env.PyObject_GetAttr(m, J, b0)
	a = m.M
	k = eL
	goto aL
m:
	a8 = 0
	a9 = a5
	ba = aq
	bb = a8
	bc = a8
	bd = a8
	c = a9
	z = ba
	g = bb
	h = bc
	i = bd
aO:
	if N != 0 {
		goto aP
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G20
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eQ != eR {
		goto aQ
	}
	if cd <= z {
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eS+z<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(be)))
	if ce < 1073741824 {
		bg = be
		cg = ce
		goto V
	}
	bh = be
W:
	e = bh
	cC = z + 1
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e6 = m.G21
	if cD == e6 {
		goto aS
	}
	e7 = m.G20
	if cD != e7 {
		goto aT
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cE != 2 {
		O = cE
		goto X
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cG {
		cH = cF
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cG + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cH = e8
aU:
	bl = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cI <= 1073741823 {
		cO = cI
		cP = at
		bo = bl
		goto Y
	}
	P = at
	Q = bl
Z:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		q = P
		j = Q
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR == 0 {
		cX = e
		cY = P
		cZ = Q
		goto aa
	}
	q = P
	j = Q
o:
	if h == 0 {
		goto F
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto G
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
aV:
	if i == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = m.G26
	fk = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[105])))
	if c7 != fj {
		goto aW
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq&1 == 0 {
		goto aX
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		A = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c8 + 1
	A = K
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ac
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	df = 0
	dg = Fn4775(m, q, r)
	a = m.M
	if df <= dg {
		goto aY
	}
	ds = df
	dt = 664
	goto U
ad:
	if 1073741823 < a7 {
		aq = an
		d = ao
		N = ap
		goto m
	}
	cc = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		aq = an
		d = ao
		N = ap
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aq = an
	d = ao
	N = ap
	goto m
aZ:
	eO = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eO)+112))
	if ca != 0 {
		goto a0
	}
	cb = 0
	dA = k
	dB = cb
	dC = am
	dD = cb
	goto R
aM:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eM = m.G20
	if b2 == eM {
		goto a1
	}
	eN = m.G21
	if b2 != eN {
		goto a2
	}
a1:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3 <= 1073741823 {
		goto a3
	}
	aq = 0
	d = k
	N = 0
	goto m
a2:
	am = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if am != 0 {
		goto aZ
	}
	b6 = 0
	b7 = k
	b8 = b6
	b9 = b6
	goto aN
a3:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	b5 = 0
	a7 = b4
	an = b5
	ao = k
	ap = b5
	goto ad
a0:
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = eP
	an = -1
	ao = am
	ap = ca
	goto ad
a4:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
a5:
	di = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	dj = 0
	dk = m.Env.PyObject_VectorcallMethod(m, fv, b+112, int32(-2147483646), dj)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto ae
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if dk != 0 {
		goto a6
	}
	ds = dj
	dt = 665
	goto U
n:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto ag
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	eW = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[104])))
	eX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if co == 0 {
		goto a7
	}
	eY = m.T0[co].(func(*base.Module, int32, int32) int32)(m, J, cn)
	a = m.M
	f = eY
a8:
	if f != 0 {
		goto a9
	}
	dS = 666
	dT = g
	dU = h
	dV = i
	goto ax
aP:
	ch = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ch != 0 {
		e = ch
		cC = z
		goto aR
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto n
	}
	eT = m.G37
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = Fn4684(m, ci, eU)
	a = m.M
	if eV != 0 {
		goto ba
	}
	bi = 0
	bt = bi
	bu = bi
	bv = bi
	goto D
V:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cg + 1
	bh = bg
	goto W
aQ:
	if cd <= z {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+16+z<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cf {
		bh = bf
		goto W
	}
	bg = bf
	cg = cf
	goto V
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
a7:
	eZ = m.Env.PyObject_GetAttr(m, J, cn)
	a = m.M
	f = eZ
	goto a8
a9:
	bj = 666
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		cp = 0
		S = cp
		T = f
		U = bj
		V = cp
		W = g
		X = h
		Y = i
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cr + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e1 = m.G20
	if e0 != e1 {
		goto bd
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cs <= ar {
		goto ah
	}
	if ar <= cs>>1 {
		goto ah
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ct + 1
be:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(e2+ar<<2))) = l
p:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto aj
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		u = g
		v = o
		w = h
		x = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cB + 1
	u = g
	v = o
	w = h
	x = i
	goto h
bd:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	bk = 0
	as = m.Env.PyObject_VectorcallMethod(m, e5, b+112, int32(-2147483646), bk)
	a = m.M
	if as == bk {
		S = bk
		T = f
		U = bj
		V = l
		W = g
		X = h
		Y = i
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto p
ah:
	cu = 0
	e3 = m.Env.PyList_Append(m, f, l)
	a = m.M
	if e3 < cu {
		S = cu
		T = f
		U = bj
		V = l
		W = g
		X = h
		Y = i
		goto b
	}
	goto p
aa:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	q = cY
	j = cZ
	goto o
aT:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto bf
	}
	av = 0
	goto l
Y:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cO + 1
	P = cP
	Q = bo
	goto Z
bg:
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cM + 1
bh:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= cN {
		P = au
		Q = bn
		goto Z
	}
	cO = cN
	cP = au
	bo = bn
	goto Y
X:
	if O < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	e9 = m.G1
	fa = m.G38
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+88972, b)
	a = m.M
	av = 0
	goto l
aS:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ == 2 {
		goto bg
	}
	O = cJ
	goto X
bi:
	bm = 0
	if O < bm {
		av = bm
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	cK = m.G1
	if O == 1 {
		goto bj
	}
	cL = 18628
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK + cL
	fd = m.G38
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, cK+37992, b+16)
	a = m.M
	av = bm
	goto l
bj:
	cL = 89434
	goto bk
bf:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto ak
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	fg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	t = m.T0[bp].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if t == 0 {
		du = 0
		goto S
	}
	R = m.T0[bp].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if R == 0 {
		du = 1
		goto S
	}
	cU = 0
	fh = m.T0[bp].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fi = Fn4773(m, fh, 2)
	a = m.M
	if fi < cU {
		Z = cU
		aa = c
		ab = t
		ac = d
		ad = g
		ae = h
		af = i
		ag = R
		ah = n
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		q = t
		j = R
		goto o
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		q = t
		j = R
		goto o
	}
	cX = n
	cY = t
	cZ = R
	goto aa
c:
	if L != 0 {
		A = L
		goto ab
	}
	S = 0
	T = c
	U = 663
	V = d
	W = j
	X = q
	Y = c
	goto b
bl:
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c9 != 0 {
		goto bm
	}
	dc = db
bn:
	ft = m.Env.PyLong_FromLong(m, dc+1)
	a = m.M
	L = ft
	goto c
aW:
	fq = m.G27
	if c7 != fq {
		goto bo
	}
	fH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fr = m.Env.PyFloat_FromDouble(m, base.F64_add(fH, float64(1)))
	a = m.M
	L = fr
	goto c
aX:
	c9 = bq & 2
	da = int32(uint32(bq) >> 3)
	if da == 1 {
		goto bl
	}
	if da != 2 {
		goto bp
	}
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ek = fF<<30 | fG
	if c9 != 0 {
		goto bq
	}
	el = ek
br:
	fl = m.Env.PyLong_FromLongLong(m, el+1)
	a = m.M
	L = fl
	goto c
bp:
	fm = m.G26
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+48))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	L = fp
	goto c
bq:
	el = 0 - ek
	goto br
bo:
	fs = m.Env.PyNumber_Add(m, c, K)
	a = m.M
	L = fs
	goto c
bm:
	dc = 0 - db
	goto bn
aY:
	if dg == 0 {
		a9 = A
		ba = cC
		bb = j
		bc = q
		bd = c
		c = a9
		z = ba
		g = bb
		h = bc
		i = bd
		goto aO
	}
	goto a4
a6:
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto E
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto E
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = du
	dx = m.G1
	if t != 0 {
		goto bs
	}
	dy = 18628
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dx + dy
	fx = m.G38
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, dx+37992, b+32)
	a = m.M
	bt = t
	bu = bs
	bv = 0
	goto D
bs:
	dy = 89434
	goto bt
}
func Fn6013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bN, er, b, c, es, et, bO, eu, ev, ew, bk, bP, ex, ey, bQ, ez int32
	var eA, eB, f, eC, W, eD, eE, bl, eF, eG, eH, bR, l, eI, eJ, eK int32
	var eL, eM, bm, bS, bT, bU, eN, X, bV, bW, K, bX, eO, eP, eQ, eR int32
	var eS, Y, bY, bZ, b0, b1, b2, b3, bn, b4, b5, aK, b6, b7, b8, eT int32
	var bo, eU, Z, b9, ca, eV, eW, eX, cb, n, eY, eZ, bp, bq, cc, cd int32
	var ce, cf, L, cg, C, ch, e0, e1, D, ci, aa, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, ab, e2, cs, e3, ct, e4, e5, g, e6, cu, e7, cv int32
	var br, e8, e9, bs, cw, fa, fb, fc, fd, cx, cy, N, cz, cA, cB, fe int32
	var ff, cC, aL, cD, cE, cF, fg, bt, fh, ac, cG, cH, fi, fj, fk, cI int32
	var fl, fm, i, fn, cJ, bu, fo, cK, fp, fq, o, fr, cL, bv, fs, cM int32
	var ft, fu, q, fv, cN, bw, fw, cO, fx, fy, E, fz, fA, bx, by, cP int32
	var cQ, cR, cS, cT, cU, O, aM, fB, F, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, ad, c7, c8, c9, da, db, e, fC, dc, bz, fD int32
	var dd, fE, fF, h, ae, fG, de, bA, fH, df, fI, fJ, j, aN, aO, fK int32
	var dg, bB, fL, dh, fM, fN, k, bC, fO, di, bD, fP, dj, fQ, fR, p int32
	var dk, fS, dl, bE, fT, dm, fU, fV, r, fW, fX, bF, bG, dn, do, dp int32
	var dq, dr, s, G, ds, fY, H, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, af, dL, fZ, t, f0, f1, bH int32
	var bI, dM, dN, dO, dP, ag, bJ, dQ, dR, f2, f3, f4, ah, dS, dT, dU int32
	var dV, dW, dX, bK, dY, dZ, d0, d1, f5, d2, d3, d4, f6, d5, d6, ai int32
	var aj, ak, al, aP, aQ, aR, aS, aT, aU, aV, aW, bL, d7, d8, am, an int32
	var ao, ap, aq, ar, as, at, u, v, w, x, y, z, A, B, d9, ea int32
	var au, av, aw, ax, ay, az, aA, aX, aY, aZ, a0, a1, a2, a3, bM, eb int32
	var ec, P, Q, R, S, T, U, V, a4, a5, a6, a7, a8, a9, ba, ed int32
	var ee, aB, aC, aD, I, J, aE, ef, eg, eh, ei, bb, bc, bd, be, ej int32
	var ek, aF, aG, aH, bf, bg, bh, el, em, aI, aJ, bi, bj, en, eo, d int32
	var f7, ep, f8, eq int32
	bN = 0
	er = m.G0
	b = er - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bN
	es = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch es {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
		eq = bN
	}
al:
	m.G0 = b + 32
	return eq
o:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eq = f8
	goto al
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5886(m, l0)
	a = m.M
	goto o
a:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if f7 == 0 {
		goto b
	}
	ep = m.G1
	Fn6017(m)
	a = m.M
	Fn5875(m, ep+79869, d, ep+1686)
	a = m.M
	goto b
v:
	en = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < en {
		d = bi
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eo
	if eo != 0 {
		d = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	d = bi
	goto a
f:
	if aJ == 0 {
		d = aI
		goto a
	}
	bi = aI
	bj = aJ
	goto v
w:
	el = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < el {
		aI = bf
		aJ = bg
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = em
	if em != 0 {
		aI = bf
		aJ = bg
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aI = bf
	aJ = bg
	goto f
g:
	if aH == 0 {
		aI = aF
		aJ = aG
		goto f
	}
	bf = aF
	bg = aG
	bh = aH
	goto w
x:
	ej = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ej {
		aF = bb
		aG = bc
		aH = be
		goto g
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ek
	if ek != 0 {
		aF = bb
		aG = bc
		aH = be
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aF = bb
	aG = bc
	aH = be
	goto g
h:
	if I == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if J == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if aD == 0 {
		aF = aB
		aG = aC
		aH = aE
		goto g
	}
	bb = aB
	bc = aC
	bd = aD
	be = aE
	goto x
y:
	ed = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ed {
		aB = a4
		aC = a5
		aD = a7
		I = a8
		J = a9
		aE = ba
		goto h
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ee
	if ee != 0 {
		aB = a4
		aC = a5
		aD = a7
		I = a8
		J = a9
		aE = ba
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aB = a4
	aC = a5
	aD = a7
	I = a8
	J = a9
	aE = ba
	goto h
d:
	if R == 0 {
		aB = P
		aC = Q
		aD = S
		I = T
		J = U
		aE = V
		goto h
	}
	a4 = P
	a5 = Q
	a6 = R
	a7 = S
	a8 = T
	a9 = U
	ba = V
	goto y
z:
	bM = 0
	eb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eb {
		P = aY
		Q = bM
		R = aZ
		S = a0
		T = a1
		U = a2
		V = a3
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ec
	if ec != 0 {
		P = aY
		Q = bM
		R = aZ
		S = a0
		T = a1
		U = a2
		V = a3
		goto d
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	P = aY
	Q = bM
	R = aZ
	S = a0
	T = a1
	U = a2
	V = a3
	goto d
i:
	if au != 0 {
		aX = au
		aY = av
		aZ = aw
		a0 = ax
		a1 = ay
		a2 = az
		a3 = aA
		goto z
	}
	P = av
	Q = 0
	R = aw
	S = ax
	T = ay
	U = az
	V = aA
	goto d
c:
	d9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d9 {
		au = u
		av = v
		aw = x
		ax = y
		ay = z
		az = A
		aA = B
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ea
	if ea != 0 {
		au = u
		av = v
		aw = x
		ax = y
		ay = z
		az = A
		aA = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	au = u
	av = v
	aw = x
	ax = y
	ay = z
	az = A
	aA = B
	goto i
j:
	if ao == 0 {
		au = am
		av = an
		aw = ap
		ax = aq
		ay = ar
		az = as
		aA = at
		goto i
	}
	u = am
	v = an
	w = ao
	x = ap
	y = aq
	z = ar
	A = as
	B = at
	goto c
A:
	bL = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d7 {
		am = bL
		an = aQ
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		at = aW
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d8
	if d8 != 0 {
		am = bL
		an = aQ
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		at = aW
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	am = bL
	an = aQ
	ao = aR
	ap = aS
	aq = aT
	ar = aU
	as = aV
	at = aW
	goto j
e:
	al = 0
	aP = ai
	aQ = aj
	aR = ak
	aS = al
	aT = al
	aU = al
	aV = al
	aW = al
	goto A
B:
	ai = d5
	aj = d6
	ak = 0
	goto e
k:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		goto b
	}
	f6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f6))) = d4 + 1
	goto b
am:
	d2 = 69
	if s == 0 {
		goto an
	}
	aP = s
	aQ = d2
	aR = h
	aS = G
	aT = p
	aU = j
	aV = k
	aW = r
	goto A
ao:
	Fn5896(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto o
l:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		goto b
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = d1 + 1
	goto b
r:
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eZ = m.G28
	if eY == eZ {
		goto ap
	}
	L = n
	cg = -2147483648
	C = 0
	ch = b + 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0
	e1 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[109])))
	if D == 0 {
		cq = L
		cr = C
		goto ar
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ci {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ci + 1
as:
	aa = m.Env.PyObject_Vectorcall(m, L, ch, cg, D)
	a = m.M
	if C == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	cl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if aa != 0 {
		goto at
	}
	cp = 0
	cq = cp
	cr = cp
ar:
	ab = 0
	am = cq
	an = 66
	ao = cr
	ap = ab
	aq = ab
	ar = ab
	as = ab
	at = ab
	goto j
ak:
	if l2 != 0 {
		goto l
	}
	d = 79
	goto a
au:
	b8 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[110])))
	bo = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[111])))
	eU = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eT, bo, eU)
	a = m.M
	if Z == 0 {
		goto av
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		n = Z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9 + 1
	n = Z
	goto r
aj:
	if l2 != 0 {
		goto k
	}
	d = 63
	goto a
ai:
	et = m.G5
	if l2 == et {
		goto aw
	}
	bO = 61
	if l2 == 0 {
		d = bO
		goto a
	}
	eu = m.G1
	ev = m.G13
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	m.Env.PyErr_SetString(m, ew, eu+48817)
	a = m.M
	d = bO
	goto a
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ex = m.G9
	ey = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[108])))
	if bP == ex {
		goto ax
	}
	ez = m.G22
	if bP != ez {
		goto ay
	}
ax:
	eA = Fn6015(m, bk, bQ)
	a = m.M
	f = eA
az:
	if f != 0 {
		goto aA
	}
	d = 62
	goto a
ay:
	eB = m.Env.PyObject_GetItem(m, bk, bQ)
	a = m.M
	f = eB
	goto az
aA:
	eC = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[112])))
	eD = m.G5
	if W != eD {
		goto aB
	}
	eE = m.G5
	if f != eE {
		goto m
	}
	X = 0
n:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if X == 0 {
		goto au
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bX + 1
aC:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eP
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Y = m.Env.PyObject_VectorcallMethod(m, eS, b, int32(-2147483644), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	b0 = 63
	if Y == 0 {
		d = b0
		goto a
	}
	b1 = Fn6016(m, l0, Y, b+28)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		goto G
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	if b1 == 1 {
		goto aD
	}
	if b1 != 0 {
		d = b0
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto k
aE:
	eN = m.Env.PyUnicode_Equal(m, f, W)
	a = m.M
	X = base.B2i32(eN == 0)
	goto n
m:
	bR = 62
	l = m.Env.PyObject_RichCompare(m, f, W, int32(3))
	a = m.M
	if l == 0 {
		d5 = f
		d6 = bR
		goto B
	}
	eI = m.G11
	if l == eI {
		goto H
	}
	eJ = m.G12
	if l == eJ {
		goto H
	}
	eK = m.G5
	if l != eK {
		goto aF
	}
H:
	eL = m.G11
	bm = base.B2i32(l == eL)
aG:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bU = 0
	if bU <= bm {
		X = bm
		goto n
	}
	ai = f
	aj = bR
	ak = bU
	goto e
aB:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = m.G27
	if bl == eF {
		goto m
	}
	eG = m.G26
	if bl != eG {
		goto aH
	}
	if f != W {
		goto m
	}
	X = 0
	goto n
aH:
	eH = m.G10
	if bl != eH {
		goto m
	}
	if f != W {
		goto aE
	}
	X = 0
	goto n
aF:
	eM = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bm = eM
	goto aG
aD:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto o
av:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto J
	}
	eV = m.G15
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, ca, eW)
	a = m.M
	if eX != 0 {
		goto aI
	}
	d = 66
	goto a
J:
	cb = Fn5878(m, bo)
	a = m.M
	if cb != 0 {
		n = cb
		goto r
	}
	d = 66
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cc + 1
aJ:
	cd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cd + 1
aK:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	L = bp
	cg = 1
	C = bq
	ch = b
	goto aq
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	e2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[114])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ct == 0 {
		goto aL
	}
	e4 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, aa, cs)
	a = m.M
	g = e4
aM:
	if g != 0 {
		goto aN
	}
	d = 68
	goto a
aL:
	e5 = m.Env.PyObject_GetAttr(m, aa, cs)
	a = m.M
	g = e5
	goto aM
aN:
	e6 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[115])))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(e7)+64))
	if cv == 0 {
		goto aO
	}
	br = 68
	e8 = m.G1
	e9 = m.Env.Py_EnterRecursiveCall(m, e8+9520)
	a = m.M
	if e9 != 0 {
		d5 = g
		d6 = br
		goto B
	}
	bs = 0
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, g, cu, bs)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cw != 0 {
		N = cw
		goto L
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa != 0 {
		ai = g
		aj = br
		ak = bs
		goto e
	}
	fb = m.G1
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+36487)
	a = m.M
	ai = g
	aj = br
	ak = bs
	goto e
L:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	cB = 0
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[116])))
	cC = m.Env.PySequence_Contains(m, N, ff)
	a = m.M
	if cB <= cC {
		goto aP
	}
	aL = 0
	aX = N
	aY = 68
	aZ = cB
	a0 = aL
	a1 = aL
	a2 = aL
	a3 = aL
	goto z
aO:
	cx = 0
	cy = m.Env.PyObject_Call(m, g, cu, cx)
	a = m.M
	if cy != 0 {
		N = cy
		goto L
	}
	ai = g
	aj = 68
	ak = cx
	goto e
aP:
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto N
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if cC != 1 {
		goto aQ
	}
	cF = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[110])))
	bt = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[117])))
	fh = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fg, bt, fh)
	a = m.M
	if ac == 0 {
		goto aR
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		e = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
	e = ac
O:
	fC = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[113])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fD = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if dd == 0 {
		goto aS
	}
	fE = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, bz, dc)
	a = m.M
	h = fE
aT:
	if h != 0 {
		goto aU
	}
	ae = 0
	a4 = 70
	a5 = ae
	a6 = e
	a7 = ae
	a8 = ae
	a9 = ae
	ba = ae
	goto y
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	dL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dL {
		t = af
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dL + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = fZ
aV:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f1 = m.G28
	if f0 == f1 {
		goto aW
	}
	ag = t
	bJ = 0
	dQ = b | 4
	dR = -2147483645
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	ah = Fn5873(m, ag, dQ, dR)
	a = m.M
	Fn5847(m, bJ)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	dU = 79
	if ah == 0 {
		d = dU
		goto a
	}
	dV = Fn6016(m, l0, ah, b+28)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
R:
	if dV == 1 {
		goto ao
	}
	if dV != 0 {
		d = dU
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dY {
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = dZ
	if dZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto l
aQ:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[118])))
	i = Fn5864(m, fm)
	a = m.M
	if i != 0 {
		goto aY
	}
	d = 77
	goto a
aR:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto S
	}
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cH, fj)
	a = m.M
	if fk != 0 {
		goto aZ
	}
	d = 69
	goto a
S:
	cI = Fn5878(m, bt)
	a = m.M
	if cI != 0 {
		e = cI
		goto O
	}
	d = 69
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aY:
	fn = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[113])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cK == 0 {
		goto a0
	}
	fp = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, bu, cJ)
	a = m.M
	o = fp
a1:
	if o != 0 {
		goto a2
	}
	bi = 77
	bj = i
	goto v
a0:
	fq = m.Env.PyObject_GetAttr(m, bu, cJ)
	a = m.M
	o = fq
	goto a1
a2:
	fr = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[119])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cM == 0 {
		goto a3
	}
	ft = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, bv, cL)
	a = m.M
	q = ft
a4:
	if q != 0 {
		goto a5
	}
	bf = 77
	bg = i
	bh = o
	goto w
a3:
	fu = m.Env.PyObject_GetAttr(m, bv, cL)
	a = m.M
	q = fu
	goto a4
a5:
	fv = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[120])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if cO == 0 {
		goto a6
	}
	fx = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, bw, cN)
	a = m.M
	E = fx
a7:
	if E != 0 {
		goto a8
	}
	bb = 77
	bc = i
	bd = q
	be = o
	goto x
a6:
	fy = m.Env.PyObject_GetAttr(m, bw, cN)
	a = m.M
	E = fy
	goto a7
a8:
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fA = m.G28
	if fz == fA {
		goto a9
	}
	cT = b | 4
	cU = -2147483646
	O = i
	aM = 0
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	fB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[121])))
	if F == 0 {
		c7 = O
		c8 = aM
		c9 = q
		da = E
		db = o
		goto bb
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cV + 1
bc:
	cW = m.Env.PyObject_Vectorcall(m, O, cT, cU, F)
	a = m.M
	Fn5847(m, aM)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cX {
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	if cY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cZ {
		goto U
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c0
	if c0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto W
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	c5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	if cW != 0 {
		af = cW
		goto P
	}
	ad = 0
	c7 = ad
	c8 = ad
	c9 = ad
	da = ad
	db = ad
bb:
	P = 77
	Q = c7
	R = c8
	S = c9
	T = 0
	U = da
	V = db
	goto d
a9:
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cP {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cP + 1
bd:
	cQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cQ + 1
be:
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		goto Y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cT = b
	cU = 3
	O = bx
	aM = by
	goto ba
aS:
	fF = m.Env.PyObject_GetAttr(m, bz, dc)
	a = m.M
	h = fF
	goto aT
aU:
	fG = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[119])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if df == 0 {
		goto bf
	}
	fI = m.T0[df].(func(*base.Module, int32, int32) int32)(m, bA, de)
	a = m.M
	j = fI
bg:
	aN = 0
	if j != 0 {
		goto bh
	}
	aO = 0
	u = aO
	v = 71
	w = h
	x = e
	y = aO
	z = aO
	A = aO
	B = aN
	goto c
bf:
	fJ = m.Env.PyObject_GetAttr(m, bA, de)
	a = m.M
	j = fJ
	goto bg
bh:
	fK = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[122])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fL = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if dh == 0 {
		goto bi
	}
	fM = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bB, dg)
	a = m.M
	k = fM
bj:
	if k != 0 {
		goto bk
	}
	bC = 0
	u = bC
	v = 72
	w = h
	x = e
	y = bC
	z = j
	A = bC
	B = aN
	goto c
bi:
	fN = m.Env.PyObject_GetAttr(m, bB, dg)
	a = m.M
	k = fN
	goto bj
bk:
	fO = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[123])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fP = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if dj == 0 {
		goto bl
	}
	fQ = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, bD, di)
	a = m.M
	p = fQ
bm:
	if p != 0 {
		goto bn
	}
	dk = 0
	u = dk
	v = 73
	w = h
	x = e
	y = dk
	z = j
	A = k
	B = aN
	goto c
bl:
	fR = m.Env.PyObject_GetAttr(m, bD, di)
	a = m.M
	p = fR
	goto bm
bn:
	fS = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[120])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fT = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if dm == 0 {
		goto bo
	}
	fU = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, bE, dl)
	a = m.M
	r = fU
bp:
	if r != 0 {
		goto bq
	}
	u = 0
	v = 74
	w = h
	x = e
	y = p
	z = j
	A = k
	B = aN
	goto c
bo:
	fV = m.Env.PyObject_GetAttr(m, bE, dl)
	a = m.M
	r = fV
	goto bp
bq:
	fW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fX = m.G28
	if fW == fX {
		goto br
	}
	dr = b | 4
	s = 0
	G = e
	ds = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	fY = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[124])))
	if H == 0 {
		goto am
	}
	dt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dt {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dt + 1
bt:
	du = m.Env.PyObject_Vectorcall(m, G, dr, ds, H)
	a = m.M
	if s == 0 {
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto u
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		goto Z
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	if dy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dz {
		goto aa
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	if dA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		goto ab
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto ac
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto ad
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dH {
		goto ae
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dI
	if dI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if du != 0 {
		af = du
		goto P
	}
	d = 69
	goto a
br:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dn + 1
bu:
	do = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = do + 1
bv:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	dr = b
	s = bG
	G = bF
	ds = 3
	goto bs
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dM {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dM + 1
bw:
	dN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dN + 1
bx:
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dO {
		goto ah
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dP
	if dP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	ag = bH
	bJ = bI
	dQ = b
	dR = 4
	goto aX
an:
	u = 0
	v = d2
	w = h
	x = G
	y = p
	z = j
	A = k
	B = r
	goto c
}
func Fn7471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dV, b, bD, dW, aC, bE, aY, bF, aZ, bG, dX, dY, a0, bH, a1, bI int32
	var aD, dZ, d0, d1, d2, d3, bJ, a2, a3, bK, d4, bL, bM, a4, R, S int32
	var d5, d6, d7, d8, bN, W, bO, L, a5, d9, ea, l, bP, eb, ec, a6 int32
	var ed, ee, N, bQ, ef, eg, aE, bR, bS, bT, bU, bV, O, bW, bX, a7 int32
	var eh, ei, e, bY, bZ, X, ej, a8, b0, ek, el, j, em, a9, b1, en int32
	var eo, k, ba, r, f, g, d, b2, ep, eq, i, b3, b4, er, es, et int32
	var eu, b5, b6, b7, P, b8, b9, ev, ew, A, ca, cb, Y, bb, c, cc int32
	var cd, ex, ey, ez, eA, ce, cf, cg, ch, eB, eC, h, ci, cj, ck, eD int32
	var eE, cl, cm, aF, cn, eF, co, bc, cp, cq, Z, eG, eH, eI, eJ, cr int32
	var cs, ct, eK, eL, eM, aG, cu, bd, cv, be, cw, cx, aa, ab, cy, cz int32
	var n, cA, cB, cC, eN, bf, B, ac, eO, eP, cD, cE, cF, cG, cH, o int32
	var p, cI, cJ, cK, cL, cM, bg, eQ, bh, cN, ad, eR, ae, cO, cP, eS int32
	var T, cQ, cR, cS, cT, cU, eT, eU, af, cV, cW, eV, eW, U, cX, cY int32
	var cZ, c0, Q, c1, c2, c3, c4, c5, bi, eX, c6, c7, ag, eY, V, c8 int32
	var c9, aH, da, db, dc, dd, de, df, dg, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, bj, bk, bl, ah, bm, bn, bo, bp, bq, dh, di, aI, dj int32
	var dk, dl, dm, br, e9, dn, do, fa, fb, fc, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var dp, dq, C, D, E, F, G, H, I, J, q, K, dr, ds, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, dt, du, s, t, u, v, w, x, y int32
	var z, dv, at, au, av, aw, aS, ax, ay, az, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, aT, dM, dN, aU, dO, dP int32
	var aA, aV, fd, fe, ff, aW, dQ, dR, aX, dS, dT, dU, aB int32
	var fg int64
	_, _, _, _, _, _, _ = d1, eJ, eM, e3, e8, fc, ff
	dV = m.G0
	b = dV - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bD = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dW
	fg = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fg
	if l3 == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto e
	}
	if aC == 0 {
		goto C
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto D
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD + 12711
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD + 18628
	dZ = m.G13
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aD+88888, b+80)
	a = m.M
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX == 0 {
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dS {
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dT
	if dT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
k:
	dU = m.G1
	Fn7350(m, dU+12701, 762, dU+2462)
	a = m.M
	aB = 0
g:
	m.G0 = b + 160
	return aB
e:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW == 0 {
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dQ {
		goto f
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dR
	if dR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV + 12711
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV + 18628
	fd = m.G13
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, aV+88888, b+112)
	a = m.M
	goto e
as:
	aA = R + 2
	goto d
at:
	aA = R + 3
	goto d
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bO + 1
au:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a5 = 0
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[127])))
	l = Fn7335(m, ea, a5, a5)
	a = m.M
	if l != 0 {
		goto av
	}
	bY = 0
	bZ = 771
aw:
	X = 0
	s = X
	t = X
	u = bY
	v = X
	w = W
	x = bZ
	y = X
	z = X
a:
	dv = m.G1
	Fn7350(m, dv+12701, x, dv+2462)
	a = m.M
	at = s
	au = t
	av = u
	aw = v
	aS = w
	ax = a5
	ay = y
	az = z
ax:
	if l == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if at == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
m:
	if ay == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	if az == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	if au == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	if av == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	if aw == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dI {
		goto r
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dJ
	if dJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dK {
		goto E
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dL
	if dL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto s
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dM {
		goto s
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dN
	if dN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aU == 0 {
		aB = ax
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dO {
		aB = ax
		goto g
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dP
	if dP != 0 {
		aB = ax
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aB = ax
	goto g
F:
	bJ = (2 - l2) & 3
	if bJ == 0 {
		a4 = l2
		goto ay
	}
	a2 = l2
	a3 = b + 136 + l2<<2
	bK = bJ
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if d4 == 0 {
		aA = a2
		goto d
	}
	bL = a2 + 1
	bM = bK + -1
	if bM != 0 {
		a2 = bL
		a3 = a3 + 4
		bK = bM
		goto az
	}
	a4 = bL
ay:
	if uint32(l2+1) < 3 {
		goto h
	}
	R = a4
	S = b + 136 + a4<<2
aA:
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d5 == 0 {
		aA = R
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if d6 != 0 {
		goto aB
	}
	aA = R + 1
	goto d
ap:
	d2 = m.G1
	d3 = Fn7406(m, l3, bE, b+144, b+136, l2, aC, d2+12711)
	a = m.M
	if d3 < 0 {
		goto e
	}
	goto F
C:
	if l2 != 2 {
		goto ar
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bH {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bH + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	goto h
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	dX = m.G1
	dY = Fn7406(m, l3, bE, b+144, b+136, l2, aC, dX+12711)
	a = m.M
	if dY < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	goto D
aB:
	d7 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if d7 == 0 {
		goto as
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if d8 == 0 {
		goto at
	}
	bN = R + 4
	if bN != 2 {
		R = bN
		S = S + 16
		goto aA
	}
	goto h
G:
	dt = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dt {
		s = aJ
		t = aK
		u = aL
		v = aM
		w = aN
		x = aO
		y = aP
		z = aQ
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = du
	if du != 0 {
		s = aJ
		t = aK
		u = aL
		v = aM
		w = aN
		x = aO
		y = aP
		z = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	s = aJ
	t = aK
	u = aL
	v = aM
	w = aN
	x = aO
	y = aP
	z = aQ
	goto a
b:
	if q == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dr {
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ds
	if ds != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if K == 0 {
		s = C
		t = D
		u = E
		v = F
		w = G
		x = H
		y = I
		z = J
		goto a
	}
	aJ = C
	aK = D
	aL = E
	aM = F
	aN = G
	aO = H
	aP = I
	aQ = J
	aR = K
	goto G
u:
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		C = ai
		D = aj
		E = ak
		F = am
		G = an
		H = ao
		I = ap
		J = aq
		q = ar
		K = as
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		C = ai
		D = aj
		E = ak
		F = am
		G = an
		H = ao
		I = ap
		J = aq
		q = ar
		K = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	C = ai
	D = aj
	E = ak
	F = am
	G = an
	H = ao
	I = ap
	J = aq
	q = ar
	K = as
	goto b
H:
	bC = 0
	if bv == bC {
		C = bs
		D = bt
		E = bu
		F = bw
		G = bx
		H = by
		I = bz
		J = bA
		q = bB
		K = bC
		goto b
	}
	ai = bs
	aj = bt
	ak = bu
	al = bv
	am = bw
	an = bx
	ao = by
	ap = bz
	aq = bA
	ar = bB
	as = bC
	goto u
aG:
	ej = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[128])))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b0 {
		j = a8
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b0 + 1
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[128])))
	j = el
aH:
	em = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[129])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b1 {
		k = a9
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b1 + 1
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[129])))
	k = eo
aI:
	ba = 0
	r = ba
	f = ba
	g = ba
	d = W
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	i = m.Env.PyObject_VectorcallMethod(m, eq, b+144, int32(-2147483645), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if i == 0 {
		goto J
	}
	er = m.G11
	if i == er {
		goto K
	}
	es = m.G12
	if i == es {
		goto K
	}
	et = m.G5
	if i != et {
		goto aK
	}
K:
	eu = m.G11
	b7 = base.B2i32(i == eu)
aL:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if b7 != 0 {
		goto aM
	}
	if 1073741823 < P {
		goto L
	}
	b8 = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b9 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	A = m.Env.PyObject_VectorcallMethod(m, ew, b+144, int32(-2147483645), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if A == 0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		c = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
	if Y == 1073741823 {
		c = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	if Y == 0 {
		bb = A
		goto N
	}
	c = A
c:
	if r == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ex = m.G11
	if c == ex {
		goto O
	}
	ey = m.G12
	if c == ey {
		goto O
	}
	ez = m.G5
	if c != ez {
		goto aO
	}
O:
	eA = m.G11
	cf = base.B2i32(c == eA)
aP:
	if cf == 0 {
		goto aQ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
aR:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ch
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	h = m.Env.PyObject_VectorcallMethod(m, eC, b+144, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if h != 0 {
		goto aS
	}
	s = e
	t = c
	u = f
	v = g
	w = d
	x = 793
	y = j
	z = k
	goto a
av:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	eb = m.G44
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ec
	a6 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	N = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[134])))
	if N == 0 {
		bV = l
		goto aU
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ + 1
aV:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[135])))
	aE = m.Env.PyObject_VectorcallMethod(m, eg, b+144, int32(-2147483645), N)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	if aE != 0 {
		goto aW
	}
	bV = 0
aU:
	O = 0
	bs = O
	bt = O
	bu = O
	bv = bV
	bw = O
	bx = W
	by = 772
	bz = O
	bA = O
	bB = O
	goto H
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bW {
		goto S
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bX
	if bX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
S:
	a7 = 0
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[136])))
	e = Fn7335(m, ei, a7, a7)
	a = m.M
	if e != 0 {
		goto aG
	}
	bY = a7
	bZ = 779
	goto aw
J:
	s = e
	t = r
	u = f
	v = g
	w = d
	x = 791
	y = j
	z = k
	goto a
T:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	dm = 793
	br = 0
	e9 = Fn7427(m)
	a = m.M
	if e9 == br {
		goto aX
	}
	C = e
	D = c
	E = f
	F = g
	G = d
	H = dm
	I = j
	J = k
	q = B
	K = br
	goto b
i:
	s = e
	t = c
	u = p
	v = o
	w = d
	x = aI
	y = j
	z = k
	goto a
x:
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	bs = e
	bt = c
	bu = bm
	bv = bq
	bw = bn
	bx = d
	by = bp
	bz = j
	bA = k
	bB = bo
	goto H
y:
	ah = T
	bm = p
	bn = o
	bo = bk
	bp = 794
	bq = bl
	goto x
z:
	aJ = e
	aK = c
	aL = p
	aM = o
	aN = d
	aO = bj
	aP = j
	aQ = k
	aR = Q
	goto G
W:
	at = e
	au = c
	av = f
	aw = g
	aS = d
	ax = d
	ay = j
	az = k
	goto ax
X:
	e4 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e4
	e5 = m.G1
	e6 = m.G13
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, e5+52105, b+16)
	a = m.M
	bj = 794
	goto z
Y:
	eZ = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eZ
	e0 = m.G1
	e1 = m.G13
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, e0+52105, b)
	a = m.M
	aI = 794
	goto i
aQ:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
	goto W
aK:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto aL
	}
	C = e
	D = r
	E = f
	F = g
	G = d
	H = 791
	I = j
	J = k
	q = i
	K = b5
	goto b
N:
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	c = bb
	goto c
aM:
	if 1073741823 < P {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	if P == 1073741823 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		c = i
		goto c
	}
	bb = i
	goto N
aO:
	ce = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ce {
		cf = ce
		goto aP
	}
	s = e
	t = c
	u = f
	v = g
	w = d
	x = 792
	y = j
	z = k
	goto a
aS:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eD = m.G21
	if ck == eD {
		goto aY
	}
	eE = m.G20
	if ck != eE {
		goto aZ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cl != 2 {
		Z = cl
		goto Z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cn {
		co = cm
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cn + 1
	eF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = eF
a0:
	bc = *(*int32)(unsafe.Add(a, uint32(co)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cp <= 1073741823 {
		be = bc
		cw = cp
		cx = aF
		goto aa
	}
	aa = bc
	ab = aF
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		o = aa
		p = ab
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz == 0 {
		cF = h
		cG = aa
		cH = ab
		goto ac
	}
	o = aa
	p = ab
j:
	if f == 0 {
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+56))
	if bg == 0 {
		goto Y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if eQ == 0 {
		goto Y
	}
	bh = 794
	cN = 0
	ad = m.Env.PyLong_FromSsize_t(m, cN)
	a = m.M
	if ad == cN {
		aI = bh
		goto i
	}
	eR = m.G5
	ae = m.Env.PySlice_New(m, ad, p, eR)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto ad
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	if ae == 0 {
		aI = bh
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	T = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	if T == 0 {
		aI = bh
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cS {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cS + 1
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
a2:
	cU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	af = m.Env.PyObject_VectorcallMethod(m, eU, b+144, int32(-2147483646), int32(0))
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if af != 0 {
		goto a3
	}
	bk = L
	bl = 0
	goto y
ac:
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	o = cG
	p = cH
	goto j
a4:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto ag
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	eN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	B = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if B != 0 {
		goto a5
	}
	dj = 0
	goto T
ah:
	cA = 0
	ah = h
	bm = f
	bn = g
	bo = cA
	bp = 793
	bq = cA
	goto x
aZ:
	n = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if n != 0 {
		goto a4
	}
	goto ah
aa:
	*(*int32)(unsafe.Add(a, uint32(be))) = cw + 1
	aa = be
	ab = cx
	goto ab
a6:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cu + 1
a7:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cv {
		aa = bd
		ab = aG
		goto ab
	}
	be = bd
	cw = cv
	cx = aG
	goto aa
Z:
	if Z < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eG = m.G1
	eH = m.G38
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+88972, b+32)
	a = m.M
	goto ah
aY:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cq == 2 {
		goto a6
	}
	Z = cq
	goto Z
a8:
	cr = 0
	if Z < cr {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	cs = m.G1
	if Z == 1 {
		goto ba
	}
	ct = 18628
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs + ct
	eK = m.G38
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, cs+37992, b+48)
	a = m.M
a9:
	ah = h
	bm = f
	bn = g
	bo = cr
	bp = 793
	bq = 0
	goto x
ba:
	ct = 89434
	goto bb
a5:
	ac = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ac == 0 {
		dj = 1
		goto T
	}
	eO = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eP = Fn7430(m, eO, 2)
	a = m.M
	if !(0 <= eP) {
		ai = e
		aj = c
		ak = f
		al = ac
		am = g
		an = d
		ao = 793
		ap = j
		aq = k
		ar = B
		as = n
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		o = ac
		p = B
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		o = ac
		p = B
		goto j
	}
	cF = n
	cG = ac
	cH = B
	goto ac
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	U = m.Env.PyObject_VectorcallMethod(m, eW, b+144, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	if U == 0 {
		bk = 0
		bl = 0
		goto y
	}
	Q = Fn7470(m, T, U)
	a = m.M
	if Q == 0 {
		bk = 0
		bl = U
		goto y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto ak
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	if bi == 0 {
		goto X
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if eX == 0 {
		goto X
	}
	c6 = 794
	c7 = m.G5
	ag = m.Env.PySlice_New(m, o, c7, c7)
	a = m.M
	if ag == 0 {
		bj = c6
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	V = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, d, ag)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c8 {
		goto am
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c9
	if c9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	if V == 0 {
		bj = c6
		goto z
	}
	aH = Fn7470(m, Q, V)
	a = m.M
	if aH == 0 {
		ai = e
		aj = c
		ak = p
		al = V
		am = o
		an = d
		ao = 794
		ap = j
		aq = k
		ar = 0
		as = Q
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	dc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		r = c
		f = p
		g = o
		d = aH
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		r = c
		f = p
		g = o
		d = aH
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = c
	f = p
	g = o
	d = aH
	goto v
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dj
	dn = m.G1
	if B != 0 {
		goto bc
	}
	do = 18628
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dn + do
	fa = m.G38
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, dn+37992, b+64)
	a = m.M
	C = e
	D = c
	E = f
	F = g
	G = d
	H = dm
	I = j
	J = k
	q = B
	K = br
	goto b
bc:
	do = 89434
	goto bd
}
func Fn7668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, d9, b, be, bf, aG, aH, bg, aI, bh, aJ, bi, ea, eb, G, ec int32
	var ai, bj, aj, bk, ak, bl, al, bm, ed, bn, ee, am, bo, bp, an, bq int32
	var aK, aL, P, br, ef, ao, bs, bt, bu, ap, bv, aM, aq, ar, eg, bw int32
	var eh, Q, ei, bx, by, ej, ek, el, bz, bA, as, bB, bC, at, bD, bE int32
	var bF, au, av, bG, H, aN, aO, bH, em, bI, en, aP, eo, R, bJ, bK int32
	var ep, eq, er, es, et, bL, s, eu, ev, aQ, aR, bM, bN, bO, bP, bQ int32
	var bR, S, I, bS, bT, bU, bV, bW, bX, ew, ex, bY, ey, bZ, ez, e int32
	var b0, eA, aS, eB, T, b1, b2, eC, eD, eE, b3, t, eF, eG, aT, aU int32
	var b4, b5, b6, b7, b8, b9, U, J, ca, f, cb, cc, cd, ce, aw, cf int32
	var eH, aV, eI, V, cg, ch, eJ, eK, eL, ci, K, cj, eM, L, ck, cl int32
	var cm, i, eN, cn, co, cp, aW, c, h, g, u, cq, eO, eP, eQ, cr int32
	var cs, ct, cu, cv, v, cw, cx, cy, eR, aX, eS, W, cz, cA, eT, eU int32
	var eV, cB, w, eW, cC, eX, cD, eY, eZ, d, cE, cF, cG, cH, z, X int32
	var cI, cJ, e0, e1, q, cK, cL, cM, cN, cO, cP, aY, cQ, cR, cS, e2 int32
	var aZ, e3, Y, cT, cU, e4, e5, e6, cV, x, e7, e8, a0, a1, cW, cX int32
	var cY, cZ, N, c0, Z, c1, r, c2, c3, c4, c5, e9, fa, fb, fc, c6 int32
	var c7, c8, ax, fd, fe, y, ff, c9, fg, da, fh, fi, O, ay, db, fj int32
	var fk, fl, fm, aa, dc, dd, de, df, dg, dh, di, dj, dk, dl, fn, fo int32
	var fp, fq, fr, az, aA, dm, dn, do, dp, dq, dr, ds, dt, du, dv, a2 int32
	var aB, a3, a4, a5, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, A int32
	var B, C, D, E, F, dH, dI, dJ, dK, dL, dM, a6, a7, a8, a9, ba int32
	var bb, dN, dO, bc, dP, dQ, dR, bd, j, k, l, n, o, p, dS, ab int32
	var ac, aC, ad, ae, af, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, aD int32
	var d3, d4, aE, d5, d6, aF, d7, d8, ag int32
	var fs, ft int64
	_, _, _ = ei, el, fr
	ah = 0
	d9 = m.G0
	b = d9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = m.G1
	fs = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ft
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ah {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG <= -1 {
		goto b
	}
	if aG == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 29785
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 18628
	ei = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto az
	}
	bx = Q + 4318
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	if l2 < 0 {
		goto aB
	}
	by = 3
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, Q+88888, b)
	a = m.M
b:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bC
	if bC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
h:
	bF = m.G1
	Fn7499(m, bF+29776, 455, bF+2191)
	a = m.M
	ag = 0
c:
	m.G0 = b + 80
	return ag
i:
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bH + 1
aD:
	em = m.G5
	if H != em {
		e = H
		goto aE
	}
	bI = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[142])))
	aP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[143])))
	eo = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, en, aP, eo)
	a = m.M
	if R == 0 {
		goto aF
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		s = R
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ + 1
	s = R
C:
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ev = m.G28
	if eu == ev {
		goto aG
	}
	bQ = -2147483648
	bR = b + 52
	S = s
	I = 0
aH:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	bT = Fn7493(m, S, bR, bQ)
	a = m.M
	if I == bS {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	ew = m.G5
	if bT == 0 {
		bc = ew
		goto k
	}
	ex = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < bY {
		goto E
	}
	ey = m.G5
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = bZ
	if bZ != 0 {
		goto E
	}
	ez = m.G5
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
E:
	e = bT
aE:
	b0 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[142])))
	aS = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[144])))
	eB = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aS, eB)
	a = m.M
	if T == 0 {
		goto aI
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		t = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b1 + 1
	t = T
F:
	eF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eG = m.G28
	if eF == eG {
		goto aJ
	}
	b8 = -2147483648
	b9 = b + 52
	U = t
	J = 0
aK:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	f = Fn7493(m, U, b9, b8)
	a = m.M
	if J == ca {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	aw = 0
	if f == aw {
		dO = aw
		goto H
	}
	cf = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[142])))
	aV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[145])))
	eI = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aV, eI)
	a = m.M
	if V == 0 {
		goto aL
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cg {
		K = V
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cg + 1
	K = V
I:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	eM = m.G45
	L = Fn7493(m, eM, b+52, -2147483647)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if L == 0 {
		bb = cj
		goto m
	}
	cm = 0
	i = m.Env.PyObject_GetIter(m, L)
	a = m.M
	if i == cm {
		goto K
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	if cn == 0 {
		goto K
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto L
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	aW = 0
	c = aW
	h = aW
	g = aW
aM:
	u = m.T0[cn].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aN
	}
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto M
	}
	eO = m.G37
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = Fn7533(m, cq, eP)
	a = m.M
	if eQ != 0 {
		goto aO
	}
	cr = 0
	A = c
	B = cr
	C = cr
	D = h
	E = g
	F = 477
d:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if B == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		j = A
		k = e
		l = D
		n = E
		o = f
		p = F
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		j = A
		k = e
		l = D
		n = E
		o = f
		p = F
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		j = A
		k = e
		l = D
		n = E
		o = f
		p = F
		goto a
	}
	a6 = A
	a7 = C
	a8 = D
	a9 = E
	ba = F
O:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	j = a6
	k = e
	l = a8
	n = a9
	o = f
	p = ba
a:
	dS = m.G1
	Fn7499(m, dS+29776, p, dS+2191)
	a = m.M
	ab = j
	ac = 0
	aC = k
	ad = l
	ae = n
	af = o
aP:
	if af == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	if ad == 0 {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dW
	if dW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	if ae == 0 {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dX {
		goto q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dY
	if dY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dZ {
		goto r
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d0
	if d0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d1 {
		goto P
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d2
	if d2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto s
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d3 {
		goto s
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d4
	if d4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d5 {
		goto t
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d6
	if d6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		ag = ac
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d7 {
		ag = ac
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d8
	if d8 != 0 {
		ag = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ag = ac
	goto c
e:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	H = bG
	aN = au
	aO = av
	goto i
aQ:
	if G == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
y:
	switch l2 {
	case 0:
		goto aR
	case 1:
		aK = ah
		aL = 0
		goto Q
	case 2:
		bp = ah
		goto R
	case 3:
		goto aS
	default:
		goto ay
	}
z:
	ea = m.G1
	eb = Fn7624(m, l3, l1+l2<<2, b+48, b+64, l2, aG, ea+29785)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eb < 0 {
		goto aQ
	}
	if G != 0 {
		aj = G
		goto aT
	}
	ec = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[146])))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = ai
aT:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk != 0 {
		al = bk
		goto aV
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bl {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = ak
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm != 0 {
		H = bm
		aN = aj
		aO = al
		goto i
	}
	ed = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bn {
		au = aj
		av = al
		goto e
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bn + 1
	au = aj
	av = al
	goto e
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	goto z
B:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bh {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bh + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	goto A
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bg {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	goto B
S:
	if aM != 0 {
		H = aM
		aN = aq
		aO = ar
		goto i
	}
	eg = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bw {
		au = aq
		av = ar
		goto e
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bw + 1
	au = aq
	av = ar
	goto e
T:
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bv {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bv + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aM = bt
	aq = bu
	ar = ap
	goto S
aR:
	ef = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[146])))
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	bt = 0
	bu = ao
	goto T
Q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = br + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if aL == 0 {
		bt = aK
		bu = P
		goto T
	}
	aM = aK
	aq = P
	ar = aL
	goto S
R:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bq + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	aK = bp
	aL = an
	goto Q
aS:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bo {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bo + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	bp = am
	goto R
az:
	bx = Q + 5029
	goto aA
aB:
	by = 0
	goto aC
U:
	bd = 0
	j = dP
	k = dQ
	l = bd
	n = bd
	o = bd
	p = dR
	goto a
k:
	dP = 0
	dQ = bc
	dR = 474
	goto U
aF:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto a5
	}
	ep = m.G15
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.G5
	es = m.Env.PyErr_GivenExceptionMatches(m, bK, eq)
	a = m.M
	if es == 0 {
		bc = er
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	et = m.G5
	bL = Fn7512(m, aP)
	a = m.M
	if bL == 0 {
		bc = et
		goto k
	}
	s = bL
	goto C
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
a6:
	bN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bN + 1
a7:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	bQ = 1
	bR = b + 48
	S = aQ
	I = aR
	goto aH
H:
	dP = dO
	dQ = e
	dR = 476
	goto U
W:
	dO = 0
	goto H
aI:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto a8
	}
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, b2, eD)
	a = m.M
	if eE == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b3 = Fn7512(m, aS)
	a = m.M
	if b3 == 0 {
		goto W
	}
	t = b3
	goto F
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b4 + 1
a9:
	b5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b5 + 1
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	b8 = 1
	b9 = b + 48
	U = aT
	J = aU
	goto aK
m:
	dN = 0
	j = bb
	k = e
	l = dN
	n = dN
	o = f
	p = 477
	goto a
aL:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bb
	}
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, ch, eK)
	a = m.M
	if eL == 0 {
		bb = aw
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	ci = Fn7512(m, aV)
	a = m.M
	if ci == 0 {
		bb = aw
		goto m
	}
	K = ci
	goto I
Y:
	A = dC
	B = dD
	C = 0
	D = dF
	E = dG
	F = dE
	goto d
Z:
	dC = dy
	dD = 0
	dE = dz
	dF = dA
	dG = dB
	goto Y
aa:
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto ab
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ab:
	if i != 0 {
		dy = a2
		dz = a3
		dA = a4
		dB = a5
		goto Z
	}
	j = a2
	k = e
	l = a4
	n = a5
	o = f
	p = a3
	goto a
K:
	dv = 0
	a2 = dv
	aB = L
	a3 = 477
	a4 = cm
	a5 = dv
	goto aa
ac:
	du = 0
	A = c
	B = du
	C = du
	D = u
	E = g
	F = 478
	goto d
ad:
	A = c
	B = ds
	C = 0
	D = u
	E = v
	F = dt
	goto d
ae:
	ds = 0
	dt = 479
	goto ad
af:
	dC = q
	dD = aY
	dE = 480
	dF = u
	dG = v
	goto Y
bc:
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dp + 1
bd:
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto ag
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	ab = q
	ac = q
	aC = e
	ad = u
	ae = v
	af = f
	goto aP
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if dm != 0 {
		c = q
		h = u
		g = v
		goto aM
	}
	goto bc
f:
	A = c
	B = az
	C = aA
	D = u
	E = v
	F = cE
	goto d
be:
	fn = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fn
	fo = m.G1
	fp = m.G13
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, fo+22310, b+32)
	a = m.M
	goto ac
bf:
	if 1073741823 < ay {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = ax
		goto a
	}
	dk = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	dl = 483
	if dk != 0 {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = dl
		goto a
	}
	a6 = c
	a7 = y
	a8 = h
	a9 = g
	ba = dl
	goto O
aj:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		az = z
		aA = d
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		az = z
		aA = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	az = z
	aA = d
	goto f
M:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	ax = 483
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[147])))
	y = Fn7491(m, fe)
	a = m.M
	if y == 0 {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = ax
		goto a
	}
	ff = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[148])))
	fg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if da == 0 {
		goto bg
	}
	fh = m.T0[da].(func(*base.Module, int32, int32) int32)(m, y, c9)
	a = m.M
	O = fh
bh:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if O == 0 {
		goto bf
	}
	if 1073741823 < ay {
		goto al
	}
	db = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	fl = m.G77
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aa = Fn7493(m, fm, b+52, -2147483646)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dd
	if dd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if aa == 0 {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = ax
		goto a
	}
	de = 0
	Fn7543(m, aa, de, de)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = ax
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg
	dh = 483
	if dg == 0 {
		a6 = c
		a7 = aa
		a8 = h
		a9 = g
		ba = dh
		goto O
	}
	j = c
	k = e
	l = h
	n = g
	o = f
	p = dh
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aN:
	if h == 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	if cv == 0 {
		goto be
	}
	v = m.T0[cv].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if v == 0 {
		Fn7644(m)
		a = m.M
		goto ac
	}
	if g == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	cy = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[142])))
	aX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[150])))
	eS = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eR, aX, eS)
	a = m.M
	if W == 0 {
		goto bi
	}
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		w = W
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cz + 1
	w = W
an:
	eW = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[151])))
	eX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cD == 0 {
		goto bj
	}
	eY = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, w, cC)
	a = m.M
	d = eY
bk:
	cE = 479
	if d != 0 {
		goto bl
	}
	az = w
	aA = 0
	goto f
bi:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bm
	}
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cA, eU)
	a = m.M
	if eV == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cB = Fn7512(m, aX)
	a = m.M
	if cB == 0 {
		goto ae
	}
	w = cB
	goto an
bj:
	eZ = m.Env.PyObject_GetAttr(m, w, cC)
	a = m.M
	d = eZ
	goto bk
bl:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto ao
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cH + 1
bn:
	z = Fn7648(m, aO, v)
	a = m.M
	if z == 0 {
		goto aj
	}
	X = Fn7648(m, z, aN)
	a = m.M
	if X == 0 {
		goto aj
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto ap
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	q = m.Env.PyObject_VectorcallMethod(m, e1, b+48, int32(-2147483645), int32(0))
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto aq
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto ar
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto as
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	aY = 0
	if q == aY {
		ds = aY
		dt = cE
		goto ad
	}
	if c == 0 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto w
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cS = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[142])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[153])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e2, aZ, e3)
	a = m.M
	if Y == 0 {
		goto bo
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cT {
		x = Y
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT + 1
	x = Y
at:
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e8 = m.G28
	if e7 == e8 {
		goto bp
	}
	N = 0
	c0 = -2147483647
	Z = x
	c1 = b + 52
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	r = Fn7493(m, Z, c1, c0)
	a = m.M
	if N == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto au
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	if r != 0 {
		goto br
	}
	dy = q
	dz = 480
	dA = u
	dB = v
	goto Z
bo:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bs
	}
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cU, e5)
	a = m.M
	if e6 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cV = Fn7512(m, aZ)
	a = m.M
	if cV == 0 {
		goto af
	}
	x = cV
	goto at
bp:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cW + 1
bt:
	cX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cX {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cX + 1
bu:
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	N = a1
	c0 = 2
	Z = a0
	c1 = b + 48
	goto bq
br:
	e9 = m.G11
	if r == e9 {
		goto aw
	}
	fa = m.G12
	if r == fa {
		goto aw
	}
	fb = m.G5
	if r != fb {
		goto bv
	}
aw:
	fc = m.G11
	dm = base.B2i32(r == fc)
	goto ah
bv:
	c6 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= c6 {
		dm = c6
		goto ah
	}
	a2 = q
	aB = r
	a3 = 480
	a4 = u
	a5 = v
	goto aa
bg:
	fi = m.Env.PyObject_GetAttr(m, y, c9)
	a = m.M
	O = fi
	goto bh
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, R, dJ, av, aw, aW, ax, aX, ay, aY, az, aZ, aA, a0, dK int32
	var dL, a1, dM, a2, dN, a3, aB, a4, dO, a5, dP, a6, aC, a7, dQ, a8 int32
	var dR, a9, aD, ba, dS, bb, dT, bc, aE, bd, dU, be, dV, bf, aF, dW int32
	var S, dX, dY, dZ, T, bg, bh, g, U, bi, bj, V, bk, bl, bm, W int32
	var bn, bo, bp, bq, X, br, aG, aH, aI, aJ, aK, bs, d0, bt, d1, bu int32
	var bv, d2, bw, d3, bx, by, d4, bz, d5, bA, bB, d6, bC, d7, bD, bE int32
	var d8, bF, d9, bG, aL, aM, aN, Y, Z, bH, c, ea, aO, eb, L, bI int32
	var F, ec, bJ, bK, bL, ed, ee, ef, aa, bM, bN, ab, bO, bP, ac, bQ int32
	var bR, ad, bS, bT, ae, bU, bV, bW, bX, eg, eh, ei, bY, j, ej, ek int32
	var aP, aQ, bZ, b0, b1, b2, G, N, b3, b4, p, b5, b6, b7, b8, el int32
	var b9, em, ca, en, eo, cb, cc, cd, ep, ce, eq, cf, er, es, cg, et int32
	var ch, eu, ci, ev, ew, cj, ck, ex, aR, ey, O, cl, cm, ez, eA, eB int32
	var cn, k, eC, co, eD, cp, eE, eF, d, cq, H, cr, cs, eG, ct, eH int32
	var cu, eI, eJ, f, af, eK, cv, eL, cw, eM, eN, h, P, eO, I, cx int32
	var eP, eQ, ag, i, cy, cz, aS, cA, eR, eS, cB, eT, eU, eV, eW, eX int32
	var cC, eY, cD, eZ, e0, n, cE, cF, e1, cG, e2, cH, e3, e4, q, e5 int32
	var e6, aT, aU, cI, cJ, cK, cL, cM, J, r, cN, e7, s, cO, t, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, e8 int32
	var c5, e9, c6, fa, fb, c7, c8, c9, da, db, dc, o, u, v, w, x int32
	var y, l, z, dd, de, df, dg, ah, ai, aj, ak, al, am, dh, di, A int32
	var B, C, D, E, dj, dk, dl, dm, dn, do, dp, dq, an, ao, dr, ds int32
	var dt, du, e, dv, K, ap, dw, dx, aq, dy, dz, ar, dA, dB, as, dC int32
	var dD, at, dE, dF, au, dG, dH, Q int32
	var aV, fc, fd, fe int64
	_, _, _, _ = dZ, ec, ef, eW
	dI = m.G0
	b = dI - 144
	m.G0 = b
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	R = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dJ
	fc = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fe
	if l3 == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto e
	}
	if av == 0 {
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
		goto D
	case 4:
		goto E
	case 5:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 68419
	ec = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	bJ = F + 4318
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	if l2 < 1 {
		goto ag
	}
	bK = 5
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	if l2 < 1 {
		goto ai
	}
	bL = F + 18628
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	ed = m.G13
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, F+88888, b)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	bW = m.G1
	Fn7499(m, bW+63544, 959, bW+2191)
	a = m.M
	Q = 0
d:
	m.G0 = b + 144
	return Q
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ap == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if at == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if au == 0 {
		Q = K
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		Q = K
		goto d
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dH
	if dH != 0 {
		Q = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	Q = K
	goto d
a:
	dv = m.G1
	Fn7499(m, dv+63544, e, dv+2191)
	a = m.M
	K = 0
	goto k
q:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G28
	if ej == ek {
		goto ak
	}
	G = 0
	N = j
	b3 = b + 112 | 4
	b4 = -2147483645
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	p = Fn7493(m, N, b3, b4)
	a = m.M
	if G == 0 {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto F
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	if p != 0 {
		goto am
	}
	e = 961
	goto a
an:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto G
	}
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bX, eh)
	a = m.M
	if ei != 0 {
		goto ao
	}
	e = 961
	goto a
s:
	bH = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ea = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[142])))
	aO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[158])))
	eb = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aO, eb)
	a = m.M
	if L == 0 {
		goto an
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		j = L
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	j = L
	goto q
z:
	g = 0
	switch l2 + -1 {
	case 0:
		aG = g
		aH = g
		aI = g
		aJ = g
		goto H
	case 1:
		bo = g
		bp = g
		bq = g
		goto I
	case 2:
		bl = g
		bm = g
		goto J
	case 3:
		bj = g
		goto K
	case 4:
		goto ap
	default:
		goto ad
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
A:
	dK = m.G1
	dL = Fn7624(m, l3, l1+l2<<2, b+112, b+80, l2, av, dK+68419)
	a = m.M
	if dL < 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a1 != 0 {
		aB = a1
		goto aq
	}
	dM = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < a2 {
		goto ar
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = a2 + 1
ar:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	aB = a3
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 != 0 {
		aC = a4
		goto as
	}
	dO = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < a5 {
		goto at
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = a5 + 1
at:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	aC = a6
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 != 0 {
		aD = a7
		goto au
	}
	dQ = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < a8 {
		goto av
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = a8 + 1
av:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	aD = a9
au:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		aE = ba
		goto aw
	}
	dS = m.G12
	bb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bb {
		goto ax
	}
	dT = m.G12
	*(*int32)(unsafe.Add(a, uint32(dT))) = bb + 1
ax:
	bc = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	aE = bc
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd != 0 {
		aF = bd
		goto ay
	}
	dU = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < be {
		goto az
	}
	dV = m.G11
	*(*int32)(unsafe.Add(a, uint32(dV))) = be + 1
az:
	bf = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	aF = bf
ay:
	if l2 != 0 {
		aL = aB
		aM = aC
		aN = aD
		Y = aE
		Z = aF
		goto s
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dW != 0 {
		aL = aB
		aM = aC
		aN = aD
		Y = aE
		Z = aF
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 89434
	dX = m.G13
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, S+88888, b+48)
	a = m.M
	goto e
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	goto A
C:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	goto B
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	goto C
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	goto D
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	goto E
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	if aG != 0 {
		bv = aG
		goto aG
	}
	d0 = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bt {
		goto aH
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = bt + 1
aH:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = bu
aG:
	if aH != 0 {
		by = aH
		goto aI
	}
	d2 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bw {
		goto aJ
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bw + 1
aJ:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = bx
aI:
	if aI != 0 {
		bB = aI
		goto aK
	}
	d4 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bz {
		goto aL
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bz + 1
aL:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = bA
aK:
	if aJ != 0 {
		bE = aJ
		goto aM
	}
	d6 = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bC {
		goto aN
	}
	d7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(d7))) = bC + 1
aN:
	bD = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = bD
aM:
	d8 = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < bF {
		goto aO
	}
	d9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(d9))) = bF + 1
aO:
	bG = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	aL = bv
	aM = by
	aN = bB
	Y = bE
	Z = bG
	goto s
I:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = br + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	aG = X
	aH = bo
	aI = bq
	aJ = bp
	goto H
J:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bn + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	bo = W
	bp = bl
	bq = bm
	goto I
K:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bk + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	bl = bj
	bm = V
	goto J
ap:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bi {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bi + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	bj = U
	goto K
ae:
	bJ = F + 5029
	goto af
ag:
	bK = 1
	goto ah
ai:
	bL = F + 89434
	goto aj
G:
	bY = Fn7512(m, aO)
	a = m.M
	if bY != 0 {
		j = bY
		goto q
	}
	e = 961
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bZ + 1
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b0 + 1
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	G = aQ
	N = aP
	b3 = b + 112
	b4 = 4
	goto al
am:
	el = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[159])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if ca == 0 {
		goto aV
	}
	en = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, c, b9, p)
	a = m.M
	cb = en
aW:
	if 0 <= cb {
		goto aX
	}
	an = p
	ao = 961
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dr {
		e = ao
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ds
	if ds != 0 {
		e = ao
		goto a
	}
	dt = an
	du = ao
aZ:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	e = du
	goto a
aV:
	eo = m.Env.PyObject_SetAttr(m, c, b9, p)
	a = m.M
	cb = eo
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	ep = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[160])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cf == 0 {
		goto a0
	}
	er = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, c, ce, Y)
	a = m.M
	cg = er
a1:
	if 0 <= cg {
		goto a2
	}
	e = 962
	goto a
a0:
	es = m.Env.PyObject_SetAttr(m, c, ce, Y)
	a = m.M
	cg = es
	goto a1
a2:
	et = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[161])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if ci == 0 {
		goto a3
	}
	ev = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, ch, Z)
	a = m.M
	cj = ev
a4:
	if 0 <= cj {
		goto a5
	}
	e = 963
	goto a
a3:
	ew = m.Env.PyObject_SetAttr(m, c, ch, Z)
	a = m.M
	cj = ew
	goto a4
a5:
	ck = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[142])))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[162])))
	ey = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aR, ey)
	a = m.M
	if O == 0 {
		goto a6
	}
	cl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cl {
		k = O
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cl + 1
	k = O
N:
	eC = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[163])))
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cp == 0 {
		goto a7
	}
	eE = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, k, co)
	a = m.M
	d = eE
a8:
	cq = 964
	if d != 0 {
		goto a9
	}
	H = 0
	o = k
	u = H
	v = cq
	w = H
	x = H
	y = H
	l = H
	z = H
b:
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto O
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	if de != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if l == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto t
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if x == 0 {
		A = u
		B = v
		C = w
		D = y
		E = z
		goto u
	}
	ah = u
	ai = v
	aj = w
	ak = x
	al = y
	am = z
ba:
	dh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dh {
		A = ah
		B = ai
		C = aj
		D = al
		E = am
		goto u
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = di
	if di != 0 {
		A = ah
		B = ai
		C = aj
		D = al
		E = am
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	A = ah
	B = ai
	C = aj
	D = al
	E = am
u:
	if D == 0 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dk
	if dk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dl {
		goto w
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dm
	if dm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		goto x
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = do
	if do != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if A == 0 {
		e = B
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dp {
		e = B
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dq
	if dq != 0 {
		e = B
		goto a
	}
	dt = A
	du = B
	goto aZ
a6:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto P
	}
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, cm, eA)
	a = m.M
	if eB != 0 {
		goto bb
	}
	e = 964
	goto a
P:
	cn = Fn7512(m, aR)
	a = m.M
	if cn != 0 {
		k = cn
		goto N
	}
	e = 964
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
a7:
	eF = m.Env.PyObject_GetAttr(m, k, co)
	a = m.M
	d = eF
	goto a8
a9:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	eG = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[164])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cu == 0 {
		goto bc
	}
	eI = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	f = eI
bd:
	if f != 0 {
		goto be
	}
	af = 0
	ah = af
	ai = 965
	aj = af
	ak = d
	al = af
	am = af
	goto ba
bc:
	eJ = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	f = eJ
	goto bd
be:
	eK = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[159])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cw == 0 {
		goto bf
	}
	eM = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	h = eM
bg:
	if h != 0 {
		goto bh
	}
	P = 0
	o = f
	u = P
	v = 965
	w = P
	x = d
	y = P
	l = P
	z = P
	goto b
bf:
	eN = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	h = eN
	goto bg
bh:
	eO = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[165])))
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cx + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	ag = 0
	i = m.Env.PyObject_VectorcallMethod(m, eQ, b+112, int32(-2147483646), ag)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if i == 0 {
		aS = 0
		o = f
		u = aS
		v = 966
		w = aS
		x = d
		y = h
		l = ag
		z = aS
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eR = m.G10
	if cA == eR {
		goto S
	}
	eS = m.G5
	if i == eS {
		goto S
	}
	cB = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cB + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eT
	eU = m.G13
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cB+18399, b+32)
	a = m.M
	cE = 966
bj:
	cF = 0
	o = f
	u = cF
	v = cE
	w = i
	x = d
	y = h
	l = ag
	z = cF
	goto b
bk:
	e1 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[161])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cH == 0 {
		goto bl
	}
	e3 = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	q = e3
bm:
	if q != 0 {
		goto bn
	}
	o = f
	u = 0
	v = 967
	w = i
	x = d
	y = h
	l = ag
	z = n
	goto b
S:
	eX = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[160])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cD == 0 {
		goto bo
	}
	eZ = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	n = eZ
bp:
	if n != 0 {
		goto bk
	}
	cE = 967
	goto bj
bo:
	e0 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	n = e0
	goto bp
bl:
	e4 = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	q = e4
	goto bm
bn:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G28
	if e5 == e6 {
		goto bq
	}
	cM = b + 112 | 4
	J = d
	r = 0
	cN = -2147483645
br:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	e7 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[167])))
	if s == 0 {
		goto bs
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cO + 1
bt:
	t = m.Env.PyObject_Vectorcall(m, J, cM, cN, s)
	a = m.M
	if r == 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto T
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cX {
		goto W
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	if cY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cZ {
		goto X
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c0
	if c0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto Y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if t != 0 {
		goto bu
	}
	e = 964
	goto a
bq:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cI + 1
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cJ + 1
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	cM = b + 112
	J = aT
	r = aU
	cN = 4
	goto br
bs:
	o = f
	u = q
	v = cq
	w = i
	x = J
	y = h
	l = r
	z = n
	goto b
bu:
	e8 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[168])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if c6 == 0 {
		goto bx
	}
	fa = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, t)
	a = m.M
	c7 = fa
by:
	if 0 <= c7 {
		goto bz
	}
	an = t
	ao = 964
	goto aY
bx:
	fb = m.Env.PyObject_SetAttr(m, c, c5, t)
	a = m.M
	c7 = fb
	goto by
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	da = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < db {
		K = da
		goto k
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = db + 1
	K = dc
	goto k
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, dt, c, du, aA, aB, aS, dv, dw, y, ai, dx, dy, dz, aj, aT int32
	var k, aU, aV, dA, aC, dB, R, aW, ak, dC, dD, dE, aX, aY, aZ, dF int32
	var dG, dH, a0, N, dI, dJ, b, a1, a2, a3, a4, u, dK, dL, dM, a5 int32
	var a6, a7, dN, aD, dO, S, a8, a9, dP, dQ, dR, dS, dT, ba, dU, bb int32
	var bc, bd, dV, be, bf, T, l, dW, dX, dY, dZ, bg, bh, bi, bj, bk int32
	var al, bl, d0, bm, bn, U, d1, d2, bo, bp, bq, br, bs, am, bt, d3 int32
	var bu, bv, V, d4, d5, bw, bx, by, bz, z, bA, d6, W, d7, d8, d9 int32
	var ea, eb, n, X, bB, bC, bD, bE, bF, ec, bG, bH, aE, bI, bJ, ed int32
	var ee, bK, ef, eg, eh, ei, ej, ek, o, bL, bM, el, em, en, eo, bN int32
	var bO, bP, bQ, bR, bS, bT, ep, bU, A, bV, eq, Y, er, es, et, eu int32
	var ev, t, Z, bW, bX, bY, bZ, b0, ew, b1, b2, aF, b3, b4, ex, ey int32
	var b5, ez, eA, eB, eC, eD, b6, p, b7, b8, eE, eF, eG, eH, b9, ca int32
	var cb, cc, cd, ce, aG, cf, an, cg, ao, ch, eI, ci, cj, B, eJ, eK int32
	var ck, cl, cm, cn, C, co, eL, aa, eM, eN, eO, eP, eQ, O, ab, cp int32
	var cq, cr, cs, ct, cu, eR, eS, ap, cv, cw, h, cx, v, eT, aH, D int32
	var eU, cy, aI, cz, aJ, cA, eV, aq, i, j, cB, eW, cC, eX, eY, aK int32
	var eZ, e0, cD, e1, cE, e2, e3, e4, e5, w, e6, cF, ar, cG, cH, cI int32
	var cJ, cK, cL, ac, e7, E, x, e8, cM, e9, fa, fb, fc, fd, aL, cN int32
	var aM, cO, fe, cP, aN, cQ, ff, fg, aO, fh, as, cR, at, cS, cT, fi int32
	var cU, fj, cV, au, cW, cX, cY, cZ, fk, c0, fl, c1, fm, fn, c2, av int32
	var c3, c4, c5, c6, ad, ae, c7, c8, c9, fo, da, db, aP, af, ag, fp int32
	var dc, dd, fq, de, df, P, Q, fr, dg, dh, fs, di, dj, F, G, H int32
	var I, J, d, e, f, g, ft, q, r, s, aw, ax, ay, dk, dl, K int32
	var L, dm, dn, az, do, dp, dq, ah int32
	var fu, dr, ds, aQ int64
	_, _, _, _, _, _, _ = dz, dE, d1, d4, ej, eD, eJ
	aR = 0
	dt = m.G0
	c = dt - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aR
	du = m.G1
	fu = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fu
	if l3 == aR {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto d
	}
	if aA == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 58507
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak + 89434
	dC = m.G13
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ak+88888, c)
	a = m.M
d:
	dq = m.G1
	Fn8860(m, dq+58502, 509, dq+2241)
	a = m.M
	ah = 0
e:
	m.G0 = c + 80
	return ah
f:
	if K == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dm {
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dn
	if dn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if az == 0 {
		ah = L
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		ah = L
		goto e
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		ah = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ah = L
	goto e
A:
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dk {
		K = ax
		L = ay
		goto f
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl
	if dl != 0 {
		K = ax
		L = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	K = ax
	L = ay
	goto f
b:
	if q == 0 {
		K = r
		L = s
		goto f
	}
	aw = q
	ax = r
	ay = s
	goto A
a:
	ft = m.G1
	Fn8860(m, ft+58502, g, f)
	a = m.M
	q = d
	r = e
	s = 0
	goto b
c:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = F
	e = G
	f = I
	g = J
	goto a
g:
	fr = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	if dg <= 1073741823 {
		goto ac
	}
	d = b
	e = u
	f = fr + 2241
	g = Q
	goto a
B:
	P = t
	Q = 524
	goto g
m:
	fp = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	if dc <= 1073741823 {
		goto ad
	}
	d = b
	e = u
	f = fp + 2241
	g = ag
	goto a
ae:
	c9 = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	fo = m.G1
	da = fo + 2241
	db = 526
	aP = 0
	if c9 == aP {
		F = b
		G = aP
		H = ab
		I = da
		J = db
		goto c
	}
	d = b
	e = aP
	f = da
	g = db
	goto a
h:
	if b != 0 {
		goto af
	}
	cx = 516
ag:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aH = eT
ah:
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	if D == 0 {
		goto ai
	}
	eU = m.G5
	if D != eU {
		goto aj
	}
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if cy != 0 {
		aH = cy
		goto ah
	}
	aI = 0
	aq = aI
	i = aI
	j = aI
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	cB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eW
	cC = c + 68
	eX = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[171])))
	eY = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if eX != aK {
		goto al
	}
	cD = 24
am:
	e1 = m.G26
	cE = *(*int32)(unsafe.Add(a, uint32(e1+cD)))
	if cE == 0 {
		goto C
	}
	e2 = m.G26
	e3 = m.T0[cE].(func(*base.Module, int32, int32, int32, int32) int32)(m, e2, cC, -2147483646, 0)
	a = m.M
	w = e3
an:
	e6 = m.G1
	if w == 0 {
		goto ao
	}
	cF = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aq
	if ar == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto o
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if i != 0 {
		goto ap
	}
	q = b
	r = h
	s = w
	goto b
aq:
	cg = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[172])))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[173])))
	if ch < 1 {
		goto D
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if eI != 28 {
		goto D
	}
	ci = m.G1
	cj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[173]))) = cj
	B = *(*int32)(unsafe.Add(a, uint32(ci+830996+cj<<2)+2628))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 0
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(B))) = aQ
	eJ = m.Env.PyObject_Init(m, B, ao)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	C = B
ar:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < co {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = co + 1
as:
	eL = m.G2
	aa = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	eO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[176])))
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[177])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[178])))
	O = Fn9059(m, eM, eL+4884, eN, C, eO, eP, eQ)
	a = m.M
	if O != 0 {
		goto at
	}
	ab = C
E:
	cp = 526
	cq = m.G1
	cr = cq + 2241
	Fn8860(m, cq+21744, cp, cr)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cs <= 1073741823 {
		goto ae
	}
	d = b
	e = 0
	f = cr
	g = cp
	goto a
i:
	aw = b
	ax = 0
	ay = an
	goto A
p:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aG + 1
	an = cf
	goto i
q:
	dW = m.G11
	if l == dW {
		goto F
	}
	dX = m.G12
	if l == dX {
		goto F
	}
	dY = m.G5
	if l != dY {
		goto au
	}
F:
	dZ = m.G11
	bh = base.B2i32(l == dZ)
av:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if bh == 0 {
		goto aw
	}
	bk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[179])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[180])))
	if bl < 1 {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if d0 != 16 {
		goto H
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[180]))) = bn
	U = *(*int32)(unsafe.Add(a, uint32(bm+830996+bn<<2)+2592))
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = dr
	*(*int64)(unsafe.Add(a, uint32(U))) = dr
	d1 = m.Env.PyObject_Init(m, U, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, U)
	a = m.M
	A = U
ax:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 1
ay:
	eq = m.G2
	Y = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[174])))
	es = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[181])))
	et = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[176])))
	eu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[177])))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[178])))
	t = Fn9059(m, er, eq+4883, es, A, et, eu, ev)
	a = m.M
	if t != 0 {
		goto az
	}
	Z = A
I:
	bW = 524
	bX = m.G1
	bY = bX + 2241
	Fn8860(m, bX+21744, bW, bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		d = b
		e = u
		f = bY
		g = bW
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	ew = m.G1
	b1 = ew + 2241
	b2 = 524
	aF = 0
	if b0 == aF {
		F = b
		G = aF
		H = Z
		I = b1
		J = b2
		goto c
	}
	d = b
	e = aF
	f = b1
	g = b2
	goto a
J:
	dU = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb <= 1073741823 {
		goto aA
	}
	bc = 0
	d = bc
	e = bc
	f = dU + 2241
	g = 516
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	b = m.Env.PyObject_VectorcallMethod(m, dJ, c+64, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	u = 0
	dK = m.G1
	if b != 0 {
		goto aB
	}
	d = 0
	e = u
	f = dK + 2241
	g = 516
	goto a
aC:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto aD
	}
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, aZ, dG)
	a = m.M
	if dH == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a0 = Fn8866(m, aC)
	a = m.M
	if a0 == 0 {
		goto J
	}
	N = a0
	goto r
aE:
	if y == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
s:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
aF:
	aV = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[183])))
	aC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[184])))
	dB = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aC, dB)
	a = m.M
	if R == 0 {
		goto aC
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		N = R
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
	N = R
	goto r
y:
	if l2 != 1 {
		goto ab
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aj
	k = aj
	goto s
z:
	dv = m.G1
	dw = Fn8960(m, l3, l1+l2<<2, c+64, c+60, l2, aA, dv+58507)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if dw < 0 {
		goto aE
	}
	if l2 != 0 {
		k = y
		goto s
	}
	if y != 0 {
		k = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai + 58507
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ai + 89434
	dx = m.G13
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, ai+88888, c+32)
	a = m.M
	goto d
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aB
	goto z
aB:
	dL = m.Env.PyObject_Size(m, b)
	a = m.M
	dM = m.G1
	switch dL + 1 {
	case 0:
		d = b
		e = u
		f = dM + 2241
		g = 517
		goto a
	default:
	case 7:
		goto aI
	}
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 < 1073741824 {
		aG = a6
		goto p
	}
	an = a5
	goto i
aI:
	a7 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[183])))
	aD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[185])))
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aD, dO)
	a = m.M
	if S == 0 {
		goto aJ
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a8 {
		l = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a8 + 1
	l = S
	goto q
aJ:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto M
	}
	dP = m.G1
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, a9, dR)
	a = m.M
	if dS != 0 {
		goto aK
	}
	d = b
	e = u
	f = dP + 2241
	g = 519
	goto a
M:
	dT = m.G1
	ba = Fn8866(m, aD)
	a = m.M
	if ba != 0 {
		l = ba
		goto q
	}
	d = b
	e = u
	f = dT + 2241
	g = 519
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	bd = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	dV = m.G1
	be = dV + 2241
	bf = 516
	T = 0
	if bd == T {
		F = T
		G = T
		H = k
		I = be
		J = bf
		goto c
	}
	d = T
	e = T
	f = be
	g = bf
	goto a
au:
	bg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto av
	}
	P = l
	Q = 519
	goto g
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto N
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(ey)
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b5
	if ex == b5 {
		goto aL
	}
	ez = m.G1
	eA = m.G38
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	m.Env.PyErr_SetString(m, eB, ez+39158)
	a = m.M
	goto B
aw:
	bs = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[186])))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[187])))
	if bt < 1 {
		goto O
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if d3 != 16 {
		goto O
	}
	bu = m.G1
	bv = bt + -1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[187]))) = bv
	V = *(*int32)(unsafe.Add(a, uint32(bu+830996+bv<<2)+2664))
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(V))) = ds
	d4 = m.Env.PyObject_Init(m, V, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, V)
	a = m.M
	z = V
aM:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
aN:
	d6 = m.G2
	W = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[188])))
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[176])))
	ea = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[177])))
	eb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[178])))
	n = Fn9059(m, d7, d6+4882, d8, z, d9, ea, eb)
	a = m.M
	if n != 0 {
		goto aO
	}
	X = z
P:
	bB = 528
	bC = m.G1
	bD = bC + 2241
	Fn8860(m, bC+21744, bB, bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bE {
		d = b
		e = u
		f = bD
		g = bB
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	ec = m.G1
	bG = ec + 2241
	bH = 528
	aE = 0
	if bF == aE {
		F = b
		G = aE
		H = X
		I = bG
		J = bH
		goto c
	}
	d = b
	e = aE
	f = bG
	g = bH
	goto a
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bo = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if bo != 0 {
		A = bo
		goto ax
	}
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		Z = bp
		goto I
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	Z = br
	goto I
aO:
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(n)+60)))
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(ee)
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bK
	if ed == bK {
		goto aP
	}
	ef = m.G1
	eg = m.G38
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+39158)
	a = m.M
	P = n
	Q = 528
	goto g
O:
	d5 = *(*int32)(unsafe.Add(a, uint32(am)+152))
	bw = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if bw != 0 {
		z = bw
		goto aM
	}
	bx = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		X = bx
		goto P
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = by + 1
	X = bz
	goto P
aP:
	ei = m.G5
	ej = Fn8881(m, n, ei, c+64)
	a = m.M
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(ek)
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if o == 0 {
		P = n
		Q = 528
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	el = m.G11
	if o == el {
		goto S
	}
	em = m.G12
	if o == em {
		goto S
	}
	en = m.G5
	if o != en {
		goto aQ
	}
S:
	eo = m.G11
	bO = base.B2i32(o == eo)
aR:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if bO != 0 {
		goto aS
	}
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS < 1073741824 {
		aG = bS
		goto p
	}
	an = bR
	goto i
aQ:
	bN = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto aR
	}
	af = o
	ag = 528
	goto m
aS:
	bT = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[189])))
	bU = m.Env.PyBytes_Join(m, ep, b)
	a = m.M
	if bU != 0 {
		h = bU
		goto h
	}
	d = b
	e = 0
	f = bT + 2241
	g = 530
	goto a
aL:
	eC = m.G5
	eD = Fn8881(m, t, eC, c+64)
	a = m.M
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(b6)
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if p == b6 {
		goto B
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	eE = m.G11
	if p == eE {
		goto V
	}
	eF = m.G12
	if p == eF {
		goto V
	}
	eG = m.G5
	if p != eG {
		goto aT
	}
V:
	eH = m.G11
	ca = base.B2i32(p == eH)
aU:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	if ca != 0 {
		goto aq
	}
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= ce {
		an = cd
		goto i
	}
	aG = ce
	goto p
aT:
	b9 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto aU
	}
	af = p
	ag = 524
	goto m
at:
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[189])))
	ap = m.Env.PyBytes_Join(m, eS, O)
	a = m.M
	if ap != 0 {
		goto aV
	}
	af = O
	ag = 526
	goto m
D:
	eK = *(*int32)(unsafe.Add(a, uint32(ao)+152))
	ck = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, ao, 0)
	a = m.M
	if ck != 0 {
		C = ck
		goto ar
	}
	cl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		ab = cl
		goto E
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm + 1
	ab = cn
	goto E
aV:
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		h = ap
		goto h
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cw
	if cw != 0 {
		h = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = ap
	goto h
af:
	cx = 0
	goto ag
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cz + 1
aW:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cA {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cA + 1
aX:
	eV = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	aq = D
	i = eV
	j = aJ
	goto ak
C:
	e4 = m.G26
	e5 = m.Env.PyObject_VectorcallDict(m, e4, cC, int32(-2147483646), int32(0))
	a = m.M
	w = e5
	goto an
al:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+85)))
	if eZ&8 == 0 {
		goto C
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	cD = e0
	goto am
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+88))
	e7 = m.G38
	if ac == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e7)))
	if E != x {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 0
	at = ac
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cS {
		goto t
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cT
	if cT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	fi = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < cU {
		goto a0
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = cU + 1
a0:
	cV = *(*int32)(unsafe.Add(a, uint32(v)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aq
	if au == 0 {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cW {
		goto u
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cX
	if cX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto v
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	fk = m.G5
	if i != 0 {
		goto a1
	}
	q = b
	r = h
	s = fk
	goto b
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(cK <= 1073741823) {
		q = b
		r = h
		s = w
		goto b
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		q = b
		r = h
		s = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = b
	r = h
	s = w
	goto b
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	av = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aq
	if av == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	if j == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if w != 0 {
		goto a2
	}
	ad = 532
a3:
	if w != 0 {
		goto a4
	}
	ae = e6 + 2241
a5:
	if i != 0 {
		goto a6
	}
	d = b
	e = h
	f = ae
	g = ad
	goto a
aY:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(e8)+84))
	if cM&67108864 == 0 {
		goto a7
	}
	e9 = Fn8871(m, E, x)
	a = m.M
	aO = e9
Y:
	if aO == 0 {
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v)+88))
	as = fh
Z:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = cR
	if as == cR {
		goto t
	}
	at = as
	goto aZ
a7:
	fa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+84))
	if -1 < fb {
		goto k
	}
	if -1 < cM {
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if fc&1073741824 == 0 {
		goto k
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if fd&64 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if aL == 0 {
		goto a8
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if cN < 1 {
		goto j
	}
	aM = aL + 16
	cO = cN
a9:
	fe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fe == x {
		as = ac
		goto Z
	}
	cP = cO + -1
	if cP == 0 {
		goto j
	}
	aM = aM + 4
	cO = cP
	goto a9
k:
	fg = m.Env.PyErr_GivenExceptionMatches(m, E, x)
	a = m.M
	aO = fg
	goto Y
a8:
	aN = E
ba:
	if aN == 0 {
		goto bb
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aN)+128))
	if cQ != x {
		aN = cQ
		goto ba
	}
	as = ac
	goto Z
bb:
	ff = m.G18
	aO = base.B2i32(x == ff)
	goto Y
a1:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	fl = m.G5
	if !(c0 <= 1073741823) {
		q = b
		r = h
		s = fl
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	fm = m.G5
	if c1 != 0 {
		q = b
		r = h
		s = fm
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	fn = m.G5
	q = b
	r = h
	s = fn
	goto b
a2:
	ad = cx
	goto a3
a4:
	ae = 0
	goto a5
a6:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(c7 <= 1073741823) {
		d = b
		e = h
		f = ae
		g = ad
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c8
	if c8 == 0 {
		F = b
		G = h
		H = i
		I = ae
		J = ad
		goto c
	}
	d = b
	e = h
	f = ae
	g = ad
	goto a
ad:
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dd
	fq = m.G1
	de = fq + 2241
	df = 0
	if dd != 0 {
		d = b
		e = df
		f = de
		g = ag
		goto a
	}
	F = b
	G = df
	H = af
	I = de
	J = ag
	goto c
ac:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dh
	fs = m.G1
	di = fs + 2241
	dj = 0
	if dh != 0 {
		d = b
		e = dj
		f = di
		g = Q
		goto a
	}
	F = b
	G = dj
	H = P
	I = di
	J = Q
	goto c
}
func Fn10278(m *base.Module, l0 int32) int32 {
	a := m.M
	var df, d, dg, aV, dh, di, dj, aW, aX, Z, am, aY, aZ, a0, a1, a2 int32
	var a3, an, dk, dl, dm, dn, ao, a4, ap, a5, do, a6, aq, dp, a7, dq int32
	var a8, a9, ba, bb, bc, bd, be, ar, g, L, bf, bg, as, dr, ds, I int32
	var aa, t, dt, du, bh, bi, dv, bj, bk, at, N, dw, dx, au, ab, av int32
	var aw, ac, ad, ax, ay, ae, az, dy, dz, bl, bm, af, dA, ag, bn, bo int32
	var dB, bp, bq, aA, ah, br, dC, bs, bt, aB, aC, bu, bv, bw, bx, by int32
	var aD, o, bz, dD, dE, dF, bA, dG, bB, p, dH, bC, dI, bD, dJ, bE int32
	var dK, bF, dL, bG, dM, bH, dN, bI, dO, bJ, dP, bK, dQ, dR, bL, O int32
	var bM, bN, bO, bP, dS, dT, bQ, dU, dV, bR, dW, P, Q, bS, bT, bU int32
	var bV, bW, dX, bX, dY, dZ, aE, d0, bY, d1, d2, d3, aF, d4, d5, d6 int32
	var d7, aG, d8, d9, bZ, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var aH, J, b0, b1, el, em, en, b2, b3, aI, aJ, R, eo, ep, eq, er int32
	var u, es, b4, et, eu, ev, b5, b6, aK, S, ew, ex, ey, ez, v, eA int32
	var b7, eB, eC, eD, b8, b9, aL, aM, eE, ca, eF, e, w, eG, eH, eI int32
	var eJ, eK, eL, eM, cb, x, eN, eO, eP, cc, eQ, eR, cd, ce, cf, cg int32
	var ch, ai, T, eS, eT, eU, eV, s, eW, eX, eY, eZ, ci, e0, e1, cj int32
	var ck, cl, cm, aN, aO, U, e2, e3, e4, e5, y, cn, e6, z, co, cp int32
	var e7, e8, e9, cq, fa, fb, cr, cs, ct, cu, cv, fc, fd, cw, fe, A int32
	var ff, aP, cx, fg, fh, fi, cy, cz, cA, cB, fj, fk, cC, f, cD, aj int32
	var h, cE, cF, q, aQ, cG, fl, fm, r, fn, fo, cH, cI, fp, fq, B int32
	var fr, cJ, fs, ft, fu, cK, cL, cM, cN, cO, cP, cQ, cR, K, cS, cT int32
	var fv, fw, fx, cU, cV, C, D, E, cW, i, j, k, l, n, cX, cY int32
	var V, W, X, Y, cZ, c0, F, G, H, c1, c2, ak, c3, c4, c5, fy int32
	var fz, fA, aR, aS, c6, c7, c8, c9, b, c, fB, da, fC, fD, aT, db int32
	var al, fE, dc, dd, fF, fG, fH, fI, fJ, fK, de, aU int32
	_, _, _, _, _, _, _ = do, es, eA, eW, e6, ff, fr
	df = m.G0
	d = df - 256
	m.G0 = d
	dg = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[190])))
	if aV == 0 {
		goto I
	}
	if aV != l0 {
		goto J
	}
	aU = 0
i:
	m.G0 = d + 256
	return aU
I:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aW {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW + 1
K:
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[190]))) = l0
	Z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[191]))) = Z
	am = 0
	if Z != 0 {
		goto L
	}
	b = am
	c = 1
a:
	fB = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[190])))
	if da == 0 {
		goto M
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[191])))
	if b^1|base.B2i32(fD == 0) != 0 {
		al = da
		goto N
	}
	aT = m.G1
	Fn10295(m, aT+31447, c, aT+1741)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[190])))
	if db == 0 {
		goto d
	}
	al = db
N:
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[190]))) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d:
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[190])))
	if fK != 0 {
		goto O
	}
	de = -1
P:
	aU = de
	goto i
J:
	dh = m.G1
	di = m.G6
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+86394)
	a = m.M
	aU = -1
	goto i
L:
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aY {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY + 1
Q:
	aZ = m.G1
	a0 = m.Env.PyImport_AddModuleRef(m, aZ+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[192]))) = a0
	if a0 == 0 {
		b = am
		c = 1
		goto a
	}
	a1 = m.G1
	a2 = m.Env.PyImport_AddModuleRef(m, a1+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[193]))) = a2
	if a2 == 0 {
		b = am
		c = 1
		goto a
	}
	a3 = 0
	an = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[190])))
	dl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[192])))
	dm = m.Env.PyObject_SetAttrString(m, dk, an+71284, dl)
	a = m.M
	if !(a3 <= dm) {
		b = a3
		c = 1
		goto a
	}
	dn = m.G7
	ao = *(*int32)(unsafe.Add(a, uint32(dn)))
	if ao&-65536 == 51314688 {
		goto R
	}
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ao) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ao)>>(uint(a4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap + 31452
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap + 38923
	a5 = d + 48
	do = m.Env.PyOS_snprintf(m, a5, int32(200), ap+58098, d+a4)
	a = m.M
	a6 = 1
	aq = 0
	dp = m.Env.PyErr_WarnEx(m, aq, a5, a6)
	a = m.M
	if dp < aq {
		b = aq
		c = a6
		goto a
	}
R:
	a7 = 0
	dq = m.G1
	a8 = m.Env.PyTuple_New(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[194]))) = a8
	if a8 == 0 {
		b = a7
		c = 1
		goto a
	}
	a9 = 0
	ba = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, ba+89434, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[195]))) = bb
	if bb == 0 {
		b = a9
		c = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, bd+89434, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[196]))) = be
	if be == 0 {
		b = bc
		c = 1
		goto a
	}
	ar = 0
	g = m.Env.PyBytes_FromStringAndSize(m, ar, int32(1861))
	a = m.M
	if g == ar {
		b = ar
		c = 1
		goto a
	}
	L = g + 16
	bf = 0
	bg = bf
	as = bf
S:
	dr = m.G1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+590960+as))))
	I = bg
	aa = ds | 65280
	t = as + 1
T:
	if aa&1 == 0 {
		goto U
	}
	dt = m.G1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt+590960+t))))
	*(*uint8)(unsafe.Add(a, uint32(L+I))) = uint8(du)
	bh = 1
	ac = I + bh
	ad = t + bh
V:
	if 1861 <= uint32(ac) {
		goto W
	}
	if aa&512 == 0 {
		bg = ac
		as = ad
		goto S
	}
	I = ac
	aa = int32(uint32(aa) >> 1)
	t = ad
	goto T
W:
	if ad != 1536 {
		goto X
	}
	ax = 0
	ay = ax
	ae = ax
	az = ax
Y:
	dy = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+590448+ae))))
	bl = dz & 63
	bm = 0
	af = m.Env.PyUnicode_DecodeUTF8(m, L+ay, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = af
	if af == bm {
		ag = af
		goto j
	}
	if uint32(az) < 17 {
		ag = af
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ag = dA
j:
	if ag != 0 {
		goto Z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	b = 0
	c = 1
	goto a
U:
	bi = t + 2
	dv = m.G1
	bj = dv + 590960 + t
	bk = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	at = bk & 255
	N = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	if bk <= -1 {
		goto aa
	}
	au = bi
	ab = N
	av = at
l:
	aw = ab + 3
	if aw == 0 {
		goto ab
	}
	base.MemoryCopy(m, L+I, L+(I-(av+ab))+-3, aw)
ab:
	ac = aw + I
	ad = au
	goto V
aa:
	if !(base.I32_extend8_s(N) < 0) {
		au = bi
		ab = N & 31
		av = N<<2&384 + at
		goto l
	}
	dw = m.G1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+590960+t+2))))
	au = t + 3
	ab = dx
	av = N<<7&16256 + at
	goto l
m:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = c8
	c = c9
	goto a
X:
	fy = m.G1
	fz = m.G6
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+57320)
	a = m.M
	aR = 0
	aS = 1
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		b = aR
		c = aS
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		b = aR
		c = aS
		goto a
	}
	c8 = aR
	c9 = aS
	goto m
ac:
	aA = bp
	ah = -40
ad:
	br = m.G1
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(br+590912+ah+40))))
	bs = dC & 511
	bt = m.Env.PyBytes_FromStringAndSize(m, L+aA, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br+844788+ah+648))) = bt
	if bt != 0 {
		goto ae
	}
	aB = 0
	aC = 1
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		b = aB
		c = aC
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv == 0 {
		c8 = aB
		c9 = aC
		goto m
	}
	b = aB
	c = aC
	goto a
Z:
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB+844788+ae+144))) = ag
	bp = ay + bl
	bq = az + 1
	if bq != 116 {
		ay = bp
		ae = ae + 4
		az = bq
		goto Y
	}
	goto ac
af:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aD = 144
ag:
	o = 0
	bz = 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD+844788+aD)))
	dF = m.Env.PyObject_Hash(m, dE)
	a = m.M
	if dF == -1 {
		b = o
		c = bz
		goto a
	}
	bA = aD + 4
	if bA != 648 {
		aD = bA
		goto ag
	}
	dG = m.G1
	bB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[197]))) = bB
	if bB == 0 {
		b = o
		c = bz
		goto a
	}
	p = 1
	dH = m.G1
	bC = m.Env.PyLong_FromLong(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[198]))) = bC
	if bC == 0 {
		b = o
		c = p
		goto a
	}
	dI = m.G1
	bD = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[199]))) = bD
	if bD == 0 {
		b = o
		c = p
		goto a
	}
	dJ = m.G1
	bE = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[200]))) = bE
	if bE == 0 {
		b = o
		c = p
		goto a
	}
	dK = m.G1
	bF = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[201]))) = bF
	if bF == 0 {
		b = o
		c = p
		goto a
	}
	dL = m.G1
	bG = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[202]))) = bG
	if bG == 0 {
		b = o
		c = p
		goto a
	}
	dM = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[203]))) = bH
	if bH == 0 {
		b = o
		c = p
		goto a
	}
	dN = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[204]))) = bI
	if bI == 0 {
		b = o
		c = p
		goto a
	}
	dO = m.G1
	bJ = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[205]))) = bJ
	if bJ == 0 {
		b = o
		c = p
		goto a
	}
	dP = m.G1
	bK = m.Env.PyLong_FromLong(m, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[206]))) = bK
	if bK == 0 {
		b = o
		c = p
		goto a
	}
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		goto b
	}
	dR = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dR
	bL = 1
	O = m.Env.PyTuple_Pack(m, bL, d)
	a = m.M
	if O == 0 {
		goto ah
	}
	bM = m.G1
	bN = Fn10279(m, 0, bM+749232, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[207]))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		bQ = bN
		goto ai
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[207])))
	bQ = dT
ai:
	if bQ != 0 {
		goto o
	}
ah:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto o
	}
	b = 1
	c = bL
	goto a
ae:
	bw = ah + 4
	if bw != 0 {
		aA = aA + bs
		ah = bw
		goto ad
	}
	goto af
b:
	c5 = 1
	b = c5
	c = c5
	goto a
o:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV != 0 {
		goto b
	}
	bR = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bR == 0 {
		goto f
	}
	dW = m.G1
	P = m.Env.PyUnicode_FromStringAndSize(m, dW+80167, int32(9))
	a = m.M
	if P == 0 {
		goto f
	}
	Q = m.Env.PyObject_GetItem(m, bR, P)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if Q == 0 {
		goto f
	}
	bU = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if bU == -1 {
		goto f
	}
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[208]))) = bU
ak:
	aE = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[207])))
	bY = Fn10279(m, d0, aE+749320, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[209]))) = bY
	if bY != 0 {
		goto al
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		goto b
	}
al:
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[210])))
	if d3 == 0 {
		goto am
	}
	aF = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[190])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[211])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[212])))
	d7 = m.Env.PyObject_SetAttr(m, d4, d5, d6)
	a = m.M
	if d7 < 0 {
		goto b
	}
am:
	aG = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aG == 0 {
		goto b
	}
	d8 = m.G1
	d9 = m.Env.PyDict_GetItemString(m, aG, d8+31452)
	a = m.M
	if d9 != 0 {
		goto an
	}
	bZ = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[190])))
	eb = m.Env.PyDict_SetItemString(m, aG, bZ+31452, ea)
	a = m.M
	if eb < 0 {
		goto b
	}
an:
	ec = Fn10280(m)
	a = m.M
	if ec < 0 {
		goto b
	}
	ed = Fn10281(m)
	a = m.M
	if ed < 0 {
		goto b
	}
	ee = Fn10282(m)
	a = m.M
	if ee < 0 {
		goto b
	}
	ef = Fn10283(m)
	a = m.M
	if ef < 0 {
		goto b
	}
	eg = Fn10284(m)
	a = m.M
	if eg < 0 {
		goto b
	}
	eh = Fn10285(m)
	a = m.M
	if eh < 0 {
		goto b
	}
	ei = Fn10286(m)
	a = m.M
	if ei < 0 {
		goto b
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[213])))
	aH = 0
	J = Fn10287(m, ek, aH, aH)
	a = m.M
	if J == aH {
		goto b
	}
	b0 = 0
	b1 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[191])))
	em = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[213])))
	en = m.Env.PyDict_SetItem(m, el, em, J)
	a = m.M
	if b0 <= en {
		goto ao
	}
	C = J
	D = 1
	E = b0
e:
	cW = 0
	i = C
	j = cW
	k = D
	l = E
	n = cW
c:
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto r
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cY
	if cY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if l == 0 {
		F = j
		G = k
		H = n
		goto g
	}
	V = j
	W = k
	X = l
	Y = n
s:
	cZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cZ {
		F = V
		G = W
		H = Y
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c0
	if c0 != 0 {
		F = V
		G = W
		H = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = V
	G = W
	H = Y
g:
	if F == 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto h
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c2
	if c2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ak = 1
	if H == 0 {
		b = ak
		c = G
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		b = ak
		c = G
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		b = ak
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	b = ak
	c = G
	goto a
f:
	bX = 1
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[208]))) = bX
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto ak
	}
	b = 1
	c = bX
	goto a
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	aI = 1
	aJ = 0
	R = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[214])))
	ep = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[215])))
	eq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[191])))
	er = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[216])))
	u = Fn10288(m, R+749168, aJ, eo, aJ, ep, eq, er)
	a = m.M
	if u == 0 {
		b = aI
		c = 4
		goto a
	}
	es = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	b4 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[191])))
	eu = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[214])))
	ev = m.Env.PyDict_SetItem(m, et, eu, u)
	a = m.M
	if !(0 <= ev) {
		C = u
		D = 4
		E = aJ
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aK = 0
	S = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[217])))
	ex = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[215])))
	ey = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[218])))
	v = Fn10288(m, S+749184, aK, ew, aK, ex, ey, ez)
	a = m.M
	if v == 0 {
		b = aI
		c = 32
		goto a
	}
	eA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	b7 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[191])))
	eC = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[217])))
	eD = m.Env.PyDict_SetItem(m, eB, eC, v)
	a = m.M
	if !(0 <= eD) {
		C = v
		D = 32
		E = aK
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	aL = 0
	aM = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[194])))
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[219])))
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[215])))
	e = Fn10289(m, aL, eE, ca, ca, eF, aL)
	a = m.M
	if e == 0 {
		b = aI
		c = 135
		goto a
	}
	w = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = eM
	cb = 136
	x = Fn10290(m, d+48, 7)
	a = m.M
	if x == 0 {
		C = e
		D = cb
		E = aL
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eO = m.G9
	eP = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[227])))
	if eN != eO {
		goto ap
	}
	eQ = m.Env.PyDict_SetItem(m, e, cc, x)
	a = m.M
	cd = eQ
aq:
	ce = 0
	if ce <= cd {
		goto ar
	}
	i = e
	j = ce
	k = cb
	l = x
	n = 0
	goto c
ap:
	eR = m.Env.PyObject_SetItem(m, e, cc, x)
	a = m.M
	cd = eR
	goto aq
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto w
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	ch = 146
	ai = 0
	T = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[228])))
	eT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[215])))
	eU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[191])))
	eV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[229])))
	s = Fn10288(m, T+749200, ai, eS, ai, eT, eU, eV)
	a = m.M
	if s == ai {
		C = e
		D = ch
		E = ai
		goto e
	}
	eW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eY = m.G9
	eZ = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[230])))
	if eX != eY {
		goto as
	}
	e0 = m.Env.PyDict_SetItem(m, e, ci, s)
	a = m.M
	cj = e0
at:
	ck = 0
	if ck <= cj {
		goto au
	}
	i = e
	j = ck
	k = ch
	l = s
	n = 0
	goto c
as:
	e1 = m.Env.PyObject_SetItem(m, e, ci, s)
	a = m.M
	cj = e1
	goto at
au:
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aN = 150
	aO = 0
	U = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[231])))
	e3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[215])))
	e4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
	e5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[232])))
	y = Fn10288(m, U+749216, 2, e2, aO, e3, e4, e5)
	a = m.M
	if y == 0 {
		cn = 0
		i = e
		j = aO
		k = aN
		l = cn
		n = cn
		goto c
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	z = Fn10291(m, y)
	a = m.M
	if z == 0 {
		i = e
		j = aO
		k = aN
		l = y
		n = 0
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e8 = m.G9
	e9 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[233])))
	if e7 != e8 {
		goto av
	}
	fa = m.Env.PyDict_SetItem(m, e, cq, z)
	a = m.M
	cr = fa
aw:
	cs = 0
	if cs <= cr {
		goto ax
	}
	i = e
	j = z
	k = aN
	l = cs
	n = 0
	goto c
av:
	fb = m.Env.PyObject_SetItem(m, e, cq, z)
	a = m.M
	cr = fb
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	cv = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[194])))
	fd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[219])))
	cw = 135
	fe = m.G8
	A = Fn10292(m, fe, fd, fc, e)
	a = m.M
	if A == 0 {
		C = e
		D = cw
		E = 0
		goto e
	}
	ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	aP = 0
	cx = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[191])))
	fh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[219])))
	fi = m.Env.PyDict_SetItem(m, fg, fh, A)
	a = m.M
	if !(aP <= fi) {
		i = e
		j = A
		k = cw
		l = 0
		n = aP
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	fj = m.G46
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fk
	cC = 1
	f = m.Env.PyTuple_FromArray(m, d+48, cC)
	a = m.M
	if f == 0 {
		b = cC
		c = 171
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cD + 1
ay:
	aj = 171
	h = Fn10293(m, f)
	a = m.M
	if h == 0 {
		i = f
		j = f
		k = aj
		l = 0
		n = aP
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	q = Fn10294(m, h)
	a = m.M
	if q == 0 {
		C = f
		D = aj
		E = h
		goto e
	}
	aQ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[234])))
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[215])))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[235])))
	r = Fn10289(m, q, h, cG, cG, fl, fm)
	a = m.M
	if r == 0 {
		i = f
		j = q
		k = aj
		l = h
		n = 0
		goto c
	}
	if h == f {
		goto az
	}
	fn = m.G1
	fo = m.Env.PyDict_SetItemString(m, r, fn+71720, f)
	a = m.M
	if fo < 0 {
		i = f
		j = q
		k = aj
		l = h
		n = r
		goto c
	}
az:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto D
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[234])))
	B = Fn10292(m, q, fq, h, r)
	a = m.M
	if B == 0 {
		V = q
		W = 171
		X = h
		Y = r
		goto s
	}
	fr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	cJ = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[191])))
	ft = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[234])))
	fu = m.Env.PyDict_SetItem(m, fs, ft, B)
	a = m.M
	if !(0 <= fu) {
		i = B
		j = q
		k = 171
		l = h
		n = r
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto E
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto G
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto H
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		goto b
	}
	cS = 0
	cT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[191])))
	fw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[236])))
	fx = m.Env.PyDict_SetItem(m, fv, fw, K)
	a = m.M
	if !(cS <= fx) {
		V = cS
		W = 1
		X = K
		Y = 0
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cU {
		goto d
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cV
	if cV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
M:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF != 0 {
		goto d
	}
	fG = m.G1
	fH = m.G3
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	m.Env.PyErr_SetString(m, fI, fG+31447)
	a = m.M
	goto d
O:
	de = 0
	goto P
}
