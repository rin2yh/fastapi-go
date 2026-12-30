//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p29"
	"unsafe"
)

func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, b, bs, d2, am, bt, aW, bu, aX, bv, aY, d3, d4, aZ, bw, a0 int32
	var bx, an, d5, d6, d7, a1, d8, d9, by, a2, a3, bz, ea, bA, bB, a4 int32
	var I, J, eb, ec, ed, ee, bC, d, i, bD, bE, ef, eg, R, S, bF int32
	var bG, a5, a6, bH, bI, o, ao, ap, y, bJ, e, bK, bL, bM, bN, bO int32
	var bP, eh, ei, bQ, bR, aq, bS, ej, bT, a7, bU, bV, T, ek, el, em int32
	var en, a8, bW, bX, bY, eo, ep, eq, ar, bZ, a9, b0, b1, b2, ba, U int32
	var V, b3, b4, j, b5, b6, er, bb, p, W, b7, es, et, b8, b9, ca int32
	var cb, cc, cd, q, z, bc, g, ce, cf, cg, c, bd, ch, be, n, bf int32
	var h, bg, ci, as, cj, eu, ev, at, ck, cl, cm, cn, co, cp, cq, ew int32
	var ex, X, Y, cr, cs, bh, bi, ct, cu, r, au, A, av, cv, f, cw int32
	var cx, cy, cz, cA, ey, ez, cB, cC, aw, cD, eA, cE, bj, cF, cG, Z int32
	var eB, eC, eD, eE, cH, cI, cJ, eF, eG, eH, ax, cK, bk, cL, cM, cN int32
	var bl, aa, ab, cO, cP, k, cQ, cR, eI, bm, s, ac, eJ, eK, cS, cT int32
	var cU, cV, cW, B, K, cX, cY, cZ, c0, c1, c2, c3, c4, c5, eL, ay int32
	var az, aA, aB, aC, c6, c7, c8, c9, da, db, aD, dc, dd, de, df, dg int32
	var dh, di, bn, dj, eM, dk, bo, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, eN, eO, eP, aE, aF, aG, aH, aI, aJ, dv, aK, ad, ae, af, ag int32
	var ah, ai, dw, dx, dy, dz, bp, bq, dA, aL, aM, aN, aO, aP, aQ, dB int32
	var dC, dD, dE, dF, dG, dH, dI, t, u, v, w, C, dJ, br, L, N int32
	var O, P, Q, dK, dL, D, E, F, G, dM, dN, dO, dP, x, l, H int32
	var dQ, dR, aR, dS, dT, aS, dU, dV, aj, aT, eQ, eR, eS, aU, dW, dX int32
	var aV, dY, dZ, d0, ak, al int32
	var eT int64
	_, _, _, _, _, _, _ = d7, en, eq, eE, eH, eP, eS
	d1 = m.G0
	b = d1 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	bs = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2
	eT = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eT
	if l3 == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto c
	}
	if am == 0 {
		goto w
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto x
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 53622
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 27635
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, an+124861, b+80)
	a = m.M
d:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aV == 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
k:
	d0 = m.G1
	Fn3936(m, d0+53608, 22, d0+2454)
	a = m.M
	ak = 0
	al = b
e:
	m.G0 = al + 160
	return ak
c:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU == 0 {
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dW {
		goto d
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dX
	if dX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT + 53622
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT + 27635
	eQ = m.G15
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aT+124861, b+112)
	a = m.M
	goto c
ag:
	aj = I + 2
	goto b
ah:
	aj = I + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eg = m.G12
	if ef == eg {
		goto ak
	}
	o = 0
	ao = -2147483647
	ap = b + 140
	y = d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	bJ = 0
	e = Fn3935(m, y, ap, ao, bJ)
	a = m.M
	if o == bJ {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if e != 0 {
		goto al
	}
	bO = m.G1
	Fn3936(m, bO+53608, 28, bO+2454)
	a = m.M
	x = 0
	l = b
	H = i
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dQ {
		goto z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dR
	if dR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+152))
	if aR == 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dS {
		goto n
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dT
	if dT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if aS == 0 {
		ak = x
		al = l
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		ak = x
		al = l
		goto e
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		ak = x
		al = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ak = x
	al = l
	goto e
A:
	by = (2 - l2) & 3
	if by == 0 {
		a4 = l2
		goto am
	}
	a2 = l2
	a3 = b + 152 + l2<<2
	bz = by
an:
	ea = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ea == 0 {
		aj = a2
		goto b
	}
	bA = a2 + 1
	bB = bz + -1
	if bB != 0 {
		a2 = bA
		a3 = a3 + 4
		bz = bB
		goto an
	}
	a4 = bA
am:
	if uint32(l2+1) < 3 {
		goto f
	}
	I = a4
	J = b + 152 + a4<<2
ao:
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if eb == 0 {
		aj = I
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ec != 0 {
		goto ap
	}
	aj = I + 1
	goto b
ad:
	a1 = 0
	d8 = m.G1
	d9 = Fn4020(m, l3, bt, b+136, a1, b+152, l2, am, d8+53622, a1)
	a = m.M
	if d9 < a1 {
		goto c
	}
	goto A
w:
	if l2 != 2 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bx + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	goto f
x:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bv + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = 0
	d3 = m.G1
	d4 = Fn4020(m, l3, bt, b+136, aY, b+152, l2, am, d3+53622, aY)
	a = m.M
	if d4 < aY {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	goto x
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if ed == 0 {
		goto ag
	}
	ee = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if ee == 0 {
		goto ah
	}
	bC = I + 4
	if bC != 2 {
		I = bC
		J = J + 16
		goto ao
	}
	goto f
ak:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bF + 1
au:
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG + 1
av:
	a5 = 2
	a6 = b + 136
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		o = S
		ao = a5
		ap = a6
		y = R
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		o = S
		ao = a5
		ap = a6
		y = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = S
	ao = a5
	ap = a6
	y = R
	goto l
al:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eh = m.G13
	if bP == eh {
		goto aw
	}
	ei = m.G14
	if bP != ei {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bQ != 2 {
		T = bQ
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bS {
		bT = bR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bS + 1
	ej = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = ej
ay:
	a7 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if bU <= 1073741823 {
		b1 = bU
		b2 = aq
		ba = a7
		goto C
	}
	U = aq
	V = a7
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		q = U
		z = V
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 == 0 {
		cb = U
		cc = e
		cd = V
		goto E
	}
	q = U
	z = V
h:
	bc = 0
	g = m.Env.PyList_New(m, bc)
	a = m.M
	if g == bc {
		goto az
	}
	ce = 30
	cf = Fn4022(m, i, q)
	a = m.M
	if 0 <= cf {
		goto aA
	}
	az = z
	aA = q
	aB = i
	aC = ce
o:
	c6 = m.G1
	Fn3936(m, c6+53608, aC, c6+2454)
	a = m.M
	L = 0
	N = az
	O = aA
	P = g
	Q = aB
p:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		D = L
		E = N
		F = P
		G = Q
		goto q
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		D = L
		E = N
		F = P
		G = Q
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = L
	E = N
	F = P
	G = Q
q:
	if E == 0 {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dM {
		goto r
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dN
	if dN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if F == 0 {
		x = D
		l = b
		H = G
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		x = D
		l = b
		H = G
		goto g
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		x = D
		l = b
		H = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = D
	l = b
	H = G
	goto g
a:
	dJ = m.G1
	Fn3936(m, dJ+53608, C, dJ+2454)
	a = m.M
	br = 0
	if u == br {
		D = br
		E = t
		F = v
		G = w
		goto q
	}
	L = br
	N = t
	O = u
	P = v
	Q = w
	goto p
F:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	t = dE
	u = dF
	v = dG
	w = dH
	C = dI
	goto a
G:
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		t = aM
		u = aN
		v = aO
		w = aP
		C = aQ
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		t = aM
		u = aN
		v = aO
		w = aP
		C = aQ
		goto a
	}
	dD = aL
	dE = aM
	dF = aN
	dG = aO
	dH = aP
	dI = aQ
	goto F
s:
	dA = 0
	aL = e
	aM = dA
	aN = bp
	aO = dA
	aP = i
	aQ = bq
	goto G
H:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
I:
	if ad == 0 {
		t = ae
		u = af
		v = ag
		w = ah
		C = ai
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dy {
		t = ae
		u = af
		v = ag
		w = ah
		C = ai
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dz
	if dz != 0 {
		t = ae
		u = af
		v = ag
		w = ah
		C = ai
		goto a
	}
	dD = ad
	dE = ae
	dF = af
	dG = ag
	dH = ah
	dI = ai
	goto F
t:
	dv = 0
	if aE == dv {
		t = aF
		u = aG
		v = aH
		w = aI
		C = aJ
		goto a
	}
	aK = aE
	ad = dv
	ae = aF
	af = aG
	ag = aH
	ah = aI
	ai = aJ
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	dt = m.G1
	if dm != 0 {
		goto aB
	}
	du = 125320
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt + du
	eN = m.G9
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, dt+53039, b+32)
	a = m.M
	aE = dl
	aF = dn
	aG = do
	aH = dp
	aI = dq
	aJ = ds
	goto t
K:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bn = 0
	dj = 28
	eM = Fn4023(m)
	a = m.M
	if eM == bn {
		goto aD
	}
	dk = 0
	aE = p
	aF = dk
	aG = dk
	aH = bn
	aI = i
	aJ = dj
	goto t
M:
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
N:
	aK = c8
	ad = dd
	ae = c9
	af = c7
	ag = da
	ah = db
	ai = dc
	goto H
E:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	q = cb
	z = cd
	goto h
aE:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(er)+112))
	p = m.T0[bb].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if p != 0 {
		goto aF
	}
	dg = 0
	goto K
P:
	bp = 0
	bq = 28
	goto s
ax:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto aE
	}
	goto P
C:
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
	U = b2
	V = ba
	goto D
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bZ + 1
aH:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= b0 {
		U = ar
		V = a9
		goto D
	}
	b1 = b0
	b2 = ar
	ba = a9
	goto C
B:
	if T < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ek = m.G1
	el = m.G9
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+124945, b+48)
	a = m.M
	goto P
aw:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bV == 2 {
		goto aG
	}
	T = bV
	goto B
aI:
	a8 = 0
	bW = 28
	if T < a8 {
		bp = a8
		bq = bW
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bX = m.G1
	if T != 0 {
		goto aJ
	}
	bY = 27635
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX + bY
	eo = m.G9
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, bX+53039, b+64)
	a = m.M
	bp = a8
	bq = bW
	goto s
aJ:
	bY = 125320
	goto aK
aF:
	W = m.T0[bb].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if W == 0 {
		dg = 1
		goto K
	}
	b7 = 0
	es = m.T0[bb].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	et = Fn4021(m, es)
	a = m.M
	if !(b7 <= et) {
		b8 = 0
		c7 = b8
		c8 = p
		c9 = b8
		da = b7
		db = i
		aD = W
		dc = 28
		dd = j
		goto M
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		q = p
		z = W
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		q = p
		z = W
		goto h
	}
	cb = p
	cc = j
	cd = W
	goto E
aA:
	bd = q
	be = cf
	bf = i
	bg = z
	c = bd
	ch = be
	n = bf
	h = bg
aL:
	if ch == 0 {
		goto aM
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ci <= as {
		goto Q
	}
	if as <= ci>>1 {
		goto Q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cj + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as + 1
	eu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eu+as<<2))) = h
aO:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aP:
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
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
aQ:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ex = m.G12
	if ew == ex {
		goto aR
	}
	r = 0
	au = -2147483647
	A = d
	av = b + 140
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	cv = 0
	f = Fn3935(m, A, av, au, cv)
	a = m.M
	if r == cv {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if f != 0 {
		goto aS
	}
	az = h
	aA = c
	aB = c
	aC = 33
	goto o
az:
	cg = m.G1
	Fn3936(m, cg+53608, 29, cg+2454)
	a = m.M
	L = bc
	N = z
	O = q
	P = 0
	Q = i
	goto p
i:
	aL = f
	aM = h
	aN = c
	aO = g
	aP = c
	aQ = ay
	goto G
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	c5 = 33
	eL = Fn4023(m)
	a = m.M
	if eL == 0 {
		goto aT
	}
	aE = s
	aF = h
	aG = c
	aH = g
	aI = c
	aJ = c5
	goto t
aU:
	az = K
	aA = B
	aB = c
	aC = ce
	goto o
V:
	az = h
	aA = c
	aB = n
	aC = cm
	goto o
aM:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at != 0 {
		goto aV
	}
	cm = 34
	goto V
Q:
	ev = m.Env.PyList_Append(m, g, h)
	a = m.M
	if ev != -1 {
		goto aO
	}
	cm = 31
	goto V
aV:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ck + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = n
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cl + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = g
	L = at
	N = h
	O = c
	P = g
	Q = n
	goto p
aR:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cs + 1
aZ:
	bh = 2
	bi = b + 136
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		r = Y
		au = bh
		A = X
		av = bi
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		r = Y
		au = bh
		A = X
		av = bi
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = Y
	au = bh
	A = X
	av = bi
	goto u
aS:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ey = m.G13
	if cA == ey {
		goto a0
	}
	ez = m.G14
	if cA != ez {
		goto a1
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cB != 2 {
		Z = cB
		goto W
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		cE = cC
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cD + 1
	eA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = eA
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cF <= 1073741823 {
		cM = aw
		cN = cF
		bl = bj
		goto X
	}
	aa = aw
	ab = bj
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		B = aa
		K = ab
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP == 0 {
		cU = aa
		cV = f
		cW = ab
		goto Z
	}
	B = aa
	K = ab
j:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto aa
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		goto ab
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	c1 = Fn4022(m, c, B)
	a = m.M
	if 0 <= c1 {
		bd = B
		be = c1
		bf = c
		bg = K
		c = bd
		ch = be
		n = bf
		h = bg
		goto aL
	}
	goto aU
Z:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	B = cU
	K = cW
	goto j
a1:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto a3
	}
	ay = 33
	goto i
X:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cN + 1
	aa = cM
	ab = bl
	goto Y
a4:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cK + 1
a5:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741824 <= cL {
		aa = ax
		ab = bk
		goto Y
	}
	cM = ax
	cN = cL
	bl = bk
	goto X
W:
	if Z < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eB = m.G1
	eC = m.G9
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, eB+124945, b)
	a = m.M
	ay = 33
	goto i
a0:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cG == 2 {
		goto a4
	}
	Z = cG
	goto W
a6:
	cH = 33
	if Z < 0 {
		ay = cH
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	cI = m.G1
	if Z != 0 {
		goto a7
	}
	cJ = 27635
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI + cJ
	eF = m.G9
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cI+53039, b+16)
	a = m.M
	ay = cH
	goto i
a7:
	cJ = 125320
	goto a8
a3:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto ac
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eI)+112))
	s = m.T0[bm].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if s == 0 {
		c2 = 0
		goto T
	}
	ac = m.T0[bm].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ac == 0 {
		c2 = 1
		goto T
	}
	eJ = m.T0[bm].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eK = Fn4021(m, eJ)
	a = m.M
	if !(0 <= eK) {
		c7 = c
		c8 = s
		c9 = h
		da = g
		db = c
		aD = ac
		dc = 33
		dd = k
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cS {
		B = s
		K = ac
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cT
	if cT != 0 {
		B = s
		K = ac
		goto j
	}
	cU = s
	cV = k
	cW = ac
	goto Z
aT:
	dl = s
	dm = base.B2i32(s == 0)
	dn = h
	do = c
	dp = g
	dq = c
	dr = c2
	ds = c5
	goto J
aD:
	bo = 0
	dl = p
	dm = base.B2i32(p == bo)
	dn = bo
	do = bo
	dp = bn
	dq = i
	dr = dg
	ds = dj
	goto J
aB:
	du = 27635
	goto aC
}
func Fn5575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, qF, b, gq, gr, gs, qG, d1, qH, bQ, gt, gu, qI, qJ, qK, gv int32
	var d2, cD, qL, qM, bu, d3, gw, gx, d4, d5, d6, gy, gz, cE, aY, cF int32
	var gA, qN, d, gB, gC, d7, d8, gD, gE, d9, aa, g, ac, qO, qP, qQ int32
	var qR, gF, gG, gH, ea, gI, gJ, gK, qS, eb, qT, bR, gL, gM, qU, qV int32
	var qW, gN, aN, qX, qY, cG, ec, gO, gP, gQ, gR, bS, gS, gT, gU, gV int32
	var qZ, cH, gW, gX, gY, gZ, g0, bT, g1, bv, g2, g3, cI, q0, cJ, r int32
	var g4, q1, g5, q2, g6, q3, q4, h, ad, ed, q5, g7, q6, g8, q7, q8 int32
	var bw, g9, ha, q9, ra, rb, ax, cK, hb, hc, ee, hd, he, hf, rc, rd int32
	var hg, hh, cL, re, hi, ae, ef, hj, hk, bU, eg, ay, u, i, j, k int32
	var l, n, o, p, q, rf, rg, hl, cM, rh, eh, hm, ei, hn, ej, ho int32
	var cN, ri, ek, hp, rj, rk, rl, hq, hr, rm, rn, ro, rp, hs, ht, hu int32
	var rq, hv, ag, hw, hx, rr, aZ, hy, hz, hA, rs, hB, rt, ru, hC, hD int32
	var cO, hE, hF, rv, bV, hG, hH, hI, hJ, a0, rw, hK, rx, hL, ry, rz int32
	var ah, hM, rA, rB, rC, rD, hN, hO, hP, hQ, hR, hS, rE, el, rF, cP int32
	var hT, hU, rG, rH, rI, hV, hW, em, rJ, rK, hX, rL, rM, a1, hY, en int32
	var rN, rO, eo, ep, hZ, h0, eq, er, es, h1, h2, cQ, cR, rP, rQ, bc int32
	var h3, rR, cS, cT, h4, h5, h6, h7, h8, h9, et, ia, ib, ic, id, ie int32
	var ig, cU, ab, ih, ii, eu, ij, rS, ev, rT, bW, ik, il, rU, rV, rW int32
	var im, ew, bd, rX, in, rY, io, rZ, r0, ex, ip, iq, ey, r1, r2, ez int32
	var eA, ir, is, eB, eC, eD, it, iu, cV, cW, r3, r4, az, cX, iv, iw int32
	var eE, ix, iy, eF, r5, r6, r7, r8, iz, iA, iB, iC, iD, iE, iF, r9 int32
	var iG, sa, sb, iH, aO, cY, iI, iJ, af, sc, iK, iL, be, sd, iM, iN int32
	var se, sf, iO, A, iP, sg, iQ, iR, bf, iS, iT, iU, cZ, sh, bg, iV int32
	var si, eG, c0, iW, iX, iY, iZ, bX, i0, i1, i2, sj, sk, c1, i3, i4 int32
	var i5, i6, i7, c2, i8, i9, ja, jb, c3, sl, eH, bh, sm, jc, eI, jd int32
	var eJ, je, sn, c4, aA, aB, so, jf, sp, sq, sr, jg, ss, st, jh, su int32
	var ji, jj, jk, bi, jl, jm, sv, sw, eK, eL, jn, jo, sx, c5, c6, bY int32
	var eM, eN, jp, sy, sz, jq, jr, eO, js, jt, c, s, t, Y, Z, ai int32
	var aC, aD, bZ, b0, sA, G, ju, jv, jw, f, jx, jy, eP, jz, sB, eQ int32
	var sC, b1, jA, jB, sD, sE, sF, jC, eR, jD, jE, sG, jF, sH, jG, sI int32
	var sJ, sK, jH, sL, sM, sN, sO, bx, jI, jJ, jK, jL, c7, sP, jM, sQ int32
	var jN, sR, sS, aP, jO, eS, jP, jQ, sT, sU, eT, b2, jR, jS, eU, eV int32
	var jT, jU, bj, c8, c9, sV, sW, da, jV, jW, jX, jY, by, jZ, j0, aQ int32
	var j1, sX, j2, sY, j3, sZ, s0, B, bz, j4, s1, s2, j5, j6, eW, j7 int32
	var s3, j8, eX, j9, ka, b3, s4, s5, s6, s7, eY, kb, kc, s8, s9, ta int32
	var db, kd, eZ, ke, b4, kf, kg, kh, ki, e0, kj, tb, e1, bA, tc, kk int32
	var kl, e2, km, kn, dc, td, te, tf, tg, e3, ko, kp, kq, kr, ks, th int32
	var ti, tj, kt, ku, kv, kw, kx, b5, bk, ky, kz, kA, e4, kB, kC, kD int32
	var kE, tk, e5, tl, b6, kF, kG, tm, tn, to, kH, aR, tp, kI, tq, kJ int32
	var tr, ts, e6, bB, kK, kL, tt, kM, tu, kN, tv, tw, bC, e7, tx, ty int32
	var e8, e9, kO, kP, fa, fb, fc, kQ, kR, dd, de, tz, tA, C, df, kS int32
	var kT, kU, kV, fd, kW, kX, bl, kY, tB, tC, kZ, k0, fe, k1, tD, k2 int32
	var ff, k3, k4, b7, tE, tF, tG, tH, fg, k5, k6, tI, tJ, tK, fh, k7 int32
	var fi, k8, fj, k9, b8, la, lb, lc, ld, fk, le, tL, fl, fm, tM, b9 int32
	var lf, fn, lg, lh, fo, tN, li, lj, tO, tP, tQ, tR, tS, tT, fp, lk int32
	var ll, lm, ln, lo, lp, lq, lr, aj, ca, ls, bm, lt, lu, lv, lw, lx int32
	var ly, tU, fq, tV, cb, lz, lA, tW, tX, tY, fr, fs, dg, tZ, lB, t0 int32
	var lC, t1, t2, ft, fu, fv, lD, lE, lF, fw, t3, t4, fx, cc, lG, lH int32
	var fy, fz, fA, lI, lJ, a2, dh, di, t5, aE, lK, lL, fB, lM, lN, a3 int32
	var t6, t7, t8, t9, lO, lP, lQ, lR, lS, ua, lT, ub, lU, uc, ud, ak int32
	var lV, ue, uf, ug, uh, lW, lX, lY, lZ, l4, ui, l5, uj, l6, uk, ul int32
	var bn, dj, l7, um, fC, un, cd, l8, l9, uo, up, uq, fD, dk, ur, ma int32
	var us, mb, ut, uu, bD, fE, mc, md, me, mf, mg, mh, uv, mi, uw, mj int32
	var ux, uy, a4, fF, mk, uz, fG, uA, ce, ml, mm, uB, uC, uD, mn, fH int32
	var bo, uE, mo, uF, mp, uG, uH, fI, mq, mr, uI, ms, mt, fJ, mu, mv int32
	var uJ, mw, uK, mx, uL, uM, dl, my, mz, fK, mA, mB, mC, uN, mD, uO int32
	var mE, uP, uQ, bE, fL, uR, mF, uS, mG, uT, uU, al, fM, mH, mI, uV int32
	var uW, uX, uY, mJ, mK, mL, mM, uZ, fN, u0, cf, mN, mO, u1, u2, u3 int32
	var mP, aS, u4, mQ, u5, mR, u6, u7, fO, mS, mT, u8, u9, bp, mU, va int32
	var vb, vc, mV, mW, fP, mX, mY, mZ, m0, bF, m1, m2, m3, vd, m4, ve int32
	var m5, vf, vg, m6, m7, m8, m9, na, vh, nb, vi, nc, vj, vk, aT, nd int32
	var vl, ne, vm, nf, vn, vo, dm, ng, nh, vp, cg, ni, nj, vq, vr, vs int32
	var aU, bG, fQ, vt, nk, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE int32
	var ch, nl, vF, nm, vG, nn, vH, vI, fR, dn, no, vJ, fS, vK, ci, np int32
	var nq, vL, vM, vN, nr, aV, vO, ns, vP, nt, vQ, vR, bq, nu, nv, vS int32
	var vT, br, nw, vU, vV, vW, nx, ny, fT, nz, nA, nB, nC, nD, nE, bs int32
	var nF, nG, nH, nI, vX, nJ, vY, nK, vZ, v0, cj, nL, v1, nM, v2, nN int32
	var v3, v4, nO, nP, fU, nQ, nR, e, v5, v6, v7, v8, nS, nT, nU, v9 int32
	var nV, wa, nW, wb, wc, wd, we, nX, nY, wf, nZ, wg, n0, wh, wi, n1 int32
	var n2, fV, wj, n3, wk, fW, wl, ck, n4, n5, wm, wn, wo, n6, fX, do int32
	var wp, wq, fY, cl, n7, n8, fZ, f0, f1, n9, oa, a5, dp, dq, wr, ws int32
	var ob, oc, f2, od, oe, aW, dr, of, og, oh, wt, oi, wu, oj, wv, ww int32
	var f3, ds, ok, wx, f4, wy, cm, ol, om, wz, wA, wB, on, f5, oo, dt int32
	var op, oq, f6, or, os, wC, ot, f7, ou, ov, f8, ow, ox, oy, wD, oz int32
	var wE, oA, wF, wG, du, oB, wH, f9, oC, oD, dv, oE, oF, oG, oH, oI int32
	var wI, oJ, D, E, F, dw, oK, wJ, wK, wL, oL, bH, ga, oM, oN, oO int32
	var wM, wN, bI, cn, oP, oQ, gb, gc, oR, oS, bJ, bt, dx, dy, oT, wO int32
	var co, oU, wP, oV, wQ, oW, oX, gd, oY, oZ, o0, o1, dz, o2, o3, ge int32
	var o4, o5, dA, gf, H, gg, gh, v, w, x, y, cp, a6, a7, a8, a9 int32
	var ba, bb, gi, bK, bL, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var bM, aF, aG, aH, aI, aJ, aK, aL, aM, gj, bN, dM, o6, o7, o8, o9 int32
	var pa, dN, pb, pc, pd, pe, pf, dO, pg, ph, pi, dP, pj, pk, pl, pm int32
	var bO, wR, wS, bP, wT, pn, wU, wV, wW, po, wX, wY, wZ, w0, am, pp int32
	var pq, pr, ps, w1, w2, w3, w4, w5, gk, pt, pu, w6, w7, w8, gl, pv int32
	var pw, px, dQ, py, pz, pA, dR, pB, pC, pD, pE, dS, pF, pG, pH, pI int32
	var pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, dT, pV, pW, pX int32
	var pY, pZ, p0, an, ao, ap, aq, ar, as, at, au, av, dU, gm, gn, aX int32
	var gp, aw, I, z, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, dV, p1, p2, dW, p3, p4, dX, p5, p6, p7, p8, dY, p9, qa int32
	var qb, qc, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, dZ int32
	var qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs int32
	var qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE int32
	_, _, _, _, _, _, _ = sr, s7, ta, tj, tH, tK, tQ
	d0 = 0
	qF = m.G0
	b = qF - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	gq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gq {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gq + 1
cN:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gr
	gs = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[2])))
	d1 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[3])))
	qH = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, qG, d1, qH)
	a = m.M
	if bQ == gr {
		goto cO
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gt {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gt + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bQ
	cD = bQ
cQ:
	qL = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	qM = m.G12
	if qL == qM {
		goto cR
	}
	cE = b + 116
	aY = 0
	cF = -2147483648
u:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	qN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d = Fn5407(m, qN, cE, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if aY == gA {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gB {
		goto v
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gC
	if gC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gD = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < gD {
		goto aL
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = gE
	if gE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if d != 0 {
		goto cS
	}
	d9 = d7
aM:
	aa = 0
	I = aa
	z = d9
	J = aa
	K = aa
	L = 728
	N = aa
	O = aa
	P = aa
	Q = aa
	R = aa
	S = aa
	T = aa
	U = aa
	V = aa
	W = aa
	X = l2
d:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dV == 0 {
		goto w
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < p1 {
		goto w
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = p2
	if p2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
w:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dW == 0 {
		goto x
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < p3 {
		goto x
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = p4
	if p4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
x:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dX == 0 {
		goto y
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < p5 {
		goto y
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = p6
	if p6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < p7 {
		goto z
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = p8
	if p8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dY == 0 {
		goto A
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < p9 {
		goto A
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = qa
	if qa != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
A:
	qb = m.G1
	Fn5410(m, qb+26075, L, qb+2478)
	a = m.M
	qc = 0
	cq = I
	cr = J
	cs = K
	ct = N
	cu = O
	cv = P
	cw = Q
	cx = R
	cy = S
	cz = T
	cA = U
	cB = V
	cC = W
	dZ = X
cT:
	if cs == 0 {
		goto B
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qd {
		goto B
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = qe
	if qe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
B:
	if cC == 0 {
		goto C
	}
	qf = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < qf {
		goto C
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = qg
	if qg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
C:
	if cB == 0 {
		goto D
	}
	qh = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qh {
		goto D
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qi
	if qi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
D:
	if cq == 0 {
		goto E
	}
	qj = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qj {
		goto E
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qk
	if qk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
E:
	if cA == 0 {
		goto F
	}
	ql = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ql {
		goto F
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qm
	if qm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
F:
	if cz == 0 {
		goto G
	}
	qn = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qn {
		goto G
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qo
	if qo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
G:
	if cy == 0 {
		goto H
	}
	qp = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qp {
		goto H
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qq
	if qq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
H:
	if cx == 0 {
		goto I
	}
	qr = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qr {
		goto I
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qs
	if qs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
I:
	if cw == 0 {
		goto J
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qt {
		goto J
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qu
	if qu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
J:
	if cv == 0 {
		goto K
	}
	qv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < qv {
		goto K
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = qw
	if qw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
K:
	if cu == 0 {
		goto L
	}
	qx = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qx {
		goto L
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qy
	if qy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
L:
	if ct == 0 {
		goto M
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qz {
		goto M
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qA
	if qA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
M:
	if cr == 0 {
		goto N
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qB {
		goto N
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qC
	if qC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
N:
	qD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < qD {
		goto aN
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = qE
	if qE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aN:
	m.G0 = b + 176
	return qc
cS:
	g = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	if g != 0 {
		goto cU
	}
	ac = 0
	I = ac
	z = d7
	J = ac
	K = d
	L = 730
	N = ac
	O = ac
	P = ac
	Q = ac
	R = ac
	S = ac
	T = ac
	U = ac
	V = ac
	W = ac
	X = l2
	goto d
cO:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto aO
	}
	qI = m.G22
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_GivenExceptionMatches(m, gu, qJ)
	a = m.M
	if qK != 0 {
		goto cV
	}
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gv
	d9 = gv
	goto aM
aO:
	d2 = Fn5413(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	if d2 != 0 {
		cD = d2
		goto cQ
	}
	d9 = 0
	goto aM
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cR:
	bu = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	d3 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = gw + 1
cW:
	gx = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < gx {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = gx + 1
cX:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d3
	d5 = 1
	d6 = b + 112
	gy = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < gy {
		cE = d6
		aY = bu
		cF = d5
		goto u
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = gz
	if gz != 0 {
		cE = d6
		aY = bu
		cF = d5
		goto u
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	cE = d6
	aY = bu
	cF = d5
	goto u
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	qO = m.G18
	if l2 == qO {
		goto aP
	}
	qP = m.G17
	if l2 == qP {
		goto aP
	}
	qQ = m.G5
	if l2 != qQ {
		goto cY
	}
aP:
	qR = m.G18
	gH = base.B2i32(l2 == qR)
cZ:
	if gH == 0 {
		goto c0
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ea <= 1073741823 {
		goto c1
	}
	cJ = ea
	r = l2
aQ:
	if 1073741823 < cJ {
		goto aR
	}
	g4 = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = g4
	if g4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aR:
	q1 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[4])))
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if g6 == 0 {
		goto c2
	}
	q3 = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, l0, g5)
	a = m.M
	h = q3
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	if h != 0 {
		goto c4
	}
	ad = 0
	I = ad
	z = ad
	J = ad
	K = d
	L = 732
	N = ad
	O = ad
	P = ad
	Q = ad
	R = ad
	S = ad
	T = ad
	U = ad
	V = ad
	W = g
	X = r
	goto d
O:
	aw = 0
	I = aw
	z = gp
	J = aw
	K = d
	L = 731
	N = aw
	O = aw
	P = aw
	Q = aw
	R = aw
	S = aw
	T = aw
	U = aw
	V = aw
	W = g
	X = l2
	goto d
cY:
	gF = 0
	gG = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if gG < gF {
		gp = gF
		goto O
	}
	gH = gG
	goto cZ
aS:
	gp = 0
	goto O
c0:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gJ
	gK = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[2])))
	eb = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[5])))
	qT = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, qS, eb, qT)
	a = m.M
	if bR == gJ {
		goto c5
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gL {
		aN = bR
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gL + 1
	aN = bR
aT:
	qX = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	qY = m.G12
	if qX == qY {
		goto c6
	}
	bS = aN
	gS = 0
	gT = b + 116
	gU = -2147483648
c7:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gS
	qZ = Fn5407(m, bS, gT, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qZ
	cH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cH == gV {
		goto P
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gW {
		goto P
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = gX
	if gX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
P:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gZ {
		goto aU
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g0
	if g0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bT == 0 {
		gp = gY
		goto O
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if g1 < 1073741824 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	cI = bT
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	q0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cJ = q0
	r = cI
	goto aQ
c1:
	gI = ea + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gI
	cJ = gI
	r = l2
	goto aQ
c5:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto c9
	}
	qU = m.G22
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_GivenExceptionMatches(m, gM, qV)
	a = m.M
	if qW == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gN = Fn5413(m, eb)
	a = m.M
	if gN == 0 {
		goto aS
	}
	aN = gN
	goto aT
c6:
	cG = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cG
	ec = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gO {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gO + 1
da:
	gP = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < gP {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = gP + 1
db:
	gQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gQ {
		goto aV
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gR
	if gR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aV:
	bS = ec
	gS = cG
	gT = b + 112
	gU = 1
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(bT))) = g1 + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g2 {
		cI = bv
		goto Q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = g3
	if g3 != 0 {
		cI = bv
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	cI = bv
	goto Q
c2:
	q4 = m.Env.PyObject_GetAttr(m, l0, g5)
	a = m.M
	h = q4
	goto c3
c4:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ed
	q5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[6])))
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if g8 == ed {
		goto dc
	}
	q7 = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, l0, g7)
	a = m.M
	bw = q7
dd:
	g9 = 737
	if bw != 0 {
		goto de
	}
	ha = 0
	gm = ha
	gn = ha
aW:
	aX = 0
	I = aX
	z = gm
	J = gn
	K = d
	L = g9
	N = aX
	O = aX
	P = aX
	Q = aX
	R = aX
	S = aX
	T = aX
	U = aX
	V = h
	W = g
	X = r
	goto d
dc:
	q8 = m.Env.PyObject_GetAttr(m, l0, g7)
	a = m.M
	bw = q8
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q9
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[7])))
	ax = Fn5407(m, rb, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ax
	cK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cK == 0 {
		goto R
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < hb {
		goto R
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = hc
	if hc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
R:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ee
	hd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hd {
		goto aX
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = he
	if he != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aX:
	if ax == 0 {
		goto aY
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	rc = m.G14
	if hf == rc {
		goto df
	}
	rd = m.G13
	if hf != rd {
		goto dg
	}
df:
	hg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hg {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hg + 1
dh:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hh
	ae = ax
	ef = hh
di:
	hj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hj {
		goto aZ
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hk
	if hk != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aZ:
	bU = b + 116
	eg = b + 112 | 4
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ay
	u = ay
	i = ay
	j = ay
	k = ay
	l = ay
	n = ay
	o = ay
	p = ay
	q = ay
g:
	if ef != 0 {
		goto dj
	}
	rf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	rg = m.G14
	hl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if rf != rg {
		goto dk
	}
	if hl <= cM {
		goto j
	}
	rh = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(rh+cM<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(eh)))
	if hm < 1073741824 {
		ej = eh
		ho = hm
		goto a0
	}
	cN = eh
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cN
	ri = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ri + 1
	ab = cN
dl:
	if u == 0 {
		goto S
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		goto S
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eu
	ij = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[2])))
	ev = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[8])))
	rT = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, rS, ev, rT)
	a = m.M
	if bW == eu {
		goto dm
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ik {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ik + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	bd = bW
do:
	rX = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[9])))
	rY = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	io = *(*int32)(unsafe.Add(a, uint32(rY)+72))
	if io == 0 {
		goto dp
	}
	rZ = m.T0[io].(func(*base.Module, int32, int32) int32)(m, bd, in)
	a = m.M
	ex = rZ
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ex
	if ex == 0 {
		goto a2
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ip {
		goto a3
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iq
	if iq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(b)+156))
	r1 = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	r2 = m.G12
	if r1 != r2 {
		cV = -2147483647
		cW = bU
		goto T
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ir {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ir + 1
dr:
	is = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < is {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = is + 1
ds:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eA
	eC = 2
	eD = b + 112
	it = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < it {
		cV = eC
		cW = eD
		goto T
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = iu
	if iu != 0 {
		cV = eC
		cW = eD
		goto T
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	cV = eC
	cW = eD
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	az = Fn5407(m, r4, cW, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = az
	cX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cX == 0 {
		goto U
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iv {
		goto U
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iw
	if iw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ix = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ix {
		goto a4
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = iy
	if iy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
a4:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eF
	if az == eF {
		dU = eF
		goto k
	}
	r5 = m.G18
	if az == r5 {
		goto a5
	}
	r6 = m.G17
	if az == r6 {
		goto a5
	}
	r7 = m.G5
	if az != r7 {
		goto dt
	}
a5:
	r8 = m.G18
	iB = base.B2i32(az == r8)
du:
	iC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iC {
		goto a6
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iD
	if iD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a6:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iE
	if iB == iE {
		u = ab
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	iF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iF {
		iG = r
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iF + 1
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	iG = r9
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iG
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[10])))
	iH = 0
	aO = m.Env.PyObject_VectorcallMethod(m, sb, b+112, int32(-2147483646), iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	cY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cY == iH {
		goto V
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iI {
		goto V
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iJ
	if iJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
V:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if aO == af {
		an = af
		ao = i
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = p
		av = q
		goto e
	}
	sc = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[11])))
	be = m.Env.X_PyType_Lookup(m, iK, iL)
	a = m.M
	if be == 0 {
		goto dw
	}
	sd = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(sd)+136))
	if iM != 0 {
		goto dx
	}
	iN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iN {
		A = be
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = iN + 1
	A = be
a7:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iP
	sg = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[12])))
	bf = m.Env.X_PyType_Lookup(m, iQ, iR)
	a = m.M
	if bf == iP {
		goto dy
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+136))
	if iT != 0 {
		goto dz
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iU {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = iU + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	bg = bf
	iV = iS
dB:
	si = m.G12
	if iV == si {
		goto dC
	}
	bX = bg
	i0 = -2147483648
	i1 = bU
dD:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i2
	sj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sj
	sk = Fn5407(m, bX, i1, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sk
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c1 == i2 {
		goto W
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < i3 {
		goto W
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = i4
	if i4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < i5 {
		goto a8
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = i6
	if i6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
a8:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i7
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c2 == i7 {
		goto X
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < i8 {
		goto a9
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = i9
	if i9 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ja {
		goto ba
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jb
	if jb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	c3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	eH = sl
dE:
	bh = *(*int32)(unsafe.Add(a, uint32(eH)))
	if bh == 0 {
		goto dF
	}
	sm = m.G5
	if bh != sm {
		goto dG
	}
dF:
	jc = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if jc != 0 {
		eH = jc
		goto dE
	}
	eI = 0
	c4 = eI
	aA = eI
	aB = eI
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	so = m.G5
	if h != so {
		goto dI
	}
	jf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = jf + 20102
	sp = m.G4
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, jf+125025, b)
	a = m.M
dJ:
	jp = 0
dK:
	bM = 0
	aF = i
	aG = j
	aH = k
	aI = l
	aJ = n
	aK = o
	aL = p
	aM = q
	gj = 742
	bN = jp
bb:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dM == 0 {
		goto Y
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < o6 {
		goto Y
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = o7
	if o7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
Y:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o8
	if bM == o8 {
		goto Z
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < o9 {
		goto Z
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = pa
	if pa != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dN == 0 {
		goto aa
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < pb {
		goto aa
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = pc
	if pc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
aa:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pd
	if bN == pd {
		goto ab
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pe {
		goto ab
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pf
	if pf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ab:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dO == 0 {
		goto ac
	}
	pg = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < pg {
		goto ac
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = ph
	if ph != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ac:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pi
	dP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dP == pi {
		goto ad
	}
	pj = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < pj {
		goto ad
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = pk
	if pk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
ad:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pl
	pm = m.G1
	Fn5410(m, pm+26075, gj, pm+2478)
	a = m.M
	Fn5554(m, c3, b+172, b+164, b+156)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	wR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wR
	wS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = wS
	bP = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	if bP == pl {
		goto ae
	}
	wT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(wT)+64))
	if pn != 0 {
		goto dL
	}
	wU = m.Env.PyObject_Call(m, A, bP, int32(0))
	a = m.M
	am = wU
bc:
	pp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < pp {
		goto bd
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = pq
	if pq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bd:
	pr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pr {
		goto be
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ps
	if ps != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
be:
	if am == 0 {
		goto ae
	}
	w1 = m.G18
	if am == w1 {
		goto bf
	}
	w2 = m.G17
	if am == w2 {
		goto bf
	}
	w3 = m.G5
	if am != w3 {
		goto dM
	}
bf:
	w4 = m.G18
	gk = base.B2i32(am == w4)
dN:
	pt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pt {
		goto bg
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pu
	if pu != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bg:
	if gk < 0 {
		goto ae
	}
	if gk != 0 {
		goto dO
	}
	w6 = m.Env.PyThreadState_Get(m)
	a = m.M
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn5433(m, w6, bO, w7, w8)
	a = m.M
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gl
ae:
	pU = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	dT = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = c4
	if dT == 0 {
		goto af
	}
	pV = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < pV {
		goto af
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pW
	if pW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
af:
	if aB == 0 {
		goto ag
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pX {
		goto ag
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pY
	if pY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ag:
	if aA == 0 {
		an = af
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = aL
		av = aM
		goto e
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pZ {
		an = af
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = aL
		av = aM
		goto e
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = p0
	if p0 != 0 {
		an = af
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = aL
		av = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = af
	ao = aF
	ap = aG
	aq = aH
	ar = aI
	as = aJ
	at = aK
	au = aL
	av = aM
e:
	I = ab
	z = ae
	J = an
	K = d
	L = 741
	N = ao
	O = ap
	P = aq
	Q = ar
	R = as
	S = at
	T = au
	U = av
	V = h
	W = g
	X = r
	goto d
aY:
	gm = 0
	gn = ee
	goto aW
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	cL = m.Env.PyObject_GetIter(m, ax)
	a = m.M
	if cL == 0 {
		goto aY
	}
	re = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(re)+112))
	if hi == 0 {
		gm = cL
		gn = ee
		goto aW
	}
	ae = cL
	ef = hi
	goto di
k:
	I = ab
	z = ae
	J = dU
	K = d
	L = 738
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
a2:
	dU = 0
	goto k
j:
	hq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hq {
		goto bh
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hr
	if hr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bh:
	rm = m.G18
	if l3 == rm {
		goto bi
	}
	rn = m.G17
	if l3 == rn {
		goto bi
	}
	ro = m.G5
	if l3 != ro {
		goto dP
	}
bi:
	rp = m.G18
	hu = base.B2i32(l3 == rp)
dQ:
	if hu != 0 {
		goto dR
	}
	a0 = 0
ah:
	rw = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[13])))
	rx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(rx)+72))
	if hL == 0 {
		goto dS
	}
	ry = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, l1, hK)
	a = m.M
	ah = ry
dT:
	hM = 805
	if ah != 0 {
		goto dU
	}
	I = u
	z = 0
	J = a0
	K = d
	L = hM
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
dj:
	ek = m.T0[ef].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ek
	if ek != 0 {
		ab = ek
		goto dl
	}
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto j
	}
	rj = m.G25
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = Fn5432(m, hp, rk)
	a = m.M
	if rl != 0 {
		goto dV
	}
	I = u
	z = ae
	J = 0
	K = d
	L = g9
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
a0:
	*(*int32)(unsafe.Add(a, uint32(ej))) = ho + 1
	cN = ej
	goto a1
dk:
	if hl <= cM {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ae+16+cM<<2)))
	hn = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hn {
		cN = ei
		goto a1
	}
	ej = ei
	ho = hn
	goto a0
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
dP:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if hs <= ht {
		hu = ht
		goto dQ
	}
	I = u
	z = hs
	J = 0
	K = d
	L = 798
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	rq = m.Env.PyDict_Size(m, g)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hv {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hv + 1
dW:
	ag = 0
ai:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hw
	hx = 1
	rr = Fn5530(m, g, rq, b+160, hw, b+156, hx)
	a = m.M
	switch rr + hx {
	case 0:
		I = u
		z = g
		J = ag
		K = d
		L = 799
		N = i
		O = j
		P = k
		Q = l
		R = n
		S = o
		T = p
		U = q
		V = h
		W = g
		X = r
		goto d
	case 1:
		goto dX
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ag == 0 {
		goto aj
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hy {
		goto aj
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hz
	if hz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aZ
	hA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hA {
		hB = aZ
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hA + 1
	rs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hB = rs
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hB
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[14])))
	hC = 0
	hD = m.Env.PyObject_VectorcallMethod(m, ru, b+112, int32(-2147483646), hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hD
	cO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cO == hC {
		bV = hD
		goto dZ
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hE {
		goto bj
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hF
	if hF != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bj:
	rv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bV = rv
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if bV != 0 {
		goto d0
	}
	I = u
	z = g
	J = aZ
	K = d
	L = 803
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
dX:
	hI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hI {
		a0 = ag
		goto ah
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hJ
	if hJ != 0 {
		a0 = ag
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a0 = ag
	goto ah
d0:
	hG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hG {
		ag = aZ
		goto ai
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hH
	if hH != 0 {
		ag = aZ
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ag = aZ
	goto ai
dS:
	rz = m.Env.PyObject_GetAttr(m, l1, hK)
	a = m.M
	ah = rz
	goto dT
dU:
	rA = m.G18
	if ah == rA {
		goto bk
	}
	rB = m.G17
	if ah == rB {
		goto bk
	}
	rC = m.G5
	if ah != rC {
		goto d1
	}
bk:
	rD = m.G18
	hO = base.B2i32(ah == rD)
d2:
	hP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hP {
		goto bl
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hQ
	if hQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bl:
	if hO == 0 {
		goto l
	}
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hR
	hS = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[2])))
	el = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[15])))
	rF = *(*int32)(unsafe.Add(a, uint32(el)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, rE, el, rF)
	a = m.M
	if cP == hR {
		goto d3
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hT {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hT + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cP
d5:
	em = 0
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[16])))
	hX = m.Env.PyObject_HasAttrWithError(m, l0, rK)
	a = m.M
	if hX != -1 {
		goto d6
	}
	I = u
	z = em
	J = a0
	K = d
	L = 811
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
d1:
	hN = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if hN < 0 {
		I = u
		z = ah
		J = a0
		K = d
		L = hM
		N = i
		O = j
		P = k
		Q = l
		R = n
		S = o
		T = p
		U = q
		V = h
		W = g
		X = r
		goto d
	}
	hO = hN
	goto d2
m:
	I = u
	z = cU
	J = a0
	K = d
	L = 806
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
l:
	ig = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ig {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ig + 1
d7:
	qc = g
	cq = u
	cr = a0
	cs = d
	ct = i
	cu = j
	cv = k
	cw = l
	cx = n
	cy = o
	cz = p
	cA = q
	cB = h
	cC = g
	dZ = r
	goto cT
d3:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto bm
	}
	rG = m.G22
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = m.Env.PyErr_GivenExceptionMatches(m, hU, rH)
	a = m.M
	if rI != 0 {
		goto d8
	}
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hV
	cU = hV
	goto m
bm:
	hW = Fn5413(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hW
	if hW != 0 {
		goto d5
	}
	cU = 0
	goto m
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
d6:
	rL = m.G18
	rM = m.G17
	if hX != 0 {
		goto d9
	}
	a1 = rL
ea:
	hY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hY {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hY + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	en = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rN = *(*int32)(unsafe.Add(a, uint32(en)+4))
	rO = m.G12
	if rN != rO {
		cQ = -2147483646
		cR = eg
		goto ak
	}
	eo = *(*int32)(unsafe.Add(a, uint32(en)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(en)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hZ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = hZ + 1
ec:
	h0 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < h0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = h0 + 1
ed:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ep
	er = 3
	es = b + 112
	h1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < h1 {
		cQ = er
		cR = es
		goto ak
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = h2
	if h2 != 0 {
		cQ = er
		cR = es
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	cQ = er
	cR = es
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	rP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rP
	rQ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[17])))
	if bc == 0 {
		cU = em
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h3 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = h3 + 1
ee:
	rR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cS = m.Env.PyObject_Vectorcall(m, rR, cR, cQ, bc)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cT == 0 {
		goto al
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h4 {
		goto al
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = h5
	if h5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h6 {
		goto bn
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = h7
	if h7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h8 {
		goto bo
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h9
	if h9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bo:
	et = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ia = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ia {
		goto bp
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ib
	if ib != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bp:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ic
	if cS == ic {
		cU = em
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < id {
		goto l
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ie
	if ie != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	goto l
d9:
	a1 = rM
	goto ea
dm:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bq
	}
	rU = m.G22
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_GivenExceptionMatches(m, il, rV)
	a = m.M
	if rW != 0 {
		goto ef
	}
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = im
	dU = im
	goto k
bq:
	ew = Fn5413(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if ew == 0 {
		goto a2
	}
	bd = ew
	goto do
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
dp:
	r0 = m.Env.PyObject_GetAttr(m, bd, in)
	a = m.M
	ex = r0
	goto dq
dt:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if iA < iz {
		dU = iz
		goto k
	}
	iB = iA
	goto du
dx:
	iO = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, be, aO, iK)
	a = m.M
	if iO == 0 {
		an = af
		ao = i
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = p
		av = q
		goto e
	}
	A = iO
	goto a7
dw:
	se = m.G4
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	m.Env.PyErr_SetObject(m, sf, iL)
	a = m.M
	an = af
	ao = i
	ap = j
	aq = k
	ar = l
	as = n
	at = o
	au = p
	av = q
	goto e
br:
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
	u = ab
	i = pL
	j = pM
	k = pN
	l = pO
	n = pP
	o = pQ
	p = pR
	q = pS
	goto g
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eO
	c = i
	s = j
	t = k
	Y = l
	Z = n
	ai = o
	aC = p
	aD = q
	bZ = eO
eg:
	b0 = 0
	sA = Fn5530(m, bZ, js, b+152, b+156, b+168, jt)
	a = m.M
	switch sA + 1 {
	case 0:
		bM = b0
		aF = c
		aG = s
		aH = t
		aI = Y
		aJ = Z
		aK = ai
		aL = aC
		aM = aD
		gj = 742
		bN = b0
		goto bb
	case 1:
		goto eh
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aD == 0 {
		goto am
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ju {
		goto am
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jv
	if jv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
am:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jw
	f = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aC == jw {
		goto an
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jx {
		goto an
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jy
	if jy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eP
	jz = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[2])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[18])))
	sC = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, sB, eQ, sC)
	a = m.M
	if b1 == eP {
		goto ei
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jA {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = jA + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b1
	c7 = b1
ek:
	sP = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[19])))
	sQ = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(sQ)+72))
	if jN == 0 {
		goto el
	}
	sR = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, c7, jM)
	a = m.M
	aP = sR
em:
	jO = 743
	if aP == 0 {
		dB = jO
		dC = b0
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jP = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jP {
		goto bt
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = jQ
	if jQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	sT = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	sU = m.G12
	if sT == sU {
		goto en
	}
	bj = aP
	c8 = -2147483647
	c9 = bU
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	sV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sV
	sW = Fn5407(m, bj, c9, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sW
	da = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if da == 0 {
		goto ap
	}
	jV = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < jV {
		goto ap
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = jW
	if jW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jX {
		goto bu
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jY
	if jY != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bu:
	by = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if by == 0 {
		dB = jO
		dC = b0
		goto n
	}
	if ai == 0 {
		goto aq
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jZ {
		goto aq
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j0
	if j0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	j1 = m.Env.PySequence_Contains(m, by, G)
	a = m.M
	if aQ <= j1 {
		goto eo
	}
	bK = 745
	bL = aQ
h:
	dD = 0
	dE = c
	dF = s
	dG = t
	dH = Y
	dI = Z
	dJ = by
	dK = bK
	dL = bL
ar:
	bM = dD
	aF = dE
	aG = dF
	aH = dG
	aI = dH
	aJ = dI
	aK = dJ
	aL = f
	aM = G
	gj = dK
	bN = dL
	goto bb
bv:
	eO = bi
	js = 0
	jt = 0
	goto bs
X:
	jq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jq {
		an = af
		ao = i
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = p
		av = q
		goto e
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jr
	if jr != 0 {
		an = af
		ao = i
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = p
		av = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	an = af
	ao = i
	ap = j
	aq = k
	ar = l
	as = n
	at = o
	au = p
	av = q
	goto e
dy:
	sy = m.G4
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	m.Env.PyErr_SetObject(m, sz, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto X
dz:
	cZ = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, bf, aO, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	if cZ == 0 {
		goto X
	}
	sh = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	bg = cZ
	iV = sh
	goto dB
dC:
	eG = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eG
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < iW {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = iW + 1
ep:
	iX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iX {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iX + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	iY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iY {
		goto bw
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iZ
	if iZ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bw:
	bX = c0
	i0 = 1
	i1 = b + 112
	goto dD
dG:
	jd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jd {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = jd + 1
er:
	eJ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	je = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < je {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = je + 1
es:
	sn = m.Env.PyException_GetTraceback(m, bh)
	a = m.M
	c4 = bh
	aA = sn
	aB = eJ
	goto dH
dI:
	jg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ss = m.G16
	st = m.G1
	if jg == ss {
		goto et
	}
	jh = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[20])))
	su = m.G35
	if jg != su {
		goto eu
	}
et:
	ji = m.Env.PyDict_Size(m, h)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(h)))
	if jj <= 1073741823 {
		goto ev
	}
	bY = h
	eM = ji
	eN = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bY
	if bY != 0 {
		eO = bY
		js = eM
		jt = eN
		goto bs
	}
	goto dJ
eu:
	if jh == 0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bi = m.Env.PyObject_VectorcallMethod(m, jh, b+112, int32(-2147483647), int32(0))
	a = m.M
	if bi != 0 {
		goto ex
	}
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jl
	jp = jl
	goto dK
ev:
	jk = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = jj + jk
	bY = h
	eM = ji
	eN = jk
	goto bx
o:
	bY = c5
	eM = c6
	eN = 0
	goto bx
ew:
	sx = m.Env.PyObject_GetIter(m, h)
	a = m.M
	c5 = sx
	c6 = 0
	goto o
ex:
	jm = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	sv = m.G13
	if jm == sv {
		goto bv
	}
	sw = m.G14
	if jm == sw {
		goto bv
	}
	eK = m.Env.PyObject_GetIter(m, bi)
	a = m.M
	eL = 0
	jn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jn {
		c5 = eK
		c6 = eL
		goto o
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jo
	if jo != 0 {
		c5 = eK
		c6 = eL
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c5 = eK
	c6 = eL
	goto o
n:
	dD = 0
	dE = c
	dF = s
	dG = t
	dH = Y
	dI = Z
	dJ = ai
	dK = dB
	dL = dC
	goto ar
as:
	dD = bA
	dE = c
	dF = s
	dG = t
	dH = Y
	dI = Z
	dJ = by
	dK = bz
	dL = gi
	goto ar
f:
	dD = a6
	dE = a7
	dF = a8
	dG = a9
	dH = e4
	dI = bk
	dJ = by
	dK = ba
	dL = bb
	goto ar
by:
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = 751
	bb = aQ
	goto f
i:
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = cp
	goto f
a:
	a6 = v
	a7 = w
	a8 = aj
	a9 = bm
	ba = x
	bb = y
	goto f
at:
	v = 0
	w = c
	x = gg
	y = gh
	goto a
c:
	v = a3
	w = c
	x = H
	y = 0
	goto a
p:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gf
	v = gf
	w = c
	x = dA
	y = gf
	goto a
bz:
	v = a4
	w = c
	x = fF
	y = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	oT = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = wO
	co = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	if co == 0 {
		v = bJ
		w = c
		x = bG
		y = bH
		goto a
	}
	oU = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < oU {
		oV = co
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = oU + 1
	wP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oV = wP
ey:
	wQ = m.Env.PyObject_Vectorcall(m, bt, dy, dx, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wQ
	Fn5387(m, bJ)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oW {
		goto bA
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = oX
	if oX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bA:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oY = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oY {
		goto bB
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = oZ
	if oZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	o0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < o0 {
		goto bC
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = o1
	if o1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bC:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dz
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if o2 == dz {
		v = dz
		w = c
		x = bG
		y = dz
		goto a
	}
	o3 = 0
	Fn5443(m, o2, o3, o3)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o4 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < o4 {
		dA = bG
		goto p
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = o5
	if o5 != 0 {
		dA = bG
		goto p
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	dA = bG
	goto p
ez:
	bI = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	oP = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < oP {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = oP + 1
eA:
	oQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oQ {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = oQ + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bI
	gb = 2
	gc = b + 112
	oR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < oR {
		bJ = cn
		bt = bI
		dx = gb
		dy = gc
		goto q
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = oS
	if oS != 0 {
		bJ = cn
		bt = bI
		dx = gb
		dy = gc
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	bJ = cn
	bt = bI
	dx = gb
	dy = gc
	goto q
bD:
	v = a3
	w = c
	x = 769
	y = 0
	goto a
bE:
	oK = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wJ
	wK = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dw
	wL = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	bH = Fn5526(m, b+140, 3, wL+84, oL<<25>>31+int32(uint32(oL)>>2)&7)
	a = m.M
	if bH == 0 {
		goto bD
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oM = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < oM {
		goto bF
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = oN
	if oN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bF:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oO
	wM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	wN = m.G12
	if wM == wN {
		goto ez
	}
	bJ = oO
	bt = aU
	dx = -2147483647
	dy = bU
	goto q
b:
	v = 0
	w = D
	x = E
	y = F
	goto a
eC:
	D = e
	E = 790
	F = oJ
	goto b
eh:
	jD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jD {
		goto bG
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jE
	if jE != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fn5387(m, aB)
	a = m.M
	Fn5387(m, c4)
	a = m.M
	Fn5387(m, aA)
	a = m.M
	sG = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[25])))
	sH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(sH)+64))
	if jG != 0 {
		goto eD
	}
	sI = m.Env.PyObject_Call(m, A, jF, int32(0))
	a = m.M
	bx = sI
bH:
	jI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jI {
		goto bI
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jJ
	if jJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bI:
	if bx != 0 {
		goto eE
	}
	an = 0
	ao = c
	ap = s
	aq = t
	ar = Y
	as = Z
	at = ai
	au = aC
	av = aD
	goto e
ei:
	jB = m.Env.PyErr_Occurred(m)
	a = m.M
	if jB == 0 {
		goto bJ
	}
	sD = m.G22
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_GivenExceptionMatches(m, jB, sE)
	a = m.M
	if sF != 0 {
		goto eF
	}
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jC
	dB = 743
	dC = jC
	goto n
bJ:
	eR = Fn5413(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	if eR != 0 {
		c7 = eR
		goto ek
	}
	dB = 743
	dC = b0
	goto n
eF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
eD:
	sJ = m.G1
	sK = m.Env.Py_EnterRecursiveCall(m, sJ+12782)
	a = m.M
	if sK != 0 {
		goto bK
	}
	jH = m.T0[jG].(func(*base.Module, int32, int32, int32) int32)(m, A, jF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jH != 0 {
		bx = jH
		goto bH
	}
	sL = m.Env.PyErr_Occurred(m)
	a = m.M
	if sL != 0 {
		goto bK
	}
	sM = m.G1
	sN = m.G20
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	m.Env.PyErr_SetString(m, sO, sM+51519)
	a = m.M
bK:
	bx = 0
	goto bH
eE:
	jK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jK {
		u = ab
		i = c
		j = s
		k = t
		l = Y
		n = Z
		o = ai
		p = aC
		q = aD
		goto g
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jL
	if jL != 0 {
		u = ab
		i = c
		j = s
		k = t
		l = Y
		n = Z
		o = ai
		p = aC
		q = aD
		goto g
	}
	pL = c
	pM = s
	pN = t
	pO = Y
	pP = Z
	pQ = ai
	pR = aC
	pS = aD
	pT = bx
	goto br
el:
	sS = m.Env.PyObject_GetAttr(m, c7, jM)
	a = m.M
	aP = sS
	goto em
en:
	eT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eT
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jR {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jR + 1
eG:
	jS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jS {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = jS + 1
eH:
	eU = 2
	eV = b + 112
	jT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jT {
		bj = b2
		c8 = eU
		c9 = eV
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jU
	if jU != 0 {
		bj = b2
		c8 = eU
		c9 = eV
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bj = b2
	c8 = eU
	c9 = eV
	goto ao
eo:
	if j1 == 0 {
		oE = c
		oF = s
		oG = t
		oH = Y
		oI = Z
		goto bL
	}
	sX = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[26])))
	sY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(sY)+72))
	if j3 == 0 {
		goto eI
	}
	sZ = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, r, j2)
	a = m.M
	B = sZ
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	bz = 750
	if B == 0 {
		bK = bz
		bL = aQ
		goto h
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	s1 = m.G13
	if j4 == s1 {
		goto eK
	}
	s2 = m.G14
	if j4 != s2 {
		goto eL
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if j5 != 2 {
		b3 = j5
		goto bM
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < j7 {
		j8 = j6
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = j7 + 1
	s3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j8 = s3
eM:
	eX = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < j9 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = j9 + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	b4 = eW
bN:
	kf = *(*int32)(unsafe.Add(a, uint32(B)))
	if kf <= 1073741823 {
		goto eO
	}
	b5 = b + 168
	bk = b4
r:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = ky
	if Z == ky {
		goto au
	}
	kz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kz {
		goto au
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kA
	if kA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Y == 0 {
		goto av
	}
	kB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kB {
		goto av
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kC
	if kC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kD
	kE = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[2])))
	e5 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[18])))
	tl = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, tk, e5, tl)
	a = m.M
	if b6 == kD {
		goto eP
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kF {
		aR = b6
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = kF + 1
	aR = b6
bO:
	tp = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[27])))
	tq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if kJ == 0 {
		goto eQ
	}
	tr = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, aR, kI)
	a = m.M
	e6 = tr
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e6
	bB = 751
	if e6 == 0 {
		a6 = aR
		a7 = c
		a8 = s
		a9 = t
		ba = bB
		bb = aQ
		goto f
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kK {
		goto bP
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kL
	if kL != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bP:
	tt = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[28])))
	tu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if kN == 0 {
		goto eS
	}
	tv = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, f, kM)
	a = m.M
	bC = tv
eT:
	if bC == 0 {
		cp = aQ
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tx = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	ty = m.G12
	if tx != ty {
		dd = -2147483645
		de = eg
		goto aw
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < kO {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = kO + 1
eU:
	kP = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < kP {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = kP + 1
eV:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e9
	fb = 4
	fc = b + 112
	kQ = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < kQ {
		dd = fb
		de = fc
		goto aw
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = kR
	if kR != 0 {
		dd = fb
		de = fc
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	dd = fb
	de = fc
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	tz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tz
	tA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	C = Fn5407(m, tA, de, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	df = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if df == 0 {
		goto ax
	}
	kS = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kS {
		goto ax
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kT
	if kT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kU {
		goto bQ
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kV
	if kV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bQ:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kW = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < kW {
		goto bR
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = kX
	if kX != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
bR:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	if C == bl {
		cp = bl
		goto i
	}
	kY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	tB = m.G13
	if kY == tB {
		goto eW
	}
	tC = m.G14
	if kY != tC {
		goto eX
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if kZ != 2 {
		b7 = kZ
		goto bS
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < k1 {
		k2 = k0
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = k1 + 1
	tD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	k2 = tD
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if k3 <= 1073741823 {
		fj = ff
		k9 = k3
		goto bT
	}
	b8 = ff
bU:
	la = *(*int32)(unsafe.Add(a, uint32(C)))
	if la <= 1073741823 {
		goto eZ
	}
	aj = b8
	ca = b + 168
s:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(ca))) = ls
	bm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if t == ls {
		goto ay
	}
	lt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lt {
		goto ay
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lu
	if lu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lv
	if s == lv {
		goto az
	}
	lw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lw {
		goto az
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lx
	if lx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	ly = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[2])))
	fq = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[18])))
	tV = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, tU, fq, tV)
	a = m.M
	if cb == 0 {
		goto e0
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lz {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = lz + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	dg = cb
e2:
	tZ = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[29])))
	t0 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(t0)+72))
	if lC == 0 {
		goto e3
	}
	t1 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, dg, lB)
	a = m.M
	ft = t1
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ft
	fu = 753
	if ft == 0 {
		gg = fu
		gh = bl
		goto at
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lD = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < lD {
		goto bV
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = lE
	if lE != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bV:
	lF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lF
	fw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	t3 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	t4 = m.G12
	if t3 != t4 {
		a2 = lF
		dh = bU
		di = -2147483647
		goto aA
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lG {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = lG + 1
e5:
	lH = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < lH {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = lH + 1
e6:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fx
	fz = 2
	fA = b + 112
	lI = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < lI {
		a2 = cc
		dh = fA
		di = fz
		goto aA
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = lJ
	if lJ != 0 {
		a2 = cc
		dh = fA
		di = fz
		goto aA
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
	a2 = cc
	dh = fA
	di = fz
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aE = Fn5407(m, t5, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	if a2 == 0 {
		goto aB
	}
	lK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lK {
		goto aB
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lL
	if lL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aB:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lM = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lM {
		goto bW
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = lN
	if lN != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bW:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	if aE == a3 {
		H = fu
		goto c
	}
	t6 = m.G18
	if aE == t6 {
		goto bX
	}
	t7 = m.G17
	if aE == t7 {
		goto bX
	}
	t8 = m.G5
	if aE != t8 {
		goto e7
	}
bX:
	t9 = m.G18
	lQ = base.B2i32(aE == t9)
e8:
	lR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lR {
		goto bY
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lS
	if lS != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if lQ != 0 {
		dv = c
		goto t
	}
	ua = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[30])))
	ub = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(ub)+72))
	if lU == 0 {
		goto e9
	}
	uc = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, f, lT)
	a = m.M
	ak = uc
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	lV = 757
	if ak == 0 {
		H = lV
		goto c
	}
	ue = m.G18
	if ak == ue {
		goto bZ
	}
	uf = m.G17
	if ak == uf {
		goto bZ
	}
	ug = m.G5
	if ak != ug {
		goto fb
	}
bZ:
	uh = m.G18
	lY = base.B2i32(ak == uh)
fc:
	lZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lZ {
		goto b0
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = l4
	if l4 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if lY != 0 {
		goto b1
	}
	ui = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[31])))
	uj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if l6 == 0 {
		goto fd
	}
	uk = m.T0[l6].(func(*base.Module, int32, int32) int32)(m, f, l5)
	a = m.M
	bn = uk
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	dj = 758
	if bn == 0 {
		H = dj
		goto c
	}
	l7 = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[2])))
	fC = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[8])))
	un = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, um, fC, un)
	a = m.M
	if cd == 0 {
		goto ff
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < l8 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = l8 + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	dk = cd
fh:
	ur = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[32])))
	us = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(us)+72))
	if mb == 0 {
		goto fi
	}
	ut = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, dk, ma)
	a = m.M
	bD = ut
fj:
	if bD == 0 {
		H = dj
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mc = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mc {
		goto b2
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = md
	if md != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	me = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < me {
		goto b3
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mf
	if mf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mg {
		goto b4
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mh
	if mh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b4:
	if bn != bD {
		goto b1
	}
	uv = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[33])))
	uw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(uw)+72))
	if mj == 0 {
		goto fk
	}
	ux = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, f, mi)
	a = m.M
	a4 = ux
fl:
	fF = 759
	if a4 == 0 {
		H = fF
		goto c
	}
	mk = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[2])))
	fG = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[8])))
	uA = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, uz, fG, uA)
	a = m.M
	if ce == 0 {
		goto fm
	}
	ml = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ml {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ml + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	bo = ce
fo:
	uE = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[32])))
	uF = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(uF)+72))
	if mp == 0 {
		goto fp
	}
	uG = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, bo, mo)
	a = m.M
	fI = uG
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fI
	if fI == 0 {
		goto bz
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mq {
		goto b5
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mr
	if mr != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	uI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ms = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ms {
		goto b6
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mt
	if mt != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b6:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mu = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < mu {
		goto b7
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mv
	if mv != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a4 == uI {
		dv = c
		goto t
	}
b1:
	uJ = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[31])))
	uK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(uK)+72))
	if mx == 0 {
		goto fr
	}
	uL = m.T0[mx].(func(*base.Module, int32, int32) int32)(m, f, mw)
	a = m.M
	dl = uL
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dl
	my = 765
	if dl == 0 {
		H = my
		goto c
	}
	mz = m.Env.PyObject_IsInstance(m, dl, d)
	a = m.M
	if mz == -1 {
		H = my
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mA = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mA {
		goto b8
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = mB
	if mB != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
b8:
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mC
	if mz == mC {
		goto ft
	}
	uN = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[31])))
	uO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if mE == 0 {
		goto fu
	}
	uP = m.T0[mE].(func(*base.Module, int32, int32) int32)(m, f, mD)
	a = m.M
	bE = uP
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bE
	fL = 766
	if bE == 0 {
		H = fL
		goto c
	}
	uR = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[34])))
	uS = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(uS)+72))
	if mG == 0 {
		goto fw
	}
	uT = m.T0[mG].(func(*base.Module, int32, int32) int32)(m, bE, mF)
	a = m.M
	al = uT
fx:
	if al == 0 {
		H = fL
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mH = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mH {
		goto b9
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = mI
	if mI != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	uV = m.G18
	if al == uV {
		goto ca
	}
	uW = m.G17
	if al == uW {
		goto ca
	}
	uX = m.G5
	if al != uX {
		goto fy
	}
ca:
	uY = m.G18
	m8 = base.B2i32(al == uY)
fz:
	m9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m9 {
		goto cb
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = na
	if na != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cb:
	if m8 == 0 {
		goto fA
	}
	vh = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[31])))
	vi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(vi)+72))
	if nc == 0 {
		goto fB
	}
	vj = m.T0[nc].(func(*base.Module, int32, int32) int32)(m, f, nb)
	a = m.M
	aT = vj
fC:
	nd = 767
	if aT == 0 {
		H = nd
		goto c
	}
	vl = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[30])))
	vm = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(vm)+72))
	if nf == 0 {
		goto fD
	}
	vn = m.T0[nf].(func(*base.Module, int32, int32) int32)(m, aT, ne)
	a = m.M
	dm = vn
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dm
	if dm != 0 {
		goto fF
	}
	v = aT
	w = c
	x = nd
	y = 0
	goto a
cc:
	goto eC
bL:
	wI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c = oE
	s = oF
	t = oG
	Y = oH
	Z = oI
	ai = by
	aC = f
	aD = G
	bZ = wI
	goto eg
eI:
	s0 = m.Env.PyObject_GetAttr(m, r, j2)
	a = m.M
	B = s0
	goto eJ
cd:
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
	b5 = kw
	bk = kx
	goto r
eO:
	kt = kf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kt
	ku = b + 168
	if kt != 0 {
		b5 = ku
		bk = b4
		goto r
	}
	kv = B
	kw = ku
	kx = b4
	goto cd
eL:
	kg = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kg
	if kg == 0 {
		bK = bz
		bL = aQ
		goto h
	}
	kh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kh {
		goto ce
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ki
	if ki != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ce:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e0
	kj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tb = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(tb)+112))
	bA = m.T0[e1].(func(*base.Module, int32) int32)(m, kj)
	a = m.M
	if bA == e0 {
		kl = e0
		goto fG
	}
	tc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kk = m.T0[e1].(func(*base.Module, int32) int32)(m, tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kk
	if kk != 0 {
		goto fH
	}
	kl = 1
fG:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	km = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < km {
		goto cf
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = kn
	if kn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cf:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc
	td = Fn5534(m)
	a = m.M
	if td == dc {
		goto fI
	}
	gi = dc
	goto as
fJ:
	db = *(*int32)(unsafe.Add(a, uint32(B)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kd {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = kd + 1
fK:
	eZ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eZ
	ke = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ke {
		b4 = db
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ke + 1
	b4 = db
	goto bN
bM:
	if b3 < 3 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	s4 = m.G1
	s5 = m.G9
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, s4+124945, b+64)
	a = m.M
	bK = bz
	bL = aQ
	goto h
eK:
	ka = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ka == 2 {
		goto fJ
	}
	b3 = ka
	goto bM
fL:
	eY = 0
	if b3 < eY {
		bK = bz
		bL = eY
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	kb = m.G1
	if b3 == 1 {
		goto fM
	}
	kc = 27635
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kb + kc
	s8 = m.G9
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = m.Env.PyErr_Format(m, s9, kb+53039, b+80)
	a = m.M
	bK = bz
	bL = eY
	goto h
fM:
	kc = 125320
	goto fN
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kl
	kr = m.G1
	if bA != 0 {
		goto fO
	}
	ks = 27635
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kr + ks
	th = m.G9
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_Format(m, ti, kr+53039, b+96)
	a = m.M
	gi = dc
	goto as
fH:
	te = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tf = m.T0[e1].(func(*base.Module, int32) int32)(m, te)
	a = m.M
	tg = Fn5538(m, tf, 2)
	a = m.M
	if !(0 <= tg) {
		gi = 0
		goto as
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ko = *(*int32)(unsafe.Add(a, uint32(e3)))
	if !(ko <= 1073741823) {
		b5 = b + 164
		bk = bA
		goto r
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = kp
	kq = b + 164
	if kp == 0 {
		kv = e3
		kw = kq
		kx = bA
		goto cd
	}
	b5 = kq
	bk = bA
	goto r
fO:
	ks = 125320
	goto fP
eP:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto fQ
	}
	tm = m.G22
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.Env.PyErr_GivenExceptionMatches(m, kG, tn)
	a = m.M
	if to == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fQ:
	kH = Fn5413(m, e5)
	a = m.M
	if kH == 0 {
		goto by
	}
	aR = kH
	goto bO
eQ:
	ts = m.Env.PyObject_GetAttr(m, aR, kI)
	a = m.M
	e6 = ts
	goto eR
eS:
	tw = m.Env.PyObject_GetAttr(m, f, kM)
	a = m.M
	bC = tw
	goto eT
cg:
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
	aj = lq
	ca = lr
	goto s
eZ:
	ln = la + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ln
	lo = b + 168
	if ln != 0 {
		aj = b8
		ca = lo
		goto s
	}
	lp = C
	lq = b8
	lr = lo
	goto cg
eX:
	lb = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lb
	if lb == 0 {
		cp = bl
		goto i
	}
	lc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lc {
		goto ch
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ld
	if ld != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ch:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fk
	le = *(*int32)(unsafe.Add(a, uint32(b)+156))
	tL = *(*int32)(unsafe.Add(a, uint32(le)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(tL)+112))
	fm = m.T0[fl].(func(*base.Module, int32) int32)(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fm
	if fm == fk {
		lf = fk
		goto fR
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b9 = m.T0[fl].(func(*base.Module, int32) int32)(m, tM)
	a = m.M
	if b9 != 0 {
		goto fS
	}
	lf = 1
fR:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lg = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < lg {
		goto ci
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = lh
	if lh != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ci:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fo
	tN = Fn5534(m)
	a = m.M
	if tN != 0 {
		cp = fo
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lf
	li = m.G1
	if fm != 0 {
		goto fT
	}
	lj = 27635
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = li + lj
	tO = m.G9
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_Format(m, tP, li+53039, b+48)
	a = m.M
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = fo
	goto f
bT:
	*(*int32)(unsafe.Add(a, uint32(fj))) = k9 + 1
	b8 = fj
	goto bU
fV:
	fh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fh
	k7 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < k7 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = k7 + 1
fW:
	fi = *(*int32)(unsafe.Add(a, uint32(C)+20))
	k8 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741824 <= k8 {
		b8 = fi
		goto bU
	}
	fj = fi
	k9 = k8
	goto bT
bS:
	if b7 < 3 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	tE = m.G1
	tF = m.G9
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_Format(m, tG, tE+124945, b+16)
	a = m.M
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = bl
	goto f
eW:
	k4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if k4 == 2 {
		goto fV
	}
	b7 = k4
	goto bS
fX:
	fg = 0
	if b7 < fg {
		cp = fg
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b7
	k5 = m.G1
	if b7 == 1 {
		goto fY
	}
	k6 = 27635
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k5 + k6
	tI = m.G9
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, k5+53039, b+32)
	a = m.M
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = fg
	goto f
fY:
	k6 = 125320
	goto fZ
fS:
	tR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	tS = m.T0[fl].(func(*base.Module, int32) int32)(m, tR)
	a = m.M
	tT = Fn5538(m, tS, 2)
	a = m.M
	if 0 <= tT {
		goto f0
	}
	a6 = b9
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = 0
	goto f
fT:
	lj = 125320
	goto fU
f0:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lk = *(*int32)(unsafe.Add(a, uint32(fp)))
	if !(lk <= 1073741823) {
		aj = b9
		ca = b + 156
		goto s
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = ll
	lm = b + 156
	if ll == 0 {
		lp = fp
		lq = b9
		lr = lm
		goto cg
	}
	aj = b9
	ca = lm
	goto s
e0:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto cj
	}
	tW = m.G22
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_GivenExceptionMatches(m, lA, tX)
	a = m.M
	if tY != 0 {
		goto f1
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	v = fr
	w = c
	x = 753
	y = fr
	goto a
cj:
	fs = Fn5413(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	if fs != 0 {
		dg = fs
		goto e2
	}
	v = 0
	w = c
	x = 753
	y = bl
	goto a
f1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cj
e3:
	t2 = m.Env.PyObject_GetAttr(m, dg, lB)
	a = m.M
	ft = t2
	goto e4
e7:
	lO = 0
	lP = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if lP < lO {
		gg = fu
		gh = lO
		goto at
	}
	lQ = lP
	goto e8
t:
	oE = dv
	oF = aj
	oG = bm
	oH = e4
	oI = bk
	goto bL
e9:
	ud = m.Env.PyObject_GetAttr(m, f, lT)
	a = m.M
	ak = ud
	goto fa
fb:
	lW = 0
	lX = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if lX < lW {
		gg = lV
		gh = lW
		goto at
	}
	lY = lX
	goto fc
fd:
	ul = m.Env.PyObject_GetAttr(m, f, l5)
	a = m.M
	bn = ul
	goto fe
ff:
	l9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l9 == 0 {
		goto f2
	}
	uo = m.G22
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	uq = m.Env.PyErr_GivenExceptionMatches(m, l9, up)
	a = m.M
	if uq == 0 {
		dA = dj
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f2:
	fD = Fn5413(m, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fD
	if fD == 0 {
		H = dj
		goto c
	}
	dk = fD
	goto fh
fi:
	uu = m.Env.PyObject_GetAttr(m, dk, ma)
	a = m.M
	bD = uu
	goto fj
fk:
	uy = m.Env.PyObject_GetAttr(m, f, mi)
	a = m.M
	a4 = uy
	goto fl
fm:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto ck
	}
	uB = m.G22
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	uD = m.Env.PyErr_GivenExceptionMatches(m, mm, uC)
	a = m.M
	if uD != 0 {
		goto f3
	}
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mn
	v = a4
	w = c
	x = fF
	y = mn
	goto a
ck:
	fH = Fn5413(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fH
	if fH == 0 {
		goto bz
	}
	bo = fH
	goto fo
f3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ck
fp:
	uH = m.Env.PyObject_GetAttr(m, bo, mo)
	a = m.M
	fI = uH
	goto fq
fr:
	uM = m.Env.PyObject_GetAttr(m, f, mw)
	a = m.M
	dl = uM
	goto fs
cl:
	v5 = m.G18
	if aj == v5 {
		goto cm
	}
	v6 = m.G17
	if aj == v6 {
		goto cm
	}
	v7 = m.G5
	if aj != v7 {
		goto f4
	}
cm:
	v8 = m.G18
	nU = base.B2i32(aj == v8)
f5:
	if nU != 0 {
		goto cn
	}
	v9 = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[35])))
	wa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(wa)+76))
	if nW == 0 {
		goto f6
	}
	wb = m.G17
	wc = m.T0[nW].(func(*base.Module, int32, int32, int32) int32)(m, e, nV, wb)
	a = m.M
	nX = wc
f7:
	nY = 0
	if nY <= nX {
		goto f8
	}
	D = e
	E = 786
	F = nY
	goto b
ft:
	mL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mL {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mL + 1
f9:
	mM = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[2])))
	fN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[36])))
	u0 = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, fN, u0)
	a = m.M
	if cf == 0 {
		goto ga
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mN {
		aS = cf
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mN + 1
	aS = cf
co:
	u4 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[37])))
	u5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if mR == 0 {
		goto gb
	}
	u6 = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, aS, mQ)
	a = m.M
	fO = u6
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	if fO != 0 {
		goto gd
	}
	v = aS
	w = c
	x = 781
	y = d
	goto a
fu:
	uQ = m.Env.PyObject_GetAttr(m, f, mD)
	a = m.M
	bE = uQ
	goto fv
fw:
	uU = m.Env.PyObject_GetAttr(m, bE, mF)
	a = m.M
	al = uU
	goto fx
fy:
	mJ = 0
	mK = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if mJ <= mK {
		m8 = mK
		goto fz
	}
	v = al
	w = c
	x = fL
	y = mJ
	goto a
cp:
	v = a3
	w = c
	x = 781
	y = d
	goto a
ga:
	mO = m.Env.PyErr_Occurred(m)
	a = m.M
	if mO == 0 {
		goto ge
	}
	u1 = m.G22
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, mO, u2)
	a = m.M
	if u3 == 0 {
		goto cp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ge:
	mP = Fn5413(m, fN)
	a = m.M
	if mP == 0 {
		goto cp
	}
	aS = mP
	goto co
gb:
	u7 = m.Env.PyObject_GetAttr(m, aS, mQ)
	a = m.M
	fO = u7
	goto gc
gd:
	mS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mS {
		goto cq
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mT
	if mT != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u8
	u9 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[38])))
	if bp == 0 {
		v = a3
		w = c
		x = 780
		y = d
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mU {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = mU + 1
gf:
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[39])))
	vc = m.Env.PyObject_VectorcallMethod(m, vb, b+112, int32(-2147483645), bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vc
	mV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mV {
		goto cr
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mW
	if mW != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cr:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mX = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < mX {
		goto cs
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = mY
	if mY != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mZ {
		goto ct
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = m0
	if m0 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ct:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bF == 0 {
		v = a3
		w = c
		x = 780
		y = 0
		goto a
	}
	if c == 0 {
		goto aC
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m1 {
		goto aC
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m2
	if m2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = m3
	vd = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[40])))
	ve = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(ve)+76))
	if m5 == m3 {
		goto gg
	}
	vf = m.T0[m5].(func(*base.Module, int32, int32, int32) int32)(m, bF, m4, f)
	a = m.M
	m6 = vf
gh:
	m7 = 0
	if m7 <= m6 {
		e = bF
		goto cl
	}
	D = bF
	E = 783
	F = m7
	goto b
gg:
	vg = m.Env.PyObject_SetAttr(m, bF, m4, f)
	a = m.M
	m6 = vg
	goto gh
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	nl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nl {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nl + 1
gi:
	vF = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[31])))
	vG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(vG)+72))
	if nn == 0 {
		goto gj
	}
	vH = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, f, nm)
	a = m.M
	fR = vH
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fR
	dn = 776
	if fR == 0 {
		H = dn
		goto c
	}
	no = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[2])))
	fS = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[36])))
	vK = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, vJ, fS, vK)
	a = m.M
	if ci == 0 {
		goto gl
	}
	np = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < np {
		aV = ci
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = np + 1
	aV = ci
cu:
	vO = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[37])))
	vP = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(vP)+72))
	if nt == 0 {
		goto gm
	}
	vQ = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, aV, ns)
	a = m.M
	bq = vQ
gn:
	if bq == 0 {
		v = a3
		w = c
		x = dn
		y = aV
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nu {
		goto cv
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nv
	if nv != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	vS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = vS
	vT = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[38])))
	if br != 0 {
		goto gp
	}
	nF = bq
gq:
	v = nF
	w = c
	x = 775
	y = 0
	goto a
fB:
	vk = m.Env.PyObject_GetAttr(m, f, nb)
	a = m.M
	aT = vk
	goto fC
fD:
	vo = m.Env.PyObject_GetAttr(m, aT, ne)
	a = m.M
	dm = vo
	goto fE
fF:
	ng = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ng {
		cg = dm
		goto gr
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nh
	if nh != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
gs:
	vp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cg = vp
gr:
	ni = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ni {
		goto cw
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = nj
	if nj != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	vq = m.G17
	if cg != vq {
		dv = c
		goto t
	}
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[41])))
	aU = Fn5402(m, vs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	bG = 768
	if aU == 0 {
		H = bG
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vt = m.G27
	if fQ != vt {
		goto gt
	}
	nk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nk {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = nk + 1
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	dw = G
	goto bE
gt:
	vu = m.G26
	if fQ != vu {
		goto gv
	}
	vv = m.G26
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+44))
	vx = m.T0[vw].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	ch = vx
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	if ch != 0 {
		dw = ch
		goto bE
	}
	goto bD
gv:
	vy = m.G10
	if fQ == vy {
		vz = m.G10
		vA = *(*int32)(unsafe.Add(a, uint32(vz)+44))
		vB = m.T0[vA].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		ch = vB
		goto cx
	}
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[42])))
	vE = m.Env.PyObject_Format(m, G, vD)
	a = m.M
	ch = vE
	goto cx
gj:
	vI = m.Env.PyObject_GetAttr(m, f, nm)
	a = m.M
	fR = vI
	goto gk
gl:
	nq = m.Env.PyErr_Occurred(m)
	a = m.M
	if nq == 0 {
		goto gw
	}
	vL = m.G22
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	vN = m.Env.PyErr_GivenExceptionMatches(m, nq, vM)
	a = m.M
	if vN == 0 {
		H = dn
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gw:
	nr = Fn5413(m, fS)
	a = m.M
	if nr == 0 {
		H = dn
		goto c
	}
	aV = nr
	goto cu
gm:
	vR = m.Env.PyObject_GetAttr(m, aV, ns)
	a = m.M
	bq = vR
	goto gn
gx:
	if c == 0 {
		goto aD
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nG {
		goto aD
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nH
	if nH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nI
	vX = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[31])))
	vY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if nK == nI {
		goto gy
	}
	vZ = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, f, nJ)
	a = m.M
	cj = vZ
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	nL = 778
	if cj != 0 {
		goto gA
	}
	D = bs
	E = nL
	F = 0
	goto b
gp:
	nw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nw {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = nw + 1
gB:
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[39])))
	vW = m.Env.PyObject_VectorcallMethod(m, vV, b+112, int32(-2147483645), br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vW
	nx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nx {
		goto cy
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ny
	if ny != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nz = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < nz {
		goto cz
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = nA
	if nA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	nB = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nB {
		goto cA
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nC
	if nC != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cA:
	nD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nD {
		goto cB
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nE
	if nE != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cB:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bs != 0 {
		goto gx
	}
	nF = 0
	goto gq
gy:
	v0 = m.Env.PyObject_GetAttr(m, f, nJ)
	a = m.M
	cj = v0
	goto gz
gA:
	v1 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[40])))
	v2 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(v2)+76))
	if nN == 0 {
		goto gC
	}
	v3 = m.T0[nN].(func(*base.Module, int32, int32, int32) int32)(m, bs, nM, cj)
	a = m.M
	nO = v3
gD:
	nP = 0
	if nO < nP {
		D = bs
		E = nL
		F = nP
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nQ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nQ {
		goto cC
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = nR
	if nR != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e = bs
	goto cl
gC:
	v4 = m.Env.PyObject_SetAttr(m, bs, nM, cj)
	a = m.M
	nO = v4
	goto gD
f4:
	nS = 0
	nT = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if nS <= nT {
		nU = nT
		goto f5
	}
	D = e
	E = 785
	F = nS
	goto b
cn:
	fV = 0
	wj = m.Env.PyDict_SetItem(m, g, G, e)
	a = m.M
	if fV <= wj {
		goto gE
	}
	D = e
	E = 789
	F = fV
	goto b
f6:
	wd = m.G17
	we = m.Env.PyObject_SetAttr(m, e, nV, wd)
	a = m.M
	nX = we
	goto f7
f8:
	wf = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[43])))
	wg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(wg)+76))
	if n0 == 0 {
		goto gF
	}
	wh = m.T0[n0].(func(*base.Module, int32, int32, int32) int32)(m, e, nZ, bm)
	a = m.M
	n1 = wh
gG:
	n2 = 0
	if n2 <= n1 {
		goto cn
	}
	D = e
	E = 787
	F = n2
	goto b
gF:
	wi = m.Env.PyObject_SetAttr(m, e, nZ, bm)
	a = m.M
	n1 = wi
	goto gG
gE:
	n3 = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[2])))
	fW = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[44])))
	wl = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, wk, fW, wl)
	a = m.M
	if ck == 0 {
		goto gH
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < n4 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = n4 + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	do = ck
gJ:
	wp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	wq = m.G12
	if wp == wq {
		goto gK
	}
	a5 = 0
	dp = -2147483645
	dq = eg
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	wr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ws = Fn5407(m, wr, dq, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ws
	if a5 == 0 {
		goto aF
	}
	ob = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ob {
		goto aF
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = oc
	if oc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aF:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	od = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < od {
		goto cD
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = oe
	if oe != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
cD:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aW
	dr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dr == aW {
		oJ = aW
		goto cc
	}
	of = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < of {
		goto cE
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = og
	if og != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cE:
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oh
	wt = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[31])))
	wu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(wu)+72))
	if oj == oh {
		goto gL
	}
	wv = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, e, oi)
	a = m.M
	f3 = wv
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f3
	ds = 792
	if f3 == 0 {
		D = e
		E = ds
		F = aW
		goto b
	}
	ok = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[2])))
	f4 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[45])))
	wy = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, wx, f4, wy)
	a = m.M
	if cm == 0 {
		goto gN
	}
	ol = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ol {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ol + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cm
	oo = cm
gP:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	op = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < op {
		goto cF
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = oq
	if oq != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	or = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < or {
		goto cG
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = os
	if os != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if dt == oo {
		goto cH
	}
	wC = m.Env.PyObject_GetOptionalAttr(m, l0, G, b+112)
	a = m.M
	if wC != 0 {
		goto gQ
	}
	ot = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ot {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ot + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	ou = e
gS:
	ov = m.Env.PyObject_IsInstance(m, ou, d)
	a = m.M
	if ov == -1 {
		D = e
		E = ds
		F = aW
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ow = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < ow {
		goto cI
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = ox
	if ox != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
cI:
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oy
	if ov == oy {
		goto cH
	}
	wD = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[31])))
	wE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(wE)+72))
	if oA == 0 {
		goto gT
	}
	wF = m.T0[oA].(func(*base.Module, int32, int32) int32)(m, e, oz)
	a = m.M
	du = wF
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	oB = 796
	if du == 0 {
		D = e
		E = oB
		F = aW
		goto b
	}
	wH = m.Env.PyObject_SetAttr(m, l0, G, du)
	a = m.M
	if wH == -1 {
		D = e
		E = oB
		F = aW
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oC = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < oC {
		goto cJ
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = oD
	if oD != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
cH:
	dv = e
	goto t
gH:
	n5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n5 == 0 {
		goto cK
	}
	wm = m.G22
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = m.Env.PyErr_GivenExceptionMatches(m, n5, wn)
	a = m.M
	if wo != 0 {
		goto gV
	}
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n6
	D = e
	E = 790
	F = n6
	goto b
cK:
	fX = Fn5413(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fX
	if fX == 0 {
		oJ = fV
		goto cc
	}
	do = fX
	goto gJ
gV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cK
gK:
	fY = *(*int32)(unsafe.Add(a, uint32(do)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(do)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < n7 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = n7 + 1
gW:
	n8 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < n8 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = n8 + 1
gX:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	f0 = 4
	f1 = b + 112
	n9 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < n9 {
		a5 = cl
		dp = f0
		dq = f1
		goto aE
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = oa
	if oa != 0 {
		a5 = cl
		dp = f0
		dq = f1
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
	a5 = cl
	dp = f0
	dq = f1
	goto aE
gL:
	ww = m.Env.PyObject_GetAttr(m, e, oi)
	a = m.M
	f3 = ww
	goto gM
gN:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om == 0 {
		goto cL
	}
	wz = m.G22
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = m.Env.PyErr_GivenExceptionMatches(m, om, wA)
	a = m.M
	if wB != 0 {
		goto gY
	}
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = on
	D = e
	E = ds
	F = on
	goto b
cL:
	f5 = Fn5413(m, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f5
	if f5 == 0 {
		D = e
		E = ds
		F = aW
		goto b
	}
	oo = f5
	goto gP
gY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cL
gQ:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	if f7 != 0 {
		ou = f7
		goto gS
	}
	D = e
	E = 793
	F = aW
	goto b
gT:
	wG = m.Env.PyObject_GetAttr(m, e, oz)
	a = m.M
	du = wG
	goto gU
dL:
	wV = m.G1
	wW = m.Env.Py_EnterRecursiveCall(m, wV+12782)
	a = m.M
	if wW != 0 {
		goto cM
	}
	po = m.T0[pn].(func(*base.Module, int32, int32, int32) int32)(m, A, bP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if po != 0 {
		am = po
		goto bc
	}
	wX = m.Env.PyErr_Occurred(m)
	a = m.M
	if wX != 0 {
		goto cM
	}
	wY = m.G1
	wZ = m.G20
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	m.Env.PyErr_SetString(m, w0, wY+51519)
	a = m.M
cM:
	am = 0
	goto bc
dM:
	w5 = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	gk = w5
	goto dN
dO:
	if bO == 0 {
		goto aG
	}
	pv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pv {
		goto aG
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pw
	if pw != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aG:
	px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = px
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dQ == px {
		goto aH
	}
	py = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < py {
		goto aH
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pz
	if pz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aH:
	pA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pA
	dR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dR == pA {
		goto aI
	}
	pB = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < pB {
		goto aI
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = pC
	if pC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aI:
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	dS = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = c4
	if dS == pD {
		goto aJ
	}
	pF = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < pF {
		goto aJ
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = pG
	if pG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aJ:
	if aB == 0 {
		goto aK
	}
	pH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pH {
		goto aK
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pI
	if pI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aK:
	if aA == 0 {
		u = ab
		i = aF
		j = aG
		k = aH
		l = aI
		n = aJ
		o = aK
		p = aL
		q = aM
		goto g
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pJ {
		u = ab
		i = aF
		j = aG
		k = aH
		l = aI
		n = aJ
		o = aK
		p = aL
		q = aM
		goto g
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = pK
	if pK != 0 {
		u = ab
		i = aF
		j = aG
		k = aH
		l = aI
		n = aJ
		o = aK
		p = aL
		q = aM
		goto g
	}
	pL = aF
	pM = aG
	pN = aH
	pO = aI
	pP = aJ
	pQ = aK
	pR = aL
	pS = aM
	pT = aA
	goto br
}
func Fn6097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eq, s5, b, f, hS, s6, fh, s7, c4, hT, hU, s8, s9, ta, hV, fi int32
	var a8, tb, hW, tc, hX, td, te, a9, er, hY, hZ, es, tf, tg, th, h0 int32
	var h1, h2, ti, fj, tj, c5, h3, h4, tk, tl, tm, h5, fk, ba, tn, h6 int32
	var to, h7, tp, tq, fl, h8, h9, fm, tr, et, ts, tt, ia, ib, ic, id int32
	var tu, fn, tv, c6, ie, ig, tw, tx, ty, ih, fo, bb, tz, ii, tA, ij int32
	var tB, tC, bc, ik, il, fp, tD, tE, tF, im, in, io, ip, tG, fq, tH int32
	var c7, iq, ir, tI, tJ, tK, is, fr, bd, tL, it, tM, iu, tN, tO, aI int32
	var iv, iw, fs, ft, fu, ix, iy, iz, iA, tP, tQ, eu, fv, iB, iC, iD int32
	var iE, iF, iG, c8, iH, e, ev, iI, iJ, fw, iK, iL, iM, tR, iN, tS int32
	var iO, tT, tU, O, iP, tV, tW, iQ, iR, ew, iS, tX, iT, fx, iU, iV int32
	var c9, tY, tZ, t0, t1, fy, iW, iX, iY, t2, t3, t4, ex, iZ, fz, i0 int32
	var i1, i2, fA, da, db, i3, i4, i5, i6, i7, i8, t5, fB, cv, t6, fC int32
	var i9, t7, t8, t9, fD, ja, jb, h, i, jc, jd, ua, fE, ub, dc, je int32
	var jf, uc, ud, ue, jg, aJ, uf, jh, ug, ji, uh, ui, fF, fG, jj, jk int32
	var fH, uj, uk, cw, fI, jl, jm, fJ, fK, fL, jn, jo, aO, ey, ez, ul int32
	var be, jp, um, p, jq, jr, js, jt, fM, ju, jv, eA, l, eB, un, cx int32
	var uo, up, uq, ur, jw, us, jx, ut, uu, aB, jy, fN, jz, jA, jB, jC int32
	var jD, jE, uv, jF, uw, ux, aP, jG, uy, uz, r, eC, jH, jI, jJ, jK int32
	var jL, jM, jN, fO, uA, fP, jO, uB, uC, fQ, jP, uD, jQ, uE, jR, uF int32
	var uG, aQ, uH, fR, jS, uI, jT, uJ, uK, uL, uM, fS, uN, uO, jU, uP int32
	var jV, jW, cy, jX, R, x, fT, c, C, I, D, n, dd, j, de, t int32
	var fU, u, fV, y, fW, A, df, q, dg, z, S, w, E, v, F, J int32
	var G, K, H, o, bf, uQ, uR, jY, fX, k, jZ, j0, j1, d, j2, j3 int32
	var j4, j5, j6, j7, uS, uT, cz, fY, j8, j9, ka, uU, uV, uW, uX, uY int32
	var uZ, u0, u1, kb, kc, u2, bg, kd, ke, kf, kg, u3, u4, dh, eD, fZ int32
	var u5, kh, u6, ki, u7, u8, aC, f0, kj, kk, kl, km, kn, u9, va, vb int32
	var vc, vd, ve, eE, f1, ko, kp, kq, kr, di, eF, ks, kt, vf, vg, bh int32
	var ku, kv, f2, kw, kx, ky, kz, kA, kB, kC, s, kD, kE, vh, kF, vi int32
	var kG, vj, vk, bi, aR, vl, kH, vm, kI, vn, vo, eG, kJ, kK, f3, kL int32
	var kM, kN, kO, vp, f4, vq, dj, kP, kQ, vr, vs, vt, kR, aK, vu, kS int32
	var vv, kT, vw, vx, aD, kU, kV, kW, vy, f5, vz, dk, kX, kY, vA, vB int32
	var vC, kZ, aS, k0, vD, f6, vE, dl, k1, k2, vF, vG, vH, k3, cA, vI int32
	var vJ, eH, eI, k4, k5, k6, k7, k8, cB, k9, la, vK, lb, lc, ld, le int32
	var lf, lg, f7, lh, li, lj, dm, lk, ll, lm, ln, lo, lp, lq, vL, vM int32
	var vN, vO, aT, lr, ls, lt, g, vP, lu, vQ, vR, cC, dn, lv, lw, f8 int32
	var f9, lx, ly, aU, bj, eJ, eK, vS, lz, lA, lB, lC, lD, ax, lE, lF int32
	var vT, do, vU, lG, ga, vV, vW, vX, vY, aL, vZ, v0, v1, v2, v3, gb int32
	var lH, lI, lJ, lK, B, v4, lL, v5, lM, v6, v7, eL, lN, v8, v9, az int32
	var lO, gc, lP, lQ, lR, lS, lT, wa, lU, lV, wb, gd, wc, dp, lW, lX int32
	var wd, we, wf, lY, ge, wg, lZ, wh, l3, wi, wj, aV, wk, l4, wl, wm int32
	var aW, wn, wo, l5, wp, l6, wq, wr, bk, ws, l7, l8, gf, l9, wt, ma int32
	var mb, mc, md, me, mf, wu, wv, eM, ww, mg, wx, mh, wy, wz, wA, wB int32
	var wC, mi, wD, mj, wE, wF, aM, mk, wG, wH, wI, wJ, aX, ml, mm, wK int32
	var mn, wL, mo, wM, wN, bl, wO, mp, mq, mr, ms, wP, mt, mu, mv, mw int32
	var wQ, mx, wR, my, wS, wT, bm, gg, wU, dq, wV, mz, mA, cD, wW, wX int32
	var mB, wY, mC, wZ, w0, eN, w1, w2, w3, aY, w4, mD, w5, mE, w6, w7 int32
	var gh, w8, mF, mG, gi, w9, xa, cE, gj, mH, mI, gk, gl, gm, mJ, mK int32
	var dr, eO, eP, xb, P, gn, mL, mM, gp, xc, xd, gq, xe, xf, xg, aZ int32
	var xh, xi, gr, gs, mN, mO, mP, mQ, gt, ds, mR, mS, xj, mT, mU, cF int32
	var xk, xl, xm, xn, xo, mV, mW, xp, mX, dt, eQ, mY, mZ, cG, m0, m1 int32
	var eR, T, du, xq, xr, xs, a0, xt, xu, gu, dv, m2, m3, gv, gw, m4 int32
	var m5, bn, eS, eT, xv, aE, xw, m6, m7, xx, xy, xz, xA, xB, m8, m9 int32
	var xC, xD, gx, na, xE, xF, gy, nb, nc, nd, gz, xG, xH, xI, ne, nf int32
	var ng, nh, ni, nj, nk, nl, xJ, xK, nm, dw, xL, xM, dx, nn, xN, xO int32
	var xP, xQ, gA, xR, no, bo, np, xS, nq, xT, nr, xU, xV, a1, dy, xW int32
	var ns, xX, xY, xZ, nt, x0, x1, eU, eV, eW, nu, nv, nw, aN, x2, x3 int32
	var x4, bp, nx, bq, x5, gB, ny, nz, nA, dz, nB, nC, x6, nD, x7, nE int32
	var x8, x9, br, nF, ya, gC, yb, dA, nG, nH, yc, yd, ye, nI, gD, bs int32
	var yf, nJ, yg, nK, yh, yi, bt, nL, nM, nN, nO, nP, nQ, nR, nS, yj int32
	var yk, gE, nT, nU, nV, yl, nW, ym, nX, yn, yo, bu, yp, cH, yq, nY int32
	var yr, nZ, n0, n1, bv, n2, ys, n3, yt, yu, yv, yw, yx, n4, yy, yz int32
	var yA, yB, n5, V, yC, n6, yD, n7, yE, yF, bw, yG, yH, dB, eX, yI int32
	var yJ, yK, yL, gF, yM, bx, n8, n9, dC, gG, yN, oa, gH, ob, oc, gI int32
	var od, oe, of, og, yO, a2, yP, yQ, yR, ay, oh, oi, oj, cI, yS, yT int32
	var cJ, ok, ol, yU, yV, a3, yW, om, on, gJ, yX, yY, yZ, y0, y1, y2 int32
	var oo, op, gK, gL, gM, gN, oq, or, os, y3, cK, ot, ou, ov, ow, ox int32
	var oy, y4, y5, gO, gP, oz, oA, oB, oC, eY, oD, oE, cL, oF, y6, a4 int32
	var oG, y7, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, y8, eZ int32
	var gQ, oT, oU, oV, y9, za, gR, oW, zb, zc, gS, oX, oY, oZ, zd, ze int32
	var zf, a5, zg, zh, gT, gU, o0, o1, o2, o3, dD, o4, gV, o5, cM, o6 int32
	var o7, zi, o8, zj, zk, zl, o9, pa, pb, pc, zm, pd, pe, pf, zn, pg int32
	var ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, pA, by, bz, bA, bB, bC, bD, pB, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, cN, g4, g5, g6, g7, zo, pC, pD, pE, pF, pG, pH, pI int32
	var pJ, dE, zp, zq, cO, zr, pK, pL, g8, zs, zt, pM, g9, dF, pN, pO int32
	var ha, hb, hc, pP, pQ, e0, e1, cP, pR, zu, a6, pS, zv, dG, pT, pU int32
	var pV, pW, hd, pX, pY, pZ, p0, zw, cQ, p1, zx, p2, zy, zz, cR, cS int32
	var cT, p3, p4, p5, p6, p7, he, hf, hg, p8, p9, qa, qb, qc, qd, dH int32
	var dI, qe, e2, e3, e4, e5, qf, hh, hi, hj, hk, bE, zA, qg, zB, qh int32
	var zC, zD, bF, qi, qj, zE, qk, zF, ql, zG, zH, bG, qm, qn, zI, zJ int32
	var zK, qo, a7, e6, qp, qq, qr, qs, qt, qu, hl, qv, qw, qx, qy, qz int32
	var e7, qA, zL, zM, hm, hn, qB, ho, hp, qC, qD, qE, qF, qG, qH, qI int32
	var qJ, qK, hq, hr, dJ, hs, U, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, cU, cV, cW, cX int32
	var cY, bH, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, aA, qX int32
	var ht, qY, qZ, e8, q0, zN, q1, q2, zO, zP, zQ, e9, fa, fb, fc, bI int32
	var q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, aF, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, fd, hu, hv, N, aG, aH, L, re, rf, rg, rh, ri, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz int32
	var rA, rB, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, rC, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW int32
	var rX, rY, rZ, r0, r1, r2, W, X, Y, Z, aa, Q, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, r3, r4, cZ, hw, hx, hy, c0, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, c1, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, c2, c3, fe int32
	var r5, r6, ff, r7, r8, r9, sa, sb, sc, fg, sd, se, sf, sg, sh, si int32
	var sj, sk, sl, d5, d6, sm, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, sn, so, sp, sq, sr, ss, st int32
	var su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ int32
	var sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ int32
	var s0, s1, s2 int32
	var zR, zS, s3, s4 int64
	var zT float64
	_, _, _, _, _, _ = t1, t4, uL, xZ, yw, zQ
	eq = 0
	s5 = m.G0
	b = s5 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eq
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto cJ
	}
	fs = eq
	ft = 0
	fu = 2117
as:
	ix = 0
	cU = fs
	cV = ft
	cW = fu
	cX = ix
	cY = ix
h:
	bH = 0
	qL = cU
	qM = cV
	qN = cW
	qO = cX
	qP = cY
	qQ = bH
	qR = bH
	qS = bH
	qT = bH
	qU = bH
	qV = bH
	qW = bH
cK:
	aA = 0
	bJ = qL
	bK = qM
	bL = qN
	bM = aA
	bN = qO
	bO = qP
	bP = qQ
	bQ = qR
	bR = qS
	bS = qT
	bT = qU
	bU = qV
	bV = qW
	bW = aA
	bX = aA
	bY = aA
	bZ = aA
	b0 = aA
	b1 = aA
	b2 = aA
	b3 = aA
	b4 = aA
	b5 = aA
f:
	fd = 0
	cZ = fd
	hw = bJ
	hx = bK
	hy = bL
	c0 = bM
	hz = bN
	hA = bO
	hB = bP
	hC = bQ
	hD = bR
	hE = bS
	hF = bT
	hG = bU
	hH = bV
	c1 = fd
	hI = bW
	hJ = bX
	hK = bY
	hL = bZ
	hM = b0
	hN = b1
	hO = b2
	hP = b3
	hQ = b4
	hR = b5
	c2 = fd
	c3 = fd
at:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fe == 0 {
		goto o
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < r5 {
		goto o
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = r6
	if r6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
o:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ff == 0 {
		goto p
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < r7 {
		goto p
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = r8
	if r8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
p:
	if c0 == 0 {
		goto q
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < r9 {
		goto q
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = sa
	if sa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
q:
	if cZ == 0 {
		goto r
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < sb {
		goto r
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = sc
	if sc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
r:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fg == 0 {
		goto s
	}
	sd = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < sd {
		goto s
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = se
	if se != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
s:
	if c2 == 0 {
		goto t
	}
	sf = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < sf {
		goto t
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = sg
	if sg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
t:
	if c3 == 0 {
		goto u
	}
	sh = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < sh {
		goto u
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = si
	if si != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
u:
	if c1 == 0 {
		goto v
	}
	sj = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < sj {
		goto v
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = sk
	if sk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
v:
	sl = m.G1
	Fn5700(m, sl+76946, hy, sl+3818)
	a = m.M
	d5 = hw
	d6 = hx
	sm = 0
	d7 = hz
	d8 = hA
	d9 = hB
	ea = hC
	eb = hD
	ec = hE
	ed = hF
	ee = hG
	ef = hH
	eg = hI
	eh = hJ
	ei = hK
	ej = hL
	ek = hM
	el = hN
	em = hO
	en = hP
	eo = hQ
	ep = hR
cL:
	if d6 == 0 {
		goto w
	}
	sn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < sn {
		goto w
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = so
	if so != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
w:
	if d5 == 0 {
		goto x
	}
	sp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < sp {
		goto x
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = sq
	if sq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
x:
	if d7 == 0 {
		goto y
	}
	sr = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < sr {
		goto y
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = ss
	if ss != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
y:
	if d8 == 0 {
		goto z
	}
	st = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < st {
		goto z
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = su
	if su != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
z:
	if ec == 0 {
		goto A
	}
	sv = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < sv {
		goto A
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = sw
	if sw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
A:
	if ed == 0 {
		goto B
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < sx {
		goto B
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = sy
	if sy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
B:
	if ea == 0 {
		goto C
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < sz {
		goto C
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = sA
	if sA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
C:
	if ee == 0 {
		goto D
	}
	sB = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < sB {
		goto D
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = sC
	if sC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
D:
	if eb == 0 {
		goto E
	}
	sD = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < sD {
		goto E
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = sE
	if sE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
E:
	if ef == 0 {
		goto F
	}
	sF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < sF {
		goto F
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = sG
	if sG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
F:
	if d9 == 0 {
		goto G
	}
	sH = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < sH {
		goto G
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = sI
	if sI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
G:
	if ep == 0 {
		goto H
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sJ {
		goto H
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = sK
	if sK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
H:
	if eo == 0 {
		goto I
	}
	sL = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < sL {
		goto I
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = sM
	if sM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
I:
	if en == 0 {
		goto J
	}
	sN = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sN {
		goto J
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sO
	if sO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
J:
	if em == 0 {
		goto K
	}
	sP = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sP {
		goto K
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sQ
	if sQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
K:
	if el == 0 {
		goto L
	}
	sR = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sR {
		goto L
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sS
	if sS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
L:
	if ek == 0 {
		goto M
	}
	sT = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < sT {
		goto M
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sU
	if sU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
M:
	if ej == 0 {
		goto N
	}
	sV = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < sV {
		goto N
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = sW
	if sW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
N:
	if ei == 0 {
		goto O
	}
	sX = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < sX {
		goto O
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = sY
	if sY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
O:
	if eh == 0 {
		goto P
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < sZ {
		goto P
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = s0
	if s0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
P:
	if eg == 0 {
		goto Q
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < s1 {
		goto Q
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = s2
	if s2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
Q:
	m.G0 = b + 176
	return sm
a:
	r3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < r3 {
		goto au
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = r4
	if r4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	cZ = W
	hw = X
	hx = aa
	hy = Y
	c0 = Z
	hz = ab
	hA = ac
	hB = ad
	hC = ae
	hD = af
	hE = ag
	hF = ah
	hG = ai
	hH = aj
	c1 = ak
	hI = al
	hJ = am
	hK = an
	hL = ao
	hM = ap
	hN = aq
	hO = ar
	hP = as
	hQ = at
	hR = au
	c2 = av
	c3 = aw
	goto at
av:
	r2 = 0
	W = rC
	X = rD
	Y = rE
	Z = rF
	aa = rG
	Q = rH
	ab = rI
	ac = rJ
	ad = rK
	ae = rL
	af = rM
	ag = rN
	ah = rO
	ai = rP
	aj = rQ
	ak = r2
	al = rR
	am = rS
	an = rT
	ao = rU
	ap = rV
	aq = rW
	ar = rX
	as = rY
	at = rZ
	au = r0
	av = r1
	aw = r2
	goto a
d:
	rC = b6
	rD = b7
	rE = b8
	rF = b9
	rG = ca
	rH = cb
	rI = cc
	rJ = cd
	rK = ce
	rL = cf
	rM = cg
	rN = ch
	rO = ci
	rP = cj
	rQ = ck
	rR = cl
	rS = cm
	rT = cn
	rU = co
	rV = cp
	rW = cq
	rX = cr
	rY = cs
	rZ = ct
	r0 = cu
	r1 = 0
	goto av
aw:
	rB = 0
	b6 = rB
	b7 = re
	b8 = rf
	b9 = rB
	ca = rg
	cb = rh
	cc = ri
	cd = rj
	ce = rk
	cf = rl
	cg = rm
	ch = rn
	ci = ro
	cj = rp
	ck = rq
	cl = rr
	cm = rs
	cn = rt
	co = ru
	cp = rv
	cq = rw
	cr = rx
	cs = ry
	ct = rz
	cu = rA
	goto d
c:
	L = 0
	re = L
	rf = aG
	rg = aH
	rh = f
	ri = L
	rj = L
	rk = L
	rl = L
	rm = L
	rn = L
	ro = L
	rp = L
	rq = L
	rr = L
	rs = L
	rt = L
	ru = L
	rv = L
	rw = L
	rx = L
	ry = L
	rz = L
	rA = L
	goto aw
ax:
	aG = 2118
	aH = es
	goto c
ay:
	aG = 2119
	aH = 0
	goto c
R:
	N = 0
	re = e
	rf = hu
	rg = f
	rh = O
	ri = hv
	rj = N
	rk = N
	rl = N
	rm = N
	rn = N
	ro = N
	rp = N
	rq = N
	rr = N
	rs = N
	rt = N
	ru = N
	rv = N
	rw = N
	rx = N
	ry = N
	rz = N
	rA = N
	goto aw
az:
	aF = 0
	bJ = e
	bK = f
	bL = q3
	bM = q4
	bN = q5
	bO = q6
	bP = q7
	bQ = q8
	bR = q9
	bS = ra
	bT = rb
	bU = rc
	bV = rd
	bW = aF
	bX = aF
	bY = aF
	bZ = aF
	b0 = aF
	b1 = aF
	b2 = aF
	b3 = aF
	b4 = aF
	b5 = aF
	goto f
m:
	bI = 0
	q3 = e9
	q4 = fa
	q5 = fb
	q6 = fc
	q7 = bI
	q8 = bI
	q9 = bI
	ra = bI
	rb = bI
	rc = bI
	rd = bI
	goto az
aA:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qY = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < qY {
		goto aB
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = qZ
	if qZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
aB:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e8
	q0 = 2123
	zN = Fn5919(m)
	a = m.M
	if zN == e8 {
		goto cM
	}
	e9 = q0
	fa = cv
	fb = e8
	fc = 0
	goto m
cN:
	iy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iy {
		goto aC
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iz
	if iz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aC:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iA
	tP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	tQ = m.G12
	if tP == tQ {
		goto cO
	}
	iF = b + 116
	iG = iA
	c8 = aI
	iH = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iG
	e = Fn5687(m, c8, iF, iH)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ev == 0 {
		goto S
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < iI {
		goto S
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = iJ
	if iJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
S:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fw
	iK = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iK {
		goto aD
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = iL
	if iL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aD:
	if e != 0 {
		goto cQ
	}
	iM = 0
	cU = iM
	cV = f
	cW = iv
	cX = fw
	cY = iM
	goto h
cJ:
	hS = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[46])))
	fh = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[47])))
	s7 = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	c4 = m.Env.X_PyDict_GetItem_KnownHash(m, s6, fh, s7)
	a = m.M
	if c4 == 0 {
		goto cR
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hT {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hT + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c4
	a8 = c4
cT:
	tb = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[48])))
	tc = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(tc)+72))
	if hX == 0 {
		goto cU
	}
	td = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, a8, hW)
	a = m.M
	a9 = td
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
	er = 2117
	if a9 != 0 {
		goto cW
	}
	aG = er
	aH = 0
	goto c
cR:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto aE
	}
	s8 = m.G22
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = m.Env.PyErr_GivenExceptionMatches(m, hU, s9)
	a = m.M
	if ta != 0 {
		goto cX
	}
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hV
	aG = 2117
	aH = hV
	goto c
aE:
	fi = Fn5703(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fi
	if fi != 0 {
		a8 = fi
		goto cT
	}
	aG = 2117
	aH = 0
	goto c
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cU:
	te = m.Env.PyObject_GetAttr(m, a8, hW)
	a = m.M
	a9 = te
	goto cV
cW:
	hY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hY {
		goto aF
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hZ
	if hZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aF:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[49])))
	th = m.Env.PyDict_SetItem(m, f, a9, tg)
	a = m.M
	if th < es {
		aG = er
		aH = es
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < h0 {
		goto aG
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = h1
	if h1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aG:
	h2 = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[46])))
	fj = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[47])))
	tj = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, ti, fj, tj)
	a = m.M
	if c5 == 0 {
		goto cY
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < h3 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = h3 + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c5
	ba = c5
c0:
	tn = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[50])))
	to = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(to)+72))
	if h7 == 0 {
		goto c1
	}
	tp = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ba, h6)
	a = m.M
	fl = tp
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fl
	if fl == 0 {
		goto ax
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < h8 {
		goto aH
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = h9
	if h9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aH:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fm
	tr = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[51])))
	tt = m.Env.PyDict_SetItem(m, f, et, ts)
	a = m.M
	if tt < fm {
		aG = er
		aH = fm
		goto c
	}
	ia = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ia {
		goto aI
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ib
	if ib != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aI:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ic
	id = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[46])))
	fn = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[47])))
	tv = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	c6 = m.Env.X_PyDict_GetItem_KnownHash(m, tu, fn, tv)
	a = m.M
	if c6 == ic {
		goto c3
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ie {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ie + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c6
	bb = c6
c5:
	tz = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[52])))
	tA = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if ij == 0 {
		goto c6
	}
	tB = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, bb, ii)
	a = m.M
	bc = tB
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	if bc == 0 {
		goto ay
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ik {
		goto aJ
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = il
	if il != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aJ:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fp
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[53])))
	tF = m.Env.PyDict_SetItem(m, f, bc, tE)
	a = m.M
	if tF < fp {
		aG = er
		aH = fp
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < im {
		goto aK
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = in
	if in != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = io
	ip = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[46])))
	fq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[54])))
	tH = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	c7 = m.Env.X_PyDict_GetItem_KnownHash(m, tG, fq, tH)
	a = m.M
	if c7 == io {
		goto c8
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iq {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iq + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	bd = c7
da:
	tL = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[55])))
	tM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if iu == 0 {
		goto db
	}
	tN = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, bd, it)
	a = m.M
	aI = tN
dc:
	iv = 2122
	if aI != 0 {
		goto cN
	}
	iw = iv
dd:
	fs = 0
	ft = f
	fu = iw
	goto as
cY:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto aL
	}
	tk = m.G22
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	tm = m.Env.PyErr_GivenExceptionMatches(m, h4, tl)
	a = m.M
	if tm != 0 {
		goto de
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h5
	aG = 2118
	aH = h5
	goto c
aL:
	fk = Fn5703(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fk
	if fk == 0 {
		goto ax
	}
	ba = fk
	goto c0
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
c1:
	tq = m.Env.PyObject_GetAttr(m, ba, h6)
	a = m.M
	fl = tq
	goto c2
c3:
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig == 0 {
		goto aM
	}
	tw = m.G22
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_GivenExceptionMatches(m, ig, tx)
	a = m.M
	if ty != 0 {
		goto df
	}
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ih
	aG = 2119
	aH = ih
	goto c
aM:
	fo = Fn5703(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fo
	if fo == 0 {
		goto ay
	}
	bb = fo
	goto c5
df:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
c6:
	tC = m.Env.PyObject_GetAttr(m, bb, ii)
	a = m.M
	bc = tC
	goto c7
c8:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto aN
	}
	tI = m.G22
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_GivenExceptionMatches(m, ir, tJ)
	a = m.M
	if tK != 0 {
		goto dg
	}
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = is
	fs = is
	ft = f
	fu = 2122
	goto as
aN:
	fr = Fn5703(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fr
	if fr != 0 {
		bd = fr
		goto da
	}
	iw = 2122
	goto dd
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
db:
	tO = m.Env.PyObject_GetAttr(m, bd, it)
	a = m.M
	aI = tO
	goto dc
cO:
	eu = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	fv = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < iB {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = iB + 1
dh:
	iC = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < iC {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = iC + 1
di:
	iD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iD {
		goto aO
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iE
	if iE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aO:
	iF = b + 112
	iG = eu
	c8 = fv
	iH = 2
	goto cP
cQ:
	tR = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[56])))
	tS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(tS)+72))
	if iO == 0 {
		goto dj
	}
	tT = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, l0, iN)
	a = m.M
	O = tT
dk:
	if O != 0 {
		goto dl
	}
	cU = e
	cV = f
	cW = 2123
	cX = fw
	cY = 0
	goto h
dj:
	tU = m.Env.PyObject_GetAttr(m, l0, iN)
	a = m.M
	O = tU
	goto dk
dl:
	iP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	tV = m.G13
	if iP == tV {
		goto dm
	}
	tW = m.G14
	if iP != tW {
		goto dn
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if iQ != 2 {
		c9 = iQ
		goto aP
	}
	iR = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < iS {
		iT = iR
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = iS + 1
	tX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iT = tX
do:
	fx = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(fx)))
	if iU <= 1073741823 {
		i1 = iU
		i2 = ew
		fA = fx
		goto aQ
	}
	da = ew
	db = fx
aR:
	i3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i3 {
		h = da
		i = db
		goto T
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i4
	if i4 != 0 {
		h = da
		i = db
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = da
	i = db
T:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jc
	jd = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[46])))
	fE = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[54])))
	ub = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	dc = m.Env.X_PyDict_GetItem_KnownHash(m, ua, fE, ub)
	a = m.M
	if dc == jc {
		goto dp
	}
	je = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < je {
		aJ = dc
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = je + 1
	aJ = dc
aS:
	uf = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[57])))
	ug = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(ug)+72))
	if ji == 0 {
		goto dq
	}
	uh = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, aJ, jh)
	a = m.M
	fF = uh
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fF
	fG = 2124
	if fF == 0 {
		e9 = fG
		fa = aJ
		fb = h
		fc = i
		goto m
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jj {
		goto aT
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jk
	if jk != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aT:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	uj = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	uk = m.G12
	if uj == uk {
		goto ds
	}
	aO = 0
	ey = b + 112 | 4
	ez = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	ul = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[58])))
	if be == 0 {
		cU = e
		cV = f
		cW = fG
		cX = h
		cY = i
		goto h
	}
	jp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jp {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jp + 1
dt:
	um = *(*int32)(unsafe.Add(a, uint32(b)+172))
	p = m.Env.PyObject_Vectorcall(m, um, ey, ez, be)
	a = m.M
	if aO == 0 {
		goto V
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jq {
		goto V
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jr
	if jr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < js {
		goto aU
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jt
	if jt != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aU:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ju = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < ju {
		goto aV
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = jv
	if jv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
aV:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eA
	if p == eA {
		cU = e
		cV = f
		cW = fG
		cX = h
		cY = i
		goto h
	}
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l != 0 {
		goto du
	}
	eB = 0
	jz = 2126
	jA = eB
	jB = eB
	jC = eB
	jD = eB
dv:
	qL = e
	qM = f
	qN = jz
	qO = h
	qP = i
	qQ = eA
	qR = jA
	qS = jB
	qT = p
	qU = jC
	qV = jD
	qW = 0
	goto cK
dw:
	i6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i6 {
		goto aW
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i7
	if i7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aW:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t5 = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(t5)+112))
	cv = m.T0[fB].(func(*base.Module, int32) int32)(m, i8)
	a = m.M
	if cv != 0 {
		goto dx
	}
	qX = 0
	goto aA
aX:
	hu = 2123
	hv = 0
	goto R
dn:
	i5 = m.Env.PyObject_GetIter(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i5
	if i5 != 0 {
		goto dw
	}
	goto aX
aQ:
	*(*int32)(unsafe.Add(a, uint32(fA))) = i1 + 1
	da = i2
	db = fA
	goto aR
dy:
	ex = *(*int32)(unsafe.Add(a, uint32(O)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < iZ {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = iZ + 1
dz:
	fz = *(*int32)(unsafe.Add(a, uint32(O)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741824 <= i0 {
		da = ex
		db = fz
		goto aR
	}
	i1 = i0
	i2 = ex
	fA = fz
	goto aQ
aP:
	if c9 < 3 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	tY = m.G1
	tZ = m.G9
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_Format(m, t0, tY+124945, b+48)
	a = m.M
	goto aX
dm:
	iV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if iV == 2 {
		goto dy
	}
	c9 = iV
	goto aP
dA:
	fy = 0
	iW = 2123
	if c9 < fy {
		hu = iW
		hv = fy
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c9
	iX = m.G1
	if c9 == 1 {
		goto dB
	}
	iY = 27635
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iX + iY
	t2 = m.G9
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	t4 = m.Env.PyErr_Format(m, t3, iX+53039, b+64)
	a = m.M
	hu = iW
	hv = fy
	goto R
dB:
	iY = 125320
	goto dC
dx:
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fC = m.T0[fB].(func(*base.Module, int32) int32)(m, t6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	if fC == 0 {
		qX = 1
		goto aA
	}
	i9 = 0
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t8 = m.T0[fB].(func(*base.Module, int32) int32)(m, t7)
	a = m.M
	t9 = Fn5922(m, t8, 2)
	a = m.M
	if !(i9 <= t9) {
		e9 = 2123
		fa = cv
		fb = i9
		fc = 0
		goto m
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ja = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < ja {
		goto aY
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = jb
	if jb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	h = cv
	i = fC
	goto T
aZ:
	cU = e
	cV = f
	cW = 2124
	cX = h
	cY = i
	goto h
dp:
	jf = m.Env.PyErr_Occurred(m)
	a = m.M
	if jf == 0 {
		goto dD
	}
	uc = m.G22
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_GivenExceptionMatches(m, jf, ud)
	a = m.M
	if ue == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	jg = Fn5703(m, fE)
	a = m.M
	if jg == 0 {
		goto aZ
	}
	aJ = jg
	goto aS
dq:
	ui = m.Env.PyObject_GetAttr(m, aJ, jh)
	a = m.M
	fF = ui
	goto dr
ds:
	cw = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jl {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = jl + 1
dE:
	jm = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < jm {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = jm + 1
dF:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fI
	fK = 2
	fL = b + 112
	jn = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < jn {
		aO = cw
		ey = fL
		ez = fK
		goto U
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = jo
	if jo != 0 {
		aO = cw
		ey = fL
		ez = fK
		goto U
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	aO = cw
	ey = fL
	ez = fK
	goto U
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aB
	jE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jE {
		jF = aB
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = jE + 1
	uv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jF = uv
dH:
	uw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = uw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jF
	ux = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aP
	if aP == 0 {
		jN = aB
		goto dI
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jG {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = jG + 1
dJ:
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[60])))
	r = m.Env.PyObject_VectorcallMethod(m, uz, b+112, int32(-2147483647), aP)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if eC == 0 {
		goto W
	}
	jH = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < jH {
		goto W
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = jI
	if jI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jJ {
		goto a0
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jK
	if jK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jL {
		goto a1
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jM
	if jM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a1:
	if r != 0 {
		goto dK
	}
	jN = 0
dI:
	fO = m.G5
	q3 = jy
	q4 = jN
	q5 = h
	q6 = i
	q7 = eA
	q8 = fO
	q9 = fO
	ra = p
	rb = l
	rc = fO
	rd = 0
	goto az
du:
	un = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(un)))
	if 1073741823 < cx {
		goto X
	}
	uo = m.G5
	*(*int32)(unsafe.Add(a, uint32(uo))) = cx + 1
	if cx == 1073741823 {
		goto X
	}
	up = m.G5
	*(*int32)(unsafe.Add(a, uint32(up))) = cx + 2
	if 1073741821 < cx {
		goto X
	}
	uq = m.G5
	*(*int32)(unsafe.Add(a, uint32(uq))) = cx + 3
X:
	ur = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[61])))
	us = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(us)+72))
	if jx == 0 {
		goto dL
	}
	ut = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, l0, jw)
	a = m.M
	aB = ut
dM:
	jy = 2131
	fN = m.G5
	if aB != 0 {
		goto dG
	}
	jz = jy
	jA = fN
	jB = fN
	jC = l
	jD = fN
	goto dv
dL:
	uu = m.Env.PyObject_GetAttr(m, l0, jw)
	a = m.M
	aB = uu
	goto dM
dK:
	uA = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[62])))
	jO = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < jO {
		fQ = fP
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = jO + 1
	uB = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[62])))
	fQ = uC
dN:
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jP
	uD = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[63])))
	uE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(uE)+72))
	if jR == jP {
		goto dO
	}
	uF = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, e, jQ)
	a = m.M
	aQ = uF
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	uH = m.G5
	fR = 0
	jS = 2133
	if aQ == fR {
		dJ = uH
		hs = fR
		goto a2
	}
	uI = m.G5
	if aQ != uI {
		goto dQ
	}
	jT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = jT + 20102
	uJ = m.G4
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_Format(m, uK, jT+125025, b)
	a = m.M
	uM = m.G5
	dJ = uM
	hs = fR
a2:
	U = 0
	dK = U
	dL = jS
	dM = U
	dN = fQ
	dO = U
	dP = dJ
	dQ = dJ
	dR = dJ
	dS = hs
	dT = U
	dU = U
	dV = U
	dW = U
	dX = U
	dY = U
	dZ = U
	d0 = U
	d1 = U
	d2 = U
	d3 = U
	d4 = U
Y:
	if dN == 0 {
		cZ = dK
		hw = e
		hx = f
		hy = dL
		c0 = dM
		hz = h
		hA = i
		hB = dO
		hC = dP
		hD = dQ
		hE = p
		hF = l
		hG = dR
		hH = r
		c1 = dS
		hI = dT
		hJ = dU
		hK = dV
		hL = dW
		hM = dX
		hN = dY
		hO = dZ
		hP = d0
		hQ = d1
		hR = d2
		c2 = d3
		c3 = d4
		goto at
	}
	W = dK
	X = e
	Y = dL
	Z = dM
	aa = f
	Q = dN
	ab = h
	ac = i
	ad = dO
	ae = dP
	af = dQ
	ag = p
	ah = l
	ai = dR
	aj = r
	ak = dS
	al = dT
	am = dU
	an = dV
	ao = dW
	ap = dX
	aq = dY
	ar = dZ
	as = d0
	at = d1
	au = d2
	av = d3
	aw = d4
	goto a
dO:
	uG = m.Env.PyObject_GetAttr(m, e, jQ)
	a = m.M
	aQ = uG
	goto dP
dQ:
	fS = 0
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[64])))
	jU = Fn5917(m, aQ, fS, uO, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jU
	uP = m.G5
	if jU == fS {
		dJ = uP
		hs = fS
		goto a2
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jV {
		goto a3
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jW
	if jW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a3:
	cy = b + 116
	jX = b + 112 | 4
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	Fn5650(m, R)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	fT = m.G5
	C = fQ
	D = R
	dd = fT
	de = fT
	fU = R
	fV = R
	fW = R
	df = R
	dg = R
	S = R
	E = R
	F = R
	G = R
	H = R
	bf = fT
	c = C
	I = D
	n = dd
	j = de
	t = fU
	u = fV
	y = fW
	A = df
	q = dg
	z = S
	w = E
	v = F
	J = G
	K = H
	o = bf
b:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jY = Fn5918(m, x, uQ, b+164, b+172, b+168, uR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jY
	fX = 0
	switch jY + 1 {
	case 0:
		dK = fX
		dL = jS
		dM = x
		dN = c
		dO = I
		dP = o
		dQ = n
		dR = j
		dS = R
		dT = t
		dU = u
		dV = y
		dW = A
		dX = q
		dY = z
		dZ = w
		d0 = v
		d1 = J
		d2 = K
		d3 = fX
		d4 = fX
		goto Y
	case 1:
		goto dR
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if K == 0 {
		goto Z
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jZ {
		goto Z
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = j0
	if j0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j1
	d = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if J == j1 {
		goto aa
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j2 {
		goto aa
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j3
	if j3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j4 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j4 + 1
dS:
	if I == 0 {
		goto ab
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j5 {
		goto ab
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j6
	if j6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uS = m.G26
	uT = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[65])))
	if j7 != uS {
		goto dT
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fY&1 == 0 {
		goto dU
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < j8 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = j8 + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cz
	s = cz
dW:
	kD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kD {
		goto a4
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kE
	if kE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	vh = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[66])))
	vi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(vi)+72))
	if kG == 0 {
		goto dX
	}
	vj = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, d, kF)
	a = m.M
	bi = vj
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	aR = 0
	if bi == aR {
		goto a5
	}
	vl = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[67])))
	vm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(vm)+72))
	if kI == 0 {
		goto dZ
	}
	vn = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, e, kH)
	a = m.M
	eG = vn
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eG
	if eG == 0 {
		goto a5
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kJ {
		goto a6
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kK
	if kK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kL = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < kL {
		goto a7
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = kM
	if kM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if bi != eG {
		goto d1
	}
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kN
	kO = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[46])))
	f4 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[68])))
	vq = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	dj = m.Env.X_PyDict_GetItem_KnownHash(m, vp, f4, vq)
	a = m.M
	if dj == kN {
		goto d2
	}
	kP = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kP {
		aK = dj
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = kP + 1
	aK = dj
a8:
	vu = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[69])))
	vv = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(vv)+72))
	if kT == 0 {
		goto d3
	}
	vw = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, aK, kS)
	a = m.M
	aD = vw
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	if aD == 0 {
		hp = aK
		goto ac
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kU {
		goto a9
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kV
	if kV != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a9:
	kW = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[46])))
	f5 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[70])))
	vz = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, vy, f5, vz)
	a = m.M
	if dk == 0 {
		goto d5
	}
	kX = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kX {
		aS = dk
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = kX + 1
	aS = dk
ba:
	k0 = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[46])))
	f6 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[70])))
	vE = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	dl = m.Env.X_PyDict_GetItem_KnownHash(m, vD, f6, vE)
	a = m.M
	if dl == 0 {
		goto d6
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < k1 {
		cA = dl
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = k1 + 1
	cA = dl
bb:
	vI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	vJ = m.G12
	if vI == vJ {
		goto d7
	}
	k8 = cy
	cB = 0
	k9 = aD
	la = -2147483646
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cB
	vK = Fn5687(m, k9, k8, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vK
	if cB == 0 {
		goto ad
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < lb {
		goto ad
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = lc
	if lc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ld = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ld {
		goto bc
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = le
	if le != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bc:
	lf = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lf {
		goto bd
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lg
	if lg != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bd:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lh = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < lh {
		goto be
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = li
	if li != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
be:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lj
	dm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dm != 0 {
		goto d9
	}
	lk = 0
	qD = lj
	qE = lk
	qF = lk
ea:
	W = qD
	X = e
	Y = 2135
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = 0
	al = t
	am = u
	an = y
	ao = A
	ap = q
	aq = z
	ar = w
	as = v
	at = d
	au = k
	av = qE
	aw = qF
	goto a
a5:
	hr = 0
	W = hr
	X = e
	Y = 2134
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = hr
	al = t
	am = u
	an = y
	ao = A
	ap = q
	aq = z
	ar = w
	as = v
	at = d
	au = k
	av = hr
	aw = aR
	goto a
bf:
	hq = 0
	W = hq
	X = e
	Y = qH
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = hq
	al = t
	am = u
	an = y
	ao = A
	ap = q
	aq = qI
	ar = qJ
	as = qK
	at = d
	au = k
	av = hq
	aw = aR
	goto a
bg:
	qH = qG
	qI = z
	qJ = w
	qK = v
	goto bf
bh:
	qG = 2135
	goto bg
bi:
	qD = qC
	qE = 0
	qF = aR
	goto ea
ac:
	qC = hp
	goto bi
bj:
	qC = 0
	goto bi
bk:
	ho = 0
	W = qB
	X = e
	Y = 2141
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = ho
	al = t
	am = u
	an = y
	ao = A
	ap = q
	aq = z
	ar = ax
	as = g
	at = d
	au = k
	av = ho
	aw = ho
	goto a
bl:
	hn = 0
	W = hn
	X = e
	Y = 2144
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = hn
	al = t
	am = u
	an = y
	ao = A
	ap = q
	aq = z
	ar = B
	as = g
	at = d
	au = k
	av = hn
	aw = aR
	goto a
eb:
	hm = 0
	W = hl
	X = e
	Y = 2149
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = hm
	al = t
	am = u
	an = y
	ao = A
	ap = a7
	aq = az
	ar = B
	as = g
	at = d
	au = k
	av = hm
	aw = hm
	goto a
dR:
	kd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kd {
		goto bm
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ke
	if ke != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bm:
	kf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kf {
		goto bn
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kg
	if kg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[71])))
	dh = Fn5681(m, u4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dh
	eD = 2181
	fZ = 0
	if dh == fZ {
		bJ = e
		bK = f
		bL = eD
		bM = fZ
		bN = h
		bO = i
		bP = I
		bQ = o
		bR = n
		bS = p
		bT = l
		bU = j
		bV = r
		bW = t
		bX = u
		bY = y
		bZ = A
		b0 = q
		b1 = z
		b2 = w
		b3 = v
		b4 = J
		b5 = K
		goto f
	}
	u5 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[72])))
	u6 = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(u6)+72))
	if ki == 0 {
		goto ec
	}
	u7 = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, dh, kh)
	a = m.M
	aC = u7
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	if aC == 0 {
		bJ = e
		bK = f
		bL = eD
		bM = fZ
		bN = h
		bO = i
		bP = I
		bQ = o
		bR = n
		bS = p
		bT = l
		bU = j
		bV = r
		bW = t
		bX = u
		bY = y
		bZ = A
		b0 = q
		b1 = z
		b2 = w
		b3 = v
		b4 = J
		b5 = K
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kj = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < kj {
		goto bo
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = kk
	if kk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
bo:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < km {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = km + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	kn = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u9
	va = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[74])))
	vb = m.Env.PyObject_VectorcallMethod(m, va, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vb
	Fn5650(m, r)
	a = m.M
	vc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if vc != 0 {
		goto ef
	}
	bJ = e
	bK = f
	bL = 2186
	bM = kl
	bN = h
	bO = i
	bP = I
	bQ = o
	bR = n
	bS = p
	bT = l
	bU = j
	bV = r
	bW = t
	bX = u
	bY = y
	bZ = A
	b0 = q
	b1 = z
	b2 = w
	b3 = v
	b4 = J
	b5 = K
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	if bg != 0 {
		s = bg
		goto dW
	}
	b6 = 0
	b7 = e
	b8 = 2133
	b9 = x
	ca = f
	cb = c
	cc = h
	cd = i
	ce = c
	cf = o
	cg = n
	ch = p
	ci = l
	cj = j
	ck = r
	cl = t
	cm = u
	cn = y
	co = A
	cp = q
	cq = z
	cr = w
	cs = v
	ct = d
	cu = k
	goto d
eg:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j9 != 0 {
		goto eh
	}
	kc = kb
ei:
	u2 = m.Env.PyLong_FromLong(m, kc+1)
	a = m.M
	bg = u2
	goto i
dT:
	uZ = m.G10
	if j7 != uZ {
		goto ej
	}
	zT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	u0 = m.Env.PyFloat_FromDouble(m, base.F64_add(zT, float64(1)))
	a = m.M
	bg = u0
	goto i
dU:
	j9 = fY & 2
	ka = int32(uint32(fY) >> 3)
	if ka == 1 {
		goto eg
	}
	if ka != 2 {
		goto ek
	}
	zR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	zS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	s3 = zR<<30 | zS
	if j9 != 0 {
		goto el
	}
	s4 = s3
em:
	uU = m.Env.PyLong_FromLongLong(m, s4+1)
	a = m.M
	bg = uU
	goto i
ek:
	uV = m.G26
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+48))
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.T0[uX].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	bg = uY
	goto i
el:
	s4 = 0 - s3
	goto em
ej:
	u1 = m.Env.PyNumber_Add(m, c, cz)
	a = m.M
	bg = u1
	goto i
eh:
	kc = 0 - kb
	goto ei
ec:
	u8 = m.Env.PyObject_GetAttr(m, dh, kh)
	a = m.M
	aC = u8
	goto ed
ef:
	vd = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ve = m.G12
	if vd == ve {
		goto en
	}
	di = aC
	eF = 0
	ks = -2147483647
	kt = jX
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eF
	vf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = vf
	vg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[75])))
	if bh == 0 {
		bJ = e
		bK = f
		bL = eD
		bM = eF
		bN = h
		bO = i
		bP = I
		bQ = o
		bR = n
		bS = p
		bT = l
		bU = j
		bV = r
		bW = t
		bX = u
		bY = y
		bZ = A
		b0 = q
		b1 = z
		b2 = w
		b3 = v
		b4 = J
		b5 = K
		goto f
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ku {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ku + 1
ep:
	kv = m.Env.PyObject_Vectorcall(m, di, kt, ks, bh)
	a = m.M
	Fn5650(m, eF)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kw = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < kw {
		goto bp
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = kx
	if kx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ky = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ky {
		goto bq
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kz
	if kz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bq:
	kA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kA {
		goto br
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kB
	if kB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
br:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kC
	if kv != 0 {
		d5 = e
		d6 = f
		sm = kv
		d7 = h
		d8 = i
		d9 = I
		ea = o
		eb = n
		ec = p
		ed = l
		ee = j
		ef = r
		eg = t
		eh = u
		ei = y
		ej = A
		ek = q
		el = z
		em = w
		en = v
		eo = J
		ep = K
		goto cL
	}
	bJ = e
	bK = f
	bL = eD
	bM = kC
	bN = h
	bO = i
	bP = I
	bQ = o
	bR = n
	bS = p
	bT = l
	bU = j
	bV = r
	bW = t
	bX = u
	bY = y
	bZ = A
	b0 = q
	b1 = z
	b2 = w
	b3 = v
	b4 = J
	b5 = K
	goto f
en:
	eE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ko {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = ko + 1
eq:
	kp = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kp {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kp + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eE
	kq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kq {
		goto bs
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kr
	if kr != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bs:
	di = eE
	eF = f1
	ks = 2
	kt = b + 112
	goto eo
dX:
	vk = m.Env.PyObject_GetAttr(m, d, kF)
	a = m.M
	bi = vk
	goto dY
dZ:
	vo = m.Env.PyObject_GetAttr(m, e, kH)
	a = m.M
	eG = vo
	goto d0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	vP = m.G5
	if l2 != vP {
		goto es
	}
	B = w
et:
	v4 = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[76])))
	v5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(v5)+72))
	if lM == 0 {
		goto eu
	}
	v6 = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, d, lL)
	a = m.M
	eL = v6
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eL
	if eL == 0 {
		goto bl
	}
	lN = m.Env.PyDict_GetItemWithError(m, f, eL)
	a = m.M
	if lN != 0 {
		az = lN
		goto ew
	}
	v8 = m.G5
	v9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v9 != 0 {
		goto bl
	}
	az = v8
ew:
	lO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lO {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = lO + 1
ex:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lP = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < lP {
		goto bt
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = lQ
	if lQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bt:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lR
	if z == lR {
		goto ae
	}
	lS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lS {
		goto ae
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lT
	if lT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	wa = m.G5
	if az == wa {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	lU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lU {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lU + 1
ez:
	lV = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[46])))
	gd = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[77])))
	wc = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	dp = m.Env.X_PyDict_GetItem_KnownHash(m, wb, gd, wc)
	a = m.M
	if dp == 0 {
		goto eA
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lW {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = lW + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dp
	bE = dp
eC:
	zA = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[78])))
	zB = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(zB)+72))
	if qh == 0 {
		goto eD
	}
	zC = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, bE, qg)
	a = m.M
	bF = zC
eE:
	if bF != 0 {
		goto eF
	}
	qm = 0
eG:
	qn = 0
	W = qm
	X = e
	Y = 2147
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = qn
	al = t
	am = u
	an = y
	ao = A
	ap = q
	aq = az
	ar = B
	as = g
	at = d
	au = k
	av = qn
	aw = aR
	goto a
bu:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = lt
	goto e
d1:
	ln = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+52))
	lp = *(*int32)(unsafe.Add(a, uint32(ln)+56))
	if lp == 0 {
		goto bv
	}
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+4))
	if lq == 0 {
		goto bv
	}
	vL = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, p, k)
	a = m.M
	aT = vL
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	if aT != 0 {
		goto eH
	}
	qG = 2137
	goto bg
d2:
	kQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kQ == 0 {
		goto eI
	}
	vr = m.G22
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = m.Env.PyErr_GivenExceptionMatches(m, kQ, vs)
	a = m.M
	if vt == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	kR = Fn5703(m, f4)
	a = m.M
	if kR == 0 {
		goto bh
	}
	aK = kR
	goto a8
d3:
	vx = m.Env.PyObject_GetAttr(m, aK, kS)
	a = m.M
	aD = vx
	goto d4
d5:
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY == 0 {
		goto eJ
	}
	vA = m.G22
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	vC = m.Env.PyErr_GivenExceptionMatches(m, kY, vB)
	a = m.M
	if vC == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	kZ = Fn5703(m, f5)
	a = m.M
	if kZ == 0 {
		goto bj
	}
	aS = kZ
	goto ba
d6:
	k2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k2 == 0 {
		goto eK
	}
	vF = m.G22
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = m.Env.PyErr_GivenExceptionMatches(m, k2, vG)
	a = m.M
	if vH == 0 {
		hp = aS
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	k3 = Fn5703(m, f6)
	a = m.M
	if k3 == 0 {
		hp = aS
		goto ac
	}
	cA = k3
	goto bb
d7:
	eH = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < k4 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = k4 + 1
eL:
	k5 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < k5 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = k5 + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eI
	k6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < k6 {
		goto bx
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = k7
	if k7 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bx:
	k8 = b + 112
	cB = eH
	k9 = eI
	la = 3
	goto d8
d9:
	if v == 0 {
		g = dm
		goto e
	}
	ll = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ll {
		g = dm
		goto e
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lm
	if lm == 0 {
		lt = dm
		goto bu
	}
	g = dm
	goto e
bv:
	if lo == 0 {
		goto eN
	}
	vM = *(*int32)(unsafe.Add(a, uint32(lo)+12))
	if vM != 0 {
		vN = Fn5704(m, p, k)
		a = m.M
		aT = vN
		goto bw
	}
eN:
	vO = Fn5705(m, p, k)
	a = m.M
	aT = vO
	goto bw
eH:
	if v == 0 {
		g = aT
		goto e
	}
	lr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lr {
		g = aT
		goto e
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ls
	if ls != 0 {
		g = aT
		goto e
	}
	lt = aT
	goto bu
es:
	lu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lu {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = lu + 1
eO:
	vQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	vR = m.G12
	if vQ == vR {
		goto eP
	}
	aU = 0
	bj = l2
	eJ = jX
	eK = -2147483645
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	vS = Fn5687(m, bj, eJ, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vS
	if aU == 0 {
		goto ag
	}
	lz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lz {
		goto ag
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lA
	if lA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	lB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lB {
		goto by
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lC
	if lC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
by:
	lD = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ax != 0 {
		goto eQ
	}
	b6 = lD
	b7 = e
	b8 = 2140
	b9 = x
	ca = f
	cb = s
	cc = h
	cd = i
	ce = c
	cf = o
	cg = n
	ch = p
	ci = l
	cj = j
	ck = r
	cl = t
	cm = u
	cn = y
	co = A
	cp = q
	cq = z
	cr = w
	cs = g
	ct = d
	cu = k
	goto d
eP:
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lv {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = lv + 1
eR:
	lw = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lw {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = lw + 1
eS:
	f8 = 4
	f9 = b + 112
	lx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lx {
		aU = cC
		bj = dn
		eJ = f9
		eK = f8
		goto af
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ly
	if ly != 0 {
		aU = cC
		bj = dn
		eJ = f9
		eK = f8
		goto af
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	aU = cC
	bj = dn
	eJ = f9
	eK = f8
	goto af
eQ:
	if w == 0 {
		goto ah
	}
	lE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lE {
		goto ah
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lF
	if lF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	vT = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[79])))
	vU = m.G5
	if do != vU {
		goto eT
	}
	lG = m.G5
	if ax == lG {
		C = s
		D = c
		E = lG
		F = g
		G = d
		H = k
		c = C
		I = D
		w = E
		v = F
		J = G
		K = H
		goto b
	}
ai:
	aL = m.Env.PyObject_RichCompare(m, ax, do, int32(2))
	a = m.M
	if aL == 0 {
		qB = lD
		goto bk
	}
	vZ = m.G18
	if aL == vZ {
		goto bz
	}
	v0 = m.G17
	if aL == v0 {
		goto bz
	}
	v1 = m.G5
	if aL != v1 {
		goto eU
	}
bz:
	v2 = m.G18
	gb = base.B2i32(aL == v2)
eV:
	lH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lH {
		goto bA
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lI
	if lI != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bA:
	lJ = 0
	if gb < lJ {
		qB = lJ
		goto bk
	}
	lK = gb
eW:
	if lK != 0 {
		C = s
		D = c
		E = ax
		F = g
		G = d
		H = k
		c = C
		I = D
		w = E
		v = F
		J = G
		K = H
		goto b
	}
	B = ax
	goto et
eT:
	ga = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	vV = m.G10
	if ga == vV {
		goto ai
	}
	vW = m.G26
	if ga != vW {
		goto eX
	}
	if ax == do {
		C = s
		D = c
		E = ax
		F = g
		G = d
		H = k
		c = C
		I = D
		w = E
		v = F
		J = G
		K = H
		goto b
	}
	goto ai
eX:
	vX = m.G27
	if ga != vX {
		goto ai
	}
	if ax == do {
		C = s
		D = c
		E = ax
		F = g
		G = d
		H = k
		c = C
		I = D
		w = E
		v = F
		J = G
		K = H
		goto b
	}
	vY = m.Env.PyUnicode_Equal(m, ax, do)
	a = m.M
	lK = base.B2i32(vY != 0)
	goto eW
eU:
	v3 = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	gb = v3
	goto eV
eu:
	v7 = m.Env.PyObject_GetAttr(m, d, lL)
	a = m.M
	eL = v7
	goto ev
eY:
	if q == 0 {
		goto aj
	}
	qx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < qx {
		goto aj
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = qy
	if qy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	qz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if qz <= e7 {
		goto bB
	}
	if e7 <= qz>>1 {
		goto bB
	}
	qA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < qA {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = qA + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e7 + 1
	zL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(zL+e7<<2))) = a7
	C = s
	D = c
	dg = a7
	S = az
	E = B
	F = g
	G = d
	H = k
	c = C
	I = D
	q = dg
	z = S
	w = E
	v = F
	J = G
	K = H
	goto b
bC:
	b6 = qv
	b7 = e
	b8 = qw
	b9 = x
	ca = f
	cb = s
	cc = h
	cd = i
	ce = c
	cf = o
	cg = n
	ch = p
	ci = l
	cj = j
	ck = r
	cl = t
	cm = u
	cn = y
	co = A
	cp = q
	cq = az
	cr = B
	cs = g
	ct = d
	cu = k
	goto d
ey:
	wg = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[76])))
	wh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l3 = *(*int32)(unsafe.Add(a, uint32(wh)+72))
	if l3 == 0 {
		goto e0
	}
	wi = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, d, lZ)
	a = m.M
	aV = wi
e1:
	wk = m.G5
	if aV != 0 {
		goto e2
	}
	l4 = 0
	hh = l4
	hi = wk
	hj = l4
	hk = aR
bD:
	W = hh
	X = e
	Y = 2150
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = 0
	al = t
	am = u
	an = y
	ao = A
	ap = q
	aq = hi
	ar = B
	as = g
	at = d
	au = k
	av = hj
	aw = hk
	goto a
eA:
	lX = m.Env.PyErr_Occurred(m)
	a = m.M
	if lX == 0 {
		goto bE
	}
	wd = m.G22
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = m.Env.PyErr_GivenExceptionMatches(m, lX, we)
	a = m.M
	if wf != 0 {
		goto e3
	}
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lY
	qv = lY
	qw = 2147
	goto bC
bE:
	ge = Fn5703(m, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ge
	if ge != 0 {
		bE = ge
		goto eC
	}
	qH = 2147
	qI = az
	qJ = B
	qK = g
	goto bf
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
e0:
	wj = m.Env.PyObject_GetAttr(m, d, lZ)
	a = m.M
	aV = wj
	goto e1
e2:
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[47])))
	aW = Fn5681(m, wm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aW
	wn = m.G5
	if aW == 0 {
		qf = wn
		goto bF
	}
	wo = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[80])))
	wp = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(wp)+72))
	if l6 == 0 {
		goto e4
	}
	wq = m.T0[l6].(func(*base.Module, int32, int32) int32)(m, aW, l5)
	a = m.M
	bk = wq
e5:
	ws = m.G5
	if bk == 0 {
		qf = ws
		goto bF
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < l7 {
		goto bG
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = l8
	if l8 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bG:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gf
	l9 = Fn6098(m, aV, bk)
	a = m.M
	wt = m.G5
	if gf <= l9 {
		goto e6
	}
	hh = bk
	hi = wt
	hj = aV
	hk = gf
	goto bD
bF:
	hh = 0
	hi = qf
	hj = aV
	hk = aR
	goto bD
e4:
	wr = m.Env.PyObject_GetAttr(m, aW, l5)
	a = m.M
	bk = wr
	goto e5
e6:
	ma = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ma {
		goto bH
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mb
	if mb != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bH:
	mc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mc {
		goto bI
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = md
	if md != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bI:
	if l9 == 0 {
		goto e7
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < me {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = me + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	mf = 0
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[81])))
	eM = m.Env.PyObject_VectorcallMethod(m, wv, b+112, int32(-2147483646), mf)
	a = m.M
	Fn5650(m, l0)
	a = m.M
	ww = m.G5
	if eM != 0 {
		goto e9
	}
	b6 = mf
	b7 = e
	b8 = 2151
	b9 = x
	ca = f
	cb = s
	cc = h
	cd = i
	ce = c
	cf = o
	cg = n
	ch = p
	ci = l
	cj = j
	ck = r
	cl = t
	cm = u
	cn = y
	co = A
	cp = q
	cq = ww
	cr = B
	cs = g
	ct = d
	cu = k
	goto d
e7:
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[82])))
	if wB == 0 {
		goto bJ
	}
	wC = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[76])))
	wD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(wD)+72))
	if mj == 0 {
		goto fa
	}
	wE = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, d, mi)
	a = m.M
	aM = wE
fb:
	mk = 0
	wG = m.G5
	if aM != 0 {
		goto fc
	}
	ml = 0
	mm = wG
fd:
	e2 = ml
	e3 = mm
	e4 = 0
	e5 = mk
ak:
	W = e2
	X = e
	Y = 2153
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = 0
	al = t
	am = u
	an = y
	ao = A
	ap = q
	aq = e3
	ar = B
	as = g
	at = d
	au = k
	av = e4
	aw = e5
	goto a
e9:
	mg = *(*int32)(unsafe.Add(a, uint32(o)))
	wx = m.G5
	if 1073741823 < mg {
		C = s
		D = c
		S = wx
		E = B
		F = g
		G = d
		H = k
		bf = eM
		c = C
		I = D
		z = S
		w = E
		v = F
		J = G
		K = H
		o = bf
		goto b
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mh
	wy = m.G5
	if mh != 0 {
		C = s
		D = c
		S = wy
		E = B
		F = g
		G = d
		H = k
		bf = eM
		c = C
		I = D
		z = S
		w = E
		v = F
		J = G
		K = H
		o = bf
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	wz = m.G5
	C = s
	D = c
	S = wz
	E = B
	F = g
	G = d
	H = k
	bf = eM
	c = C
	I = D
	z = S
	w = E
	v = F
	J = G
	K = H
	o = bf
	goto b
j:
	qe = 0
	e2 = dH
	e3 = dI
	e4 = qe
	e5 = qe
	goto ak
bJ:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eN
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[54])))
	w3 = m.G5
	aY = Fn5681(m, w2)
	a = m.M
	if aY == eN {
		p8 = eN
		p9 = w3
		goto bK
	}
	w4 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[83])))
	w5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(w5)+72))
	if mE == 0 {
		goto fe
	}
	w6 = m.T0[mE].(func(*base.Module, int32, int32) int32)(m, aY, mD)
	a = m.M
	gh = w6
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gh
	w8 = m.G5
	if gh != 0 {
		goto fg
	}
	qa = eN
	qb = w8
	qc = aY
fh:
	qd = 0
	W = qa
	X = e
	Y = 2155
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = qd
	al = t
	am = u
	an = y
	ao = A
	ap = q
	aq = qb
	ar = B
	as = g
	at = d
	au = k
	av = qc
	aw = qd
	goto a
fa:
	wF = m.Env.PyObject_GetAttr(m, d, mi)
	a = m.M
	aM = wF
	goto fb
fi:
	wK = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[84])))
	wL = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(wL)+72))
	if mo == 0 {
		goto fj
	}
	wM = m.T0[mo].(func(*base.Module, int32, int32) int32)(m, aX, mn)
	a = m.M
	bl = wM
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	wO = m.G5
	if bl != 0 {
		goto fl
	}
	e2 = aM
	e3 = wO
	e4 = aX
	e5 = mk
	goto ak
fc:
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[47])))
	wJ = m.G5
	aX = Fn5681(m, wI)
	a = m.M
	if aX != 0 {
		goto fi
	}
	ml = aM
	mm = wJ
	goto fd
fj:
	wN = m.Env.PyObject_GetAttr(m, aX, mn)
	a = m.M
	bl = wN
	goto fk
fl:
	mp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mp {
		goto bL
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mq
	if mq != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bL:
	mr = 0
	ms = Fn6098(m, aM, bl)
	a = m.M
	wP = m.G5
	if !(mr <= ms) {
		e2 = aM
		e3 = wP
		e4 = mr
		e5 = 0
		goto ak
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mt {
		goto bM
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mu
	if mu != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bM:
	mv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mv {
		goto bN
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mw
	if mw != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bN:
	if ms != 0 {
		goto bJ
	}
	wQ = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[76])))
	wR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	my = *(*int32)(unsafe.Add(a, uint32(wR)+72))
	if my == 0 {
		goto fm
	}
	wS = m.T0[my].(func(*base.Module, int32, int32) int32)(m, d, mx)
	a = m.M
	bm = wS
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
	gg = 0
	wU = m.G5
	if bm == gg {
		dH = gg
		dI = wU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	dq = m.Env.PyTuple_FromArray(m, b+112, int32(1))
	a = m.M
	wV = m.G5
	if dq == 0 {
		dH = gg
		dI = wV
		goto j
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mz {
		goto bO
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mA
	if mA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bO:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cD
	wW = m.G57
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	Fn5735(m, wX, dq, cD, cD)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(dq)))
	wY = m.G5
	if 1073741823 < mB {
		dH = cD
		dI = wY
		goto j
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mC
	wZ = m.G5
	if mC != 0 {
		dH = cD
		dI = wZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	w0 = m.G5
	dH = cD
	dI = w0
	goto j
fm:
	wT = m.Env.PyObject_GetAttr(m, d, mx)
	a = m.M
	bm = wT
	goto fn
bK:
	qa = p8
	qb = p9
	qc = 0
	goto fh
fe:
	w7 = m.Env.PyObject_GetAttr(m, aY, mD)
	a = m.M
	gh = w7
	goto ff
fg:
	mF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mF {
		goto bP
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mG
	if mG != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bP:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+172))
	w9 = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	xa = m.G12
	if w9 == xa {
		goto fo
	}
	dr = 0
	eO = -2147483647
	eP = cy
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dr
	xb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	P = Fn5687(m, xb, eP, eO)
	a = m.M
	Fn5650(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mL = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < mL {
		goto bQ
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = mM
	if mM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
bQ:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gp
	xc = m.G5
	if P == gp {
		p8 = gp
		p9 = xc
		goto bK
	}
	Fn5650(m, A)
	a = m.M
	xd = m.G5
	if P == xd {
		goto fp
	}
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gq
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[85])))
	xg = m.G5
	aZ = Fn5681(m, xf)
	a = m.M
	if aZ == gq {
		he = gq
		hf = xg
		goto bR
	}
	xh = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	xi = m.G12
	if xh == xi {
		goto fq
	}
	gt = 0
	ds = aZ
	mR = cy
	mS = -2147483647
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gt
	xj = Fn5687(m, ds, mR, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = xj
	Fn5650(m, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	mT = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mT {
		goto bS
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mU
	if mU != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bS:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	xk = m.G5
	if cF != 0 {
		goto fs
	}
	he = 0
	hf = xk
bR:
	hg = 0
	W = he
	X = e
	Y = 2157
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = hg
	al = t
	am = u
	an = y
	ao = P
	ap = q
	aq = hf
	ar = B
	as = g
	at = d
	au = k
	av = hg
	aw = hg
	goto a
fo:
	cE = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mH {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = mH + 1
ft:
	mI = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < mI {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = mI + 1
fu:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gj
	gl = 2
	gm = b + 112
	mJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < mJ {
		dr = cE
		eO = gl
		eP = gm
		goto al
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = mK
	if mK != 0 {
		dr = cE
		eO = gl
		eP = gm
		goto al
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	dr = cE
	eO = gl
	eP = gm
	goto al
bT:
	p7 = 0
	W = p4
	X = e
	Y = 2158
	Z = x
	aa = f
	Q = s
	ab = h
	ac = i
	ad = c
	ae = o
	af = n
	ag = p
	ah = l
	ai = j
	aj = r
	ak = p7
	al = t
	am = u
	an = T
	ao = P
	ap = q
	aq = p5
	ar = B
	as = g
	at = d
	au = k
	av = p6
	aw = p7
	goto a
bU:
	p4 = du
	p5 = p3
	p6 = 0
	goto bT
bV:
	nk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nk {
		goto bW
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nl
	if nl != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bW:
	if nj != 0 {
		goto fv
	}
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[86])))
	nm = Fn5681(m, xK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nm
	dw = 2159
	xL = m.G5
	if nm == 0 {
		cR = du
		cS = dw
		cT = xL
		goto k
	}
	xM = m.G1
	dx = m.Env.PyObject_Repr(m, P)
	a = m.M
	if dx != 0 {
		goto fw
	}
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nn
	xN = m.G5
	cR = nn
	cS = 2160
	cT = xN
k:
	b6 = cR
	b7 = e
	b8 = cS
	b9 = x
	ca = f
	cb = s
	cc = h
	cd = i
	ce = c
	cf = o
	cg = n
	ch = p
	ci = l
	cj = j
	ck = r
	cl = t
	cm = u
	cn = T
	co = P
	cp = q
	cq = cT
	cr = B
	cs = g
	ct = d
	cu = k
	goto d
fp:
	xD = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[87])))
	na = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < na {
		gy = gx
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = na + 1
	xE = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[87])))
	gy = xF
fx:
	nb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nb {
		goto bX
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nc
	if nc != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bX:
	nd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nd {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nd + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	gz = 0
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[81])))
	xI = m.Env.PyObject_VectorcallMethod(m, xH, b+112, int32(-2147483646), gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = xI
	Fn5650(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gz
	ne = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nf = m.G5
	if ne != 0 {
		goto fz
	}
	b6 = gz
	b7 = e
	b8 = 2179
	b9 = x
	ca = f
	cb = s
	cc = h
	cd = i
	ce = c
	cf = o
	cg = gy
	ch = p
	ci = l
	cj = j
	ck = r
	cl = t
	cm = u
	cn = y
	co = nf
	cp = q
	cq = nf
	cr = B
	cs = g
	ct = d
	cu = k
	goto d
fq:
	gr = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < mN {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = mN + 1
fA:
	mO = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < mO {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = mO + 1
fB:
	mP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mP {
		goto bY
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mQ
	if mQ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bY:
	gt = gs
	ds = gr
	mR = b + 112
	mS = 2
	goto fr
fs:
	xl = m.G18
	if cF == xl {
		goto bZ
	}
	xm = m.G17
	if cF == xm {
		goto bZ
	}
	xn = m.G5
	if cF != xn {
		goto fC
	}
bZ:
	xo = m.G18
	mX = base.B2i32(cF == xo)
fD:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eQ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if mX != 0 {
		goto fE
	}
	if 1073741823 < eQ {
		goto b0
	}
	mY = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = mY
	if mY != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mZ {
		T = P
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = mZ + 1
	T = P
b1:
	Fn5650(m, y)
	a = m.M
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	xq = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[88])))
	xs = m.G5
	a0 = Fn5681(m, xr)
	a = m.M
	if a0 == du {
		p3 = xs
		goto bU
	}
	xt = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	xu = m.G12
	if xt == xu {
		goto fF
	}
	bn = a0
	eS = cy
	eT = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	xv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = xv
	aE = Fn5687(m, bn, eS, eT)
	a = m.M
	xw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5650(m, xw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < m6 {
		goto b2
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = m7
	if m7 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b2:
	xx = m.G5
	if aE == 0 {
		p3 = xx
		goto bU
	}
	xy = m.G18
	if aE == xy {
		goto b3
	}
	xz = m.G17
	if aE == xz {
		goto b3
	}
	xA = m.G5
	if aE != xA {
		goto fG
	}
b3:
	xB = m.G18
	nj = base.B2i32(aE == xB)
	goto bV
fC:
	mV = 0
	mW = m.Env.PyObject_IsTrue(m, cF)
	a = m.M
	xp = m.G5
	if mW < mV {
		he = mV
		hf = xp
		goto bR
	}
	mX = mW
	goto fD
fE:
	if 1073741823 < eQ {
		eR = dt
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eQ + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	m0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < m0 {
		eR = cG
		goto an
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = m1
	if m1 != 0 {
		eR = cG
		goto an
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	eR = cG
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	T = eR
	goto b1
fF:
	gu = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gu
	dv = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m2 = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < m2 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = m2 + 1
fH:
	m3 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < m3 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = m3 + 1
fI:
	gv = 2
	gw = b + 112
	m4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < m4 {
		bn = dv
		eS = gw
		eT = gv
		goto am
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = m5
	if m5 != 0 {
		bn = dv
		eS = gw
		eT = gv
		goto am
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	bn = dv
	eS = gw
	eT = gv
	goto am
fG:
	m8 = 0
	m9 = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	xC = m.G5
	if m8 <= m9 {
		nj = m9
		goto bV
	}
	p4 = aE
	p5 = xC
	p6 = m8
	goto bT
fz:
	ng = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ng {
		goto b4
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = nh
	if nh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ni = m.G5
	C = s
	D = c
	dd = gy
	de = ne
	df = ni
	S = ni
	E = B
	F = g
	G = d
	H = k
	c = C
	I = D
	n = dd
	j = de
	A = df
	z = S
	w = E
	v = F
	J = G
	K = H
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cP
	pR = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = zu
	a6 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	if a6 == 0 {
		p0 = cP
		goto fJ
	}
	pS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pS {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = pS + 1
fK:
	zv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dG = m.Env.PyObject_Vectorcall(m, zv, e1, e0, a6)
	a = m.M
	Fn5650(m, cP)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pT {
		goto b5
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = pU
	if pU != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	pV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pV {
		goto b6
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pW
	if pW != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pX = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < pX {
		goto b7
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = pY
	if pY != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
b7:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = pZ
	if dG != 0 {
		goto fL
	}
	p0 = pZ
fJ:
	zw = m.G5
	rC = 0
	rD = e
	rE = dw
	rF = x
	rG = f
	rH = s
	rI = h
	rJ = i
	rK = c
	rL = o
	rM = n
	rN = p
	rO = l
	rP = j
	rQ = r
	rR = t
	rS = u
	rT = T
	rU = P
	rV = q
	rW = zw
	rX = B
	rY = g
	rZ = d
	r0 = k
	r1 = p0
	goto av
fM:
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	pN = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < pN {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = pN + 1
fN:
	pO = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < pO {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = pO + 1
fO:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g9
	hb = 2
	hc = b + 112
	pP = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < pP {
		e0 = hb
		e1 = hc
		cP = dF
		goto n
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = pQ
	if pQ != 0 {
		e0 = hb
		e1 = hc
		cP = dF
		goto n
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
	e0 = hb
	e1 = hc
	cP = dF
	goto n
b8:
	cR = du
	cS = 2160
	cT = pM
	goto k
b9:
	zp = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[91])))
	cO = m.Env.PyUnicode_Concat(m, zq, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cO
	zr = m.G5
	if cO == 0 {
		pM = zr
		goto b8
	}
	pK = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pK {
		goto ca
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pL
	if pL != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ca:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	zs = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	zt = m.G12
	if zs == zt {
		goto fM
	}
	e0 = -2147483647
	e1 = cy
	cP = 0
	goto n
fv:
	no = 0
	bo = m.Env.PySet_New(m, no)
	a = m.M
	if bo != 0 {
		goto fP
	}
	eV = 2163
	eW = 0
ao:
	nu = 0
	g4 = nu
	g5 = eV
	g6 = nu
	g7 = eW
cb:
	Fn5650(m, g6)
	a = m.M
	Fn5650(m, g4)
	a = m.M
	zo = m.G5
	pC = bo
	pD = g5
	pE = 0
	pF = t
	pG = u
	pH = zo
	pI = g7
	pJ = no
fQ:
	dK = pC
	dL = pD
	dM = x
	dN = s
	dO = c
	dP = o
	dQ = n
	dR = j
	dS = pE
	dT = pF
	dU = pG
	dV = T
	dW = P
	dX = q
	dY = pH
	dZ = B
	d0 = g
	d1 = d
	d2 = k
	d3 = pI
	d4 = pJ
	goto Y
fw:
	xO = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[92])))
	xP = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	xQ = m.G27
	if xP == xQ {
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
		dE = dx
		goto b9
	}
	gA = Fn6024(m, dx, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gA
	xR = m.G5
	if gA != 0 {
		dE = gA
		goto b9
	}
	pM = xR
	goto b8
fR:
	nv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nv {
		goto cc
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nw
	if nw != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cc:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5650(m, x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eU
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bp = aN
	nx = eU
	bq = aN
fS:
	x5 = Fn5918(m, nx, x4, b+144, b+168, b+148, x3)
	a = m.M
	switch x5 + 1 {
	case 0:
		g4 = bp
		g5 = dy
		g6 = bq
		g7 = aN
		goto cb
	case 1:
		goto fT
	default:
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bq == 0 {
		goto ap
	}
	ny = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ny {
		goto ap
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nz
	if nz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ap:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nA
	dz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bp == nA {
		goto aq
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nB {
		goto aq
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nC
	if nC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aq:
	x6 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[76])))
	x7 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(x7)+72))
	if nE == 0 {
		goto fU
	}
	x8 = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, dz, nD)
	a = m.M
	br = x8
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	if br == 0 {
		cN = aN
		goto l
	}
	nF = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[46])))
	gC = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[47])))
	yb = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, ya, gC, yb)
	a = m.M
	if dA == 0 {
		goto fW
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nG {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = nG + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dA
	bs = dA
fY:
	yf = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[48])))
	yg = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(yg)+72))
	if nK == 0 {
		goto fZ
	}
	yh = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, bs, nJ)
	a = m.M
	bt = yh
f0:
	if bt == 0 {
		cN = aN
		goto l
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nL {
		goto cd
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nM
	if nM != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cd:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nN
	nO = Fn6099(m, br, bt)
	a = m.M
	if nN <= nO {
		goto f1
	}
	cN = bt
l:
	g4 = dz
	g5 = dy
	g6 = gB
	g7 = cN
	goto cb
fP:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = np
	xS = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[63])))
	xT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(xT)+72))
	if nr == np {
		goto f2
	}
	xU = m.T0[nr].(func(*base.Module, int32, int32) int32)(m, e, nq)
	a = m.M
	a1 = xU
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a1
	dy = 2164
	if a1 != 0 {
		goto f4
	}
	eV = dy
	eW = 0
	goto ao
f2:
	xV = m.Env.PyObject_GetAttr(m, e, nq)
	a = m.M
	a1 = xV
	goto f3
f4:
	xW = m.G5
	if a1 == xW {
		ns = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ns + 20102
		xX = m.G4
		xY = *(*int32)(unsafe.Add(a, uint32(xX)))
		xZ = m.Env.PyErr_Format(m, xY, ns+125025, b+16)
		a = m.M
		eV = dy
		eW = 0
		goto ao
	}
	nt = 0
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[64])))
	eU = Fn5917(m, a1, nt, x1, b+140, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eU
	if eU != 0 {
		goto fR
	}
	eV = dy
	eW = nt
	goto ao
fT:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nT = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < nT {
		goto ce
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = nU
	if nU != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
ce:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nV
	Fn5650(m, bq)
	a = m.M
	Fn5650(m, bp)
	a = m.M
	Fn5650(m, u)
	a = m.M
	yl = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[93])))
	ym = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(ym)+72))
	if nX == nV {
		goto f5
	}
	yn = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, T, nW)
	a = m.M
	bu = yn
f6:
	yp = m.G5
	cH = 0
	if bu == cH {
		pB = yp
		goto cf
	}
	yq = m.G1
	nY = Fn6036(m, yq+1000372, bo, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nY
	yr = m.G5
	if nY != 0 {
		goto f7
	}
	nZ = 0
	gX = bu
	gY = 2166
	gZ = nZ
	g0 = t
	g1 = yr
	g2 = nZ
	g3 = cH
cg:
	pC = gX
	pD = gY
	pE = gZ
	pF = g0
	pG = bo
	pH = g1
	pI = g2
	pJ = g3
	goto fQ
fU:
	x9 = m.Env.PyObject_GetAttr(m, dz, nD)
	a = m.M
	br = x9
	goto fV
fW:
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH == 0 {
		goto ch
	}
	yc = m.G22
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, nH, yd)
	a = m.M
	if ye != 0 {
		goto f8
	}
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nI
	cN = nI
	goto l
ch:
	gD = Fn5703(m, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gD
	if gD == 0 {
		cN = aN
		goto l
	}
	bs = gD
	goto fY
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ch
fZ:
	yi = m.Env.PyObject_GetAttr(m, bs, nJ)
	a = m.M
	bt = yi
	goto f0
f1:
	nP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nP {
		goto ci
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nQ
	if nQ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	nR = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nR {
		goto cj
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nS
	if nS != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cj:
	if nO == 0 {
		goto f9
	}
	yj = m.Env.PySet_Add(m, bo, gB)
	a = m.M
	if yj != 0 {
		cN = aN
		goto l
	}
f9:
	yk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bp = dz
	nx = yk
	bq = gB
	goto fS
f5:
	yo = m.Env.PyObject_GetAttr(m, T, nW)
	a = m.M
	bu = yo
	goto f6
cf:
	gW = 0
	gX = gW
	gY = 2166
	gZ = gW
	g0 = t
	g1 = pB
	g2 = gW
	g3 = cH
	goto cg
f7:
	n0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < n0 {
		goto ck
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = n1
	if n1 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ck:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	n2 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ys = m.G55
	if n2 != ys {
		n3 = m.G1
		yt = *(*int32)(unsafe.Add(a, uint32(n2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = n3 + 11456
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = yt
		yu = m.G15
		yv = *(*int32)(unsafe.Add(a, uint32(yu)))
		yw = m.Env.PyErr_Format(m, yv, n3+27530, b+32)
		a = m.M
		yx = m.G5
		pB = yx
		goto cf
	}
	Fn5650(m, t)
	a = m.M
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n4
	yy = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if yy == n4 {
		goto ga
	}
	yz = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[86])))
	yB = m.G5
	n5 = 2168
	V = Fn5681(m, yA)
	a = m.M
	if V != 0 {
		goto gb
	}
	px = 0
	py = yB
	pz = cH
gc:
	pA = 0
	by = pA
	bz = n5
	bA = px
	bB = py
	bC = pA
	bD = pz
g:
	gX = by
	gY = bz
	gZ = bA
	g0 = bv
	g1 = bB
	g2 = bC
	g3 = bD
	goto cg
cl:
	pw = 0
	by = pw
	bz = 2169
	bA = pw
	bB = pv
	bC = V
	bD = cH
	goto g
cm:
	by = pq
	bz = pr
	bA = ps
	bB = pt
	bC = pu
	bD = 0
	goto g
cn:
	by = dC
	bz = 2171
	bA = 0
	bB = pp
	bC = V
	bD = ay
	goto g
ga:
	za = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[94])))
	oW = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < oW {
		gS = gR
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = oW + 1
	zb = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[94])))
	gS = zc
gd:
	oX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oX {
		goto co
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oY
	if oY != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
co:
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < oZ {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = oZ + 1
ge:
	zd = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[85])))
	zf = m.G5
	a5 = Fn5681(m, ze)
	a = m.M
	if a5 != 0 {
		goto gf
	}
	pg = 2176
	ph = 0
	pi = zf
	pj = cH
gg:
	pk = pg
	pl = ph
	pm = pi
	pn = l0
	po = pj
gh:
	dK = 0
	dL = pk
	dM = x
	dN = s
	dO = c
	dP = o
	dQ = gS
	dR = j
	dS = pl
	dT = bv
	dU = bo
	dV = T
	dW = P
	dX = q
	dY = pm
	dZ = B
	d0 = g
	d1 = d
	d2 = k
	d3 = pn
	d4 = po
	goto Y
gb:
	yC = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[95])))
	yD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(yD)+72))
	if n7 == 0 {
		goto gi
	}
	yE = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, T, n6)
	a = m.M
	bw = yE
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	yG = m.G5
	if bw == 0 {
		pv = yG
		goto cl
	}
	yH = m.G1
	dB = m.Env.PyObject_Repr(m, bw)
	a = m.M
	if dB != 0 {
		goto gk
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eX
	yI = m.G5
	by = eX
	bz = 2169
	bA = eX
	bB = yI
	bC = V
	bD = eX
	goto g
gi:
	yF = m.Env.PyObject_GetAttr(m, T, n6)
	a = m.M
	bw = yF
	goto gj
gk:
	yJ = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[92])))
	yK = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	yL = m.G27
	if yK != yL {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	bx = dB
gm:
	n8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < n8 {
		goto cp
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = n9
	if n9 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cp:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	gG = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gG
	yN = m.G5
	if gG != -1 {
		goto gn
	}
	pq = dC
	pr = 2170
	ps = 0
	pt = yN
	pu = V
	goto cm
gl:
	gF = Fn6024(m, dB, yJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gF
	yM = m.G5
	if gF == 0 {
		pv = yM
		goto cl
	}
	bx = gF
	goto gm
gn:
	if gG < 2 {
		goto gp
	}
	oa = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[96])))
	ob = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741824 <= ob {
		a2 = gH
		goto cq
	}
	oe = ob
	of = oa + 1005936
	og = gH
gq:
	*(*int32)(unsafe.Add(a, uint32(og))) = oe + 1
	yO = *(*int32)(unsafe.Add(a, uint32(of)))
	a2 = yO
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	yP = m.G5
	if a2 != yP {
		ay = a2
		goto gr
	}
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[97])))
	ay = yR
gr:
	oh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oh {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = oh + 1
gs:
	oi = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oi {
		goto cr
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oj
	if oj != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cr:
	cI = Fn6100(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	yS = m.G5
	if cI == 0 {
		pp = yS
		goto cn
	}
	yT = m.G5
	cJ = Fn6066(m, cI)
	a = m.M
	if cJ == 0 {
		pp = yT
		goto cn
	}
	ok = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ok {
		goto cs
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ol
	if ol != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cs:
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[98])))
	a3 = m.Env.PyUnicode_Join(m, yV, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a3
	yW = m.G5
	if a3 != 0 {
		goto gt
	}
	by = dC
	bz = 2171
	bA = cJ
	bB = yW
	bC = V
	bD = ay
	goto g
gp:
	oc = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[99])))
	od = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < od {
		a2 = gI
		goto cq
	}
	oe = od
	of = oc + 1001608
	og = gI
	goto gq
gt:
	om = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < om {
		goto ct
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = on
	if on != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ct:
	gJ = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = yX
	yY = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = yY
	yZ = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = yZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	y0 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	y1 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	y2 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	oo = y1 + y0 + y2 + 42
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	gK = 25
	gL = 31
	gM = 2
	gN = 7
	oq = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	or = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	os = op<<(uint(gK)%32)>>(uint(gL)%32) + int32(uint32(op)>>(uint(gM)%32))&gN | (oq<<(uint(gK)%32)>>(uint(gL)%32) + int32(uint32(oq)>>(uint(gM)%32))&gN) | (or<<(uint(gK)%32)>>(uint(gL)%32) + int32(uint32(or)>>(uint(gM)%32))&gN)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = os
	y3 = m.G5
	cK = Fn5912(m, b+112, 6, oo, os)
	a = m.M
	if cK == 0 {
		by = dC
		bz = 2169
		bA = 0
		bB = y3
		bC = V
		bD = ay
		goto g
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ot {
		goto cu
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ou
	if ou != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ov = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ov {
		goto cv
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ow
	if ow != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cv:
	ox = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ox {
		goto cw
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oy
	if oy != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cw:
	y4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	y5 = m.G12
	if y4 == y5 {
		goto gu
	}
	eY = 0
	oD = b + 104
	oE = -2147483647
	cL = V
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	oF = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y6
	a4 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	if a4 == 0 {
		oQ = eY
		oR = cK
		oS = cL
		goto gw
	}
	oG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oG {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = oG + 1
gx:
	y7 = m.Env.PyObject_Vectorcall(m, cL, oD, oE, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = y7
	Fn5650(m, eY)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < oH {
		goto cx
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = oI
	if oI != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cx:
	oJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oJ {
		goto cy
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oK
	if oK != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cy:
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < oM {
		goto cz
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = oN
	if oN != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cz:
	oO = 0
	oP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if oP != 0 {
		goto gy
	}
	oQ = oO
	oR = oL
	oS = oO
gw:
	y8 = m.G5
	pq = oQ
	pr = n5
	ps = oR
	pt = y8
	pu = oS
	goto cm
gu:
	gO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(V)+12))
	oz = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < oz {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = oz + 1
gz:
	oA = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < oA {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = oA + 1
gA:
	oB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oB {
		goto cA
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = oC
	if oC != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cA:
	eY = gP
	oD = b + 100
	oE = 2
	cL = gO
	goto gv
gy:
	eZ = 0
	Fn5735(m, oP, eZ, eZ, eZ)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	oT = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < oT {
		goto cB
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = oU
	if oU != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
cB:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = oV
	y9 = m.G5
	px = eZ
	py = y9
	pz = oV
	goto gc
gf:
	zg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	zh = m.G12
	if zg == zh {
		goto gB
	}
	dD = a5
	o4 = -2147483647
	gV = 0
	o5 = cy
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gV
	cM = Fn5687(m, dD, o5, o4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cM
	Fn5650(m, gV)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < o6 {
		goto cC
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = o7
	if o7 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
cC:
	zi = m.G5
	if cM != 0 {
		goto gD
	}
	o8 = 0
	pg = 2176
	ph = o8
	pi = zi
	pj = o8
	goto gg
gB:
	gT = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	o0 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < o0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = o0 + 1
gE:
	o1 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < o1 {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = o1 + 1
gF:
	o2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < o2 {
		goto cD
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = o3
	if o3 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cD:
	dD = gT
	o4 = 2
	gV = gU
	o5 = b + 112
	goto gC
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	zj = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	zl = m.Env.PyObject_VectorcallMethod(m, zk, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = zl
	Fn5650(m, l0)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < o9 {
		goto cE
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pa
	if pa != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cE:
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	zm = m.G5
	if pc == 0 {
		pd = 0
		pk = 2176
		pl = pd
		pm = zm
		pn = pd
		po = pb
		goto gh
	}
	pe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < pe {
		goto cF
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = pf
	if pf != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	zn = m.G5
	C = s
	D = c
	dd = gS
	de = pc
	fU = bv
	fV = bo
	fW = T
	df = P
	S = zn
	E = B
	F = g
	G = d
	H = k
	c = C
	I = D
	n = dd
	j = de
	t = fU
	u = fV
	y = fW
	A = df
	z = S
	w = E
	v = F
	J = G
	K = H
	goto b
fL:
	cQ = 0
	Fn5735(m, dG, cQ, cQ, cQ)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, uint32(dG)))
	zx = m.G5
	if 1073741823 < p1 {
		cR = cQ
		cS = dw
		cT = zx
		goto k
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = p2
	zy = m.G5
	if p2 != 0 {
		cR = cQ
		cS = dw
		cT = zy
		goto k
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	zz = m.G5
	cR = cQ
	cS = dw
	cT = zz
	goto k
eD:
	zD = m.Env.PyObject_GetAttr(m, bE, qg)
	a = m.M
	bF = zD
	goto eE
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	zI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = zI
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[105])))
	qo = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, zK, b+112, int32(-2147483642), qo)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if e6 == qo {
		goto ar
	}
	qp = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < qp {
		goto ar
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = qq
	if qq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	qr = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qr {
		goto cG
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qs
	if qs != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cG:
	qt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qt {
		goto cH
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qu
	if qu != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cH:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hl
	if a7 != 0 {
		goto eY
	}
	qv = hl
	qw = 2146
	goto bC
eF:
	qi = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qi {
		goto cI
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qj
	if qj != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cI:
	zE = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[106])))
	zF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ql = *(*int32)(unsafe.Add(a, uint32(zF)+72))
	if ql == 0 {
		goto gH
	}
	zG = m.T0[ql].(func(*base.Module, int32, int32) int32)(m, d, qk)
	a = m.M
	bG = zG
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	if bG != 0 {
		goto gG
	}
	qm = bF
	goto eG
gH:
	zH = m.Env.PyObject_GetAttr(m, d, qk)
	a = m.M
	bG = zH
	goto gI
bB:
	zM = m.Env.PyList_Append(m, l, a7)
	a = m.M
	if zM != -1 {
		C = s
		D = c
		dg = a7
		S = az
		E = B
		F = g
		G = d
		H = k
		c = C
		I = D
		q = dg
		z = S
		w = E
		v = F
		J = G
		K = H
		goto b
	}
	goto eb
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qX
	q1 = m.G1
	if cv != 0 {
		goto gJ
	}
	q2 = 27635
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q1 + q2
	zO = m.G9
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	zQ = m.Env.PyErr_Format(m, zP, q1+53039, b+80)
	a = m.M
	e9 = q0
	fa = cv
	fb = e8
	fc = 0
	goto m
gJ:
	q2 = 125320
	goto gK
}
func Fn10458(m *base.Module, l0 int32) int32 {
	a := m.M
	var vy, b, kT, cv, vz, vA, d, kU, kV, cw, aE, aF, vB, hA, bl, vC int32
	var kW, hB, kX, hC, kY, vD, fg, y, z, kZ, vE, hD, vF, cx, k0, k1 int32
	var vG, vH, vI, k2, R, k3, k4, k5, k6, vJ, vK, vL, vM, h, hE, k7 int32
	var k8, k9, vN, vO, la, lb, fh, lc, vP, hF, fi, ld, vQ, le, hG, lf int32
	var lg, cy, vR, vS, vT, vU, lh, li, vV, vW, vX, fj, lj, fk, lk, hH int32
	var ll, lm, ln, hI, lo, cz, cA, cB, lp, lq, A, lr, ls, vY, vZ, fl int32
	var bm, lt, v0, b0, v1, cC, v2, v3, lu, lv, lw, lx, ly, lz, bn, bo int32
	var bp, lA, v4, hJ, v5, cD, lB, lC, v6, v7, v8, lD, aw, v9, wa, hK int32
	var hL, lE, lF, lG, lH, lI, b1, lJ, cE, wb, lK, lL, lM, lN, lO, lP int32
	var fm, lQ, lR, lS, lT, lU, lV, lW, bq, hM, hN, fn, lX, lY, wc, wd int32
	var we, wf, wg, cF, cG, hO, hP, hQ, lZ, l1, cH, cI, cJ, l2, l3, l4 int32
	var l5, l6, l7, l8, l9, ma, hR, wh, hS, mb, br, aG, wi, mc, wj, wk int32
	var wl, wm, wn, hT, md, hU, me, wo, mf, hV, mg, wp, wq, hW, hX, mh int32
	var mi, fo, mj, mk, ml, fp, mm, mn, mo, mp, mq, mr, ms, wr, hY, ws int32
	var cK, mt, mu, wt, wu, wv, mv, ax, ww, mw, wx, mx, wy, wz, S, T int32
	var my, mz, mA, wA, hZ, wB, cL, mB, mC, wC, wD, wE, mD, b2, wF, wG int32
	var h0, h1, mE, mF, mG, mH, b3, mI, mJ, cM, c, mK, mL, mM, mN, mO int32
	var mP, h2, wH, wI, wJ, wK, mQ, mR, mS, mT, h3, wL, wM, D, mU, mV int32
	var wN, wO, wP, mW, mX, mY, wQ, h4, fq, mZ, k, m0, fr, m1, wR, wS int32
	var wT, U, m2, fs, wU, r, m3, wV, m4, m5, b4, wW, wX, m6, m7, m8 int32
	var m9, na, wY, h5, wZ, cN, nb, nc, w0, w1, w2, nd, ay, w3, ne, w4 int32
	var nf, w5, w6, V, ng, nh, ni, w7, h6, w8, cO, nj, nk, w9, xa, xb int32
	var nl, b5, xc, xd, h7, h8, nm, nn, no, np, b6, nq, nr, cP, e, ns int32
	var nt, nu, nv, nw, nx, h9, ny, nz, xe, xf, xg, xh, nA, nB, nC, nD int32
	var ia, xi, xj, E, xk, xl, xm, nE, nF, nG, xn, ib, ft, nH, s, nI int32
	var fu, nJ, xo, xp, xq, az, xr, u, p, nK, nL, xs, xt, nM, nN, fv int32
	var nO, xu, ic, fw, nP, xv, nQ, id, nR, nS, cQ, xw, xx, xy, xz, ie int32
	var nT, nU, nV, xA, xB, xC, fx, nW, fy, nX, ig, nY, nZ, n0, n1, ih int32
	var cR, cS, cT, n2, n3, B, n4, n5, xD, n6, xE, fz, b7, xF, b8, xG int32
	var cU, n7, xH, xI, cV, n8, n9, oa, ob, oc, od, W, X, Y, ii, xJ int32
	var xK, xL, xM, oe, of, xN, xO, aH, xP, og, xQ, oh, xR, xS, Z, oi int32
	var oj, xT, xU, cW, F, xV, xW, ij, ik, ok, ol, om, on, il, oo, op int32
	var cX, i, oq, or, os, ot, fA, ou, ov, xX, xY, xZ, x0, ow, ox, oy int32
	var x1, x2, aI, oz, im, x3, x4, G, x5, x6, oA, oB, oC, x7, in, fB int32
	var oD, aJ, x8, x9, b9, io, oE, oF, oG, oH, oI, oJ, oK, bs, ya, yb int32
	var aK, yc, oL, yd, oM, ye, yf, aa, oN, oO, oP, yg, yh, cY, yi, yj int32
	var ip, iq, oQ, oR, oS, oT, ir, oU, oV, cZ, l, oW, oX, oY, oZ, is int32
	var o0, o1, yk, yl, ym, yn, o2, o3, o4, o5, yo, yp, aL, o6, ca, yq int32
	var yr, H, it, ys, yt, o7, o8, o9, fC, yu, iu, fD, pa, aM, pb, pc int32
	var pd, pe, pf, pg, ph, pi, pj, bt, pk, pl, pm, pn, aN, yv, yw, aO int32
	var yx, po, yy, pp, yz, yA, ab, pq, pr, yB, yC, c0, I, yD, yE, iv int32
	var iw, ps, pt, pu, pv, ix, pw, px, c1, j, py, pz, pA, pB, iy, pC int32
	var pD, yF, yG, yH, yI, pE, pF, pG, pH, pI, fE, yJ, yK, n, pJ, yL int32
	var yM, pK, pL, fF, pM, yN, iz, fG, pN, yO, iA, fH, pO, yP, pP, iB int32
	var pQ, pR, c2, yQ, yR, yS, yT, iC, pS, pT, pU, yU, yV, yW, fI, pV int32
	var fJ, pW, fK, pX, iD, pY, pZ, iE, p0, p1, p2, c3, c4, c5, c6, p3 int32
	var p4, x, p5, p6, yX, yY, c7, cb, iF, yZ, p7, bu, y0, cc, y1, c8 int32
	var p8, y2, y3, cd, p9, qa, qb, qc, qd, qe, qf, bv, bw, bx, by, y4 int32
	var y5, aP, y6, y7, iG, iH, qg, qh, qi, qj, c9, iI, qk, ql, qm, qn int32
	var qo, fL, y8, y9, aQ, za, qp, zb, qq, zc, zd, ac, J, qr, qs, ze int32
	var zf, da, iJ, zg, zh, iK, iL, qt, qu, qv, qw, iM, qx, qy, db, f int32
	var qz, qA, qB, qC, iN, qD, qE, zi, zj, zk, zl, qF, qG, qH, qI, qJ int32
	var fM, zm, zn, g, qK, zo, zp, qL, qM, fN, qN, zq, iO, fO, qO, zr int32
	var iP, fP, qP, zs, iQ, fQ, qQ, zt, qR, iR, qS, qT, dc, zu, zv, zw int32
	var zx, iS, qU, qV, qW, zy, zz, zA, fR, qX, fS, qY, fT, qZ, fU, q0 int32
	var iT, q1, q2, q3, q4, iU, q5, q6, dd, de, df, dg, dh, q7, q8, v int32
	var q9, ra, zB, zC, ce, cf, fV, zD, iV, aR, rb, zE, bz, zF, cg, zG int32
	var di, rc, zH, zI, dj, rd, re, rf, rg, rh, ri, rj, rk, aS, aT, aU int32
	var aV, aW, zJ, zK, aA, zL, zM, aX, zN, zO, iW, iX, rl, rm, rn, ro int32
	var dk, rp, rq, iY, dl, rr, rs, zP, zQ, iZ, i0, rt, ru, rv, rw, i1 int32
	var rx, ry, dm, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL int32
	var rM, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, rN, zR, zS, aY, zT int32
	var zU, jc, jd, rO, rP, rQ, rR, rS, rT, fW, ch, rU, zV, bA, rV, dn int32
	var rW, rX, rY, rZ, r0, r1, r2, aB, fX, r3, r4, r5, o, ci, cj, ck int32
	var r6, do, r7, r8, fY, dp, dq, dr, ds, dt, r9, sa, zW, zX, zY, zZ int32
	var z0, sb, sc, sd, du, fZ, f0, f1, f2, se, sf, z1, z2, z3, z4, z5 int32
	var je, jf, jg, aZ, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr int32
	var ss, st, su, sv, K, sw, sx, jh, z6, z7, z8, cl, z9, Aa, a0, sy int32
	var sz, sA, Ab, Ac, Ad, a1, sB, sC, sD, sE, sF, sG, dv, Ae, Af, a2 int32
	var Ag, Ah, ji, jj, sH, sI, sJ, sK, dw, sL, jk, sM, sN, sO, sP, dx int32
	var jl, jm, jn, jo, jp, sQ, sR, Ai, Aj, Ak, Al, Am, cm, jq, jr, sS int32
	var sT, sU, js, jt, ju, jv, dy, dz, dA, dB, a3, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, jw, jx, bB, sV, An, dC, Ao, Ap, Aq int32
	var Ar, As, q, sW, sX, sY, At, Au, sZ, s0, gf, s1, Av, jy, gg, s2 int32
	var Aw, s3, jz, s4, dD, s5, s6, s7, jA, s8, s9, t, ta, dE, Ax, Ay int32
	var Az, AA, jB, tb, tc, td, AB, AC, AD, gh, te, gi, tf, jC, tg, th int32
	var ti, jD, tj, dF, dG, dH, tk, tl, C, tm, tn, AE, AF, gj, cn, to int32
	var AG, co, AH, dI, tp, AI, AJ, dJ, tq, tr, ts, tt, tu, tv, ad, ae int32
	var af, jE, AK, AL, AM, AN, tw, tx, ty, tz, AO, AP, dK, jF, AQ, AR int32
	var AS, cp, tA, tB, AT, AU, a4, aC, tC, tD, AV, AW, AX, cq, tE, tF int32
	var tG, tH, tI, tJ, dL, AY, AZ, a5, A0, A1, jG, jH, tK, tL, tM, tN int32
	var dM, tO, tP, jI, tQ, tR, tS, dN, gk, gl, jJ, jK, jL, tT, tU, A2 int32
	var A3, A4, A5, A6, tV, gm, gn, gp, gq, gr, gs, gt, gu, gv, ag, jM int32
	var jN, a6, tW, tX, tY, tZ, t0, t1, t2, t3, a7, t4, t5, t6, t7, t8 int32
	var t9, ua, ub, uc, ud, ue, uf, ug, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, jO, d2, d3, d4, uh, gw, gx, gy, gz, gA int32
	var gB, gC, ui, uj, uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv int32
	var uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, gD, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, ah, bi, bj, bk, uK, uL, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, aD, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, ei, j4, uM, uN int32
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var uO, uP, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var uQ, uR, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, uS, uT int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, uU, uV, kl int32
	var uW, uX, uY, uZ, km, u0, cr, cs, ct, cu, u1, g7, u2, u3, u4, u5 int32
	var u6, u7, w, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, L int32
	var N, O, P, Q, u8, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var u9, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, va, vb, bP int32
	var hy, bQ, bR, bS, bT, hz, bU, bV, bW, bX, bY, bZ, vc, vd, ve, vf int32
	var vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv int32
	var vw, vx int32
	var kQ int64
	var A7, A8, kR, A9, Ba, kS float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vU, vX, wg, wT, wW, xq, xz, xC, yT, yW, zx, zA, z0, z5, Am, AA
	_, _ = AD, A6
	vy = m.G0
	b = vy - 304
	m.G0 = b
	kT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kT {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kT + 1
c6:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cv
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, vA, b+272, int32(-2147483647), cv)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kU {
		goto az
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kV
	if kV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
az:
	if d != 0 {
		goto c7
	}
	d2 = 0
	d3 = cv
	d4 = 231
j:
	uh = 0
	L = d2
	N = d3
	O = d4
	P = uh
	Q = uh
a:
	u8 = 0
	kn = L
	ko = N
	kp = O
	kq = u8
	kr = u8
	ks = P
	kt = Q
aA:
	ku = kn
	kv = b
	kw = 0
	kx = ko
	ky = d
	kz = kp
	kA = kq
	kB = kr
	kC = ks
	kD = kt
aB:
	kE = ku
	kF = kv
	kG = kw
	kH = kx
	kI = ky
	kJ = kz
	kK = kA
	kL = 0
	kM = kB
	kN = kC
	kO = kD
aC:
	kP = 0
	ai = kE
	aj = kF
	ak = kG
	al = kH
	am = kI
	an = kJ
	ao = kP
	ap = kK
	aq = kP
	ar = kP
	as = kL
	at = kM
	au = kN
	av = kO
b:
	u9 = m.G1
	Fn10282(m, u9+27966, an, u9+2765)
	a = m.M
	e2 = ai
	e3 = aj
	e4 = ak
	e5 = al
	e6 = am
	e7 = ao
	e8 = ap
	e9 = 0
	fa = aq
	fb = ar
	fc = as
	fd = at
	fe = au
	ff = av
x:
	if e6 == 0 {
		bP = e2
		hy = e3
		bQ = e4
		bR = e5
		bS = e7
		bT = e8
		hz = e9
		bU = fa
		bV = fb
		bW = fc
		bX = fd
		bY = fe
		bZ = ff
		goto y
	}
	hk = e2
	hl = e3
	hm = e4
	hn = e5
	ho = e6
	hp = e7
	hq = e8
	hr = e9
	hs = fa
	ht = fb
	hu = fc
	hv = fd
	hw = fe
	hx = ff
c8:
	va = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < va {
		bP = hk
		hy = hl
		bQ = hm
		bR = hn
		bS = hp
		bT = hq
		hz = hr
		bU = hs
		bV = ht
		bW = hu
		bX = hv
		bY = hw
		bZ = hx
		goto y
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = vb
	if vb != 0 {
		bP = hk
		hy = hl
		bQ = hm
		bR = hn
		bS = hp
		bT = hq
		hz = hr
		bU = hs
		bV = ht
		bW = hu
		bX = hv
		bY = hw
		bZ = hx
		goto y
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
	bP = hk
	hy = hl
	bQ = hm
	bR = hn
	bS = hp
	bT = hq
	hz = hr
	bU = hs
	bV = ht
	bW = hu
	bX = hv
	bY = hw
	bZ = hx
y:
	if bP == 0 {
		goto z
	}
	vc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < vc {
		goto z
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = vd
	if vd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
z:
	if bZ == 0 {
		goto A
	}
	ve = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ve {
		goto A
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = vf
	if vf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
A:
	if bY == 0 {
		goto B
	}
	vg = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < vg {
		goto B
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = vh
	if vh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
B:
	if bR == 0 {
		goto C
	}
	vi = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < vi {
		goto C
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = vj
	if vj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
C:
	if bX == 0 {
		goto D
	}
	vk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < vk {
		goto D
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = vl
	if vl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	if bT == 0 {
		goto E
	}
	vm = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < vm {
		goto E
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = vn
	if vn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
E:
	if bQ == 0 {
		goto F
	}
	vo = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < vo {
		goto F
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = vp
	if vp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
F:
	if bW == 0 {
		goto G
	}
	vq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < vq {
		goto G
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = vr
	if vr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
G:
	if bV == 0 {
		goto H
	}
	vs = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < vs {
		goto H
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = vt
	if vt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
H:
	if bS == 0 {
		goto I
	}
	vu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < vu {
		goto I
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = vv
	if vv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
I:
	if bU == 0 {
		goto J
	}
	vw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < vw {
		goto J
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = vx
	if vx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
J:
	m.G0 = hy + 304
	return hz
k:
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
	ai = g8
	aj = b
	ak = 0
	al = g9
	am = d
	an = ha
	ao = hb
	ap = hc
	aq = hd
	ar = he
	as = hg
	at = hh
	au = hi
	av = hj
	goto b
K:
	u1 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	g7 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = fg
	if g7 == 0 {
		goto L
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < u2 {
		goto L
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = u3
	if u3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
L:
	if z == 0 {
		goto M
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < u4 {
		goto M
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = u5
	if u5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	if y == 0 {
		L = cr
		N = cv
		O = cs
		P = ct
		Q = cu
		goto a
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < u6 {
		L = cr
		N = cv
		O = cs
		P = ct
		Q = cu
		goto a
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = u7
	w = 0
	if u7 != 0 {
		ai = cr
		aj = b
		ak = w
		al = w
		am = d
		an = cs
		ao = w
		ap = w
		aq = w
		ar = w
		as = w
		at = w
		au = ct
		av = cu
		goto b
	}
	g8 = cr
	g9 = w
	ha = cs
	hb = w
	hc = w
	hd = w
	he = w
	hf = y
	hg = w
	hh = w
	hi = ct
	hj = cu
	goto k
N:
	u0 = 0
	cr = u0
	cs = mb
	ct = hS
	cu = u0
	goto K
aD:
	km = 0
	L = uY
	N = km
	O = uZ
	P = km
	Q = km
	goto a
aE:
	uY = 0
	uZ = 239
	goto aD
l:
	if bH == 0 {
		goto O
	}
	uU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uU {
		goto O
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = uV
	if uV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
O:
	kl = 0
	if bL != 0 {
		goto c9
	}
	ai = bC
	aj = b
	ak = kl
	al = bD
	am = d
	an = bE
	ao = bF
	ap = bG
	aq = bI
	ar = bK
	as = bM
	at = bJ
	au = bN
	av = bO
	goto b
aF:
	uS = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < uS {
		bC = gT
		bD = gU
		bE = gV
		bF = gW
		bG = gX
		bH = gY
		bI = gZ
		bJ = g0
		bK = g2
		bL = g3
		bM = g4
		bN = g5
		bO = g6
		goto l
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = uT
	if uT != 0 {
		bC = gT
		bD = gU
		bE = gV
		bF = gW
		bG = gX
		bH = gY
		bI = gZ
		bJ = g0
		bK = g2
		bL = g3
		bM = g4
		bN = g5
		bO = g6
		goto l
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	bC = gT
	bD = gU
	bE = gV
	bF = gW
	bG = gX
	bH = gY
	bI = gZ
	bJ = g0
	bK = g2
	bL = g3
	bM = g4
	bN = g5
	bO = g6
	goto l
m:
	if eW == 0 {
		bC = eO
		bD = eP
		bE = eQ
		bF = eR
		bG = eS
		bH = eT
		bI = eU
		bJ = eV
		bK = eX
		bL = eY
		bM = eZ
		bN = e0
		bO = e1
		goto l
	}
	gT = eO
	gU = eP
	gV = eQ
	gW = eR
	gX = eS
	gY = eT
	gZ = eU
	g0 = eV
	g1 = eW
	g2 = eX
	g3 = eY
	g4 = eZ
	g5 = e0
	g6 = e1
	goto aF
aG:
	uQ = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < uQ {
		eO = gE
		eP = gF
		eQ = gG
		eR = gH
		eS = gI
		eT = gJ
		eU = gK
		eV = gL
		eW = gM
		eX = gN
		eY = gO
		eZ = gP
		e0 = gQ
		e1 = gR
		goto m
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = uR
	if uR != 0 {
		eO = gE
		eP = gF
		eQ = gG
		eR = gH
		eS = gI
		eT = gJ
		eU = gK
		eV = gL
		eW = gM
		eX = gN
		eY = gO
		eZ = gP
		e0 = gQ
		e1 = gR
		goto m
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	eO = gE
	eP = gF
	eQ = gG
	eR = gH
	eS = gI
	eT = gJ
	eU = gK
	eV = gL
	eW = gM
	eX = gN
	eY = gO
	eZ = gP
	e0 = gQ
	e1 = gR
	goto m
n:
	if eN == 0 {
		eO = ez
		eP = eA
		eQ = eB
		eR = eC
		eS = eD
		eT = eE
		eU = eF
		eV = eG
		eW = eH
		eX = eI
		eY = eJ
		eZ = eK
		e0 = eL
		e1 = eM
		goto m
	}
	gE = ez
	gF = eA
	gG = eB
	gH = eC
	gI = eD
	gJ = eE
	gK = eF
	gL = eG
	gM = eH
	gN = eI
	gO = eJ
	gP = eK
	gQ = eL
	gR = eM
	gS = eN
	goto aG
P:
	uO = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < uO {
		ez = ej
		eA = ek
		eB = el
		eC = em
		eD = en
		eE = eo
		eF = ep
		eG = eq
		eH = er
		eI = es
		eJ = et
		eK = eu
		eL = ev
		eM = ew
		eN = ex
		goto n
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = uP
	if uP != 0 {
		ez = ej
		eA = ek
		eB = el
		eC = em
		eD = en
		eE = eo
		eF = ep
		eG = eq
		eH = er
		eI = es
		eJ = et
		eK = eu
		eL = ev
		eM = ew
		eN = ex
		goto n
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	ez = ej
	eA = ek
	eB = el
	eC = em
	eD = en
	eE = eo
	eF = ep
	eG = eq
	eH = er
	eI = es
	eJ = et
	eK = eu
	eL = ev
	eM = ew
	eN = ex
	goto n
aH:
	if kk == 0 {
		ez = j5
		eA = j6
		eB = j7
		eC = j8
		eD = j9
		eE = ka
		eF = kb
		eG = kc
		eH = kd
		eI = ke
		eJ = kf
		eK = kg
		eL = kh
		eM = ki
		eN = kj
		goto n
	}
	ej = j5
	ek = j6
	el = j7
	em = j8
	en = j9
	eo = ka
	ep = kb
	eq = kc
	er = kd
	es = ke
	et = kf
	eu = kg
	ev = kh
	ew = ki
	ex = kj
	ey = kk
	goto P
Q:
	uM = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < uM {
		goto aI
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = uN
	if uN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aI:
	j5 = jP
	j6 = jR
	j7 = jS
	j8 = jQ
	j9 = jT
	ka = jU
	kb = jV
	kc = jW
	kd = jX
	ke = jY
	kf = j0
	kg = jZ
	kh = j1
	ki = j2
	kj = j3
	kk = j4
	goto aH
o:
	aD = 0
	if eg == aD {
		j5 = d5
		j6 = d6
		j7 = d7
		j8 = aD
		j9 = d8
		ka = d9
		kb = aD
		kc = ea
		kd = eb
		ke = aD
		kf = ec
		kg = aD
		kh = ed
		ki = ee
		kj = ef
		kk = eh
		goto aH
	}
	jP = d5
	jQ = aD
	jR = d6
	jS = d7
	jT = d8
	jU = d9
	jV = aD
	jW = ea
	jX = eb
	jY = aD
	jZ = aD
	j0 = ec
	j1 = ed
	j2 = ee
	j3 = ef
	ei = eg
	j4 = eh
	goto Q
c:
	uK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < uK {
		goto aJ
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = uL
	if uL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	d5 = a8
	d6 = a9
	d7 = ba
	d8 = bb
	d9 = bd
	ea = bc
	eb = be
	ec = bf
	ed = bg
	ee = bh
	ef = bi
	eg = bj
	eh = bk
	goto o
aK:
	gD = 0
	a8 = uA
	a9 = uB
	ba = uC
	bb = uD
	bc = uE
	bd = gD
	be = gD
	bf = uF
	bg = uG
	bh = uH
	ah = uI
	bi = uJ
	bj = gD
	bk = gD
	goto c
aL:
	uA = ur
	uB = us
	uC = ut
	uD = uu
	uE = uv
	uF = 0
	uG = uw
	uH = ux
	uI = uy
	uJ = uz
	goto aK
aM:
	ur = uj
	us = uk
	ut = ul
	uu = um
	uv = un
	uw = uo
	ux = up
	uy = uq
	uz = 0
	goto aL
p:
	ui = 0
	uj = gx
	uk = gy
	ul = gz
	um = ui
	un = ui
	uo = gA
	up = gB
	uq = gC
	goto aM
aN:
	gw = 0
	gx = gw
	gy = gw
	gz = 239
	gA = gw
	gB = gw
	gC = S
	goto p
c7:
	cw = b + 272 | 4
	aE = b + 276
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	vB = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	hA = vB
da:
	bl = *(*int32)(unsafe.Add(a, uint32(hA)))
	if bl == 0 {
		goto db
	}
	vC = m.G5
	if bl != vC {
		goto dc
	}
db:
	kW = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	if kW != 0 {
		hA = kW
		goto da
	}
	hB = 0
	fg = hB
	y = hB
	z = hB
dd:
	kZ = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[108])))
	hD = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[109])))
	vF = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, vE, hD, vF)
	a = m.M
	if cx == 0 {
		goto de
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < k0 {
		R = cx
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = k0 + 1
	R = cx
aO:
	k3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+52))
	k5 = *(*int32)(unsafe.Add(a, uint32(k3)+56))
	if k5 == 0 {
		goto aP
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	if k6 == 0 {
		goto aP
	}
	vJ = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, R, d)
	a = m.M
	h = vJ
aQ:
	if h != 0 {
		goto df
	}
	hE = 0
	cG = R
	hO = hE
	hP = hE
	hQ = hE
aR:
	lZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lZ {
		goto aS
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = l1
	if l1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aS:
	cH = hO
	cI = hP
	cJ = hQ
dg:
	if cJ == 0 {
		goto R
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l2 {
		goto R
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l3
	if l3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
R:
	if cI == 0 {
		goto S
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < l4 {
		goto S
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = l5
	if l5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
S:
	if cH == 0 {
		goto d
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < l6 {
		goto d
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = l7
	if l7 == 0 {
		ma = cH
		goto aT
	}
d:
	hR = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	wh = m.G36
	hS = 0
	mb = 233
	if hR == hS {
		goto N
	}
	br = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(wh)))
	if br != aG {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = 0
	fo = hR
di:
	mj = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mj {
		goto T
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mk
	if mk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
T:
	ml = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	fp = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = fg
	if fp == 0 {
		goto U
	}
	mm = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mm {
		goto U
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mn
	if mn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
U:
	if z == 0 {
		goto V
	}
	mo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mo {
		goto V
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mp
	if mp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if y == 0 {
		goto W
	}
	mq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < mq {
		goto W
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mr
	if mr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	ms = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[108])))
	hY = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[110])))
	ws = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, wr, hY, ws)
	a = m.M
	if cK == 0 {
		goto dj
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mt {
		ax = cK
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = mt + 1
	ax = cK
aU:
	ww = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[111])))
	wx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(wx)+72))
	if mx == 0 {
		goto dk
	}
	wy = m.T0[mx].(func(*base.Module, int32, int32) int32)(m, ax, mw)
	a = m.M
	S = wy
dl:
	if S != 0 {
		goto dm
	}
	T = 0
	f3 = T
	f4 = 239
	f5 = T
	f6 = T
	f7 = T
	f8 = T
	f9 = T
	ga = T
	gb = T
	gc = T
	gd = T
	ge = ax
X:
	jw = 0
	gE = jw
	gF = f3
	gG = f4
	gH = f5
	gI = f6
	gJ = f7
	gK = f8
	gL = f9
	gM = ga
	gN = gb
	gO = gc
	gP = gd
	gQ = jw
	gR = jw
	gS = ge
	goto aG
dc:
	kX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = kX + 1
dn:
	hC = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < kY {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = kY + 1
do:
	vD = m.Env.PyException_GetTraceback(m, bl)
	a = m.M
	fg = bl
	y = vD
	z = hC
	goto dd
de:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto dp
	}
	vG = m.G22
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = m.Env.PyErr_GivenExceptionMatches(m, k1, vH)
	a = m.M
	if vI == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	k2 = Fn10285(m, hD)
	a = m.M
	if k2 == 0 {
		goto d
	}
	R = k2
	goto aO
aP:
	if k4 == 0 {
		goto dq
	}
	vK = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	if vK != 0 {
		vL = Fn10286(m, R, d)
		a = m.M
		h = vL
		goto aQ
	}
dq:
	vM = Fn10287(m, R, d)
	a = m.M
	h = vM
	goto aQ
aT:
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
	goto d
q:
	l8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l8 {
		goto d
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = l9
	if l9 != 0 {
		goto d
	}
	ma = h
	goto aT
df:
	k7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k7 {
		goto aV
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k8
	if k8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vN = m.G13
	if k9 == vN {
		goto dr
	}
	vO = m.G14
	if k9 != vO {
		goto ds
	}
	la = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if la != 3 {
		cy = la
		goto aW
	}
	lb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lc {
		hF = lb
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = lc + 1
	vP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hF = vP
dt:
	fi = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < ld {
		le = hF
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = ld + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	le = vQ
du:
	hG = *(*int32)(unsafe.Add(a, uint32(le)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(hG)))
	if lf <= 1073741823 {
		lm = fh
		ln = lf
		hI = hG
		lo = fi
		goto aX
	}
	cz = fh
	cA = hG
	cB = fi
aY:
	lp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lp {
		bn = cz
		bo = cA
		bp = cB
		goto r
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lq
	if lq == 0 {
		lw = cz
		lx = h
		ly = cA
		lz = cB
		goto aZ
	}
	bn = cz
	bo = cA
	bp = cB
r:
	lA = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[108])))
	hJ = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[112])))
	v5 = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, v4, hJ, v5)
	a = m.M
	if cD == 0 {
		goto dv
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lB {
		aw = cD
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = lB + 1
	aw = cD
a0:
	v9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	wa = m.G12
	if v9 == wa {
		goto dw
	}
	lI = cw
	b1 = 0
	lJ = -2147483644
	cE = aw
dx:
	wb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = wb
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b1
	lK = Fn10275(m, cE, lI, lJ)
	a = m.M
	if b1 == 0 {
		goto Y
	}
	lL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lL {
		goto Y
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lM
	if lM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
Y:
	lN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lN {
		goto a1
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lO
	if lO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a1:
	if lK == 0 {
		goto Z
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	fm = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = fg
	if fm == 0 {
		goto aa
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lQ {
		goto aa
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = lR
	if lR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
aa:
	if z == 0 {
		goto ab
	}
	lS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lS {
		goto ab
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lT
	if lT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	lU = 0
	if y == lU {
		goto ac
	}
	lV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lV {
		goto ac
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lW
	if lW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	bq = 0
	hk = bn
	hl = b
	hm = bq
	hn = lU
	ho = d
	hp = bq
	hq = bq
	hr = lK
	hs = bq
	ht = bq
	hu = bq
	hv = bq
	hw = bo
	hx = bp
	goto c8
ad:
	lX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lX {
		goto a2
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lY
	if lY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a2:
	wc = Fn10292(m)
	a = m.M
	if wc != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hN
	wd = m.G1
	we = m.G9
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	wg = m.Env.PyErr_Format(m, wf, wd+53039, b+256)
	a = m.M
dy:
	cF = 0
	if bm == cF {
		cH = cF
		cI = cF
		cJ = fn
		goto dg
	}
	cG = bm
	hO = cF
	hP = cF
	hQ = fn
	goto aR
aZ:
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
	bn = lw
	bo = ly
	bp = lz
	goto r
ds:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A == 0 {
		goto q
	}
	lr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lr {
		goto a3
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ls
	if ls != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a3:
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(vZ)+112))
	bm = m.T0[fl].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bm != 0 {
		goto dz
	}
	lt = 0
	hM = lt
	hN = vY + 27635
	fn = lt
	goto ad
aX:
	*(*int32)(unsafe.Add(a, uint32(hI))) = ln + 1
	cz = lm
	cA = hI
	cB = lo
	goto aY
dA:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lj = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lj {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lj + 1
dB:
	fk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lk = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lk {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = lk + 1
dC:
	hH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ll = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741824 <= ll {
		cz = fj
		cA = hH
		cB = fk
		goto aY
	}
	lm = fj
	ln = ll
	hI = hH
	lo = fk
	goto aX
aW:
	if cy < 4 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 3
	vR = m.G1
	vS = m.G9
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	vU = m.Env.PyErr_Format(m, vT, vR+124945, b+224)
	a = m.M
	goto q
dr:
	lg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if lg == 3 {
		goto dA
	}
	cy = lg
	goto aW
dD:
	if cy < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cy
	lh = m.G1
	if cy == 1 {
		goto dE
	}
	li = 27635
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lh + li
	vV = m.G9
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = m.Env.PyErr_Format(m, vW, lh+53039, b+240)
	a = m.M
	goto q
dE:
	li = 125320
	goto dF
dz:
	v0 = m.G1
	b0 = m.T0[fl].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if b0 == 0 {
		hM = 1
		hN = v0 + 125320
		fn = 0
		goto ad
	}
	v1 = m.G1
	cC = m.T0[fl].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cC == 0 {
		hM = 2
		hN = v1 + 27635
		fn = b0
		goto ad
	}
	v2 = m.T0[fl].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	v3 = Fn10440(m, v2, 3)
	a = m.M
	if v3 < 0 {
		cG = bm
		hO = A
		hP = cC
		hQ = b0
		goto aR
	}
	lu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lu {
		bn = bm
		bo = cC
		bp = b0
		goto r
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lv
	if lv != 0 {
		bn = bm
		bo = cC
		bp = b0
		goto r
	}
	lw = bm
	lx = A
	ly = cC
	lz = b0
	goto aZ
Z:
	cr = bn
	cs = 237
	ct = bo
	cu = bp
	goto K
dv:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto dG
	}
	v6 = m.G22
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_GivenExceptionMatches(m, lC, v7)
	a = m.M
	if v8 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	lD = Fn10285(m, hJ)
	a = m.M
	if lD == 0 {
		goto Z
	}
	aw = lD
	goto a0
dw:
	hK = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < lE {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = lE + 1
dH:
	lF = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < lF {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = lF + 1
dI:
	lG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lG {
		goto a4
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lH
	if lH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a4:
	lI = b + 272
	b1 = hL
	lJ = 5
	cE = hK
	goto dx
dh:
	wi = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(wi)+84))
	if mc&67108864 == 0 {
		goto dJ
	}
	wj = Fn10430(m, br, aG)
	a = m.M
	hW = wj
a5:
	hX = 0
	if hW == hX {
		cr = hX
		cs = mb
		ct = hS
		cu = hX
		goto K
	}
a6:
	mh = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = mi
	if mh == mi {
		goto T
	}
	fo = mh
	goto di
dJ:
	wk = *(*int32)(unsafe.Add(a, uint32(br)+4))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+84))
	if -1 < wl {
		goto s
	}
	if -1 < mc {
		goto s
	}
	wm = *(*int32)(unsafe.Add(a, uint32(br)+84))
	if wm&1073741824 == 0 {
		goto s
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if wn&64 == 0 {
		goto s
	}
	hT = *(*int32)(unsafe.Add(a, uint32(br)+172))
	if hT == 0 {
		goto dK
	}
	md = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	if md < 1 {
		goto N
	}
	hU = hT + 16
	me = md
dL:
	wo = *(*int32)(unsafe.Add(a, uint32(hU)))
	if wo == aG {
		goto a6
	}
	mf = me + -1
	if mf == 0 {
		goto N
	}
	hU = hU + 4
	me = mf
	goto dL
s:
	wq = m.Env.PyErr_GivenExceptionMatches(m, br, aG)
	a = m.M
	hW = wq
	goto a5
dK:
	hV = br
dM:
	if hV == 0 {
		goto dN
	}
	mg = *(*int32)(unsafe.Add(a, uint32(hV)+128))
	if mg != aG {
		hV = mg
		goto dM
	}
	goto a6
dN:
	wp = m.G24
	hW = base.B2i32(aG == wp)
	goto a5
dj:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto dO
	}
	wt = m.G22
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	wv = m.Env.PyErr_GivenExceptionMatches(m, mu, wu)
	a = m.M
	if wv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	mv = Fn10285(m, hY)
	a = m.M
	if mv == 0 {
		goto aE
	}
	ax = mv
	goto aU
dk:
	wz = m.Env.PyObject_GetAttr(m, ax, mw)
	a = m.M
	S = wz
	goto dl
f:
	jO = 0
	jP = jO
	jQ = dO
	jR = dP
	jS = dQ
	jT = dR
	jU = dS
	jV = dT
	jW = dU
	jX = dV
	jY = dW
	jZ = dX
	j0 = dY
	j1 = jO
	j2 = jO
	j3 = dZ
	ei = d0
	j4 = d1
	goto Q
a7:
	dO = t4
	dP = t5
	dQ = t6
	dR = t7
	dS = t8
	dT = t9
	dU = 0
	dV = ua
	dW = ub
	dX = uc
	dY = ud
	dZ = ue
	d0 = uf
	d1 = ug
	goto f
a8:
	a7 = 0
	t4 = a7
	t5 = tZ
	t6 = t0
	t7 = a7
	t8 = a7
	t9 = a7
	ua = t1
	ub = a7
	uc = a7
	ud = a7
	ue = a7
	uf = t2
	ug = t3
	goto a7
a9:
	tY = 0
	tZ = c
	t0 = tW
	t1 = tY
	t2 = tX
	t3 = tY
	goto a8
ae:
	a6 = 0
	dO = a6
	dP = c
	dQ = jM
	dR = r
	dS = a6
	dT = a6
	dU = k
	dV = jN
	dW = a6
	dX = a6
	dY = a6
	dZ = a6
	d0 = q
	d1 = a6
	goto f
af:
	ag = 0
	if gs != 0 {
		a8 = ag
		a9 = gm
		ba = gn
		bb = gp
		bc = gq
		bd = ag
		be = gr
		bf = ag
		bg = ag
		bh = ag
		ah = gs
		bi = gt
		bj = gu
		bk = gv
		goto c
	}
	d5 = ag
	d6 = gm
	d7 = gn
	d8 = gp
	d9 = ag
	ea = gq
	eb = gr
	ec = ag
	ed = ag
	ee = ag
	ef = gt
	eg = gu
	eh = gv
	goto o
ag:
	tT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tT {
		goto ba
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tU
	if tU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ba:
	A2 = Fn10292(m)
	a = m.M
	if A2 != 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jJ
	A3 = m.G1
	A4 = m.G9
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = m.Env.PyErr_Format(m, A5, A3+53039, b+208)
	a = m.M
dP:
	tV = 0
	gm = c
	gn = 242
	gp = r
	gq = k
	gr = 0
	gs = jL
	gt = cn
	gu = tV
	gv = tV
	goto af
g:
	jE = 0
	Fn10248(m, jE)
	a = m.M
	Fn10248(m, jE)
	a = m.M
	Fn10248(m, jE)
	a = m.M
	AK = m.G18
	if r == AK {
		goto bb
	}
	AL = m.G17
	if r == AL {
		goto bb
	}
	AM = m.G5
	if r != AM {
		goto dQ
	}
bb:
	AN = m.G18
	ty = base.B2i32(r == AN)
dR:
	if ty == 0 {
		goto dS
	}
	tz = 244
	AO = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[113])))
	dK = Fn10274(m, r, AP, 2)
	a = m.M
	if dK != 0 {
		goto dT
	}
	gk = 0
	gl = tz
ah:
	ku = ad
	kv = b
	kw = gk
	kx = c
	ky = d
	kz = gl
	kA = r
	kB = k
	kC = ae
	kD = af
	goto aB
bc:
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
	ad = ts
	ae = tt
	af = tu
	goto g
dU:
	tm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < tm {
		goto bd
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = tn
	if tn != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(AF)+112))
	cn = m.T0[gj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if cn != 0 {
		goto dV
	}
	to = 0
	jJ = AE + 27635
	jK = to
	jL = to
	goto ag
be:
	jM = 242
	jN = 0
	goto ae
dW:
	C = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if C != 0 {
		goto dU
	}
	goto be
ai:
	tk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < tk {
		ad = dF
		ae = dG
		af = dH
		goto g
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = tl
	if tl == 0 {
		ts = dF
		tt = dG
		tu = dH
		tv = q
		goto bc
	}
	ad = dF
	ae = dG
	af = dH
	goto g
bf:
	*(*int32)(unsafe.Add(a, uint32(jD))) = th + 1
	dF = ti
	dG = jD
	dH = tj
	goto ai
dX:
	gh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	te = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < te {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = te + 1
dY:
	gi = *(*int32)(unsafe.Add(a, uint32(q)+20))
	tf = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < tf {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = tf + 1
dZ:
	jC = *(*int32)(unsafe.Add(a, uint32(q)+24))
	tg = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741824 <= tg {
		dF = gh
		dG = jC
		dH = gi
		goto ai
	}
	th = tg
	ti = gh
	jD = jC
	tj = gi
	goto bf
bg:
	if dE < 4 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	Ax = m.G1
	Ay = m.G9
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = m.Env.PyErr_Format(m, Az, Ax+124945, b+176)
	a = m.M
	goto be
d1:
	ta = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ta == 3 {
		goto dX
	}
	dE = ta
	goto bg
aj:
	s5 = 242
	s6 = m.G1
	Fn10282(m, s6+33680, s5, s6+2765)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if s7 <= 1073741823 {
		goto d2
	}
	jA = 0
	kn = jA
	ko = c
	kp = s5
	kq = r
	kr = k
	ks = jA
	kt = jA
	goto aA
bh:
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = k
	sV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < sV {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = sV + 1
d3:
	An = m.G2
	dC = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[114])))
	Ap = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[115])))
	Aq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[116])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[117])))
	As = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[118])))
	q = Fn10433(m, Ao, An+5704, Ap, bB, Aq, Ar, As)
	a = m.M
	if q == 0 {
		dD = bB
		goto aj
	}
	sW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sW {
		goto bi
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = sX
	if sX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bi:
	sY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	At = m.G13
	if sY == At {
		goto d1
	}
	Au = m.G14
	if sY != Au {
		goto dW
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if sZ != 3 {
		dE = sZ
		goto bg
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(s0)))
	s1 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < s1 {
		jy = s0
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = s1 + 1
	Av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	jy = Av
d4:
	gg = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < s2 {
		s3 = jy
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = s2 + 1
	Aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s3 = Aw
d5:
	jz = *(*int32)(unsafe.Add(a, uint32(s3)+8))
	s4 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if s4 <= 1073741823 {
		th = s4
		ti = gf
		jD = jz
		tj = gg
		goto bf
	}
	dF = gf
	dG = jz
	dH = gg
	goto ai
ak:
	d2 = jx
	d3 = c
	d4 = 249
	goto j
dm:
	my = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < my {
		goto bj
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mz
	if mz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bj:
	mA = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[108])))
	hZ = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[119])))
	wB = *(*int32)(unsafe.Add(a, uint32(hZ)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, wA, hZ, wB)
	a = m.M
	if cL == 0 {
		goto d6
	}
	mB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < mB {
		b2 = cL
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = mB + 1
	b2 = cL
bk:
	wF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	wG = m.G12
	if wF == wG {
		goto d7
	}
	b3 = 0
	mI = aE
	mJ = -2147483646
	cM = S
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b3
	c = Fn10275(m, cM, mI, mJ)
	a = m.M
	if b3 == 0 {
		goto al
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < mK {
		goto al
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = mL
	if mL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
al:
	mM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mM {
		goto bl
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = mN
	if mN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bl:
	mO = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mO {
		goto bm
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mP
	if mP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bm:
	h2 = 0
	if c != 0 {
		goto d9
	}
	uY = h2
	uZ = 239
	goto aD
d6:
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto ea
	}
	wC = m.G22
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_GivenExceptionMatches(m, mC, wD)
	a = m.M
	if wE == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	mD = Fn10285(m, hZ)
	a = m.M
	if mD == 0 {
		goto aN
	}
	b2 = mD
	goto bk
d7:
	h0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	mE = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < mE {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = mE + 1
eb:
	mF = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < mF {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = mF + 1
ec:
	mG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mG {
		goto bn
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mH
	if mH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	b3 = h1
	mI = b + 272
	mJ = 3
	cM = h0
	goto d8
d9:
	wH = m.G18
	if c == wH {
		goto bo
	}
	wI = m.G17
	if c == wI {
		goto bo
	}
	wJ = m.G5
	if c != wJ {
		goto ed
	}
bo:
	wK = m.G18
	mS = base.B2i32(c == wK)
ee:
	if mS == 0 {
		goto ef
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mT {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mT + 1
eg:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h3
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	D = m.Env.PyObject_VectorcallMethod(m, wM, b+272, int32(-2147483647), h3)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mU {
		goto bp
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mV
	if mV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bp:
	if D != 0 {
		goto eh
	}
	d2 = h3
	d3 = c
	d4 = 241
	goto j
h:
	a3 = 0
	f3 = dy
	f4 = dz
	f5 = a3
	f6 = a3
	f7 = a3
	f8 = a3
	f9 = a3
	ga = dA
	gb = a3
	gc = a3
	gd = a3
	ge = dB
	goto X
bq:
	dy = c
	dz = 249
	dA = 0
	dB = V
	goto h
am:
	L = jt
	N = e
	O = ju
	P = 0
	Q = jv
	goto a
br:
	js = 0
	gx = js
	gy = e
	gz = sT
	gA = js
	gB = js
	gC = sU
	goto p
an:
	sS = 0
	uj = jq
	uk = e
	ul = jr
	um = u
	un = s
	uo = sS
	up = sS
	uq = p
	goto aM
ao:
	sQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < sQ {
		goto bs
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = sR
	if sR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bs:
	Ai = Fn10292(m)
	a = m.M
	if Ai != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jp
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jo
	Aj = m.G1
	Ak = m.G9
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Am = m.Env.PyErr_Format(m, Al, Aj+53039, b+144)
	a = m.M
ei:
	cm = 0
	d5 = 0
	d6 = e
	d7 = 252
	d8 = u
	d9 = cm
	ea = s
	eb = cm
	ec = cm
	ed = cm
	ee = cm
	ef = jn
	eg = b7
	eh = cm
	goto o
ap:
	ku = X
	kv = b
	kw = jl
	kx = e
	ky = d
	kz = jm
	kA = u
	kB = s
	kC = Y
	kD = W
	goto aB
bt:
	if sx == 0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = u
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jh
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = z7
	z8 = m.G26
	cl = Fn10275(m, z8, b+276, -2147483646)
	a = m.M
	Fn10248(m, jh)
	a = m.M
	if cl != 0 {
		goto ek
	}
	jl = jh
	jm = 254
	goto ap
bu:
	jt = sw
	ju = 259
	jv = 0
	goto am
bv:
	K = 0
	ej = ss
	ek = i
	el = st
	em = K
	en = K
	eo = K
	ep = K
	eq = K
	er = K
	es = K
	et = K
	eu = K
	ev = K
	ew = su
	ex = K
	ey = sv
	goto P
bw:
	tZ = i
	t0 = 261
	t1 = 0
	t2 = sr
	t3 = aI
	goto a8
bx:
	sq = 0
	L = sq
	N = l
	O = so
	P = sq
	Q = sp
	goto a
by:
	sn = 0
	gx = sn
	gy = l
	gz = sk
	gA = sn
	gB = sl
	gC = sm
	goto p
bz:
	so = 267
	sp = sj
	goto bx
bA:
	si = 0
	L = si
	N = j
	O = sg
	P = si
	Q = sh
	goto a
aq:
	aZ = 0
	f3 = j
	f4 = jf
	f5 = aZ
	f6 = aZ
	f7 = aZ
	f8 = aZ
	f9 = aZ
	ga = jg
	gb = aZ
	gc = aZ
	gd = aZ
	ge = n
	goto X
t:
	se = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < se {
		goto bB
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = sf
	if sf != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	z1 = Fn10292(m)
	a = m.M
	if z1 != 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f0
	z2 = m.G1
	z3 = m.G9
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	z5 = m.Env.PyErr_Format(m, z4, z2+53039, b+80)
	a = m.M
el:
	je = 0
	gm = j
	gn = 269
	gp = je
	gq = je
	gr = 0
	gs = f2
	gt = je
	gu = cb
	gv = fZ
	goto af
bC:
	du = 0
	ai = du
	aj = b
	ak = du
	al = j
	am = d
	an = 270
	ao = by
	ap = du
	aq = bv
	ar = bw
	as = bx
	at = du
	au = du
	av = sd
	goto b
bD:
	sg = 272
	sh = sc
	goto bA
i:
	r9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < r9 {
		goto bE
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = sa
	if sa != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bE:
	zW = Fn10292(m)
	a = m.M
	if zW != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dp
	zX = m.G1
	zY = m.G9
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	z0 = m.Env.PyErr_Format(m, zZ, zX+53039, b+32)
	a = m.M
em:
	sb = 0
	gm = f
	gn = 274
	gp = sb
	gq = sb
	gr = dr
	gs = cf
	gt = 0
	gu = dt
	gv = dq
	goto af
bF:
	fY = 0
	ai = fY
	aj = b
	ak = fY
	al = f
	am = d
	an = r7
	ao = aS
	ap = aU
	aq = aT
	ar = aV
	as = aW
	at = fY
	au = fY
	av = r8
	goto b
bG:
	do = 0
	t4 = aS
	t5 = f
	t6 = 275
	t7 = aU
	t8 = do
	t9 = aT
	ua = do
	ub = aV
	uc = aW
	ud = do
	ue = do
	uf = aA
	ug = do
	goto a7
e:
	r6 = 0
	L = r6
	N = ci
	O = cj
	P = r6
	Q = ck
	goto a
ed:
	mQ = 0
	mR = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if mQ <= mR {
		mS = mR
		goto ee
	}
	ci = c
	cj = 240
	ck = mQ
	goto e
ef:
	na = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[108])))
	h5 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[110])))
	wZ = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, wY, h5, wZ)
	a = m.M
	if cN == 0 {
		goto en
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nb {
		ay = cN
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = nb + 1
	ay = cN
bH:
	w3 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[111])))
	w4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(w4)+72))
	if nf == 0 {
		goto eo
	}
	w5 = m.T0[nf].(func(*base.Module, int32, int32) int32)(m, ay, ne)
	a = m.M
	V = w5
ep:
	if V != 0 {
		goto eq
	}
	tW = 249
	tX = ay
	goto a9
eh:
	wN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	wO = m.G14
	if wN != wO {
		goto bI
	}
	wP = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, D)
	a = m.M
	if wP == 0 {
		goto bI
	}
	mW = *(*int32)(unsafe.Add(a, uint32(D)))
	if mW <= 1073741823 {
		goto er
	}
	k = D
ar:
	m0 = 0
	fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if m0 < fr {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fr
	m1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m1 + 27635
	wR = m.G9
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = m.Env.PyErr_Format(m, wS, m1+53039, b+160)
	a = m.M
	U = 0
	a8 = m0
	a9 = c
	ba = 241
	bb = U
	bc = U
	bd = U
	be = U
	bf = U
	bg = U
	bh = U
	ah = k
	bi = U
	bj = U
	bk = U
	goto c
bJ:
	if 1073741823 < h4 {
		k = fq
		goto ar
	}
	mZ = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mZ
	if mZ != 0 {
		k = fq
		goto ar
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = fq
	goto ar
bI:
	mY = m.Env.PySequence_List(m, D)
	a = m.M
	if mY != 0 {
		goto et
	}
	tW = 241
	tX = D
	goto a9
er:
	mX = mW + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = mX
	h4 = mX
	fq = D
	goto bJ
et:
	wQ = *(*int32)(unsafe.Add(a, uint32(D)))
	h4 = wQ
	fq = mY
	goto bJ
es:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fr + -1
	m2 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[122])))
	wU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = *(*int32)(unsafe.Add(a, uint32(wU+fr<<2+-4)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[123])))
	if m3 < 1 {
		goto eu
	}
	wV = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	if wV == 24 {
		m4 = m.G1
		m5 = m3 + -1
		*(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[123]))) = m5
		b4 = *(*int32)(unsafe.Add(a, uint32(m4+1051076+m5<<2)+3280))
		kQ = 0
		*(*int64)(unsafe.Add(a, uint32(b4)+16)) = kQ
		*(*int64)(unsafe.Add(a, uint32(b4)+8)) = kQ
		*(*int64)(unsafe.Add(a, uint32(b4))) = kQ
		wW = m.Env.PyObject_Init(m, b4, fs)
		a = m.M
		m.Env.PyObject_GC_Track(m, b4)
		a = m.M
		bB = b4
		goto bh
	}
eu:
	wX = *(*int32)(unsafe.Add(a, uint32(fs)+152))
	m6 = m.T0[wX].(func(*base.Module, int32, int32) int32)(m, fs, 0)
	a = m.M
	if m6 != 0 {
		bB = m6
		goto bh
	}
	m7 = m.G5
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < m8 {
		dD = m7
		goto aj
	}
	m9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m9))) = m8 + 1
	dD = m9
	goto aj
en:
	nc = m.Env.PyErr_Occurred(m)
	a = m.M
	if nc == 0 {
		goto ev
	}
	w0 = m.G22
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	w2 = m.Env.PyErr_GivenExceptionMatches(m, nc, w1)
	a = m.M
	if w2 == 0 {
		jx = h2
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ev:
	nd = Fn10285(m, h5)
	a = m.M
	if nd == 0 {
		jx = h2
		goto ak
	}
	ay = nd
	goto bH
eo:
	w6 = m.Env.PyObject_GetAttr(m, ay, ne)
	a = m.M
	V = w6
	goto ep
eq:
	ng = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ng {
		goto bK
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nh
	if nh != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bK:
	ni = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[108])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[124])))
	w8 = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	cO = m.Env.X_PyDict_GetItem_KnownHash(m, w7, h6, w8)
	a = m.M
	if cO == 0 {
		goto ew
	}
	nj = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nj {
		b5 = cO
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = nj + 1
	b5 = cO
bL:
	xc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	xd = m.G12
	if xc == xd {
		goto ex
	}
	b6 = 0
	nq = aE
	nr = -2147483646
	cP = V
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b6
	e = Fn10275(m, cP, nq, nr)
	a = m.M
	if b6 == 0 {
		goto as
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ns {
		goto as
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = nt
	if nt != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
as:
	nu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nu {
		goto bM
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nv
	if nv != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bM:
	nw = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nw {
		goto bN
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nx
	if nx != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bN:
	h9 = 0
	if e == h9 {
		jx = h9
		goto ak
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ny {
		goto bO
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nz
	if nz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	xe = m.G18
	if e == xe {
		goto bP
	}
	xf = m.G17
	if e == xf {
		goto bP
	}
	xg = m.G5
	if e != xg {
		goto ez
	}
bP:
	xh = m.G18
	nC = base.B2i32(e == xh)
eA:
	if nC == 0 {
		goto eB
	}
	nD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nD {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nD + 1
eC:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[120])))
	E = m.Env.PyObject_VectorcallMethod(m, xj, b+272, int32(-2147483647), ia)
	a = m.M
	Fn10248(m, e)
	a = m.M
	if E != 0 {
		goto eD
	}
	jt = ia
	ju = 251
	jv = 0
	goto am
ew:
	nk = m.Env.PyErr_Occurred(m)
	a = m.M
	if nk == 0 {
		goto eE
	}
	w9 = m.G22
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_GivenExceptionMatches(m, nk, xa)
	a = m.M
	if xb == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eE:
	nl = Fn10285(m, h6)
	a = m.M
	if nl == 0 {
		goto bq
	}
	b5 = nl
	goto bL
ex:
	h7 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	nm = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < nm {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = nm + 1
eF:
	nn = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < nn {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = nn + 1
eG:
	no = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < no {
		goto bQ
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = np
	if np != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bQ:
	b6 = h8
	nq = b + 272
	nr = 3
	cP = h7
	goto ey
ez:
	nA = 0
	nB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if nA <= nB {
		nC = nB
		goto eA
	}
	jt = 0
	ju = 250
	jv = nA
	goto am
eB:
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[110])))
	aH = Fn10268(m, xO)
	a = m.M
	if aH == 0 {
		sw = h9
		goto bu
	}
	xP = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[111])))
	xQ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(xQ)+72))
	if oh == 0 {
		goto eH
	}
	xR = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, aH, og)
	a = m.M
	Z = xR
eI:
	if Z != 0 {
		goto eJ
	}
	sT = 259
	sU = aH
	goto br
eD:
	xk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	xl = m.G14
	if xk != xl {
		goto bR
	}
	xm = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, E)
	a = m.M
	if xm == 0 {
		goto bR
	}
	nE = *(*int32)(unsafe.Add(a, uint32(E)))
	if nE <= 1073741823 {
		goto eK
	}
	s = E
at:
	nI = 0
	fu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nI < fu {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fu
	nJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nJ + 27635
	xo = m.G9
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_Format(m, xp, nJ+53039, b+96)
	a = m.M
	az = 0
	f3 = e
	f4 = 251
	f5 = az
	f6 = az
	f7 = az
	f8 = az
	f9 = az
	ga = az
	gb = az
	gc = az
	gd = az
	ge = s
	goto X
bS:
	if 1073741823 < ib {
		s = ft
		goto at
	}
	nH = ib + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nH
	if nH != 0 {
		s = ft
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = ft
	goto at
bR:
	nG = m.Env.PySequence_List(m, E)
	a = m.M
	if nG != 0 {
		goto eM
	}
	sT = 251
	sU = E
	goto br
eK:
	nF = nE + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = nF
	ib = nF
	ft = E
	goto bS
eM:
	xn = *(*int32)(unsafe.Add(a, uint32(E)))
	ib = xn
	ft = nG
	goto bS
eL:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = fu + -1
	xr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(xr+fu<<2+-4)))
	p = Fn10459(m, s)
	a = m.M
	if p == 0 {
		nK = 0
		kn = nI
		ko = e
		kp = 252
		kq = u
		kr = s
		ks = nK
		kt = nK
		goto aA
	}
	nL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	xs = m.G13
	if nL == xs {
		goto eN
	}
	xt = m.G14
	if nL != xt {
		goto eO
	}
	nM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nM != 3 {
		cQ = nM
		goto bT
	}
	nN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < nO {
		ic = nN
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = nO + 1
	xu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ic = xu
eP:
	fw = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < nP {
		nQ = ic
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = nP + 1
	xv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	nQ = xv
eQ:
	id = *(*int32)(unsafe.Add(a, uint32(nQ)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(id)))
	if nR <= 1073741823 {
		nZ = nR
		n0 = fw
		n1 = fv
		ih = id
		goto bU
	}
	cR = fw
	cS = fv
	cT = id
bV:
	n2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < n2 {
		W = cR
		X = cS
		Y = cT
		goto u
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = n3
	if n3 == 0 {
		oa = p
		ob = cR
		oc = cS
		od = cT
		goto bW
	}
	W = cR
	X = cS
	Y = cT
u:
	ii = 0
	Fn10248(m, ii)
	a = m.M
	Fn10248(m, ii)
	a = m.M
	Fn10248(m, ii)
	a = m.M
	xJ = m.G18
	if u == xJ {
		goto bX
	}
	xK = m.G17
	if u == xK {
		goto bX
	}
	xL = m.G5
	if u != xL {
		goto eR
	}
bX:
	xM = m.G18
	sx = base.B2i32(u == xM)
	goto bt
bW:
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
	W = ob
	X = oc
	Y = od
	goto u
eS:
	n4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < n4 {
		goto bY
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = n5
	if n5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bY:
	xD = m.G1
	n6 = 0
	xE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(xE)+112))
	b7 = m.T0[fz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if b7 != 0 {
		goto eT
	}
	jn = n6
	jo = xD + 27635
	jp = 0
	goto ao
bZ:
	jq = 0
	jr = 252
	goto an
eO:
	B = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if B != 0 {
		goto eS
	}
	goto bZ
bU:
	*(*int32)(unsafe.Add(a, uint32(ih))) = nZ + 1
	cR = n0
	cS = n1
	cT = ih
	goto bV
eU:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nW {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = nW + 1
eV:
	fy = *(*int32)(unsafe.Add(a, uint32(p)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < nX {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = nX + 1
eW:
	ig = *(*int32)(unsafe.Add(a, uint32(p)+24))
	nY = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741824 <= nY {
		cR = fy
		cS = fx
		cT = ig
		goto bV
	}
	nZ = nY
	n0 = fy
	n1 = fx
	ih = ig
	goto bU
bT:
	if cQ < 4 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	xw = m.G1
	xx = m.G9
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = m.Env.PyErr_Format(m, xy, xw+124945, b+112)
	a = m.M
	goto bZ
eN:
	nS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nS == 3 {
		goto eU
	}
	cQ = nS
	goto bT
eX:
	ie = 0
	nT = 252
	if cQ < ie {
		jq = ie
		jr = nT
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cQ
	nU = m.G1
	if cQ == 1 {
		goto eY
	}
	nV = 27635
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nU + nV
	xA = m.G9
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = m.Env.PyErr_Format(m, xB, nU+53039, b+128)
	a = m.M
	jq = ie
	jr = nT
	goto an
eY:
	nV = 125320
	goto eZ
eT:
	xF = m.G1
	b8 = m.T0[fz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if b8 == 0 {
		jn = n6
		jo = xF + 125320
		jp = 1
		goto ao
	}
	xG = m.G1
	cU = m.T0[fz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cU == 0 {
		jn = b8
		jo = xG + 27635
		jp = 2
		goto ao
	}
	n7 = 0
	xH = m.T0[fz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	xI = Fn10440(m, xH, 3)
	a = m.M
	if !(n7 <= xI) {
		cV = 0
		dO = cV
		dP = e
		dQ = 252
		dR = u
		dS = n7
		dT = cV
		dU = s
		dV = B
		dW = cV
		dX = cV
		dY = cV
		dZ = b8
		d0 = b7
		d1 = cU
		goto f
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < n8 {
		W = b8
		X = b7
		Y = cU
		goto u
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = n9
	if n9 != 0 {
		W = b8
		X = b7
		Y = cU
		goto u
	}
	oa = B
	ob = b8
	oc = b7
	od = cU
	goto bW
eR:
	oe = 0
	of = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if oe <= of {
		sx = of
		goto bt
	}
	jl = oe
	jm = 253
	goto ap
eH:
	xS = m.Env.PyObject_GetAttr(m, aH, og)
	a = m.M
	Z = xS
	goto eI
eJ:
	oi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < oi {
		goto b0
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oj
	if oj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b0:
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[125])))
	cW = Fn10268(m, xU)
	a = m.M
	if cW == 0 {
		F = 0
		dO = F
		dP = e
		dQ = 259
		dR = F
		dS = F
		dT = F
		dU = F
		dV = F
		dW = F
		dX = F
		dY = F
		dZ = F
		d0 = Z
		d1 = F
		goto f
	}
	xV = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	xW = m.G12
	if xV == xW {
		goto e0
	}
	il = 0
	oo = aE
	op = -2147483646
	cX = Z
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cW
	i = Fn10275(m, cX, oo, op)
	a = m.M
	Fn10248(m, il)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < oq {
		goto b1
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = or
	if or != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
b1:
	os = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < os {
		goto b2
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ot
	if ot != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
b2:
	fA = 0
	if i == fA {
		sw = fA
		goto bu
	}
	ou = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ou {
		goto b3
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ov
	if ov != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b3:
	xX = m.G18
	if i == xX {
		goto b4
	}
	xY = m.G17
	if i == xY {
		goto b4
	}
	xZ = m.G5
	if i != xZ {
		goto e2
	}
b4:
	x0 = m.G18
	oy = base.B2i32(i == x0)
e3:
	if oy == 0 {
		goto e4
	}
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[112])))
	aI = Fn10268(m, x2)
	a = m.M
	if aI != 0 {
		goto e5
	}
	d2 = fA
	d3 = i
	d4 = 261
	goto j
e0:
	ij = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ok = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < ok {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = ok + 1
e6:
	ol = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < ol {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = ol + 1
e7:
	om = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < om {
		goto b5
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = on
	if on != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b5:
	il = ik
	oo = b + 272
	op = 3
	cX = ij
	goto e1
e2:
	ow = 0
	ox = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ow <= ox {
		oy = ox
		goto e3
	}
	ci = i
	cj = 260
	ck = ow
	goto e
e8:
	rN = 277
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[126])))
	aY = Fn10268(m, zS)
	a = m.M
	if aY == 0 {
		ci = f
		cj = rN
		ck = iN
		goto e
	}
	zT = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	zU = m.G12
	if zT == zU {
		goto e9
	}
	rS = -2147483648
	rT = aE
	fW = 0
	ch = aY
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fW
	rU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = zV
	bA = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[128])))
	if bA == 0 {
		r1 = fW
		r2 = ch
		goto fb
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rV {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = rV + 1
fc:
	dn = m.Env.PyObject_Vectorcall(m, ch, rT, rS, bA)
	a = m.M
	Fn10248(m, fW)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rW {
		goto b6
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rX
	if rX != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b6:
	rY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < rY {
		goto b7
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = rZ
	if rZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b7:
	if dn != 0 {
		goto fd
	}
	r0 = 0
	r1 = r0
	r2 = r0
fb:
	aB = 0
	d5 = aB
	d6 = f
	d7 = 277
	d8 = aB
	d9 = aB
	ea = aB
	eb = aB
	ec = aB
	ed = aB
	ee = aB
	ef = aB
	eg = r1
	eh = r2
	goto o
au:
	jb = 0
	e2 = jb
	e3 = b
	e4 = i2
	e5 = i3
	e6 = d
	e7 = i4
	e8 = i5
	e9 = i6
	fa = i7
	fb = i8
	fc = i9
	fd = ja
	fe = jb
	ff = jb
	goto x
b8:
	i2 = rF
	i3 = rG
	i4 = rH
	i5 = rI
	i6 = rJ
	i7 = rK
	i8 = rL
	i9 = rM
	ja = 0
	goto au
fe:
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[110])))
	aO = Fn10268(m, yw)
	a = m.M
	if aO == 0 {
		sj = is
		goto bz
	}
	yx = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[111])))
	yy = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(yy)+72))
	if pp == 0 {
		goto ff
	}
	yz = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, aO, po)
	a = m.M
	ab = yz
fg:
	if ab != 0 {
		goto fh
	}
	sk = 267
	sl = 0
	sm = aO
	goto by
fi:
	pk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < pk {
		goto b9
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = pl
	if pl != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b9:
	pm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pm {
		goto ca
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pn
	if pn != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ca:
	aN = 0
	Fn10248(m, aN)
	a = m.M
	i2 = aN
	i3 = l
	i4 = aN
	i5 = aN
	i6 = pb
	i7 = aN
	i8 = aN
	i9 = aN
	ja = aN
	goto au
cb:
	bt = 0
	a8 = pd
	a9 = pe
	ba = pf
	bb = bt
	bc = bt
	bd = bt
	be = bt
	bf = bt
	bg = pg
	bh = ph
	ah = pi
	bi = bt
	bj = bt
	bk = pj
	goto c
e4:
	ya = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[110])))
	aK = Fn10268(m, yb)
	a = m.M
	if aK != 0 {
		goto fj
	}
	d2 = fA
	d3 = i
	d4 = 263
	goto j
e5:
	oz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < oz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = oz + 1
fk:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[120])))
	G = m.Env.PyObject_VectorcallMethod(m, x4, b+272, int32(-2147483647), im)
	a = m.M
	Fn10248(m, i)
	a = m.M
	if G == 0 {
		ss = im
		st = 261
		su = 0
		sv = aI
		goto bv
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	x6 = m.G13
	if x5 != x6 {
		goto fl
	}
	oA = *(*int32)(unsafe.Add(a, uint32(G)))
	if oA <= 1073741823 {
		goto fm
	}
	aJ = G
av:
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[129])))
	b9 = m.Env.PyNumber_Add(m, aJ, x9)
	a = m.M
	if b9 != 0 {
		goto fn
	}
	io = 0
	pd = io
	pe = i
	pf = 261
	pg = io
	ph = io
	pi = aJ
	pj = aI
	goto cb
cc:
	if 1073741823 < in {
		aJ = fB
		goto av
	}
	oD = in + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oD
	if oD != 0 {
		aJ = fB
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aJ = fB
	goto av
fl:
	oC = m.Env.PySequence_Tuple(m, G)
	a = m.M
	if oC == 0 {
		sr = G
		goto bw
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(G)))
	in = x7
	fB = oC
	goto cc
fm:
	oB = oA + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = oB
	in = oB
	fB = G
	goto cc
fn:
	oE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oE {
		goto cd
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oF
	if oF != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cd:
	oG = Fn10321(m, aI, b9)
	a = m.M
	if oG == 0 {
		sr = b9
		goto bw
	}
	oH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < oH {
		goto ce
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = oI
	if oI != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ce:
	oJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < oJ {
		goto cf
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = oK
	if oK != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cf:
	bs = 0
	Fn10248(m, bs)
	a = m.M
	rF = bs
	rG = i
	rH = bs
	rI = bs
	rJ = oG
	rK = bs
	rL = bs
	rM = bs
	goto b8
fj:
	yc = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[111])))
	yd = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(yd)+72))
	if oM == 0 {
		goto fo
	}
	ye = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, aK, oL)
	a = m.M
	aa = ye
fp:
	if aa != 0 {
		goto fq
	}
	oN = 0
	ss = oN
	st = 263
	su = oN
	sv = aK
	goto bv
fo:
	yf = m.Env.PyObject_GetAttr(m, aK, oL)
	a = m.M
	aa = yf
	goto fp
fq:
	oO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < oO {
		goto cg
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = oP
	if oP != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cg:
	yg = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[130])))
	cY = Fn10268(m, yh)
	a = m.M
	if cY == 0 {
		dy = i
		dz = 263
		dA = 0
		dB = aa
		goto h
	}
	yi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	yj = m.G12
	if yi == yj {
		goto fr
	}
	ir = 0
	oU = aE
	oV = -2147483646
	cZ = aa
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ir
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cY
	l = Fn10275(m, cZ, oU, oV)
	a = m.M
	Fn10248(m, ir)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < oW {
		goto ch
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = oX
	if oX != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ch:
	oY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < oY {
		goto ci
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = oZ
	if oZ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ci:
	is = 0
	if l != 0 {
		goto ft
	}
	ci = i
	cj = 263
	ck = is
	goto e
fr:
	ip = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	oQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < oQ {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = oQ + 1
fu:
	oR = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < oR {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = oR + 1
fv:
	oS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oS {
		goto cj
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oT
	if oT != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cj:
	ir = iq
	oU = b + 272
	oV = 3
	cZ = ip
	goto fs
ft:
	o0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o0 {
		goto ck
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = o1
	if o1 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ck:
	yk = m.G18
	if l == yk {
		goto cl
	}
	yl = m.G17
	if l == yl {
		goto cl
	}
	ym = m.G5
	if l != ym {
		goto fw
	}
cl:
	yn = m.G18
	o5 = base.B2i32(l == yn)
fx:
	if o5 == 0 {
		goto fe
	}
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[112])))
	aL = Fn10268(m, yp)
	a = m.M
	if aL != 0 {
		goto fy
	}
	so = 265
	sp = is
	goto bx
fw:
	o2 = 0
	o3 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if o2 <= o3 {
		o5 = o3
		goto fx
	}
	o4 = 0
	L = o4
	N = l
	O = 264
	P = o2
	Q = o4
	goto a
fy:
	o6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o6 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o6 + 1
fz:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l
	yq = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[120])))
	H = m.Env.PyObject_VectorcallMethod(m, yr, b+272, int32(-2147483647), ca)
	a = m.M
	Fn10248(m, l)
	a = m.M
	it = 265
	if H == ca {
		sk = it
		sl = ca
		sm = aL
		goto by
	}
	ys = *(*int32)(unsafe.Add(a, uint32(H)+4))
	yt = m.G13
	if ys != yt {
		goto fA
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if o7 <= 1073741823 {
		goto fB
	}
	aM = H
aw:
	pb = Fn10321(m, aL, aM)
	a = m.M
	if pb != 0 {
		goto fi
	}
	pc = 0
	pd = pc
	pe = l
	pf = it
	pg = pc
	ph = ca
	pi = aL
	pj = aM
	goto cb
cm:
	if 1073741823 < iu {
		aM = fD
		goto aw
	}
	pa = iu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pa
	if pa != 0 {
		aM = fD
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aM = fD
	goto aw
fA:
	o9 = m.Env.PySequence_Tuple(m, H)
	a = m.M
	if o9 != 0 {
		goto fC
	}
	fC = 0
	ur = fC
	us = l
	ut = it
	uu = fC
	uv = fC
	uw = fC
	ux = ca
	uy = aL
	uz = H
	goto aL
fB:
	o8 = o7 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = o8
	iu = o8
	fD = H
	goto cm
fC:
	yu = *(*int32)(unsafe.Add(a, uint32(H)))
	iu = yu
	fD = o9
	goto cm
ff:
	yA = m.Env.PyObject_GetAttr(m, aO, po)
	a = m.M
	ab = yA
	goto fg
fh:
	pq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < pq {
		goto cn
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = pr
	if pr != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cn:
	yB = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[131])))
	c0 = Fn10268(m, yC)
	a = m.M
	if c0 == 0 {
		I = 0
		dO = I
		dP = l
		dQ = 267
		dR = I
		dS = I
		dT = I
		dU = I
		dV = I
		dW = I
		dX = I
		dY = I
		dZ = I
		d0 = ab
		d1 = I
		goto f
	}
	yD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	yE = m.G12
	if yD == yE {
		goto fD
	}
	ix = 0
	pw = aE
	px = -2147483646
	c1 = ab
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ix
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c0
	j = Fn10275(m, c1, pw, px)
	a = m.M
	Fn10248(m, ix)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < py {
		goto co
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = pz
	if pz != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
co:
	pA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < pA {
		goto cp
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = pB
	if pB != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cp:
	iy = 0
	if j == iy {
		sj = iy
		goto bz
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pC {
		goto cq
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pD
	if pD != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cq:
	yF = m.G18
	if j == yF {
		goto cr
	}
	yG = m.G17
	if j == yG {
		goto cr
	}
	yH = m.G5
	if j != yH {
		goto fF
	}
cr:
	yI = m.G18
	pH = base.B2i32(j == yI)
fG:
	if pH == 0 {
		goto fH
	}
	pI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < pI {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = pI + 1
fI:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = j
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[120])))
	n = m.Env.PyObject_VectorcallMethod(m, yK, b+272, int32(-2147483647), fE)
	a = m.M
	Fn10248(m, j)
	a = m.M
	if n != 0 {
		goto fJ
	}
	sg = 269
	sh = fE
	goto bA
fD:
	iv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < ps {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = ps + 1
fK:
	pt = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < pt {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = pt + 1
fL:
	pu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < pu {
		goto cs
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = pv
	if pv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cs:
	ix = iw
	pw = b + 272
	px = 3
	c1 = iv
	goto fE
fF:
	pE = 0
	pF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if pE <= pF {
		pH = pF
		goto fG
	}
	pG = 0
	L = pG
	N = j
	O = 268
	P = pE
	Q = pG
	goto a
fH:
	y8 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[110])))
	aQ = Fn10268(m, y9)
	a = m.M
	if aQ == 0 {
		sc = iy
		goto bD
	}
	za = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[111])))
	zb = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	qq = *(*int32)(unsafe.Add(a, uint32(zb)+72))
	if qq == 0 {
		goto fM
	}
	zc = m.T0[qq].(func(*base.Module, int32, int32) int32)(m, aQ, qp)
	a = m.M
	ac = zc
fN:
	if ac != 0 {
		goto fO
	}
	J = 0
	gT = J
	gU = j
	gV = 272
	gW = J
	gX = J
	gY = J
	gZ = J
	g0 = J
	g1 = aQ
	g2 = J
	g3 = J
	g4 = J
	g5 = J
	g6 = J
	goto aF
fJ:
	pJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yL = m.G13
	if pJ == yL {
		goto fP
	}
	yM = m.G14
	if pJ != yM {
		goto fQ
	}
	pK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if pK != 4 {
		c2 = pK
		goto ct
	}
	pL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(pL)))
	pM = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < pM {
		iz = pL
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = pM + 1
	yN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iz = yN
fR:
	fG = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < pN {
		iA = iz
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = pN + 1
	yO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iA = yO
fS:
	fH = *(*int32)(unsafe.Add(a, uint32(iA)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < pO {
		pP = iA
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = pO + 1
	yP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	pP = yP
fT:
	iB = *(*int32)(unsafe.Add(a, uint32(pP)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(iB)))
	if pQ <= 1073741823 {
		pZ = pQ
		iE = iB
		p0 = fG
		p1 = fF
		p2 = fH
		goto cu
	}
	c3 = iB
	c4 = fG
	c5 = fF
	c6 = fH
cv:
	p3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p3 {
		bv = c3
		bw = c4
		bx = c5
		by = c6
		goto v
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p4
	if p4 == 0 {
		qb = c3
		qc = c4
		qd = n
		qe = c5
		qf = c6
		goto cw
	}
	bv = c3
	bw = c4
	bx = c5
	by = c6
v:
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[132])))
	aP = Fn10268(m, y5)
	a = m.M
	if aP == 0 {
		sd = fE
		goto bC
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	y7 = m.G12
	if y6 == y7 {
		goto fU
	}
	c9 = aP
	iI = 0
	qk = cw
	ql = -2147483644
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iI
	qm = Fn10275(m, c9, qk, ql)
	a = m.M
	Fn10248(m, iI)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < qn {
		goto cx
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = qo
	if qo != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cx:
	if qm != 0 {
		goto fW
	}
	sd = 0
	goto bC
cw:
	m.Env.X_Py_Dealloc(m, qd)
	a = m.M
	bv = qb
	bw = qc
	bx = qe
	by = qf
	goto v
fX:
	p5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p5 {
		goto cy
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p6
	if p6 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cy:
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(yY)+112))
	cb = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if cb != 0 {
		goto fY
	}
	iF = 0
	fZ = iF
	f0 = yX + 27635
	f1 = iF
	f2 = iF
	goto t
cz:
	jf = 269
	jg = 0
	goto aq
fQ:
	x = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if x != 0 {
		goto fX
	}
	goto cz
cu:
	*(*int32)(unsafe.Add(a, uint32(iE))) = pZ + 1
	c3 = iE
	c4 = p0
	c5 = p1
	c6 = p2
	goto cv
fZ:
	fI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	pV = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < pV {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = pV + 1
f0:
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	pW = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < pW {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = pW + 1
f1:
	fK = *(*int32)(unsafe.Add(a, uint32(n)+24))
	pX = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < pX {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = pX + 1
f2:
	iD = *(*int32)(unsafe.Add(a, uint32(n)+28))
	pY = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741824 <= pY {
		c3 = iD
		c4 = fJ
		c5 = fI
		c6 = fK
		goto cv
	}
	pZ = pY
	iE = iD
	p0 = fJ
	p1 = fI
	p2 = fK
	goto cu
ct:
	if c2 < 5 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	yQ = m.G1
	yR = m.G9
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	yT = m.Env.PyErr_Format(m, yS, yQ+124945, b+48)
	a = m.M
	goto cz
fP:
	pR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if pR == 4 {
		goto fZ
	}
	c2 = pR
	goto ct
f3:
	iC = 0
	pS = 269
	if c2 < iC {
		jf = pS
		jg = iC
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c2
	pT = m.G1
	if c2 == 1 {
		goto f4
	}
	pU = 27635
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pT + pU
	yU = m.G9
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_Format(m, yV, pT+53039, b+64)
	a = m.M
	jf = pS
	jg = iC
	goto aq
f4:
	pU = 125320
	goto f5
fY:
	yZ = m.G1
	p7 = 0
	bu = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bu == 0 {
		fZ = p7
		f0 = yZ + 125320
		f1 = 1
		f2 = 0
		goto t
	}
	y0 = m.G1
	cc = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if cc == 0 {
		fZ = p7
		f0 = y0 + 27635
		f1 = 2
		f2 = bu
		goto t
	}
	y1 = m.G1
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if c8 == 0 {
		fZ = cc
		f0 = y1 + 27635
		f1 = 3
		f2 = bu
		goto t
	}
	p8 = 0
	y2 = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	y3 = Fn10440(m, y2, 4)
	a = m.M
	if !(p8 <= y3) {
		cd = 0
		a8 = cd
		a9 = j
		ba = 269
		bb = cd
		bc = cd
		bd = x
		be = c8
		bf = cd
		bg = cd
		bh = p8
		ah = bu
		bi = cd
		bj = cb
		bk = cc
		goto c
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < p9 {
		bv = c8
		bw = bu
		bx = cb
		by = cc
		goto v
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qa
	if qa != 0 {
		bv = c8
		bw = bu
		bx = cb
		by = cc
		goto v
	}
	qb = c8
	qc = bu
	qd = x
	qe = cb
	qf = cc
	goto cw
fU:
	iG = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	qg = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < qg {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = qg + 1
f6:
	qh = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < qh {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = qh + 1
f7:
	qi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < qi {
		goto cA
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = qj
	if qj != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cA:
	c9 = iG
	iI = iH
	qk = b + 272
	ql = 5
	goto fV
fW:
	fL = 0
	Fn10248(m, fL)
	a = m.M
	i2 = fL
	i3 = j
	i4 = by
	i5 = fL
	i6 = qm
	i7 = bv
	i8 = bw
	i9 = bx
	ja = fL
	goto au
fM:
	zd = m.Env.PyObject_GetAttr(m, aQ, qp)
	a = m.M
	ac = zd
	goto fN
fO:
	qr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qr {
		goto cB
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qs
	if qs != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cB:
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[133])))
	da = Fn10268(m, zf)
	a = m.M
	if da == 0 {
		iJ = 0
		gx = iJ
		gy = j
		gz = 272
		gA = iJ
		gB = iJ
		gC = ac
		goto p
	}
	zg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	zh = m.G12
	if zg == zh {
		goto f8
	}
	iM = 0
	qx = aE
	qy = -2147483646
	db = ac
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = da
	f = Fn10275(m, db, qx, qy)
	a = m.M
	Fn10248(m, iM)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < qz {
		goto cC
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = qA
	if qA != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cC:
	qB = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < qB {
		goto cD
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = qC
	if qC != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cD:
	iN = 0
	if f == iN {
		sc = iN
		goto bD
	}
	qD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qD {
		goto cE
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qE
	if qE != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cE:
	zi = m.G18
	if f == zi {
		goto cF
	}
	zj = m.G17
	if f == zj {
		goto cF
	}
	zk = m.G5
	if f != zk {
		goto ga
	}
cF:
	zl = m.G18
	qI = base.B2i32(f == zl)
gb:
	if qI == 0 {
		goto e8
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qJ {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = qJ + 1
gc:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[120])))
	g = m.Env.PyObject_VectorcallMethod(m, zn, b+272, int32(-2147483647), fM)
	a = m.M
	Fn10248(m, f)
	a = m.M
	if g != 0 {
		goto gd
	}
	ci = f
	cj = 274
	ck = fM
	goto e
f8:
	iK = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	qt = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < qt {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = qt + 1
ge:
	qu = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < qu {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = qu + 1
gf:
	qv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qv {
		goto cG
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qw
	if qw != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cG:
	iM = iL
	qx = b + 272
	qy = 3
	db = iK
	goto f9
ga:
	qF = 0
	qG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if qF <= qG {
		qI = qG
		goto gb
	}
	qH = 0
	L = qH
	N = f
	O = 273
	P = qF
	Q = qH
	goto a
gd:
	qK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zo = m.G13
	if qK == zo {
		goto gg
	}
	zp = m.G14
	if qK != zp {
		goto gh
	}
	qL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qL != 5 {
		dc = qL
		goto cH
	}
	qM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < qN {
		iO = qM
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = qN + 1
	zq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iO = zq
gi:
	fO = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	qO = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < qO {
		iP = iO
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = qO + 1
	zr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iP = zr
gj:
	fP = *(*int32)(unsafe.Add(a, uint32(iP)+8))
	qP = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qP {
		iQ = iP
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = qP + 1
	zs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iQ = zs
gk:
	fQ = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	qQ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < qQ {
		qR = iQ
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = qQ + 1
	zt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	qR = zt
gl:
	iR = *(*int32)(unsafe.Add(a, uint32(qR)+16))
	qS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if qS <= 1073741823 {
		q2 = qS
		q3 = fP
		q4 = fQ
		iU = iR
		q5 = fO
		q6 = fN
		goto cI
	}
	dd = fP
	de = fQ
	df = iR
	dg = fO
	dh = fN
cJ:
	q7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q7 {
		aS = dd
		aT = de
		aU = df
		aV = dg
		aW = dh
		goto w
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q8
	if q8 == 0 {
		rf = dd
		rg = de
		rh = df
		ri = dg
		rj = dh
		rk = g
		goto cK
	}
	aS = dd
	aT = de
	aU = df
	aV = dg
	aW = dh
w:
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[132])))
	aA = Fn10268(m, zK)
	a = m.M
	if aA != 0 {
		goto gm
	}
	r7 = 275
	r8 = fM
	goto bF
cK:
	m.Env.X_Py_Dealloc(m, rk)
	a = m.M
	aS = rf
	aT = rg
	aU = rh
	aV = ri
	aW = rj
	goto w
gn:
	q9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q9 {
		goto cL
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ra
	if ra != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cL:
	zB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(zC)+112))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cf != 0 {
		goto gp
	}
	fV = 0
	dp = zB + 27635
	dq = fV
	dr = fV
	ds = fV
	dt = fV
	goto i
cM:
	dy = f
	dz = 274
	dA = 0
	dB = g
	goto h
gh:
	v = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if v != 0 {
		goto gn
	}
	goto cM
cI:
	*(*int32)(unsafe.Add(a, uint32(iU))) = q2 + 1
	dd = q3
	de = q4
	df = iU
	dg = q5
	dh = q6
	goto cJ
gq:
	fR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	qX = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < qX {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = qX + 1
gr:
	fS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	qY = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < qY {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = qY + 1
gs:
	fT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	qZ = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qZ {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = qZ + 1
gt:
	fU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	q0 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < q0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = q0 + 1
gu:
	iT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	q1 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741824 <= q1 {
		dd = fT
		de = fU
		df = iT
		dg = fS
		dh = fR
		goto cJ
	}
	q2 = q1
	q3 = fT
	q4 = fU
	iU = iT
	q5 = fS
	q6 = fR
	goto cI
cH:
	if dc < 6 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	zu = m.G1
	zv = m.G9
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	zx = m.Env.PyErr_Format(m, zw, zu+124945, b)
	a = m.M
	goto cM
gg:
	qT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qT == 5 {
		goto gq
	}
	dc = qT
	goto cH
gv:
	iS = 0
	qU = 274
	if dc < iS {
		dy = f
		dz = qU
		dA = iS
		dB = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	qV = m.G1
	if dc == 1 {
		goto gw
	}
	qW = 27635
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qV + qW
	zy = m.G9
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	zA = m.Env.PyErr_Format(m, zz, qV+53039, b+16)
	a = m.M
	dy = f
	dz = qU
	dA = iS
	dB = g
	goto h
gw:
	qW = 125320
	goto gx
gp:
	zD = m.G1
	iV = 0
	aR = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		rb = 0
		dp = zD + 125320
		dq = rb
		dr = rb
		ds = 1
		dt = iV
		goto i
	}
	zE = m.G1
	bz = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bz == 0 {
		dp = zE + 27635
		dq = 0
		dr = aR
		ds = 2
		dt = iV
		goto i
	}
	zF = m.G1
	cg = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cg == 0 {
		dp = zF + 27635
		dq = bz
		dr = aR
		ds = 3
		dt = iV
		goto i
	}
	zG = m.G1
	di = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if di == 0 {
		dp = zG + 27635
		dq = bz
		dr = aR
		ds = 4
		dt = cg
		goto i
	}
	rc = 0
	zH = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	zI = Fn10440(m, zH, 5)
	a = m.M
	if !(rc <= zI) {
		dj = 0
		a8 = dj
		a9 = f
		ba = 274
		bb = dj
		bc = dj
		bd = di
		be = aR
		bf = v
		bg = dj
		bh = rc
		ah = cf
		bi = dj
		bj = cg
		bk = bz
		goto c
	}
	rd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < rd {
		aS = bz
		aT = cg
		aU = di
		aV = aR
		aW = cf
		goto w
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = re
	if re != 0 {
		aS = bz
		aT = cg
		aU = di
		aV = aR
		aW = cf
		goto w
	}
	rf = bz
	rg = cg
	rh = di
	ri = aR
	rj = cf
	rk = v
	goto cK
gm:
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[134])))
	aX = Fn10268(m, zM)
	a = m.M
	if aX == 0 {
		goto bG
	}
	zN = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	zO = m.G12
	if zN == zO {
		goto gy
	}
	dk = aX
	rp = -2147483647
	rq = aE
	iY = 0
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iY
	dl = Fn10275(m, dk, rq, rp)
	a = m.M
	Fn10248(m, iY)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < rr {
		goto cN
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = rs
	if rs != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cN:
	if dl == 0 {
		goto bG
	}
	zP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	zQ = m.G12
	if zP == zQ {
		goto gA
	}
	i1 = 0
	rx = cw
	ry = -2147483643
	dm = aA
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dl
	rz = Fn10275(m, dm, rx, ry)
	a = m.M
	Fn10248(m, i1)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < rA {
		goto cO
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = rB
	if rB != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cO:
	rC = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < rC {
		goto cP
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = rD
	if rD != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cP:
	if rz != 0 {
		goto gC
	}
	r7 = 275
	r8 = 0
	goto bF
gy:
	iW = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	rl = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < rl {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = rl + 1
gD:
	rm = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < rm {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = rm + 1
gE:
	rn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rn {
		goto cQ
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ro
	if ro != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cQ:
	dk = iW
	rp = 2
	rq = b + 272
	iY = iX
	goto gz
gA:
	iZ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	rt = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < rt {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = rt + 1
gF:
	ru = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < ru {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ru + 1
gG:
	rv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < rv {
		goto cR
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = rw
	if rw != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cR:
	i1 = i0
	rx = b + 272
	ry = 6
	dm = iZ
	goto gB
gC:
	rE = 0
	Fn10248(m, rE)
	a = m.M
	rF = rE
	rG = f
	rH = aS
	rI = aU
	rJ = rz
	rK = aT
	rL = aV
	rM = aW
	goto b8
e9:
	jc = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	rO = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < rO {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = rO + 1
gH:
	rP = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < rP {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = rP + 1
gI:
	rQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rQ {
		goto cS
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = rR
	if rR != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cS:
	rS = 1
	rT = b + 272
	fW = jd
	ch = jc
	goto fa
fd:
	fX = 0
	Fn10320(m, dn, fX, fX, fX)
	a = m.M
	r3 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < r3 {
		ci = f
		cj = rN
		ck = fX
		goto e
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = r4
	r5 = 277
	o = 0
	if r4 == o {
		g8 = o
		g9 = f
		ha = r5
		hb = o
		hc = o
		hd = o
		he = o
		hf = dn
		hg = o
		hh = o
		hi = o
		hj = o
		goto k
	}
	ai = o
	aj = b
	ak = o
	al = f
	am = d
	an = r5
	ao = o
	ap = o
	aq = o
	ar = o
	as = o
	at = o
	au = o
	av = o
	goto b
ax:
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[112])))
	a2 = Fn10268(m, Af)
	a = m.M
	if a2 == 0 {
		goto cT
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Ah = m.G12
	if Ag == Ah {
		goto gJ
	}
	dw = a2
	sL = cw
	jk = 0
	sM = -2147483644
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jk
	sN = Fn10275(m, dw, sL, sM)
	a = m.M
	Fn10248(m, jk)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < sO {
		goto cU
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = sP
	if sP != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cU:
	if sN == 0 {
		goto cT
	}
	dx = 0
	Fn10248(m, dx)
	a = m.M
	e2 = X
	e3 = b
	e4 = dv
	e5 = e
	e6 = d
	e7 = dx
	e8 = u
	e9 = sN
	fa = dx
	fb = dx
	fc = dx
	fd = s
	fe = Y
	ff = W
	goto x
ej:
	sE = m.G5
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	if 1073741823 < sF {
		dv = sE
		goto ax
	}
	sG = m.G5
	*(*int32)(unsafe.Add(a, uint32(sG))) = sF + 1
	dv = sG
	goto ax
ek:
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[135])))
	a0 = Fn10460(m, cl, Aa, 255)
	a = m.M
	if a0 == 0 {
		sy = 0
		uA = X
		uB = e
		uC = 254
		uD = u
		uE = s
		uF = sy
		uG = Y
		uH = W
		uI = cl
		uJ = sy
		goto aK
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < sz {
		goto cV
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = sA
	if sA != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cV:
	Ab = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Ac = m.G10
	if Ab != Ac {
		goto gL
	}
	A7 = *(*float64)(unsafe.Add(a, uint32(a0)+8))
	kR = A7
gM:
	if base.F64_ne(kR, float64(-1)) != 0 {
		goto cW
	}
	Ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ad == 0 {
		goto cW
	}
	a1 = 0
	ej = X
	ek = e
	el = 254
	em = a1
	en = u
	eo = a1
	ep = a1
	eq = s
	er = a1
	es = a1
	et = a1
	eu = a1
	ev = Y
	ew = W
	ex = a1
	ey = a0
	goto P
gL:
	A8 = m.Env.PyFloat_AsDouble(m, a0)
	a = m.M
	kR = A8
	goto gM
cW:
	sB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sB {
		goto cX
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = sC
	if sC != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cX:
	sD = m.Env.PyFloat_FromDouble(m, kR)
	a = m.M
	if sD != 0 {
		dv = sD
		goto ax
	}
	jl = 0
	jm = 254
	goto ap
cT:
	kE = X
	kF = b
	kG = dv
	kH = e
	kI = d
	kJ = 257
	kK = u
	kL = 0
	kM = s
	kN = Y
	kO = W
	goto aC
gJ:
	ji = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	sH = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < sH {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(jj))) = sH + 1
gN:
	sI = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < sI {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = sI + 1
gO:
	sJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < sJ {
		goto cY
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = sK
	if sK != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cY:
	dw = ji
	sL = b + 272
	jk = jj
	sM = 5
	goto gK
d2:
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = s8
	s9 = 242
	t = 0
	if s8 == t {
		g8 = t
		g9 = c
		ha = s9
		hb = t
		hc = r
		hd = t
		he = t
		hf = dD
		hg = t
		hh = k
		hi = t
		hj = t
		goto k
	}
	ai = t
	aj = b
	ak = t
	al = c
	am = d
	an = s9
	ao = t
	ap = r
	aq = t
	ar = t
	as = t
	at = k
	au = t
	av = t
	goto b
d0:
	jB = 0
	tb = 242
	if dE < jB {
		jM = tb
		jN = jB
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dE
	tc = m.G1
	if dE == 1 {
		goto gP
	}
	td = 27635
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = tc + td
	AB = m.G9
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	AD = m.Env.PyErr_Format(m, AC, tc+53039, b+192)
	a = m.M
	jM = tb
	jN = jB
	goto ae
gP:
	td = 125320
	goto gQ
dV:
	AG = m.G1
	co = m.T0[gj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if co == 0 {
		jJ = AG + 125320
		jK = 1
		jL = 0
		goto ag
	}
	AH = m.G1
	dI = m.T0[gj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if dI == 0 {
		jJ = AH + 27635
		jK = 2
		jL = co
		goto ag
	}
	tp = 0
	AI = m.T0[gj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	AJ = Fn10440(m, AI, 3)
	a = m.M
	if !(tp <= AJ) {
		dJ = 0
		a8 = tp
		a9 = c
		ba = 242
		bb = r
		bc = k
		bd = dJ
		be = C
		bf = dJ
		bg = dJ
		bh = dJ
		ah = co
		bi = cn
		bj = dJ
		bk = dI
		goto c
	}
	tq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tq {
		ad = cn
		ae = dI
		af = co
		goto g
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tr
	if tr != 0 {
		ad = cn
		ae = dI
		af = co
		goto g
	}
	ts = cn
	tt = dI
	tu = co
	tv = C
	goto bc
dQ:
	tw = 0
	tx = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if tw <= tx {
		ty = tx
		goto dR
	}
	gk = tw
	gl = 243
	goto ah
ay:
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[112])))
	a5 = Fn10268(m, AZ)
	a = m.M
	if a5 == 0 {
		goto cZ
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	A1 = m.G12
	if A0 == A1 {
		goto gR
	}
	dM = a5
	tO = cw
	tP = -2147483644
	jI = 0
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jI
	tQ = Fn10275(m, dM, tO, tP)
	a = m.M
	Fn10248(m, jI)
	a = m.M
	tR = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < tR {
		goto c0
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = tS
	if tS != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
c0:
	if tQ == 0 {
		goto cZ
	}
	dN = 0
	Fn10248(m, dN)
	a = m.M
	e2 = ad
	e3 = b
	e4 = dL
	e5 = c
	e6 = d
	e7 = dN
	e8 = r
	e9 = tQ
	fa = dN
	fb = dN
	fc = dN
	fd = k
	fe = ae
	ff = af
	goto x
dS:
	tH = m.G5
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < tI {
		dL = tH
		goto ay
	}
	tJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(tJ))) = tI + 1
	dL = tJ
	goto ay
dT:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jF
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = AR
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dK
	AS = m.G26
	cp = Fn10275(m, AS, b+276, -2147483646)
	a = m.M
	Fn10248(m, jF)
	a = m.M
	tA = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < tA {
		goto c1
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = tB
	if tB != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
c1:
	if cp == 0 {
		gk = jF
		gl = tz
		goto ah
	}
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[135])))
	a4 = Fn10460(m, cp, AU, 255)
	a = m.M
	if a4 == 0 {
		aC = 0
		jP = ad
		jQ = aC
		jR = c
		jS = 244
		jT = r
		jU = aC
		jV = aC
		jW = k
		jX = aC
		jY = aC
		jZ = aC
		j0 = aC
		j1 = ae
		j2 = af
		j3 = aC
		ei = cp
		j4 = aC
		goto Q
	}
	tC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < tC {
		goto c2
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = tD
	if tD != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
c2:
	AV = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	AW = m.G10
	if AV != AW {
		goto gT
	}
	A9 = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	kS = A9
gU:
	if base.F64_ne(kS, float64(-1)) != 0 {
		goto c3
	}
	AX = m.Env.PyErr_Occurred(m)
	a = m.M
	if AX == 0 {
		goto c3
	}
	cq = 0
	a8 = ad
	a9 = c
	ba = 244
	bb = r
	bc = k
	bd = cq
	be = cq
	bf = cq
	bg = ae
	bh = af
	ah = a4
	bi = cq
	bj = cq
	bk = cq
	goto c
gT:
	Ba = m.Env.PyFloat_AsDouble(m, a4)
	a = m.M
	kS = Ba
	goto gU
c3:
	tE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < tE {
		goto c4
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = tF
	if tF != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c4:
	tG = m.Env.PyFloat_FromDouble(m, kS)
	a = m.M
	if tG != 0 {
		dL = tG
		goto ay
	}
	gk = 0
	gl = 244
	goto ah
cZ:
	kE = ad
	kF = b
	kG = dL
	kH = c
	kI = d
	kJ = 247
	kK = r
	kL = 0
	kM = k
	kN = ae
	kO = af
	goto aC
gR:
	jG = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < tK {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = tK + 1
gV:
	tL = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < tL {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = tL + 1
gW:
	tM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < tM {
		goto c5
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = tN
	if tN != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c5:
	dM = jG
	tO = b + 272
	tP = 5
	jI = jH
	goto gS
c9:
	uW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if !(uW <= 1073741823) {
		ai = bC
		aj = b
		ak = kl
		al = bD
		am = d
		an = bE
		ao = bF
		ap = bG
		aq = bI
		ar = bK
		as = bM
		at = bJ
		au = bN
		av = bO
		goto b
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = uX
	if uX != 0 {
		ai = bC
		aj = b
		ak = kl
		al = bD
		am = d
		an = bE
		ao = bF
		ap = bG
		aq = bI
		ar = bK
		as = bM
		at = bJ
		au = bN
		av = bO
		goto b
	}
	g8 = bC
	g9 = bD
	ha = bE
	hb = bF
	hc = bG
	hd = bI
	he = bK
	hf = bL
	hg = bM
	hh = bJ
	hi = bN
	hj = bO
	goto k
}
